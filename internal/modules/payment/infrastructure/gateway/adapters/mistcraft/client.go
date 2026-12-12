package mistcraft

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"mistcraft.cn/mistcraft-store/internal/modules/payment/contract"
)

type apiClient struct {
	baseURL  string
	clientID string
	secret   string
	client   *http.Client
	now      func() time.Time
	nonce    func() (string, error)
}

func newAPIClient(cfg *Config) *apiClient {
	return &apiClient{
		baseURL:  cfg.APIBaseURL,
		clientID: cfg.ClientID,
		secret:   cfg.ClientSecret,
		client: &http.Client{
			Timeout:       15 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		},
		now:   time.Now,
		nonce: randomNonce,
	}
}

func randomNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func signRequest(secret, method, target, timestamp, nonce string, body []byte) (string, error) {
	if strings.ContainsAny(target, "\r\n#") {
		return "", fmt.Errorf("invalid request target")
	}
	path := target
	query := ""
	if index := strings.IndexByte(target, '?'); index >= 0 {
		path, query = target[:index], target[index+1:]
	}
	if !strings.HasPrefix(path, "/") {
		return "", fmt.Errorf("invalid request path")
	}
	canonical, err := canonicalQuery(query)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(body)
	message := strings.Join([]string{
		strings.ToUpper(method), path, canonical, timestamp, nonce, hex.EncodeToString(digest[:]),
	}, "\n")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func canonicalQuery(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return "", fmt.Errorf("invalid query")
	}
	type pair struct{ key, value string }
	pairs := make([]pair, 0, len(values))
	for key, items := range values {
		for _, value := range items {
			pairs = append(pairs, pair{rfc3986(key), rfc3986(value)})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].key == pairs[j].key {
			return pairs[i].value < pairs[j].value
		}
		return pairs[i].key < pairs[j].key
	})
	parts := make([]string, len(pairs))
	for i, item := range pairs {
		parts[i] = item.key + "=" + item.value
	}
	return strings.Join(parts, "&"), nil
}

func rfc3986(value string) string {
	encoded := url.QueryEscape(value)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	for _, char := range []string{"!", "'", "(", ")", "*"} {
		encoded = strings.ReplaceAll(encoded, char, fmt.Sprintf("%%%02X", char[0]))
	}
	return encoded
}

func (c *apiClient) request(ctx context.Context, method, target string, body []byte, output interface{}) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("%w: client is unavailable", contract.ErrGatewayConfigInvalid)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	timestamp := fmt.Sprintf("%d", c.now().Unix())
	nonce, err := c.nonce()
	if err != nil {
		return fmt.Errorf("%w: nonce generation failed", contract.ErrGatewayRequestFailed)
	}
	signature, err := signRequest(c.secret, method, target, timestamp, nonce, body)
	if err != nil {
		return fmt.Errorf("%w: request signing failed", contract.ErrGatewayConfigInvalid)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+target, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: request creation failed", contract.ErrGatewayRequestFailed)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Client-Id", c.clientID)
	req.Header.Set("X-Timestamp", timestamp)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Signature", signature)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: remote request failed", contract.ErrGatewayRequestFailed)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil || len(responseBody) > maxResponseSize {
		return fmt.Errorf("%w: response body is invalid", contract.ErrGatewayResponseInvalid)
	}
	if !utf8.Valid(responseBody) {
		return fmt.Errorf("%w: response is not UTF-8", contract.ErrGatewayResponseInvalid)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: remote status %d", contract.ErrGatewayRequestFailed, resp.StatusCode)
	}
	if output == nil {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(responseBody))
	decoder.UseNumber()
	if err := decoder.Decode(output); err != nil {
		return fmt.Errorf("%w: response JSON is invalid", contract.ErrGatewayResponseInvalid)
	}
	return nil
}

func publicClientIP(value string) string {
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return ""
	}
	return ip.String()
}
