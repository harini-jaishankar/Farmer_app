package db

import (
	"log"
)

func Migrate() {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT,
		email TEXT UNIQUE,
		password TEXT
	);

	CREATE TABLE IF NOT EXISTS farmers (
		id SERIAL PRIMARY KEY,
		user_id INT REFERENCES users(id),
		company_name TEXT
	);

	CREATE TABLE IF NOT EXISTS groups (
		id SERIAL PRIMARY KEY,
		name TEXT
	);

	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name TEXT,
		price NUMERIC,
		farmer_id INT REFERENCES farmers(id)
	);

	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		product_id INT REFERENCES products(id),
		quantity INT,
		total NUMERIC
	);

	CREATE TABLE IF NOT EXISTS payments (
		id SERIAL PRIMARY KEY,
		order_id INT REFERENCES orders(id),
		status TEXT
	);

	CREATE TABLE IF NOT EXISTS shipments (
		id SERIAL PRIMARY KEY,
		order_id INT REFERENCES orders(id),
		status TEXT
	);
	`

	_, err := DB.Exec(schema)
	if err != nil {
		log.Fatalf("❌ Migration failed: %v", err)
	}

	log.Println("✅ Database migration completed!")
}
