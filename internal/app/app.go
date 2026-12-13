package app

import (
	"booking-api/config"
	"booking-api/pkg/httpserver"
	"booking-api/pkg/postgres"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func runServer(cfg *config.Config) {
	mux := http.NewServeMux()
	srv := httpserver.New(mux, httpserver.Port(cfg.Http.Port))

	if err := srv.Start(); err != nil {
		log.Println("app - runServer - start: ", err)
		return
	}
	log.Println("app - runServer - http server listening on", cfg.Http.Port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		log.Println("app - runServer - shutting down")
	case err := <-srv.Notify():
		log.Println("app - runServer - http server: ", err)
	}

	if err := srv.Shutdown(); err != nil {
		log.Println("app - runServer - shutdown: ", err)
	}
}

func Run(cfg *config.Config) {
	// Postgres
	pg, err := postgres.New(cfg.Db.URL)
	if err != nil {
		log.Fatal("app - Run - postgres.New: ", err)
	}
	defer pg.Close()

	runServer(cfg)
}
