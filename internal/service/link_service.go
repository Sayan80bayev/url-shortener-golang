package service

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"url-shortener/internal/model"
	"url-shortener/internal/repository"
)

const (
	LinkCreated = "LINK_CREATED"
	LinkClicked = "LINK_CLICKED"
)

type LinkService struct {
	repo         repository.LinkRepository
	producer     *RabbitMQProducer
	adServiceURL string
}

func NewLinkService(repo repository.LinkRepository, producer *RabbitMQProducer, adServiceURL string) *LinkService {
	return &LinkService{
		repo:         repo,
		adServiceURL: adServiceURL,
		producer:     producer,
	}
}

func (s *LinkService) CreateShortCode(adID string) (string, error) {
	shortCode := generateShortCode(adID)
	link := model.Link{
		ID:        adID,
		ShortCode: shortCode,
	}

	savedLink, err := s.repo.Save(link)
	if err != nil {
		return "", err
	}

	err = s.producer.PublishEvent(Event{
		EventType:       LinkCreated,
		AdvertisementId: adID,
		LinkID:          savedLink.ID,
		ShortCode:       shortCode,
	})

	if err != nil {
		fmt.Println(err)
	}

	return shortCode, nil
}

func (s *LinkService) GetRedirectURL(shortCode string) (string, error) {
	link, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		return "", err
	}

	err = s.producer.PublishEvent(Event{
		EventType:       LinkClicked,
		AdvertisementId: link.AdvertisementId,
		ShortCode:       link.ShortCode,
		LinkID:          link.ID,
	})

	if err != nil {
		fmt.Println(err)
	}

	return s.adServiceURL + "/api/v1/advertisements/" + link.ID, nil
}

func generateShortCode(id string) string {

	h := sha1.New()
	h.Write([]byte(id))
	return hex.EncodeToString(h.Sum(nil))[:6]
}
