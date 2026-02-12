package rabbitmq

import (
	"fmt"

	"github.com/streadway/amqp"
)

type Client struct {
	Conn  *amqp.Connection
	Ch    *amqp.Channel
	Queue amqp.Queue
}

func NewClient(amqpURL string, queueName string) *Client {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		panic(fmt.Errorf("Failed to connect to RabbitMQ: %v", err))
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		panic(fmt.Errorf("Failed to open a channel: %v", err))
	}

	queue, err := ch.QueueDeclare(
		queueName, // name
		false,     // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		conn.Close()
		panic(fmt.Errorf("Failed to queue declare: %v", err))
	}

	return &Client{
		Conn:  conn,
		Ch:    ch,
		Queue: queue,
	}
}

func (c *Client) Publish(exchange string, body []byte) error {
	return c.Ch.Publish(
		exchange,     // exchange
		c.Queue.Name, // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        body,
		})
}

func (c *Client) Consume(consumer string) (<-chan amqp.Delivery, error) {
	return c.Ch.Consume(
		c.Queue.Name, // queue
		consumer,     // consumer
		true,         // auto-ack
		false,        // exclusive
		false,        // no-local
		false,        // no-wait
		nil,          // args
	)
}

func (c *Client) Close() {
	c.Conn.Close()
	c.Ch.Close()
}
