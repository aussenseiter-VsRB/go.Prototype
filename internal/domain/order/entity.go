package order

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Order struct {
	ID        pgtype.UUID  `json:"id"`
	UserID    pgtype.UUID  `json:"user_id"`
	Status    string       `json:"status"`
	Total     float64      `json:"total"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	DeletedAt *pgtype.Date `json:"deleted_at,omitempty"`
}

type CreateOrderRequest struct {
	UserID string  `json:"user_id" validate:"required,uuid"`
	Total  float64 `json:"total" validate:"required,gt=0"`
}

type OrderFilter struct {
	UserID string `json:"user_id,omitempty"`
	Status string `json:"status,omitempty"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}
