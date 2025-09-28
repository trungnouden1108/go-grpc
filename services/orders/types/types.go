package types

import (
	"context"

	"github.com/trungnouden1108/kitchen/services/common/genproto/orders"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order *orders.Order) error
	GetOrders(context.Context) []*orders.Order
}