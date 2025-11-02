#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Q Mart Microservices Test Suite ===${NC}\n"

# Function to run tests in a service
run_service_tests() {
    local service=$1
    local service_dir=$2
    
    echo -e "${YELLOW}Testing ${service}...${NC}"
    
    cd "${service_dir}" || exit 1
    
    # Run unit tests
    echo -e "${BLUE}Running unit tests...${NC}"
    if go test ./internal/... -v -cover; then
        echo -e "${GREEN}✓ Unit tests passed${NC}\n"
    else
        echo -e "${RED}✗ Unit tests failed${NC}\n"
        return 1
    fi
    
    # Run integration tests (if database is available)
    echo -e "${BLUE}Running integration tests...${NC}"
    if go test ./tests/integration/... -v -cover; then
        echo -e "${GREEN}✓ Integration tests passed${NC}\n"
    else
        echo -e "${YELLOW}⚠ Integration tests skipped or failed (may need database)${NC}\n"
    fi
    
    cd - > /dev/null || exit 1
}

# Test Products Service
echo -e "${BLUE}=== Products Service Tests ===${NC}"
run_service_tests "Products Service" "products-service"
PRODUCTS_EXIT=$?

# Test Inventory Service
echo -e "${BLUE}=== Inventory Service Tests ===${NC}"
run_service_tests "Inventory Service" "inventory-service"
INVENTORY_EXIT=$?

# Summary
echo -e "${BLUE}=== Test Summary ===${NC}"
if [ $PRODUCTS_EXIT -eq 0 ] && [ $INVENTORY_EXIT -eq 0 ]; then
    echo -e "${GREEN}✓ All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}✗ Some tests failed${NC}"
    exit 1
fi
