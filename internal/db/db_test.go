package db

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func setupTestDB(t *testing.T) *DB {
	t.Helper()

	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}

	// Seed test user
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	d.conn.Exec("INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User")

	// Seed a couple products
	d.conn.Exec("INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"MacBook Pro", "M3 Pro laptop", "electronics", 1999.99, 10)
	d.conn.Exec("INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"Nike Air Max", "Running shoes", "clothing", 150.00, 40)

	t.Cleanup(func() { d.Close() })
	return d
}

func TestGetUserByUsername(t *testing.T) {
	d := setupTestDB(t)

	u, err := d.GetUserByUsername("test")
	if err != nil {
		t.Fatalf("expected user, got error: %v", err)
	}
	if u.Username != "test" {
		t.Errorf("expected username 'test', got '%s'", u.Username)
	}

	_, err = d.GetUserByUsername("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent user")
	}
}

func TestSearchProducts(t *testing.T) {
	d := setupTestDB(t)

	// Search by query
	products, err := d.SearchProducts("macbook", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Search by category
	products, err = d.SearchProducts("", "clothing")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Search all
	products, err = d.SearchProducts("", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestCreateBooking(t *testing.T) {
	d := setupTestDB(t)

	b, err := d.CreateBooking(1, 1, "interested")
	if err != nil {
		t.Fatalf("booking error: %v", err)
	}
	if b.UserID != 1 || b.ProductID != 1 {
		t.Error("booking fields mismatch")
	}

	// Duplicate booking should fail
	_, err = d.CreateBooking(1, 1, "again")
	if err == nil {
		t.Error("expected error for duplicate booking")
	}
}

func TestGetBookingsByUser(t *testing.T) {
	d := setupTestDB(t)
	d.CreateBooking(1, 1, "want it")
	d.CreateBooking(1, 2, "need it")

	bookings, err := d.GetBookingsByUser(1)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(bookings) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(bookings))
	}
}
