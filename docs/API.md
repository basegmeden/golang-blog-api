# Blog API Documentation

## Base URL
```
http://localhost:8080
```

## Authentication
The API uses JWT tokens for authentication. Include the token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

## Endpoints

### 1. Authentication

#### Register User
```http
POST /api/auth/register
Content-Type: application/json

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "user",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  },
  "expires_at": "2024-01-02T00:00:00Z"
}
```

#### Login User
```http
POST /api/auth/login
Content-Type: application/json

{
  "username": "john_doe",
  "password": "password123"
}
```

**Response:** Same as register response

### 2. Users

#### List Users
```http
GET /api/users?limit=10&offset=0
```

**Response:**
```json
{
  "users": [
    {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "user",
      "is_active": true,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "limit": 10,
  "offset": 0
}
```

#### Get User by ID
```http
GET /api/users/1
```

#### Create User
```http
POST /api/users
Content-Type: application/json

{
  "username": "jane_doe",
  "email": "jane@example.com",
  "password": "password123",
  "first_name": "Jane",
  "last_name": "Doe"
}
```

#### Update User
```http
PUT /api/users/1
Content-Type: application/json

{
  "first_name": "Johnny",
  "last_name": "Smith"
}
```

#### Delete User
```http
DELETE /api/users/1
```

### 3. Blogs

#### List Blogs
```http
GET /api/blogs?limit=10&offset=0&status=published
```

**Response:**
```json
{
  "blogs": [
    {
      "id": 1,
      "title": "Getting Started with Go",
      "content": "Go is a programming language...",
      "slug": "getting-started-with-go",
      "excerpt": "Learn the basics of Go programming...",
      "author_id": 1,
      "author": {
        "id": 1,
        "username": "john_doe",
        "first_name": "John",
        "last_name": "Doe"
      },
      "status": "published",
      "tags": ["go", "programming", "tutorial"],
      "view_count": 150,
      "published_at": "2024-01-01T00:00:00Z",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "limit": 10,
  "offset": 0,
  "status": "published"
}
```

#### Get Blog by ID
```http
GET /api/blogs/1
```

#### Get Blog by Slug
```http
GET /api/blogs/slug/getting-started-with-go
```

#### Search Blogs
```http
GET /api/blogs/search?q=go programming&limit=10&offset=0
```

#### Get Blogs by Author
```http
GET /api/blogs/author/1?limit=10&offset=0
```

#### Create Blog (Requires Authentication)
```http
POST /api/blogs
Authorization: Bearer <your-jwt-token>
Content-Type: application/json

{
  "title": "Advanced Go Patterns",
  "content": "In this article, we'll explore...",
  "excerpt": "Discover advanced patterns in Go...",
  "tags": ["go", "patterns", "advanced"],
  "status": "draft"
}
```

#### Update Blog (Requires Authentication)
```http
PUT /api/blogs/1
Authorization: Bearer <your-jwt-token>
Content-Type: application/json

{
  "title": "Advanced Go Patterns and Best Practices",
  "status": "published"
}
```

#### Delete Blog (Requires Authentication)
```http
DELETE /api/blogs/1
Authorization: Bearer <your-jwt-token>
```

### 4. Protected Routes

#### Get User Profile
```http
GET /api/protected/profile
Authorization: Bearer <your-jwt-token>
```

**Response:**
```json
{
  "user_id": 1,
  "username": "john_doe",
  "role": "user"
}
```

## Error Responses

All endpoints return errors in the following format:

```json
{
  "error": "Error message description"
}
```

### Common HTTP Status Codes

- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `500` - Internal Server Error

## Pagination

List endpoints support pagination with `limit` and `offset` query parameters:

- `limit`: Number of items per page (default: 10, max: 100)
- `offset`: Number of items to skip (default: 0)

## Filtering

Blog endpoints support filtering by status:
- `draft` - Draft blogs
- `published` - Published blogs
- `archived` - Archived blogs

## Search

Blog search supports full-text search across title and content fields.

## Rate Limiting

Currently, no rate limiting is implemented. Consider implementing rate limiting for production use.

## CORS

CORS is enabled for all origins. Configure as needed for production.
