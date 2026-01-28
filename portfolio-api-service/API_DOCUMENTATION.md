# API Documentation

## Portfolio API Service - REST API Documentation

### Base URL
```
https://api.example.com/api/v1
```

### Authentication
Future implementation will use JWT tokens. Currently, all endpoints are publicly accessible.

### Response Format

All responses follow a consistent format:

```json
{
  "success": true,
  "message": "Operation successful",
  "data": {},
  "error": null
}
```

### Status Codes

- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request parameters
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

---

## Endpoints

### 1. Health Check

Check if the service is running.

**Request:**
```http
GET /health
```

**Response (200):**
```json
{
  "success": true,
  "message": "Service is healthy",
  "data": {
    "status": "ok"
  }
}
```

---

### 2. Create Portfolio

Create a new portfolio project entry.

**Request:**
```http
POST /portfolios
Content-Type: application/json

{
  "title": "My Awesome Backend API",
  "description": "A scalable REST API built with Go, featuring PostgreSQL, Redis caching, and microservices architecture",
  "project_url": "https://github.com/andikajared/portfolio-api-service",
  "github_url": "https://github.com/andikajared/portfolio-api-service",
  "tags": ["Go", "REST API", "PostgreSQL", "Redis", "Docker", "Microservices"],
  "image_url": "https://example.com/project-image.png"
}
```

**Request Validation:**
- `title` (required): 1-255 characters
- `description` (required): 1-2000 characters
- `project_url` (required): Valid URL
- `github_url` (optional): Valid URL
- `tags` (required): At least one tag
- `image_url` (optional): Valid URL

**Response (201):**
```json
{
  "success": true,
  "message": "Portfolio created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "My Awesome Backend API",
    "description": "A scalable REST API...",
    "project_url": "https://github.com/...",
    "github_url": "https://github.com/...",
    "tags": ["Go", "REST API", "PostgreSQL", "Redis"],
    "image_url": "https://example.com/project-image.png",
    "created_at": "2024-01-28T10:30:00Z",
    "updated_at": "2024-01-28T10:30:00Z"
  }
}
```

---

### 3. Get All Portfolios

Retrieve all portfolio projects with pagination.

**Request:**
```http
GET /portfolios?page=1&page_size=10
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 10, max: 100)

**Response (200):**
```json
{
  "success": true,
  "message": "Portfolios retrieved successfully",
  "data": {
    "total": 15,
    "page": 1,
    "page_size": 10,
    "items": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "title": "My Awesome Backend API",
        "description": "A scalable REST API...",
        "project_url": "https://github.com/...",
        "github_url": "https://github.com/...",
        "tags": ["Go", "REST API"],
        "image_url": "https://example.com/image.png",
        "created_at": "2024-01-28T10:30:00Z",
        "updated_at": "2024-01-28T10:30:00Z"
      }
    ]
  }
}
```

---

### 4. Get Portfolio by ID

Retrieve a specific portfolio project.

**Request:**
```http
GET /portfolios/{id}
```

**Path Parameters:**
- `id` (required): Portfolio UUID

**Response (200):**
```json
{
  "success": true,
  "message": "Portfolio retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "My Awesome Backend API",
    "description": "A scalable REST API...",
    "project_url": "https://github.com/...",
    "github_url": "https://github.com/...",
    "tags": ["Go", "REST API"],
    "image_url": "https://example.com/image.png",
    "created_at": "2024-01-28T10:30:00Z",
    "updated_at": "2024-01-28T10:30:00Z"
  }
}
```

**Response (404):**
```json
{
  "success": false,
  "message": "Portfolio not found",
  "error": "portfolio not found"
}
```

---

### 5. Update Portfolio

Update an existing portfolio project (partial update supported).

**Request:**
```http
PUT /portfolios/{id}
Content-Type: application/json

{
  "title": "Updated Title",
  "description": "Updated description"
}
```

**Path Parameters:**
- `id` (required): Portfolio UUID

**Request Body (all fields optional):**
- `title`: 1-255 characters
- `description`: 1-2000 characters
- `project_url`: Valid URL
- `github_url`: Valid URL
- `tags`: Array of strings
- `image_url`: Valid URL

**Response (200):**
```json
{
  "success": true,
  "message": "Portfolio updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Updated Title",
    "description": "Updated description",
    "project_url": "https://github.com/...",
    "github_url": "https://github.com/...",
    "tags": ["Go", "REST API"],
    "image_url": "https://example.com/image.png",
    "created_at": "2024-01-28T10:30:00Z",
    "updated_at": "2024-01-28T10:35:00Z"
  }
}
```

---

### 6. Delete Portfolio

Delete a portfolio project.

**Request:**
```http
DELETE /portfolios/{id}
```

**Path Parameters:**
- `id` (required): Portfolio UUID

**Response (200):**
```json
{
  "success": true,
  "message": "Portfolio deleted successfully"
}
```

**Response (404):**
```json
{
  "success": false,
  "message": "Portfolio not found",
  "error": "portfolio not found"
}
```

---

## Error Handling

### Common Error Responses

**Invalid Request (400):**
```json
{
  "success": false,
  "message": "Invalid request",
  "error": "field validation failed"
}
```

**Not Found (404):**
```json
{
  "success": false,
  "message": "Portfolio not found",
  "error": "portfolio not found"
}
```

**Server Error (500):**
```json
{
  "success": false,
  "message": "Failed to process request",
  "error": "internal server error"
}
```

---

## Pagination

Use pagination for large datasets:

```http
GET /portfolios?page=2&page_size=20
```

Response includes:
- `total`: Total number of items
- `page`: Current page number
- `page_size`: Items per page
- `items`: Array of portfolio objects

---

## Rate Limiting

(Future Implementation)

Rate limiting will be implemented using:
- 100 requests per minute per IP
- 429 Too Many Requests response

---

## Examples

### cURL Examples

**Create a portfolio:**
```bash
curl -X POST http://localhost:8080/api/v1/portfolios \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Backend API",
    "description": "Professional Go backend",
    "project_url": "https://example.com",
    "tags": ["go", "api"]
  }'
```

**Get all portfolios:**
```bash
curl http://localhost:8080/api/v1/portfolios?page=1&page_size=10
```

**Get specific portfolio:**
```bash
curl http://localhost:8080/api/v1/portfolios/550e8400-e29b-41d4-a716-446655440000
```

**Update portfolio:**
```bash
curl -X PUT http://localhost:8080/api/v1/portfolios/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated Title"}'
```

**Delete portfolio:**
```bash
curl -X DELETE http://localhost:8080/api/v1/portfolios/550e8400-e29b-41d4-a716-446655440000
```

### JavaScript/TypeScript Examples

```javascript
// Create portfolio
const response = await fetch('http://localhost:8080/api/v1/portfolios', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    title: 'My Backend API',
    description: 'Professional Go backend',
    project_url: 'https://example.com',
    tags: ['go', 'api']
  })
});

// Get all portfolios
const portfolios = await fetch('http://localhost:8080/api/v1/portfolios?page=1&page_size=10')
  .then(res => res.json());
```

---

## Versioning

Current API version: **v1**

Version changes will be made in the URL path:
- `/api/v1/portfolios`
- `/api/v2/portfolios` (future)

---

## Support

For issues or questions, contact: andikajared0@gmail.com
