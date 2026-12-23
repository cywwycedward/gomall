ALTER TABLE products
    ADD COLUMN deleted_at DATETIME(3) NULL DEFAULT NULL;

CREATE INDEX idx_products_deleted_at
    ON products (deleted_at);
