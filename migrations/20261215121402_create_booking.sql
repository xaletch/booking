-- +goose Up
CREATE TABLE bookings (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  starts_at TIMESTAMP NOT NULL
);

-- +goose Down
DROP TABLE bookings;
