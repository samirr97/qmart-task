# Products Service

Manages the product catalog with Redis caching support.

## Features

- ✅ Full CRUD operations for products
- ✅ Advanced search with multiple filters
- ✅ Bulk update with goroutines (max 10 workers)
- ✅ Redis caching (5-minute TTL)
- ✅ Pagination support
- ✅ Health check endpoint

## Technology Stack

- **Language:** Go 1.21
- **Database:** PostgreSQL 15
- **Cache:** Redis 7
- **Port:** 8080

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/products` | Create a new product |
| GET | `/api/products/:id` | Get product by ID |
| GET | `/api/products` | List all products |
| PUT | `/api/products/:id` | Update a product |
| DELETE | `/api/products/:id` | Delete a product |
| GET | `/api/products/search` | Advanced search |
| POST | `/api/products/bulk-update` | Bulk update |
| GET | `/api/health` | Health check |

## Data Model

```json
{
  "id": "uuid",
  "name": "string",
  "description": "string",
  "price": "float64",
  "category": "string",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `REDIS_URL` | No | `redis://localhost:6379` | Redis connection URL |
| `PORT` | No | `8080` | HTTP server port |

## Running Locally

```bash
# Install dependencies
go mod download

# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/products_db?sslmode=disable"
export REDIS_URL="redis://localhost:6379"
export PORT=8080

# Run the service
go run cmd/server/main.go
```

## Running with Docker

```bash
docker build -t products-service .
docker run -p 8080:8080 \
  -e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5432/products_db?sslmode=disable" \
  -e REDIS_URL="redis://host.docker.internal:6379" \
  products-service
```

## Caching Strategy

- **Cache Keys:** `product:{id}`, `search:{params}`
- **TTL:** 5 minutes
- **Invalidation:** Automatic on create/update/delete
- **Pattern:** Cache-aside

## Database Schema

```sql
CREATE TABLE products (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL,
    category VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_products_name ON products(name);
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_price ON products(price);
```

## Bulk Update Implementation

Uses a worker pool pattern with goroutines:

```go
const maxWorkers = 10
jobs := make(chan BulkUpdateItem, len(req.Products))
results := make(chan bool, len(req.Products))

// Start worker pool
for i := 0; i < maxWorkers; i++ {
    wg.Add(1)
    go worker(jobs, results)
}
```

## Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```
