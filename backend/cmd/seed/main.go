// Package main is the entry point for the database seed tool.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	_ = os.Remove("data/agent.db")

	database, err := sql.Open("sqlite3", "data/agent.db?_foreign_keys=on")
	if err != nil {
		return fmt.Errorf("opening db: %w", err)
	}
	defer func() { _ = database.Close() }()

	schema, err := os.ReadFile("data/schema.sql")
	if err != nil {
		return fmt.Errorf("reading schema: %w", err)
	}

	ctx := context.Background()

	if _, err := database.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("creating schema: %w", err)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("test"), bcrypt.DefaultCost)
	if _, err := database.ExecContext(ctx,
		"INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test", string(hash), "Test User"); err != nil {
		return fmt.Errorf("inserting user: %w", err)
	}

	hash2, _ := bcrypt.GenerateFromPassword([]byte("test2"), bcrypt.DefaultCost)
	if _, err := database.ExecContext(ctx,
		"INSERT INTO users (username, password_hash, full_name) VALUES (?, ?, ?)",
		"test2", string(hash2), "Test User 2"); err != nil {
		return fmt.Errorf("inserting user: %w", err)
	}

	products := seedProducts()

	for _, p := range products {
		if _, err := database.ExecContext(ctx,
			"INSERT INTO products (name, description, category, price, stock) VALUES (?, ?, ?, ?, ?)",
			p.name, p.desc, p.category, p.price, p.stock); err != nil {
			return fmt.Errorf("inserting product %s: %w", p.name, err)
		}
	}

	fmt.Println("Database seeded successfully: data/agent.db")
	fmt.Printf("  - 2 users (test/test, test2/test2)\n")
	fmt.Printf("  - %d products\n", len(products))
	return nil
}

type seedProduct struct {
	name, desc, category string
	price                float64
	stock                int
}

func seedProducts() []seedProduct {
	return []seedProduct{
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
}
