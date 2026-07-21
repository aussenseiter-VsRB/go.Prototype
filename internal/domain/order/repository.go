package order

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, order *Order) (*Order, error)
	GetByID(ctx context.Context, id pgtype.UUID) (*Order, error)
	List(ctx context.Context, filter OrderFilter) ([]Order, error)
	Delete(ctx context.Context, id pgtype.UUID) error
}

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) Create(ctx context.Context, order *Order) (*Order, error) {
	query := `INSERT INTO orders (user_id, status, total) VALUES ($1, $2, $3) RETURNING id, user_id, status, total, created_at, updated_at`

	var o Order
	err := r.pool.QueryRow(ctx, query, order.UserID, order.Status, order.Total).Scan(
		&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *repository) GetByID(ctx context.Context, id pgtype.UUID) (*Order, error) {
	query := `SELECT id, user_id, status, total, created_at, updated_at FROM orders WHERE id = $1 AND deleted_at IS NULL`

	var o Order
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &o, nil
}

func (r *repository) List(ctx context.Context, filter OrderFilter) ([]Order, error) {
	query := `SELECT id, user_id, status, total, created_at, updated_at FROM orders WHERE deleted_at IS NULL`
	var args []interface{}
	argIdx := 1

	if filter.UserID != "" {
		query += ` AND user_id = $` + string(rune('0'+argIdx))
		var uid pgtype.UUID
		uid.Scan(filter.UserID)
		args = append(args, uid)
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

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	return orders, rows.Err()
}

func (r *repository) Delete(ctx context.Context, id pgtype.UUID) error {
	query := `UPDATE orders SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
