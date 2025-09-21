package form

import (
	"context"
	"errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetFormsByUser(ctx context.Context, userID string) ([]Form, error) {
	if userID == "" {
		return nil, errors.New("userID cannot be empty")
	}
	return s.repo.GetFormsByUser(ctx, userID)
}

func (s *Service) CreateForm(ctx context.Context, form Form) error {
	if form.UserID == "" {
		return errors.New("form must have a userID")
	}
	if form.FormType == "" {
		return errors.New("form must have a formType")
	}
	return s.repo.CreateForm(ctx, form)
}
