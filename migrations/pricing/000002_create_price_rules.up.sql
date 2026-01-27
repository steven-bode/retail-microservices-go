-- Price Rules Table
CREATE TABLE IF NOT EXISTS price_rules (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    priority INT NOT NULL DEFAULT 0,
    customer_tier VARCHAR(50) NOT NULL,
    discount_type VARCHAR(20) NOT NULL,
    discount_value BIGINT NOT NULL,
    valid_from TIMESTAMP NOT NULL,
    valid_until TIMESTAMP NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_discount_type CHECK (discount_type IN ('none', 'percentage', 'absolute')),
    CONSTRAINT chk_customer_tier CHECK (customer_tier IN ('standard', 'silver', 'gold', 'platinum'))
);

-- Indexes
CREATE INDEX idx_price_rules_customer_tier ON price_rules(customer_tier);
CREATE INDEX idx_price_rules_active ON price_rules(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_price_rules_priority ON price_rules(priority DESC);
CREATE INDEX idx_price_rules_valid_range ON price_rules(valid_from, valid_until);

-- Comments
COMMENT ON TABLE price_rules IS 'Preisregeln für Customer-Tier basierte Rabatte';
COMMENT ON COLUMN price_rules.priority IS 'Höhere Priorität wird zuerst angewandt';
COMMENT ON COLUMN price_rules.discount_value IS 'Percentage in Basis Points (100=1%) oder absoluter Betrag in Cents';
