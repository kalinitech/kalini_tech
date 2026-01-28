#!/bin/bash

# Quick start script for Portfolio API Service

set -e

echo "🚀 Portfolio API Service - Quick Start"
echo "======================================"
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${YELLOW}❌ Go is not installed. Please install Go 1.21+${NC}"
    exit 1
fi

echo -e "${BLUE}✓ Go version:${NC} $(go version)"
echo ""

# Check if Docker is installed
if command -v docker &> /dev/null; then
    echo -e "${BLUE}✓ Docker installed${NC}"
    USE_DOCKER=true
else
    echo -e "${YELLOW}⚠ Docker not found. Will setup local environment${NC}"
    USE_DOCKER=false
fi

echo ""
echo -e "${BLUE}1. Loading environment variables...${NC}"
if [ -f .env ]; then
    export $(cat .env | grep -v '#' | xargs)
    echo -e "${GREEN}✓ Environment loaded${NC}"
else
    echo -e "${YELLOW}⚠ .env file not found. Creating from example...${NC}"
    cp .env.example .env
    echo -e "${GREEN}✓ .env created${NC}"
fi

echo ""
echo -e "${BLUE}2. Downloading dependencies...${NC}"
go mod download
go mod tidy
echo -e "${GREEN}✓ Dependencies downloaded${NC}"

echo ""

if [ "$USE_DOCKER" = true ]; then
    echo -e "${BLUE}3. Starting services with Docker Compose...${NC}"
    docker-compose down 2>/dev/null || true
    docker-compose up -d
    
    echo ""
    echo -e "${BLUE}Waiting for services to start...${NC}"
    sleep 5
    
    echo -e "${GREEN}✓ Services started${NC}"
    echo ""
    echo -e "${BLUE}Services running:${NC}"
    docker-compose ps
    
    echo ""
    echo -e "${GREEN}✓ API is running at http://localhost:8080${NC}"
    echo -e "${GREEN}✓ PostgreSQL at localhost:5432${NC}"
    echo -e "${GREEN}✓ Redis at localhost:6379${NC}"
else
    echo -e "${YELLOW}To use Docker Compose, install Docker: https://docs.docker.com/get-docker/${NC}"
    echo ""
    echo -e "${BLUE}Manual setup instructions:${NC}"
    echo "1. Start PostgreSQL: createdb portfolio_db"
    echo "2. Run migrations: psql -U portfolio_user -d portfolio_db -f migrations/001_create_portfolios_table.sql"
    echo "3. Start Redis: redis-server"
    echo "4. Run the app: go run cmd/server/main.go"
fi

echo ""
echo -e "${BLUE}3. Testing the API...${NC}"
sleep 2

if curl -s http://localhost:8080/health | grep -q "ok"; then
    echo -e "${GREEN}✓ API health check passed${NC}"
else
    echo -e "${YELLOW}⚠ Health check failed. API may still be starting...${NC}"
fi

echo ""
echo "======================================"
echo -e "${GREEN}🎉 Setup complete!${NC}"
echo ""
echo -e "${BLUE}Next steps:${NC}"
echo "1. View API docs: cat API_DOCUMENTATION.md"
echo "2. Create a portfolio:"
echo ""
echo '   curl -X POST http://localhost:8080/api/v1/portfolios \'
echo '     -H "Content-Type: application/json" \'
echo '     -d '"'"'{
echo '       "title": "My Go Backend",
echo '       "description": "Professional REST API",
echo '       "project_url": "https://github.com/user/repo",
echo '       "tags": ["go", "api", "backend"]
echo '     }'"'"
echo ""
echo "3. Run tests: go test -v ./..."
echo "4. View coverage: go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out"
echo ""
echo -e "${BLUE}Learn more:${NC}"
echo "• Read README.md for full documentation"
echo "• Check Makefile for common commands"
echo "• View .github/workflows/ci.yml for CI/CD setup"
echo ""
