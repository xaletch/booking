package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		Http http
		Db   db
	}

	http struct {
		Port int `env:"PORT,required"`
	}

	db struct {
		URL     string `env:"DATABASE_URL,required"`
	}
)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	return cfg, nil
}
