CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TYPE op_type AS ENUM ('CREATE_ORDER', 'UPDATE_ORDER');

CREATE TABLE user_operations(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID,
    operation_type op_type NOT NULL,
    created_at TIMESTAMP DEFAULT now()
);

CREATE INDEX op_type ON user_operations(operation_type);