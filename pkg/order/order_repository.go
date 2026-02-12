package order

import (
	"context"
	"rank/pkg/infra/database"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OrderRepository is the interface for the order repository
type OrderRepository interface {
	CreateOrder(order *Order) error
	GetOrder(id string) (*Order, error)
	UpdateOrderStatus(id string, status string) (*Order, error)
	DeleteOrder(id string) error
}

// orderRepository is the implementation of the OrderRepository interface
type orderRepository struct {
	db *database.MongoDB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *database.MongoDB) OrderRepository {
	return &orderRepository{db: db}
}

// CreateOrder creates a new order
func (r *orderRepository) CreateOrder(order *Order) error {
	mg, err := r.db.Collection.InsertOne(context.Background(), order)
	if err != nil {
		return err
	}
	order.ID = mg.InsertedID.(primitive.ObjectID).Hex()

	return nil
}

// GetOrder gets an order by ID
func (r *orderRepository) GetOrder(id string) (*Order, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	mg := r.db.Collection.FindOne(context.Background(), bson.M{"_id": objectID})

	var order Order
	if err = mg.Decode(&order); err != nil {
		return nil, err
	}

	return &order, nil
}

// UpdateOrderStatus updates an order status by ID
func (r *orderRepository) UpdateOrderStatus(id string, status string) (*Order, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	mg := r.db.Collection.FindOneAndUpdate(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"status": status}},
	)

	var order Order
	if err = mg.Decode(&order); err != nil {
		return nil, err
	}

	return &order, nil
}

// DeleteOrder deletes an order by ID
func (r *orderRepository) DeleteOrder(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = r.db.Collection.DeleteOne(context.Background(), bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	return nil
}
