package tools_test

import (
	"context"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
	"github.com/alessandrolattao/agent/internal/tools"
)

const errNeedLogin = "you need to login first"

func setupTestTools(t *testing.T) *tools.Engine {
	t.Helper()

	database, err := db.New(":memory:")
	if err != nil {
		t.Fatalf("db error: %v", err)
	}

	ctx := context.Background()

	// Seed test data
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	_, err = database.Exec(ctx, "INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User")
	if err != nil {
		t.Fatalf("seed user error: %v", err)
	}
	_, err = database.Exec(ctx, "INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"MacBook Pro", "M3 Pro laptop", "electronics", 1999.99, 10)
	if err != nil {
		t.Fatalf("seed product error: %v", err)
	}

	a := auth.New("test-secret")
	e := tools.New(database, a)

	t.Cleanup(func() { _ = database.Close() })
	return e
}

func TestLoginSuccess(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	result, err := e.Login(ctx, "test", "test")
	if err != nil {
		t.Fatalf("login error: %v", err)
	}
	if result.Token == "" {
		t.Error("expected token")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	_, err := e.Login(ctx, "test", "wrong")
	if err == nil {
		t.Error("expected error for wrong password")
	}
}

func TestSearchProductsUnauthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	_, err := e.SearchProducts(ctx, "", "", "")
	if err == nil || err.Error() != errNeedLogin {
		t.Error("expected auth error")
	}
}

func TestSearchProductsAuthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	result, _ := e.Login(ctx, "test", "test")
	products, err := e.SearchProducts(ctx, result.Token, "macbook", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}
}

func TestBookProductAuthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	result, _ := e.Login(ctx, "test", "test")
	booking, err := e.BookProduct(ctx, result.Token, 1, "want it")
	if err != nil {
		t.Fatalf("book error: %v", err)
	}
	if booking.ProductID != 1 {
		t.Error("wrong product_id")
	}
}

func TestBookProductUnauthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	_, err := e.BookProduct(ctx, "", 1, "want it")
	if err == nil || err.Error() != errNeedLogin {
		t.Error("expected auth error")
	}
}

func TestGetMyBookingsAuthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	result, _ := e.Login(ctx, "test", "test")

	// Book a product first
	_, err := e.BookProduct(ctx, result.Token, 1, "interested")
	if err != nil {
		t.Fatalf("book error: %v", err)
	}

	bookings, err := e.GetMyBookings(ctx, result.Token)
	if err != nil {
		t.Fatalf("get bookings error: %v", err)
	}
	if len(bookings) != 1 {
		t.Errorf("expected 1 booking, got %d", len(bookings))
	}
	if bookings[0].ProductName != "MacBook Pro" {
		t.Errorf("expected product name 'MacBook Pro', got '%s'", bookings[0].ProductName)
	}
}

func TestGetMyBookingsUnauthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	_, err := e.GetMyBookings(ctx, "")
	if err == nil || err.Error() != errNeedLogin {
		t.Error("expected auth error")
	}
}

func TestCancelBookingAuthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	result, _ := e.Login(ctx, "test", "test")

	booking, err := e.BookProduct(ctx, result.Token, 1, "want it")
	if err != nil {
		t.Fatalf("book error: %v", err)
	}

	err = e.CancelBooking(ctx, result.Token, booking.ID)
	if err != nil {
		t.Fatalf("cancel error: %v", err)
	}

	// Verify it's gone
	bookings, err := e.GetMyBookings(ctx, result.Token)
	if err != nil {
		t.Fatalf("get bookings error: %v", err)
	}
	if len(bookings) != 0 {
		t.Errorf("expected 0 bookings after cancel, got %d", len(bookings))
	}
}

func TestCancelBookingUnauthenticated(t *testing.T) {
	e := setupTestTools(t)
	ctx := context.Background()

	err := e.CancelBooking(ctx, "", 1)
	if err == nil || err.Error() != errNeedLogin {
		t.Error("expected auth error")
	}
}
