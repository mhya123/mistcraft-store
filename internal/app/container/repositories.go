package container

import (
	"fmt"

	affiliategormstore "mistcraft.cn/mistcraft-store/internal/modules/affiliate/infrastructure/gormstore"
	apicredentialgormstore "mistcraft.cn/mistcraft-store/internal/modules/apicredential/infrastructure/gormstore"
	auditloggormstore "mistcraft.cn/mistcraft-store/internal/modules/auditlog/infrastructure/gormstore"
	cardsecretgormstore "mistcraft.cn/mistcraft-store/internal/modules/cardsecret/infrastructure/gormstore"
	cartgormstore "mistcraft.cn/mistcraft-store/internal/modules/cart/infrastructure/gormstore"
	categorygormstore "mistcraft.cn/mistcraft-store/internal/modules/catalog/category/infrastructure/gormstore"
	mappinggormstore "mistcraft.cn/mistcraft-store/internal/modules/catalog/mapping/infrastructure/gormstore"
	productgormstore "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/store/gormstore"
	channelclientstore "mistcraft.cn/mistcraft-store/internal/modules/channelclient/infrastructure/gormstore"
	coupongormstore "mistcraft.cn/mistcraft-store/internal/modules/coupon/infrastructure/gormstore"
	dashboardgormstore "mistcraft.cn/mistcraft-store/internal/modules/dashboard/infrastructure/gormstore"
	downstreamcallbackgormstore "mistcraft.cn/mistcraft-store/internal/modules/downstreamcallback/infrastructure/gormstore"
	fulfillmentgormstore "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/infrastructure/gormstore"
	giftcardgormstore "mistcraft.cn/mistcraft-store/internal/modules/giftcard/infrastructure/gormstore"
	adminstore "mistcraft.cn/mistcraft-store/internal/modules/identity/admin/infrastructure/gormstore"
	adminapitokenstore "mistcraft.cn/mistcraft-store/internal/modules/identity/adminapitoken/infrastructure/gormstore"
	emailverificationstore "mistcraft.cn/mistcraft-store/internal/modules/identity/emailverification/infrastructure/gormstore"
	externalidentitystore "mistcraft.cn/mistcraft-store/internal/modules/identity/externalidentity/infrastructure/gormstore"
	userstore "mistcraft.cn/mistcraft-store/internal/modules/identity/user/infrastructure/gormstore"
	memberlevelgormstore "mistcraft.cn/mistcraft-store/internal/modules/memberlevel/infrastructure/gormstore"
	notificationgormstore "mistcraft.cn/mistcraft-store/internal/modules/notification/infrastructure/gormstore"
	ordergormstore "mistcraft.cn/mistcraft-store/internal/modules/order/infrastructure/gormstore"
	paymentgormstore "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gormstore"
	procurementgormstore "mistcraft.cn/mistcraft-store/internal/modules/procurement/infrastructure/gormstore"
	promotiongormstore "mistcraft.cn/mistcraft-store/internal/modules/promotion/infrastructure/gormstore"
	reconciliationgormstore "mistcraft.cn/mistcraft-store/internal/modules/reconciliation/infrastructure/gormstore"
	resellergormstore "mistcraft.cn/mistcraft-store/internal/modules/reseller/infrastructure/gormstore"
	settingsstore "mistcraft.cn/mistcraft-store/internal/modules/settings/infrastructure/gormstore"
	siteconnectiongormstore "mistcraft.cn/mistcraft-store/internal/modules/siteconnection/infrastructure/gormstore"
	broadcaststore "mistcraft.cn/mistcraft-store/internal/modules/telegram/broadcast/infrastructure/gormstore"
	walletgormstore "mistcraft.cn/mistcraft-store/internal/modules/wallet/infrastructure/gormstore"
	"mistcraft.cn/mistcraft-store/internal/platform/database/gormdb"
)

func (c *Container) initRepositories() error {
	db := gormdb.DB
	c.AdminStore = adminstore.New(db)
	c.AdminAPITokenStore = adminapitokenstore.New(db)
	c.UserStore = userstore.New(db)
	c.ExternalIdentityStore = externalidentitystore.New(db)
	c.EmailVerificationStore = emailverificationstore.New(db)
	orderStore := ordergormstore.New(db, c.Config.App.SecretKey)
	if _, err := orderStore.BackfillGuestCredentialHashes(); err != nil {
		return fmt.Errorf("backfill guest order credentials: %w", err)
	}
	c.OrderStore = orderStore
	c.PaymentStore = paymentgormstore.New(db, c.Config.App.SecretKey)
	c.PaymentChannelStore = paymentgormstore.NewChannelStore(db)
	c.CardSecretRepo = cardsecretgormstore.New(db)
	c.CardSecretBatchRepo = cardsecretgormstore.NewBatch(db)
	c.GiftCardRepo = giftcardgormstore.New(db)
	c.FulfillmentStore = fulfillmentgormstore.New(db)
	c.ProductRepo = productgormstore.NewProductStore(db)
	c.ProductSKURepo = productgormstore.NewSKUStore(db)
	c.CartRepo = cartgormstore.New(db)
	c.CouponRepo = coupongormstore.New(db)
	c.CouponUsageRepo = coupongormstore.NewUsageStore(db)
	c.PromotionRepo = promotiongormstore.New(db)
	c.WalletRepo = walletgormstore.New(db)
	c.CategoryRepo = categorygormstore.NewCategoryStore(db)
	c.SettingRepo = settingsstore.New(db)
	c.UserLoginLogRepo = auditloggormstore.NewUserLoginStore(db)
	c.AuthzAuditLogRepo = auditloggormstore.NewAuthzStore(db)
	c.NotificationLogRepo = notificationgormstore.NewLogStore(db)
	c.AdminLoginLogRepo = auditloggormstore.NewAdminLoginStore(db)
	c.DashboardRepo = dashboardgormstore.New(db)
	c.AffiliateRepo = affiliategormstore.New(db)
	c.ResellerStore = resellergormstore.New(db)
	c.ApiCredentialRepo = apicredentialgormstore.New(db)
	c.SiteConnectionRepo = siteconnectiongormstore.New(db)
	c.ProductMappingRepo = mappinggormstore.NewMappingStore(db)
	c.SKUMappingRepo = mappinggormstore.NewSKUMappingStore(db)
	c.ProcurementOrderRepo = procurementgormstore.New(db)
	c.DownstreamOrderRefRepo = downstreamcallbackgormstore.New(db)
	c.ReconciliationJobRepo = reconciliationgormstore.NewJobStore(db)
	c.ReconciliationItemRepo = reconciliationgormstore.NewItemStore(db)
	c.ChannelClientStore = channelclientstore.New(db)
	c.TelegramBroadcastRepo = broadcaststore.New(db)
	c.MemberLevelRepo = memberlevelgormstore.NewLevelStore(db)
	c.MemberLevelPriceRepo = memberlevelgormstore.NewPriceStore(db)
	c.UserProductPriceRepo = memberlevelgormstore.NewUserPriceStore(db)
	c.MemberLevelUserRepo = memberlevelgormstore.NewUserStore(db)
	return nil
}
