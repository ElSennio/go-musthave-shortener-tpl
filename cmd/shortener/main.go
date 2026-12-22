package main

import (
	"net/http"
	"os"

	"log/slog"

	"github.com/ElSennio/go-musthave-shortener-tpl/internal/compress"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/config"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/logger"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/service"
	"github.com/ElSennio/go-musthave-shortener-tpl/internal/storage"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg, err := config.Load()

	if err != nil {
		log.Error("problem with the program configuration", "error", err)
		os.Exit(1)
	}

	var urlStorage storage.URLStorage = storage.NewMemoryStorage()
	if cfg.FileStoragePath != "" {
		fileStorage, err := storage.NewFileStorage(cfg.FileStoragePath, urlStorage)

		if err != nil {
			log.Error("failed to initialize file storage",
				"error", err,
				"storage_file", cfg.FileStoragePath,
			)
			os.Exit(1)
		}
		defer fileStorage.Close()
		urlStorage = fileStorage
	}

	urlService := service.NewURLService(urlStorage, cfg.BaseURL)
	router := service.NewRouter(urlService)

	log.Info("sever started",
		"address", cfg.ServerAddress,
		"base_url", cfg.BaseURL,
		"storage file", cfg.FileStoragePath,
	)

	logRouter := logger.RequestLogger(log, compress.GzipMiddleware(router))

	err = http.ListenAndServe(cfg.ServerAddress, logRouter)
	if err != nil {
		log.Error("server stopped with error", "error", err)
	}
}
