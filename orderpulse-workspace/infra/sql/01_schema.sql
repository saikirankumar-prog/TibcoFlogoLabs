CREATE DATABASE IF NOT EXISTS orderpulse;
USE orderpulse;

CREATE TABLE IF NOT EXISTS orders (
    order_id         VARCHAR(36)    PRIMARY KEY,
    customer_id      VARCHAR(32)    NOT NULL,
    customer_phone   VARCHAR(32)    NOT NULL,  -- Stored raw; MUST be masked (***-***-1234) on every API/MCP/Log output
    currency         CHAR(3)        NOT NULL DEFAULT 'USD',
    subtotal_amount  DECIMAL(12,2)  NOT NULL,
    discount_amount  DECIMAL(12,2)  NOT NULL DEFAULT 0.00,
    tax_amount       DECIMAL(12,2)  NOT NULL,
    grand_total      DECIMAL(12,2)  NOT NULL,
    order_status     VARCHAR(24)    NOT NULL,  -- CREATED | CONFIRMED | CREDIT_APPROVED
    idempotency_key  VARCHAR(64)    NOT NULL,
    correlation_id   VARCHAR(64)    NOT NULL,
    created_at       TIMESTAMP(6)   NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY uq_orders_idempotency_key (idempotency_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS order_items (
    item_id     BIGINT         AUTO_INCREMENT PRIMARY KEY,
    order_id    VARCHAR(36)    NOT NULL,
    line_no     INT            NOT NULL,
    sku         VARCHAR(40)    NOT NULL,
    quantity    INT            NOT NULL,
    unit_price  DECIMAL(12,2)  NOT NULL,
    line_total  DECIMAL(12,2)  NOT NULL,
    UNIQUE KEY uq_order_items_order_line (order_id, line_no),
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES orders(order_id) ON DELETE CASCADE,
    CONSTRAINT chk_order_items_sku CHECK (sku <> 'SKU-DB-REJECT'),
    CONSTRAINT chk_order_items_qty CHECK (quantity > 0),
    CONSTRAINT chk_order_items_price CHECK (unit_price >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;



CREATE TABLE IF NOT EXISTS order_audit_events (
    event_id       BIGINT       AUTO_INCREMENT PRIMARY KEY,
    order_id       VARCHAR(36)  NOT NULL,
    event_type     VARCHAR(48)  NOT NULL,
    correlation_id VARCHAR(64)  NOT NULL,
    created_at     TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    CONSTRAINT fk_audit_order FOREIGN KEY (order_id) REFERENCES orders(order_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;