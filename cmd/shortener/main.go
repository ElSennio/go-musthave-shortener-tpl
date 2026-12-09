package main

import (
	"fmt"
	"net/http"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/config"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/repository"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/service"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		fmt.Errorf("problem with the progmar configuration")
		panic(err)
	}

	storage := repository.NewMapURLStorage()
	service := services.NewURLService(storage, cfg.BaseURL)
	router := services.NewRouter(service)

	fmt.Printf("Server started work at address %s and base URL %s", cfg.ServerAddress, cfg.BaseURL)
	err = http.ListenAndServe(cfg.ServerAddress, router)
	if err != nil {
		panic(err)
	}
}
