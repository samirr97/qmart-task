package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"inventory-service/internal/clients"
	"inventory-service/internal/database"
	"inventory-service/internal/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type InventoryHandler struct {
	db             *database.DB
	productsClient *clients.ProductsClient
}

func NewInventoryHandler(db *database.DB, productsClient *clients.ProductsClient) *InventoryHandler {
	return &InventoryHandler{
		db:             db,
		productsClient: productsClient,
	}
}

// Helper function to write JSON responses
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}

// Helper function to write error responses
func writeError(w http.ResponseWriter, status int, message, code string) {
	writeJSON(w, status, map[string]string{
		"error": message,
		"code":  code,
	})
}

// CreateInventory handles POST /api/inventory
func (h *InventoryHandler) CreateInventory(w http.ResponseWriter, r *http.Request) {
	var req models.CreateInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body", "INVALID_REQUEST")
		return
	}

	// Validation
	if req.ProductID == "" {
		writeError(w, http.StatusBadRequest, "Product ID is required", "VALIDATION_ERROR")
		return
	}
	if req.Quantity < 0 {
		writeError(w, http.StatusBadRequest, "Quantity must be non-negative", "VALIDATION_ERROR")
		return
	}
	if req.WarehouseLocation == "" {
		writeError(w, http.StatusBadRequest, "Warehouse location is required", "VALIDATION_ERROR")
		return
	}

	// Verify product exists by calling Products Service
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err := h.productsClient.GetProduct(ctx, req.ProductID)
	if err != nil {
		if serviceErr, ok := err.(*clients.ServiceError); ok {
			switch serviceErr.Code {
			case "PRODUCT_NOT_FOUND":
				writeError(w, http.StatusNotFound, serviceErr.Message, serviceErr.Code)
				return
			case "SERVICE_UNAVAILABLE", "TIMEOUT":
				writeError(w, http.StatusServiceUnavailable, serviceErr.Message, serviceErr.Code)
				return
			default:
				writeError(w, http.StatusInternalServerError, serviceErr.Message, serviceErr.Code)
				return
			}
		}
		writeError(w, http.StatusInternalServerError, "Failed to verify product", "INTERNAL_ERROR")
		return
	}

	inventory := models.Inventory{
		ID:                uuid.New().String(),
		ProductID:         req.ProductID,
		Quantity:          req.Quantity,
		WarehouseLocation: req.WarehouseLocation,
	}

	query := `
		INSERT INTO inventory (id, product_id, quantity, warehouse_location)
		VALUES ($1, $2, $3, $4)
		RETURNING last_updated
	`

	err = h.db.QueryRow(query, inventory.ID, inventory.ProductID, inventory.Quantity, inventory.WarehouseLocation).
		Scan(&inventory.LastUpdated)

	if err != nil {
		log.Printf("Error creating inventory: %v", err)
		// Check if it's a duplicate product_id error
		if err.Error() == "pq: duplicate key value violates unique constraint \"inventory_product_id_key\"" {
			writeError(w, http.StatusConflict, "Inventory already exists for this product", "DUPLICATE_ENTRY")
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to create inventory", "INTERNAL_ERROR")
		return
	}

	writeJSON(w, http.StatusCreated, inventory)
}

// GetInventory handles GET /api/inventory/:productId
func (h *InventoryHandler) GetInventory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	productID := vars["productId"]

	query := `
		SELECT id, product_id, quantity, warehouse_location, last_updated
		FROM inventory
		WHERE product_id = $1
	`

	var inventory models.Inventory
	err := h.db.QueryRow(query, productID).Scan(
		&inventory.ID,
		&inventory.ProductID,
		&inventory.Quantity,
		&inventory.WarehouseLocation,
		&inventory.LastUpdated,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Inventory not found for this product", "NOT_FOUND")
		return
	}
	if err != nil {
		log.Printf("Error fetching inventory: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to fetch inventory", "INTERNAL_ERROR")
		return
	}

	writeJSON(w, http.StatusOK, inventory)
}

// UpdateInventory handles PUT /api/inventory/:productId
func (h *InventoryHandler) UpdateInventory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	productID := vars["productId"]

	var req models.UpdateInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body", "INVALID_REQUEST")
		return
	}

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argPos := 1

	if req.Quantity != nil {
		if *req.Quantity < 0 {
			writeError(w, http.StatusBadRequest, "Quantity must be non-negative", "VALIDATION_ERROR")
			return
		}
		updates = append(updates, fmt.Sprintf("quantity = $%d", argPos))
		args = append(args, *req.Quantity)
		argPos++
	}

	if req.WarehouseLocation != nil {
		updates = append(updates, fmt.Sprintf("warehouse_location = $%d", argPos))
		args = append(args, *req.WarehouseLocation)
		argPos++
	}

	if len(updates) == 0 {
		writeError(w, http.StatusBadRequest, "No fields to update", "VALIDATION_ERROR")
		return
	}

	args = append(args, productID)
	query := fmt.Sprintf(`
		UPDATE inventory
		SET %s
		WHERE product_id = $%d
		RETURNING id, product_id, quantity, warehouse_location, last_updated
	`, joinStrings(updates, ", "), argPos)

	var inventory models.Inventory
	err := h.db.QueryRow(query, args...).Scan(
		&inventory.ID,
		&inventory.ProductID,
		&inventory.Quantity,
		&inventory.WarehouseLocation,
		&inventory.LastUpdated,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Inventory not found for this product", "NOT_FOUND")
		return
	}
	if err != nil {
		log.Printf("Error updating inventory: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to update inventory", "INTERNAL_ERROR")
		return
	}

	writeJSON(w, http.StatusOK, inventory)
}

// GetLowStock handles GET /api/inventory/low-stock
func (h *InventoryHandler) GetLowStock(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, product_id, quantity, warehouse_location, last_updated
		FROM inventory
		WHERE quantity < 10
		ORDER BY quantity ASC
	`

	rows, err := h.db.Query(query)
	if err != nil {
		log.Printf("Error fetching low stock items: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to fetch low stock items", "INTERNAL_ERROR")
		return
	}
	defer rows.Close()

	items := []models.Inventory{}
	for rows.Next() {
		var item models.Inventory
		err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Quantity,
			&item.WarehouseLocation,
			&item.LastUpdated,
		)
		if err != nil {
			log.Printf("Error scanning inventory: %v", err)
			continue
		}
		items = append(items, item)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"low_stock_items": items,
		"count":           len(items),
	})
}

// CheckAvailability handles GET /api/inventory/check-availability
func (h *InventoryHandler) CheckAvailability(w http.ResponseWriter, r *http.Request) {
	var req models.CheckAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body", "INVALID_REQUEST")
		return
	}

	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Items list is required", "VALIDATION_ERROR")
		return
	}

	response := models.CheckAvailabilityResponse{
		Available: true,
		Items:     make([]models.AvailabilityItemResult, 0, len(req.Items)),
	}

	for _, item := range req.Items {
		// Step 1: Verify product exists by calling Products Service
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		
		_, err := h.productsClient.GetProduct(ctx, item.ProductID)
		cancel()

		if err != nil {
			if serviceErr, ok := err.(*clients.ServiceError); ok {
				switch serviceErr.Code {
				case "PRODUCT_NOT_FOUND":
					response.Items = append(response.Items, models.AvailabilityItemResult{
						ProductID:      item.ProductID,
						Requested:      item.Quantity,
						AvailableStock: 0,
						Status:         "product_not_found",
					})
					response.Available = false
					continue
				case "SERVICE_UNAVAILABLE", "TIMEOUT":
					writeError(w, http.StatusServiceUnavailable, serviceErr.Message, serviceErr.Code)
					return
				default:
					writeError(w, http.StatusInternalServerError, "Failed to verify product", "INTERNAL_ERROR")
					return
				}
			}
			writeError(w, http.StatusInternalServerError, "Failed to verify product", "INTERNAL_ERROR")
			return
		}

		// Step 2: Check stock availability
		var availableStock int
		query := `SELECT quantity FROM inventory WHERE product_id = $1`
		err = h.db.QueryRow(query, item.ProductID).Scan(&availableStock)

		if err == sql.ErrNoRows {
			// No inventory record
			response.Items = append(response.Items, models.AvailabilityItemResult{
				ProductID:      item.ProductID,
				Requested:      item.Quantity,
				AvailableStock: 0,
				Status:         "insufficient_stock",
			})
			response.Available = false
			continue
		}

		if err != nil {
			log.Printf("Error checking stock for product %s: %v", item.ProductID, err)
			writeError(w, http.StatusInternalServerError, "Failed to check stock availability", "INTERNAL_ERROR")
			return
		}

		// Determine status
		status := "available"
		if availableStock < item.Quantity {
			status = "insufficient_stock"
			response.Available = false
		}

		response.Items = append(response.Items, models.AvailabilityItemResult{
			ProductID:      item.ProductID,
			Requested:      item.Quantity,
			AvailableStock: availableStock,
			Status:         status,
		})
	}

	writeJSON(w, http.StatusOK, response)
}

// HealthCheck handles GET /api/health
func (h *InventoryHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Check database
	if err := h.db.Ping(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "unhealthy",
			"database": "down",
		})
		return
	}

	// Check Products Service connectivity
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	// Try to call Products Service health endpoint
	req, err := http.NewRequestWithContext(ctx, "GET", h.productsClient.GetHealthURL(), nil)
	if err == nil {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			writeJSON(w, http.StatusOK, map[string]string{
				"status":           "healthy",
				"database":         "up",
				"products_service": "down",
			})
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":           "healthy",
		"database":         "up",
		"products_service": "up",
	})
}

// Helper functions
func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
