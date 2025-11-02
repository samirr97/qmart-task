# Q Mart - Microservices Assessment
# Go + Microservices E-Commerce Platform

This project implements a microservices architecture for managing products and inventory for an e-commerce platform.

## 📑 Quick Navigation

**New to the project?** → Start with [GETTING_STARTED.md](GETTING_STARTED.md)

**Want detailed docs?** → This file (keep reading)

**Need API examples?** → [API_EXAMPLES.sh](API_EXAMPLES.sh)

**Want to verify everything?** → [CHECKLIST.md](CHECKLIST.md)

**Need project overview?** → [SUMMARY.md](SUMMARY.md)

**Testing & Quality?** → [TESTING.md](TESTING.md)

## ⚡ Ultra Quick Start

```bash
# 1. Start everything
docker-compose up --build

# 2. Wait 30 seconds, then test
./test.sh

# That's it! ✅
```

---

## 🏗️ Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    Client Applications                       │
└─────────────────────────────────────────────────────────────┘
                          │
                          ▼
        ┌─────────────────────────────────────┐
        │                                     │
        ▼                                     ▼
┌──────────────────┐              ┌──────────────────┐
│ Products Service │◄─────────────┤Inventory Service │
│    (Port 8080)   │   HTTP Call  │   (Port 8081)    │
└──────────────────┘   (5s timeout)└─────────────────┘
        │                                     │
        ▼                                     ▼
┌──────────────────┐              ┌──────────────────┐
│  PostgreSQL DB   │              │  PostgreSQL DB   │
│  (products_db)   │              │ (inventory_db)   │
└──────────────────┘              └──────────────────┘
        │
        ▼
┌──────────────────┐
│   Redis Cache    │
│   (5 min TTL)    │
└──────────────────┘
```

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose installed
- Ports 8080, 8081, 5432, 5433, and 6379 available

### Run All Services

```bash
docker-compose up --build
```

That's it! All services will start automatically:
- Products Service: http://localhost:8080
- Inventory Service: http://localhost:8081
- PostgreSQL (Products): localhost:5432
- PostgreSQL (Inventory): localhost:5433
- Redis: localhost:6379

### Health Check

```bash
# Check Products Service
curl http://localhost:8080/api/health

# Check Inventory Service
curl http://localhost:8081/api/health
```

## 📦 Services

### Products Service (Port 8080)

Manages the product catalog with Redis caching.

**Endpoints:**

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/products` | Create a new product |
| GET | `/api/products/:id` | Get product by ID |
| GET | `/api/products` | List all products (paginated) |
| PUT | `/api/products/:id` | Update a product |
| DELETE | `/api/products/:id` | Delete a product |
| GET | `/api/products/search` | Advanced search with filters |
| POST | `/api/products/bulk-update` | Bulk update products |
| GET | `/api/health` | Health check |

### Inventory Service (Port 8081)

Manages stock levels and communicates with Products Service.

**Endpoints:**

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/inventory` | Add inventory for a product |
| GET | `/api/inventory/:productId` | Get stock for a product |
| PUT | `/api/inventory/:productId` | Update stock level |
| GET | `/api/inventory/low-stock` | Get products with low stock (<10) |
| GET | `/api/inventory/check-availability` | Check stock for multiple products |
| GET | `/api/health` | Health check |

## 📖 API Examples

### Products Service Examples

#### 1. Create a Product

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "MacBook Pro M3",
    "description": "16-inch MacBook Pro with M3 chip",
    "price": 2499.99,
    "category": "electronics"
  }'
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "MacBook Pro M3",
  "description": "16-inch MacBook Pro with M3 chip",
  "price": 2499.99,
  "category": "electronics",
  "created_at": "2025-11-02T10:30:00Z",
  "updated_at": "2025-11-02T10:30:00Z"
}
```

#### 2. Get a Product

```bash
curl http://localhost:8080/api/products/550e8400-e29b-41d4-a716-446655440000
```

#### 3. List Products (with pagination)

```bash
curl "http://localhost:8080/api/products?page=1&limit=20"
```

#### 4. Search Products

```bash
# Search with multiple filters
curl "http://localhost:8080/api/products/search?q=laptop&category=electronics&min_price=500&max_price=3000&sort=price&page=1&limit=20"
```

**Search Parameters:**
- `q` - Text search on product name
- `category` - Filter by category
- `min_price` - Minimum price filter
- `max_price` - Maximum price filter
- `sort` - Sort by: `price`, `-price`, `name`, `-name`
- `page` - Page number (default: 1)
- `limit` - Items per page (default: 20, max: 100)

#### 5. Update a Product

```bash
curl -X PUT http://localhost:8080/api/products/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "price": 2299.99
  }'
```

#### 6. Bulk Update Products (Concurrent)

```bash
curl -X POST http://localhost:8080/api/products/bulk-update \
  -H "Content-Type: application/json" \
  -d '{
    "products": [
      {"id": "550e8400-e29b-41d4-a716-446655440000", "price": 2299.99},
      {"id": "660e8400-e29b-41d4-a716-446655440001", "price": 1499.99}
    ]
  }'
```

**Response:**
```json
{
  "total": 2,
  "succeeded": 2,
  "failed": 0
}
```

#### 7. Delete a Product

```bash
curl -X DELETE http://localhost:8080/api/products/550e8400-e29b-41d4-a716-446655440000
```

### Inventory Service Examples

#### 1. Add Inventory

```bash
curl -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 100,
    "warehouse_location": "A1-Shelf-3"
  }'
```

**Response:**
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440000",
  "product_id": "550e8400-e29b-41d4-a716-446655440000",
  "quantity": 100,
  "warehouse_location": "A1-Shelf-3",
  "last_updated": "2025-11-02T10:35:00Z"
}
```

#### 2. Get Inventory for a Product

```bash
curl http://localhost:8081/api/inventory/550e8400-e29b-41d4-a716-446655440000
```

#### 3. Update Stock Level

```bash
curl -X PUT http://localhost:8081/api/inventory/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 85
  }'
```

#### 4. Get Low Stock Items

```bash
curl http://localhost:8081/api/inventory/low-stock
```

**Response:**
```json
{
  "low_stock_items": [
    {
      "id": "770e8400-e29b-41d4-a716-446655440000",
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "quantity": 5,
      "warehouse_location": "B2-Shelf-1",
      "last_updated": "2025-11-02T10:40:00Z"
    }
  ],
  "count": 1
}
```

#### 5. Check Availability (Critical Feature)

This endpoint verifies products exist AND checks stock availability.

```bash
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "550e8400-e29b-41d4-a716-446655440000", "quantity": 5},
      {"product_id": "660e8400-e29b-41d4-a716-446655440001", "quantity": 3}
    ]
  }'
```

**Response (Success):**
```json
{
  "available": true,
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "requested": 5,
      "available_stock": 100,
      "status": "available"
    },
    {
      "product_id": "660e8400-e29b-41d4-a716-446655440001",
      "requested": 3,
      "available_stock": 50,
      "status": "available"
    }
  ]
}
```

**Response (Insufficient Stock):**
```json
{
  "available": false,
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "requested": 5,
      "available_stock": 2,
      "status": "insufficient_stock"
    }
  ]
}
```

## 🔧 Key Features

### 1. **Redis Caching (Products Service)**
- **TTL:** 5 minutes
- **Cached Data:** Individual products, search results
- **Invalidation:** Automatic on create/update/delete operations
- **Pattern:** Cache-aside pattern

### 2. **Bulk Update with Goroutines**
- **Worker Pool:** Maximum 10 concurrent workers
- **Concurrency Control:** Uses channels and sync.WaitGroup
- **Error Handling:** Returns success/failure summary

```go
// Worker pool implementation
const maxWorkers = 10
jobs := make(chan BulkUpdateItem)
results := make(chan bool)

// Start workers
for i := 0; i < maxWorkers; i++ {
    go worker(jobs, results)
}
```

### 3. **Microservices Communication**
- **Protocol:** HTTP/REST
- **Timeout:** 5 seconds (configurable)
- **Context:** Uses context.WithTimeout for all requests
- **Error Handling:** Comprehensive error responses

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

product, err := productsClient.GetProduct(ctx, productID)
```

### 4. **Database Design**
- **Separate Databases:** Products and Inventory have isolated databases
- **Indexes:** Strategic indexes on frequently queried columns
- **Constraints:** CHECK constraints for data validation
- **Triggers:** Auto-update timestamps

## 🎯 Design Decisions

### Why Separate Services?

1. **Independent Scaling:** Products catalog and inventory have different load patterns
2. **Technology Freedom:** Each service can evolve independently
3. **Fault Isolation:** Issues in one service don't crash the other
4. **Team Autonomy:** Different teams can own different services

### How Services Communicate?

**HTTP with Timeout:**
- Simple and straightforward
- No additional infrastructure needed (vs message queues)
- Context-based timeout ensures requests don't hang
- Works well for synchronous operations

**Alternative Considered:**
- gRPC: More complex, not required for this assessment
- Message Queue: Overkill for simple request-response patterns

### Timeout Strategy

- **Request Timeout:** 5 seconds
- **Rationale:** Balance between reliability and user experience
- **Implementation:** Using `context.WithTimeout`
- **Fallback:** Clear error messages when services are unavailable

### Error Handling Approach

**Products Service:**
- Returns standard HTTP status codes
- JSON error responses with descriptive messages

**Inventory Service:**
- Categorizes errors: `TIMEOUT`, `SERVICE_UNAVAILABLE`, `PRODUCT_NOT_FOUND`
- Provides actionable error messages
- Never crashes - always returns a response

```go
type ServiceError struct {
    Code    string
    Message string
}
```

### Caching Strategy

**What to Cache:**
- Individual product details (frequently accessed)
- Search results (expensive queries)

**What NOT to Cache:**
- Inventory data (changes frequently)
- Low stock alerts (need real-time data)

**Invalidation:**
- Immediate invalidation on updates
- Pattern-based deletion for search results

## 🧪 Testing Scenarios

### Scenario 1: Happy Path ✅

**Objective:** Create product, add inventory, check availability

```bash
# Step 1: Create a product
PRODUCT_ID=$(curl -s -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "iPhone 15 Pro",
    "description": "Latest iPhone",
    "price": 999.99,
    "category": "electronics"
  }' | jq -r '.id')

echo "Product ID: $PRODUCT_ID"

# Step 2: Add inventory
curl -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d "{
    \"product_id\": \"$PRODUCT_ID\",
    \"quantity\": 50,
    \"warehouse_location\": \"A1\"
  }"

# Step 3: Check availability
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d "{
    \"items\": [
      {\"product_id\": \"$PRODUCT_ID\", \"quantity\": 5}
    ]
  }"
```

**Expected Result:**
```json
{
  "available": true,
  "items": [
    {
      "product_id": "...",
      "requested": 5,
      "available_stock": 50,
      "status": "available"
    }
  ]
}
```

### Scenario 2: Product Not Found ❌

**Objective:** Check availability for non-existent product

```bash
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "00000000-0000-0000-0000-000000000000", "quantity": 5}
    ]
  }'
```

**Expected Result:**
```json
{
  "available": false,
  "items": [
    {
      "product_id": "00000000-0000-0000-0000-000000000000",
      "requested": 5,
      "available_stock": 0,
      "status": "product_not_found"
    }
  ]
}
```

### Scenario 3: Service Down (Products Service Unavailable) 🔴

**Objective:** Test Inventory Service when Products Service is down

```bash
# Step 1: Stop Products Service
docker-compose stop products-service

# Step 2: Try check-availability
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "550e8400-e29b-41d4-a716-446655440000", "quantity": 5}
    ]
  }'

# Step 3: Restart Products Service
docker-compose start products-service
```

**Expected Result:**
```json
{
  "error": "unable to verify product: products service unavailable",
  "code": "SERVICE_UNAVAILABLE"
}
```

**Status Code:** 503 Service Unavailable

### Scenario 4: Insufficient Stock ⚠️

**Objective:** Request more items than available

```bash
# Assuming product has 10 items in stock
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "550e8400-e29b-41d4-a716-446655440000", "quantity": 50}
    ]
  }'
```

**Expected Result:**
```json
{
  "available": false,
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "requested": 50,
      "available_stock": 10,
      "status": "insufficient_stock"
    }
  ]
}
```

### Scenario 5: Bulk Update Performance 🚀

**Objective:** Test concurrent bulk updates

```bash
# Create test script
cat > bulk_test.sh << 'EOF'
#!/bin/bash

# Create 100 products
for i in {1..100}; do
  curl -s -X POST http://localhost:8080/api/products \
    -H "Content-Type: application/json" \
    -d "{
      \"name\": \"Product $i\",
      \"description\": \"Test product\",
      \"price\": $((RANDOM % 1000 + 100)),
      \"category\": \"test\"
    }" > /dev/null
done

echo "Created 100 products"
EOF

chmod +x bulk_test.sh
./bulk_test.sh
```

### Scenario 6: Timeout Test ⏱️

**Objective:** Verify timeout handling

**Note:** This would require modifying Products Service to simulate slow responses. The timeout is properly implemented in the code with 5-second limit.

## 🛠️ Development

### Run Services Locally (without Docker)

**Products Service:**

```bash
cd products-service

# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/products_db?sslmode=disable"
export REDIS_URL="redis://localhost:6379"
export PORT=8080

# Run
go run cmd/server/main.go
```

**Inventory Service:**

```bash
cd inventory-service

# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventory_db?sslmode=disable"
export PRODUCTS_SERVICE_URL="http://localhost:8080"
export PORT=8081

# Run
go run cmd/server/main.go
```

### Run Tests

```bash
# Products Service
cd products-service
go test ./...

# Inventory Service
cd inventory-service
go test ./...
```

## 📊 Monitoring & Logging

Both services include:
- **Request Logging:** Every request is logged with method, path, status, and duration
- **Error Logging:** All errors are logged with context
- **Health Checks:** `/api/health` endpoints for monitoring

**Example Log Output:**
```
2025/11/02 10:30:15 Database connection established successfully
2025/11/02 10:30:15 Migrations completed successfully
2025/11/02 10:30:15 Redis connection established successfully
2025/11/02 10:30:15 Products Service starting on port 8080
2025/11/02 10:30:20 POST /api/products 201 45.2ms
2025/11/02 10:30:22 GET /api/products/550e8400... 200 2.1ms
```

## 🔒 Production Considerations

### What's Included:
✅ Connection pooling (PostgreSQL)
✅ Health checks
✅ Graceful error handling
✅ Request timeouts
✅ Logging
✅ Database indexes
✅ Input validation
✅ CORS support

### What Would Be Added for Production:
- Authentication & Authorization (JWT)
- Rate limiting
- Metrics (Prometheus)
- Distributed tracing (Jaeger/OpenTelemetry)
- API versioning
- Circuit breakers
- Retry logic with exponential backoff
- Database connection retry logic
- Environment-specific configs
- Secret management (HashiCorp Vault)
- Load balancing
- Service mesh (Istio) for larger deployments

## 📁 Project Structure

```
qmart-task/
│
├── products-service/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go              # Entry point
│   ├── internal/
│   │   ├── handlers/
│   │   │   └── product_handler.go   # HTTP handlers
│   │   ├── models/
│   │   │   └── product.go           # Data models
│   │   ├── database/
│   │   │   └── db.go                # DB connection
│   │   ├── cache/
│   │   │   └── redis.go             # Redis client
│   │   └── middleware/
│   │       └── middleware.go        # HTTP middleware
│   ├── migrations/
│   │   └── 001_create_products_table.sql
│   ├── Dockerfile
│   ├── go.mod
│   └── README.md
│
├── inventory-service/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go              # Entry point
│   ├── internal/
│   │   ├── handlers/
│   │   │   └── inventory_handler.go # HTTP handlers
│   │   ├── models/
│   │   │   └── inventory.go         # Data models
│   │   ├── database/
│   │   │   └── db.go                # DB connection
│   │   ├── clients/
│   │   │   └── products_client.go   # Products Service client
│   │   └── middleware/
│   │       └── middleware.go        # HTTP middleware
│   ├── migrations/
│   │   └── 001_create_inventory_table.sql
│   ├── Dockerfile
│   ├── go.mod
│   └── README.md
│
├── docker-compose.yml
└── README.md
```

## 🚨 Troubleshooting

### Services won't start

```bash
# Check if ports are in use
lsof -i :8080
lsof -i :8081
lsof -i :5432
lsof -i :5433
lsof -i :6379

# Stop all containers
docker-compose down

# Remove volumes and restart
docker-compose down -v
docker-compose up --build
```

### Database connection errors

```bash
# Check PostgreSQL is running
docker-compose ps

# Check logs
docker-compose logs postgres-products
docker-compose logs postgres-inventory
```

### Redis connection errors

```bash
# Check Redis is running
docker-compose logs redis

# Test Redis connection
docker-compose exec redis redis-cli ping
```

### Service communication errors

```bash
# Check both services are running
docker-compose ps

# Check Inventory Service can reach Products Service
docker-compose exec inventory-service ping products-service
```

## 🧪 Testing

The project includes comprehensive testing at multiple levels:

### Quick Test Commands

```bash
# Run all unit tests
./run_tests.sh

# Run end-to-end tests
./test.sh

# Run unit tests only
make test-unit

# Run integration tests (requires services running)
make test-integration

# Generate coverage reports
make test-coverage
```

### Test Structure

- **Unit Tests**: Test individual components in isolation
  - `products-service/internal/models/product_test.go`
  - `products-service/internal/handlers/product_handler_test.go`
  - `inventory-service/internal/models/inventory_test.go`

- **Integration Tests**: Test with real databases and services
  - `products-service/tests/integration/products_integration_test.go`
  - `inventory-service/tests/integration/inventory_integration_test.go`

- **End-to-End Tests**: Test complete workflows
  - `test.sh` - 13 comprehensive test scenarios

### Coverage

Generate HTML coverage reports:
```bash
cd products-service && go test ./internal/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

📖 **For detailed testing documentation, see [TESTING.md](TESTING.md)**

## 🎓 Technologies Used

- **Language:** Go 1.21
- **Web Framework:** Gorilla Mux
- **Database:** PostgreSQL 15
- **Cache:** Redis 7
- **Containerization:** Docker & Docker Compose
- **Libraries:**
  - `github.com/lib/pq` - PostgreSQL driver
  - `github.com/redis/go-redis/v9` - Redis client
  - `github.com/google/uuid` - UUID generation
  - `github.com/gorilla/mux` - HTTP router

## 📝 Environment Variables

### Products Service
| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | - | PostgreSQL connection string |
| `REDIS_URL` | `redis://localhost:6379` | Redis connection URL |
| `PORT` | `8080` | HTTP server port |

### Inventory Service
| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | - | PostgreSQL connection string |
| `PRODUCTS_SERVICE_URL` | `http://localhost:8080` | Products Service URL |
| `REQUEST_TIMEOUT` | `5s` | HTTP request timeout |
| `PORT` | `8081` | HTTP server port |

## 🤝 Contributing

This is an assessment project, but improvements are welcome!

## 📄 License

MIT License

## 👨‍💻 Author

Created for Q Mart Engineering Team Assessment

---

**Made with ❤️ and Go**

For questions or issues, please create an issue in the repository.
