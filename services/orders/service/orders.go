package service

import (
	"context"

	"github.com/trungnouden1108/kitchen/services/common/genproto/orders"
)

type OrderService struct {

}

var ordersDB = make([]*orders.Order, 0)

func NewOrderService() *OrderService{
	return &OrderService{}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *orders.Order) error {
	ordersDB = append(ordersDB, order)
	return nil


}

func (s *OrderService) GetOrders(ctx context.Context) []*orders.Order {
	return ordersDB
}