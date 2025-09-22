package form

import (
	"context"
	"errors"
	"time"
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

	now := time.Now()
	form.SubmittedAt = now
	form.UpdatedAt = now

	return s.repo.CreateForm(ctx, form)
}

func (s *Service) UpdateForm(ctx context.Context, form Form) error {
	if form.UserID == "" {
		return errors.New("form must have a userID")
	}
	if form.FormType == "" {
		return errors.New("form must have a formType")
	}
	if form.ID == "" {
		return errors.New("form must have a ID")
	}

	form.UpdatedAt = time.Now()

	return s.repo.UpdateForm(ctx, form)
}
