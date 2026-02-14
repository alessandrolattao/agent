# Agent Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build an AI chat agent with Go backend, Ollama (Llama 3.1 8B), MCP tools (login, search, booking), SQLite, and Vue 3 + DaisyUI frontend.

**Architecture:** Single Go server handles WebSocket API for Vue frontend, Ollama orchestration with tool calling loop, and MCP server interface for external clients. SQLite stores users, products, and bookings.

**Tech Stack:** Go (mcp-go, go-sqlite3, golang-jwt, gorilla/websocket), Vue 3 + Vite + DaisyUI, Ollama with llama3.1:8b

**Parallelization:** Tasks 1-6 are sequential (Go backend). Task 7 (Vue frontend) can run IN PARALLEL with Tasks 3-6. Task 8 depends on all previous tasks.

---

### Task 1: Project Scaffolding

**Owner:** go-backend

**Files:**
- Create: `go.mod`
- Create: `cmd/server/main.go`
- Create: `Makefile`
- Create: `data/.gitkeep`

**Step 1: Initialize Go module**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent
go mod init github.com/alessandrolattao/agent
```

**Step 2: Create directory structure**

Run:
```bash
mkdir -p cmd/server internal/{api,agent,tools,db,auth,mcp} data frontend
```

**Step 3: Create minimal main.go**

Create `cmd/server/main.go`:
```go
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("agent server starting...")
	return nil
}
```

**Step 4: Create Makefile**

Create `Makefile`:
```makefile
.PHONY: build server seed frontend dev clean

build:
	go build -o bin/server ./cmd/server

server: build
	./bin/server

seed:
	go run ./cmd/seed

frontend:
	cd frontend && npm run dev

dev:
	$(MAKE) -j2 server frontend

clean:
	rm -rf bin/ data/agent.db

test:
	go test ./... -v
```

**Step 5: Verify build works**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go build ./cmd/server`
Expected: builds without errors

**Step 6: Commit**

```bash
git add -A
git commit -m "scaffold: project structure with Go module and Makefile"
```

---

### Task 2: SQLite Database Layer

**Owner:** go-backend

**Files:**
- Create: `internal/db/db.go`
- Create: `internal/db/db_test.go`
- Create: `data/schema.sql`
- Create: `data/seed.sql`
- Create: `cmd/seed/main.go`

**Step 1: Install SQLite dependency**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent
go get github.com/mattn/go-sqlite3
```

**Step 2: Create schema.sql**

Create `data/schema.sql`:
```sql
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    category TEXT NOT NULL,
    price REAL NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    image_url TEXT
);

CREATE TABLE IF NOT EXISTS bookings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    product_id INTEGER NOT NULL REFERENCES products(id),
    note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, product_id)
);
```

**Step 3: Create seed.sql**

Create `data/seed.sql` with 1 test user (password "test" hashed with bcrypt) and ~50 products across categories (electronics, home, sports, books, clothing). Generate the bcrypt hash at runtime in the seed command since it's environment-dependent.

Create `cmd/seed/main.go`:
```go
package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	os.Remove("data/agent.db")

	db, err := sql.Open("sqlite3", "data/agent.db?_foreign_keys=on")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening db: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	schema, err := os.ReadFile("data/schema.sql")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading schema: %v\n", err)
		os.Exit(1)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		fmt.Fprintf(os.Stderr, "error creating schema: %v\n", err)
		os.Exit(1)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	db.Exec("INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User")

	products := []struct {
		name, desc, category string
		price                float64
		stock                int
	}{
		{"MacBook Pro 14\"", "Apple M3 Pro, 18GB RAM, 512GB SSD", "electronics", 1999.99, 10},
		{"Sony WH-1000XM5", "Wireless noise-cancelling headphones", "electronics", 349.99, 25},
		{"Samsung Galaxy S24", "128GB, 8GB RAM, 6.2\" display", "electronics", 799.99, 15},
		{"iPad Air", "M2 chip, 10.9\" display, 256GB", "electronics", 599.99, 20},
		{"LG OLED C4 55\"", "4K Smart TV, Dolby Vision, 120Hz", "electronics", 1299.99, 8},
		{"Kindle Paperwhite", "6.8\" display, 16GB, adjustable warm light", "electronics", 139.99, 30},
		{"Logitech MX Master 3S", "Wireless ergonomic mouse", "electronics", 99.99, 40},
		{"Mechanical Keyboard K8", "TKL, Gateron Brown switches, RGB", "electronics", 79.99, 35},
		{"Dell UltraSharp 27\"", "4K USB-C Monitor, IPS", "electronics", 449.99, 12},
		{"AirPods Pro 2", "Active noise cancellation, USB-C", "electronics", 249.99, 50},
		{"Dyson V15 Detect", "Cordless vacuum cleaner, laser dust detection", "home", 749.99, 10},
		{"Nespresso Vertuo Plus", "Coffee machine with milk frother", "home", 199.99, 20},
		{"iRobot Roomba j7+", "Self-emptying robot vacuum", "home", 599.99, 15},
		{"Philips Hue Starter Kit", "3 smart bulbs + bridge + dimmer", "home", 129.99, 30},
		{"Instant Pot Duo 7-in-1", "6 Qt electric pressure cooker", "home", 89.99, 25},
		{"Dyson Pure Cool", "Air purifier + fan, HEPA filter", "home", 449.99, 8},
		{"KitchenAid Artisan", "Stand mixer, 5 Qt, 10 speeds", "home", 379.99, 12},
		{"Breville Barista Express", "Espresso machine with grinder", "home", 699.99, 7},
		{"Le Creuset Dutch Oven", "5.5 Qt, enameled cast iron", "home", 369.99, 15},
		{"Vitamix E310", "Professional-grade blender", "home", 349.99, 18},
		{"Nike Air Max 270", "Men's running shoes", "clothing", 150.00, 40},
		{"Levi's 501 Original", "Men's straight fit jeans", "clothing", 69.50, 50},
		{"Patagonia Better Sweater", "Fleece jacket, recycled polyester", "clothing", 139.00, 20},
		{"Ray-Ban Aviator Classic", "Gold frame, green lens", "clothing", 163.00, 35},
		{"North Face Nuptse", "700-fill down jacket", "clothing", 280.00, 15},
		{"Adidas Ultraboost 23", "Running shoes, Continental rubber", "clothing", 190.00, 30},
		{"Carhartt WIP Hoodie", "Heavyweight cotton hoodie", "clothing", 89.00, 25},
		{"Dr. Martens 1460", "Classic 8-eye boot, black smooth", "clothing", 170.00, 22},
		{"Uniqlo Ultra Light Down", "Packable puffer jacket", "clothing", 79.90, 45},
		{"Converse Chuck Taylor", "Classic canvas high top", "clothing", 65.00, 60},
		{"Garmin Forerunner 265", "GPS running smartwatch", "sports", 449.99, 15},
		{"Yeti Rambler 26oz", "Vacuum insulated water bottle", "sports", 40.00, 50},
		{"Theragun Mini", "Portable massage gun", "sports", 199.00, 20},
		{"Manduka PRO Yoga Mat", "6mm, lifetime guarantee", "sports", 120.00, 25},
		{"TRX PRO4 System", "Suspension training kit", "sports", 219.95, 12},
		{"Hydro Flask 32oz", "Wide mouth, stainless steel", "sports", 44.95, 40},
		{"Fitbit Charge 6", "Fitness tracker with GPS", "sports", 159.95, 30},
		{"Coleman Sundome Tent", "4-person, easy setup", "sports", 79.99, 18},
		{"Osprey Atmos AG 65", "Backpacking backpack", "sports", 300.00, 10},
		{"Bose SoundLink Flex", "Portable bluetooth speaker, waterproof", "sports", 149.00, 35},
		{"Atomic Habits", "James Clear - Build good habits", "books", 16.99, 100},
		{"Dune", "Frank Herbert - Sci-fi classic", "books", 12.99, 80},
		{"The Pragmatic Programmer", "Hunt & Thomas - Software craftsmanship", "books", 49.99, 30},
		{"Designing Data-Intensive Apps", "Martin Kleppmann - Distributed systems", "books", 45.99, 25},
		{"Project Hail Mary", "Andy Weir - Space adventure", "books", 14.99, 60},
		{"Clean Code", "Robert C. Martin - Software quality", "books", 39.99, 35},
		{"Sapiens", "Yuval Noah Harari - History of humankind", "books", 18.99, 70},
		{"The Go Programming Language", "Donovan & Kernighan", "books", 44.99, 20},
		{"Neuromancer", "William Gibson - Cyberpunk", "books", 11.99, 45},
		{"Staff Engineer", "Will Larson - Leadership beyond management", "books", 34.99, 15},
	}

	for _, p := range products {
		db.Exec("INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
			p.name, p.desc, p.category, p.price, p.stock)
	}

	fmt.Println("Database seeded successfully: data/agent.db")
	fmt.Printf("  - 1 user (test/test)\n")
	fmt.Printf("  - %d products\n", len(products))
}
```

**Step 4: Write db.go with repository functions**

Create `internal/db/db.go`:
```go
package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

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
	schema, err := os.ReadFile("data/schema.sql")
	if err != nil {
		return nil, fmt.Errorf("reading schema: %w", err)
	}

	conn, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}

	if _, err := conn.Exec(string(schema)); err != nil {
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return &DB{conn: conn}, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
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
```

**Step 5: Write db_test.go**

Create `internal/db/db_test.go`:
```go
package db

import (
	"os"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func setupTestDB(t *testing.T) *DB {
	t.Helper()

	// Copy schema to temp location for test
	os.MkdirAll("data", 0755)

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
```

**Step 6: Run tests**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go mod tidy && go test ./internal/db/ -v`
Expected: all tests PASS

**Step 7: Run seed command**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go run ./cmd/seed`
Expected: "Database seeded successfully" with 1 user and 50 products

**Step 8: Commit**

```bash
git add -A
git commit -m "feat: SQLite database layer with schema, repository, seed, and tests"
```

---

### Task 3: Auth Module (JWT)

**Owner:** go-backend

**Files:**
- Create: `internal/auth/auth.go`
- Create: `internal/auth/auth_test.go`

**Step 1: Install JWT dependency**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
```

**Step 2: Write auth_test.go**

Create `internal/auth/auth_test.go`:
```go
package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestGenerateAndValidateToken(t *testing.T) {
	a := New("test-secret-key-for-testing")

	token, err := a.GenerateToken(1, "test")
	if err != nil {
		t.Fatalf("generate error: %v", err)
	}
	if token == "" {
		t.Fatal("token should not be empty")
	}

	claims, err := a.ValidateToken(token)
	if err != nil {
		t.Fatalf("validate error: %v", err)
	}
	if claims.UserID != 1 {
		t.Errorf("expected user_id 1, got %d", claims.UserID)
	}
	if claims.Username != "test" {
		t.Errorf("expected username 'test', got '%s'", claims.Username)
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	a := New("test-secret")

	_, err := a.ValidateToken("invalid-token")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestCheckPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)

	if !CheckPassword(string(hash), "test") {
		t.Error("password should match")
	}
	if CheckPassword(string(hash), "wrong") {
		t.Error("password should not match")
	}
}
```

**Step 3: Run test to verify it fails**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go test ./internal/auth/ -v`
Expected: FAIL (package doesn't exist yet)

**Step 4: Write auth.go**

Create `internal/auth/auth.go`:
```go
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Auth struct {
	secretKey []byte
}

type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func New(secret string) *Auth {
	return &Auth{secretKey: []byte(secret)}
}

func (a *Auth) GenerateToken(userID int, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.secretKey)
}

func (a *Auth) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return a.secretKey, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
```

**Step 5: Run tests**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go test ./internal/auth/ -v`
Expected: all tests PASS

**Step 6: Commit**

```bash
git add -A
git commit -m "feat: JWT auth module with token generation, validation, and password check"
```

---

### Task 4: Tool Implementations

**Owner:** go-backend

**Files:**
- Create: `internal/tools/tools.go`
- Create: `internal/tools/tools_test.go`

**Step 1: Write tools_test.go**

Create `internal/tools/tools_test.go`:
```go
package tools

import (
	"os"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
)

func setupTestTools(t *testing.T) *Engine {
	t.Helper()
	os.MkdirAll("data", 0755)

	database, err := db.New(":memory:")
	if err != nil {
		t.Fatalf("db error: %v", err)
	}

	// Seed test data via exported conn or helper
	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	database.Exec("INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User")
	database.Exec("INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
		"MacBook Pro", "M3 Pro laptop", "electronics", 1999.99, 10)

	a := auth.New("test-secret")
	e := New(database, a)

	t.Cleanup(func() { database.Close() })
	return e
}

func TestLoginSuccess(t *testing.T) {
	e := setupTestTools(t)

	result, err := e.Login("test", "test")
	if err != nil {
		t.Fatalf("login error: %v", err)
	}
	if result.Token == "" {
		t.Error("expected token")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	e := setupTestTools(t)

	_, err := e.Login("test", "wrong")
	if err == nil {
		t.Error("expected error for wrong password")
	}
}

func TestSearchProductsUnauthenticated(t *testing.T) {
	e := setupTestTools(t)

	_, err := e.SearchProducts("", "", "")
	if err == nil || err.Error() != "you need to login first" {
		t.Error("expected auth error")
	}
}

func TestSearchProductsAuthenticated(t *testing.T) {
	e := setupTestTools(t)

	result, _ := e.Login("test", "test")
	products, err := e.SearchProducts(result.Token, "macbook", "")
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}
}

func TestBookProductAuthenticated(t *testing.T) {
	e := setupTestTools(t)

	result, _ := e.Login("test", "test")
	booking, err := e.BookProduct(result.Token, 1, "want it")
	if err != nil {
		t.Fatalf("book error: %v", err)
	}
	if booking.ProductID != 1 {
		t.Error("wrong product_id")
	}
}

func TestBookProductUnauthenticated(t *testing.T) {
	e := setupTestTools(t)

	_, err := e.BookProduct("", 1, "want it")
	if err == nil || err.Error() != "you need to login first" {
		t.Error("expected auth error")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go test ./internal/tools/ -v`
Expected: FAIL

**Step 3: Write tools.go**

Create `internal/tools/tools.go`:
```go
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
```

**NOTE:** The test uses `database.Exec()` which doesn't exist on `db.DB` yet. You need to add an `Exec` method to `internal/db/db.go`:
```go
func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	return d.conn.Exec(query, args...)
}
```

**Step 4: Run tests**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go test ./internal/tools/ -v`
Expected: all tests PASS

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: tool engine with login, search_products, and book_product"
```

---

### Task 5: Ollama Agent Loop

**Owner:** go-backend

**Files:**
- Create: `internal/agent/agent.go`
- Create: `internal/agent/agent_test.go`

**Step 1: Write agent.go**

This is the core orchestration that talks to Ollama and manages tool calling.

Create `internal/agent/agent.go`:
```go
package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/alessandrolattao/agent/internal/tools"
)

type Agent struct {
	ollamaURL string
	model     string
	tools     *tools.Engine
}

type Session struct {
	Messages []Message
	Token    string // JWT stored after login
}

type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

type ToolCall struct {
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type OllamaRequest struct {
	Model    string         `json:"model"`
	Messages []Message      `json:"messages"`
	Tools    []OllamaTool   `json:"tools,omitempty"`
	Stream   bool           `json:"stream"`
}

type OllamaTool struct {
	Type     string             `json:"type"`
	Function OllamaToolFunction `json:"function"`
}

type OllamaToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type OllamaResponse struct {
	Message      Message `json:"message"`
	Done         bool    `json:"done"`
	DoneReason   string  `json:"done_reason,omitempty"`
}

func New(ollamaURL, model string, toolEngine *tools.Engine) *Agent {
	return &Agent{
		ollamaURL: ollamaURL,
		model:     model,
		tools:     toolEngine,
	}
}

func NewSession() *Session {
	return &Session{
		Messages: []Message{
			{
				Role: "system",
				Content: `You are a helpful shopping assistant. You can help users:
1. Login with their credentials (ask for username and password)
2. Search for products by name or category
3. Book products they're interested in

Always be friendly and helpful. When a user wants to login, ask them for their username and password, then use the login tool. For search and booking, you must be logged in first.

Available categories: electronics, home, clothing, sports, books`,
			},
		},
	}
}

func (a *Agent) toolDefinitions() []OllamaTool {
	return []OllamaTool{
		{
			Type: "function",
			Function: OllamaToolFunction{
				Name:        "login",
				Description: "Authenticate a user with username and password. Returns a JWT token on success.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"username": map[string]any{"type": "string", "description": "The username"},
						"password": map[string]any{"type": "string", "description": "The password"},
					},
					"required": []string{"username", "password"},
				},
			},
		},
		{
			Type: "function",
			Function: OllamaToolFunction{
				Name:        "search_products",
				Description: "Search products by name or category. Requires authentication.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query":    map[string]any{"type": "string", "description": "Search by product name (optional)"},
						"category": map[string]any{"type": "string", "description": "Filter by category: electronics, home, clothing, sports, books (optional)"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: OllamaToolFunction{
				Name:        "book_product",
				Description: "Book a product to show interest. Requires authentication.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"product_id": map[string]any{"type": "number", "description": "The product ID to book"},
						"note":       map[string]any{"type": "string", "description": "Optional note about why you're interested"},
					},
					"required": []string{"product_id"},
				},
			},
		},
	}
}

// Chat sends a message and processes the full tool-calling loop.
// It calls streamCallback for each text chunk from Ollama.
func (a *Agent) Chat(session *Session, userMessage string, streamCallback func(chunk string)) (string, error) {
	session.Messages = append(session.Messages, Message{Role: "user", Content: userMessage})

	for {
		resp, err := a.callOllama(session)
		if err != nil {
			return "", fmt.Errorf("ollama error: %w", err)
		}

		// If there are tool calls, execute them
		if len(resp.Message.ToolCalls) > 0 {
			session.Messages = append(session.Messages, resp.Message)

			for _, tc := range resp.Message.ToolCalls {
				result := a.executeTool(session, tc)
				session.Messages = append(session.Messages, Message{
					Role:    "tool",
					Content: result,
				})
			}
			continue // Loop back to get Ollama's response to tool results
		}

		// No tool calls - this is the final text response
		session.Messages = append(session.Messages, resp.Message)
		if streamCallback != nil {
			streamCallback(resp.Message.Content)
		}
		return resp.Message.Content, nil
	}
}

func (a *Agent) callOllama(session *Session) (*OllamaResponse, error) {
	reqBody := OllamaRequest{
		Model:    a.model,
		Messages: session.Messages,
		Tools:    a.toolDefinitions(),
		Stream:   false, // Non-streaming for tool loop; streaming handled at WebSocket level
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(a.ollamaURL+"/api/chat", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return nil, fmt.Errorf("parsing ollama response: %w (body: %s)", err, string(respBody))
	}

	return &ollamaResp, nil
}

func (a *Agent) executeTool(session *Session, tc ToolCall) string {
	switch tc.Function.Name {
	case "login":
		username, _ := tc.Function.Arguments["username"].(string)
		password, _ := tc.Function.Arguments["password"].(string)

		result, err := a.tools.Login(username, password)
		if err != nil {
			return fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}

		// Store token in session
		session.Token = result.Token
		return fmt.Sprintf(`{"success": true, "user": "%s", "message": "Login successful"}`, result.Username)

	case "search_products":
		query, _ := tc.Function.Arguments["query"].(string)
		category, _ := tc.Function.Arguments["category"].(string)

		products, err := a.tools.SearchProducts(session.Token, query, category)
		if err != nil {
			return fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}

		data, _ := json.Marshal(products)
		return string(data)

	case "book_product":
		productID := 0
		if id, ok := tc.Function.Arguments["product_id"].(float64); ok {
			productID = int(id)
		}
		note, _ := tc.Function.Arguments["note"].(string)

		booking, err := a.tools.BookProduct(session.Token, productID, note)
		if err != nil {
			return fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}

		data, _ := json.Marshal(booking)
		return string(data)

	default:
		return fmt.Sprintf(`{"error": "unknown tool: %s"}`, tc.Function.Name)
	}
}
```

**Step 2: Write a basic agent test**

Create `internal/agent/agent_test.go`:
```go
package agent

import (
	"testing"
)

func TestNewSession(t *testing.T) {
	s := NewSession()
	if len(s.Messages) != 1 {
		t.Errorf("expected 1 system message, got %d", len(s.Messages))
	}
	if s.Messages[0].Role != "system" {
		t.Errorf("expected system role, got %s", s.Messages[0].Role)
	}
	if s.Token != "" {
		t.Error("token should be empty initially")
	}
}

func TestToolDefinitions(t *testing.T) {
	a := New("http://localhost:11434", "llama3.1:8b", nil)
	defs := a.toolDefinitions()
	if len(defs) != 3 {
		t.Errorf("expected 3 tools, got %d", len(defs))
	}

	names := map[string]bool{}
	for _, d := range defs {
		names[d.Function.Name] = true
	}
	for _, expected := range []string{"login", "search_products", "book_product"} {
		if !names[expected] {
			t.Errorf("missing tool: %s", expected)
		}
	}
}
```

**Step 3: Run tests**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go test ./internal/agent/ -v`
Expected: PASS

**Step 4: Commit**

```bash
git add -A
git commit -m "feat: Ollama agent with tool-calling loop and session management"
```

---

### Task 6: WebSocket API

**Owner:** go-backend

**Files:**
- Create: `internal/api/api.go`
- Modify: `cmd/server/main.go`

**Step 1: Install WebSocket dependency**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent
go get github.com/gorilla/websocket
```

**Step 2: Write api.go**

Create `internal/api/api.go`:
```go
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/alessandrolattao/agent/internal/agent"
)

type Server struct {
	agent    *agent.Agent
	upgrader websocket.Upgrader
}

type WSMessage struct {
	Type    string `json:"type"`    // "message", "stream", "error"
	Content string `json:"content"`
}

func NewServer(a *agent.Agent) *Server {
	return &Server{
		agent: a,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in dev
			},
		},
	}
}

func (s *Server) SetupRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/chat/ws", s.handleWebSocket)
	mux.HandleFunc("/api/health", s.handleHealth)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	session := agent.NewSession()
	var writeMu sync.Mutex

	log.Printf("client connected: %s", conn.RemoteAddr())

	for {
		var msg WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("read error: %v", err)
			}
			break
		}

		if msg.Type != "message" {
			continue
		}

		response, err := s.agent.Chat(session, msg.Content, func(chunk string) {
			writeMu.Lock()
			defer writeMu.Unlock()
			conn.WriteJSON(WSMessage{Type: "stream", Content: chunk})
		})

		writeMu.Lock()
		if err != nil {
			conn.WriteJSON(WSMessage{Type: "error", Content: err.Error()})
		} else {
			conn.WriteJSON(WSMessage{Type: "message", Content: response})
		}
		writeMu.Unlock()
	}

	log.Printf("client disconnected: %s", conn.RemoteAddr())
}
```

**Step 3: Update main.go**

Replace `cmd/server/main.go` with:
```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/alessandrolattao/agent/internal/agent"
	"github.com/alessandrolattao/agent/internal/api"
	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
	"github.com/alessandrolattao/agent/internal/tools"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Config
	dbPath := envOr("DB_PATH", "data/agent.db")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production")
	ollamaURL := envOr("OLLAMA_URL", "http://localhost:11434")
	model := envOr("OLLAMA_MODEL", "llama3.1:8b")
	addr := envOr("ADDR", ":8080")

	// Init database
	database, err := db.New(dbPath)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer database.Close()

	// Init auth
	a := auth.New(jwtSecret)

	// Init tools
	toolEngine := tools.New(database, a)

	// Init agent
	ag := agent.New(ollamaURL, model, toolEngine)

	// Init HTTP server
	srv := api.NewServer(ag)

	log.Printf("server starting on %s", addr)
	log.Printf("ollama: %s (model: %s)", ollamaURL, model)
	log.Printf("database: %s", dbPath)

	return http.ListenAndServe(addr, srv.SetupRoutes())
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

**Step 4: Build and verify**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go mod tidy && go build ./cmd/server`
Expected: builds without errors

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: WebSocket API server with chat endpoint and health check"
```

---

### Task 7: Vue Frontend

**Owner:** vue-frontend

**Can run in PARALLEL with Tasks 3-6.**

**Step 1: Scaffold Vue project**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent
npm create vite@latest frontend -- --template vue
cd frontend
npm install
npm install -D tailwindcss @tailwindcss/vite daisyui
npm install markdown-it
```

**Step 2: Configure Vite with Tailwind**

Replace `frontend/vite.config.js`:
```js
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        ws: true,
      },
    },
  },
})
```

**Step 3: Configure Tailwind + DaisyUI**

Replace `frontend/src/style.css`:
```css
@import "tailwindcss";
@plugin "daisyui";
```

**Step 4: Create ChatMessage.vue**

Create `frontend/src/components/ChatMessage.vue`:
```vue
<script setup>
import { computed } from 'vue'
import MarkdownIt from 'markdown-it'

const md = new MarkdownIt()

const props = defineProps({
  role: { type: String, required: true },
  content: { type: String, required: true },
})

const rendered = computed(() => md.render(props.content))
const isUser = computed(() => props.role === 'user')
</script>

<template>
  <div class="chat" :class="isUser ? 'chat-end' : 'chat-start'">
    <div class="chat-image avatar placeholder">
      <div class="bg-neutral text-neutral-content w-10 rounded-full">
        <span>{{ isUser ? 'U' : 'AI' }}</span>
      </div>
    </div>
    <div
      class="chat-bubble"
      :class="isUser ? 'chat-bubble-primary' : 'chat-bubble-secondary'"
      v-html="isUser ? content : rendered"
    />
  </div>
</template>
```

**Step 5: Create ChatInput.vue**

Create `frontend/src/components/ChatInput.vue`:
```vue
<script setup>
import { ref } from 'vue'

const emit = defineEmits(['send'])
const props = defineProps({
  disabled: { type: Boolean, default: false },
})

const message = ref('')

function send() {
  const text = message.value.trim()
  if (!text || props.disabled) return
  emit('send', text)
  message.value = ''
}
</script>

<template>
  <form @submit.prevent="send" class="flex gap-2 p-4 bg-base-200">
    <input
      v-model="message"
      type="text"
      placeholder="Scrivi un messaggio..."
      class="input input-bordered flex-1"
      :disabled="disabled"
    />
    <button type="submit" class="btn btn-primary" :disabled="disabled || !message.trim()">
      Invia
    </button>
  </form>
</template>
```

**Step 6: Create ChatWindow.vue**

Create `frontend/src/components/ChatWindow.vue`:
```vue
<script setup>
import { ref, nextTick, watch } from 'vue'
import ChatMessage from './ChatMessage.vue'

const props = defineProps({
  messages: { type: Array, required: true },
})

const container = ref(null)

watch(
  () => props.messages.length,
  async () => {
    await nextTick()
    if (container.value) {
      container.value.scrollTop = container.value.scrollHeight
    }
  },
)
</script>

<template>
  <div ref="container" class="flex-1 overflow-y-auto p-4 space-y-2">
    <ChatMessage
      v-for="(msg, i) in messages"
      :key="i"
      :role="msg.role"
      :content="msg.content"
    />
    <div v-if="messages.length === 0" class="flex items-center justify-center h-full text-base-content/50">
      <p>Inizia una conversazione!</p>
    </div>
  </div>
</template>
```

**Step 7: Create useChat composable**

Create `frontend/src/composables/useChat.js`:
```js
import { ref } from 'vue'

export function useChat() {
  const messages = ref([])
  const isLoading = ref(false)
  let ws = null

  function connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/api/chat/ws`

    ws = new WebSocket(wsUrl)

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data)

      if (data.type === 'message' || data.type === 'stream') {
        // Replace loading message with response
        const lastMsg = messages.value[messages.value.length - 1]
        if (lastMsg && lastMsg.role === 'assistant' && lastMsg.loading) {
          lastMsg.content = data.content
          lastMsg.loading = false
        } else {
          messages.value.push({ role: 'assistant', content: data.content })
        }
        isLoading.value = false
      }

      if (data.type === 'error') {
        messages.value.push({ role: 'assistant', content: `Errore: ${data.content}` })
        isLoading.value = false
      }
    }

    ws.onclose = () => {
      setTimeout(connect, 3000) // Reconnect after 3s
    }
  }

  function send(text) {
    if (!ws || ws.readyState !== WebSocket.OPEN) return

    messages.value.push({ role: 'user', content: text })
    messages.value.push({ role: 'assistant', content: '...', loading: true })
    isLoading.value = true

    ws.send(JSON.stringify({ type: 'message', content: text }))
  }

  function disconnect() {
    if (ws) ws.close()
  }

  return { messages, isLoading, connect, send, disconnect }
}
```

**Step 8: Update App.vue**

Replace `frontend/src/App.vue`:
```vue
<script setup>
import { onMounted, onUnmounted } from 'vue'
import ChatWindow from './components/ChatWindow.vue'
import ChatInput from './components/ChatInput.vue'
import { useChat } from './composables/useChat.js'

const { messages, isLoading, connect, send, disconnect } = useChat()

onMounted(connect)
onUnmounted(disconnect)
</script>

<template>
  <div class="flex flex-col h-screen bg-base-100" data-theme="dark">
    <div class="navbar bg-base-300 shadow-lg">
      <div class="flex-1">
        <span class="text-xl font-bold px-4">Agent Assistant</span>
      </div>
    </div>

    <ChatWindow :messages="messages" />
    <ChatInput :disabled="isLoading" @send="send" />
  </div>
</template>
```

**Step 9: Clean up default files**

Delete the following files that came with the Vite template:
- `frontend/src/components/HelloWorld.vue`
- `frontend/src/assets/vue.svg`
- `public/vite.svg` (if exists)

Update `frontend/index.html` to change the title to "Agent Assistant".

**Step 10: Verify frontend builds**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent/frontend
npm run build
```
Expected: builds without errors

**Step 11: Commit**

```bash
git add -A
git commit -m "feat: Vue 3 chat frontend with DaisyUI and WebSocket"
```

---

### Task 8: MCP Server Interface

**Owner:** go-backend

**Depends on:** Tasks 2, 3, 4

**Files:**
- Create: `internal/mcp/mcp.go`
- Create: `cmd/mcp/main.go`

**Step 1: Install MCP dependency**

Run:
```bash
cd /home/ale/Projects/alessandrolattao/agent
go get github.com/mark3labs/mcp-go
```

**Step 2: Write mcp.go**

Create `internal/mcp/mcp.go`:
```go
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/alessandrolattao/agent/internal/tools"
)

func NewServer(toolEngine *tools.Engine) *mcpserver.MCPServer {
	s := mcpserver.NewMCPServer(
		"Agent MCP Server",
		"1.0.0",
		mcpserver.WithToolCapabilities(true),
	)

	// Login tool
	loginTool := mcplib.NewTool("login",
		mcplib.WithDescription("Authenticate a user with username and password. Returns a JWT token."),
		mcplib.WithString("username",
			mcplib.Required(),
			mcplib.Description("The username"),
		),
		mcplib.WithString("password",
			mcplib.Required(),
			mcplib.Description("The password"),
		),
	)
	s.AddTool(loginTool, func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		username, _ := req.RequireString("username")
		password, _ := req.RequireString("password")

		result, err := toolEngine.Login(username, password)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(result)
		return mcplib.NewToolResultText(string(data)), nil
	})

	// Search products tool
	searchTool := mcplib.NewTool("search_products",
		mcplib.WithDescription("Search products by name or category. Requires a valid JWT token."),
		mcplib.WithString("token",
			mcplib.Required(),
			mcplib.Description("JWT authentication token"),
		),
		mcplib.WithString("query",
			mcplib.Description("Search by product name"),
		),
		mcplib.WithString("category",
			mcplib.Description("Filter by category: electronics, home, clothing, sports, books"),
		),
	)
	s.AddTool(searchTool, func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		token, _ := req.RequireString("token")
		query := req.GetArguments()["query"]
		category := req.GetArguments()["category"]

		queryStr, _ := query.(string)
		categoryStr, _ := category.(string)

		products, err := toolEngine.SearchProducts(token, queryStr, categoryStr)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(products)
		return mcplib.NewToolResultText(string(data)), nil
	})

	// Book product tool
	bookTool := mcplib.NewTool("book_product",
		mcplib.WithDescription("Book a product to show interest. Requires a valid JWT token."),
		mcplib.WithString("token",
			mcplib.Required(),
			mcplib.Description("JWT authentication token"),
		),
		mcplib.WithNumber("product_id",
			mcplib.Required(),
			mcplib.Description("The product ID to book"),
		),
		mcplib.WithString("note",
			mcplib.Description("Optional note about why you're interested"),
		),
	)
	s.AddTool(bookTool, func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		token, _ := req.RequireString("token")
		productID, _ := req.RequireFloat("product_id")
		note := req.GetArguments()["note"]
		noteStr, _ := note.(string)

		booking, err := toolEngine.BookProduct(token, int(productID), noteStr)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(booking)
		return mcplib.NewToolResultText(string(data)), nil
	})

	return s
}
```

**Step 3: Write MCP entrypoint**

Create `cmd/mcp/main.go`:
```go
package main

import (
	"fmt"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
	agentmcp "github.com/alessandrolattao/agent/internal/mcp"
	"github.com/alessandrolattao/agent/internal/tools"
)

func main() {
	dbPath := envOr("DB_PATH", "data/agent.db")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production")

	database, err := db.New(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "database error: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	a := auth.New(jwtSecret)
	toolEngine := tools.New(database, a)
	srv := agentmcp.NewServer(toolEngine)

	if err := mcpserver.ServeStdio(srv); err != nil {
		fmt.Fprintf(os.Stderr, "mcp server error: %v\n", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

**Step 4: Build and verify**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go mod tidy && go build ./cmd/mcp`
Expected: builds without errors

**Step 5: Update Makefile**

Add to Makefile:
```makefile
mcp:
	go build -o bin/mcp ./cmd/mcp
```

**Step 6: Commit**

```bash
git add -A
git commit -m "feat: MCP server interface for external clients (stdio)"
```

---

### Task 9: Integration and Final Wiring

**Owner:** go-backend

**Depends on:** All previous tasks

**Step 1: Add static file serving for Vue build**

Add to `internal/api/api.go` in `SetupRoutes()`:
```go
// Serve Vue frontend static files
fs := http.FileServer(http.Dir("frontend/dist"))
mux.Handle("/", fs)
```

**Step 2: Update Makefile with all targets**

Final `Makefile`:
```makefile
.PHONY: build server seed frontend dev clean test mcp

build:
	go build -o bin/server ./cmd/server

mcp:
	go build -o bin/mcp ./cmd/mcp

server: build
	./bin/server

seed:
	go run ./cmd/seed

frontend:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

dev:
	$(MAKE) -j2 server frontend

clean:
	rm -rf bin/ data/agent.db

test:
	go test ./... -v
```

**Step 3: Run full test suite**

Run: `cd /home/ale/Projects/alessandrolattao/agent && go test ./... -v`
Expected: all tests PASS

**Step 4: Full integration test**

1. Seed: `make seed`
2. Start Ollama: `ollama run llama3.1:8b` (in separate terminal)
3. Start server: `make server`
4. Start frontend: `make frontend`
5. Open browser at `http://localhost:5173`
6. Test conversation flow:
   - "Ciao, vorrei fare il login"
   - Provide credentials: test / test
   - "Cerca prodotti elettronici"
   - "Prenota il MacBook Pro"

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: integration wiring, static file serving, final Makefile"
```

---

## Summary

| Task | Owner | Parallel? | Description |
|------|-------|-----------|-------------|
| 1 | go-backend | - | Project scaffolding |
| 2 | go-backend | - | SQLite database layer + tests |
| 3 | go-backend | - | JWT auth module + tests |
| 4 | go-backend | - | Tool engine (login, search, book) + tests |
| 5 | go-backend | - | Ollama agent loop + session |
| 6 | go-backend | - | WebSocket API + main.go |
| 7 | vue-frontend | YES (parallel with 3-6) | Vue 3 chat UI + DaisyUI |
| 8 | go-backend | - | MCP server interface |
| 9 | go-backend | after all | Integration + Makefile |
