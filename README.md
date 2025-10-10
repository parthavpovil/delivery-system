# Delivery System

A comprehensive delivery management system built with Go, featuring real-time order tracking, JWT authentication, and automated status progression. The system provides RESTful APIs for managing users, orders, and real-time status updates with email notifications.

## Table of Contents

- [Features](#features)
- [Architecture Overview](#architecture-overview)
- [Project Structure](#project-structure)
- [Setup Instructions](#setup-instructions)
- [Running the System](#running-the-system)
- [API Endpoints](#api-endpoints)
- [Testing](#testing)
- [Design Decisions](#design-decisions)
- [Technologies Used](#technologies-used)

## Features

- **User Management**: Registration and authentication with JWT tokens
- **Order Management**: Create, track, and cancel orders
- **Real-time Status Tracking**: Automatic order status progression with Redis caching
- **Role-based Access Control**: Customer and Admin roles with different permissions
- **Email Notifications**: Automated email updates for order status changes
- **Concurrent Processing**: Thread-safe order handling and status updates
- **Comprehensive Testing**: Unit, integration, and concurrency tests

## Architecture Overview

The system follows a clean architecture pattern with clear separation of concerns:

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Client   │───▶│   REST API      │───▶│   Business      │
│   (Postman,    │    │   (Gin Router)  │    │   Logic         │
│    Frontend)    │    │                 │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Middleware    │    │   Controllers   │    │   Services      │
│   - Auth        │    │   - User        │    │   - Email       │
│   - Roles       │    │   - Order       │    │   - Tracking    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   Data Layer    │    │   Cache Layer   │
                       │   (PostgreSQL)  │    │   (Redis)       │
                       └─────────────────┘    └─────────────────┘
```

### Key Components

1. **API Layer**: RESTful endpoints using Gin framework
2. **Authentication Layer**: JWT-based authentication with middleware
3. **Business Logic Layer**: Order processing and status management
4. **Data Layer**: PostgreSQL for persistent data, Redis for caching
5. **Service Layer**: Background services for email and order tracking

## Project Structure

```
delivery-system/
│
├── cmd/
│   └── server/           # Application entry point
│       └── main.go       # Server initialization
│
├── internals/
│   ├── db/               # Database configuration
│   │   ├── db.go         # PostgreSQL & Redis setup
│   │   ├── seed.go       # Admin user seeding
│   │   └── db_test.go    # Database connection tests
│   │
│   ├── middleware/       # HTTP middlewares
│   │   ├── jwt.go        # JWT authentication
│   │   ├── roles.go      # Role-based access control
│   │   └── auth_test.go  # Authentication tests
│   │
│   ├── models/           # Data models
│   │   └── models.go     # User and Order models
│   │
│   ├── user/             # User management
│   │   └── handler.go    # Registration & login handlers
│   │
│   ├── order/            # Order management
│   │   ├── handler.go    # Order CRUD operations
│   │   ├── tracker.go    # Background order tracking
│   │   └── order_test.go # Order functionality tests
│   │
│   ├── service/          # Business services
│   │   └── emailService.go # Email notification service
│   │
│   ├── routes/           # Route configuration
│   │   └── routes.go     # API route definitions
│   │
│   └── tests/            # Integration tests
│       └── integration_test.go # End-to-end tests
│
├── .env                  # Environment configuration
├── docker-compose.yml    # Database containers
├── go.mod               # Go module dependencies
├── go.sum               # Dependency checksums
├── README.md            # This file
└── TEST_DOCUMENTATION.md # Detailed test documentation
```

## Setup Instructions

### Prerequisites

- **Go 1.23.4 or higher**
- **Docker and Docker Compose**
- **Git**

### Installation Steps

1. **Clone the repository**
   ```bash
   git clone https://github.com/parthavpovil/delivery-system.git
   cd delivery-system
   ```

2. **Install Go dependencies**
   ```bash
   go mod download
   ```

3. **Start the database services**
   ```bash
   docker-compose up -d
   ```

4. **Verify containers are running**
   ```bash
   docker ps
   ```
   You should see `delivery_postgres` and `delivery_redis` containers running.

5. **Configure environment variables**
   
   The `.env` file is already configured with default values:
   ```env
   DB_USER=admin
   DB_PASS=admin
   DB_NAME=deliverydb
   JWT_SECRET=supersecret123
   
   SMTP_SERVER=smtp.gmail.com
   SMTP_PORT=587
   SMTP_USERNAME=your_email@gmail.com
   SMTP_PASSWORD=your_app_password
   FROM_EMAIL=your_email@gmail.com
   FROM_NAME=Admin
   ```

6. **Update email configuration (optional)**
   
   For email notifications to work, update the SMTP settings in `.env` with your Gmail credentials:
   - Use Gmail App Password (not regular password)
   - Enable 2-factor authentication on Gmail
   - Generate an App Password from Google Account settings

## Running the System

### Start the Application

```bash
go run cmd/server/main.go
```

The server will start on port `8080` and automatically:
- Initialize database connections
- Run database migrations
- Create a default admin user (`admin@delivery.com` / `admin123`)
- Set up API routes

### Verify Installation

Test the health endpoint:
```bash
curl http://localhost:8080/ping
```

Expected response:
```json
{
  "message": "Delivery Management System Running"
}
```

## API Endpoints

### Public Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/ping` | Health check |
| POST | `/api/register` | User registration |
| POST | `/api/login` | User login |

### Customer Endpoints (Requires Authentication)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/user/profile` | Get user profile |
| POST | `/api/user/orders` | Create new order |
| GET | `/api/user/orders` | Get user's orders |
| GET | `/api/user/orders/:id/status` | Get live order status |
| PUT | `/api/user/orders/:id/cancel` | Cancel order |

### Admin Endpoints (Requires Admin Role)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/admin/dashboard` | Admin dashboard |
| GET | `/api/admin/orders` | Get all orders |
| PUT | `/api/admin/orders/:id/cancel` | Cancel any order |

### Example API Usage

1. **Register a user**
   ```bash
   curl -X POST http://localhost:8080/api/register \
     -H "Content-Type: application/json" \
     -d '{
       "name": "John Doe",
       "email": "john@example.com",
       "password": "password123"
     }'
   ```

2. **Login**
   ```bash
   curl -X POST http://localhost:8080/api/login \
     -H "Content-Type: application/json" \
     -d '{
       "email": "john@example.com",
       "password": "password123"
     }'
   ```

3. **Create an order**
   ```bash
   curl -X POST http://localhost:8080/api/user/orders \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -d '{
       "item": "Pizza Margherita"
     }'
   ```

## Testing

The system includes a comprehensive test suite covering authentication, order management, status progression, cancellation, and concurrent handling.

### Running Tests

**Prerequisites**: Ensure Docker containers are running
```bash
docker-compose up -d
```

**Run all tests**
```bash
go test -v ./...
```

**Run specific test suites**
```bash
# Authentication tests
go test -v ./internals/middleware/

# Order functionality tests
go test -v ./internals/order/

# Integration tests
go test -v ./internals/tests/

# Database tests
go test -v ./internals/db/
```

**Run tests with coverage**
```bash
go test -cover ./...
```

**Run tests with race detection**
```bash
go test -race -v ./...
```

### Test Coverage

The test suite includes:

- **Authentication Tests**: JWT validation, token expiration, security boundaries
- **Order Tests**: Creation, status progression, cancellation, concurrent handling
- **Integration Tests**: End-to-end workflows, API integration
- **Database Tests**: Connection validation, data persistence

For detailed test documentation, see [TEST_DOCUMENTATION.md](TEST_DOCUMENTATION.md).

## Design Decisions

### Architecture Patterns

1. **Clean Architecture**: Clear separation between handlers, business logic, and data layers
2. **Dependency Injection**: Services are injected into handlers for better testability
3. **Repository Pattern**: Data access abstraction through GORM
4. **Middleware Pattern**: Authentication and authorization as reusable middleware

### Technology Choices

1. **Gin Framework**: Lightweight, fast HTTP framework with good middleware support
2. **GORM**: ORM with excellent PostgreSQL support and migration capabilities
3. **Redis**: High-performance caching for real-time order status
4. **JWT**: Stateless authentication suitable for RESTful APIs
5. **Docker Compose**: Easy development environment setup

### Data Design

1. **PostgreSQL**: ACID compliance for critical order and user data
2. **Redis Caching**: Fast access to frequently queried order status
3. **Soft Deletes**: Data retention with GORM's built-in soft delete
4. **Foreign Keys**: Data integrity between users and orders

### Security Considerations

1. **Password Hashing**: bcrypt for secure password storage
2. **JWT Tokens**: Short-lived tokens with secure secret
3. **Role-based Access**: Customer and Admin role separation
4. **Input Validation**: Request validation and sanitization
5. **CORS Ready**: Middleware support for cross-origin requests

### Scalability Decisions

1. **Stateless Design**: No server-side sessions, horizontal scaling ready
2. **Background Processing**: Goroutines for non-blocking order tracking
3. **Caching Strategy**: Redis for high-frequency read operations
4. **Database Indexing**: Optimized queries with proper indexing

### Error Handling

1. **Consistent Error Responses**: Standardized JSON error format
2. **Graceful Degradation**: System continues operation during partial failures
3. **Logging**: Comprehensive logging for debugging and monitoring
4. **Validation**: Input validation at API and database levels

## Technologies Used

### Backend
- **Go 1.23.4**: Primary programming language
- **Gin**: HTTP web framework
- **GORM**: ORM for database operations
- **JWT**: Authentication tokens
- **bcrypt**: Password hashing

### Databases
- **PostgreSQL**: Primary database
- **Redis**: Caching and session storage

### Infrastructure
- **Docker**: Containerization
- **Docker Compose**: Local development environment

### Libraries
- **godotenv**: Environment variable management
- **gomail**: Email sending functionality
- **go-redis**: Redis client
- **golang-jwt**: JWT implementation

### Testing
- **Go testing**: Built-in testing framework
- **testify**: Testing assertions and mocks
- **httptest**: HTTP testing utilities

## Development Workflow

1. **Make changes** to the codebase
2. **Run tests** to ensure functionality
   ```bash
   go test -v ./...
   ```
3. **Test manually** using provided API endpoints
4. **Check logs** for any errors or issues
5. **Commit changes** with descriptive messages

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Ensure Docker containers are running: `docker ps`
   - Check container logs: `docker logs delivery_postgres`
   - Verify environment variables in `.env`

2. **Tests Failing**
   - Ensure databases are running before testing
   - Check for port conflicts (5436 for PostgreSQL, 6379 for Redis)
   - Verify `.env` file is properly loaded

3. **Email Not Sending**
   - Verify Gmail App Password in `.env`
   - Check SMTP configuration
   - Ensure 2-factor authentication is enabled on Gmail

4. **JWT Token Issues**
   - Verify JWT_SECRET is set in environment
   - Check token expiration (24 hours by default)
   - Ensure proper Authorization header format: `Bearer <token>`

For more detailed information about testing, see [TEST_DOCUMENTATION.md](TEST_DOCUMENTATION.md).
