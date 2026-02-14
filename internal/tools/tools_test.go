package tools

import (
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
)

func setupTestTools(t *testing.T) *Engine {
	t.Helper()

	database, err := db.New(":memory:")
	if err != nil {
		t.Fatalf("db error: %v", err)
	}

	// Seed test data
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	database.Exec("INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User")
	database.Exec("INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"MacBook Pro", "M3 Pro laptop", "electronics", 1999.99, 10)

	a := auth.New("test-secret")
	e := New(database, a)

	t.Cleanup(func() { database.Close() })
	return e
}

func TestLoginSuccess(t *testing.T) {
	e := setupTestTools(t)

	result, err := e.Login("test", "test")
	if err != nil {
		t.Fatalf("login error: %v", err)
	}
	if result.Token == "" {
		t.Error("expected token")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	e := setupTestTools(t)

	_, err := e.Login("test", "wrong")
	if err == nil {
		t.Error("expected error for wrong password")
	}
}

func TestSearchProductsUnauthenticated(t *testing.T) {
	e := setupTestTools(t)

	_, err := e.SearchProducts("", "", "")
	if err == nil || err.Error() != "you need to login first" {
		t.Error("expected auth error")
	}
}

func TestSearchProductsAuthenticated(t *testing.T) {
	e := setupTestTools(t)

	result, _ := e.Login("test", "test")
	products, err := e.SearchProducts(result.Token, "macbook", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}
}

func TestBookProductAuthenticated(t *testing.T) {
	e := setupTestTools(t)

	result, _ := e.Login("test", "test")
	booking, err := e.BookProduct(result.Token, 1, "want it")
	if err != nil {
		t.Fatalf("book error: %v", err)
	}
	if booking.ProductID != 1 {
		t.Error("wrong product_id")
	}
}

func TestBookProductUnauthenticated(t *testing.T) {
	e := setupTestTools(t)

	_, err := e.BookProduct("", 1, "want it")
	if err == nil || err.Error() != "you need to login first" {
		t.Error("expected auth error")
	}
}
