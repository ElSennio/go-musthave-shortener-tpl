package service

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(service *URLService) http.Handler {
	r := chi.NewRouter()

	r.Post("/", service.postMethod)
	r.Post("/api/shorten", service.postJsonBodyMethod)
	r.Get("/{id}", service.getMethod)

	r.NotFound(badRequest)
	r.MethodNotAllowed(badRequest)

	return r
}

func badRequest(res http.ResponseWriter, req *http.Request) {
	http.Error(res, "Bad request", http.StatusBadRequest)
}
