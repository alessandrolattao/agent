package db_test

import (
	"context"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/alessandrolattao/agent/internal/db"
)

func setupTestDB(t *testing.T) *db.DB {
	t.Helper()

	d, err := db.New(":memory:")
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}

	ctx := context.Background()

	// Seed test user
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	_, err = d.Exec(ctx, "INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User")
	if err != nil {
		t.Fatalf("seed user error: %v", err)
	}

	// Seed a couple products
	_, err = d.Exec(ctx, "INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"MacBook Pro", "M3 Pro laptop", "electronics", 1999.99, 10)
	if err != nil {
		t.Fatalf("seed product error: %v", err)
	}
	_, err = d.Exec(ctx, "INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"Nike Air Max", "Running shoes", "clothing", 150.00, 40)
	if err != nil {
		t.Fatalf("seed product error: %v", err)
	}

	t.Cleanup(func() { _ = d.Close() })
	return d
}

func TestGetUserByUsername(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	u, err := d.GetUserByUsername(ctx, "test")
	if err != nil {
		t.Fatalf("expected user, got error: %v", err)
	}
	if u.Username != "test" {
		t.Errorf("expected username 'test', got '%s'", u.Username)
	}

	_, err = d.GetUserByUsername(ctx, "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent user")
	}
}

func TestSearchProducts(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	// Search by query
	products, err := d.SearchProducts(ctx, "macbook", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Search by category
	products, err = d.SearchProducts(ctx, "", "clothing")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Search all
	products, err = d.SearchProducts(ctx, "", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestCreateBooking(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	b, err := d.CreateBooking(ctx, 1, 1, "interested")
	if err != nil {
		t.Fatalf("booking error: %v", err)
	}
	if b.UserID != 1 || b.ProductID != 1 {
		t.Error("booking fields mismatch")
	}

	// Duplicate booking should fail
	_, err = d.CreateBooking(ctx, 1, 1, "again")
	if err == nil {
		t.Error("expected error for duplicate booking")
	}
}

func TestGetBookingsByUser(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	_, err := d.CreateBooking(ctx, 1, 1, "want it")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}
	_, err = d.CreateBooking(ctx, 1, 2, "need it")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}

	bookings, err := d.GetBookingsByUser(ctx, 1)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(bookings) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(bookings))
	}
}

func TestGetBookingsWithProducts(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	_, err := d.CreateBooking(ctx, 1, 1, "want the macbook")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}
	_, err = d.CreateBooking(ctx, 1, 2, "need shoes")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}

	results, err := d.GetBookingsWithProducts(ctx, 1)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 bookings with products, got %d", len(results))
	}
	// Check that product details are populated
	for _, bp := range results {
		if bp.ProductName == "" {
			t.Error("expected product name to be populated")
		}
		if bp.Price == 0 {
			t.Error("expected price to be populated")
		}
	}
}

func TestDeleteBooking(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	b, err := d.CreateBooking(ctx, 1, 1, "want it")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}

	// Delete the booking
	err = d.DeleteBooking(ctx, b.ID, 1)
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}

	// Verify it's gone
	bookings, err := d.GetBookingsByUser(ctx, 1)
	if err != nil {
		t.Fatalf("get bookings error: %v", err)
	}
	if len(bookings) != 0 {
		t.Errorf("expected 0 bookings after delete, got %d", len(bookings))
	}
}

func TestDeleteBookingNotFound(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	err := d.DeleteBooking(ctx, 999, 1)
	if err == nil {
		t.Error("expected error for nonexistent booking")
	}
}

func TestDeleteBookingWrongUser(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	b, err := d.CreateBooking(ctx, 1, 1, "want it")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}

	// Try to delete with wrong user ID
	err = d.DeleteBooking(ctx, b.ID, 999)
	if err == nil {
		t.Error("expected error when deleting booking of another user")
	}
}
