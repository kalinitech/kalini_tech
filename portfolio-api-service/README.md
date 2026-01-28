# Portfolio API Service

A professional, scalable backend API service built with Go, demonstrating enterprise-grade software engineering practices.

## Overview

**Portfolio API Service** is a comprehensive REST API backend built with Go that manages user portfolio projects. It showcases:

- ✅ Clean Architecture & SOLID Principles
- ✅ RESTful API Design
- ✅ PostgreSQL Database Integration
- ✅ Redis Caching Layer
- ✅ Comprehensive Test Coverage
- ✅ Docker & Docker Compose Support
- ✅ CI/CD Pipeline (GitHub Actions)
- ✅ Professional Project Structure
- ✅ Goroutines & Concurrency (Go's strengths)
- ✅ Error Handling & Logging

## Architecture

```
portfolio-api-service/
├── cmd/server/              # Application entry point
├── internal/
│   ├── config/             # Configuration management
│   ├── handlers/           # HTTP request handlers
│   ├── models/             # Data models & structs
│   ├── repository/         # Data access layer
│   └── service/            # Business logic layer
├── pkg/
│   ├── cache/              # Redis caching
│   ├── database/           # Database connection
│   ├── logger/             # Logging utilities
│   └── middleware/         # HTTP middleware
├── migrations/             # Database migrations
├── tests/
│   ├── unit/               # Unit tests
│   └── integration/        # Integration tests
├── .github/workflows/      # CI/CD pipelines
└── docker/                 # Docker configuration
```

## Features

### Core Features
- **Portfolio Management**: Create, read, update, delete portfolio projects
- **Pagination**: Efficient data pagination for large datasets
- **Caching**: Redis integration for performance optimization
- **Error Handling**: Comprehensive error handling and validation
- **Logging**: Structured logging with multiple log levels

### Technical Features
- **Database**: PostgreSQL with proper schema and migrations
- **API Framework**: Gin Web Framework for high performance
- **Concurrency**: Go goroutines and channels for async operations
- **Testing**: Unit and integration test examples
- **Docker**: Full containerization with Docker Compose
- **CI/CD**: GitHub Actions for automated testing and builds

## Requirements

- **Go 1.21+**
- **PostgreSQL 12+**
- **Redis 6+**
- **Docker & Docker Compose** (optional)

## Installation

### Local Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/andikajared/portfolio-api-service.git
   cd portfolio-api-service
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Setup environment**
   ```bash
   cp .env.example .env
   ```

4. **Create database**
   ```bash
   createdb portfolio_db -U portfolio_user
   psql -U portfolio_user -d portfolio_db -f migrations/001_create_portfolios_table.sql
   ```

5. **Start Redis**
   ```bash
   redis-server
   ```

6. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

### Docker Setup

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up -d
   ```

   This will start:
   - PostgreSQL database
   - Redis cache
   - Go API service

2. **Check service health**
   ```bash
   curl http://localhost:8080/health
   ```

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Health Check
```
GET /health
```

### Portfolio Management

#### Create Portfolio
```bash
POST /api/v1/portfolios
Content-Type: application/json

{
  "title": "My Awesome Project",
  "description": "A full-stack application built with Go and React",
  "project_url": "https://example.com/project",
  "github_url": "https://github.com/user/project",
  "tags": ["go", "api", "rest", "postgresql"],
  "image_url": "https://example.com/image.png"
}
```

#### Get All Portfolios
```bash
GET /api/v1/portfolios?page=1&page_size=10
```

#### Get Portfolio by ID
```bash
GET /api/v1/portfolios/{id}
```

#### Update Portfolio
```bash
PUT /api/v1/portfolios/{id}
Content-Type: application/json

{
  "title": "Updated Title",
  "description": "Updated description"
}
```

#### Delete Portfolio
```bash
DELETE /api/v1/portfolios/{id}
```

## Testing

### Run all tests
```bash
go test -v ./...
```

### Run tests with coverage
```bash
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Run specific test
```bash
go test -v -run TestCreatePortfolio ./tests/unit/...
```

## Development

### Code formatting
```bash
go fmt ./...
```

### Code analysis
```bash
go vet ./...
```

### Build binary
```bash
go build -o bin/portfolio-api cmd/server/main.go
```

### Using Make
```bash
make help              # Show available commands
make build             # Build the application
make run               # Run the application
make test              # Run tests
make test-coverage     # Generate coverage report
make docker-build      # Build Docker image
make docker-up         # Start Docker containers
make clean             # Clean build artifacts
```

## Environment Variables

```env
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=portfolio_user
DB_PASSWORD=portfolio_password
DB_NAME=portfolio_db
DB_SSL_MODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_DB=0

# JWT (for future auth implementation)
JWT_SECRET=your-secret-key
JWT_EXPIRY=24h

# API
API_VERSION=v1
API_TIMEOUT=30s

# Logging
LOG_LEVEL=debug
LOG_FORMAT=json
```

## Performance Features

1. **Database Optimization**
   - Indexed columns for faster queries
   - Connection pooling
   - Prepared statements

2. **Caching Strategy**
   - Redis for cache layer
   - Automatic cache invalidation on updates

3. **Goroutines**
   - Efficient concurrent request handling
   - Non-blocking I/O operations

4. **Response Optimization**
   - Pagination support
   - Selective field queries
   - Gzip compression ready

## Security Best Practices

- Input validation on all endpoints
- SQL injection prevention via parameterized queries
- CORS middleware for cross-origin requests
- Error handling without exposing sensitive info
- Environment-based configuration

## CI/CD Pipeline

The project includes GitHub Actions workflow that:
- Runs tests on every push and PR
- Performs code formatting checks
- Runs static analysis with `go vet`
- Builds Docker images
- Generates code coverage reports

## Project Highlights for Job Applications

✨ **What This Project Demonstrates:**

1. **Go Expertise**
   - Idiomatic Go code patterns
   - Goroutines and concurrency
   - Interface-based design
   - Error handling best practices

2. **Backend Architecture**
   - Clean architecture with separation of concerns
   - Repository pattern for data access
   - Service layer for business logic
   - Dependency injection

3. **Database Skills**
   - PostgreSQL schema design
   - Database migrations
   - Query optimization
   - Transaction handling

4. **System Design**
   - Scalable microservice architecture
   - Caching strategies
   - API design principles
   - Load distribution planning

5. **DevOps & Deployment**
   - Docker containerization
   - Docker Compose orchestration
   - CI/CD pipeline configuration
   - Environment management

6. **Code Quality**
   - Comprehensive testing (unit & integration)
   - Code formatting and linting
   - Proper error handling
   - Logging and monitoring readiness

## Future Enhancements

- [ ] Authentication & Authorization (JWT)
- [ ] Advanced caching strategies
- [ ] GraphQL endpoint
- [ ] Websocket support for real-time updates
- [ ] Kubernetes deployment configuration
- [ ] API rate limiting
- [ ] Request/Response middleware logging
- [ ] Database connection pooling optimization

## Contributing

This is a portfolio project. For improvements or suggestions, feel free to fork and submit pull requests.

## License

This project is open source and available under the MIT License.

## Contact

**Jared Andika**
- Email: andikajared0@gmail.com
- GitHub: github.com/andikajared
- LinkedIn: Your LinkedIn Profile

---

**Built with ❤️ using Go**

Demonstrating professional backend engineering practices and best practices for scalable API development.
