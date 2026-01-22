package service

import (
	"context"
	"errors"
	"time"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
	"hris-backend/internal/utils"
	apperrors "hris-backend/pkg/errors"

	"gorm.io/gorm"
)

// EmployeeService handles employee business logic
type EmployeeService struct {
	employeeRepo   repository.EmployeeRepository
	userRepo       repository.UserRepository
	departmentRepo repository.DepartmentRepository
	positionRepo   repository.PositionRepository
}

// NewEmployeeService creates a new employee service
func NewEmployeeService(
	employeeRepo repository.EmployeeRepository,
	userRepo repository.UserRepository,
	departmentRepo repository.DepartmentRepository,
	positionRepo repository.PositionRepository,
) *EmployeeService {
	return &EmployeeService{
		employeeRepo:   employeeRepo,
		userRepo:       userRepo,
		departmentRepo: departmentRepo,
		positionRepo:   positionRepo,
	}
}

// CreateEmployeeInput represents employee creation data
type CreateEmployeeInput struct {
	EmployeeNumber           string
	FirstName                string
	LastName                 string
	Email                    string
	Phone                    string
	DateOfBirth              *string
	Gender                   string
	MaritalStatus            string
	Address                  string
	City                     string
	Province                 string
	PostalCode               string
	Country                  string
	DepartmentUUID           *string // UUID of department
	PositionUUID             *string // UUID of position
	ManagerUUID              *string // UUID of manager employee
	EmploymentType           string
	EmploymentStatus         string
	JoinDate                 string
	EndDate                  *string
	ProbationEndDate         *string
	BankName                 string
	BankAccountNumber        string
	BankAccountHolder        string
	EmergencyContactName     string
	EmergencyContactPhone    string
	EmergencyContactRelation string
	CreateUserAccount        bool
}

// Create creates a new employee
func (s *EmployeeService) Create(ctx context.Context, input *CreateEmployeeInput) (*entity.Employee, error) {
	// Check if employee number already exists
	_, err := s.employeeRepo.FindByEmployeeNumber(ctx, input.EmployeeNumber)
	if err == nil {
		return nil, apperrors.Conflict("Employee number already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServer(err)
	}

	// Check if email already exists
	_, err = s.employeeRepo.FindByEmail(ctx, input.Email)
	if err == nil {
		return nil, apperrors.Conflict("Email already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServer(err)
	}

	var userID *int64

	// Create user account if requested
	if input.CreateUserAccount {
		// Generate temporary password
		tempPassword := input.EmployeeNumber + "@Hris123"
		hashedPassword, err := utils.HashPassword(tempPassword)
		if err != nil {
			return nil, apperrors.InternalServer(err)
		}

		user := &entity.User{
			Email:        input.Email,
			PasswordHash: hashedPassword,
			Role:         entity.RoleEmployee,
			IsActive:     true,
		}

		if err := s.userRepo.Create(ctx, user); err != nil {
			return nil, apperrors.InternalServer(err)
		}
		userID = &user.ID
	}

	// Resolve UUIDs to internal IDs
	var departmentID, positionID, managerID *int64

	if input.DepartmentUUID != nil && *input.DepartmentUUID != "" {
		dept, err := s.departmentRepo.FindByUUID(ctx, *input.DepartmentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Department")
			}
			return nil, apperrors.InternalServer(err)
		}
		departmentID = &dept.ID
	}

	if input.PositionUUID != nil && *input.PositionUUID != "" {
		pos, err := s.positionRepo.FindByUUID(ctx, *input.PositionUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Position")
			}
			return nil, apperrors.InternalServer(err)
		}
		positionID = &pos.ID
	}

	if input.ManagerUUID != nil && *input.ManagerUUID != "" {
		manager, err := s.employeeRepo.FindByUUID(ctx, *input.ManagerUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Manager")
			}
			return nil, apperrors.InternalServer(err)
		}
		managerID = &manager.ID
	}

	emp := &entity.Employee{
		UserID:                   userID,
		EmployeeNumber:           input.EmployeeNumber,
		FirstName:                input.FirstName,
		LastName:                 input.LastName,
		FullName:                 input.FirstName + " " + input.LastName,
		Email:                    input.Email,
		Phone:                    input.Phone,
		DateOfBirth:              input.DateOfBirth,
		Gender:                   input.Gender,
		MaritalStatus:            input.MaritalStatus,
		Address:                  input.Address,
		City:                     input.City,
		Province:                 input.Province,
		PostalCode:               input.PostalCode,
		Country:                  input.Country,
		DepartmentID:             departmentID,
		PositionID:               positionID,
		ManagerID:                managerID,
		EmploymentType:           input.EmploymentType,
		EmploymentStatus:         input.EmploymentStatus,
		JoinDate:                 input.JoinDate,
		EndDate:                  input.EndDate,
		ProbationEndDate:         input.ProbationEndDate,
		BankName:                 input.BankName,
		BankAccountNumber:        input.BankAccountNumber,
		BankAccountHolder:        input.BankAccountHolder,
		EmergencyContactName:     input.EmergencyContactName,
		EmergencyContactPhone:    input.EmergencyContactPhone,
		EmergencyContactRelation: input.EmergencyContactRelation,
		IsActive:                 true,
	}

	if err := s.employeeRepo.Create(ctx, emp); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return emp, nil
}

// GetByID retrieves an employee by internal ID
func (s *EmployeeService) GetByID(ctx context.Context, id int64) (*entity.Employee, error) {
	emp, err := s.employeeRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Employee")
		}
		return nil, apperrors.InternalServer(err)
	}
	return emp, nil
}

// GetByUUID retrieves an employee by UUID
func (s *EmployeeService) GetByUUID(ctx context.Context, uuid string) (*entity.Employee, error) {
	emp, err := s.employeeRepo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Employee")
		}
		return nil, apperrors.InternalServer(err)
	}
	return emp, nil
}

// GetByUserID retrieves an employee by user ID
func (s *EmployeeService) GetByUserID(ctx context.Context, userID int64) (*entity.Employee, error) {
	emp, err := s.employeeRepo.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Employee")
		}
		return nil, apperrors.InternalServer(err)
	}
	return emp, nil
}

// GetAll retrieves all employees with pagination
func (s *EmployeeService) GetAll(ctx context.Context, page, limit int, search, departmentUUID, status string) ([]entity.Employee, int64, error) {
	var departmentID int64
	if departmentUUID != "" {
		dept, err := s.departmentRepo.FindByUUID(ctx, departmentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, apperrors.NotFound("Department")
			}
			return nil, 0, apperrors.InternalServer(err)
		}
		departmentID = dept.ID
	}
	return s.employeeRepo.FindAll(ctx, page, limit, search, departmentID, status)
}

// UpdateEmployeeInput represents employee update data
type UpdateEmployeeInput struct {
	FirstName                string
	LastName                 string
	Phone                    string
	DateOfBirth              *string
	Gender                   string
	MaritalStatus            string
	Address                  string
	City                     string
	Province                 string
	PostalCode               string
	Country                  string
	DepartmentUUID           *string
	PositionUUID             *string
	ManagerUUID              *string
	EmploymentType           string
	EmploymentStatus         string
	EndDate                  *string
	ProbationEndDate         *string
	BankName                 string
	BankAccountNumber        string
	BankAccountHolder        string
	EmergencyContactName     string
	EmergencyContactPhone    string
	EmergencyContactRelation string
	IsActive                 bool
}

// Update updates an employee by UUID
func (s *EmployeeService) Update(ctx context.Context, uuid string, input *UpdateEmployeeInput, updatedByID int64) (*entity.Employee, error) {
	emp, err := s.employeeRepo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Employee")
		}
		return nil, apperrors.InternalServer(err)
	}

	// Resolve UUIDs to internal IDs
	var departmentID, positionID, managerID *int64

	if input.DepartmentUUID != nil && *input.DepartmentUUID != "" {
		dept, err := s.departmentRepo.FindByUUID(ctx, *input.DepartmentUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Department")
			}
			return nil, apperrors.InternalServer(err)
		}
		departmentID = &dept.ID
	}

	if input.PositionUUID != nil && *input.PositionUUID != "" {
		pos, err := s.positionRepo.FindByUUID(ctx, *input.PositionUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Position")
			}
			return nil, apperrors.InternalServer(err)
		}
		positionID = &pos.ID
	}

	if input.ManagerUUID != nil && *input.ManagerUUID != "" {
		manager, err := s.employeeRepo.FindByUUID(ctx, *input.ManagerUUID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound("Manager")
			}
			return nil, apperrors.InternalServer(err)
		}
		managerID = &manager.ID
	}

	// Track department/position changes for history
	deptChanged := (emp.DepartmentID == nil && departmentID != nil) ||
		(emp.DepartmentID != nil && departmentID == nil) ||
		(emp.DepartmentID != nil && departmentID != nil && *emp.DepartmentID != *departmentID)

	posChanged := (emp.PositionID == nil && positionID != nil) ||
		(emp.PositionID != nil && positionID == nil) ||
		(emp.PositionID != nil && positionID != nil && *emp.PositionID != *positionID)

	prevDeptID := emp.DepartmentID
	prevPosID := emp.PositionID

	// Update fields
	emp.FirstName = input.FirstName
	emp.LastName = input.LastName
	emp.FullName = input.FirstName + " " + input.LastName
	emp.Phone = input.Phone
	emp.DateOfBirth = input.DateOfBirth
	emp.Gender = input.Gender
	emp.MaritalStatus = input.MaritalStatus
	emp.Address = input.Address
	emp.City = input.City
	emp.Province = input.Province
	emp.PostalCode = input.PostalCode
	emp.Country = input.Country
	emp.DepartmentID = departmentID
	emp.PositionID = positionID
	emp.ManagerID = managerID
	emp.EmploymentType = input.EmploymentType
	emp.EmploymentStatus = input.EmploymentStatus
	emp.EndDate = input.EndDate
	emp.ProbationEndDate = input.ProbationEndDate
	emp.BankName = input.BankName
	emp.BankAccountNumber = input.BankAccountNumber
	emp.BankAccountHolder = input.BankAccountHolder
	emp.EmergencyContactName = input.EmergencyContactName
	emp.EmergencyContactPhone = input.EmergencyContactPhone
	emp.EmergencyContactRelation = input.EmergencyContactRelation
	emp.IsActive = input.IsActive

	if err := s.employeeRepo.Update(ctx, emp); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	// Create history record if department or position changed
	if deptChanged || posChanged {
		changeType := entity.ChangeTypeTransfer
		if posChanged && !deptChanged {
			changeType = entity.ChangeTypePromotion // or demotion based on level
		}

		history := &entity.EmployeeHistory{
			EmployeeID:           emp.ID,
			ChangeType:           changeType,
			PreviousDepartmentID: prevDeptID,
			NewDepartmentID:      departmentID,
			PreviousPositionID:   prevPosID,
			NewPositionID:        positionID,
			EffectiveDate:        time.Now().Format("2006-01-02"),
			CreatedBy:            &updatedByID,
		}
		_ = s.employeeRepo.CreateHistory(ctx, history)
	}

	return emp, nil
}

// Delete deletes an employee by UUID
func (s *EmployeeService) Delete(ctx context.Context, uuid string) error {
	emp, err := s.employeeRepo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("Employee")
		}
		return apperrors.InternalServer(err)
	}

	if err := s.employeeRepo.Delete(ctx, emp.ID); err != nil {
		return apperrors.InternalServer(err)
	}

	return nil
}

// UploadDocument uploads a document for an employee
func (s *EmployeeService) UploadDocument(ctx context.Context, employeeUUID string, doc *entity.EmployeeDocument) error {
	emp, err := s.employeeRepo.FindByUUID(ctx, employeeUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("Employee")
		}
		return apperrors.InternalServer(err)
	}

	doc.EmployeeID = emp.ID
	if err := s.employeeRepo.CreateDocument(ctx, doc); err != nil {
		return apperrors.InternalServer(err)
	}

	return nil
}

// GetDocuments retrieves all documents for an employee by UUID
func (s *EmployeeService) GetDocuments(ctx context.Context, employeeUUID string) ([]entity.EmployeeDocument, error) {
	emp, err := s.employeeRepo.FindByUUID(ctx, employeeUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Employee")
		}
		return nil, apperrors.InternalServer(err)
	}
	return s.employeeRepo.FindDocumentsByEmployeeID(ctx, emp.ID)
}

// GetHistory retrieves employment history for an employee by UUID
func (s *EmployeeService) GetHistory(ctx context.Context, employeeUUID string) ([]entity.EmployeeHistory, error) {
	emp, err := s.employeeRepo.FindByUUID(ctx, employeeUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Employee")
		}
		return nil, apperrors.InternalServer(err)
	}
	return s.employeeRepo.FindHistoryByEmployeeID(ctx, emp.ID)
}

// CountActive returns the count of active employees
func (s *EmployeeService) CountActive(ctx context.Context) (int64, error) {
	return s.employeeRepo.CountActive(ctx)
}
