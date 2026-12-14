package main

import (
	"booking-api/config"
	"booking-api/internal/app"

	"log"
)

func main() {
	cfg, err := config.NewConfig()

	if err != nil {
		log.Fatalf("CONFIG ERROR: %s", err)
	}

	app.Run(cfg)
}
