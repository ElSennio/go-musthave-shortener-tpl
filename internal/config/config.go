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

	// addtional Config object to check whether environment variable are set
	// rewrite parameters of the main Config object in that case
	var envFlags Config
	err := env.Parse(&envFlags)
	if err != nil {
		return Config{}, err
	}

	if envFlags.ServerAddress != "" {
		cfg.ServerAddress = envFlags.ServerAddress
	}
	if envFlags.BaseURL != "" {
		cfg.BaseURL = envFlags.BaseURL
	}

	// this is only in case when we use -f=""
	if path, ok := os.LookupEnv("FILE_STORAGE_PATH"); ok {
		cfg.FileStoragePath = path
	}

	return cfg, nil
}
