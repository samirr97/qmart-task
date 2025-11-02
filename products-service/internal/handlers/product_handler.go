package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"products-service/internal/cache"
	"products-service/internal/database"
	"products-service/internal/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type ProductHandler struct {
	db    *database.DB
	cache *cache.Cache
}

func NewProductHandler(db *database.DB, cache *cache.Cache) *ProductHandler {
	return &ProductHandler{
		db:    db,
		cache: cache,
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
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// CreateProduct handles POST /api/products
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validation
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Product name is required")
		return
	}
	if req.Price < 0 {
		writeError(w, http.StatusBadRequest, "Price must be non-negative")
		return
	}
	if req.Category == "" {
		writeError(w, http.StatusBadRequest, "Category is required")
		return
	}

	product := models.Product{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
	}

	query := `
		INSERT INTO products (id, name, description, price, category)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at, updated_at
	`

	err := h.db.QueryRow(query, product.ID, product.Name, product.Description, product.Price, product.Category).
		Scan(&product.CreatedAt, &product.UpdatedAt)

	if err != nil {
		log.Printf("Error creating product: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	// Invalidate search cache when new product is created
	go h.cache.DeletePattern(context.Background(), "search:*")

	writeJSON(w, http.StatusCreated, product)
}

// GetProduct handles GET /api/products/:id
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Try to get from cache first
	cacheKey := fmt.Sprintf("product:%s", id)
	var product models.Product

	err := h.cache.Get(r.Context(), cacheKey, &product)
	if err == nil {
		// Cache hit
		writeJSON(w, http.StatusOK, product)
		return
	}

	// Cache miss - get from database
	query := `
		SELECT id, name, description, price, category, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	err = h.db.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Category,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Product not found")
		return
	}
	if err != nil {
		log.Printf("Error fetching product: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to fetch product")
		return
	}

	// Cache the result
	go h.cache.Set(context.Background(), cacheKey, product)

	writeJSON(w, http.StatusOK, product)
}

// ListProducts handles GET /api/products
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	page := 1
	limit := 20

	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := (page - 1) * limit

	query := `
		SELECT id, name, description, price, category, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := h.db.Query(query, limit, offset)
	if err != nil {
		log.Printf("Error listing products: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to list products")
		return
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Category,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			log.Printf("Error scanning product: %v", err)
			continue
		}
		products = append(products, product)
	}

	response := map[string]interface{}{
		"products": products,
		"page":     page,
		"limit":    limit,
	}

	writeJSON(w, http.StatusOK, response)
}

// UpdateProduct handles PUT /api/products/:id
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req models.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argPos := 1

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argPos))
		args = append(args, *req.Name)
		argPos++
	}
	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *req.Description)
		argPos++
	}
	if req.Price != nil {
		if *req.Price < 0 {
			writeError(w, http.StatusBadRequest, "Price must be non-negative")
			return
		}
		updates = append(updates, fmt.Sprintf("price = $%d", argPos))
		args = append(args, *req.Price)
		argPos++
	}
	if req.Category != nil {
		updates = append(updates, fmt.Sprintf("category = $%d", argPos))
		args = append(args, *req.Category)
		argPos++
	}

	if len(updates) == 0 {
		writeError(w, http.StatusBadRequest, "No fields to update")
		return
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE products
		SET %s
		WHERE id = $%d
		RETURNING id, name, description, price, category, created_at, updated_at
	`, joinStrings(updates, ", "), argPos)

	var product models.Product
	err := h.db.QueryRow(query, args...).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Category,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Product not found")
		return
	}
	if err != nil {
		log.Printf("Error updating product: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%s", id)
	go func() {
		h.cache.Delete(context.Background(), cacheKey)
		h.cache.DeletePattern(context.Background(), "search:*")
	}()

	writeJSON(w, http.StatusOK, product)
}

// DeleteProduct handles DELETE /api/products/:id
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	query := `DELETE FROM products WHERE id = $1`
	result, err := h.db.Exec(query, id)
	if err != nil {
		log.Printf("Error deleting product: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	if rowsAffected == 0 {
		writeError(w, http.StatusNotFound, "Product not found")
		return
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%s", id)
	go func() {
		h.cache.Delete(context.Background(), cacheKey)
		h.cache.DeletePattern(context.Background(), "search:*")
	}()

	writeJSON(w, http.StatusOK, map[string]string{"message": "Product deleted successfully"})
}

// SearchProducts handles GET /api/products/search
func (h *ProductHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	params := models.SearchParams{
		Query:    r.URL.Query().Get("q"),
		Category: r.URL.Query().Get("category"),
		Sort:     r.URL.Query().Get("sort"),
		Page:     1,
		Limit:    20,
	}

	if minPrice := r.URL.Query().Get("min_price"); minPrice != "" {
		if val, err := strconv.ParseFloat(minPrice, 64); err == nil {
			params.MinPrice = &val
		}
	}

	if maxPrice := r.URL.Query().Get("max_price"); maxPrice != "" {
		if val, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			params.MaxPrice = &val
		}
	}

	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			params.Page = parsed
		}
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			params.Limit = parsed
		}
	}

	// Try cache first
	cacheKey := fmt.Sprintf("search:%s:%s:%.2f:%.2f:%s:%d:%d",
		params.Query, params.Category,
		getFloatVal(params.MinPrice), getFloatVal(params.MaxPrice),
		params.Sort, params.Page, params.Limit)

	var products []models.Product
	if err := h.cache.Get(r.Context(), cacheKey, &products); err == nil {
		response := map[string]interface{}{
			"products": products,
			"page":     params.Page,
			"limit":    params.Limit,
		}
		writeJSON(w, http.StatusOK, response)
		return
	}

	// Build query
	query := `SELECT id, name, description, price, category, created_at, updated_at FROM products WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if params.Query != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argPos)
		args = append(args, "%"+params.Query+"%")
		argPos++
	}

	if params.Category != "" {
		query += fmt.Sprintf(" AND category = $%d", argPos)
		args = append(args, params.Category)
		argPos++
	}

	if params.MinPrice != nil {
		query += fmt.Sprintf(" AND price >= $%d", argPos)
		args = append(args, *params.MinPrice)
		argPos++
	}

	if params.MaxPrice != nil {
		query += fmt.Sprintf(" AND price <= $%d", argPos)
		args = append(args, *params.MaxPrice)
		argPos++
	}

	// Sorting
	switch params.Sort {
	case "price":
		query += " ORDER BY price ASC"
	case "-price":
		query += " ORDER BY price DESC"
	case "name":
		query += " ORDER BY name ASC"
	case "-name":
		query += " ORDER BY name DESC"
	default:
		query += " ORDER BY created_at DESC"
	}

	offset := (params.Page - 1) * params.Limit
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argPos, argPos+1)
	args = append(args, params.Limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		log.Printf("Error searching products: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to search products")
		return
	}
	defer rows.Close()

	products = []models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Category,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			log.Printf("Error scanning product: %v", err)
			continue
		}
		products = append(products, product)
	}

	// Cache the results
	go h.cache.Set(context.Background(), cacheKey, products)

	response := map[string]interface{}{
		"products": products,
		"page":     params.Page,
		"limit":    params.Limit,
	}

	writeJSON(w, http.StatusOK, response)
}

// BulkUpdateProducts handles POST /api/products/bulk-update with goroutines
func (h *ProductHandler) BulkUpdateProducts(w http.ResponseWriter, r *http.Request) {
	var req models.BulkUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.Products) == 0 {
		writeError(w, http.StatusBadRequest, "No products to update")
		return
	}

	// Worker pool with max 10 workers
	const maxWorkers = 10
	workers := maxWorkers
	if len(req.Products) < maxWorkers {
		workers = len(req.Products)
	}

	jobs := make(chan models.BulkUpdateItem, len(req.Products))
	results := make(chan bool, len(req.Products))

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				success := h.updateSingleProduct(item)
				results <- success
			}
		}()
	}

	// Send jobs
	for _, product := range req.Products {
		jobs <- product
	}
	close(jobs)

	// Wait for all workers to complete
	wg.Wait()
	close(results)

	// Count results
	succeeded := 0
	failed := 0
	for success := range results {
		if success {
			succeeded++
		} else {
			failed++
		}
	}

	// Invalidate cache after bulk update
	go h.cache.DeletePattern(context.Background(), "product:*")
	go h.cache.DeletePattern(context.Background(), "search:*")

	response := models.BulkUpdateResponse{
		Total:     len(req.Products),
		Succeeded: succeeded,
		Failed:    failed,
	}

	writeJSON(w, http.StatusOK, response)
}

// updateSingleProduct is a helper function for bulk updates
func (h *ProductHandler) updateSingleProduct(item models.BulkUpdateItem) bool {
	if item.Price == nil {
		return false
	}

	if *item.Price < 0 {
		return false
	}

	query := `UPDATE products SET price = $1 WHERE id = $2`
	result, err := h.db.Exec(query, *item.Price, item.ID)
	if err != nil {
		log.Printf("Error updating product %s: %v", item.ID, err)
		return false
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil || rowsAffected == 0 {
		return false
	}

	return true
}

// HealthCheck handles GET /api/health
func (h *ProductHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Check database
	if err := h.db.Ping(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "unhealthy",
			"database": "down",
		})
		return
	}

	// Check Redis
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.cache.Get(ctx, "health-check", nil); err != nil && err.Error() != "key not found" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "unhealthy",
			"redis":  "down",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "healthy",
		"database": "up",
		"redis":    "up",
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

func getFloatVal(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}
