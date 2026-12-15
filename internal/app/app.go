package app

import (
	"booking-api/config"
	"booking-api/internal/controller/api"
	"booking-api/internal/repo"
	"booking-api/pkg/httpserver"
	"booking-api/pkg/logger"
	"booking-api/pkg/postgres"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func runServer(cfg *config.Config, log logger.Interface, handler http.Handler) {
	srv := httpserver.New(handler, httpserver.Port(cfg.Http.Port), httpserver.WithLogger(log))

	if err := srv.Start(); err != nil {
		log.Error("app - runServer - start: ", err)
		return
	}
	log.Info("app - runServer - http server listening on %s", cfg.Http.Port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		log.Info("app - runServer - shutting down")
	case err := <-srv.Notify():
		log.Error("app - runServer - http server: ", err)
	}

	if err := srv.Shutdown(); err != nil {
		log.Error("app - runServer - shutdown: ", err)
	}
}

func Run(cfg *config.Config) {
	log := logger.New("debug")

	// Postgres
	pg, err := postgres.New(cfg.Db.URL)
	if err != nil {
		log.Fatal("app - Run - postgres.New: ", err)
	}
	defer pg.Close()

	repository := repo.Nev(pg, log)
	handler := api.NewRouter(repository, log)
	runServer(cfg, log, handler)
}
