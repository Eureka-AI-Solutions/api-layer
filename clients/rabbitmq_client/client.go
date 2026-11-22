package rabbitmq_client

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/spf13/viper"
)

const maxReconnectBackoff = 30 * time.Second

type RabbitMQClient struct {
	url        string
	exchange   string
	routingKey string

	mu      sync.Mutex
	conn    *amqp091.Connection
	channel *amqp091.Channel
}

func NewRabbitMQClient(ctx context.Context) *RabbitMQClient {
	connectionURL := viper.GetString("RABBITMQ_URL")
	exchange := viper.GetString("RABBITMQ_EXCHANGE")
	routingKey := viper.GetString("RABBITMQ_ROUTING_KEY")

	if connectionURL == "" {
		panic("RABBITMQ_URL is not provided")
	}

	client := &RabbitMQClient{
		url:        connectionURL,
		exchange:   exchange,
		routingKey: routingKey,
	}
	if err := client.connect(); err != nil {
		panic(err)
	}

	go client.handleReconnect(ctx)

	return client
}

func (c *RabbitMQClient) connect() error {
	conn, err := amqp091.Dial(c.url)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}

	err = ch.ExchangeDeclare(
		c.exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		conn.Close()
		return err
	}

	c.conn, c.channel = conn, ch
	return nil
}

func (c *RabbitMQClient) liveChannel() (*amqp091.Channel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil && !c.conn.IsClosed() && c.channel != nil && !c.channel.IsClosed() {
		return c.channel, nil
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
	if err := c.connect(); err != nil {
		return nil, fmt.Errorf("rabbitmq reconnect: %w", err)
	}
	log.Printf("RabbitMQ reconnected")
	return c.channel, nil
}

func (c *RabbitMQClient) PublishMessage(ctx context.Context, routingKey MessageRoutingKey, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	ch, err := c.liveChannel()
	if err != nil {
		return err
	}

	return ch.PublishWithContext(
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

func (c *RabbitMQClient) handleReconnect(ctx context.Context) {
	for {
		c.mu.Lock()
		conn, ch := c.conn, c.channel
		c.mu.Unlock()

		// buffered: the library sends the close error synchronously and would block on an unread channel
		connClose := conn.NotifyClose(make(chan *amqp091.Error, 1))
		chanClose := ch.NotifyClose(make(chan *amqp091.Error, 1))

		select {
		case err := <-connClose:
			log.Printf("RabbitMQ connection closed: %v", err)
		case err := <-chanClose:
			log.Printf("RabbitMQ channel closed: %v", err)
		case <-ctx.Done():
			return
		}

		backoff := time.Second
		for {
			_, err := c.liveChannel()
			if err == nil {
				break
			}
			log.Printf("RabbitMQ reconnect failed, retrying in %s: %v", backoff, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, maxReconnectBackoff)
		}
	}
}
