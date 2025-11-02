package main

import (
	"log"
	"net/http"
	"os"

	"products-service/internal/cache"
	"products-service/internal/database"
	"products-service/internal/handlers"
	"products-service/internal/middleware"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize database
	db, err := database.NewDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis cache
	redisCache, err := cache.NewCache()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisCache.Close()

	// Initialize handlers
	productHandler := handlers.NewProductHandler(db, redisCache)

	// Setup router
	r := mux.NewRouter()

	// Apply middleware
	r.Use(middleware.Logger)
	r.Use(middleware.CORS)
	r.Use(middleware.ContentTypeJSON)

	// Routes
	r.HandleFunc("/api/health", productHandler.HealthCheck).Methods("GET")
	r.HandleFunc("/api/products", productHandler.CreateProduct).Methods("POST")
	r.HandleFunc("/api/products", productHandler.ListProducts).Methods("GET")
	r.HandleFunc("/api/products/search", productHandler.SearchProducts).Methods("GET")
	r.HandleFunc("/api/products/bulk-update", productHandler.BulkUpdateProducts).Methods("POST")
	r.HandleFunc("/api/products/{id}", productHandler.GetProduct).Methods("GET")
	r.HandleFunc("/api/products/{id}", productHandler.UpdateProduct).Methods("PUT")
	r.HandleFunc("/api/products/{id}", productHandler.DeleteProduct).Methods("DELETE")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Products Service starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
