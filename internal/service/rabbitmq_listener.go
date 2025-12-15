package service

import (
	"encoding/json"
	"log"
	"url-shortener/internal/config"

	"github.com/streadway/amqp"
)

type AdCreatedEvent struct {
	EventType       string `json:"eventType"`
	AdvertisementId string `json:"advertisementId"`
	UserId          string `json:"userId"`
	Timestamp       string `json:"timestamp"`
}

func ListenRabbit(cfg *config.Config, adService *AdvertisementService) {
	conn, err := amqp.Dial(cfg.RabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("advertisements", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to consume messages: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var event AdCreatedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Println("Failed to parse event:", err)
				continue
			}

			if event.EventType == "ADVERTISEMENT_CREATED" {
				shortCode, err := adService.CreateShortCode(event.AdvertisementId)
				if err != nil {
					log.Println("Failed to create short code:", err)
					continue
				}
				log.Printf("Advertisement %s -> ShortCode: %s", event.AdvertisementId, shortCode)
			}
		}
	}()

	log.Println("Listening to RabbitMQ...")
	<-forever
}
