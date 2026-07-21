package order

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service interface {
	Create(ctx context.Context, req CreateOrderRequest) (*Order, error)
	GetByID(ctx context.Context, id string) (*Order, error)
	List(ctx context.Context, filter OrderFilter) ([]Order, error)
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

func (s *service) Create(ctx context.Context, req CreateOrderRequest) (*Order, error) {
	if err := s.v.Struct(req); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	var uid pgtype.UUID
	if err := uid.Scan(req.UserID); err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	order := &Order{
		UserID: uid,
		Status: "pending",
		Total:  req.Total,
	}

	return s.repo.Create(ctx, order)
}

func (s *service) GetByID(ctx context.Context, id string) (*Order, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	order, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, fmt.Errorf("order not found")
	}

	return order, nil
}

func (s *service) List(ctx context.Context, filter OrderFilter) ([]Order, error) {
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
