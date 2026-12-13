package app

import (
	"booking-api/config"
	"booking-api/pkg/postgres"
	"log"
)

func Run(cfg *config.Config) {

	// Postgres
	pg, err := postgres.New(cfg.Db.URL)
	if err != nil {
		log.Fatal("app - Run - postgres.New: ", err)
	}
	defer pg.Close()
}
