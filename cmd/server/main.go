package main

import (
	"fmt"
	"log"
	"net/http"
	"url-shortener/internal/config"
	"url-shortener/internal/repository"
	svc "url-shortener/internal/service"

	"url-shortener/internal/delivery"
)

func main() {
	cfg := config.LoadConfig()

	repo, err := repository.NewPostgresRepository(cfg)
	if err != nil {
		log.Fatal(err)
	}

	adService := svc.NewAdvertisementService(repo, cfg.AdServiceHost)

	go svc.ListenRabbit(cfg, adService)

	handler := delivery.NewHTTPHandler(adService)
	fmt.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
