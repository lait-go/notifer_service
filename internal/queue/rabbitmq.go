package queue

import (
        "encoding/json"
        "fmt"

        "delayed-notifier/internal/models"

        amqp "github.com/rabbitmq/amqp091-go"
)

const (
        queueName = "delayed_notifications"
)

type RabbitMQ struct {
        conn    *amqp.Connection
        channel *amqp.Channel
}

func New(url string) (*RabbitMQ, error) {
        conn, err := amqp.Dial(url)
        if err != nil {
                return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
        }

        ch, err := conn.Channel()
        if err != nil {
                conn.Close()
                return nil, fmt.Errorf("failed to open channel: %w", err)
        }

        _, err = ch.QueueDeclare(
                queueName,
                true,
                false,
                false,
                false,
                nil,
        )
        if err != nil {
                ch.Close()
                conn.Close()
                return nil, fmt.Errorf("failed to declare queue: %w", err)
        }

        return &RabbitMQ{
                conn:    conn,
                channel: ch,
        }, nil
}

func (r *RabbitMQ) PublishNotification(n *models.Notification) error {
        body, err := json.Marshal(n)
        if err != nil {
                return fmt.Errorf("failed to marshal notification: %w", err)
        }

        err = r.channel.Publish(
                "",
                queueName,
                false,
                false,
                amqp.Publishing{
                        DeliveryMode: amqp.Persistent,
                        ContentType:  "application/json",
                        Body:         body,
                },
        )
        if err != nil {
                return fmt.Errorf("failed to publish message: %w", err)
        }

        return nil
}

func (r *RabbitMQ) Consume() (<-chan amqp.Delivery, error) {
        msgs, err := r.channel.Consume(
                queueName,
                "",
                false,
                false,
                false,
                false,
                nil,
        )
        if err != nil {
                return nil, fmt.Errorf("failed to register consumer: %w", err)
        }

        return msgs, nil
}

func (r *RabbitMQ) Close() {
        if r.channel != nil {
                r.channel.Close()
        }
        if r.conn != nil {
                r.conn.Close()
        }
}
