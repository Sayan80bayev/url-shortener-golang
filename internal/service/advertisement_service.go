package service

import (
	"crypto/sha1"
	"encoding/hex"
	"url-shortener/internal/model"
	"url-shortener/internal/repository"
)

type AdvertisementService struct {
	repo         repository.AdRepository
	adServiceURL string
}

func NewAdvertisementService(repo repository.AdRepository, adServiceURL string) *AdvertisementService {
	return &AdvertisementService{
		repo:         repo,
		adServiceURL: adServiceURL,
	}
}

func (s *AdvertisementService) CreateShortCode(adID string) (string, error) {
	shortCode := generateShortCode(adID)
	ad := model.Advertisement{
		ID:        adID,
		ShortCode: shortCode,
	}
	err := s.repo.Save(ad)
	if err != nil {
		return "", err
	}
	return shortCode, nil
}

func (s *AdvertisementService) GetRedirectURL(shortCode string) (string, error) {
	ad, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		return "", err
	}
	return s.adServiceURL + "/api/v1/advertisements/" + ad.ID, nil
}

func generateShortCode(id string) string {

	h := sha1.New()
	h.Write([]byte(id))
	return hex.EncodeToString(h.Sum(nil))[:6]
}
