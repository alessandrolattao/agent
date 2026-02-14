package auth_test

import (
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/alessandrolattao/agent/internal/auth"
)

func TestGenerateAndValidateToken(t *testing.T) {
	a := auth.New("test-secret-key-for-testing")

	token, err := a.GenerateToken(1, "test")
	if err != nil {
		t.Fatalf("generate error: %v", err)
	}
	if token == "" {
		t.Fatal("token should not be empty")
	}

	claims, err := a.ValidateToken(token)
	if err != nil {
		t.Fatalf("validate error: %v", err)
	}
	if claims.UserID != 1 {
		t.Errorf("expected user_id 1, got %d", claims.UserID)
	}
	if claims.Username != "test" {
		t.Errorf("expected username 'test', got '%s'", claims.Username)
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	a := auth.New("test-secret")

	_, err := a.ValidateToken("invalid-token")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestCheckPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)

	if !auth.CheckPassword(string(hash), "test") {
		t.Error("password should match")
	}
	if auth.CheckPassword(string(hash), "wrong") {
		t.Error("password should not match")
	}
}
