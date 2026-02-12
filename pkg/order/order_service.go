package order

import (
	"fmt"
)

// OrderService is the interface for the order service
type OrderService interface {
	CreateOrder(order *Order) error
	GetOrder(id string) (*Order, error)
	UpdateOrderStatus(id string, status string) (*Order, error)
	DeleteOrder(id string) error
}

// orderService is the implementation of the OrderService interface
type orderService struct {
	orderRepository OrderRepository
}

// NewOrderService creates a new order service
func NewOrderService(orderRepository OrderRepository) OrderService {
	return &orderService{orderRepository: orderRepository}
}

// CreateOrder creates a new order
func (s *orderService) CreateOrder(order *Order) error {
	switch order.Status {
	case OrderStatusCriado, OrderStatusEmProcessamento, OrderStatusEnviado, OrderStatusEntregue:
	default:
		order.Status = OrderStatusCriado
	}

	return s.orderRepository.CreateOrder(order)
}

// GetOrder gets an order by ID
func (s *orderService) GetOrder(id string) (*Order, error) {
	return s.orderRepository.GetOrder(id)
}

// UpdateOrderStatus updates an order by ID
func (s *orderService) UpdateOrderStatus(id string, status string) (*Order, error) {
	switch status {
	case OrderStatusCriado, OrderStatusEmProcessamento, OrderStatusEnviado, OrderStatusEntregue:
		order, err := s.orderRepository.UpdateOrderStatus(id, status)
		if err != nil {
			return nil, err
		}
		order.ID = id
		order.Status = status

		return s.orderRepository.UpdateOrderStatus(id, status)

	default:
		return nil, fmt.Errorf("invalid status")
	}
}

// DeleteOrder deletes an order by ID
func (s *orderService) DeleteOrder(id string) error {
	return s.orderRepository.DeleteOrder(id)
}
