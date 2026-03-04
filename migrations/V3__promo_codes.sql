CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TYPE discount_type_e AS ENUM ('PERCENTAGE', 'FIXED_AMOUNT');

CREATE TABLE promo_codes(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(20),
    dicount_type discount_type_e NOT NULL,
    discount_value DECIMAL(12, 2),
    min_order_amount DECIMAL(12, 2),
    max_uses INTEGER,
    current_uses INTEGER,
    valid_from TIMESTAMP DEFAULT now(),
    valid_until TIMESTAMP DEFAULT
    active BOOLEAN
);

CREATE INDEX idx_discount_type_e ON promo_codes(dicount_type);