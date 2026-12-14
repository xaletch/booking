package booking

import (
	"fmt"
	"html"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{
	pg *pgxpool.Pool
}

func NewHandler(pg *pgxpool.Pool) *Handler {
	return &Handler{
		pg: pg,
	}
}

func (h *Handler) RegisterRoutes() *http.ServeMux {
	v1 := http.NewServeMux()

	v1.HandleFunc("GET /bookings", GetBookings)

	return v1
}

func GetBookings(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, %q", html.EscapeString(r.URL.Path))
}
