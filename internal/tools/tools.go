package tools

import (
	"fmt"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
)

type Engine struct {
	db   *db.DB
	auth *auth.Auth
}

type LoginResult struct {
	Token    string `json:"token"`
	Username string `json:"user"`
}

func New(database *db.DB, a *auth.Auth) *Engine {
	return &Engine{db: database, auth: a}
}

func (e *Engine) Login(username, password string) (*LoginResult, error) {
	user, err := e.db.GetUserByUsername(username)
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

func (e *Engine) SearchProducts(token, query, category string) ([]db.Product, error) {
	if _, err := e.requireAuth(token); err != nil {
		return nil, err
	}
	return e.db.SearchProducts(query, category)
}

func (e *Engine) BookProduct(token string, productID int, note string) (*db.Booking, error) {
	claims, err := e.requireAuth(token)
	if err != nil {
		return nil, err
	}

	// Verify product exists
	if _, err := e.db.GetProductByID(productID); err != nil {
		return nil, fmt.Errorf("product not found")
	}

	return e.db.CreateBooking(claims.UserID, productID, note)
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
