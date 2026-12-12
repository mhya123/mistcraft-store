package mistcraft

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	"mistcraft.cn/mistcraft-store/internal/constants"
	"mistcraft.cn/mistcraft-store/internal/modules/payment/contract"
	"mistcraft.cn/mistcraft-store/internal/shared/jsonmap"
	"mistcraft.cn/mistcraft-store/internal/shared/money"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var signaturePattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var timestampPattern = regexp.MustCompile(`^[1-9][0-9]{9,10}$`)

func (a *adapter) ParseWebhook(_ context.Context, raw jsonmap.JSON, headers map[string]string, body []byte, now time.Time) (*contract.GatewayCallbackResult, error) {
	cfg, err := parseConfig(raw)
	if err != nil {
		return nil, err
	}
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	normalizedHeaders := make(map[string]string, len(headers))
	for key, value := range headers {
		normalizedHeaders[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
	}
	eventID := normalizedHeaders["x-event-id"]
	timestamp := normalizedHeaders["x-timestamp"]
	supplied := normalizedHeaders["x-signature"]
	if !uuidPattern.MatchString(eventID) || !timestampPattern.MatchString(timestamp) || !signaturePattern.MatchString(supplied) {
		return nil, fmt.Errorf("%w: webhook headers are invalid", contract.ErrGatewaySignatureInvalid)
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || abs64(now.Unix()-seconds) > 300 {
		return nil, fmt.Errorf("%w: webhook timestamp is expired", contract.ErrGatewaySignatureInvalid)
	}
	if !utf8.Valid(body) {
		return nil, fmt.Errorf("%w: webhook body is not UTF-8", contract.ErrGatewayResponseInvalid)
	}
	mac := hmac.New(sha256.New, []byte(cfg.WebhookSecret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	expected := mac.Sum(nil)
	decoded, err := hex.DecodeString(supplied)
	if err != nil || !hmac.Equal(decoded, expected) {
		return nil, fmt.Errorf("%w: webhook signature does not match", contract.ErrGatewaySignatureInvalid)
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	var event map[string]interface{}
	if err := decoder.Decode(&event); err != nil || event == nil {
		return nil, fmt.Errorf("%w: webhook JSON is invalid", contract.ErrGatewayResponseInvalid)
	}
	if stringValue(event["eventId"]) != eventID || stringValue(event["applicationId"]) != cfg.ApplicationID {
		return nil, fmt.Errorf("%w: webhook identity does not match configuration", contract.ErrGatewaySignatureInvalid)
	}
	eventType := strings.TrimSpace(stringValue(event["type"]))
	if eventType == "" {
		return nil, fmt.Errorf("%w: webhook event type is missing", contract.ErrGatewayResponseInvalid)
	}
	orderNo := strings.TrimSpace(stringValue(event["businessOrderNo"]))
	if orderNo == "" {
		orderNo = strings.TrimSpace(stringValue(event["merchantOrderNo"]))
	}
	providerRef := strings.TrimSpace(stringValue(event["orderId"]))
	status := constants.PaymentStatusPending
	paidAt := parsePaidAt(stringValue(event["paidAt"]))
	if paidAt == nil {
		paidAt = parsePaidAt(stringValue(event["occurredAt"]))
	}
	switch eventType {
	case "payment.succeeded":
		// Mistcraft's signed payment.succeeded event is the payment confirmation.
		// Its documented payload does not include status or paidAt; use occurredAt
		// as the payment time when the optional paidAt field is absent.
		status = constants.PaymentStatusSuccess
	case "payment.cancelled":
		status = constants.PaymentStatusFailed
	case "payment.closed":
		status = constants.PaymentStatusExpired
	default:
		return nil, fmt.Errorf("%w: unsupported webhook event type", contract.ErrGatewayResponseInvalid)
	}
	amount := amountFromEventFen(event["paidAmount"])
	currency := strings.ToUpper(strings.TrimSpace(stringValue(event["providerCurrency"])))
	if currency == "" {
		currency = strings.ToUpper(strings.TrimSpace(stringValue(event["currency"])))
	}
	payload := jsonmap.JSON{}
	for key, value := range event {
		payload[key] = value
	}
	return &contract.GatewayCallbackResult{
		OrderNo: orderNo, ProviderRef: providerRef, Status: status,
		Amount: amount, Currency: currency, PaidAt: paidAt, Payload: payload,
	}, nil
}

func stringValue(value interface{}) string {
	text, _ := value.(string)
	return text
}

func amountFromEventFen(value interface{}) money.Amount {
	var raw string
	switch typed := value.(type) {
	case json.Number:
		raw = typed.String()
	case string:
		raw = strings.TrimSpace(typed)
	case float64:
		raw = strconv.FormatFloat(typed, 'f', 0, 64)
	default:
		return money.Amount{Decimal: decimal.Zero}
	}
	fen, err := decimal.NewFromString(raw)
	if err != nil || !fen.Equal(fen.Truncate(0)) {
		return money.Amount{Decimal: decimal.Zero}
	}
	return money.Amount{Decimal: fen.Div(decimal.NewFromInt(100))}
}

func abs64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
