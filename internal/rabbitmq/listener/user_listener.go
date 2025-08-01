package listener

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/rabbitmq/amqp091-go"
	"log"
	"skeleton/internal/model"
	"skeleton/internal/service"
)

type UserListener struct {
	consumer    *Consumer
	userService service.UserService
}

func NewUserListener(consumer *Consumer, userService service.UserService) *UserListener {
	return &UserListener{consumer: consumer, userService: userService}
}

// Consume listens to a RabbitMQ queue and processes messages.
func (l *UserListener) Consume(queueName string) error {

	// Process messages
	for msg := range msgs {
		var user model.User
		if err := json.Unmarshal(msg.Body, &user); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			msg.Nack(false, true) // Requeue the message
			continue
		}
		v := int64(10)
		// Process the user event
		if err := l.userService.GetUserById(context.Background(), v); err != nil {
			log.Printf("Failed to process user event: %v", err)
			msg.Nack(false, true) // Requeue the message
			continue
		}

		// Acknowledge the message
		if err := msg.Ack(false); err != nil {
			log.Printf("Failed to ack message: %v", err)
		}
	}

	return nil
}
