# Quick Start Guide

## ⚡ 3-Step Setup

### 1. Start the Services

```bash
docker-compose up --build
```

Wait for all services to start (~30 seconds). You should see:
```
products-service     | Products Service starting on port 8080
inventory-service    | Inventory Service starting on port 8081
```

### 2. Verify Everything is Running

```bash
# Check health
curl http://localhost:8080/api/health
curl http://localhost:8081/api/health
```

Both should return `{"status":"healthy",...}`

### 3. Run the Test Suite

```bash
./test.sh
```

This will automatically test all features!

## 🎯 Try the Key Features

### Create a Product

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "iPhone 15 Pro",
    "description": "Latest iPhone",
    "price": 999.99,
    "category": "electronics"
  }'
```

Copy the `id` from the response.

### Add Inventory

```bash
# Replace YOUR_PRODUCT_ID with the ID from above
curl -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "YOUR_PRODUCT_ID",
    "quantity": 50,
    "warehouse_location": "A1"
  }'
```

### Check Availability (Microservices Communication!)

```bash
# Replace YOUR_PRODUCT_ID
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "YOUR_PRODUCT_ID", "quantity": 5}
    ]
  }'
```

## 🧪 Test Service Communication

### Test Timeout Handling

```bash
# Stop Products Service
docker-compose stop products-service

# Try to check availability - should get SERVICE_UNAVAILABLE
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "any-id", "quantity": 1}
    ]
  }'

# Restart
docker-compose start products-service
```

## 📊 Useful Commands

```bash
# View logs
docker-compose logs -f

# Stop everything
docker-compose down

# Clean everything (including data)
docker-compose down -v

# Restart a service
docker-compose restart products-service
```

## 🎓 What to Explore

1. **Redis Caching** - Create a product, get it twice, check logs for cache hit
2. **Bulk Updates** - Use the bulk-update endpoint with 100 products
3. **Search** - Try different search filters and sorting
4. **Low Stock** - Create inventory with quantity < 10
5. **Error Handling** - Try invalid data, see the error messages

## 📝 Using Makefile

```bash
make help          # Show all available commands
make up            # Start all services
make test          # Run test suite
make logs          # View logs
make down          # Stop services
make health        # Check service health
```

## 🚀 Next Steps

- Read the full [README.md](README.md) for complete documentation
- Check [products-service/README.md](products-service/README.md) for Products Service details
- Check [inventory-service/README.md](inventory-service/README.md) for Inventory Service details
- Try the test scenarios in the main README

## ❓ Troubleshooting

**Services won't start?**
```bash
docker-compose down -v
docker-compose up --build
```

**Port conflicts?**
```bash
# Check what's using the ports
lsof -i :8080
lsof -i :8081
lsof -i :5432
```

**Can't connect to database?**
```bash
# Wait 10 seconds after starting, then check logs
docker-compose logs postgres-products
docker-compose logs postgres-inventory
```

---

**Questions?** Check the main README.md or create an issue!
