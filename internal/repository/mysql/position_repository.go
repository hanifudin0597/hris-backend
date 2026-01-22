package mysql

import (
	"context"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type positionRepository struct {
	db *gorm.DB
}

// NewPositionRepository creates a new position repository
func NewPositionRepository(db *gorm.DB) repository.PositionRepository {
	return &positionRepository{db: db}
}

func (r *positionRepository) Create(ctx context.Context, pos *entity.Position) error {
	return r.db.WithContext(ctx).Create(pos).Error
}

func (r *positionRepository) FindByID(ctx context.Context, id int64) (*entity.Position, error) {
	var pos entity.Position
	err := r.db.WithContext(ctx).
		Preload("Department").
		First(&pos, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &pos, nil
}

func (r *positionRepository) FindByUUID(ctx context.Context, uuid string) (*entity.Position, error) {
	var pos entity.Position
	err := r.db.WithContext(ctx).
		Preload("Department").
		First(&pos, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &pos, nil
}

func (r *positionRepository) FindByCode(ctx context.Context, code string) (*entity.Position, error) {
	var pos entity.Position
	err := r.db.WithContext(ctx).First(&pos, "code = ?", code).Error
	if err != nil {
		return nil, err
	}
	return &pos, nil
}

func (r *positionRepository) FindAll(ctx context.Context, page, limit int, search string, departmentID int64) ([]entity.Position, int64, error) {
	var positions []entity.Position
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Position{})

	if search != "" {
		query = query.Where("title LIKE ? OR code LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if departmentID > 0 {
		query = query.Where("department_id = ?", departmentID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Department").
		Offset(offset).
		Limit(limit).
		Order("title ASC").
		Find(&positions).Error

	return positions, total, err
}

func (r *positionRepository) Update(ctx context.Context, pos *entity.Position) error {
	return r.db.WithContext(ctx).Save(pos).Error
}

func (r *positionRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&entity.Position{}, "id = ?", id).Error
}
