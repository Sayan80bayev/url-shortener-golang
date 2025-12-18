package main

import (
	"fmt"
	"log"
	"net/http"
	"url-shortener/internal/config"
	"url-shortener/internal/repository"
	svc "url-shortener/internal/service"

	"url-shortener/internal/delivery"

	"github.com/streadway/amqp"
)

func main() {
	cfg := config.LoadConfig()

	repo, err := repository.NewPostgresRepository(cfg)
	if err != nil {
		log.Fatal(err)
	}

	conn, err := amqp.Dial(cfg.RabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	producer, err := svc.NewRabbitMQProducer(conn, "links")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	adService := svc.NewLinkService(repo, producer, cfg.AdServiceHost)

	go svc.ListenRabbit(cfg, adService)

	handler := delivery.NewHTTPHandler(adService)
	fmt.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
