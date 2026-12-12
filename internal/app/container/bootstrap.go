package container

import (
	"errors"

	"mistcraft.cn/mistcraft-store/internal/cache"
	"mistcraft.cn/mistcraft-store/internal/config"
	"mistcraft.cn/mistcraft-store/internal/constants"
	"mistcraft.cn/mistcraft-store/internal/logger"
	alipayadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/alipay"
	bepusdtadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/bepusdt"
	dujiaopayadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/dujiaopay"
	epayadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/epay"
	epusdtadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/epusdt"
	mistcraftadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/mistcraft"
	okpayadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/okpay"
	paypaladapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/paypal"
	stripeadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/stripe"
	tokenpayadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/tokenpay"
	wechatpayadapter "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/adapters/wechatpay"
	paymentprovider "mistcraft.cn/mistcraft-store/internal/modules/payment/infrastructure/gateway/provider"
	"mistcraft.cn/mistcraft-store/internal/queue"
)

// NewContainer 初始化应用依赖容器。
func NewContainer(cfg *config.Config) (*Container, error) {
	if cfg == nil {
		return nil, errors.New("container config is nil")
	}
	if err := cache.InitRedis(&cfg.Redis); err != nil {
		logger.Warnw("provider_init_redis_failed", "error", err)
	}

	var queueClient *queue.Client
	if cfg.Queue.Enabled {
		qc, err := queue.NewClient(&cfg.Queue)
		if err != nil {
			logger.Errorw("provider_init_queue_client_failed", "error", err)
		} else {
			queueClient = qc
		}
	}

	c := &Container{
		Config:                  cfg,
		QueueClient:             queueClient,
		PaymentProviderRegistry: newPaymentProviderRegistry(),
	}
	if err := c.initRepositories(); err != nil {
		return nil, err
	}
	c.initServices()
	return c, nil
}

// newPaymentProviderRegistry 注册应用支持的全部支付适配器。
// PaymentService 构造时依赖完整注册表，因此该步骤必须先于 Service 装配。
func newPaymentProviderRegistry() *paymentprovider.Registry {
	registry := paymentprovider.NewRegistry()
	registry.Register(constants.PaymentProviderOfficial, constants.PaymentChannelTypeStripe, stripeadapter.NewStripeAdapter())
	registry.Register(constants.PaymentProviderOfficial, constants.PaymentChannelTypePaypal, paypaladapter.NewPaypalAdapter())
	registry.Register(constants.PaymentProviderOfficial, constants.PaymentChannelTypeWechat, wechatpayadapter.NewWechatpayAdapter())
	registry.Register(constants.PaymentProviderOfficial, constants.PaymentChannelTypeAlipay, alipayadapter.NewAlipayAdapter())
	registry.Register(constants.PaymentProviderEpay, "", epayadapter.NewEpayAdapter())
	registry.Register(constants.PaymentProviderEpusdt, "", epusdtadapter.NewEpusdtAdapter())
	registry.Register(constants.PaymentProviderBepusdt, "", bepusdtadapter.NewBepusdtAdapter())
	registry.Register(constants.PaymentProviderDujiaoPay, "", dujiaopayadapter.NewDujiaoPayAdapter())
	registry.Register(constants.PaymentProviderTokenpay, "", tokenpayadapter.NewTokenpayAdapter())
	registry.Register(constants.PaymentProviderOkpay, "", okpayadapter.NewOkpayAdapter())
	registry.Register(constants.PaymentProviderMistcraft, "", mistcraftadapter.NewAdapter())
	return registry
}
