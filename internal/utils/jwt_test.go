package utils

import (
	"testing"
	"time"
)

func TestJWTManager_GenerateTokenPair_Success(t *testing.T) {
	jm := NewJWTManager("test-secret-key", 15*time.Minute, 168*time.Hour)

	tokenPair, err := jm.GenerateTokenPair(1, "user-uuid-123", "test@example.com", "employee")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if tokenPair == nil {
		t.Fatal("Expected token pair, got nil")
	}
	if tokenPair.AccessToken == "" {
		t.Error("Expected access token, got empty string")
	}
	if tokenPair.RefreshToken == "" {
		t.Error("Expected refresh token, got empty string")
	}
}

func TestJWTManager_ValidateAccessToken_Success(t *testing.T) {
	jm := NewJWTManager("test-secret-key", 15*time.Minute, 168*time.Hour)

	tokenPair, _ := jm.GenerateTokenPair(1, "user-uuid-123", "test@example.com", "employee")

	claims, err := jm.ValidateAccessToken(tokenPair.AccessToken)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if claims == nil {
		t.Fatal("Expected claims, got nil")
	}
	if claims.UserID != 1 {
		t.Errorf("Expected user ID 1, got %d", claims.UserID)
	}
	if claims.UserUUID != "user-uuid-123" {
		t.Errorf("Expected user UUID user-uuid-123, got %s", claims.UserUUID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", claims.Email)
	}
	if claims.Role != "employee" {
		t.Errorf("Expected role employee, got %s", claims.Role)
	}
}

func TestJWTManager_ValidateAccessToken_Invalid(t *testing.T) {
	jm := NewJWTManager("test-secret-key", 15*time.Minute, 168*time.Hour)

	_, err := jm.ValidateAccessToken("invalid-token")

	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}

func TestJWTManager_ValidateAccessToken_WrongSecret(t *testing.T) {
	jm1 := NewJWTManager("secret-key-1", 15*time.Minute, 168*time.Hour)
	jm2 := NewJWTManager("secret-key-2", 15*time.Minute, 168*time.Hour)

	tokenPair, _ := jm1.GenerateTokenPair(1, "user-uuid-123", "test@example.com", "employee")

	_, err := jm2.ValidateAccessToken(tokenPair.AccessToken)

	if err == nil {
		t.Error("Expected error for token signed with different secret, got nil")
	}
}

func TestJWTManager_ValidateRefreshToken_Success(t *testing.T) {
	jm := NewJWTManager("test-secret-key", 15*time.Minute, 168*time.Hour)

	tokenPair, _ := jm.GenerateTokenPair(1, "user-uuid-123", "test@example.com", "employee")

	claims, err := jm.ValidateRefreshToken(tokenPair.RefreshToken)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if claims == nil {
		t.Fatal("Expected claims, got nil")
	}
	if claims.UserID != 1 {
		t.Errorf("Expected user ID 1, got %d", claims.UserID)
	}
}

func TestJWTManager_ValidateRefreshToken_Invalid(t *testing.T) {
	jm := NewJWTManager("test-secret-key", 15*time.Minute, 168*time.Hour)

	_, err := jm.ValidateRefreshToken("invalid-refresh-token")

	if err == nil {
		t.Error("Expected error for invalid refresh token, got nil")
	}
}

func TestJWTManager_TokenExpiry(t *testing.T) {
	// Use very short expiry for testing
	jm := NewJWTManager("test-secret-key", 1*time.Minute, 1*time.Hour)

	tokenPair, err := jm.GenerateTokenPair(1, "user-uuid-123", "test@example.com", "employee")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify the expiry time is set correctly
	if tokenPair.ExpiresAt.Before(time.Now()) {
		t.Error("Token should not be expired immediately after creation")
	}
}

func TestJWTManager_DifferentTokenTypes(t *testing.T) {
	jm := NewJWTManager("test-secret-key", 15*time.Minute, 168*time.Hour)

	tokenPair, _ := jm.GenerateTokenPair(1, "user-uuid-123", "test@example.com", "employee")

	// Access token should NOT work as refresh token
	_, err := jm.ValidateRefreshToken(tokenPair.AccessToken)
	if err == nil {
		t.Error("Access token should not be valid as refresh token")
	}

	// Refresh token should NOT work as access token
	_, err = jm.ValidateAccessToken(tokenPair.RefreshToken)
	if err == nil {
		t.Error("Refresh token should not be valid as access token")
	}
}
