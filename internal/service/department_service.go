package service

import (
	"context"
	"errors"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
	apperrors "hris-backend/pkg/errors"

	"gorm.io/gorm"
)

// DepartmentService handles department business logic
type DepartmentService struct {
	repo repository.DepartmentRepository
}

// NewDepartmentService creates a new department service
func NewDepartmentService(repo repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

// CreateInput represents department creation data
type CreateDepartmentInput struct {
	Name        string
	Code        string
	ParentUUID  *string // UUID of parent department
	ManagerUUID *string // UUID of manager employee
	Description string
}

// Create creates a new department
func (s *DepartmentService) Create(ctx context.Context, input *CreateDepartmentInput) (*entity.Department, error) {
	// Check if code already exists
	_, err := s.repo.FindByCode(ctx, input.Code)
	if err == nil {
		return nil, apperrors.Conflict("Department code already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServer(err)
	}

	// Resolve parent UUID to ID if provided
	var parentID *int64
	if input.ParentUUID != nil && *input.ParentUUID != "" {
		parent, err := s.repo.FindByUUID(ctx, *input.ParentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Parent Department")
			}
			return nil, apperrors.InternalServer(err)
		}
		parentID = &parent.ID
	}

	dept := &entity.Department{
		Name:        input.Name,
		Code:        input.Code,
		ParentID:    parentID,
		ManagerID:   nil, // Manager will be linked separately via employee service
		Description: input.Description,
		IsActive:    true,
	}

	if err := s.repo.Create(ctx, dept); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return dept, nil
}

// GetByID retrieves a department by internal ID
func (s *DepartmentService) GetByID(ctx context.Context, id int64) (*entity.Department, error) {
	dept, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Department")
		}
		return nil, apperrors.InternalServer(err)
	}
	return dept, nil
}

// GetByUUID retrieves a department by UUID
func (s *DepartmentService) GetByUUID(ctx context.Context, uuid string) (*entity.Department, error) {
	dept, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Department")
		}
		return nil, apperrors.InternalServer(err)
	}
	return dept, nil
}

// GetAll retrieves all departments with pagination
func (s *DepartmentService) GetAll(ctx context.Context, page, limit int, search string) ([]entity.Department, int64, error) {
	return s.repo.FindAll(ctx, page, limit, search)
}

// UpdateDepartmentInput represents department update data
type UpdateDepartmentInput struct {
	Name        string
	Code        string
	ParentUUID  *string
	ManagerUUID *string
	Description string
	IsActive    bool
}

// Update updates a department by UUID
func (s *DepartmentService) Update(ctx context.Context, uuid string, input *UpdateDepartmentInput) (*entity.Department, error) {
	dept, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Department")
		}
		return nil, apperrors.InternalServer(err)
	}

	// Check if new code conflicts with existing
	if input.Code != dept.Code {
		existing, err := s.repo.FindByCode(ctx, input.Code)
		if err == nil && existing.ID != dept.ID {
			return nil, apperrors.Conflict("Department code already exists")
		}
	}

	// Resolve parent UUID to ID if provided
	var parentID *int64
	if input.ParentUUID != nil && *input.ParentUUID != "" {
		parent, err := s.repo.FindByUUID(ctx, *input.ParentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Parent Department")
			}
			return nil, apperrors.InternalServer(err)
		}
		parentID = &parent.ID
	}

	dept.Name = input.Name
	dept.Code = input.Code
	dept.ParentID = parentID
	dept.Description = input.Description
	dept.IsActive = input.IsActive

	if err := s.repo.Update(ctx, dept); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return dept, nil
}

// Delete deletes a department by UUID
func (s *DepartmentService) Delete(ctx context.Context, uuid string) error {
	dept, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("Department")
		}
		return apperrors.InternalServer(err)
	}

	if err := s.repo.Delete(ctx, dept.ID); err != nil {
		return apperrors.InternalServer(err)
	}

	return nil
}
