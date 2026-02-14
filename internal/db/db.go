package db

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schema string

type DB struct {
	conn *sql.DB
}

type User struct {
	ID           int
	Username     string
	PasswordHash string
	FullName     string
}

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

type Booking struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	ProductID int    `json:"product_id"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}

	if _, err := conn.Exec(schema); err != nil {
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return &DB{conn: conn}, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	return d.conn.Exec(query, args...)
}

func (d *DB) GetUserByUsername(username string) (*User, error) {
	var u User
	err := d.conn.QueryRow(
		"SELECT id, username, password_hash, full_name FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (d *DB) SearchProducts(query, category string) ([]Product, error) {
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

	rows, err := d.conn.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (d *DB) GetProductByID(id int) (*Product, error) {
	var p Product
	err := d.conn.QueryRow(
		"SELECT id, name, description, category, price, stock FROM products WHERE id = ?",
		id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.Price, &p.Stock)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (d *DB) CreateBooking(userID, productID int, note string) (*Booking, error) {
	res, err := d.conn.Exec(
		"INSERT INTO bookings (user_id, product_id, note) VALUES (?, ?, ?)",
		userID, productID, note,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Booking{ID: int(id), UserID: userID, ProductID: productID, Note: note}, nil
}

func (d *DB) GetBookingsByUser(userID int) ([]Booking, error) {
	rows, err := d.conn.Query(
		"SELECT id, user_id, product_id, note, created_at FROM bookings WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []Booking
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.ProductID, &b.Note, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}
