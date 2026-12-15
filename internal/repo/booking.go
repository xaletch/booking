package repo

import (
	"booking-api/internal/entity"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepo struct {
	pg     *pgxpool.Pool
}

func NewBookingRepo(pg *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{pg: pg}
}

func (br *BookingRepo) GetAll(ctx context.Context) ([]entity.Booking, error) {
	rows, err := br.pg.Query(ctx, `SELECT id, title, starts_at FROM bookings ORDER BY starts_at`)
	if err != nil {
		return nil, fmt.Errorf("BookingRepo – GetAll - Query %w", err)
	}
	defer rows.Close()

	bookings := []entity.Booking{}
	for rows.Next() {
		var b entity.Booking
		if err := rows.Scan(&b.ID, &b.Title, &b.StartsAt); err != nil {
			return nil, fmt.Errorf("BookingRepo – GetAll - Scan %w", err)
		}
		bookings = append(bookings, b)
	}

	return bookings, rows.Err()
}
