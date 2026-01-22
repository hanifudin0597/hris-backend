package mysql

import (
	"context"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type employeeRepository struct {
	db *gorm.DB
}

// NewEmployeeRepository creates a new employee repository
func NewEmployeeRepository(db *gorm.DB) repository.EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(ctx context.Context, emp *entity.Employee) error {
	return r.db.WithContext(ctx).Create(emp).Error
}

func (r *employeeRepository) FindByID(ctx context.Context, id int64) (*entity.Employee, error) {
	var emp entity.Employee
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Position").
		Preload("Manager").
		First(&emp, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *employeeRepository) FindByUUID(ctx context.Context, uuid string) (*entity.Employee, error) {
	var emp entity.Employee
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Position").
		Preload("Manager").
		First(&emp, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *employeeRepository) FindByUserID(ctx context.Context, userID int64) (*entity.Employee, error) {
	var emp entity.Employee
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Position").
		First(&emp, "user_id = ?", userID).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *employeeRepository) FindByEmployeeNumber(ctx context.Context, empNum string) (*entity.Employee, error) {
	var emp entity.Employee
	err := r.db.WithContext(ctx).First(&emp, "employee_number = ?", empNum).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *employeeRepository) FindByEmail(ctx context.Context, email string) (*entity.Employee, error) {
	var emp entity.Employee
	err := r.db.WithContext(ctx).First(&emp, "email = ?", email).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *employeeRepository) FindAll(ctx context.Context, page, limit int, search string, departmentID int64, status string) ([]entity.Employee, int64, error) {
	var employees []entity.Employee
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Employee{})

	if search != "" {
		query = query.Where("full_name LIKE ? OR employee_number LIKE ? OR email LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if departmentID > 0 {
		query = query.Where("department_id = ?", departmentID)
	}

	if status != "" {
		query = query.Where("employment_status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Department").
		Preload("Position").
		Offset(offset).
		Limit(limit).
		Order("full_name ASC").
		Find(&employees).Error

	return employees, total, err
}

func (r *employeeRepository) Update(ctx context.Context, emp *entity.Employee) error {
	return r.db.WithContext(ctx).Save(emp).Error
}

func (r *employeeRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&entity.Employee{}, "id = ?", id).Error
}

// Documents

func (r *employeeRepository) CreateDocument(ctx context.Context, doc *entity.EmployeeDocument) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *employeeRepository) FindDocumentsByEmployeeID(ctx context.Context, employeeID int64) ([]entity.EmployeeDocument, error) {
	var docs []entity.EmployeeDocument
	err := r.db.WithContext(ctx).
		Where("employee_id = ?", employeeID).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}

func (r *employeeRepository) DeleteDocument(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&entity.EmployeeDocument{}, "id = ?", id).Error
}

// History

func (r *employeeRepository) CreateHistory(ctx context.Context, history *entity.EmployeeHistory) error {
	return r.db.WithContext(ctx).Create(history).Error
}

func (r *employeeRepository) FindHistoryByEmployeeID(ctx context.Context, employeeID int64) ([]entity.EmployeeHistory, error) {
	var history []entity.EmployeeHistory
	err := r.db.WithContext(ctx).
		Preload("PreviousDepartment").
		Preload("NewDepartment").
		Preload("PreviousPosition").
		Preload("NewPosition").
		Where("employee_id = ?", employeeID).
		Order("created_at DESC").
		Find(&history).Error
	return history, err
}

// Stats

func (r *employeeRepository) CountByDepartment(ctx context.Context, departmentID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Employee{}).
		Where("department_id = ? AND is_active = ?", departmentID, true).
		Count(&count).Error
	return count, err
}

func (r *employeeRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Employee{}).
		Where("employment_status = ?", status).
		Count(&count).Error
	return count, err
}

func (r *employeeRepository) CountActive(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Employee{}).
		Where("is_active = ?", true).
		Count(&count).Error
	return count, err
}
