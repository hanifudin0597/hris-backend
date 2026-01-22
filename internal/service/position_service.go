package service

import (
	"context"
	"errors"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
	apperrors "hris-backend/pkg/errors"

	"gorm.io/gorm"
)

// PositionService handles position business logic
type PositionService struct {
	repo     repository.PositionRepository
	deptRepo repository.DepartmentRepository
}

// NewPositionService creates a new position service
func NewPositionService(repo repository.PositionRepository, deptRepo repository.DepartmentRepository) *PositionService {
	return &PositionService{repo: repo, deptRepo: deptRepo}
}

// CreatePositionInput represents position creation data
type CreatePositionInput struct {
	Title          string
	Code           string
	Level          string
	DepartmentUUID *string // UUID of department
	Description    string
}

// Create creates a new position
func (s *PositionService) Create(ctx context.Context, input *CreatePositionInput) (*entity.Position, error) {
	// Check if code already exists
	_, err := s.repo.FindByCode(ctx, input.Code)
	if err == nil {
		return nil, apperrors.Conflict("Position code already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServer(err)
	}

	// Validate level
	if input.Level != "" && !entity.IsValidLevel(input.Level) {
		return nil, apperrors.Validation("Invalid position level")
	}

	// Resolve department UUID to ID if provided
	var departmentID *int64
	if input.DepartmentUUID != nil && *input.DepartmentUUID != "" {
		dept, err := s.deptRepo.FindByUUID(ctx, *input.DepartmentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Department")
			}
			return nil, apperrors.InternalServer(err)
		}
		departmentID = &dept.ID
	}

	pos := &entity.Position{
		Title:        input.Title,
		Code:         input.Code,
		Level:        input.Level,
		DepartmentID: departmentID,
		Description:  input.Description,
		IsActive:     true,
	}

	if err := s.repo.Create(ctx, pos); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return pos, nil
}

// GetByID retrieves a position by internal ID
func (s *PositionService) GetByID(ctx context.Context, id int64) (*entity.Position, error) {
	pos, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Position")
		}
		return nil, apperrors.InternalServer(err)
	}
	return pos, nil
}

// GetByUUID retrieves a position by UUID
func (s *PositionService) GetByUUID(ctx context.Context, uuid string) (*entity.Position, error) {
	pos, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Position")
		}
		return nil, apperrors.InternalServer(err)
	}
	return pos, nil
}

// GetAll retrieves all positions with pagination
func (s *PositionService) GetAll(ctx context.Context, page, limit int, search, departmentUUID string) ([]entity.Position, int64, error) {
	var departmentID int64
	if departmentUUID != "" {
		dept, err := s.deptRepo.FindByUUID(ctx, departmentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, apperrors.NotFound("Department")
			}
			return nil, 0, apperrors.InternalServer(err)
		}
		departmentID = dept.ID
	}
	return s.repo.FindAll(ctx, page, limit, search, departmentID)
}

// UpdatePositionInput represents position update data
type UpdatePositionInput struct {
	Title          string
	Code           string
	Level          string
	DepartmentUUID *string
	Description    string
	IsActive       bool
}

// Update updates a position by UUID
func (s *PositionService) Update(ctx context.Context, uuid string, input *UpdatePositionInput) (*entity.Position, error) {
	pos, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Position")
		}
		return nil, apperrors.InternalServer(err)
	}

	// Check if new code conflicts with existing
	if input.Code != pos.Code {
		existing, err := s.repo.FindByCode(ctx, input.Code)
		if err == nil && existing.ID != pos.ID {
			return nil, apperrors.Conflict("Position code already exists")
		}
	}

	// Validate level
	if input.Level != "" && !entity.IsValidLevel(input.Level) {
		return nil, apperrors.Validation("Invalid position level")
	}

	// Resolve department UUID to ID if provided
	var departmentID *int64
	if input.DepartmentUUID != nil && *input.DepartmentUUID != "" {
		dept, err := s.deptRepo.FindByUUID(ctx, *input.DepartmentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Department")
			}
			return nil, apperrors.InternalServer(err)
		}
		departmentID = &dept.ID
	}

	pos.Title = input.Title
	pos.Code = input.Code
	pos.Level = input.Level
	pos.DepartmentID = departmentID
	pos.Description = input.Description
	pos.IsActive = input.IsActive

	if err := s.repo.Update(ctx, pos); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return pos, nil
}

// Delete deletes a position by UUID
func (s *PositionService) Delete(ctx context.Context, uuid string) error {
	pos, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("Position")
		}
		return apperrors.InternalServer(err)
	}

	if err := s.repo.Delete(ctx, pos.ID); err != nil {
		return apperrors.InternalServer(err)
	}

	return nil
}
