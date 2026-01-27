-- Seed Initial Price Rules
-- Diese werden beim ersten Setup eingefügt

-- Standard Tier: No Discount
INSERT INTO price_rules (id, name, description, priority, customer_tier, discount_type, discount_value, valid_from, valid_until, is_active)
VALUES (
    'a0000000-0000-0000-0000-000000000001'::uuid,
    'Standard Tier - No Discount',
    'Default rule for standard customers',
    0,
    'standard',
    'none',
    0,
    '2024-01-01 00:00:00',
    '2099-12-31 23:59:59',
    TRUE
);

-- Silver Tier: 5% Discount
INSERT INTO price_rules (id, name, description, priority, customer_tier, discount_type, discount_value, valid_from, valid_until, is_active)
VALUES (
    'a0000000-0000-0000-0000-000000000002'::uuid,
    'Silver Tier - 5% Discount',
    'Silver tier customers receive 5% discount',
    10,
    'silver',
    'percentage',
    500, -- 500 basis points = 5%
    '2024-01-01 00:00:00',
    '2099-12-31 23:59:59',
    TRUE
);

-- Gold Tier: 10% Discount
INSERT INTO price_rules (id, name, description, priority, customer_tier, discount_type, discount_value, valid_from, valid_until, is_active)
VALUES (
    'a0000000-0000-0000-0000-000000000003'::uuid,
    'Gold Tier - 10% Discount',
    'Gold tier customers receive 10% discount',
    20,
    'gold',
    'percentage',
    1000, -- 1000 basis points = 10%
    '2024-01-01 00:00:00',
    '2099-12-31 23:59:59',
    TRUE
);

-- Platinum Tier: 15% Discount
INSERT INTO price_rules (id, name, description, priority, customer_tier, discount_type, discount_value, valid_from, valid_until, is_active)
VALUES (
    'a0000000-0000-0000-0000-000000000004'::uuid,
    'Platinum Tier - 15% Discount',
    'Platinum tier customers receive 15% discount',
    30,
    'platinum',
    'percentage',
    1500, -- 1500 basis points = 15%
    '2024-01-01 00:00:00',
    '2099-12-31 23:59:59',
    TRUE
);

-- Promotional Rule Example (höhere Priorität als Tier-Rabatte)
INSERT INTO price_rules (id, name, description, priority, customer_tier, discount_type, discount_value, valid_from, valid_until, is_active)
VALUES (
    'a0000000-0000-0000-0000-000000000005'::uuid,
    'Summer 2026 Promo - Gold+',
    'Special summer promotion for Gold and Platinum customers',
    100,
    'gold',
    'percentage',
    2000, -- 2000 basis points = 20%
    '2026-06-01 00:00:00',
    '2026-08-31 23:59:59',
    FALSE -- Currently inactive, can be activated
);
