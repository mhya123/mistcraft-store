package mistcraft

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"mistcraft.cn/mistcraft-store/internal/constants"
	"mistcraft.cn/mistcraft-store/internal/modules/payment/contract"
	"mistcraft.cn/mistcraft-store/internal/shared/jsonmap"
	"mistcraft.cn/mistcraft-store/internal/shared/money"
)

type adapter struct{}

func NewAdapter() contract.GatewayProvider { return &adapter{} }

var (
	_ contract.GatewayProvider            = (*adapter)(nil)
	_ contract.GatewayCapturer            = (*adapter)(nil)
	_ contract.GatewayWebhooker           = (*adapter)(nil)
	_ contract.GatewayPaymentMethodLister = (*adapter)(nil)
)

func (a *adapter) Type() string { return providerType + ":" }

func (a *adapter) ValidateConfig(raw jsonmap.JSON, channelType string) error {
	if strings.TrimSpace(channelType) != "" && strings.ToLower(strings.TrimSpace(channelType)) != providerType {
		return fmt.Errorf("%w: unsupported channel type", contract.ErrGatewayUnsupportedChannel)
	}
	cfg, err := parseConfig(raw)
	if err != nil {
		return err
	}
	return validateConfig(cfg)
}

func (a *adapter) ListPaymentMethods(ctx context.Context, raw jsonmap.JSON) ([]contract.GatewayPaymentMethod, error) {
	cfg, err := parseConfig(raw)
	if err != nil {
		return nil, err
	}
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	var response struct {
		ApplicationID string `json:"applicationId"`
		Items         []struct {
			ChannelID string `json:"channelId"`
			Name      string `json:"name"`
			Provider  string `json:"provider"`
			Method    string `json:"method"`
		} `json:"items"`
	}
	if err := newAPIClient(cfg).request(ctx, http.MethodGet, "/api/v1/payment-methods", nil, &response); err != nil {
		return nil, err
	}
	if strings.TrimSpace(response.ApplicationID) != cfg.ApplicationID {
		return nil, fmt.Errorf("%w: application identity mismatch", contract.ErrGatewayResponseInvalid)
	}
	methods := make([]contract.GatewayPaymentMethod, 0, len(response.Items))
	for _, item := range response.Items {
		channelID, method := strings.TrimSpace(item.ChannelID), strings.TrimSpace(item.Method)
		if channelID == "" || method == "" {
			return nil, fmt.Errorf("%w: remote method is incomplete", contract.ErrGatewayResponseInvalid)
		}
		methods = append(methods, contract.GatewayPaymentMethod{
			ChannelID: channelID, Name: strings.TrimSpace(item.Name), Provider: strings.TrimSpace(item.Provider), Method: method,
		})
	}
	return methods, nil
}

func (a *adapter) CreatePayment(ctx context.Context, raw jsonmap.JSON, input contract.GatewayCreateInput) (*contract.GatewayCreateResult, error) {
	cfg, err := parseConfig(raw)
	if err != nil {
		return nil, err
	}
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	selected, err := selectedMethod(cfg.PaymentMethods, getString(input.Extra, "payment_method"))
	if err != nil {
		return nil, err
	}
	fenDecimal := input.Amount.Decimal.Mul(decimal.NewFromInt(100)).Round(0)
	if !fenDecimal.IsPositive() || !fenDecimal.Equal(fenDecimal.Truncate(0)) || !fenDecimal.LessThanOrEqual(decimal.NewFromInt(500000000)) {
		return nil, fmt.Errorf("%w: amount must be CNY fen", contract.ErrGatewayConfigInvalid)
	}
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency != "CNY" {
		return nil, fmt.Errorf("%w: only CNY is supported", contract.ErrGatewayConfigInvalid)
	}
	payload := map[string]interface{}{
		"merchantOrderNo": strings.TrimSpace(input.OrderNo),
		"channelId":       selected.ChannelID,
		"method":          selected.Method,
		"subject":         strings.TrimSpace(input.Subject),
		"amount":          fenDecimal.IntPart(),
		"currency":        "CNY",
	}
	if clientIP := publicClientIP(input.ClientIP); clientIP != "" {
		payload["clientIp"] = clientIP
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: create order payload is invalid", contract.ErrGatewayConfigInvalid)
	}
	var remote remoteOrder
	if err := newAPIClient(cfg).request(ctx, http.MethodPost, "/api/v1/orders", body, &remote); err != nil {
		return nil, err
	}
	if strings.TrimSpace(remote.ID) == "" || strings.TrimSpace(remote.CheckoutURL) == "" {
		return nil, fmt.Errorf("%w: create order response is incomplete", contract.ErrGatewayResponseInvalid)
	}
	checkoutURL, err := url.ParseRequestURI(remote.CheckoutURL)
	if err != nil || checkoutURL.Scheme != "https" || checkoutURL.Host == "" {
		return nil, fmt.Errorf("%w: checkout URL is invalid", contract.ErrGatewayResponseInvalid)
	}
	return &contract.GatewayCreateResult{
		ProviderRef:  strings.TrimSpace(remote.ID),
		RedirectURL:  strings.TrimSpace(remote.CheckoutURL),
		Payload:      jsonmap.JSON{"mistcraft_order_id": strings.TrimSpace(remote.ID), "mistcraft_status": strings.TrimSpace(remote.Status), "payment_method": contract.GatewayPaymentMethodKey(selected.ChannelID, selected.Method)},
		AmountSent:   input.Amount.Decimal.String(),
		CurrencySent: "CNY",
	}, nil
}

func (a *adapter) QueryPayment(ctx context.Context, raw jsonmap.JSON, providerRef string) (*contract.GatewayQueryResult, error) {
	cfg, err := parseConfig(raw)
	if err != nil {
		return nil, err
	}
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	providerRef = strings.TrimSpace(providerRef)
	if providerRef == "" || strings.ContainsAny(providerRef, "/?#") {
		return nil, fmt.Errorf("%w: remote order id is invalid", contract.ErrGatewayConfigInvalid)
	}
	target := "/api/v1/orders/" + url.PathEscape(providerRef) + "/query"
	body := []byte(`{}`)
	var remote remoteOrder
	if err := newAPIClient(cfg).request(ctx, http.MethodPost, target, body, &remote); err != nil {
		return nil, err
	}
	if strings.TrimSpace(remote.ID) != "" && strings.TrimSpace(remote.ID) != providerRef {
		return nil, fmt.Errorf("%w: queried order identity mismatch", contract.ErrGatewayResponseInvalid)
	}
	amount := amountFromFen(remote.PaidAmount)
	currency := strings.ToUpper(strings.TrimSpace(remote.ProviderCurrency))
	if currency == "" {
		currency = strings.ToUpper(strings.TrimSpace(remote.Currency))
	}
	return &contract.GatewayQueryResult{
		ProviderRef: providerRef,
		Status:      mapRemoteStatus(remote.Status, remote.PaidAt),
		Amount:      amount,
		Currency:    currency,
		PaidAt:      remote.PaidAt,
		Payload: jsonmap.JSON{
			"mistcraft_order_id": providerRef,
			"mistcraft_status":   strings.TrimSpace(remote.Status),
			"trade_no":           strings.TrimSpace(remote.TradeNo),
		},
	}, nil
}

func selectedMethod(methods []MethodConfig, key string) (*MethodConfig, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("%w: payment method is required", contract.ErrGatewayConfigInvalid)
	}
	for i := range methods {
		item := &methods[i]
		if contract.GatewayPaymentMethodKey(item.ChannelID, item.Method) == key {
			if !item.Enabled {
				return nil, fmt.Errorf("%w: payment method is disabled", contract.ErrGatewayConfigInvalid)
			}
			return item, nil
		}
	}
	return nil, fmt.Errorf("%w: payment method is not configured", contract.ErrGatewayConfigInvalid)
}

func getString(values map[string]interface{}, key string) string {
	value, _ := values[key].(string)
	return strings.TrimSpace(value)
}

func mapRemoteStatus(status string, paidAt *time.Time) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PAID":
		if paidAt != nil && !paidAt.IsZero() {
			return constants.PaymentStatusSuccess
		}
		return constants.PaymentStatusPending
	case "CLOSED", "EXPIRED":
		return constants.PaymentStatusExpired
	case "CANCELLED", "CANCELED", "FAILED", "REJECTED":
		return constants.PaymentStatusFailed
	default:
		return constants.PaymentStatusPending
	}
}

type remoteOrder struct {
	ID               string      `json:"id"`
	Status           string      `json:"status"`
	MerchantOrderNo  string      `json:"merchantOrderNo"`
	BusinessOrderNo  string      `json:"businessOrderNo"`
	ProviderCurrency string      `json:"providerCurrency"`
	Currency         string      `json:"currency"`
	ProviderAmount   json.Number `json:"providerAmount"`
	PaidAmount       json.Number `json:"paidAmount"`
	PaidAt           *time.Time  `json:"paidAt"`
	CheckoutURL      string      `json:"checkoutUrl"`
	TradeNo          string      `json:"tradeNo"`
}

func amountFromFen(fen json.Number) money.Amount {
	if strings.TrimSpace(fen.String()) == "" || fen.String() == "null" {
		return money.Amount{Decimal: decimal.Zero}
	}
	value, err := decimal.NewFromString(fen.String())
	if err != nil {
		return money.Amount{Decimal: decimal.Zero}
	}
	return money.Amount{Decimal: value.Div(decimal.NewFromInt(100))}
}

func parsePaidAt(value string) *time.Time {
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(value))
	if err != nil || parsed.IsZero() {
		return nil
	}
	return &parsed
}
