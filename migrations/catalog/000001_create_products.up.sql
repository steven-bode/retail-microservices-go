-- Products Table
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY,
    sku VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    in_stock BOOLEAN NOT NULL DEFAULT FALSE,
    quantity INT NOT NULL DEFAULT 0,
    reserved_qty INT NOT NULL DEFAULT 0,
    warehouse_code VARCHAR(50),
    last_checked TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_in_stock ON products(in_stock);
CREATE INDEX idx_products_created_at ON products(created_at);

-- Comments
COMMENT ON TABLE products IS 'Produktkatalog mit Verfügbarkeit';
COMMENT ON COLUMN products.sku IS 'Stock Keeping Unit - eindeutige Produktnummer';
COMMENT ON COLUMN products.quantity IS 'Gesamtbestand im Lager';
COMMENT ON COLUMN products.reserved_qty IS 'Reservierter Bestand (z.B. im Checkout)';
COMMENT ON COLUMN products.warehouse_code IS 'Lagerstandort';
