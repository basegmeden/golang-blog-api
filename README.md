# Golang Blog API

A modern, scalable blog API built with Go, featuring clean architecture, JWT authentication, and PostgreSQL database integration.

## 🚀 Features

- **Clean Architecture**: Modular monolith with clear separation of concerns
- **JWT Authentication**: Secure token-based authentication system
- **PostgreSQL Database**: Robust data storage with Bun ORM
- **RESTful API**: Comprehensive CRUD operations for users and blogs
- **Middleware Support**: CORS, logging, recovery, and authentication middleware
- **Input Validation**: Request validation and error handling
- **Search Functionality**: Full-text search for blog posts
- **Role-based Access Control**: User roles and permissions

## 🏗️ Architecture

```
golang-blog-api/
├── cmd/api/                 # Application entry point
├── configs/                 # Configuration management
├── internal/                # Internal application logic
│   ├── auth/               # Authentication module
│   ├── user/               # User management module
│   ├── blog/               # Blog management module
│   └── common/             # Shared models and interfaces
├── pkg/                    # Reusable packages
│   ├── database/           # Database connection and migrations
│   ├── middleware/         # HTTP middleware
│   └── utils/              # Utility functions
├── migrations/             # Database migration files
└── docs/                   # API documentation
```

## 🛠️ Tech Stack

- **Framework**: Fiber (Fast HTTP framework)
- **Database**: PostgreSQL
- **ORM**: Bun (Fast PostgreSQL client)
- **Authentication**: JWT
- **Password Hashing**: bcrypt
- **Configuration**: Environment variables

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Make (optional, for build commands)

## 🚀 Quick Start

### 1. Clone the repository

```bash
git clone <repository-url>
cd golang-blog-api
```

### 2. Set up PostgreSQL

Create a database and user:

```sql
CREATE DATABASE memin_db;
CREATE USER memin WITH PASSWORD '1422';
GRANT ALL PRIVILEGES ON DATABASE memin_db TO memin;
```

### 3. Configure environment

Copy the configuration file and update it:

```bash
cp config.env .env
# Edit .env with your database credentials
```

### 4. Install dependencies

```bash
go mod download
```

### 5. Run the application

```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

## 📚 API Endpoints

### Authentication

- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login

### Users

- `GET /api/users` - List users (with pagination)
- `GET /api/users/:id` - Get user by ID
- `POST /api/users` - Create user
- `PUT /api/users/:id` - Update user
- `DELETE /api/users/:id` - Delete user

### Blogs

- `GET /api/blogs` - List blogs (with pagination and status filter)
- `GET /api/blogs/:id` - Get blog by ID
- `GET /api/blogs/slug/:slug` - Get blog by slug
- `GET /api/blogs/search?q=query` - Search blogs
- `GET /api/blogs/author/:authorID` - Get blogs by author
- `POST /api/blogs` - Create blog (requires authentication)
- `PUT /api/blogs/:id` - Update blog (requires authentication)
- `DELETE /api/blogs/:id` - Delete blog (requires authentication)

### Protected Routes

- `GET /api/protected/profile` - Get user profile (requires authentication)

## 🔐 Authentication

The API uses JWT tokens for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## 📊 Database Schema

### Users Table
- `id` - Primary key
- `username` - Unique username
- `email` - Unique email
- `password` - Hashed password
- `first_name` - First name
- `last_name` - Last name
- `role` - User role (user, admin)
- `is_active` - Account status
- `created_at` - Creation timestamp
- `updated_at` - Last update timestamp

### Blogs Table
- `id` - Primary key
- `title` - Blog title
- `content` - Blog content
- `slug` - URL-friendly slug
- `excerpt` - Blog excerpt
- `author_id` - Foreign key to users table
- `status` - Blog status (draft, published, archived)
- `tags` - Array of tags
- `view_count` - View counter
- `published_at` - Publication timestamp
- `created_at` - Creation timestamp
- `updated_at` - Last update timestamp

## 🧪 Testing

Run the tests:

```bash
go test ./...
```

## 📦 Building

Build the application:

```bash
go build -o bin/api cmd/api/main.go
```

## 🚀 Deployment

### Docker (Optional)

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o main cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
CMD ["./main"]
```

### Environment Variables

- `DB_HOST` - Database host (default: localhost)
- `DB_PORT` - Database port (default: 5432)
- `DB_USER` - Database user (default: memin)
- `DB_PASSWORD` - Database password (default: 1422)
- `DB_NAME` - Database name (default: memin_db)
- `JWT_SECRET` - JWT secret key
- `SERVER_PORT` - Server port (default: 8080)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For support and questions, please open an issue in the repository.
