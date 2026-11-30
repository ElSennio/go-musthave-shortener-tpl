package services

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/config"
)

type URLService struct {
	urls        map[string]string
	idGenerator func() (string, error)
}

func NewURLService() *URLService {
	return &URLService{
		urls: make(map[string]string),
	}
}

func generateID() (string, error) {
	b := make([]byte, 6)

	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (service *URLService) generateID() (string, error) {
	if service.idGenerator != nil {
		return service.idGenerator()
	}

	return generateID()
}

func (service *URLService) getMethod(res http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")

	originalURL, exists := service.urls[id]
	if !exists {
		http.NotFound(res, req)
		return
	}

	http.Redirect(res, req, originalURL, http.StatusTemporaryRedirect)
}

func (service *URLService) postMethod(res http.ResponseWriter, req *http.Request) {
	data, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	originalURL := string(data)
    
	if strings.TrimSpace(originalURL) == "" {
        http.Error(res, "Empty URL", http.StatusBadRequest)
		return
	}
    parsedURL, err := url.Parse(originalURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Hostname() == "" {
		http.Error(res, "Invalid URL", http.StatusBadRequest)
		return
	}

	strID, err := service.generateID()
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	service.urls[strID] = originalURL

	body := config.ConfigFlags.BaseURL + "/" + strID

	res.Header().Set("Content-Type", "text/plain")
	res.WriteHeader(http.StatusCreated)
	fmt.Fprint(res, body)
}
