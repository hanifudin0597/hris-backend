package service

import (
	"context"
	"testing"

	"hris-backend/internal/domain/entity"

	"gorm.io/gorm"
)

// MockDepartmentRepository is a mock implementation of DepartmentRepository
type MockDepartmentRepository struct {
	departments map[int64]*entity.Department
	byCode      map[string]*entity.Department
	byUUID      map[string]*entity.Department
	nextID      int64
}

func NewMockDepartmentRepository() *MockDepartmentRepository {
	return &MockDepartmentRepository{
		departments: make(map[int64]*entity.Department),
		byCode:      make(map[string]*entity.Department),
		byUUID:      make(map[string]*entity.Department),
		nextID:      1,
	}
}

func (m *MockDepartmentRepository) Create(ctx context.Context, dept *entity.Department) error {
	dept.ID = m.nextID
	m.nextID++
	m.departments[dept.ID] = dept
	m.byCode[dept.Code] = dept
	if dept.UUID != "" {
		m.byUUID[dept.UUID] = dept
	}
	return nil
}

func (m *MockDepartmentRepository) FindByID(ctx context.Context, id int64) (*entity.Department, error) {
	if dept, ok := m.departments[id]; ok {
		return dept, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockDepartmentRepository) FindByUUID(ctx context.Context, uuid string) (*entity.Department, error) {
	if dept, ok := m.byUUID[uuid]; ok {
		return dept, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockDepartmentRepository) FindByCode(ctx context.Context, code string) (*entity.Department, error) {
	if dept, ok := m.byCode[code]; ok {
		return dept, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockDepartmentRepository) FindAll(ctx context.Context, page, limit int, search string) ([]entity.Department, int64, error) {
	var result []entity.Department
	for _, dept := range m.departments {
		result = append(result, *dept)
	}
	return result, int64(len(result)), nil
}

func (m *MockDepartmentRepository) Update(ctx context.Context, dept *entity.Department) error {
	if _, ok := m.departments[dept.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	m.departments[dept.ID] = dept
	m.byCode[dept.Code] = dept
	if dept.UUID != "" {
		m.byUUID[dept.UUID] = dept
	}
	return nil
}

func (m *MockDepartmentRepository) Delete(ctx context.Context, id int64) error {
	if dept, ok := m.departments[id]; ok {
		delete(m.byCode, dept.Code)
		delete(m.byUUID, dept.UUID)
		delete(m.departments, id)
		return nil
	}
	return gorm.ErrRecordNotFound
}

func (m *MockDepartmentRepository) AddDepartment(dept *entity.Department) {
	if dept.ID == 0 {
		dept.ID = m.nextID
		m.nextID++
	}
	m.departments[dept.ID] = dept
	m.byCode[dept.Code] = dept
	if dept.UUID != "" {
		m.byUUID[dept.UUID] = dept
	}
}

func TestDepartmentService_Create_Success(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	// Execute
	dept, err := service.Create(context.Background(), &CreateDepartmentInput{
		Name:        "Human Resources",
		Code:        "HR",
		Description: "HR Department",
	})

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if dept == nil {
		t.Error("Expected department, got nil")
	}
	if dept != nil && dept.Name != "Human Resources" {
		t.Errorf("Expected name Human Resources, got %s", dept.Name)
	}
}

func TestDepartmentService_Create_DuplicateCode(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	// Add existing department
	existingDept := &entity.Department{
		ID:   1,
		UUID: "existing-uuid-123",
		Name: "Existing Dept",
		Code: "HR",
	}
	mockRepo.AddDepartment(existingDept)

	// Execute with duplicate code
	_, err := service.Create(context.Background(), &CreateDepartmentInput{
		Name:        "Human Resources",
		Code:        "HR",
		Description: "HR Department",
	})

	// Assert
	if err == nil {
		t.Error("Expected error for duplicate code, got nil")
	}
}

func TestDepartmentService_GetByID_Success(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	testDept := &entity.Department{
		ID:   1,
		UUID: "dept-uuid-123",
		Name: "IT Department",
		Code: "IT",
	}
	mockRepo.AddDepartment(testDept)

	// Execute
	dept, err := service.GetByID(context.Background(), 1)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if dept == nil {
		t.Error("Expected department, got nil")
	}
	if dept != nil && dept.ID != 1 {
		t.Errorf("Expected ID 1, got %d", dept.ID)
	}
}

func TestDepartmentService_GetByID_NotFound(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	// Execute
	_, err := service.GetByID(context.Background(), 999)

	// Assert
	if err == nil {
		t.Error("Expected error for non-existent department, got nil")
	}
}

func TestDepartmentService_GetAll_Success(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	mockRepo.AddDepartment(&entity.Department{ID: 1, UUID: "uuid-1", Name: "HR", Code: "HR"})
	mockRepo.AddDepartment(&entity.Department{ID: 2, UUID: "uuid-2", Name: "IT", Code: "IT"})

	// Execute
	departments, total, err := service.GetAll(context.Background(), 1, 10, "")

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(departments) != 2 {
		t.Errorf("Expected 2 departments, got %d", len(departments))
	}
	if total != 2 {
		t.Errorf("Expected total 2, got %d", total)
	}
}

func TestDepartmentService_Update_Success(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	testDept := &entity.Department{
		ID:   1,
		UUID: "dept-uuid-123",
		Name: "IT Department",
		Code: "IT",
	}
	mockRepo.AddDepartment(testDept)

	// Execute - service.Update now takes UUID
	updated, err := service.Update(context.Background(), "dept-uuid-123", &UpdateDepartmentInput{
		Name:        "Information Technology",
		Code:        "IT",
		Description: "Updated description",
		IsActive:    true,
	})

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if updated == nil {
		t.Error("Expected updated department, got nil")
	}
	if updated != nil && updated.Name != "Information Technology" {
		t.Errorf("Expected name Information Technology, got %s", updated.Name)
	}
}

func TestDepartmentService_Update_NotFound(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	// Execute
	_, err := service.Update(context.Background(), "non-existent-uuid", &UpdateDepartmentInput{
		Name: "Updated",
		Code: "UPD",
	})

	// Assert
	if err == nil {
		t.Error("Expected error for non-existent department, got nil")
	}
}

func TestDepartmentService_Delete_Success(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	testDept := &entity.Department{
		ID:   1,
		UUID: "dept-uuid-123",
		Name: "IT Department",
		Code: "IT",
	}
	mockRepo.AddDepartment(testDept)

	// Execute - service.Delete now takes UUID
	err := service.Delete(context.Background(), "dept-uuid-123")

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify deletion
	_, err = service.GetByID(context.Background(), 1)
	if err == nil {
		t.Error("Expected error after deletion, got nil")
	}
}

func TestDepartmentService_Delete_NotFound(t *testing.T) {
	// Setup
	mockRepo := NewMockDepartmentRepository()
	service := NewDepartmentService(mockRepo)

	// Execute
	err := service.Delete(context.Background(), "non-existent-uuid")

	// Assert
	if err == nil {
		t.Error("Expected error for non-existent department, got nil")
	}
}
