package api

import (
	"booking-api/internal/controller/api/v1/booking"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pg *pgxpool.Pool) http.Handler {
	root := http.NewServeMux()
	bookingRouters := booking.NewHandler(pg)
	
	root.Handle("/v1/", http.StripPrefix("/v1", bookingRouters.RegisterRoutes()))
	return root
}
