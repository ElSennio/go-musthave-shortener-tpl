package service

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"encoding/json"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/repository"
)

type URLService struct {
	urls        repository.URLStorage
	baseURL     string
	idGenerator func() (string, error)
}

func NewURLService(storage repository.URLStorage, baseURL string) *URLService {
	return &URLService{
		urls:    storage,
		baseURL: strings.TrimRight(baseURL, "/"),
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

	originalURL, error := service.urls.Find(id)
	if error != nil {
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

	err = service.urls.Save(strID, originalURL)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	body := service.baseURL + "/" + strID

	res.Header().Set("Content-Type", "text/plain")
	res.WriteHeader(http.StatusCreated)
	fmt.Fprint(res, body)
}

type requestJsonBodyType struct {
	Url string `json:"url"`
}

type resultJsonBodyType struct {
	Result string `json:"result"`
}

func (service *URLService) postJsonBodyMethod(res http.ResponseWriter, req *http.Request) {
	var jsonReqBody requestJsonBodyType

	if err := json.NewDecoder(req.Body).Decode(&jsonReqBody); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}
	originalURL := jsonReqBody.Url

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

	err = service.urls.Save(strID, originalURL)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	body := service.baseURL + "/" + strID

	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusCreated)

	jsonResultBody := resultJsonBodyType{Result: body}
	json.NewEncoder(res).Encode(jsonResultBody)
}
