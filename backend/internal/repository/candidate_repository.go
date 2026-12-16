package repository

import (
	"context"

	"fuga-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CandidateRepository is the only place that reads and writes the candidates table.
type CandidateRepository struct {
	db *gorm.DB
}

func NewCandidateRepository(db *gorm.DB) *CandidateRepository {
	return &CandidateRepository{db: db}
}

func (r *CandidateRepository) Create(ctx context.Context, c *models.Candidate) error {
	return r.db.WithContext(ctx).Create(c).Error
}

// List never loads the CV bytes.
func (r *CandidateRepository) List(ctx context.Context) ([]models.Candidate, error) {
	var list []models.Candidate
	err := r.db.WithContext(ctx).Omit("cv").Order("created_at DESC").Find(&list).Error
	return list, err
}

// FindByID never loads the CV bytes: use FindCV for them.
func (r *CandidateRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Candidate, error) {
	var c models.Candidate
	err := r.db.WithContext(ctx).Omit("cv").Where("id = ?", id).First(&c).Error
	return &c, notFound(err)
}

// FindCV loads only the CV columns.
func (r *CandidateRepository) FindCV(ctx context.Context, id uuid.UUID) (*models.Candidate, error) {
	var c models.Candidate
	err := r.db.WithContext(ctx).
		Select("id", "cv", "cv_filename", "cv_content_type").
		Where("id = ?", id).First(&c).Error
	return &c, notFound(err)
}

// Update writes only the given columns.
func (r *CandidateRepository) Update(ctx context.Context, id uuid.UUID, changes map[string]any) error {
	res := r.db.WithContext(ctx).Model(&models.Candidate{}).Where("id = ?", id).Updates(changes)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateIf writes the columns only if the row also matches cond (a constant SQL
// condition, never user input; values go in args). ErrNotFound means no row matched.
func (r *CandidateRepository) UpdateIf(ctx context.Context, id uuid.UUID, cond string, changes map[string]any, args ...any) error {
	res := r.db.WithContext(ctx).Model(&models.Candidate{}).Where("id = ?", id).Where(cond, args...).Updates(changes)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *CandidateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Candidate{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
