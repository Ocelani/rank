package main

import (
	"log"
	"os"

	"rank/pkg/infra/database"
	"rank/pkg/infra/rabbitmq"
	"rank/pkg/order"

	"github.com/gin-gonic/gin"
)

const (
	collection = "orders"
	queueName  = "orders-status"
)

func getMongoURI() string {
	if uri := os.Getenv("MONGO_URI"); uri != "" {
		return uri
	}
	return "mongodb://admin:admin@mongo:27017/"
}

func getRabbitURL() string {
	if url := os.Getenv("RABBITMQ_URL"); url != "" {
		return url
	}
	return "amqp://user:password@rabbitmq:5672/"
}

func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}

func main() {
	db := database.NewMongoDB(getMongoURI(), collection)
	queue := rabbitmq.NewClient(getRabbitURL(), queueName)
	defer queue.Close()

	orderRepository := order.NewOrderRepository(db)
	orderService := order.NewOrderService(orderRepository)
	orderController := order.NewOrderController(orderService, queue)

	router := gin.Default()
	router.GET("/health", healthCheck)

	orderRouter := router.Group("/orders")
	orderRouter.POST("/", orderController.CreateOrder)
	orderRouter.GET("/:id", orderController.GetOrder)
	orderRouter.PATCH("/:id/status", orderController.UpdateOrder)
	orderRouter.DELETE("/:id", orderController.DeleteOrder)

	if err := router.Run(":4000"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
