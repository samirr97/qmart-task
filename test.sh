#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "========================================="
echo "Q Mart Microservices Test Suite"
echo "========================================="
echo ""

# Wait for services to be ready
echo -e "${YELLOW}Waiting for services to be ready...${NC}"
sleep 5

# Test 1: Health Checks
echo -e "\n${YELLOW}Test 1: Health Checks${NC}"
echo "Testing Products Service..."
if curl -s http://localhost:8080/api/health | grep -q "healthy"; then
    echo -e "${GREEN}✓ Products Service is healthy${NC}"
else
    echo -e "${RED}✗ Products Service health check failed${NC}"
fi

echo "Testing Inventory Service..."
if curl -s http://localhost:8081/api/health | grep -q "healthy"; then
    echo -e "${GREEN}✓ Inventory Service is healthy${NC}"
else
    echo -e "${RED}✗ Inventory Service health check failed${NC}"
fi

# Test 2: Create Product
echo -e "\n${YELLOW}Test 2: Create Product${NC}"
PRODUCT_RESPONSE=$(curl -s -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Laptop",
    "description": "High performance laptop",
    "price": 1299.99,
    "category": "electronics"
  }')

PRODUCT_ID=$(echo $PRODUCT_RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -n "$PRODUCT_ID" ]; then
    echo -e "${GREEN}✓ Product created with ID: $PRODUCT_ID${NC}"
else
    echo -e "${RED}✗ Failed to create product${NC}"
    echo $PRODUCT_RESPONSE
    exit 1
fi

# Test 3: Get Product
echo -e "\n${YELLOW}Test 3: Get Product${NC}"
if curl -s http://localhost:8080/api/products/$PRODUCT_ID | grep -q "Test Laptop"; then
    echo -e "${GREEN}✓ Product retrieved successfully${NC}"
else
    echo -e "${RED}✗ Failed to retrieve product${NC}"
fi

# Test 4: Search Products
echo -e "\n${YELLOW}Test 4: Search Products${NC}"
if curl -s "http://localhost:8080/api/products/search?q=laptop&category=electronics" | grep -q "Test Laptop"; then
    echo -e "${GREEN}✓ Product search working${NC}"
else
    echo -e "${RED}✗ Product search failed${NC}"
fi

# Test 5: Add Inventory
echo -e "\n${YELLOW}Test 5: Add Inventory${NC}"
INVENTORY_RESPONSE=$(curl -s -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d "{
    \"product_id\": \"$PRODUCT_ID\",
    \"quantity\": 100,
    \"warehouse_location\": \"A1-Shelf-5\"
  }")

if echo $INVENTORY_RESPONSE | grep -q "$PRODUCT_ID"; then
    echo -e "${GREEN}✓ Inventory added successfully${NC}"
else
    echo -e "${RED}✗ Failed to add inventory${NC}"
    echo $INVENTORY_RESPONSE
fi

# Test 6: Check Availability (Happy Path)
echo -e "\n${YELLOW}Test 6: Check Availability (Sufficient Stock)${NC}"
AVAILABILITY_RESPONSE=$(curl -s -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d "{
    \"items\": [
      {\"product_id\": \"$PRODUCT_ID\", \"quantity\": 5}
    ]
  }")

if echo $AVAILABILITY_RESPONSE | grep -q '"available":true' && echo $AVAILABILITY_RESPONSE | grep -q '"status":"available"'; then
    echo -e "${GREEN}✓ Availability check passed (sufficient stock)${NC}"
else
    echo -e "${RED}✗ Availability check failed${NC}"
    echo $AVAILABILITY_RESPONSE
fi

# Test 7: Check Availability (Insufficient Stock)
echo -e "\n${YELLOW}Test 7: Check Availability (Insufficient Stock)${NC}"
AVAILABILITY_RESPONSE=$(curl -s -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d "{
    \"items\": [
      {\"product_id\": \"$PRODUCT_ID\", \"quantity\": 500}
    ]
  }")

if echo $AVAILABILITY_RESPONSE | grep -q '"available":false' && echo $AVAILABILITY_RESPONSE | grep -q '"status":"insufficient_stock"'; then
    echo -e "${GREEN}✓ Availability check correctly reports insufficient stock${NC}"
else
    echo -e "${RED}✗ Insufficient stock check failed${NC}"
    echo $AVAILABILITY_RESPONSE
fi

# Test 8: Product Not Found
echo -e "\n${YELLOW}Test 8: Product Not Found${NC}"
FAKE_ID="00000000-0000-0000-0000-000000000000"
AVAILABILITY_RESPONSE=$(curl -s -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d "{
    \"items\": [
      {\"product_id\": \"$FAKE_ID\", \"quantity\": 5}
    ]
  }")

if echo $AVAILABILITY_RESPONSE | grep -q '"status":"product_not_found"'; then
    echo -e "${GREEN}✓ Correctly handles non-existent product${NC}"
else
    echo -e "${RED}✗ Product not found handling failed${NC}"
    echo $AVAILABILITY_RESPONSE
fi

# Test 9: Update Product
echo -e "\n${YELLOW}Test 9: Update Product${NC}"
UPDATE_RESPONSE=$(curl -s -X PUT http://localhost:8080/api/products/$PRODUCT_ID \
  -H "Content-Type: application/json" \
  -d '{
    "price": 1199.99
  }')

if echo $UPDATE_RESPONSE | grep -q '"price":1199.99'; then
    echo -e "${GREEN}✓ Product updated successfully${NC}"
else
    echo -e "${RED}✗ Product update failed${NC}"
    echo $UPDATE_RESPONSE
fi

# Test 10: Update Inventory
echo -e "\n${YELLOW}Test 10: Update Inventory${NC}"
UPDATE_INVENTORY=$(curl -s -X PUT http://localhost:8081/api/inventory/$PRODUCT_ID \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 75
  }')

if echo $UPDATE_INVENTORY | grep -q '"quantity":75'; then
    echo -e "${GREEN}✓ Inventory updated successfully${NC}"
else
    echo -e "${RED}✗ Inventory update failed${NC}"
    echo $UPDATE_INVENTORY
fi

# Test 11: Bulk Update
echo -e "\n${YELLOW}Test 11: Bulk Update Products${NC}"

# First create a second product
PRODUCT2_RESPONSE=$(curl -s -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Phone",
    "description": "Smartphone",
    "price": 899.99,
    "category": "electronics"
  }')

PRODUCT_ID_2=$(echo $PRODUCT2_RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)

# Perform bulk update
BULK_RESPONSE=$(curl -s -X POST http://localhost:8080/api/products/bulk-update \
  -H "Content-Type: application/json" \
  -d "{
    \"products\": [
      {\"id\": \"$PRODUCT_ID\", \"price\": 999.99},
      {\"id\": \"$PRODUCT_ID_2\", \"price\": 799.99}
    ]
  }")

if echo $BULK_RESPONSE | grep -q '"succeeded":2'; then
    echo -e "${GREEN}✓ Bulk update successful${NC}"
else
    echo -e "${RED}✗ Bulk update failed${NC}"
    echo $BULK_RESPONSE
fi

# Test 12: Low Stock
echo -e "\n${YELLOW}Test 12: Low Stock Alert${NC}"

# Create product with low stock
LOW_STOCK_PRODUCT=$(curl -s -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Low Stock Item",
    "description": "Test item",
    "price": 49.99,
    "category": "test"
  }')

LOW_STOCK_ID=$(echo $LOW_STOCK_PRODUCT | grep -o '"id":"[^"]*' | cut -d'"' -f4)

# Add inventory with low quantity
curl -s -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d "{
    \"product_id\": \"$LOW_STOCK_ID\",
    \"quantity\": 5,
    \"warehouse_location\": \"B1\"
  }" > /dev/null

# Check low stock endpoint
LOW_STOCK_RESPONSE=$(curl -s http://localhost:8081/api/inventory/low-stock)

if echo $LOW_STOCK_RESPONSE | grep -q "$LOW_STOCK_ID"; then
    echo -e "${GREEN}✓ Low stock detection working${NC}"
else
    echo -e "${RED}✗ Low stock detection failed${NC}"
    echo $LOW_STOCK_RESPONSE
fi

# Test 13: Pagination
echo -e "\n${YELLOW}Test 13: Pagination${NC}"
PAGINATION_RESPONSE=$(curl -s "http://localhost:8080/api/products?page=1&limit=2")

if echo $PAGINATION_RESPONSE | grep -q '"page":1' && echo $PAGINATION_RESPONSE | grep -q '"limit":2'; then
    echo -e "${GREEN}✓ Pagination working${NC}"
else
    echo -e "${RED}✗ Pagination failed${NC}"
fi

# Summary
echo -e "\n========================================="
echo -e "${GREEN}Test Suite Completed!${NC}"
echo "========================================="
echo ""
echo "All core functionality has been tested:"
echo "  ✓ Health checks"
echo "  ✓ Product CRUD operations"
echo "  ✓ Inventory CRUD operations"
echo "  ✓ Search functionality"
echo "  ✓ Availability checking"
echo "  ✓ Bulk updates with goroutines"
echo "  ✓ Low stock alerts"
echo "  ✓ Pagination"
echo "  ✓ Service-to-service communication"
echo ""
echo "For manual testing of service failure scenarios:"
echo "  1. Stop Products Service: docker-compose stop products-service"
echo "  2. Test availability check - should return SERVICE_UNAVAILABLE"
echo "  3. Restart: docker-compose start products-service"
echo ""
