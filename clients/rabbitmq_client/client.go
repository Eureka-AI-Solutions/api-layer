package rabbitmq_client

import (
	"context"
	"encoding/json"
	"github.com/rabbitmq/amqp091-go"
	"github.com/spf13/viper"
	"log"
)

type RabbitMQClient struct {
	conn       *amqp091.Connection
	channel    *amqp091.Channel
	exchange   string
	routingKey string
}

func NewRabbitMQClient(ctx context.Context) *RabbitMQClient {
	connectionURL := viper.GetString("RABBITMQ_URL")
	exchange := viper.GetString("RABBITMQ_EXCHANGE")
	routingKey := viper.GetString("RABBITMQ_ROUTING_KEY")

	if connectionURL == "" {
		panic("RABBITMQ_URL is not provided")
	}
	conn, err := amqp091.Dial(connectionURL)
	if err != nil {
		panic(err)
	}

	ch, err := conn.Channel()
	if err != nil {
		panic(err)
	}

	err = ch.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		panic(err)
	}

	client := &RabbitMQClient{
		conn:       conn,
		channel:    ch,
		exchange:   exchange,
		routingKey: routingKey,
	}

	go client.handleReconnect(ctx)

	return client
}

func (c *RabbitMQClient) PublishMessage(ctx context.Context, routingKey MessageRoutingKey, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return c.channel.PublishWithContext(
		ctx,
		c.exchange,
		string(routingKey),
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent,
		},
	)
}

func (r *RabbitMQClient) handleReconnect(ctx context.Context) {
	connClose := r.conn.NotifyClose(make(chan *amqp091.Error))
	chanClose := r.channel.NotifyClose(make(chan *amqp091.Error))

	select {
	case err := <-connClose:
		log.Printf("RabbitMQ connection closed: %v", err)
	case err := <-chanClose:
		log.Printf("RabbitMQ channel closed: %v", err)
	case <-ctx.Done():
		return
	}
}
