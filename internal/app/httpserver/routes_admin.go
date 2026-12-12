package httpserver

import (
	"mistcraft.cn/mistcraft-store/internal/app/container"
	"mistcraft.cn/mistcraft-store/internal/app/httpserver/middleware"
	adminapitokenbootstrap "mistcraft.cn/mistcraft-store/internal/bootstrap/adminapitoken"
	affiliatebootstrap "mistcraft.cn/mistcraft-store/internal/bootstrap/affiliate"
	settingsbootstrap "mistcraft.cn/mistcraft-store/internal/bootstrap/settingshttp"
	"mistcraft.cn/mistcraft-store/internal/config"
	adproxytransport "mistcraft.cn/mistcraft-store/internal/modules/adproxy/transport/http"
	affiliatetransport "mistcraft.cn/mistcraft-store/internal/modules/affiliate/transport/http"
	apicredentialtransport "mistcraft.cn/mistcraft-store/internal/modules/apicredential/transport/http"
	auditlogtransport "mistcraft.cn/mistcraft-store/internal/modules/auditlog/transport/http"
	cardsecrettransport "mistcraft.cn/mistcraft-store/internal/modules/cardsecret/transport/http"
	categoryhttp "mistcraft.cn/mistcraft-store/internal/modules/catalog/category/transport/http"
	mappinghttp "mistcraft.cn/mistcraft-store/internal/modules/catalog/mapping/transport/http"
	producthttp "mistcraft.cn/mistcraft-store/internal/modules/catalog/product/transport/http"
	channelclienthttp "mistcraft.cn/mistcraft-store/internal/modules/channelclient/transport/http"
	compliancetransport "mistcraft.cn/mistcraft-store/internal/modules/compliance/transport/http"
	contenttransport "mistcraft.cn/mistcraft-store/internal/modules/content/transport/http"
	coupontransport "mistcraft.cn/mistcraft-store/internal/modules/coupon/transport/http"
	dashboardtransport "mistcraft.cn/mistcraft-store/internal/modules/dashboard/transport/http"
	fulfillmenttransport "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/transport/http"
	giftcardtransport "mistcraft.cn/mistcraft-store/internal/modules/giftcard/transport/http"
	adminapitokentransport "mistcraft.cn/mistcraft-store/internal/modules/identity/adminapitoken/transport/http"
	adminauthtransport "mistcraft.cn/mistcraft-store/internal/modules/identity/adminauth/transport/http"
	adminauthztransport "mistcraft.cn/mistcraft-store/internal/modules/identity/adminauthorization/transport/http"
	invitecodetransport "mistcraft.cn/mistcraft-store/internal/modules/identity/invitecode/transport/http"
	adminusertransport "mistcraft.cn/mistcraft-store/internal/modules/identity/user/transport/http/admin"
	memberleveltransport "mistcraft.cn/mistcraft-store/internal/modules/memberlevel/transport/http"
	notificationtransport "mistcraft.cn/mistcraft-store/internal/modules/notification/transport/http"
	ordertransport "mistcraft.cn/mistcraft-store/internal/modules/order/transport/http"
	paymenttransport "mistcraft.cn/mistcraft-store/internal/modules/payment/transport/http"
	procurementtransport "mistcraft.cn/mistcraft-store/internal/modules/procurement/transport/http"
	promotiontransport "mistcraft.cn/mistcraft-store/internal/modules/promotion/transport/http"
	reconciliationtransport "mistcraft.cn/mistcraft-store/internal/modules/reconciliation/transport/http"
	resellertransport "mistcraft.cn/mistcraft-store/internal/modules/reseller/transport/http/admin"
	settingstransport "mistcraft.cn/mistcraft-store/internal/modules/settings/transport/http"
	siteconnectiontransport "mistcraft.cn/mistcraft-store/internal/modules/siteconnection/transport/http"
	broadcasthttp "mistcraft.cn/mistcraft-store/internal/modules/telegram/broadcast/transport/http"
	uploadtransport "mistcraft.cn/mistcraft-store/internal/modules/upload/transport/http"
	wallettransport "mistcraft.cn/mistcraft-store/internal/modules/wallet/transport/http"
	"mistcraft.cn/mistcraft-store/internal/platform/http/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func registerAdminRoutes(
	engine *gin.Engine,
	apiV1 *gin.RouterGroup,
	cfg *config.Config,
	c *container.Container,
	adminLoginHandler *adminauthtransport.AdminLoginHandler,
	admin2FAHandler *adminauthtransport.Admin2FAHandler,
	adminUser2FAHandler *adminauthtransport.AdminUser2FAHandler,
	adminUserHandler *adminusertransport.AdminHandler,
	adminAuthzHandler *adminauthztransport.AdminHandler,
	adminFulfillmentHandler *fulfillmenttransport.AdminHandler,
	adminOrderHandler *ordertransport.AdminHandler,
	adminOrderRefundHandler *ordertransport.AdminRefundHandler,
	adminContentHandler *contenttransport.AdminHandler,
	adminDashboardHandler *dashboardtransport.AdminHandler,
	adminMemberLevelHandler *memberleveltransport.AdminHandler,
	adminApiCredentialHandler *apicredentialtransport.AdminHandler,
	adminAuditLogHandler *auditlogtransport.AdminHandler,
	adminCardSecretHandler *cardsecrettransport.AdminHandler,
	adminCatalogCategoryHandler *categoryhttp.AdminCategoryHandler,
	adminCatalogProductHandler *producthttp.AdminProductHandler,
	adminCatalogProductMappingHandler *mappinghttp.AdminHandler,
	adminCouponHandler *coupontransport.AdminHandler,
	adminGiftCardHandler *giftcardtransport.AdminHandler,
	adminPromotionHandler *promotiontransport.AdminHandler,
	adminNotificationHandler *notificationtransport.AdminHandler,
	adminProcurementHandler *procurementtransport.AdminHandler,
	adminResellerManagementHandler *resellertransport.AdminManagementHandler,
	adminResellerProfileDetailHandler *resellertransport.AdminProfileDetailHandler,
	adminResellerSiteConfigHandler *resellertransport.AdminSiteConfigHandler,
	adminResellerProductSettingHandler *resellertransport.AdminProductSettingHandler,
	adminResellerOperationsHandler *resellertransport.AdminOperationsHandler,
	adminResellerFinanceHandler *resellertransport.AdminFinanceHandler,
	adminSettingsHandler *settingstransport.AdminHandler,
	adminWalletHandler *wallettransport.AdminHandler,
	adminPaymentHandler *paymenttransport.AdminHandler,
	adminPaymentChannelHandler *paymenttransport.AdminChannelHandler,
	redisClient *redis.Client,
	adminLoginRule middleware.RateLimitRule,
) {
	admin := apiV1.Group("/admin")

	// 登录接口（无需鉴权）
	adminauthtransport.RegisterAdminLoginAuthRoutes(admin, adminLoginHandler, middleware.RateLimitMiddleware(redisClient, adminLoginRule, middleware.KeyByIP))
	adminauthtransport.RegisterAdmin2FAAuthRoutes(admin, admin2FAHandler, middleware.RateLimitMiddleware(redisClient, adminLoginRule, middleware.KeyByIP))

	// 需要鉴权的接口
	admin.Use(middleware.AdminAPITokenRateLimit(redisClient, cfg.Security.AdminAPIRateLimit, false))
	authorized := admin.Use(middleware.JWTAuthMiddleware(cfg.JWT.SecretKey, c.AdminStore,
		middleware.AdminAPITokenAuthentication(c.AdminAPITokenService, c.AuthzAuditService)),
		middleware.AdminAPITokenRateLimit(redisClient, cfg.Security.AdminAPIRateLimit, true),
		middleware.AdminRBACMiddleware(c.AuthzService),
		middleware.AdminAPITokenAccess(c.ComplianceService),
	)
	// 支付/财务相关受保护子组：未确认合规声明时拦截
	// 注：admin.Use(...) 已 mutate admin 自身，新 Group 继承 JWT + RBAC 中间件
	paymentProtected := admin.Group("", middleware.PaymentComplianceRequired(c.ComplianceService))

	// 合规声明
	compliancetransport.RegisterAdminRoutes(authorized, compliancetransport.NewAdminHandler(c.ComplianceService))

	// 仪表盘
	dashboardtransport.RegisterAdminRoutes(authorized, adminDashboardHandler)

	// 广告代理
	adproxytransport.RegisterAdminRoutes(authorized, adproxytransport.NewAdminHandler(c.AdProxyService))

	// 商品 / 分类管理
	producthttp.RegisterAdminRoutes(authorized, adminCatalogProductHandler)
	contenttransport.RegisterAdminRoutes(authorized, adminContentHandler)
	categoryhttp.RegisterAdminRoutes(authorized, adminCatalogCategoryHandler)

	// 设置管理
	settingstransport.RegisterAdminRoutes(authorized, adminSettingsHandler)
	settingstransport.RegisterAdminSMTPRoutes(authorized, settingsbootstrap.NewSMTPHandler(c, cfg))
	settingstransport.RegisterAdminCaptchaRoutes(authorized, settingsbootstrap.NewCaptchaHandler(c, cfg))
	settingstransport.RegisterAdminTelegramAuthRoutes(authorized, settingsbootstrap.NewTelegramAuthHandler(c, cfg))
	settingstransport.RegisterAdminGoogleAuthRoutes(authorized, settingsbootstrap.NewGoogleAuthHandler(c, cfg))
	notificationtransport.RegisterAdminRoutes(authorized, adminNotificationHandler)
	settingstransport.RegisterAdminOrderEmailTemplateRoutes(authorized, settingstransport.NewOrderEmailTemplateHandler(c.SettingService))
	settingstransport.RegisterAdminAffiliateRoutes(authorized, settingstransport.NewAffiliateHandler(c.SettingService))
	settingstransport.RegisterAdminTelegramBotRoutes(authorized, settingstransport.NewTelegramBotHandler(c.SettingService))
	adminauthtransport.RegisterAdminPasswordRoutes(authorized, adminLoginHandler)

	adminauthtransport.RegisterAdmin2FARoutes(authorized, admin2FAHandler)

	// 推广返利
	adminAffiliateHandler := affiliatebootstrap.NewAdminHandler(c)
	affiliatetransport.RegisterAdminRoutes(authorized, adminAffiliateHandler)
	affiliatetransport.RegisterAdminFinanceRoutes(paymentProtected, adminAffiliateHandler)
	resellertransport.RegisterOperationsOverviewRoutes(authorized, adminResellerOperationsHandler)
	resellertransport.RegisterManagementRoutes(authorized, adminResellerManagementHandler)
	resellertransport.RegisterProfileDetailRoutes(authorized, adminResellerProfileDetailHandler)
	resellertransport.RegisterSiteConfigRoutes(authorized, adminResellerSiteConfigHandler)
	resellertransport.RegisterProductSettingRoutes(authorized, adminResellerProductSettingHandler)
	resellertransport.RegisterOperationsFinanceRoutes(paymentProtected, adminResellerOperationsHandler)
	resellertransport.RegisterFinanceRoutes(paymentProtected, adminResellerFinanceHandler)

	// 权限管理
	adminauthztransport.RegisterAdminRoutes(authorized, adminAuthzHandler)
	adminapitokentransport.RegisterAdminRoutes(authorized, adminapitokenbootstrap.NewHandler(c))
	auditlogtransport.RegisterAdminRoutes(authorized, adminAuditLogHandler)
	authorized.GET("/authz/permissions/catalog", func(ctx *gin.Context) {
		response.Success(ctx, buildAdminPermissionCatalog(engine))
	})

	// 文件上传
	uploadtransport.RegisterAdminRoutes(authorized, uploadtransport.NewAdminHandler(c.UploadService, c.ContentMediaService))

	// 订单管理
	ordertransport.RegisterAdminRoutes(authorized, adminOrderHandler)
	ordertransport.RegisterAdminRefundWriteRoutes(authorized, adminOrderRefundHandler)
	ordertransport.RegisterAdminRefundRoutes(authorized, adminOrderRefundHandler)
	fulfillmenttransport.RegisterAdminRoutes(authorized, adminFulfillmentHandler)
	cardsecrettransport.RegisterAdminRoutes(authorized, adminCardSecretHandler)
	giftcardtransport.RegisterAdminRoutes(authorized, adminGiftCardHandler)
	invitecodetransport.RegisterAdminRoutes(authorized, invitecodetransport.NewAdminHandler(c.InviteCodeService, c.UserStore))

	// 优惠券与活动价
	coupontransport.RegisterAdminRoutes(authorized, adminCouponHandler)
	promotiontransport.RegisterAdminRoutes(authorized, adminPromotionHandler)

	// 会员等级
	memberleveltransport.RegisterAdminRoutes(authorized, adminMemberLevelHandler)

	// 支付渠道与支付记录
	paymenttransport.RegisterAdminChannelRoutes(paymentProtected, adminPaymentChannelHandler)
	paymenttransport.RegisterAdminRoutes(paymentProtected, adminPaymentHandler)

	// 用户管理
	adminusertransport.RegisterAdminRoutes(authorized, adminUserHandler)
	wallettransport.RegisterAdminRoutes(paymentProtected, adminWalletHandler)
	adminauthtransport.RegisterAdminUser2FARoutes(authorized, adminUser2FAHandler)

	// API 凭证审核管理
	apicredentialtransport.RegisterAdminRoutes(authorized, adminApiCredentialHandler)

	// 站点对接连接管理
	siteconnectiontransport.RegisterAdminRoutes(authorized, siteconnectiontransport.NewAdminHandler(
		c.SiteConnectionService,
		c.ProductMappingService,
	))

	// 商品映射管理
	mappinghttp.RegisterAdminRoutes(authorized, adminCatalogProductMappingHandler)

	// 采购单管理
	procurementtransport.RegisterAdminRoutes(authorized, adminProcurementHandler)

	// 对账管理
	reconciliationtransport.RegisterAdminRoutes(paymentProtected, reconciliationtransport.NewAdminHandler(c.ReconciliationService))

	// 渠道客户端管理
	channelclienthttp.RegisterAdminRoutes(authorized, channelclienthttp.NewAdminHandler(c.ChannelClientService))

	// Telegram Bot 群发
	broadcasthttp.RegisterAdminRoutes(authorized, broadcasthttp.NewAdminHandler(c.TelegramBroadcastService))
}
