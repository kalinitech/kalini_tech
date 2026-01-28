package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

// This file demonstrates how to set up the database schema
// Run this once to initialize the database

func main() {
	// Database connection string
	connStr := "host=localhost port=5432 user=portfolio_user password=portfolio_password dbname=portfolio_db sslmode=disable"

	// Open database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("✓ Connected to database successfully")

	// Create portfolios table
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS portfolios (
			id UUID PRIMARY KEY,
			title VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			project_url VARCHAR(500) NOT NULL,
			github_url VARCHAR(500),
			tags JSONB NOT NULL,
			image_url VARCHAR(500),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_portfolios_created_at ON portfolios(created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_portfolios_title ON portfolios(title);

		CREATE OR REPLACE FUNCTION update_updated_at_column()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ language 'plpgsql';

		DROP TRIGGER IF EXISTS update_portfolios_updated_at ON portfolios;
		CREATE TRIGGER update_portfolios_updated_at BEFORE UPDATE ON portfolios
			FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	fmt.Println("✓ Database schema initialized successfully")
	fmt.Println("\nDatabase is ready for use!")
	fmt.Println("Start the server with: go run cmd/server/main.go")
}
