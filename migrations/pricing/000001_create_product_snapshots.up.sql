-- Product Snapshots Table (Read Model)
-- Synchronisiert via Events aus catalog-service
CREATE TABLE IF NOT EXISTS product_snapshots (
    product_id UUID PRIMARY KEY,
    sku VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    base_price_amount BIGINT NOT NULL DEFAULT 0, -- In Cents
    base_price_currency VARCHAR(3) NOT NULL DEFAULT 'EUR',
    in_stock BOOLEAN NOT NULL DEFAULT FALSE,
    last_updated TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_product_snapshots_sku ON product_snapshots(sku);
CREATE INDEX idx_product_snapshots_category ON product_snapshots(category);
CREATE INDEX idx_product_snapshots_in_stock ON product_snapshots(in_stock);
CREATE INDEX idx_product_snapshots_last_updated ON product_snapshots(last_updated);

-- Comments
COMMENT ON TABLE product_snapshots IS 'Read Model für Produktdaten aus catalog-service';
COMMENT ON COLUMN product_snapshots.base_price_amount IS 'Basispreis in Cents (kleinste Währungseinheit)';
COMMENT ON COLUMN product_snapshots.base_price_currency IS 'Währung im ISO 4217 Format';
COMMENT ON COLUMN product_snapshots.last_updated IS 'Zeitstempel des letzten Event Updates';
