package order

import (
	"encoding/json"
	"log"
	"net/http"
	"rank/pkg/infra/rabbitmq"

	"github.com/gin-gonic/gin"
)

// OrderController is the interface for the order controller
type OrderController interface {
	CreateOrder(*gin.Context)
	GetOrder(*gin.Context)
	UpdateOrder(*gin.Context)
	DeleteOrder(*gin.Context)
}

// orderController is the implementation of the OrderController interface
type orderController struct {
	orderService OrderService
	queueClient  *rabbitmq.Client
}

// NewOrderController creates a new order controller
func NewOrderController(orderService OrderService, queueClient *rabbitmq.Client) OrderController {
	return &orderController{
		orderService: orderService,
		queueClient:  queueClient,
	}
}

// CreateOrder creates a new order
func (c *orderController) CreateOrder(ctx *gin.Context) {
	var order Order
	if err := ctx.ShouldBindJSON(&order); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.orderService.CreateOrder(&order); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, order)
}

// GetOrder gets an order by ID
func (c *orderController) GetOrder(ctx *gin.Context) {
	id := ctx.Param("id")

	order, err := c.orderService.GetOrder(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, *order)
}

// UpdateOrder updates an order by ID
func (c *orderController) UpdateOrder(ctx *gin.Context) {
	var order Order
	if err := ctx.ShouldBindJSON(&order); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := ctx.Param("id")
	orderUpdt, err := c.orderService.UpdateOrderStatus(id, order.Status)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	orderUpdt.ID = id
	buf, err := json.Marshal(orderUpdt)
	if err != nil {
		log.Println("error marshaling message to queue", err)
	}

	if err := c.queueClient.Publish("", buf); err != nil {
		log.Println("error publishing message to queue", err)
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order updated successfully"})
}

// DeleteOrder deletes an order by ID
func (c *orderController) DeleteOrder(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.orderService.DeleteOrder(id); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order deleted successfully"})
}
