package mistcraft

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"mistcraft.cn/mistcraft-store/internal/modules/payment/contract"
	"mistcraft.cn/mistcraft-store/internal/shared/jsonmap"
)

const (
	providerType    = "mistcraft_payment"
	interactionMode = "redirect"
	maxResponseSize = 1 << 20
)

type Config struct {
	APIBaseURL     string         `json:"api_base_url"`
	ClientID       string         `json:"client_id"`
	ClientSecret   string         `json:"client_secret"`
	ApplicationID  string         `json:"application_id"`
	WebhookSecret  string         `json:"webhook_secret"`
	PaymentMethods []MethodConfig `json:"payment_methods"`
}

type MethodConfig struct {
	ChannelID string `json:"channel_id"`
	Method    string `json:"method"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
	Enabled   bool   `json:"enabled"`
}

func parseConfig(raw jsonmap.JSON) (*Config, error) {
	if raw == nil {
		return nil, fmt.Errorf("%w: config is required", contract.ErrGatewayConfigInvalid)
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: config cannot be encoded", contract.ErrGatewayConfigInvalid)
	}
	var cfg Config
	if err := json.Unmarshal(payload, &cfg); err != nil {
		return nil, fmt.Errorf("%w: config is invalid", contract.ErrGatewayConfigInvalid)
	}
	cfg.APIBaseURL = strings.TrimRight(strings.TrimSpace(cfg.APIBaseURL), "/")
	cfg.ClientID = strings.TrimSpace(cfg.ClientID)
	cfg.ClientSecret = strings.TrimSpace(cfg.ClientSecret)
	cfg.ApplicationID = strings.TrimSpace(cfg.ApplicationID)
	cfg.WebhookSecret = strings.TrimSpace(cfg.WebhookSecret)
	return &cfg, nil
}

func validateConfig(cfg *Config) error {
	if cfg == nil || cfg.APIBaseURL == "" || cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.ApplicationID == "" || cfg.WebhookSecret == "" {
		return fmt.Errorf("%w: api_base_url, client_id, client_secret, application_id and webhook_secret are required", contract.ErrGatewayConfigInvalid)
	}
	parsed, err := url.ParseRequestURI(cfg.APIBaseURL)
	if err != nil || parsed == nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("%w: api_base_url is invalid", contract.ErrGatewayConfigInvalid)
	}
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && (parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "::1")) {
		return fmt.Errorf("%w: api_base_url must use HTTPS", contract.ErrGatewayConfigInvalid)
	}
	if cfg.ClientID != "" && !strings.HasPrefix(cfg.ClientID, "cpn_") {
		return fmt.Errorf("%w: client_id is invalid", contract.ErrGatewayConfigInvalid)
	}
	return validateMethodConfigs(cfg.PaymentMethods)
}

func validateMethodConfigs(methods []MethodConfig) error {
	seen := make(map[string]struct{}, len(methods))
	for _, item := range methods {
		channelID := strings.TrimSpace(item.ChannelID)
		method := strings.TrimSpace(item.Method)
		if channelID == "" || method == "" {
			return fmt.Errorf("%w: each payment method requires channel_id and method", contract.ErrGatewayConfigInvalid)
		}
		key := contract.GatewayPaymentMethodKey(channelID, method)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("%w: duplicate payment method", contract.ErrGatewayConfigInvalid)
		}
		seen[key] = struct{}{}
	}
	return nil
}
