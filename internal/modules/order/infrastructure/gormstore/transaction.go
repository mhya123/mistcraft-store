package gormstore

import (
	"strings"
	"time"

	paymentdomain "mistcraft.cn/mistcraft-store/internal/modules/payment/domain"

	affiliatecontract "mistcraft.cn/mistcraft-store/internal/modules/affiliate/contract"
	affiliategormstore "mistcraft.cn/mistcraft-store/internal/modules/affiliate/infrastructure/gormstore"
	cardsecretcontract "mistcraft.cn/mistcraft-store/internal/modules/cardsecret/contract"
	cardsecretgormstore "mistcraft.cn/mistcraft-store/internal/modules/cardsecret/infrastructure/gormstore"
	productcontract "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/contract"
	productgormstore "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/store/gormstore"
	couponcontract "mistcraft.cn/mistcraft-store/internal/modules/coupon/contract"
	coupongormstore "mistcraft.cn/mistcraft-store/internal/modules/coupon/infrastructure/gormstore"
	fulfillmentcontract "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/contract"
	fulfillmentgormstore "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/infrastructure/gormstore"
	ordercontract "mistcraft.cn/mistcraft-store/internal/modules/order/contract"
	resellercontract "mistcraft.cn/mistcraft-store/internal/modules/reseller/contract"
	resellergormstore "mistcraft.cn/mistcraft-store/internal/modules/reseller/infrastructure/gormstore"
	walletcontract "mistcraft.cn/mistcraft-store/internal/modules/wallet/contract"
	walletgormstore "mistcraft.cn/mistcraft-store/internal/modules/wallet/infrastructure/gormstore"

	"mistcraft.cn/mistcraft-store/internal/constants"

	"gorm.io/gorm"
)

type transaction struct {
	db                    *gorm.DB
	guestCredentialSecret []byte
}

// BindTx 将订单查询绑定到调用方事务，并保留访客凭据配置。
func (s *Store) BindTx(tx *gorm.DB) ordercontract.Store {
	if tx == nil {
		return s
	}
	return &Store{db: tx, guestCredentialSecret: s.guestCredentialSecret}
}

var _ ordercontract.Transaction = transaction{}

// UseTransaction 把调用方已打开的数据库事务适配为订单工作单元。
// 跨领域工作流通过该入口保持同库原子性，同时不把 GORM 暴露给订单应用层。
func UseTransaction(tx *gorm.DB, guestCredentialSecret string) ordercontract.Transaction {
	if tx == nil {
		return nil
	}
	secret := []byte(strings.TrimSpace(guestCredentialSecret))
	if len(secret) == 0 {
		panic("order transaction: guest credential secret is required")
	}
	return useTransaction(tx, secret)
}

func useTransaction(tx *gorm.DB, guestCredentialSecret []byte) ordercontract.Transaction {
	if tx == nil {
		return nil
	}
	return transaction{db: tx, guestCredentialSecret: guestCredentialSecret}
}

func (tx transaction) Orders() ordercontract.Store {
	return &Store{db: tx.db, guestCredentialSecret: tx.guestCredentialSecret}
}

func (tx transaction) Products() productcontract.Repository {
	return productgormstore.NewProductStore(tx.db)
}

func (tx transaction) ProductSKUs() productcontract.SKURepository {
	return productgormstore.NewSKUStore(tx.db)
}

func (tx transaction) CardSecrets() cardsecretcontract.Repository {
	return cardsecretgormstore.New(tx.db)
}

func (tx transaction) Coupons() couponcontract.Repository {
	return coupongormstore.New(tx.db)
}

func (tx transaction) CouponUsages() couponcontract.UsageRepository {
	return coupongormstore.NewUsageStore(tx.db)
}

func (tx transaction) Fulfillments() fulfillmentcontract.Store {
	return fulfillmentgormstore.New(tx.db)
}

func (tx transaction) Wallets() walletcontract.Transaction {
	return walletgormstore.UseTransaction(tx.db)
}

func (tx transaction) Affiliates() affiliatecontract.Store {
	return affiliategormstore.New(tx.db)
}

func (tx transaction) ResellerOrders() ordercontract.ResellerOrderStore {
	return resellergormstore.New(tx.db)
}

func (tx transaction) ResellerAccounting() resellercontract.AccountingLedgerStore {
	return resellergormstore.New(tx.db)
}

func (tx transaction) ExpirePendingPaymentsByOrderIDs(orderIDs []uint, expiredAt time.Time) (int64, error) {
	if len(orderIDs) == 0 {
		return 0, nil
	}
	result := tx.db.Model(&paymentdomain.Payment{}).
		Where("deleted_at IS NULL AND order_id IN ? AND status IN ?", orderIDs, []string{constants.PaymentStatusInitiated, constants.PaymentStatusPending}).
		Updates(map[string]interface{}{
			"status":     constants.PaymentStatusExpired,
			"expired_at": expiredAt,
			"updated_at": expiredAt,
		})
	return result.RowsAffected, result.Error
}

func (s *Store) WithinTransaction(fn func(ordercontract.Transaction) error) error {
	if fn == nil {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return fn(useTransaction(tx, s.guestCredentialSecret))
	})
}
