package db_test

import (
	"context"
	"os"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/alessandrolattao/agent/internal/db"
)

func setupTestDB(t *testing.T) *db.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping DB tests")
	}

	d, err := db.New(dsn)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}

	ctx := context.Background()

	// Clean tables for a fresh test
	_, _ = d.Exec(ctx, "DELETE FROM bookings")
	_, _ = d.Exec(ctx, "DELETE FROM products")
	_, _ = d.Exec(ctx, "DELETE FROM users")

	// Seed test user
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	_, err = d.Exec(ctx, "INSERT INTO users (username, password_hash, full_name) VALUES ($1, $2, $3)",
		"test", string(hash), "Test User")
	if err != nil {
		t.Fatalf("seed user error: %v", err)
	}

	// Seed test smartphones
	_, err = d.Exec(ctx, `INSERT INTO products (name, brand, price, ram_gb, storage_gb, battery_mah, display_size, display_res, os, camera, chipset, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		"iPhone 15 Pro", "Apple", 1199.00, 8, 256, 3274, 6.1, "2556x1179", "iOS 17", "48MP", "A17 Pro", "")
	if err != nil {
		t.Fatalf("seed product error: %v", err)
	}
	_, err = d.Exec(ctx, `INSERT INTO products (name, brand, price, ram_gb, storage_gb, battery_mah, display_size, display_res, os, camera, chipset, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		"Galaxy S24 Ultra", "Samsung", 1299.00, 12, 512, 5000, 6.8, "3120x1440", "Android 14", "200MP", "Snapdragon 8 Gen 3", "")
	if err != nil {
		t.Fatalf("seed product error: %v", err)
	}

	t.Cleanup(func() {
		_, _ = d.Exec(ctx, "DELETE FROM bookings")
		_, _ = d.Exec(ctx, "DELETE FROM products")
		_, _ = d.Exec(ctx, "DELETE FROM users")
		_ = d.Close()
	})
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

//nolint:funlen // comprehensive filter coverage
func TestSearchProducts(t *testing.T) {
	d := setupTestDB(t)
	ctx := context.Background()

	// Search by query (name)
	products, err := d.SearchProducts(ctx, db.SearchFilters{Query: "iphone"})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Search by brand
	products, err = d.SearchProducts(ctx, db.SearchFilters{Brand: "Samsung"})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	// Search by min RAM
	products, err = d.SearchProducts(ctx, db.SearchFilters{MinRAM: 12})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product with >= 12GB RAM, got %d", len(products))
	}

	// Search by min storage
	products, err = d.SearchProducts(ctx, db.SearchFilters{MinStorage: 512})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product with >= 512GB storage, got %d", len(products))
	}

	// Search by min battery
	products, err = d.SearchProducts(ctx, db.SearchFilters{MinBattery: 4000})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product with >= 4000mAh, got %d", len(products))
	}

	// Search by price range
	products, err = d.SearchProducts(ctx, db.SearchFilters{MinPrice: 1200, MaxPrice: 1300})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product in price range 1200-1300, got %d", len(products))
	}

	// Search all
	products, err = d.SearchProducts(ctx, db.SearchFilters{})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	// Search by chipset (via query)
	products, err = d.SearchProducts(ctx, db.SearchFilters{Query: "Snapdragon"})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product with Snapdragon chipset, got %d", len(products))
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

	_, err := d.CreateBooking(ctx, 1, 1, "want the iphone")
	if err != nil {
		t.Fatalf("create booking error: %v", err)
	}
	_, err = d.CreateBooking(ctx, 1, 2, "need the galaxy")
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

	err = d.DeleteBooking(ctx, b.ID, 1)
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}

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

	err = d.DeleteBooking(ctx, b.ID, 999)
	if err == nil {
		t.Error("expected error when deleting booking of another user")
	}
}
