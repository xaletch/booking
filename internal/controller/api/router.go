package api

import (
	"booking-api/internal/controller/api/v1/booking"
	"booking-api/internal/repo"
	"booking-api/pkg/logger"
	"net/http"
)

func NewRouter(br *repo.BookingRepo, log logger.Interface) http.Handler {
	root := http.NewServeMux()
	bookingRouters := booking.NewHandler(br, log)

	root.Handle("/v1/", http.StripPrefix("/v1", bookingRouters.RegisterRoutes()))

	return root
}
