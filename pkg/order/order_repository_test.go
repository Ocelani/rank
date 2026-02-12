package order

import (
	"flag"
	"testing"
	"time"

	"rank/pkg/infra/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var mongoIntegration = flag.Bool("mongo", false, "run MongoDB integration tests")

func TestNewOrderRepository(t *testing.T) {
	repo := NewOrderRepository(nil)
	require.NotNil(t, repo)
	_, ok := repo.(OrderRepository)
	assert.True(t, ok, "NewOrderRepository should return OrderRepository interface")
}

func TestOrderRepository_GetOrder_InvalidObjectID(t *testing.T) {
	repo := NewOrderRepository(nil)

	_, err := repo.GetOrder("invalid-id")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ObjectID")
}

func TestOrderRepository_UpdateOrderStatus_InvalidObjectID(t *testing.T) {
	repo := NewOrderRepository(nil)

	_, err := repo.UpdateOrderStatus("invalid-id", OrderStatusCriado)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ObjectID")
}

func TestOrderRepository_DeleteOrder_InvalidObjectID(t *testing.T) {
	repo := NewOrderRepository(nil)

	err := repo.DeleteOrder("invalid-id")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ObjectID")
}

func TestOrderRepository_GetOrder_EmptyID(t *testing.T) {
	repo := NewOrderRepository(nil)

	_, err := repo.GetOrder("")
	require.Error(t, err)
}

func TestOrderRepository_UpdateOrderStatus_EmptyID(t *testing.T) {
	repo := NewOrderRepository(nil)

	_, err := repo.UpdateOrderStatus("", OrderStatusEntregue)
	require.Error(t, err)
}

func TestOrderRepository_DeleteOrder_EmptyID(t *testing.T) {
	repo := NewOrderRepository(nil)

	err := repo.DeleteOrder("")
	require.Error(t, err)
}

// --- Integration tests (run with: go test -mongo ./pkg/order/...)

const mongoTestURL = "mongodb://admin:admin@localhost:27017/"
const mongoTestCollection = "order_tests"

func TestOrderRepository_CreateOrder_Integration(t *testing.T) {
	flag.Parse()
	if !*mongoIntegration {
		t.Skip("skip MongoDB integration test (use -mongo to run)")
	}

	db := database.NewMongoDB(mongoTestURL, mongoTestCollection)
	repo := NewOrderRepository(db)

	order := &Order{
		Price:     "100.00",
		Status:    OrderStatusCriado,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.CreateOrder(order)
	require.NoError(t, err)
	require.NotEmpty(t, order.ID)

	// We can fetch to verify if inserted
	got, err := repo.GetOrder(order.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, order.Price, got.Price)
}

func TestOrderRepository_GetOrder_Integration(t *testing.T) {
	flag.Parse()
	if !*mongoIntegration {
		t.Skip("skip MongoDB integration test (use -mongo to run)")
	}

	db := database.NewMongoDB(mongoTestURL, mongoTestCollection)
	repo := NewOrderRepository(db)

	order := &Order{
		Price:     "200.00",
		Status:    OrderStatusCriado,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.CreateOrder(order)
	require.NoError(t, err)

	got, err := repo.GetOrder(order.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, order.Price, got.Price)
	assert.Equal(t, order.Status, got.Status)
}

func TestOrderRepository_UpdateOrderStatus_Integration(t *testing.T) {
	flag.Parse()
	if !*mongoIntegration {
		t.Skip("skip MongoDB integration test (use -mongo to run)")
	}

	db := database.NewMongoDB(mongoTestURL, mongoTestCollection)
	repo := NewOrderRepository(db)

	order := &Order{
		Price:     "300.00",
		Status:    OrderStatusCriado,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.CreateOrder(order)
	require.NoError(t, err)

	updated, err := repo.UpdateOrderStatus(order.ID, OrderStatusEmProcessamento)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, OrderStatusEmProcessamento, updated.Status)
}

func TestOrderRepository_DeleteOrder_Integration(t *testing.T) {
	flag.Parse()
	if !*mongoIntegration {
		t.Skip("skip MongoDB integration test (use -mongo to run)")
	}

	db := database.NewMongoDB(mongoTestURL, mongoTestCollection)
	repo := NewOrderRepository(db)

	order := &Order{
		Price:     "400.00",
		Status:    OrderStatusCriado,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.CreateOrder(order)
	require.NoError(t, err)

	err = repo.DeleteOrder(order.ID)
	require.NoError(t, err)

	_, err = repo.GetOrder(order.ID)
	assert.Error(t, err)
}
