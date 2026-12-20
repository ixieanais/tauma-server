package repositories

import (
	"context"
	"uuid"

	"tauma-server/internal/models"

	"gorm.io/gorm"
)

type NoteRepository interface {
	Create(ctx context.Context, note *models.Note) error
	GetAll(ctx context.Context) ([]models.Note, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Note, error)
	Update(ctx context.Context, note *models.Note) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type noteRepository struct {
	db *gorm.DB
}

func NewNoteRepository(db *gorm.DB) NoteRepository {
	return &noteRepository{db: db}
}

func (r *noteRepository) Create(ctx context.Context, note *models.Note) error {
	return r.db.WithContext(ctx).Create(note).Error
}

func (r *noteRepository) GetAll(ctx context.Context) ([]models.Note, error) {
	var notes []models.Note
	err := r.db.WithContext(ctx).Order("name asc").Find(&notes).Error
	return notes, err
}

func (r *noteRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Note, error) {
	var note models.Note
	if err := r.db.WithContext(ctx).First(&note, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &note, nil
}

func (r *noteRepository) Update(ctx context.Context, note *models.Note) error {
	result := r.db.WithContext(ctx).Model(&models.Note{}).Where("id = ?", note.ID).Select("Name", "Content").Updates(note)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *noteRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Note{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
