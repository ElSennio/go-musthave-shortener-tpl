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
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/compress"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		slog.Error("problem with the program configuration", "error", err)
		os.Exit(1)
	}

	storage := repository.NewMapURLStorage()
	fileName := "short_urls.json"
	fileStorage, err := repository.NewFileURLDecorator(fileName, storage)
	
	if err != nil {
		fmt.Println(err)
		return
	}
	defer fileStorage.Close()
	
	urlService := service.NewURLService(fileStorage, cfg.BaseURL)
	router := service.NewRouter(urlService)

	fmt.Printf("Server started work at address %s and base URL %s \n", cfg.ServerAddress, cfg.BaseURL)

	reqLog := slog.New(
		slog.NewTextHandler(os.Stdout, nil),
	)

	logRouter := logger.RequestLogger(reqLog, compress.GzipMiddleware(router))

	err = http.ListenAndServe(cfg.ServerAddress, logRouter)
	if err != nil {
		panic(err)
	}
}
