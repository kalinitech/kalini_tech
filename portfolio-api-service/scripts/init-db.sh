#!/bin/bash

# Database initialization script
set -e

echo "Initializing database..."

DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-portfolio_user}
DB_NAME=${DB_NAME:-portfolio_db}

# Wait for PostgreSQL to be ready
until PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -U "$DB_USER" -d "postgres" -c "\q"; do
  echo 'Waiting for postgres...'
  sleep 1
done

echo 'PostgreSQL is ready!'

# Create database if it doesn't exist
PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -U "$DB_USER" -d "postgres" -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || true

# Run migrations
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" < migrations/001_create_portfolios_table.sql

echo "Database initialization complete!"
