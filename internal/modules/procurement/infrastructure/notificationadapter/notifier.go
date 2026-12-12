package notificationadapter

import (
	"mistcraft.cn/mistcraft-store/internal/constants"
	notificationcontract "mistcraft.cn/mistcraft-store/internal/modules/notification/contract"
	procurementcontract "mistcraft.cn/mistcraft-store/internal/modules/procurement/contract"
	procurementdomain "mistcraft.cn/mistcraft-store/internal/modules/procurement/domain"
	"mistcraft.cn/mistcraft-store/internal/shared/jsonmap"
)

type Notifier struct {
	enqueuer notificationcontract.NotificationEnqueuer
}

var _ procurementcontract.FailureNotifier = (*Notifier)(nil)

func New(enqueuer notificationcontract.NotificationEnqueuer) procurementcontract.FailureNotifier {
	if enqueuer == nil {
		return nil
	}
	return &Notifier{enqueuer: enqueuer}
}

func (n *Notifier) NotifyFailure(order *procurementdomain.Order, message string) error {
	return n.enqueuer.Enqueue(notificationcontract.EnqueueInput{
		EventType: constants.NotificationEventExceptionAlert,
		BizType:   constants.NotificationBizTypeProcurement,
		BizID:     order.ID,
		Data: jsonmap.JSON{
			"procurement_order_id": order.ID,
			"local_order_no":       order.LocalOrderNo,
			"error":                message,
		},
	})
}
