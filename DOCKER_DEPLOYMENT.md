# Docker Deployment Guide

This guide explains how to deploy the Delivery Management System using Docker containers.

## Prerequisites

- Docker Engine 20.10+
- Docker Compose 2.0+

## Deployment Options

### 1. Development Deployment

For local development with external database access:

```bash
# Start only databases
docker-compose up -d postgres redis

# Run application locally
go run cmd/server/main.go
```

### 2. Complete Containerized Deployment

For fully containerized environment:

```bash
# Build and start all services
docker-compose up -d

# Check service status
docker-compose ps

# View logs
docker-compose logs -f app
```

### 3. Production Deployment

For production environment with network isolation:

```bash
# Create .env.prod file with production secrets
cp .env .env.prod

# Edit production environment variables
# DB_USER, DB_PASS, JWT_SECRET, SMTP credentials, etc.

# Deploy with production compose file
docker-compose -f docker-compose.prod.yml up -d
```

## Container Details

### Application Container (app)
- **Base Image**: Alpine Linux (minimal size)
- **Port**: 8080
- **Health Check**: Automatic service health monitoring
- **Restart Policy**: Restarts on failure

### Database Container (postgres)
- **Image**: PostgreSQL 13
- **Port**: 5432 (internal), 5436 (external)
- **Data Persistence**: Named volume for data retention
- **Health Check**: PostgreSQL ready status

### Cache Container (redis)
- **Image**: Redis 7 Alpine
- **Port**: 6379
- **Usage**: Order status caching and session storage

## Environment Variables

### Required for Production
```bash
# Database Configuration
DB_USER=your_db_user
DB_PASS=your_secure_password
DB_NAME=deliverydb

# JWT Security
JWT_SECRET=your_super_secure_jwt_secret

# Email Configuration
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_app_password
FROM_EMAIL=your_email@gmail.com
```

### Optional Variables
```bash
# SMTP Configuration
SMTP_SERVER=smtp.gmail.com
SMTP_PORT=587
FROM_NAME=Delivery Admin

# Database Connection
DB_HOST=postgres
DB_PORT=5432
REDIS_ADDR=redis:6379
```

## Docker Commands

### Build and Start
```bash
# Build application image
docker-compose build app

# Start all services
docker-compose up -d

# Start specific service
docker-compose up -d postgres
```

### Management
```bash
# View running containers
docker-compose ps

# Check logs
docker-compose logs app
docker-compose logs postgres
docker-compose logs redis

# Follow logs in real-time
docker-compose logs -f app

# Restart services
docker-compose restart app
```

### Cleanup
```bash
# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v

# Remove all containers and images
docker-compose down --rmi all
```

## Health Checks

All services include health checks:

```bash
# Check container health
docker ps

# Manual health check
docker-compose exec postgres pg_isready -U admin -d deliverydb
docker-compose exec redis redis-cli ping
```

## Testing in Docker

Run tests inside the application container:

```bash
# Run all tests
docker-compose exec app go test -v ./...

# Run specific test suite
docker-compose exec app go test -v ./internals/order/
```

## Troubleshooting

### Common Issues

1. **Port Conflicts**
   ```bash
   # Check port usage
   netstat -tulpn | grep 8080
   
   # Change ports in docker-compose.yml if needed
   ports:
     - "8081:8080"  # External:Internal
   ```

2. **Database Connection Issues**
   ```bash
   # Check database logs
   docker-compose logs postgres
   
   # Test database connection
   docker-compose exec postgres psql -U admin -d deliverydb
   ```

3. **Application Startup Issues**
   ```bash
   # Check application logs
   docker-compose logs app
   
   # Restart application
   docker-compose restart app
   ```

### Container Debugging

```bash
# Execute shell in container
docker-compose exec app sh
docker-compose exec postgres bash

# Check container resource usage
docker stats

# Inspect container configuration
docker inspect delivery_app
```

## Security Considerations

1. **Environment Variables**: Never commit production secrets to version control
2. **Network Isolation**: Production setup uses custom Docker network
3. **Container Users**: Application runs as non-root user in production
4. **Secrets Management**: Use Docker secrets or external secret management in production

## Scaling

For horizontal scaling:

```bash
# Scale application instances
docker-compose up -d --scale app=3

# Use load balancer (nginx) for multiple instances
# Add nginx service to docker-compose.yml
```

## Backup and Recovery

```bash
# Backup database
docker-compose exec postgres pg_dump -U admin deliverydb > backup.sql

# Restore database
cat backup.sql | docker-compose exec -T postgres psql -U admin -d deliverydb
```

This containerized deployment provides a complete, production-ready solution for the Delivery Management System.