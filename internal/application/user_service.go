package application

import (
	"context"
	"errors"
	"log/slog"

	"meet-helper/internal/domain"
)

type UserService struct {
	repo domain.UserRepository
}

func (s *UserService) Register(ctx context.Context, externalID string) (*domain.User, error) {
	_, err := s.repo.GetByExternalID(ctx, externalID)
	if err == nil {
		return nil, domain.ErrUserAlreadyExists
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	u, err := s.repo.Create(ctx, externalID)
	if err != nil {
		slog.Error("register user failed", "external_id", externalID, "error", err)
		return nil, err
	}
	slog.Info("user registered", "external_id", externalID, "user_id", u.ID)
	return u, nil
}
