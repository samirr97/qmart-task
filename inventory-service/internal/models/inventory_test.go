package models

import (
	"testing"
)

func TestInventoryValidation(t *testing.T) {
	tests := []struct {
		name      string
		inventory Inventory
		wantErr   bool
	}{
		{
			name: "valid inventory",
			inventory: Inventory{
				ProductID: "prod-123",
				Quantity:  100,
				Location:  "Warehouse A",
			},
			wantErr: false,
		},
		{
			name: "empty product ID",
			inventory: Inventory{
				ProductID: "",
				Quantity:  100,
				Location:  "Warehouse A",
			},
			wantErr: true,
		},
		{
			name: "negative quantity",
			inventory: Inventory{
				ProductID: "prod-123",
				Quantity:  -10,
				Location:  "Warehouse A",
			},
			wantErr: true,
		},
		{
			name: "empty location",
			inventory: Inventory{
				ProductID: "prod-123",
				Quantity:  100,
				Location:  "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.inventory.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestReservationValidation(t *testing.T) {
	tests := []struct {
		name        string
		reservation ReserveRequest
		wantErr     bool
	}{
		{
			name: "valid reservation",
			reservation: ReserveRequest{
				ProductID: "prod-123",
				Quantity:  5,
			},
			wantErr: false,
		},
		{
			name: "empty product ID",
			reservation: ReserveRequest{
				ProductID: "",
				Quantity:  5,
			},
			wantErr: true,
		},
		{
			name: "zero quantity",
			reservation: ReserveRequest{
				ProductID: "prod-123",
				Quantity:  0,
			},
			wantErr: true,
		},
		{
			name: "negative quantity",
			reservation: ReserveRequest{
				ProductID: "prod-123",
				Quantity:  -5,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.reservation.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
