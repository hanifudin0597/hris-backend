package service

import (
	"context"
	"testing"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/utils"

	"gorm.io/gorm"
)

// MockUserRepo is a simple mock for UserRepository
type MockUserRepo struct {
	users   map[int64]*entity.User
	byEmail map[string]*entity.User
	nextID  int64
}

func NewMockUserRepo() *MockUserRepo {
	return &MockUserRepo{
		users:   make(map[int64]*entity.User),
		byEmail: make(map[string]*entity.User),
		nextID:  1,
	}
}

func (m *MockUserRepo) Create(ctx context.Context, user *entity.User) error {
	user.ID = m.nextID
	m.nextID++
	m.users[user.ID] = user
	m.byEmail[user.Email] = user
	return nil
}

func (m *MockUserRepo) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	if user, ok := m.users[id]; ok {
		return user, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockUserRepo) FindByUUID(ctx context.Context, uuid string) (*entity.User, error) {
	for _, user := range m.users {
		if user.UUID == uuid {
			return user, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockUserRepo) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	if user, ok := m.byEmail[email]; ok {
		return user, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *MockUserRepo) Update(ctx context.Context, user *entity.User) error {
	m.users[user.ID] = user
	m.byEmail[user.Email] = user
	return nil
}

func (m *MockUserRepo) Delete(ctx context.Context, id int64) error {
	if user, ok := m.users[id]; ok {
		delete(m.byEmail, user.Email)
		delete(m.users, id)
		return nil
	}
	return gorm.ErrRecordNotFound
}

func (m *MockUserRepo) UpdateLastLogin(ctx context.Context, id int64) error {
	return nil
}

func (m *MockUserRepo) AddUser(user *entity.User) {
	if user.ID == 0 {
		user.ID = m.nextID
		m.nextID++
	}
	m.users[user.ID] = user
	m.byEmail[user.Email] = user
}

func TestAuthService_Login_Success(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	hashedPassword, _ := utils.HashPassword("Password123!")
	testUser := &entity.User{
		ID:           1,
		UUID:         "user-uuid-123",
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		Role:         entity.RoleEmployee,
		IsActive:     true,
	}
	mockRepo.AddUser(testUser)

	result, err := authService.Login(context.Background(), &LoginInput{
		Email:    "test@example.com",
		Password: "Password123!",
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected result, got nil")
	}
	if result.User.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", result.User.Email)
	}
	if result.TokenPair == nil {
		t.Error("Expected token pair, got nil")
	}
}

func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	hashedPassword, _ := utils.HashPassword("Password123!")
	testUser := &entity.User{
		ID:           1,
		UUID:         "user-uuid-123",
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		Role:         entity.RoleEmployee,
		IsActive:     true,
	}
	mockRepo.AddUser(testUser)

	_, err := authService.Login(context.Background(), &LoginInput{
		Email:    "test@example.com",
		Password: "WrongPassword!",
	})

	if err == nil {
		t.Error("Expected error for invalid credentials, got nil")
	}
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	_, err := authService.Login(context.Background(), &LoginInput{
		Email:    "nonexistent@example.com",
		Password: "Password123!",
	})

	if err == nil {
		t.Error("Expected error for non-existent user, got nil")
	}
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	hashedPassword, _ := utils.HashPassword("Password123!")
	testUser := &entity.User{
		ID:           1,
		UUID:         "user-uuid-123",
		Email:        "inactive@example.com",
		PasswordHash: hashedPassword,
		Role:         entity.RoleEmployee,
		IsActive:     false,
	}
	mockRepo.AddUser(testUser)

	_, err := authService.Login(context.Background(), &LoginInput{
		Email:    "inactive@example.com",
		Password: "Password123!",
	})

	if err == nil {
		t.Error("Expected error for inactive user, got nil")
	}
}

func TestAuthService_Register_Success(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	user, err := authService.Register(context.Background(), &RegisterInput{
		Email:    "newuser@example.com",
		Password: "Password123!",
		Role:     entity.RoleEmployee,
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if user == nil {
		t.Fatal("Expected user, got nil")
	}
	if user.Email != "newuser@example.com" {
		t.Errorf("Expected email newuser@example.com, got %s", user.Email)
	}
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	existingUser := &entity.User{
		ID:    1,
		UUID:  "existing-uuid-123",
		Email: "existing@example.com",
	}
	mockRepo.AddUser(existingUser)

	_, err := authService.Register(context.Background(), &RegisterInput{
		Email:    "existing@example.com",
		Password: "Password123!",
		Role:     entity.RoleEmployee,
	})

	if err == nil {
		t.Error("Expected error for duplicate email, got nil")
	}
}

func TestAuthService_Register_InvalidRole(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	_, err := authService.Register(context.Background(), &RegisterInput{
		Email:    "newuser@example.com",
		Password: "Password123!",
		Role:     "invalid_role",
	})

	if err == nil {
		t.Error("Expected error for invalid role, got nil")
	}
}

func TestAuthService_GetUserByID_Success(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	testUser := &entity.User{
		ID:    1,
		UUID:  "user-uuid-123",
		Email: "test@example.com",
		Role:  entity.RoleEmployee,
	}
	mockRepo.AddUser(testUser)

	user, err := authService.GetUserByID(context.Background(), 1)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if user == nil {
		t.Fatal("Expected user, got nil")
	}
	if user.ID != 1 {
		t.Errorf("Expected user ID 1, got %d", user.ID)
	}
}

func TestAuthService_GetUserByID_NotFound(t *testing.T) {
	mockRepo := NewMockUserRepo()
	jwtManager := utils.NewJWTManager("test-secret", 15, 168)
	authService := NewAuthService(mockRepo, jwtManager)

	_, err := authService.GetUserByID(context.Background(), 999)

	if err == nil {
		t.Error("Expected error for non-existent user, got nil")
	}
}
