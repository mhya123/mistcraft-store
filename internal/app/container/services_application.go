package container

import (
	"context"

	"mistcraft.cn/mistcraft-store/internal/logger"
	"mistcraft.cn/mistcraft-store/internal/modules/content/infrastructure/gormstore"
	"mistcraft.cn/mistcraft-store/internal/platform/database/gormdb"
	"mistcraft.cn/mistcraft-store/internal/queue"

	adproxyapp "mistcraft.cn/mistcraft-store/internal/modules/adproxy/application"
	adproxygateway "mistcraft.cn/mistcraft-store/internal/modules/adproxy/infrastructure/adgateway"
	cardsecretapp "mistcraft.cn/mistcraft-store/internal/modules/cardsecret/application"
	cartapp "mistcraft.cn/mistcraft-store/internal/modules/cart/application"
	categoryapp "mistcraft.cn/mistcraft-store/internal/modules/catalog/category/application"
	contentapp "mistcraft.cn/mistcraft-store/internal/modules/content/application"
	couponapp "mistcraft.cn/mistcraft-store/internal/modules/coupon/application"
	couponproductadapter "mistcraft.cn/mistcraft-store/internal/modules/coupon/infrastructure/productadapter"
	fulfillmentapp "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/application"
	fulfillmentqueue "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/infrastructure/queueadapter"
	giftcardapp "mistcraft.cn/mistcraft-store/internal/modules/giftcard/application"
	giftcardsettingscurrency "mistcraft.cn/mistcraft-store/internal/modules/giftcard/infrastructure/settingscurrency"
	memberlevelapp "mistcraft.cn/mistcraft-store/internal/modules/memberlevel/application"
	orderapp "mistcraft.cn/mistcraft-store/internal/modules/order/application"
	orderrefund "mistcraft.cn/mistcraft-store/internal/modules/order/application/refund"
	orderqueue "mistcraft.cn/mistcraft-store/internal/modules/order/infrastructure/queueadapter"
	orderriskapp "mistcraft.cn/mistcraft-store/internal/modules/orderrisk/application"
	orderrisklimiter "mistcraft.cn/mistcraft-store/internal/modules/orderrisk/infrastructure/redislimiter"
	promotionapp "mistcraft.cn/mistcraft-store/internal/modules/promotion/application"
	sitemapapp "mistcraft.cn/mistcraft-store/internal/modules/sitemap/application"
	sitemapcontract "mistcraft.cn/mistcraft-store/internal/modules/sitemap/contract"
	sitemapcache "mistcraft.cn/mistcraft-store/internal/modules/sitemap/infrastructure/cacheadapter"
	sitemapcatalog "mistcraft.cn/mistcraft-store/internal/modules/sitemap/infrastructure/catalogreader"
	walletapp "mistcraft.cn/mistcraft-store/internal/modules/wallet/application"
	giftcardredeemgormuow "mistcraft.cn/mistcraft-store/internal/workflows/giftcardredeem/infrastructure/gormuow"
)

// walletRefundEmailQueue 将钱包退款邮件端口适配到异步任务队列。
type walletRefundEmailQueue struct {
	client *queue.Client
}

// EnqueueRechargeRefundEmail 为本次退款建立独立的通知任务。
func (q walletRefundEmailQueue) EnqueueRechargeRefundEmail(rechargeID, refundID uint, status string) error {
	return q.client.EnqueueWalletRechargeRefundEmail(queue.WalletRechargeRefundEmailPayload{RechargeID: rechargeID, RefundID: refundID, Status: status})
}

// initApplicationServices 装配内容、购物车、订单、履约和营销用例。
func (c *Container) initApplicationServices() {
	c.AdProxyService = adproxyapp.NewService(adproxygateway.New())
	postStore := gormstore.NewPostStore(gormdb.DB)
	postCategoryStore := gormstore.NewPostCategoryStore(gormdb.DB)
	c.ContentPostService = contentapp.NewPostService(
		postStore,
		postStore,
		postCategoryStore,
		contentapp.SystemClock{},
	)
	c.ContentPostCategoryService = contentapp.NewPostCategoryService(postCategoryStore)
	c.CategoryService = categoryapp.NewService(c.CategoryRepo)
	sitemapService, err := sitemapapp.NewService(
		sitemapcatalog.New(c.ProductRepo, c.CategoryRepo),
		sitemapcontract.PublishedPostReaderFunc(func(ctx context.Context, limit int) ([]sitemapcontract.PublishedPost, error) {
			posts, _, listErr := c.ContentPostService.ListPublic(ctx, contentapp.PublicPostQuery{
				Page:     1,
				PageSize: limit,
			})
			if listErr != nil {
				return nil, listErr
			}
			result := make([]sitemapcontract.PublishedPost, 0, len(posts))
			for _, post := range posts {
				result = append(result, sitemapcontract.PublishedPost{
					Slug:        post.Slug,
					CreatedAt:   post.CreatedAt,
					PublishedAt: post.PublishedAt,
				})
			}
			return result, nil
		}),
		sitemapcache.New(),
	)
	if err != nil {
		logger.Errorw("provider_init_sitemap_failed", "error", err)
		panic(err)
	}
	c.SitemapService = sitemapService
	c.CartService = cartapp.NewService(c.CartRepo, c.ProductRepo, c.ProductSKURepo, c.PromotionRepo, c.SettingService)
	c.WalletService = walletapp.NewService(walletapp.Options{
		Repository: c.WalletRepo, Transactions: c.WalletRepo, RefundConfig: c.SettingService,
		RefundEmails: walletRefundEmailQueue{client: c.QueueClient},
	})
	c.OrderRefundService = orderrefund.New(
		c.OrderStore,
		c.UserStore,
		c.AffiliateService,
		c.SettingService,
		c.WalletService,
		c.PaymentStore,
	)
	c.MemberLevelService = memberlevelapp.NewService(c.MemberLevelRepo, c.MemberLevelPriceRepo, c.MemberLevelUserRepo, c.UserProductPriceRepo)
	c.OrderRiskControlService = orderriskapp.NewService(orderriskapp.Options{
		Settings:    c.SettingService,
		RateLimiter: orderrisklimiter.New(),
	})
	orderQueue := orderqueue.New(c.QueueClient)
	c.OrderService = orderapp.NewOrderService(orderapp.OrderServiceOptions{
		OrderStore:              c.OrderStore,
		UserStore:               c.UserStore,
		ProductStore:            c.ProductRepo,
		ProductSKUStore:         c.ProductSKURepo,
		CouponStore:             c.CouponRepo,
		CouponUsageStore:        c.CouponUsageRepo,
		PromotionRepo:           c.PromotionRepo,
		Queue:                   orderQueue,
		SettingService:          c.SettingService,
		DefaultEmailConfig:      c.Config.Email,
		WalletService:           c.WalletService,
		AffiliateService:        c.AffiliateService,
		MemberLevelService:      c.MemberLevelService,
		ResellerPricingResolver: c.ResellerPricingResolver,
		ResellerAccounting:      c.ResellerAccountingLedger,
		RiskControlService:      c.OrderRiskControlService,
		ExpireMinutes:           c.Config.Order.PaymentExpireMinutes,
	})
	c.FulfillmentService = fulfillmentapp.New(fulfillmentapp.Options{
		OrderStore:            c.OrderStore,
		FulfillmentStore:      c.FulfillmentStore,
		OrderQueue:            orderQueue,
		BotNotifier:           fulfillmentqueue.NewBotNotifier(c.QueueClient),
		SettingService:        c.SettingService,
		DefaultEmailConfig:    c.Config.Email,
		ExternalIdentityStore: c.ExternalIdentityStore,
	})
	c.CardSecretService = cardsecretapp.NewService(cardsecretapp.ServiceOptions{
		Secrets:      c.CardSecretRepo,
		Batches:      c.CardSecretBatchRepo,
		Transactions: c.CardSecretRepo,
		Products:     c.ProductRepo,
		ProductSKUs:  c.ProductSKURepo,
	})
	c.GiftCardService = giftcardapp.NewService(giftcardapp.Options{
		Repo:     c.GiftCardRepo,
		Users:    c.UserStore,
		Currency: giftcardsettingscurrency.New(c.SettingService),
		Redeemer: giftcardredeemgormuow.New(c.GiftCardRepo, c.WalletService),
	})
	c.CouponAdminService = couponapp.NewAdminService(c.CouponRepo).WithSKUDirectory(couponproductadapter.New(c.ProductSKURepo))
	c.PromotionAdminService = promotionapp.NewAdminService(c.PromotionRepo)
	c.ContentBannerService = contentapp.NewBannerService(
		gormstore.NewBannerStore(gormdb.DB),
		contentapp.SystemClock{},
	)
}
