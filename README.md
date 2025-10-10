# Delivery Management System

A Go-based delivery management system with real-time order tracking, JWT authentication, and automated status progression. Features RESTful APIs for managing orders from creation to delivery.

## Features

- User registration and JWT authentication
- Real-time order tracking with automatic status progression
- Role-based access (Customer/Admin)
- Order cancellation with business rules
- Email notifications for status updates
- Redis caching for performance
- Comprehensive test suite

## Setup Instructions

### Prerequisites
- Go 1.23.4+
- Docker & Docker Compose

### Installation

1. **Clone repository**
   ```bash
   git clone https://github.com/parthavpovil/delivery-system.git
   cd delivery-system
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Start databases**
   ```bash
   docker-compose up -d
   ```

4. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

### Containerized Deployment (Recommended)

For complete containerized deployment:

1. **Build and start all services**
   ```bash
   docker-compose up -d
   ```

2. **Check service status**
   ```bash
   docker-compose ps
   ```

3. **View logs**
   ```bash
   docker-compose logs -f app
   ```

4. **Stop services**
   ```bash
   docker-compose down
   ```

The containerized deployment includes:
- **Application container**: Multi-stage Docker build with Alpine Linux
- **PostgreSQL container**: Database with persistent volume  
- **Redis container**: Caching layer with health checks
- **Automatic migrations**: Database tables created on startup
- **Admin user seeding**: Default admin user (`admin@delivery.com / admin123`)

### Production Deployment

```bash
# Use production compose file with environment variables
docker-compose -f docker-compose.prod.yml up -d
```

The server starts on port 8080 (or 80 in production) with a seeded admin user (`admin@delivery.com / admin123`).

## Architecture Overview

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Client   │───▶│   REST API      │───▶│   Business      │
│                 │    │   (Gin Router)  │    │   Logic         │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   PostgreSQL    │    │     Redis       │
                       │  (Persistent)   │    │   (Caching)     │
                       └─────────────────┘    └─────────────────┘
```

### Key Design Decisions

**Clean Architecture**: Separation of handlers, business logic, and data layers
- `cmd/server/` - Application entry point
- `internals/routes/` - API route definitions
- `internals/middleware/` - Authentication and authorization
- `internals/order/` - Order business logic and tracking
- `internals/user/` - User management
- `internals/db/` - Database connections and configuration

**Technology Choices**:
- **Gin Framework**: Lightweight HTTP framework with middleware support
- **GORM**: ORM for PostgreSQL with migrations
- **JWT**: Stateless authentication for scalability
- **Redis**: High-performance caching for real-time order status
- **Goroutines**: Background order tracking and email notifications

**Concurrency Strategy**: Background goroutines handle order status progression (created → processing → dispatched → in_transit → delivered) with 10-second intervals, ensuring thread-safe database operations.

## API Endpoints

### Authentication
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/register` | User registration |
| POST | `/api/login` | User login (returns JWT) |

### Customer Operations (Requires Authentication)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/user/orders` | Create new order |
| GET | `/api/user/orders` | Get user's orders |
| GET | `/api/user/orders/:id` | Get specific order details |
| GET | `/api/user/orders/:id/status` | Get live order status |
| PUT | `/api/user/orders/:id/cancel` | Cancel order (if not delivered) |

### Admin Operations (Requires Admin Role)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/admin/orders` | View all orders |
| GET | `/api/admin/orders/:id` | Get any order details |
| PUT | `/api/admin/orders/:id/cancel` | Cancel any order |
| GET | `/api/admin/orders/:id/status` | Get any order status |

### Example Usage

1. **Register & Login**
   ```bash
   # Register
   curl -X POST http://localhost:8080/api/register \
     -H "Content-Type: application/json" \
     -d '{"name":"John Doe","email":"john@example.com","password":"password123"}'

   # Login  
   curl -X POST http://localhost:8080/api/login \
     -H "Content-Type: application/json" \
     -d '{"email":"john@example.com","password":"password123"}'
   ```

2. **Create & Track Order**
   ```bash
   # Create order
   curl -X POST http://localhost:8080/api/user/orders \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -d '{"item":"Pizza Margherita"}'

   # Check status
   curl -X GET http://localhost:8080/api/user/orders/1/status \
     -H "Authorization: Bearer YOUR_JWT_TOKEN"
   ```

## How to Run Tests

### Prerequisites
Ensure services are running:
```bash
# For local testing
docker-compose up -d postgres redis

# OR for complete containerized environment  
docker-compose up -d
```

### Run Tests Locally
```bash
# All tests
go test -v ./...

# Specific test suites
go test -v ./internals/middleware/  # Authentication tests
go test -v ./internals/order/       # Order functionality
go test -v ./internals/tests/       # Integration tests
go test -v ./internals/db/          # Database tests

# With coverage
go test -cover ./...

# With race detection
go test -race -v ./...
```

### Docker-based Testing

For testing in isolated environments:
```bash
# Build test image with Go tools
docker build --target builder -t delivery-test .

# Run tests in container
docker run --rm \
  --network delivery-system_default \
  -e DB_HOST=delivery_postgres \
  -e DB_PORT=5432 \
  -e REDIS_ADDR=delivery_redis:6379 \
  delivery-test go test -v ./...

# Run specific test suite
docker run --rm \
  --network delivery-system_default \
  -e DB_HOST=delivery_postgres \
  -e DB_PORT=5432 \
  -e REDIS_ADDR=delivery_redis:6379 \
  delivery-test go test -v ./internals/middleware/
```

### Test Coverage
- **Authentication**: JWT validation, token expiration, role-based access
- **Order Management**: Creation, status progression, cancellation
- **Concurrency**: Multiple simultaneous operations
- **Integration**: End-to-end workflows

## System Behavior

### Order Lifecycle
1. **Creation**: Order starts with status "created"
2. **Auto-progression**: Background service updates status every 10 seconds
3. **Status flow**: created → processing → dispatched → in_transit → delivered
4. **Cancellation**: Users can cancel before delivery; tracking stops immediately
5. **Notifications**: Email updates sent for each status change

### Business Rules
- Customers can only view/cancel their own orders
- Admins can manage all orders
- Orders cannot be cancelled after delivery
- Cancelled orders stop progressing through status chain
- Real-time status cached in Redis for performance

### Concurrency Features
- Thread-safe order creation and updates
- Background goroutines for order tracking
- Concurrent email notifications
- Multiple users can create orders simultaneously

## Technologies Used
- **Go 1.23.4** - Core language
- **Gin** - HTTP framework  
- **GORM** - Database ORM
- **PostgreSQL** - Primary database
- **Redis** - Caching layer
- **JWT** - Authentication
- **Docker** - Containerization
- **bcrypt** - Password hashing

## Container Architecture

### Dockerfile Features
- **Multi-stage build**: Reduces final image size (~15MB)
- **Alpine Linux base**: Minimal attack surface
- **Non-root execution**: Enhanced security
- **Static binary**: No external dependencies

### Docker Compose Services
- **app**: Application container with health checks
- **postgres**: PostgreSQL with persistent volumes
- **redis**: Redis caching with health monitoring

### Container Files
- `Dockerfile` - Multi-stage production build
- `docker-compose.yml` - Development/testing environment
- `docker-compose.prod.yml` - Production deployment
- `.dockerignore` - Optimized build context

## Configuration

Environment variables in `.env`:
```env
DB_USER=admin
DB_PASS=admin  
DB_NAME=deliverydb
JWT_SECRET=supersecret123
REDIS_ADDR=localhost:6379
# Email configuration optional
```

System uses fallback values if `.env` is not found, making it container-ready.
