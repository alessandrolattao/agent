// Package db provides database access for the agent application.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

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
	q1 := "SELECT COUNT(*), COALESCE(MIN(price), 0), COALESCE(MAX(price), 0) FROM products"
	start := time.Now()
	err := d.conn.QueryRowContext(ctx, q1).Scan(&stats.TotalProducts, &stats.MinPrice, &stats.MaxPrice)
	logQuery(q1, nil, time.Since(start))
	if err != nil {
		return nil, err
	}

	q2 := "SELECT brand, COUNT(*) FROM products GROUP BY brand ORDER BY COUNT(*) DESC"
	start = time.Now()
	rows, err := d.conn.QueryContext(ctx, q2)
	logQuery(q2, nil, time.Since(start))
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

// pq converts a Go int slice into a format pgx accepts for ANY($1) queries.
func pq(ids []int) any {
	return ids
}

func logQuery(query string, args []any, dur time.Duration) {
	log.Printf("[SQL] %s | args=%v | %s", query, args, dur.Round(time.Microsecond))
}

// Exec executes a query without returning any rows.
func (d *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	start := time.Now()
	res, err := d.conn.ExecContext(ctx, query, args...)
	logQuery(query, args, time.Since(start))
	return res, err
}

// GetUserByUsername retrieves a user by username.
func (d *DB) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	q := "SELECT id, username, password_hash, full_name FROM users WHERE username = $1"
	start := time.Now()
	err := d.conn.QueryRowContext(ctx, q, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName)
	logQuery(q, []any{username}, time.Since(start))
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// SearchFilters holds optional search parameters.
type SearchFilters struct {
	Query      string
	Brand      string
	MinRAM     int
	MinStorage int
	MinBattery int
	MinPrice   float64
	MaxPrice   float64
}

// SearchProducts searches smartphones with flexible filters.
//
//nolint:funlen,cyclop // query builder with many optional filters
func (d *DB) SearchProducts(ctx context.Context, f SearchFilters) ([]Product, error) {
	q := `SELECT id, name, brand, price, ram_gb, storage_gb, battery_mah,
	      display_size, display_res, os, camera, chipset, image_url
	      FROM products WHERE 1=1`
	args := []any{}
	n := 0

	if f.Query != "" {
		n++
		like := "%" + f.Query + "%"
		q += fmt.Sprintf(" AND (name ILIKE $%d OR chipset ILIKE $%d OR os ILIKE $%d)", n, n, n)
		args = append(args, like)
	}
	if f.Brand != "" {
		n++
		q += fmt.Sprintf(" AND brand ILIKE $%d", n)
		args = append(args, "%"+f.Brand+"%")
	}
	if f.MinRAM > 0 {
		n++
		q += fmt.Sprintf(" AND ram_gb >= $%d", n)
		args = append(args, f.MinRAM)
	}
	if f.MinStorage > 0 {
		n++
		q += fmt.Sprintf(" AND storage_gb >= $%d", n)
		args = append(args, f.MinStorage)
	}
	if f.MinBattery > 0 {
		n++
		q += fmt.Sprintf(" AND battery_mah >= $%d", n)
		args = append(args, f.MinBattery)
	}
	if f.MinPrice > 0 {
		n++
		q += fmt.Sprintf(" AND price >= $%d", n)
		args = append(args, f.MinPrice)
	}
	if f.MaxPrice > 0 {
		n++
		q += fmt.Sprintf(" AND price <= $%d", n)
		args = append(args, f.MaxPrice)
	}

	q += " ORDER BY price DESC LIMIT 20"

	start := time.Now()
	rows, err := d.conn.QueryContext(ctx, q, args...)
	logQuery(q, args, time.Since(start))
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

// GetProductsByIDs retrieves multiple products by their IDs.
func (d *DB) GetProductsByIDs(ctx context.Context, ids []int) ([]Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	q := `SELECT id, name, brand, price, ram_gb, storage_gb, battery_mah,
	      display_size, display_res, os, camera, chipset, image_url
	      FROM products WHERE id = ANY($1)`
	start := time.Now()
	rows, err := d.conn.QueryContext(ctx, q, pq(ids))
	logQuery(q, []any{ids}, time.Since(start))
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

// PopularProduct extends Product with a booking count.
type PopularProduct struct {
	Product
	BookingCount int `json:"booking_count"`
}

// GetPopularProducts returns the most booked products.
func (d *DB) GetPopularProducts(ctx context.Context, limit int) ([]PopularProduct, error) {
	if limit <= 0 {
		limit = 10
	}
	q := `SELECT p.id, p.name, p.brand, p.price, p.ram_gb, p.storage_gb, p.battery_mah,
	      p.display_size, p.display_res, p.os, p.camera, p.chipset, p.image_url,
	      COUNT(b.id) AS booking_count
	      FROM products p
	      JOIN bookings b ON b.product_id = p.id
	      GROUP BY p.id
	      ORDER BY booking_count DESC
	      LIMIT $1`
	start := time.Now()
	rows, err := d.conn.QueryContext(ctx, q, limit)
	logQuery(q, []any{limit}, time.Since(start))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var products []PopularProduct
	for rows.Next() {
		var pp PopularProduct
		if err := rows.Scan(&pp.ID, &pp.Name, &pp.Brand, &pp.Price,
			&pp.RAMGB, &pp.StorageGB, &pp.BatteryMAh,
			&pp.DisplayIn, &pp.DisplayRes, &pp.OS, &pp.Camera, &pp.Chipset, &pp.ImageURL,
			&pp.BookingCount); err != nil {
			return nil, err
		}
		products = append(products, pp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

// GetProductByID retrieves a single product by its ID.
func (d *DB) GetProductByID(ctx context.Context, id int) (*Product, error) {
	var p Product
	q := `SELECT id, name, brand, price, ram_gb, storage_gb, battery_mah,
		 display_size, display_res, os, camera, chipset, image_url
		 FROM products WHERE id = $1`
	start := time.Now()
	err := d.conn.QueryRowContext(ctx, q, id).Scan(&p.ID, &p.Name, &p.Brand, &p.Price,
		&p.RAMGB, &p.StorageGB, &p.BatteryMAh,
		&p.DisplayIn, &p.DisplayRes, &p.OS, &p.Camera, &p.Chipset, &p.ImageURL)
	logQuery(q, []any{id}, time.Since(start))
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateBooking creates a new booking for a user and product.
func (d *DB) CreateBooking(ctx context.Context, userID, productID int, note string) (*Booking, error) {
	var id int
	q := "INSERT INTO bookings (user_id, product_id, note) VALUES ($1, $2, $3) RETURNING id"
	start := time.Now()
	err := d.conn.QueryRowContext(ctx, q, userID, productID, note).Scan(&id)
	logQuery(q, []any{userID, productID, note}, time.Since(start))
	if err != nil {
		return nil, err
	}
	return &Booking{ID: id, UserID: userID, ProductID: productID, Note: note}, nil
}

// GetBookingsByUser retrieves all bookings for a given user.
func (d *DB) GetBookingsByUser(ctx context.Context, userID int) ([]Booking, error) {
	q := "SELECT id, user_id, product_id, note, created_at FROM bookings WHERE user_id = $1"
	start := time.Now()
	rows, err := d.conn.QueryContext(ctx, q, userID)
	logQuery(q, []any{userID}, time.Since(start))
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
	q := `SELECT b.id, p.id, p.name, p.brand, p.price, b.note, b.created_at
		 FROM bookings b
		 JOIN products p ON b.product_id = p.id
		 WHERE b.user_id = $1
		 ORDER BY b.created_at DESC`
	start := time.Now()
	rows, err := d.conn.QueryContext(ctx, q, userID)
	logQuery(q, []any{userID}, time.Since(start))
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
	q := "DELETE FROM bookings WHERE id = $1 AND user_id = $2"
	start := time.Now()
	res, err := d.conn.ExecContext(ctx, q, bookingID, userID)
	logQuery(q, []any{bookingID, userID}, time.Since(start))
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
