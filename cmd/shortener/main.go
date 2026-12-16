package main

import (
	"fmt"
	"net/http"
	"os"

	"log/slog"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/config"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/logger"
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
	urlService := service.NewURLService(storage, cfg.BaseURL)
	router := service.NewRouter(urlService)

	fmt.Printf("Server started work at address %s and base URL %s \n", cfg.ServerAddress, cfg.BaseURL)

	reqLog := slog.New(
		slog.NewTextHandler(os.Stdout, nil),
	)

	logRouter := logger.RequestLogger(reqLog, router)

	err = http.ListenAndServe(cfg.ServerAddress, logRouter)
	if err != nil {
		panic(err)
	}
}
