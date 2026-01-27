package domain

import (
	"testing"
)

func TestNewProduct(t *testing.T) {
	tests := []struct {
		name        string
		sku         string
		productName string
		description string
		category    string
		wantErr     bool
		expectedErr error
	}{
		{
			name:        "valid product",
			sku:         "TEST-SKU-001",
			productName: "Test Product",
			description: "Test Description",
			category:    "Electronics",
			wantErr:     false,
		},
		{
			name:        "empty SKU",
			sku:         "",
			productName: "Test Product",
			description: "Test Description",
			category:    "Electronics",
			wantErr:     true,
			expectedErr: ErrInvalidSKU,
		},
		{
			name:        "empty name",
			sku:         "TEST-SKU-001",
			productName: "",
			description: "Test Description",
			category:    "Electronics",
			wantErr:     true,
			expectedErr: ErrInvalidName,
		},
		{
			name:        "empty category",
			sku:         "TEST-SKU-001",
			productName: "Test Product",
			description: "Test Description",
			category:    "",
			wantErr:     true,
			expectedErr: ErrInvalidCategory,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := NewProduct(tt.sku, tt.productName, tt.description, tt.category)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewProduct() expected error but got nil")
				}
				if tt.expectedErr != nil && err != tt.expectedErr {
					t.Errorf("NewProduct() error = %v, want %v", err, tt.expectedErr)
				}
				return
			}

			if err != nil {
				t.Errorf("NewProduct() unexpected error = %v", err)
				return
			}

			if product.SKU != tt.sku {
				t.Errorf("Product.SKU = %v, want %v", product.SKU, tt.sku)
			}
			if product.Name != tt.productName {
				t.Errorf("Product.Name = %v, want %v", product.Name, tt.productName)
			}
			if product.Category != tt.category {
				t.Errorf("Product.Category = %v, want %v", product.Category, tt.category)
			}
			if product.Availability.InStock {
				t.Error("Product.Availability.InStock should be false for new product")
			}
			if product.Availability.Quantity != 0 {
				t.Errorf("Product.Availability.Quantity = %v, want 0", product.Availability.Quantity)
			}
		})
	}
}

func TestProduct_UpdateAvailability(t *testing.T) {
	product, _ := NewProduct("SKU-001", "Test Product", "Description", "Category")

	tests := []struct {
		name          string
		quantity      int
		warehouseCode string
		wantErr       bool
		expectedErr   error
		checkInStock  bool
	}{
		{
			name:          "update to 10 items",
			quantity:      10,
			warehouseCode: "WH-001",
			wantErr:       false,
			checkInStock:  true,
		},
		{
			name:          "update to 0 items",
			quantity:      0,
			warehouseCode: "WH-001",
			wantErr:       false,
			checkInStock:  false,
		},
		{
			name:          "negative quantity",
			quantity:      -5,
			warehouseCode: "WH-001",
			wantErr:       true,
			expectedErr:   ErrNegativeQuantity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := product.UpdateAvailability(tt.quantity, tt.warehouseCode)

			if tt.wantErr {
				if err == nil {
					t.Error("UpdateAvailability() expected error but got nil")
				}
				if tt.expectedErr != nil && err != tt.expectedErr {
					t.Errorf("UpdateAvailability() error = %v, want %v", err, tt.expectedErr)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateAvailability() unexpected error = %v", err)
				return
			}

			if product.Availability.Quantity != tt.quantity {
				t.Errorf("Availability.Quantity = %v, want %v", product.Availability.Quantity, tt.quantity)
			}
			if product.Availability.InStock != tt.checkInStock {
				t.Errorf("Availability.InStock = %v, want %v", product.Availability.InStock, tt.checkInStock)
			}
			if product.Availability.WarehouseCode != tt.warehouseCode {
				t.Errorf("Availability.WarehouseCode = %v, want %v", product.Availability.WarehouseCode, tt.warehouseCode)
			}
		})
	}
}

func TestProduct_ReserveStock(t *testing.T) {
	product, _ := NewProduct("SKU-001", "Test Product", "Description", "Category")
	_ = product.UpdateAvailability(10, "WH-001")

	tests := []struct {
		name             string
		quantity         int
		wantErr          bool
		expectedErr      error
		expectedReserved int
	}{
		{
			name:             "reserve 5 items",
			quantity:         5,
			wantErr:          false,
			expectedReserved: 5,
		},
		{
			name:             "reserve another 3 items",
			quantity:         3,
			wantErr:          false,
			expectedReserved: 8,
		},
		{
			name:             "try to reserve more than available",
			quantity:         10,
			wantErr:          true,
			expectedErr:      ErrInsufficientStock,
			expectedReserved: 8, // should remain unchanged
		},
		{
			name:             "negative quantity",
			quantity:         -1,
			wantErr:          true,
			expectedErr:      ErrNegativeQuantity,
			expectedReserved: 8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := product.ReserveStock(tt.quantity)

			if tt.wantErr {
				if err == nil {
					t.Error("ReserveStock() expected error but got nil")
				}
				if tt.expectedErr != nil && err != tt.expectedErr {
					t.Errorf("ReserveStock() error = %v, want %v", err, tt.expectedErr)
				}
			} else if err != nil {
				t.Errorf("ReserveStock() unexpected error = %v", err)
			}

			if product.Availability.ReservedQty != tt.expectedReserved {
				t.Errorf("ReservedQty = %v, want %v", product.Availability.ReservedQty, tt.expectedReserved)
			}
		})
	}
}

func TestProduct_AvailableQuantity(t *testing.T) {
	product, _ := NewProduct("SKU-001", "Test Product", "Description", "Category")
	_ = product.UpdateAvailability(10, "WH-001")
	_ = product.ReserveStock(3)

	available := product.AvailableQuantity()
	expected := 7 // 10 - 3

	if available != expected {
		t.Errorf("AvailableQuantity() = %v, want %v", available, expected)
	}
}

func TestProduct_IsAvailable(t *testing.T) {
	tests := []struct {
		name          string
		quantity      int
		reserved      int
		wantAvailable bool
	}{
		{
			name:          "stock available",
			quantity:      10,
			reserved:      5,
			wantAvailable: true,
		},
		{
			name:          "all reserved",
			quantity:      10,
			reserved:      10,
			wantAvailable: false,
		},
		{
			name:          "no stock",
			quantity:      0,
			reserved:      0,
			wantAvailable: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, _ := NewProduct("SKU-001", "Test Product", "Description", "Category")
			_ = product.UpdateAvailability(tt.quantity, "WH-001")
			if tt.reserved > 0 {
				_ = product.ReserveStock(tt.reserved)
			}

			if got := product.IsAvailable(); got != tt.wantAvailable {
				t.Errorf("IsAvailable() = %v, want %v", got, tt.wantAvailable)
			}
		})
	}
}
