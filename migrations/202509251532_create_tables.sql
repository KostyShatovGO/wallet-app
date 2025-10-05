-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE wallet (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4() ,
    balance BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE transactions(
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4() ,
    wallet_id UUID REFERENCES wallet(id) ON DELETE CASCADE,
    operation_type VARCHAR(10) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
 created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_transactions_wallet_id ON transactions(wallet_id);

-- +goose Down
DROP TABLE transactions;
DROP TABLE wallet;


