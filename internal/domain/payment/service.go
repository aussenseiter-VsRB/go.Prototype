package payment

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service interface {
	Create(ctx context.Context, req CreatePaymentRequest) (*Payment, error)
	GetByID(ctx context.Context, id string) (*Payment, error)
	List(ctx context.Context, filter PaymentFilter) ([]Payment, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo Repository
	v    *validator.Validate
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
		v:    validator.New(),
	}
}

func (s *service) Create(ctx context.Context, req CreatePaymentRequest) (*Payment, error) {
	if err := s.v.Struct(req); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	var oid pgtype.UUID
	if err := oid.Scan(req.OrderID); err != nil {
		return nil, fmt.Errorf("invalid order_id: %w", err)
	}

	payment := &Payment{
		OrderID: oid,
		Amount:  req.Amount,
		Status:  "pending",
		Method:  req.Method,
	}

	return s.repo.Create(ctx, payment)
}

func (s *service) GetByID(ctx context.Context, id string) (*Payment, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	payment, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, fmt.Errorf("payment not found")
	}

	return payment, nil
}

func (s *service) List(ctx context.Context, filter PaymentFilter) ([]Payment, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	return s.repo.List(ctx, filter)
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return fmt.Errorf("invalid id: %w", err)
	}

	return s.repo.Delete(ctx, uid)
}

func parseUUID(id string) (pgtype.UUID, error) {
	var uid pgtype.UUID
	if err := uid.Scan(id); err != nil {
		return uid, fmt.Errorf("scan uuid: %w", err)
	}
	return uid, nil
}
