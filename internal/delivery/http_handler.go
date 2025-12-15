package delivery

import (
	"log"
	"net/http"
	"url-shortener/internal/service"
)

type HTTPHandler struct {
	adService *service.AdvertisementService
}

func NewHTTPHandler(adService *service.AdvertisementService) http.Handler {
	h := &HTTPHandler{adService: adService}
	mux := http.NewServeMux()
	mux.HandleFunc("/get/", h.redirect)
	return mux
}

func (h *HTTPHandler) redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/get/"):]
	if shortCode == "" {
		http.Error(w, "Missing short code", http.StatusBadRequest)
		return
	}

	url, err := h.adService.GetRedirectURL(shortCode)
	if err != nil {
		http.Error(w, "Advertisement not found", http.StatusNotFound)
		return
	}

	log.Printf("Redirecting %s -> %s", shortCode, url)
	http.Redirect(w, r, url, http.StatusFound)
}
