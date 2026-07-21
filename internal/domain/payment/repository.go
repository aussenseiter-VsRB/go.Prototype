package payment

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, payment *Payment) (*Payment, error)
	GetByID(ctx context.Context, id pgtype.UUID) (*Payment, error)
	List(ctx context.Context, filter PaymentFilter) ([]Payment, error)
	Delete(ctx context.Context, id pgtype.UUID) error
}

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) Create(ctx context.Context, payment *Payment) (*Payment, error) {
	query := `INSERT INTO payments (order_id, amount, status, method) VALUES ($1, $2, $3, $4) RETURNING id, order_id, amount, status, method, created_at, updated_at`

	var p Payment
	err := r.pool.QueryRow(ctx, query, payment.OrderID, payment.Amount, payment.Status, payment.Method).Scan(
		&p.ID, &p.OrderID, &p.Amount, &p.Status, &p.Method, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *repository) GetByID(ctx context.Context, id pgtype.UUID) (*Payment, error) {
	query := `SELECT id, order_id, amount, status, method, created_at, updated_at FROM payments WHERE id = $1 AND deleted_at IS NULL`

	var p Payment
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.OrderID, &p.Amount, &p.Status, &p.Method, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}

func (r *repository) List(ctx context.Context, filter PaymentFilter) ([]Payment, error) {
	query := `SELECT id, order_id, amount, status, method, created_at, updated_at FROM payments WHERE deleted_at IS NULL`
	var args []interface{}
	argIdx := 1

	if filter.OrderID != "" {
		query += ` AND order_id = $` + string(rune('0'+argIdx))
		var oid pgtype.UUID
		oid.Scan(filter.OrderID)
		args = append(args, oid)
		argIdx++
	}
	if filter.Status != "" {
		query += ` AND status = $` + string(rune('0'+argIdx))
		args = append(args, filter.Status)
		argIdx++
	}

	query += ` ORDER BY created_at DESC LIMIT $` + string(rune('0'+argIdx)) + ` OFFSET $` + string(rune('0'+argIdx+1))
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ID, &p.OrderID, &p.Amount, &p.Status, &p.Method, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, rows.Err()
}

func (r *repository) Delete(ctx context.Context, id pgtype.UUID) error {
	query := `UPDATE payments SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
