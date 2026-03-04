CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID,
    product_id UUID,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    price_at_order DECIMAL(12,2) NOT NULL
);