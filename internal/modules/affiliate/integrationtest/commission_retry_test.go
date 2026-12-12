package integrationtest

import (
	"testing"

	productdomain "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/domain"
	orderdomain "mistcraft.cn/mistcraft-store/internal/modules/order/domain"

	affiliateapp "mistcraft.cn/mistcraft-store/internal/modules/affiliate/application"
	affiliatedomain "mistcraft.cn/mistcraft-store/internal/modules/affiliate/domain"
	affiliategormstore "mistcraft.cn/mistcraft-store/internal/modules/affiliate/infrastructure/gormstore"
	userstore "mistcraft.cn/mistcraft-store/internal/modules/identity/user/infrastructure/gormstore"

	settingsapp "mistcraft.cn/mistcraft-store/internal/modules/settings/application"
	settingsintegration "mistcraft.cn/mistcraft-store/internal/modules/settings/schema/integration"
	"mistcraft.cn/mistcraft-store/internal/testkit/memorysettings"

	"github.com/shopspring/decimal"
	"mistcraft.cn/mistcraft-store/internal/constants"
	"mistcraft.cn/mistcraft-store/internal/shared/money"
)

type staticOrderReader struct{ order *orderdomain.Order }

func (r staticOrderReader) GetByID(uint) (*orderdomain.Order, error) { return r.order, nil }

type staticProductReader struct{}

func (staticProductReader) ListByIDs([]uint) ([]productdomain.Product, error) {
	return []productdomain.Product{{ID: 1}}, nil
}

// 佣金重试任务晚于退款执行时，退款流程已找不到佣金可冲销，重试不能再生成佣金。
func TestHandleOrderPaidSkipsRefundedOrder(t *testing.T) {
	for _, tc := range []struct {
		status string
		want   bool
	}{
		{constants.OrderStatusPaid, true},
		{constants.OrderStatusRefunded, false},
	} {
		t.Run(tc.status, func(t *testing.T) {
			_, db, _ := setupAffiliateServiceTest(t)
			if err := db.AutoMigrate(&affiliatedomain.Commission{}); err != nil {
				t.Fatalf("migrate commission: %v", err)
			}
			promoter := createAffiliateTestUser(t, db, "promoter@example.com")
			profile := createAffiliateTestProfile(t, db, promoter.ID, "PROMO1", constants.AffiliateProfileStatusActive)

			order := &orderdomain.Order{
				ID: 10, UserID: promoter.ID + 1, Status: tc.status, AffiliateProfileID: &profile.ID,
				Items: []orderdomain.OrderItem{{ProductID: 1, TotalPrice: money.FromDecimal(decimal.NewFromInt(100))}},
			}
			store := affiliategormstore.New(db)
			settings := settingsapp.NewService(memorysettings.New())
			if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{Enabled: true, CommissionRate: 20}); err != nil {
				t.Fatalf("init affiliate setting: %v", err)
			}
			svc := affiliateapp.NewService(store, userstore.New(db), staticOrderReader{order}, staticProductReader{}, nil, settings)
			if err := svc.HandleOrderPaid(order.ID); err != nil {
				t.Fatalf("HandleOrderPaid: %v", err)
			}
			got, err := store.GetCommissionByOrderAndProfile(order.ID, profile.ID, constants.AffiliateCommissionTypeOrder)
			if err != nil {
				t.Fatalf("load commission: %v", err)
			}
			if (got != nil) != tc.want {
				t.Fatalf("status %s: commission created=%v, want %v", tc.status, got != nil, tc.want)
			}
		})
	}
}
