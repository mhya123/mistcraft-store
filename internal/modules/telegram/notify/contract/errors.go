package contract

import notificationcontract "mistcraft.cn/mistcraft-store/internal/modules/notification/contract"

var (
	ErrNotifyConfigInvalid = notificationcontract.ErrConfigInvalid
	ErrNotifySendFailed    = notificationcontract.ErrSendFailed
)
