package api

import (
	"booking-api/internal/controller/api/v1/booking"
	"booking-api/internal/repo"
	"booking-api/pkg/logger"
	"net/http"
)

func NewRouter(repo *repo.Repos, log logger.Interface) http.Handler {
	root := http.NewServeMux()
	bookingRouters := booking.NewHandler(repo.Booking, log)

	root.Handle("/v1/", http.StripPrefix("/v1", bookingRouters.RegisterRoutes()))

	return root
}
