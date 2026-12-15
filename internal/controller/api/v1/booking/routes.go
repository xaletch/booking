package booking

import (
	"net/http"
)

func (h *Handler) RegisterRoutes() *http.ServeMux {
	v1 := http.NewServeMux()

	v1.HandleFunc("GET /bookings", h.GetBookings)

	return v1
}
