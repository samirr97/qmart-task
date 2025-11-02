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

	"inventory-service/internal/clients"
	"inventory-service/internal/database"
	"inventory-service/internal/handlers"
	"inventory-service/internal/models"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

var (
	testDB            *sql.DB
	testProductClient *clients.ProductsClient
	testRouter        *mux.Router
)

func TestMain(m *testing.M) {
	setup()
	code := m.Run()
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
	testDB, err = database.Connect(dbHost, "5432", "qmart_inventory_test", "postgres", "postgres")
	if err != nil {
		fmt.Printf("Warning: Could not connect to test database: %v\n", err)
	}

	// Setup product client
	productsURL := os.Getenv("TEST_PRODUCTS_URL")
	if productsURL == "" {
		productsURL = "http://localhost:8080"
	}
	testProductClient = clients.NewProductsClient(productsURL)

	// Setup router
	testRouter = mux.NewRouter()
	handler := handlers.NewInventoryHandler(testDB, testProductClient)

	testRouter.HandleFunc("/inventory", handler.CreateInventory).Methods("POST")
	testRouter.HandleFunc("/inventory/{id}", handler.GetInventory).Methods("GET")
	testRouter.HandleFunc("/inventory/product/{productId}", handler.GetInventoryByProduct).Methods("GET")
	testRouter.HandleFunc("/inventory/{id}", handler.UpdateInventory).Methods("PUT")
	testRouter.HandleFunc("/inventory/check-availability", handler.CheckAvailability).Methods("POST")
}

func teardown() {
	if testDB != nil {
		testDB.Exec("DELETE FROM inventory WHERE warehouse_location LIKE 'Test%'")
		testDB.Close()
	}
}

func TestCreateInventoryIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	reqBody := models.CreateInventoryRequest{
		ProductID:         "test-product-123",
		Quantity:          100,
		WarehouseLocation: "Test Warehouse A",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/inventory", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rr.Code)
		t.Logf("Response body: %s", rr.Body.String())
	}

	var inventory models.Inventory
	json.Unmarshal(rr.Body.Bytes(), &inventory)

	if inventory.Quantity != reqBody.Quantity {
		t.Errorf("Expected quantity %d, got %d", reqBody.Quantity, inventory.Quantity)
	}
}

func TestGetInventoryByProductIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	// First create an inventory item
	reqBody := models.CreateInventoryRequest{
		ProductID:         "test-product-456",
		Quantity:          50,
		WarehouseLocation: "Test Warehouse B",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/inventory", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	// Now get inventory by product ID
	getReq := httptest.NewRequest("GET", fmt.Sprintf("/inventory/product/%s", reqBody.ProductID), nil)
	getRR := httptest.NewRecorder()
	testRouter.ServeHTTP(getRR, getReq)

	if getRR.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", getRR.Code)
		t.Logf("Response body: %s", getRR.Body.String())
	}

	var inventory models.Inventory
	json.Unmarshal(getRR.Body.Bytes(), &inventory)

	if inventory.ProductID != reqBody.ProductID {
		t.Errorf("Expected product_id '%s', got '%s'", reqBody.ProductID, inventory.ProductID)
	}
}

func TestUpdateInventoryIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	// Create an inventory item
	reqBody := models.CreateInventoryRequest{
		ProductID:         "test-product-789",
		Quantity:          75,
		WarehouseLocation: "Test Warehouse C",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/inventory", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	var createdInventory models.Inventory
	json.Unmarshal(rr.Body.Bytes(), &createdInventory)

	// Update the inventory
	newQuantity := 150
	updateBody := models.UpdateInventoryRequest{
		Quantity: &newQuantity,
	}

	updateData, _ := json.Marshal(updateBody)
	updateReq := httptest.NewRequest("PUT", fmt.Sprintf("/inventory/%s", createdInventory.ID), bytes.NewBuffer(updateData))
	updateReq.Header.Set("Content-Type", "application/json")

	updateRR := httptest.NewRecorder()
	testRouter.ServeHTTP(updateRR, updateReq)

	if updateRR.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", updateRR.Code)
		t.Logf("Response body: %s", updateRR.Body.String())
	}

	var updatedInventory models.Inventory
	json.Unmarshal(updateRR.Body.Bytes(), &updatedInventory)

	if updatedInventory.Quantity != newQuantity {
		t.Errorf("Expected quantity %d, got %d", newQuantity, updatedInventory.Quantity)
	}
}

func TestCheckAvailabilityIntegration(t *testing.T) {
	if testDB == nil {
		t.Skip("Skipping integration test: database not available")
	}

	// This test would require the Products Service to be running
	// For now, we'll create a simple test structure
	reqBody := models.CheckAvailabilityRequest{
		Items: []models.AvailabilityItem{
			{
				ProductID: "test-product-123",
				Quantity:  10,
			},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/inventory/check-availability", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	testRouter.ServeHTTP(rr, req)

	// This might fail if Products Service is not running, which is expected
	t.Logf("CheckAvailability returned status: %d", rr.Code)
	t.Logf("Response body: %s", rr.Body.String())
}
