package booking

import (
	"booking-api/internal/repo"
	"booking-api/pkg/logger"
	"encoding/json"
	"net/http"
)

type Handler struct {
	repo   *repo.BookingRepo
	logger logger.Interface
}

func NewHandler(br *repo.BookingRepo, log logger.Interface) *Handler {
	return &Handler{repo: br, logger: log}
}

func (h *Handler) GetBookings(w http.ResponseWriter, req *http.Request) {
	bookings, err := h.repo.GetAll(req.Context())
	if err != nil {
		h.logger.Error("GetBookings - GetAll: %w", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}
