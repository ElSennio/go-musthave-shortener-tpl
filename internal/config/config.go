package config

import (
	"flag"
	"github.com/caarlos0/env/v6"
)

type Config struct {
	ServerAddress string `env:"SERVER_ADDRESS"`
	BaseURL       string `env:"BASE_URL"`
}

func Load() (Config, error) {
	var cfg Config
	flag.StringVar(&cfg.ServerAddress, "a", "localhost:8080", "HTTP server listen address")
	flag.StringVar(&cfg.BaseURL, "b", "http://localhost:8080", "Base URL for shortened links")
	flag.Parse()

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

	return cfg, nil
}
