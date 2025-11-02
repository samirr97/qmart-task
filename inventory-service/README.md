# Inventory Service

Manages stock levels and communicates with Products Service.

## Features

- ✅ Inventory management (CRUD)
- ✅ Low stock alerts (< 10 items)
- ✅ Stock availability checking
- ✅ HTTP communication with Products Service
- ✅ 5-second timeout on all external calls
- ✅ Comprehensive error handling

## Technology Stack

- **Language:** Go 1.21
- **Database:** PostgreSQL 15
- **Port:** 8081
- **Communicates with:** Products Service (Port 8080)

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/inventory` | Add inventory for a product |
| GET | `/api/inventory/:productId` | Get stock for a product |
| PUT | `/api/inventory/:productId` | Update stock level |
| GET | `/api/inventory/low-stock` | Get low stock items |
| GET | `/api/inventory/check-availability` | Check availability |
| GET | `/api/health` | Health check |

## Data Model

```json
{
  "id": "uuid",
  "product_id": "uuid",
  "quantity": "integer",
  "warehouse_location": "string",
  "last_updated": "timestamp"
}
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `PRODUCTS_SERVICE_URL` | No | `http://localhost:8080` | Products Service URL |
| `REQUEST_TIMEOUT` | No | `5s` | HTTP request timeout |
| `PORT` | No | `8081` | HTTP server port |

## Running Locally

```bash
# Install dependencies
go mod download

# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventory_db?sslmode=disable"
export PRODUCTS_SERVICE_URL="http://localhost:8080"
export REQUEST_TIMEOUT="5s"
export PORT=8081

# Run the service
go run cmd/server/main.go
```

## Running with Docker

```bash
docker build -t inventory-service .
docker run -p 8081:8081 \
  -e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5433/inventory_db?sslmode=disable" \
  -e PRODUCTS_SERVICE_URL="http://products-service:8080" \
  inventory-service
```

## Microservices Communication

### Products Client Implementation

```go
type ProductsClient struct {
    baseURL    string
    httpClient *http.Client
}

func (c *ProductsClient) GetProduct(ctx context.Context, productID string) (*Product, error) {
    // Makes HTTP GET request with 5-second timeout
    // Handles: timeouts, connection errors, 404, 500
}
```

### Timeout Handling

All calls to Products Service use context with timeout:

```go
ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
defer cancel()

product, err := h.productsClient.GetProduct(ctx, productID)
```

### Error Scenarios

| Scenario | Status Code | Response |
|----------|-------------|----------|
| Product not found | 404 | `{"error": "...", "code": "PRODUCT_NOT_FOUND"}` |
| Service timeout | 503 | `{"error": "...", "code": "TIMEOUT"}` |
| Service unavailable | 503 | `{"error": "...", "code": "SERVICE_UNAVAILABLE"}` |
| Service error | 500 | `{"error": "...", "code": "PRODUCTS_SERVICE_ERROR"}` |

## Check Availability Flow

```
1. Client sends request with multiple products
2. For each product:
   a. Call Products Service to verify product exists (with 5s timeout)
   b. If product exists, check inventory in database
   c. Compare requested quantity with available stock
3. Return overall availability status
```

**Example Request:**
```json
{
  "items": [
    {"product_id": "uuid-1", "quantity": 5},
    {"product_id": "uuid-2", "quantity": 3}
  ]
}
```

**Example Response:**
```json
{
  "available": true,
  "items": [
    {
      "product_id": "uuid-1",
      "requested": 5,
      "available_stock": 100,
      "status": "available"
    },
    {
      "product_id": "uuid-2",
      "requested": 3,
      "available_stock": 50,
      "status": "available"
    }
  ]
}
```

## Database Schema

```sql
CREATE TABLE inventory (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL UNIQUE,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    warehouse_location VARCHAR(100) NOT NULL,
    last_updated TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_inventory_product_id ON inventory(product_id);
CREATE INDEX idx_inventory_quantity ON inventory(quantity);
```

## Testing

```bash
# Run tests
go test ./...

# Test with Products Service down
docker-compose stop products-service
# Make request - should return SERVICE_UNAVAILABLE
docker-compose start products-service
```

## Error Handling

The service never crashes - all errors are handled gracefully:

- Connection errors → SERVICE_UNAVAILABLE
- Timeouts → TIMEOUT
- Product not found → PRODUCT_NOT_FOUND
- Database errors → INTERNAL_ERROR

## Production Considerations

- ✅ Connection pooling enabled
- ✅ Request timeouts configured
- ✅ Health checks implemented
- ✅ Comprehensive logging
- ⚠️ Would add: Circuit breakers, retry logic, metrics
