package utils

import (
	"testing"
)

func TestHashPassword_Success(t *testing.T) {
	password := "TestPassword123!"

	hash, err := HashPassword(password)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if hash == "" {
		t.Error("Expected hash, got empty string")
	}
	if hash == password {
		t.Error("Hash should not equal original password")
	}
}

func TestCheckPassword_Correct(t *testing.T) {
	password := "TestPassword123!"
	hash, _ := HashPassword(password)

	result := CheckPassword(password, hash)

	if !result {
		t.Error("Expected true for correct password, got false")
	}
}

func TestCheckPassword_Incorrect(t *testing.T) {
	password := "TestPassword123!"
	hash, _ := HashPassword(password)

	result := CheckPassword("WrongPassword", hash)

	if result {
		t.Error("Expected false for incorrect password, got true")
	}
}

func TestValidatePasswordStrength_Valid(t *testing.T) {
	testCases := []struct {
		name     string
		password string
	}{
		{"basic valid", "Password1!"},
		{"complex", "MyP@ssw0rd123"},
		{"long password", "VeryLongPassword123!@#"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ValidatePasswordStrength(tc.password)
			if !result {
				t.Errorf("Expected password '%s' to be valid, got false", tc.password)
			}
		})
	}
}

func TestValidatePasswordStrength_Invalid(t *testing.T) {
	testCases := []struct {
		name     string
		password string
		reason   string
	}{
		{"too short", "Pass1!", "less than 8 characters"},
		{"no uppercase", "password1!", "no uppercase letter"},
		{"no lowercase", "PASSWORD1!", "no lowercase letter"},
		{"no number", "Passwordd!", "no number"},
		{"weak - only letters", "Password", "only has upper and lower"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ValidatePasswordStrength(tc.password)
			if result {
				t.Errorf("Expected password '%s' to be invalid (%s), but got true", tc.password, tc.reason)
			}
		})
	}
}
