package application

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"mistcraft.cn/mistcraft-store/internal/constants"
	paymentcontract "mistcraft.cn/mistcraft-store/internal/modules/payment/contract"
	paymentdomain "mistcraft.cn/mistcraft-store/internal/modules/payment/domain"
	"mistcraft.cn/mistcraft-store/internal/shared/jsonmap"
)

// ListMistcraftPaymentMethods reads the provider's live method catalog.
func (s *PaymentService) ListMistcraftPaymentMethods(ctx context.Context, config map[string]interface{}) ([]paymentcontract.GatewayPaymentMethod, error) {
	if s == nil || s.paymentProviderRegistry == nil {
		return nil, ErrPaymentProviderNotSupported
	}
	provider, ok := s.paymentProviderRegistry.Lookup(constants.PaymentProviderMistcraft, constants.PaymentProviderMistcraft)
	if !ok {
		return nil, ErrPaymentProviderNotSupported
	}
	lister, ok := provider.(paymentcontract.GatewayPaymentMethodLister)
	if !ok {
		return nil, ErrPaymentProviderNotSupported
	}
	methods, err := lister.ListPaymentMethods(ctx, jsonmap.JSON(config))
	if err != nil {
		return nil, mapProviderErrorToService(err)
	}
	return methods, nil
}

func validatePaymentMethodForChannel(channel *paymentdomain.PaymentChannel, paymentMethod string) error {
	if channel == nil || strings.ToLower(strings.TrimSpace(channel.ProviderType)) != constants.PaymentProviderMistcraft {
		return nil
	}
	paymentMethod = strings.TrimSpace(paymentMethod)
	if paymentMethod == "" {
		return ErrPaymentInvalid
	}
	items, ok := channel.ConfigJSON["payment_methods"]
	if !ok || items == nil {
		return ErrPaymentInvalid
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return ErrPaymentInvalid
	}
	var configured []struct {
		ChannelID string `json:"channel_id"`
		Method    string `json:"method"`
		Enabled   bool   `json:"enabled"`
	}
	if err := json.Unmarshal(encoded, &configured); err != nil {
		return ErrPaymentInvalid
	}
	for _, item := range configured {
		if paymentcontract.GatewayPaymentMethodKey(item.ChannelID, item.Method) == paymentMethod && item.Enabled {
			return nil
		}
	}
	return ErrPaymentInvalid
}

func publicMistcraftPaymentMethods(config jsonmap.JSON) []map[string]interface{} {
	encoded, err := json.Marshal(config["payment_methods"])
	if err != nil {
		return nil
	}
	var configured []struct {
		ChannelID string `json:"channel_id"`
		Method    string `json:"method"`
		Name      string `json:"name"`
		Icon      string `json:"icon"`
		SortOrder int    `json:"sort_order"`
		Enabled   bool   `json:"enabled"`
	}
	if err := json.Unmarshal(encoded, &configured); err != nil {
		return nil
	}
	sort.SliceStable(configured, func(i, j int) bool {
		if configured[i].SortOrder == configured[j].SortOrder {
			return paymentcontract.GatewayPaymentMethodKey(configured[i].ChannelID, configured[i].Method) < paymentcontract.GatewayPaymentMethodKey(configured[j].ChannelID, configured[j].Method)
		}
		return configured[i].SortOrder < configured[j].SortOrder
	})
	methods := make([]map[string]interface{}, 0, len(configured))
	for _, item := range configured {
		channelID, method := strings.TrimSpace(item.ChannelID), strings.TrimSpace(item.Method)
		if !item.Enabled || channelID == "" || method == "" {
			continue
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = method
		}
		publicItem := map[string]interface{}{
			"id":         paymentcontract.GatewayPaymentMethodKey(channelID, method),
			"channel_id": channelID,
			"method":     method,
			"name":       name,
		}
		if icon := strings.TrimSpace(item.Icon); icon != "" {
			publicItem["icon"] = icon
		}
		methods = append(methods, publicItem)
	}
	return methods
}
