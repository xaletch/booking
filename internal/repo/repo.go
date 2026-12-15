package repo

import (
	"booking-api/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repos struct {
	Booking *BookingRepo
}

func Nev(pg *pgxpool.Pool, log logger.Interface) *Repos {
	return &Repos{
		Booking: NewBookingRepo(pg),
	}
}
