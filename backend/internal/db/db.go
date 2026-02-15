// Package db provides database access for the agent application.
package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
)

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

// Product represents a smartphone in the catalog.
type Product struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Brand      string  `json:"brand"`
	Price      float64 `json:"price"`
	RAMGB      int     `json:"ram_gb"`
	StorageGB  int     `json:"storage_gb"`
	BatteryMAh int     `json:"battery_mah"`
	DisplayIn  float64 `json:"display_size"`
	DisplayRes string  `json:"display_res"`
	OS         string  `json:"os"`
	Camera     string  `json:"camera"`
	Chipset    string  `json:"chipset"`
	ImageURL   string  `json:"image_url"`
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
	Brand       string  `json:"brand"`
	Price       float64 `json:"price"`
	Note        string  `json:"note"`
	BookedAt    string  `json:"booked_at"`
}

// New opens a PostgreSQL database connection.
func New(dsn string) (*DB, error) {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}

	if err := conn.PingContext(context.Background()); err != nil {
		return nil, fmt.Errorf("pinging db: %w", err)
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

// BrandCount holds a brand name and its product count.
type BrandCount struct {
	Brand string `json:"brand"`
	Count int    `json:"count"`
}

// StoreStats holds aggregate info about the product catalog.
type StoreStats struct {
	TotalProducts int          `json:"total_products"`
	Brands        []BrandCount `json:"brands"`
	MinPrice      float64      `json:"min_price"`
	MaxPrice      float64      `json:"max_price"`
}

// GetStoreStats returns aggregate statistics about the product catalog.
func (d *DB) GetStoreStats(ctx context.Context) (*StoreStats, error) {
	var stats StoreStats
	err := d.conn.QueryRowContext(ctx,
		"SELECT COUNT(*), COALESCE(MIN(price), 0), COALESCE(MAX(price), 0) FROM products",
	).Scan(&stats.TotalProducts, &stats.MinPrice, &stats.MaxPrice)
	if err != nil {
		return nil, err
	}

	rows, err := d.conn.QueryContext(ctx,
		"SELECT brand, COUNT(*) FROM products GROUP BY brand ORDER BY COUNT(*) DESC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var bc BrandCount
		if err := rows.Scan(&bc.Brand, &bc.Count); err != nil {
			return nil, err
		}
		stats.Brands = append(stats.Brands, bc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &stats, nil
}

// Exec executes a query without returning any rows.
func (d *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.conn.ExecContext(ctx, query, args...)
}

// GetUserByUsername retrieves a user by username.
func (d *DB) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	err := d.conn.QueryRowContext(ctx,
		"SELECT id, username, password_hash, full_name FROM users WHERE username = $1",
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// SearchProducts searches smartphones with flexible filters.
func (d *DB) SearchProducts(ctx context.Context, query, brand string, minRAM, minStorage, minBattery int) ([]Product, error) {
	q := `SELECT id, name, brand, price, ram_gb, storage_gb, battery_mah,
	      display_size, display_res, os, camera, chipset, image_url
	      FROM products WHERE 1=1`
	args := []any{}
	n := 0

	if query != "" {
		n++
		like := "%" + query + "%"
		q += fmt.Sprintf(" AND (name ILIKE $%d OR chipset ILIKE $%d OR os ILIKE $%d)", n, n, n)
		args = append(args, like)
	}
	if brand != "" {
		n++
		q += fmt.Sprintf(" AND brand ILIKE $%d", n)
		args = append(args, "%"+brand+"%")
	}
	if minRAM > 0 {
		n++
		q += fmt.Sprintf(" AND ram_gb >= $%d", n)
		args = append(args, minRAM)
	}
	if minStorage > 0 {
		n++
		q += fmt.Sprintf(" AND storage_gb >= $%d", n)
		args = append(args, minStorage)
	}
	if minBattery > 0 {
		n++
		q += fmt.Sprintf(" AND battery_mah >= $%d", n)
		args = append(args, minBattery)
	}

	q += " ORDER BY price DESC LIMIT 20"

	rows, err := d.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Brand, &p.Price,
			&p.RAMGB, &p.StorageGB, &p.BatteryMAh,
			&p.DisplayIn, &p.DisplayRes, &p.OS, &p.Camera, &p.Chipset, &p.ImageURL); err != nil {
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
		`SELECT id, name, brand, price, ram_gb, storage_gb, battery_mah,
		 display_size, display_res, os, camera, chipset, image_url
		 FROM products WHERE id = $1`,
		id,
	).Scan(&p.ID, &p.Name, &p.Brand, &p.Price,
		&p.RAMGB, &p.StorageGB, &p.BatteryMAh,
		&p.DisplayIn, &p.DisplayRes, &p.OS, &p.Camera, &p.Chipset, &p.ImageURL)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateBooking creates a new booking for a user and product.
func (d *DB) CreateBooking(ctx context.Context, userID, productID int, note string) (*Booking, error) {
	var id int
	err := d.conn.QueryRowContext(ctx,
		"INSERT INTO bookings (user_id, product_id, note) VALUES ($1, $2, $3) RETURNING id",
		userID, productID, note,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &Booking{ID: id, UserID: userID, ProductID: productID, Note: note}, nil
}

// GetBookingsByUser retrieves all bookings for a given user.
func (d *DB) GetBookingsByUser(ctx context.Context, userID int) ([]Booking, error) {
	rows, err := d.conn.QueryContext(ctx,
		"SELECT id, user_id, product_id, note, created_at FROM bookings WHERE user_id = $1",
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
		`SELECT b.id, p.id, p.name, p.brand, p.price, b.note, b.created_at
		 FROM bookings b
		 JOIN products p ON b.product_id = p.id
		 WHERE b.user_id = $1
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
		if err := rows.Scan(&bp.BookingID, &bp.ProductID, &bp.ProductName, &bp.Brand, &bp.Price, &bp.Note, &bp.BookedAt); err != nil {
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
		"DELETE FROM bookings WHERE id = $1 AND user_id = $2",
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
