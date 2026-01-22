package service

import (
	"context"
	"errors"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
	"hris-backend/internal/utils"
	apperrors "hris-backend/pkg/errors"

	"gorm.io/gorm"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo   repository.UserRepository
	jwtManager *utils.JWTManager
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo repository.UserRepository, jwtManager *utils.JWTManager) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// LoginInput represents login request data
type LoginInput struct {
	Email    string
	Password string
}

// LoginOutput represents login response data
type LoginOutput struct {
	User      *entity.User
	TokenPair *utils.TokenPair
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, input *LoginInput) (*LoginOutput, error) {
	user, err := s.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, apperrors.InternalServer(err)
	}

	if !user.IsActive {
		return nil, apperrors.Unauthorized("Account is deactivated")
	}

	if !utils.CheckPassword(input.Password, user.PasswordHash) {
		return nil, apperrors.ErrInvalidCredentials
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.UUID, user.Email, user.Role)
	if err != nil {
		return nil, apperrors.InternalServer(err)
	}

	// Update last login
	_ = s.userRepo.UpdateLastLogin(ctx, user.ID)

	return &LoginOutput{
		User:      user,
		TokenPair: tokenPair,
	}, nil
}

// RegisterInput represents registration request data
type RegisterInput struct {
	Email    string
	Password string
	Role     string
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, input *RegisterInput) (*entity.User, error) {
	// Check if email already exists
	_, err := s.userRepo.FindByEmail(ctx, input.Email)
	if err == nil {
		return nil, apperrors.Conflict("Email already registered")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.InternalServer(err)
	}

	// Validate role
	if !entity.IsValidRole(input.Role) {
		return nil, apperrors.Validation("Invalid role")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, apperrors.InternalServer(err)
	}

	user := &entity.User{
		Email:        input.Email,
		PasswordHash: hashedPassword,
		Role:         input.Role,
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return user, nil
}

// RefreshToken generates new tokens using refresh token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*utils.TokenPair, error) {
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, apperrors.ErrInvalidToken
	}

	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrInvalidToken
		}
		return nil, apperrors.InternalServer(err)
	}

	if !user.IsActive {
		return nil, apperrors.Unauthorized("Account is deactivated")
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.UUID, user.Email, user.Role)
	if err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return tokenPair, nil
}

// GetUserByID retrieves a user by ID
func (s *AuthService) GetUserByID(ctx context.Context, id int64) (*entity.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("User")
		}
		return nil, apperrors.InternalServer(err)
	}
	return user, nil
}

// GetUserByUUID retrieves a user by UUID
func (s *AuthService) GetUserByUUID(ctx context.Context, uuid string) (*entity.User, error) {
	user, err := s.userRepo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("User")
		}
		return nil, apperrors.InternalServer(err)
	}
	return user, nil
}
