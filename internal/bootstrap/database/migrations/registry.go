package migrations

import (
	"gorm.io/gorm"
	"mistcraft.cn/mistcraft-store/internal/constants"
	"mistcraft.cn/mistcraft-store/internal/platform/database/gormdb"

	affiliatedomain "mistcraft.cn/mistcraft-store/internal/modules/affiliate/domain"
	apicredentialdomain "mistcraft.cn/mistcraft-store/internal/modules/apicredential/domain"
	auditlogdomain "mistcraft.cn/mistcraft-store/internal/modules/auditlog/domain"
	cardsecretdomain "mistcraft.cn/mistcraft-store/internal/modules/cardsecret/domain"
	cartdomain "mistcraft.cn/mistcraft-store/internal/modules/cart/domain"
	categorydomain "mistcraft.cn/mistcraft-store/internal/modules/catalog/category/domain"
	mappingdomain "mistcraft.cn/mistcraft-store/internal/modules/catalog/mapping/domain"
	productdomain "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/domain"
	channelclientdomain "mistcraft.cn/mistcraft-store/internal/modules/channelclient/domain"
	contentdomain "mistcraft.cn/mistcraft-store/internal/modules/content/domain"
	coupondomain "mistcraft.cn/mistcraft-store/internal/modules/coupon/domain"
	downstreamcallbackdomain "mistcraft.cn/mistcraft-store/internal/modules/downstreamcallback/domain"
	fulfillmentdomain "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/domain"
	giftcarddomain "mistcraft.cn/mistcraft-store/internal/modules/giftcard/domain"
	admindomain "mistcraft.cn/mistcraft-store/internal/modules/identity/admin/domain"
	adminapitokendomain "mistcraft.cn/mistcraft-store/internal/modules/identity/adminapitoken/domain"
	emailverificationdomain "mistcraft.cn/mistcraft-store/internal/modules/identity/emailverification/domain"
	externalidentitydomain "mistcraft.cn/mistcraft-store/internal/modules/identity/externalidentity/domain"
	invitecodedomain "mistcraft.cn/mistcraft-store/internal/modules/identity/invitecode/domain"
	userdomain "mistcraft.cn/mistcraft-store/internal/modules/identity/user/domain"
	memberleveldomain "mistcraft.cn/mistcraft-store/internal/modules/memberlevel/domain"
	notificationdomain "mistcraft.cn/mistcraft-store/internal/modules/notification/domain"
	orderdomain "mistcraft.cn/mistcraft-store/internal/modules/order/domain"
	orderriskcontract "mistcraft.cn/mistcraft-store/internal/modules/orderrisk/contract"
	orderriskdomain "mistcraft.cn/mistcraft-store/internal/modules/orderrisk/domain"
	paymentdomain "mistcraft.cn/mistcraft-store/internal/modules/payment/domain"
	procurementdomain "mistcraft.cn/mistcraft-store/internal/modules/procurement/domain"
	promotiondomain "mistcraft.cn/mistcraft-store/internal/modules/promotion/domain"
	reconciliationdomain "mistcraft.cn/mistcraft-store/internal/modules/reconciliation/domain"
	resellerstore "mistcraft.cn/mistcraft-store/internal/modules/reseller/infrastructure/gormstore"
	settingsstore "mistcraft.cn/mistcraft-store/internal/modules/settings/infrastructure/gormstore"
	siteconnectiondomain "mistcraft.cn/mistcraft-store/internal/modules/siteconnection/domain"
	broadcastdomain "mistcraft.cn/mistcraft-store/internal/modules/telegram/broadcast/domain"
	walletdomain "mistcraft.cn/mistcraft-store/internal/modules/wallet/domain"
)

// AutoMigrate owns the application-wide schema registry and ordered data migrations.
func AutoMigrate() error {
	db := gormdb.DB
	if err := db.AutoMigrate(
		&admindomain.Admin{},
		&adminapitokendomain.Token{},
		&userdomain.User{},
		&externalidentitydomain.Identity{},
		&invitecodedomain.InviteCode{},
		&affiliatedomain.Profile{},
		&affiliatedomain.Click{},
		&affiliatedomain.Commission{},
		&affiliatedomain.WithdrawRequest{},
		&walletdomain.Account{},
		&walletdomain.Transaction{},
		&walletdomain.RechargeOrder{},
		&auditlogdomain.UserLoginLog{},
		&auditlogdomain.AuthzAuditLog{},
		&notificationdomain.NotificationLog{},
		&auditlogdomain.AdminLoginLog{},
		&emailverificationdomain.Code{},
		&orderdomain.Order{},
		&orderdomain.OrderItem{},
		&orderdomain.OrderRefundRecord{},
		&orderriskdomain.LockKey{},
		&cartdomain.Item{},
		&paymentdomain.PaymentChannel{},
		&paymentdomain.Payment{},
		&cardsecretdomain.Secret{},
		&cardsecretdomain.Batch{},
		&giftcarddomain.GiftCard{},
		&giftcarddomain.GiftCardBatch{},
		&fulfillmentdomain.Fulfillment{},
		&coupondomain.Coupon{},
		&coupondomain.CouponUsage{},
		&promotiondomain.Promotion{},
		&categorydomain.Category{},
		&productdomain.Product{},
		&productdomain.ProductSKU{},
		&contentdomain.Post{},
		&contentdomain.PostProduct{},
		&contentdomain.PostCategory{},
		&contentdomain.Banner{},
		&settingsstore.SettingRecord{},
		&apicredentialdomain.ApiCredential{},
		&siteconnectiondomain.Connection{},
		&mappingdomain.Mapping{},
		&mappingdomain.SKUMapping{},
		&procurementdomain.Order{},
		&downstreamcallbackdomain.OrderRef{},
		&reconciliationdomain.Job{},
		&reconciliationdomain.Item{},
		&channelclientdomain.Client{},
		&broadcastdomain.Broadcast{},
		&memberleveldomain.MemberLevel{},
		&memberleveldomain.MemberLevelPrice{},
		&memberleveldomain.UserProductPrice{},
		&contentdomain.Media{},
	); err != nil {
		return err
	}

	if err := ensureUserOAuthIdentityUserProviderUniqueIndex(); err != nil {
		return err
	}
	if err := backfillPendingOrderRiskIPs(db); err != nil {
		return err
	}
	if err := resellerstore.Migrate(db); err != nil {
		return err
	}
	if err := migrateCartSKUUniqueIndex(); err != nil {
		return err
	}
	if err := ensureProductSKUMigration(); err != nil {
		return err
	}
	if err := ensureManualStockRemainingMigration(); err != nil {
		return err
	}
	if err := ensureCategoryParentMigration(); err != nil {
		return err
	}
	if err := ensurePaymentProviderBepusdtRenameMigration(); err != nil {
		return err
	}
	if err := ensurePaymentChannelBepusdtConfigMigration(); err != nil {
		return err
	}
	if err := ensurePaymentFeePolicyMigration(); err != nil {
		return err
	}
	if err := ensureOrderRefundPaymentFeeMigration(); err != nil {
		return err
	}
	if err := ensureOrderItemOriginalPriceMigration(); err != nil {
		return err
	}
	if err := ensureProductAffiliateRateMigration(); err != nil {
		return err
	}
	if err := ensureCartForeignKeyConstraints(); err != nil {
		return err
	}
	if err := ensureProcurementOrderForeignKeyConstraint(); err != nil {
		return err
	}
	if db.Migrator().HasColumn(&productdomain.Product{}, "price_currency") {
		if err := db.Migrator().DropColumn(&productdomain.Product{}, "price_currency"); err != nil {
			return err
		}
	}
	return nil
}

// backfillPendingOrderRiskIPs 只迁移仍可能占用库存的在途订单，避免启动时扫描全部历史订单。
func backfillPendingOrderRiskIPs(db *gorm.DB) error {
	type orderIPRow struct {
		ID       uint
		ClientIP string
	}
	var rows []orderIPRow
	if err := db.Model(&orderdomain.Order{}).
		Select("id", "client_ip").
		Where("deleted_at IS NULL AND status = ? AND (risk_ip IS NULL OR risk_ip = '') AND client_ip <> ''", constants.OrderStatusPendingPayment).
		Find(&rows).Error; err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, row := range rows {
			riskIP := orderriskcontract.NormalizeRiskIP(row.ClientIP)
			if riskIP == "" {
				continue
			}
			if err := tx.Model(&orderdomain.Order{}).
				Where("id = ? AND (risk_ip IS NULL OR risk_ip = '')", row.ID).
				UpdateColumn("risk_ip", riskIP).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
