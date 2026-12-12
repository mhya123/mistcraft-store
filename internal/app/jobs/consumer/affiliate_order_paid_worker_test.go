package consumer

import (
	"context"
	"testing"

	affiliateapp "mistcraft.cn/mistcraft-store/internal/modules/affiliate/application"
	affiliatedomain "mistcraft.cn/mistcraft-store/internal/modules/affiliate/domain"
	affiliategormstore "mistcraft.cn/mistcraft-store/internal/modules/affiliate/infrastructure/gormstore"
	productdomain "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/domain"
	orderdomain "mistcraft.cn/mistcraft-store/internal/modules/order/domain"
	settingsapp "mistcraft.cn/mistcraft-store/internal/modules/settings/application"
	settingsintegration "mistcraft.cn/mistcraft-store/internal/modules/settings/schema/integration"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"mistcraft.cn/mistcraft-store/internal/app/container"
	"mistcraft.cn/mistcraft-store/internal/constants"
	"mistcraft.cn/mistcraft-store/internal/queue"
	"mistcraft.cn/mistcraft-store/internal/shared/money"
	"mistcraft.cn/mistcraft-store/internal/testkit/memorysettings"
)

type affiliateWorkerOrders struct{ order *orderdomain.Order }

func (r affiliateWorkerOrders) GetByID(uint) (*orderdomain.Order, error) { return r.order, nil }

type affiliateWorkerProducts struct{}

func (affiliateWorkerProducts) ListByIDs([]uint) ([]productdomain.Product, error) {
	return []productdomain.Product{{ID: 1}}, nil
}

// 支付时佣金创建失败投递的重试任务，消费后应补上佣金。
func TestAffiliateOrderPaidWorkerCreatesCommission(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:affiliate_order_paid_worker?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db failed: %v", err)
	}
	if err := db.AutoMigrate(&affiliatedomain.Profile{}, &affiliatedomain.Commission{}); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}
	profile := affiliatedomain.Profile{UserID: 1, AffiliateCode: "WORKER1", Status: constants.AffiliateProfileStatusActive}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatalf("seed profile failed: %v", err)
	}
	settings := settingsapp.NewService(memorysettings.New())
	if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{Enabled: true, CommissionRate: 10}); err != nil {
		t.Fatalf("init affiliate setting failed: %v", err)
	}
	order := &orderdomain.Order{
		ID: 42, UserID: 2, Status: constants.OrderStatusPaid, AffiliateProfileID: &profile.ID,
		Items: []orderdomain.OrderItem{{ProductID: 1, TotalPrice: money.FromDecimal(decimal.NewFromInt(100))}},
	}
	store := affiliategormstore.New(db)
	c := New(&container.Container{
		AffiliateService: affiliateapp.NewService(store, nil, affiliateWorkerOrders{order}, affiliateWorkerProducts{}, nil, settings),
	})

	task, err := queue.NewAffiliateOrderPaidTask(queue.AffiliateOrderPaidPayload{OrderID: order.ID})
	if err != nil {
		t.Fatalf("build task failed: %v", err)
	}
	if err := c.handleAffiliateOrderPaid(context.Background(), task); err != nil {
		t.Fatalf("worker handler failed: %v", err)
	}
	got, err := store.GetCommissionByOrderAndProfile(order.ID, profile.ID, constants.AffiliateCommissionTypeOrder)
	if err != nil || got == nil {
		t.Fatalf("expected commission created, got %+v err=%v", got, err)
	}
}
