package order

import (
	"errors"
	"testing"
	"time"
)

// mockOrderRepository is a mock implementation of OrderRepository for unit tests
type mockOrderRepository struct {
	createOrderFunc         func(order *Order) error
	getOrderFunc            func(id string) (*Order, error)
	updateOrderStatusFunc   func(id string, status string) (*Order, error)
	deleteOrderFunc         func(id string) error
}

func (m *mockOrderRepository) CreateOrder(order *Order) error {
	if m.createOrderFunc != nil {
		return m.createOrderFunc(order)
	}
	return nil
}

func (m *mockOrderRepository) GetOrder(id string) (*Order, error) {
	if m.getOrderFunc != nil {
		return m.getOrderFunc(id)
	}
	return nil, nil
}

func (m *mockOrderRepository) UpdateOrderStatus(id string, status string) (*Order, error) {
	if m.updateOrderStatusFunc != nil {
		return m.updateOrderStatusFunc(id, status)
	}
	return nil, nil
}

func (m *mockOrderRepository) DeleteOrder(id string) error {
	if m.deleteOrderFunc != nil {
		return m.deleteOrderFunc(id)
	}
	return nil
}

func TestNewOrderService(t *testing.T) {
	repo := &mockOrderRepository{}
	svc := NewOrderService(repo)
	if svc == nil {
		t.Fatal("NewOrderService returned nil")
	}
}

func TestOrderService_CreateOrder_ValidStatus(t *testing.T) {
	validStatuses := []string{
		OrderStatusCriado,
		OrderStatusEmProcessamento,
		OrderStatusEnviado,
		OrderStatusEntregue,
	}

	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			var capturedOrder *Order
			repo := &mockOrderRepository{
				createOrderFunc: func(order *Order) error {
					capturedOrder = order
					return nil
				},
			}
			svc := NewOrderService(repo)
			order := &Order{
				Price:  "100.00",
				Status: status,
			}

			err := svc.CreateOrder(order)
			if err != nil {
				t.Fatalf("CreateOrder: unexpected error: %v", err)
			}
			if capturedOrder.Status != status {
				t.Errorf("expected status %q, got %q", status, capturedOrder.Status)
			}
		})
	}
}

func TestOrderService_CreateOrder_InvalidStatusDefaultsToCriado(t *testing.T) {
	var capturedOrder *Order
	repo := &mockOrderRepository{
		createOrderFunc: func(order *Order) error {
			capturedOrder = order
			return nil
		},
	}
	svc := NewOrderService(repo)
	order := &Order{
		Price:  "50.00",
		Status: "status-invalido",
	}

	err := svc.CreateOrder(order)
	if err != nil {
		t.Fatalf("CreateOrder: unexpected error: %v", err)
	}
	if capturedOrder.Status != OrderStatusCriado {
		t.Errorf("expected status to be default %q, got %q", OrderStatusCriado, capturedOrder.Status)
	}
}

func TestOrderService_CreateOrder_RepositoryError(t *testing.T) {
	repoErr := errors.New("repository error")
	repo := &mockOrderRepository{
		createOrderFunc: func(order *Order) error {
			return repoErr
		},
	}
	svc := NewOrderService(repo)
	order := &Order{Price: "10.00", Status: OrderStatusCriado}

	err := svc.CreateOrder(order)
	if err != repoErr {
		t.Fatalf("expected error %v, got %v", repoErr, err)
	}
}

func TestOrderService_GetOrder_Success(t *testing.T) {
	expected := &Order{
		ID:        "abc123",
		Price:     "99.00",
		Status:    OrderStatusEnviado,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	repo := &mockOrderRepository{
		getOrderFunc: func(id string) (*Order, error) {
			if id != "abc123" {
				return nil, errors.New("not found")
			}
			return expected, nil
		},
	}
	svc := NewOrderService(repo)

	got, err := svc.GetOrder("abc123")
	if err != nil {
		t.Fatalf("GetOrder: unexpected error: %v", err)
	}
	if got != expected {
		t.Errorf("expected order %+v, got %+v", expected, got)
	}
}

func TestOrderService_GetOrder_RepositoryError(t *testing.T) {
	repoErr := errors.New("not found")
	repo := &mockOrderRepository{
		getOrderFunc: func(id string) (*Order, error) {
			return nil, repoErr
		},
	}
	svc := NewOrderService(repo)

	got, err := svc.GetOrder("xyz")
	if err != repoErr {
		t.Fatalf("expected error %v, got %v", repoErr, err)
	}
	if got != nil {
		t.Errorf("expected nil order on error, got %+v", got)
	}
}

func TestOrderService_UpdateOrderStatus_ValidStatus(t *testing.T) {
	validStatuses := []string{
		OrderStatusCriado,
		OrderStatusEmProcessamento,
		OrderStatusEnviado,
		OrderStatusEntregue,
	}

	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			expected := &Order{ID: "id1", Status: status}
			repo := &mockOrderRepository{
				updateOrderStatusFunc: func(id, s string) (*Order, error) {
					if s != status {
						return nil, errors.New("wrong status")
					}
					return expected, nil
				},
			}
			svc := NewOrderService(repo)

			got, err := svc.UpdateOrderStatus("id1", status)
			if err != nil {
				t.Fatalf("UpdateOrderStatus: unexpected error: %v", err)
			}
			if got != expected {
				t.Errorf("expected order %+v, got %+v", expected, got)
			}
		})
	}
}

func TestOrderService_UpdateOrderStatus_InvalidStatus(t *testing.T) {
	repo := &mockOrderRepository{
		updateOrderStatusFunc: func(id, status string) (*Order, error) {
			t.Error("repository should not be called for invalid status")
			return nil, nil
		},
	}
	svc := NewOrderService(repo)

	got, err := svc.UpdateOrderStatus("id1", "status-invalido")
	if err == nil {
		t.Fatal("expected error for invalid status, got nil")
	}
	if err.Error() != "invalid status" {
		t.Errorf("expected error \"invalid status\", got %q", err.Error())
	}
	if got != nil {
		t.Errorf("expected nil order on invalid status, got %+v", got)
	}
}

func TestOrderService_UpdateOrderStatus_RepositoryError(t *testing.T) {
	repoErr := errors.New("update failed")
	repo := &mockOrderRepository{
		updateOrderStatusFunc: func(id, status string) (*Order, error) {
			return nil, repoErr
		},
	}
	svc := NewOrderService(repo)

	got, err := svc.UpdateOrderStatus("id1", OrderStatusEntregue)
	if err != repoErr {
		t.Fatalf("expected error %v, got %v", repoErr, err)
	}
	if got != nil {
		t.Errorf("expected nil order on error, got %+v", got)
	}
}

func TestOrderService_DeleteOrder_Success(t *testing.T) {
	repo := &mockOrderRepository{
		deleteOrderFunc: func(id string) error {
			return nil
		},
	}
	svc := NewOrderService(repo)

	err := svc.DeleteOrder("id1")
	if err != nil {
		t.Fatalf("DeleteOrder: unexpected error: %v", err)
	}
}

func TestOrderService_DeleteOrder_RepositoryError(t *testing.T) {
	repoErr := errors.New("delete failed")
	repo := &mockOrderRepository{
		deleteOrderFunc: func(id string) error {
			return repoErr
		},
	}
	svc := NewOrderService(repo)

	err := svc.DeleteOrder("id1")
	if err != repoErr {
		t.Fatalf("expected error %v, got %v", repoErr, err)
	}
}
