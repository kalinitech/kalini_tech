package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// Database wraps the sql.DB connection
type Database struct {
	conn *sql.DB
}

// New creates a new database connection
func New(dsn string) (*Database, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return &Database{conn: db}, nil
}

// GetConnection returns the underlying database connection
func (d *Database) GetConnection() *sql.DB {
	return d.conn
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.conn.Close()
}

// Ping checks if the database is reachable
func (d *Database) Ping() error {
	return d.conn.Ping()
}
