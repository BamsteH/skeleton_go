package listener

import (
	"fmt"
	"github.com/rabbitmq/amqp091-go"
)

// Consumer handles RabbitMQ message consumption.
type Consumer struct {
	conn *amqp091.Connection
}

// NewConsumer creates a new Consumer instance.
func NewConsumer(conn *amqp091.Connection) *Consumer {
	return &Consumer{
		conn: conn,
	}
}

func (c *Consumer) ConsumeAndListen(queueName string) (<-chan amqp091.Delivery, chan *amqp091.Error, error) {
	// Create a channel
	ch, err := c.conn.Channel()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open channel: %w", err)
	}
	defer ch.Close()

	// Monitor channel close notifications
	closeErrChan := make(chan *amqp091.Error)
	ch.NotifyClose(closeErrChan)

	// Declare the queue
	q, err := ch.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // auto-delete
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	// Consume messages
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer tag
		false,  // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to consume messages: %w", err)
	}

	return msgs, closeErrChan, nil
}
