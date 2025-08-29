CREATE TABLE IF NOT EXISTS batch_processings (
    id SERIAL PRIMARY KEY,
    transaction_id VARCHAR(255) NOT NULL,
    status VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS batch_processing_orders (
    id SERIAL PRIMARY KEY,
    batch_processing_id INT NOT NULL,
    code_integration VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS taxes (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    value FLOAT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE batch_processing_orders ADD CONSTRAINT batch_processing_orders_batch_processing_id_fkey FOREIGN KEY (batch_processing_id) REFERENCES batch_processings(id);

INSERT INTO taxes (name, value, created_at, updated_at) VALUES ('VAT', 0.19, '2023-01-01 00:00:00', '2023-01-01 00:00:00');
INSERT INTO taxes (name, value, created_at, updated_at) VALUES ('GST', 0.15, '2023-01-01 00:00:00', '2023-01-01 00:00:00');
INSERT INTO taxes (name, value, created_at, updated_at) VALUES ('PST', 0.10, '2023-01-01 00:00:00', '2023-01-01 00:00:00');