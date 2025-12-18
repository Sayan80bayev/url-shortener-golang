package service

import (
	"encoding/json"
	"time"

	"github.com/streadway/amqp"
)

type Event struct {
	EventType       string    `json:"eventType"`
	AdvertisementId string    `json:"advertisementId"`
	LinkID          string    `json:"linkId"`
	ShortCode       string    `json:"shortCode"`
	Timestamp       time.Time `json:"timestamp"`
}

type RabbitMQProducer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

func NewRabbitMQProducer(conn *amqp.Connection, queue string) (*RabbitMQProducer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	_, err = ch.QueueDeclare(
		queue,
		true,

		false,

		false,

		false,

		nil,
	)
	if err != nil {
		return nil, err
	}

	return &RabbitMQProducer{
		conn:    conn,
		channel: ch,
		queue:   queue,
	}, nil
}

func (p *RabbitMQProducer) PublishEvent(event Event) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.channel.Publish(
		"",

		p.queue,

		false,

		false,

		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)
	return err
}

func (p *RabbitMQProducer) Close() {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}
