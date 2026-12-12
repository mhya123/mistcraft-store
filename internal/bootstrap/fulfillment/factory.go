package fulfillmentwiring

import (
	"mistcraft.cn/mistcraft-store/internal/app/container"
	fulfillmenttransport "mistcraft.cn/mistcraft-store/internal/modules/fulfillment/transport/http"
)

func NewAdminHandler(c *container.Container) *fulfillmenttransport.AdminHandler {
	return fulfillmenttransport.NewAdminHandler(
		fulfillmentManualCreatorAdapter{svc: c.FulfillmentService},
		fulfillmentAdminOrderAdapter{orders: c.OrderService},
	)
}
