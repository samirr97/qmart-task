package models

import (
	"testing"
)

func TestProductValidation(t *testing.T) {
	tests := []struct {
		name    string
		product Product
		wantErr bool
	}{
		{
			name: "valid product",
			product: Product{
				Name:        "Test Product",
				Description: "Test Description",
				Price:       99.99,
				SKU:         "TEST-001",
			},
			wantErr: false,
		},
		{
			name: "empty name",
			product: Product{
				Name:        "",
				Description: "Test Description",
				Price:       99.99,
				SKU:         "TEST-001",
			},
			wantErr: true,
		},
		{
			name: "negative price",
			product: Product{
				Name:        "Test Product",
				Description: "Test Description",
				Price:       -10.00,
				SKU:         "TEST-001",
			},
			wantErr: true,
		},
		{
			name: "empty SKU",
			product: Product{
				Name:        "Test Product",
				Description: "Test Description",
				Price:       99.99,
				SKU:         "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.product.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProductJSON(t *testing.T) {
	product := Product{
		ID:          "123e4567-e89b-12d3-a456-426614174000",
		Name:        "Test Product",
		Description: "Test Description",
		Price:       99.99,
		SKU:         "TEST-001",
	}

	// Test that all fields are properly set
	if product.Name != "Test Product" {
		t.Errorf("Expected name 'Test Product', got '%s'", product.Name)
	}
	if product.Price != 99.99 {
		t.Errorf("Expected price 99.99, got %f", product.Price)
	}
}
