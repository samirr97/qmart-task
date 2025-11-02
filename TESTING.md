# Testing Guide for Q Mart Microservices

This document provides comprehensive information about testing the Q Mart microservices platform, including unit tests, integration tests, and end-to-end testing strategies.

## Table of Contents
- [Overview](#overview)
- [Test Structure](#test-structure)
- [Running Tests](#running-tests)
- [Unit Tests](#unit-tests)
- [Integration Tests](#integration-tests)
- [Test Coverage](#test-coverage)
- [Writing New Tests](#writing-new-tests)
- [Continuous Integration](#continuous-integration)

## Overview

The Q Mart microservices platform includes a comprehensive test suite covering:
- **Unit Tests**: Test individual components in isolation with mocks
- **Integration Tests**: Test components with real databases and services
- **End-to-End Tests**: Test complete workflows across services

## Test Structure

```
qmart-task/
├── products-service/
│   ├── internal/
│   │   ├── handlers/
│   │   │   ├── product_handler.go
│   │   │   └── product_handler_test.go        # Unit tests for handlers
│   │   ├── models/
│   │   │   ├── product.go
│   │   │   └── product_test.go                # Unit tests for models
│   │   └── ...
│   └── tests/
│       └── integration/
│           └── products_integration_test.go    # Integration tests
├── inventory-service/
│   ├── internal/
│   │   ├── handlers/
│   │   ├── models/
│   │   │   └── inventory_test.go              # Unit tests for models
│   │   └── ...
│   └── tests/
│       └── integration/
│           └── inventory_integration_test.go   # Integration tests
├── test.sh                                      # E2E test script
└── run_tests.sh                                 # Unit/Integration test runner
```

## Running Tests

### Quick Start

Run all tests (unit + integration):
```bash
./run_tests.sh
```

Run end-to-end tests:
```bash
# First, start the services
docker-compose up -d

# Wait for services to be ready
sleep 10

# Run E2E tests
./test.sh
```

### Using Make

```bash
# Run E2E test suite
make test

# Run unit tests only
make test-unit

# Run integration tests (requires services running)
make test-integration

# Run tests with coverage report
make test-coverage
```

### Manual Test Execution

**Products Service - Unit Tests:**
```bash
cd products-service
go test ./internal/models -v
go test ./internal/handlers -v
```

**Products Service - Integration Tests:**
```bash
cd products-service
# Requires PostgreSQL and Redis running
export TEST_DB_HOST=localhost
export TEST_REDIS_HOST=localhost:6379
go test ./tests/integration -v
```

**Inventory Service - Unit Tests:**
```bash
cd inventory-service
go test ./internal/models -v
go test ./internal/handlers -v
```

**Inventory Service - Integration Tests:**
```bash
cd inventory-service
# Requires PostgreSQL and Products Service running
export TEST_DB_HOST=localhost
export TEST_PRODUCTS_URL=http://localhost:8080
go test ./tests/integration -v
```

## Unit Tests

### Products Service

#### Model Tests (`products-service/internal/models/product_test.go`)

Tests product validation logic:
- Valid product creation
- Empty name validation
- Negative price validation
- Empty SKU validation

```bash
cd products-service
go test ./internal/models -v -run TestProductValidation
```

#### Handler Tests (`products-service/internal/handlers/product_handler_test.go`)

Tests HTTP handlers with mocks:
- Product creation validation
- HTTP request/response handling
- Input validation

```bash
cd products-service
go test ./internal/handlers -v
```

### Inventory Service

#### Model Tests (`inventory-service/internal/models/inventory_test.go`)

Tests inventory and reservation validation:
- Valid inventory creation
- Product ID validation
- Quantity validation
- Location validation
- Reservation request validation

```bash
cd inventory-service
go test ./internal/models -v
```

## Integration Tests

Integration tests require actual database connections and running services. They test the complete flow from HTTP request to database operations.

### Products Service Integration Tests

Located in `products-service/tests/integration/products_integration_test.go`

**Prerequisites:**
- PostgreSQL running on localhost:5432
- Redis running on localhost:6379
- Test database: `qmart_products_test`

**Tests:**
- `TestCreateProductIntegration`: Creates a product via HTTP
- `TestGetProductIntegration`: Retrieves a product by ID
- `TestListProductsIntegration`: Lists products with pagination
- `TestCacheIntegration`: Tests Redis caching operations

**Running:**
```bash
# Start dependencies
docker-compose up -d postgres-products redis

# Run integration tests
cd products-service
export TEST_DB_HOST=localhost
export TEST_REDIS_HOST=localhost:6379
go test ./tests/integration -v
```

### Inventory Service Integration Tests

Located in `inventory-service/tests/integration/inventory_integration_test.go`

**Prerequisites:**
- PostgreSQL running on localhost:5432
- Products Service running on localhost:8080
- Test database: `qmart_inventory_test`

**Tests:**
- `TestCreateInventoryIntegration`: Creates inventory via HTTP
- `TestGetInventoryByProductIntegration`: Retrieves inventory by product ID
- `TestUpdateInventoryIntegration`: Updates inventory quantities
- `TestCheckAvailabilityIntegration`: Tests availability checking with Products Service

**Running:**
```bash
# Start all services
docker-compose up -d

# Run integration tests
cd inventory-service
export TEST_DB_HOST=localhost
export TEST_PRODUCTS_URL=http://localhost:8080
go test ./tests/integration -v
```

## Test Coverage

### Generate Coverage Reports

**Products Service:**
```bash
cd products-service
go test ./internal/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
# Open coverage.html in browser
```

**Inventory Service:**
```bash
cd inventory-service
go test ./internal/... -coverprofile=coverage.out
go tool cover -html=coverage.html -o coverage.html
# Open coverage.html in browser
```

### Using Make:
```bash
make test-coverage
# Opens coverage reports in products-service/coverage.html and inventory-service/coverage.html
```

## Writing New Tests

### Unit Test Template

```go
package mypackage

import "testing"

func TestMyFunction(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {
            name:    "valid input",
            input:   "test",
            want:    "expected",
            wantErr: false,
        },
        {
            name:    "invalid input",
            input:   "",
            want:    "",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyFunction(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("MyFunction() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("MyFunction() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Integration Test Template

```go
package integration

import (
    "net/http/httptest"
    "testing"
)

func TestMyIntegration(t *testing.T) {
    if testDB == nil {
        t.Skip("Skipping integration test: database not available")
    }

    // Setup test data
    // ...

    // Create HTTP request
    req := httptest.NewRequest("GET", "/api/endpoint", nil)
    rr := httptest.NewRecorder()
    
    // Execute
    testRouter.ServeHTTP(rr, req)

    // Assert
    if rr.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", rr.Code)
    }

    // Cleanup
    // ...
}
```

## Best Practices

1. **Use Table-Driven Tests**: Structure tests with multiple test cases
2. **Test Edge Cases**: Include boundary conditions and error cases
3. **Mock External Dependencies**: Use mocks for unit tests
4. **Clean Up Resources**: Always clean up test data in integration tests
5. **Meaningful Test Names**: Use descriptive names that explain what's being tested
6. **Fast Unit Tests**: Keep unit tests fast by avoiding I/O operations
7. **Isolated Tests**: Each test should be independent
8. **Skip When Needed**: Skip integration tests if dependencies aren't available

## Continuous Integration

### GitHub Actions Example

```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: postgres
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
      
      redis:
        image: redis:7
        options: >-
          --health-cmd "redis-cli ping"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Run Unit Tests
        run: ./run_tests.sh
      
      - name: Start Services
        run: docker-compose up -d
      
      - name: Run E2E Tests
        run: ./test.sh
      
      - name: Generate Coverage
        run: make test-coverage
```

## Troubleshooting

### Tests Failing Due to Missing Database

If integration tests fail with database connection errors:

```bash
# Start PostgreSQL
docker-compose up -d postgres-products postgres-inventory

# Create test databases
docker exec -it postgres-products psql -U postgres -c "CREATE DATABASE qmart_products_test;"
docker exec -it postgres-inventory psql -U postgres -c "CREATE DATABASE qmart_inventory_test;"
```

### Tests Failing Due to Port Conflicts

If services fail to start due to port conflicts:

```bash
# Check what's using the ports
lsof -i :8080
lsof -i :8081
lsof -i :5432
lsof -i :6379

# Stop conflicting services or change ports in docker-compose.yml
```

### Cache Tests Failing

If Redis cache tests fail:

```bash
# Ensure Redis is running
docker-compose up -d redis

# Test Redis connection
redis-cli ping
```

## Summary

The Q Mart testing suite provides:
- ✅ Comprehensive unit tests for business logic
- ✅ Integration tests for database operations
- ✅ End-to-end tests for complete workflows
- ✅ Coverage reporting for code quality
- ✅ Automated test runners for CI/CD

Run `./run_tests.sh` to execute the complete test suite!
