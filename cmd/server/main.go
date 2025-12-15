package main

import (
	"fmt"
	"log"
	"net/http"
	"url-shortener/internal/config"
	"url-shortener/internal/repository"
	service2 "url-shortener/internal/service"

	"url-shortener/internal/delivery"
)

func main() {
	cfg := config.LoadConfig()

	repo, err := repository.NewPostgresRepository(cfg)
	if err != nil {
		log.Fatal(err)
	}

	adService := service2.NewAdvertisementService(repo, cfg.AdServiceHost)

	go service2.ListenRabbit(cfg, adService)

	handler := delivery.NewHTTPHandler(adService)
	fmt.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
