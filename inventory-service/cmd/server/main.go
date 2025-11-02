package main

import (
	"log"
	"net/http"
	"os"

	"inventory-service/internal/clients"
	"inventory-service/internal/database"
	"inventory-service/internal/handlers"
	"inventory-service/internal/middleware"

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

	// Initialize Products Service client
	productsClient := clients.NewProductsClient()

	// Initialize handlers
	inventoryHandler := handlers.NewInventoryHandler(db, productsClient)

	// Setup router
	r := mux.NewRouter()

	// Apply middleware
	r.Use(middleware.Logger)
	r.Use(middleware.CORS)
	r.Use(middleware.ContentTypeJSON)

	// Routes
	r.HandleFunc("/api/health", inventoryHandler.HealthCheck).Methods("GET")
	r.HandleFunc("/api/inventory", inventoryHandler.CreateInventory).Methods("POST")
	r.HandleFunc("/api/inventory/low-stock", inventoryHandler.GetLowStock).Methods("GET")
	r.HandleFunc("/api/inventory/check-availability", inventoryHandler.CheckAvailability).Methods("GET")
	r.HandleFunc("/api/inventory/{productId}", inventoryHandler.GetInventory).Methods("GET")
	r.HandleFunc("/api/inventory/{productId}", inventoryHandler.UpdateInventory).Methods("PUT")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Inventory Service starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
