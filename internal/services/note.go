package services

import (
	"context"
	"errors"
	"strings"
	"uuid"

	"tauma-server/internal/models"
	"tauma-server/internal/repositories"

	"gorm.io/gorm"
)

type NoteService struct {
	repo repositories.NoteRepository
}

func NewNoteService(repo repositories.NoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

type CreateNoteInput struct {
	Name    string
	Content *string
}

type UpdateNoteInput struct {
	ID      uuid.UUID
	Name    string
	Content *string
}

func (s *NoteService) Create(ctx context.Context, input CreateNoteInput) (*models.Note, error) {
	if strings.TrimSpace(input.Name) == "" {
		return nil, ErrInvalidNoteName
	}

	note := models.Note{
		ID:      uuid.NewV4(),
		Name:    input.Name,
		Content: input.Content,
	}

	if err := s.repo.Create(ctx, &note); err != nil {
		return nil, err
	}

	return &note, nil
}

func (s *NoteService) GetAll(ctx context.Context) ([]models.Note, error) {
	return s.repo.GetAll(ctx)
}

func (s *NoteService) GetByID(ctx context.Context, id uuid.UUID) (*models.Note, error) {
	note, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNoteNotFound
		}

		return nil, err
	}

	return note, nil
}

func (s *NoteService) Update(ctx context.Context, input UpdateNoteInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return ErrInvalidNoteName
	}

	note := models.Note{
		ID:      input.ID,
		Name:    input.Name,
		Content: input.Content,
	}

	if err := s.repo.Update(ctx, &note); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNoteNotFound
		}

		return err
	}

	return nil
}

func (s *NoteService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNoteNotFound
		}

		return err
	}

	return nil
}
