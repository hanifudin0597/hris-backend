package repository

import (
	"context"

	"hris-backend/internal/domain/entity"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	FindByUUID(ctx context.Context, uuid string) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id int64) error
	UpdateLastLogin(ctx context.Context, id int64) error
}

// DepartmentRepository defines the interface for department data access
type DepartmentRepository interface {
	Create(ctx context.Context, dept *entity.Department) error
	FindByID(ctx context.Context, id int64) (*entity.Department, error)
	FindByUUID(ctx context.Context, uuid string) (*entity.Department, error)
	FindByCode(ctx context.Context, code string) (*entity.Department, error)
	FindAll(ctx context.Context, page, limit int, search string) ([]entity.Department, int64, error)
	Update(ctx context.Context, dept *entity.Department) error
	Delete(ctx context.Context, id int64) error
}

// PositionRepository defines the interface for position data access
type PositionRepository interface {
	Create(ctx context.Context, pos *entity.Position) error
	FindByID(ctx context.Context, id int64) (*entity.Position, error)
	FindByUUID(ctx context.Context, uuid string) (*entity.Position, error)
	FindByCode(ctx context.Context, code string) (*entity.Position, error)
	FindAll(ctx context.Context, page, limit int, search string, departmentID int64) ([]entity.Position, int64, error)
	Update(ctx context.Context, pos *entity.Position) error
	Delete(ctx context.Context, id int64) error
}

// EmployeeRepository defines the interface for employee data access
type EmployeeRepository interface {
	Create(ctx context.Context, emp *entity.Employee) error
	FindByID(ctx context.Context, id int64) (*entity.Employee, error)
	FindByUUID(ctx context.Context, uuid string) (*entity.Employee, error)
	FindByUserID(ctx context.Context, userID int64) (*entity.Employee, error)
	FindByEmployeeNumber(ctx context.Context, empNum string) (*entity.Employee, error)
	FindByEmail(ctx context.Context, email string) (*entity.Employee, error)
	FindAll(ctx context.Context, page, limit int, search string, departmentID int64, status string) ([]entity.Employee, int64, error)
	Update(ctx context.Context, emp *entity.Employee) error
	Delete(ctx context.Context, id int64) error

	// Documents
	CreateDocument(ctx context.Context, doc *entity.EmployeeDocument) error
	FindDocumentsByEmployeeID(ctx context.Context, employeeID int64) ([]entity.EmployeeDocument, error)
	DeleteDocument(ctx context.Context, id int64) error

	// History
	CreateHistory(ctx context.Context, history *entity.EmployeeHistory) error
	FindHistoryByEmployeeID(ctx context.Context, employeeID int64) ([]entity.EmployeeHistory, error)

	// Stats
	CountByDepartment(ctx context.Context, departmentID int64) (int64, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
	CountActive(ctx context.Context) (int64, error)
}
