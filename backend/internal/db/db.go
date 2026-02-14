// Package db provides database access for the agent application.
package db

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

//go:embed schema.sql
var schema string

// DB wraps a sql.DB connection for the agent application.
type DB struct {
	conn *sql.DB
}

// User represents a registered user.
type User struct {
	ID           int
	Username     string
	PasswordHash string
	FullName     string
}

// Product represents a product in the catalog.
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

// Booking represents a user's product booking.
type Booking struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	ProductID int    `json:"product_id"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

// BookingWithProduct combines a booking with its product details.
type BookingWithProduct struct {
	BookingID   int     `json:"booking_id"`
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Note        string  `json:"note"`
	BookedAt    string  `json:"booked_at"`
}

// New opens a SQLite database at dbPath and creates the schema.
func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}

	if _, err := conn.ExecContext(context.Background(), schema); err != nil {
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return &DB{conn: conn}, nil
}

// Close closes the underlying database connection.
func (d *DB) Close() error {
	return d.conn.Close()
}

// Conn returns the underlying sql.DB connection for testing purposes.
func (d *DB) Conn() *sql.DB {
	return d.conn
}

// Exec executes a query without returning any rows.
func (d *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.conn.ExecContext(ctx, query, args...)
}

// GetUserByUsername retrieves a user by username.
func (d *DB) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	err := d.conn.QueryRowContext(ctx,
		"SELECT id, username, password_hash, full_name FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// SearchProducts searches products by name and/or category.
func (d *DB) SearchProducts(ctx context.Context, query, category string) ([]Product, error) {
	q := "SELECT id, name, description, category, price, stock FROM products WHERE 1=1"
	args := []any{}

	if query != "" {
		q += " AND (name LIKE ? OR description LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like)
	}
	if category != "" {
		q += " AND category = ?"
		args = append(args, category)
	}

	q += " LIMIT 20"

	rows, err := d.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

// GetProductByID retrieves a single product by its ID.
func (d *DB) GetProductByID(ctx context.Context, id int) (*Product, error) {
	var p Product
	err := d.conn.QueryRowContext(ctx,
		"SELECT id, name, description, category, price, stock FROM products WHERE id = ?",
		id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.Price, &p.Stock)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateBooking creates a new booking for a user and product.
func (d *DB) CreateBooking(ctx context.Context, userID, productID int, note string) (*Booking, error) {
	res, err := d.conn.ExecContext(ctx,
		"INSERT INTO bookings (user_id, product_id, note) VALUES (?, ?, ?)",
		userID, productID, note,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Booking{ID: int(id), UserID: userID, ProductID: productID, Note: note}, nil
}

// GetBookingsByUser retrieves all bookings for a given user.
func (d *DB) GetBookingsByUser(ctx context.Context, userID int) ([]Booking, error) {
	rows, err := d.conn.QueryContext(ctx,
		"SELECT id, user_id, product_id, note, created_at FROM bookings WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var bookings []Booking
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.ProductID, &b.Note, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

// GetBookingsWithProducts retrieves all bookings for a user joined with product details.
func (d *DB) GetBookingsWithProducts(ctx context.Context, userID int) ([]BookingWithProduct, error) {
	rows, err := d.conn.QueryContext(ctx,
		`SELECT b.id, p.id, p.name, p.category, p.price, b.note, b.created_at
		 FROM bookings b
		 JOIN products p ON b.product_id = p.id
		 WHERE b.user_id = ?
		 ORDER BY b.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var results []BookingWithProduct
	for rows.Next() {
		var bp BookingWithProduct
		if err := rows.Scan(&bp.BookingID, &bp.ProductID, &bp.ProductName, &bp.Category, &bp.Price, &bp.Note, &bp.BookedAt); err != nil {
			return nil, err
		}
		results = append(results, bp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// DeleteBooking deletes a booking by ID, ensuring it belongs to the given user.
func (d *DB) DeleteBooking(ctx context.Context, bookingID, userID int) error {
	res, err := d.conn.ExecContext(ctx,
		"DELETE FROM bookings WHERE id = ? AND user_id = ?",
		bookingID, userID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("booking not found")
	}
	return nil
}
