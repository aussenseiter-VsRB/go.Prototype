package user

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service interface {
	Create(ctx context.Context, req CreateUserRequest) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	List(ctx context.Context, filter UserFilter) ([]User, error)
	Update(ctx context.Context, id string, req UpdateUserRequest) (*User, error)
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

func (s *service) Create(ctx context.Context, req CreateUserRequest) (*User, error) {
	if err := s.v.Struct(req); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	return s.repo.Create(ctx, req)
}

func (s *service) GetByID(ctx context.Context, id string) (*User, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	user, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *service) List(ctx context.Context, filter UserFilter) ([]User, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	return s.repo.List(ctx, filter)
}

func (s *service) Update(ctx context.Context, id string, req UpdateUserRequest) (*User, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	if err := s.v.Struct(req); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	user, err := s.repo.Update(ctx, uid, req)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return fmt.Errorf("invalid id: %w", err)
	}

	if err := s.repo.Delete(ctx, uid); err != nil {
		return err
	}

	return nil
}

func parseUUID(id string) (pgtype.UUID, error) {
	var uid pgtype.UUID
	if err := uid.Scan(id); err != nil {
		return uid, fmt.Errorf("scan uuid: %w", err)
	}
	return uid, nil
}
