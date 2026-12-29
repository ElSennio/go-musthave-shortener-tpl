package config

import (
	"flag"
	"os"

	"github.com/caarlos0/env/v6"
)

type Config struct {
	ServerAddress   string `env:"SERVER_ADDRESS"`
	BaseURL         string `env:"BASE_URL"`
	FileStoragePath string `env:"FILE_STORAGE_PATH"`
}

func Load() (Config, error) {
	var cfg Config
	flag.StringVar(&cfg.ServerAddress, "a", "localhost:8080", "HTTP server listen address")
	flag.StringVar(&cfg.BaseURL, "b", "http://localhost:8080", "Base URL for shortened links")
	flag.StringVar(&cfg.FileStoragePath, "f", "short_urls.json", "Path to file with the shorten URLs")
	flag.Parse()

	var envFlags Config
	err := env.Parse(&envFlags)
	if err != nil {
		return Config{}, err
	}

	if addr, ok := os.LookupEnv("SERVER_ADDRESS"); ok {
		cfg.ServerAddress = addr
	}
	if baseURL, ok := os.LookupEnv("BASE_URL"); ok {
		cfg.BaseURL = baseURL
	}
	if path, ok := os.LookupEnv("FILE_STORAGE_PATH"); ok {
		cfg.FileStoragePath = path
	}

	return cfg, nil
}