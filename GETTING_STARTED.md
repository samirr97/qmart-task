# 🚀 Getting Started - Q Mart Microservices

Welcome! This guide will get you up and running in **under 2 minutes**.

## Prerequisites

Make sure you have installed:
- [Docker](https://www.docker.com/get-started) (with Docker Compose)
- `curl` (for testing - usually pre-installed)

## 🏃‍♂️ Quick Start (30 seconds)

### Step 1: Start Everything

```bash
docker-compose up --build
```

Wait for these messages:
```
products-service     | Products Service starting on port 8080
inventory-service    | Inventory Service starting on port 8081
```

### Step 2: Verify Services are Healthy

Open a new terminal and run:

```bash
curl http://localhost:8080/api/health
curl http://localhost:8081/api/health
```

Both should return:
```json
{"status":"healthy","database":"up",...}
```

✅ **You're ready!** Services are running.

## 🎯 Try It Out (2 minutes)

### Create Your First Product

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

**Copy the `id` from the response!**

### Add Inventory

Replace `YOUR_PRODUCT_ID` with the ID from above:

```bash
curl -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "YOUR_PRODUCT_ID",
    "quantity": 50,
    "warehouse_location": "A1"
  }'
```

### Check Availability (The Cool Part! 🎉)

This calls the Products Service from Inventory Service:

```bash
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "YOUR_PRODUCT_ID", "quantity": 5}
    ]
  }'
```

You should see:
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

## 🧪 Run Full Test Suite

```bash
./test.sh
```

This runs **13 automated tests** covering all features!

## 📚 Next Steps

### Learn More
- [Full Documentation](README.md) - Complete guide
- [Quick Start Guide](QUICKSTART.md) - Detailed quick start
- [API Examples](API_EXAMPLES.sh) - All API commands
- [Checklist](CHECKLIST.md) - What's implemented

### Using Makefile

```bash
make help          # Show all commands
make up            # Start services
make test          # Run tests
make logs          # View logs
make down          # Stop services
```

### Test Microservices Communication

```bash
# Stop Products Service
docker-compose stop products-service

# Try check-availability - should fail gracefully
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{"items": [{"product_id": "any-id", "quantity": 1}]}'

# Should return: SERVICE_UNAVAILABLE error

# Restart
docker-compose start products-service
```

## 🔍 Explore Features

### Products Service (Port 8080)
- Create, Read, Update, Delete products
- Advanced search with filters
- Bulk updates with goroutines
- Redis caching

### Inventory Service (Port 8081)
- Manage stock levels
- Low stock alerts
- Check availability
- Microservices communication

## 📁 Project Structure

```
qmart-task/
├── products-service/      # Product catalog service
├── inventory-service/     # Inventory management service
├── docker-compose.yml     # Run everything
├── test.sh               # Automated tests
├── Makefile              # Convenience commands
└── README.md             # Full documentation
```

## 🛠️ Development

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f products-service
docker-compose logs -f inventory-service
```

### Stop Everything

```bash
docker-compose down
```

### Clean Everything (including data)

```bash
docker-compose down -v
```

## ❓ Troubleshooting

### Port Already in Use?

```bash
# Find what's using the port
lsof -i :8080
lsof -i :8081

# Kill the process or stop docker containers
docker-compose down
```

### Services Won't Start?

```bash
# Clean and restart
docker-compose down -v
docker-compose up --build
```

### Database Connection Issues?

```bash
# Wait 10 seconds, then check logs
docker-compose logs postgres-products
docker-compose logs postgres-inventory
```

## 🎓 What You're Running

- **2 Go Microservices** (Products + Inventory)
- **2 PostgreSQL Databases** (Separate for each service)
- **1 Redis Cache** (For Products Service)
- **5 Docker Containers** (All orchestrated)
- **14 API Endpoints** (RESTful APIs)

## ✨ Key Features to Try

1. **Search Products** - Advanced filters
   ```bash
   curl "http://localhost:8080/api/products/search?category=electronics&min_price=500&max_price=2000"
   ```

2. **Bulk Updates** - Concurrent processing
   ```bash
   # See test.sh for example
   ```

3. **Low Stock Alerts** - Real-time monitoring
   ```bash
   curl http://localhost:8081/api/inventory/low-stock
   ```

4. **Service Communication** - Microservices in action
   ```bash
   # Check availability calls Products Service automatically
   ```

## 🚦 Health Checks

```bash
# Products Service
curl http://localhost:8080/api/health

# Inventory Service  
curl http://localhost:8081/api/health
```

## 📞 Need Help?

1. Check [README.md](README.md) - Full documentation
2. Check [QUICKSTART.md](QUICKSTART.md) - Detailed guide
3. Run `./API_EXAMPLES.sh` - See all commands
4. Run `make help` - See all make commands

## 🎉 You're All Set!

You now have a fully functional microservices platform running!

**Next:** Try the test suite with `./test.sh`

---

**Happy Coding! 🚀**
