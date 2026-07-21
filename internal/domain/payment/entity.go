package payment

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Payment struct {
	ID          pgtype.UUID  `json:"id"`
	OrderID     pgtype.UUID  `json:"order_id"`
	Amount      float64      `json:"amount"`
	Status      string       `json:"status"`
	Method      string       `json:"method"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DeletedAt   *pgtype.Date `json:"deleted_at,omitempty"`
}

type CreatePaymentRequest struct {
	OrderID string  `json:"order_id" validate:"required,uuid"`
	Amount  float64 `json:"amount" validate:"required,gt=0"`
	Method  string  `json:"method" validate:"required,oneof=credit_card debit_card pix boleto"`
}

type PaymentFilter struct {
	OrderID string `json:"order_id,omitempty"`
	Status  string `json:"status,omitempty"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
}
