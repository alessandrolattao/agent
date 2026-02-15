// Package tools provides the business logic layer for agent operations.
package tools

import (
	"context"
	"fmt"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
)

// Engine orchestrates tools using the database and auth services.
type Engine struct {
	db   *db.DB
	auth *auth.Auth
}

// LoginResult holds the result of a successful login.
type LoginResult struct {
	Token    string `json:"token"`
	Username string `json:"user"`
}

// New creates a new Engine with the given database and auth.
func New(database *db.DB, a *auth.Auth) *Engine {
	return &Engine{db: database, auth: a}
}

// GetStoreStats returns aggregate info about the catalog (no auth required).
func (e *Engine) GetStoreStats(ctx context.Context) (*db.StoreStats, error) {
	return e.db.GetStoreStats(ctx)
}

// Login authenticates a user and returns a JWT token.
func (e *Engine) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	user, err := e.db.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	if !auth.CheckPassword(user.PasswordHash, password) {
		return nil, fmt.Errorf("invalid username or password")
	}

	token, err := e.auth.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, fmt.Errorf("generating token: %w", err)
	}

	return &LoginResult{Token: token, Username: user.Username}, nil
}

// SearchProducts searches smartphones after validating authentication.
func (e *Engine) SearchProducts(ctx context.Context, token, query, brand string, minRAM, minStorage, minBattery int) ([]db.Product, error) {
	if _, err := e.requireAuth(token); err != nil {
		return nil, err
	}
	return e.db.SearchProducts(ctx, query, brand, minRAM, minStorage, minBattery)
}

// BookProduct books a product after validating authentication.
func (e *Engine) BookProduct(ctx context.Context, token string, productID int, note string) (*db.Booking, error) {
	claims, err := e.requireAuth(token)
	if err != nil {
		return nil, err
	}

	// Verify product exists
	if _, err := e.db.GetProductByID(ctx, productID); err != nil {
		return nil, fmt.Errorf("product not found")
	}

	return e.db.CreateBooking(ctx, claims.UserID, productID, note)
}

// GetMyBookings returns all bookings with product details for the authenticated user.
func (e *Engine) GetMyBookings(ctx context.Context, token string) ([]db.BookingWithProduct, error) {
	claims, err := e.requireAuth(token)
	if err != nil {
		return nil, err
	}
	return e.db.GetBookingsWithProducts(ctx, claims.UserID)
}

// CancelBooking deletes a booking for the authenticated user.
func (e *Engine) CancelBooking(ctx context.Context, token string, bookingID int) error {
	claims, err := e.requireAuth(token)
	if err != nil {
		return err
	}
	return e.db.DeleteBooking(ctx, bookingID, claims.UserID)
}

func (e *Engine) requireAuth(token string) (*auth.Claims, error) {
	if token == "" {
		return nil, fmt.Errorf("you need to login first")
	}
	claims, err := e.auth.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("you need to login first")
	}
	return claims, nil
}
