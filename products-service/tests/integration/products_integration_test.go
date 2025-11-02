package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"products-service/internal/cache"
	"products-service/internal/database"
	"products-service/internal/handlers"
	"products-service/internal/models"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

var (
	testDB     *sql.DB
	testCache  *cache.RedisCache
	testRouter *mux.Router
)

func TestMain(m *testing.M) {
	// Setup test database and cache
	setup()
	
	// Run tests
	code := m.Run()
	
	// Cleanup
	teardown()
	
	os.Exit(code)
}

func setup() {
	// Connect to test database
	dbHost := os.Getenv("TEST_DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	
	var err error
	testDB, err = database.Connect(dbHost, "5432", "qmart_products_test", "postgres", "postgres")
	if err != nil {
		fmt.Printf("Warning: Could not connect to test database: %v\n", err)
		// Continue anyway - some tests might work without DB
	}
	
	// Setup test cache
	redisHost := os.Getenv("TEST_REDIS_HOST")
	if redisHost == "" {
		redisHost = "localhost:6379"
	}
	
	testCache = cache.NewRedisCache(redisHost)
	
	// Setup router
	testRouter = mux.NewRouter()
	handler := handlers.NewProductHandler(testDB, testCache)
	
	testRouter.HandleFunc("/products", handler.CreateProduct).Methods("POST")
	testRouter.HandleFunc("/products/{id}", handler.GetProduct).Methods("GET")
	testRouter.HandleFunc("/products", handler.ListProducts).Methods("GET")
	testRouter.HandleFunc("/products/{id}", handler.UpdateProduct).Methods("PUT")
	testRouter.HandleFunc("/products/{id}", handler.DeleteProduct).Methods("DELETE")
	testRouter.HandleFunc("/products/search", handler.SearchProducts).Methods("GET")
}

func teardown() {
	if testDB != nil {
		// Clean up test data
		testDB.Exec("DELETE FROM products WHERE name LIKE 'Test%'")
		testDB.Close()
	}
}

func TestCreateProductIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	reqBody := models.CreateProductRequest{
		Name:        "Test Product Integration",
		Description: "Integration test product",
		Price:       149.99,
		Category:    "Testing",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rr.Code)
		t.Logf("Response body: %s", rr.Body.String())
	}

	var product models.Product
	json.Unmarshal(rr.Body.Bytes(), &product)
	
	if product.Name != reqBody.Name {
		t.Errorf("Expected name '%s', got '%s'", reqBody.Name, product.Name)
	}
}

func TestGetProductIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	// First create a product
	reqBody := models.CreateProductRequest{
		Name:        "Test Get Product",
		Description: "Product for get test",
		Price:       99.99,
		Category:    "Testing",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	var createdProduct models.Product
	json.Unmarshal(rr.Body.Bytes(), &createdProduct)

	// Now get the product
	getReq := httptest.NewRequest("GET", fmt.Sprintf("/products/%s", createdProduct.ID), nil)
	getRR := httptest.NewRecorder()
	testRouter.ServeHTTP(getRR, getReq)

	if getRR.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", getRR.Code)
	}

	var retrievedProduct models.Product
	json.Unmarshal(getRR.Body.Bytes(), &retrievedProduct)
	
	if retrievedProduct.ID != createdProduct.ID {
		t.Errorf("Expected ID '%s', got '%s'", createdProduct.ID, retrievedProduct.ID)
	}
}

func TestCacheIntegration(t *testing.T) {
	if testCache == nil {
		t.Skip("Skipping cache test: Redis not available")
	}

	key := "test:product:123"
	value := `{"id":"123","name":"Test"}`

	// Test Set
	err := testCache.Set(key, value, 5*time.Minute)
	if err != nil {
		t.Errorf("Failed to set cache: %v", err)
	}

	// Test Get
	retrieved, err := testCache.Get(key)
	if err != nil {
		t.Errorf("Failed to get from cache: %v", err)
	}
	
	if retrieved != value {
		t.Errorf("Expected '%s', got '%s'", value, retrieved)
	}

	// Test Delete
	err = testCache.Delete(key)
	if err != nil {
		t.Errorf("Failed to delete from cache: %v", err)
	}

	// Verify deletion
	retrieved, _ = testCache.Get(key)
	if retrieved != "" {
		t.Errorf("Expected empty string after deletion, got '%s'", retrieved)
	}
}

func TestListProductsIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	req := httptest.NewRequest("GET", "/products?page=1&limit=10", nil)
	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	var products []models.Product
	json.Unmarshal(rr.Body.Bytes(), &products)
	
	t.Logf("Retrieved %d products", len(products))
}
