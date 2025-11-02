package models

import (
	"errors"
	"time"
)

type Inventory struct {
	ID                string    `json:"id"`
	ProductID         string    `json:"product_id"`
	Quantity          int       `json:"quantity"`
	Location          string    `json:"location"`
	WarehouseLocation string    `json:"warehouse_location"`
	LastUpdated       time.Time `json:"last_updated"`
}

// Validate validates the inventory fields
func (i *Inventory) Validate() error {
	if i.ProductID == "" {
		return errors.New("product_id is required")
	}
	if i.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}
	location := i.Location
	if location == "" {
		location = i.WarehouseLocation
	}
	if location == "" {
		return errors.New("location is required")
	}
	return nil
}

type ReserveRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// Validate validates the reserve request
func (r *ReserveRequest) Validate() error {
	if r.ProductID == "" {
		return errors.New("product_id is required")
	}
	if r.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}
	return nil
}

type CreateInventoryRequest struct {
	ProductID         string `json:"product_id"`
	Quantity          int    `json:"quantity"`
	WarehouseLocation string `json:"warehouse_location"`
}

type UpdateInventoryRequest struct {
	Quantity          *int    `json:"quantity,omitempty"`
	WarehouseLocation *string `json:"warehouse_location,omitempty"`
}

type CheckAvailabilityRequest struct {
	Items []AvailabilityItem `json:"items"`
}

type AvailabilityItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type CheckAvailabilityResponse struct {
	Available bool                   `json:"available"`
	Items     []AvailabilityItemResult `json:"items"`
}

type AvailabilityItemResult struct {
	ProductID      string `json:"product_id"`
	Requested      int    `json:"requested"`
	AvailableStock int    `json:"available_stock"`
	Status         string `json:"status"` // "available" or "insufficient_stock"
}

// Product model for communication with Products Service
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
}
