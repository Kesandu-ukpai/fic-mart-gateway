/**this is a payment table*/
CREATE TABLE payment(
    payment_ref UUID PRIMARY KEY DEFAULT gen_random_uuid() ,
    order_id TEXT NOT NULL,
    customer_id TEXT NOT NULL,
    amount_cents BIGINT NOT NULL,
    currency TEXT NOT NULL,
    card_last4 TEXT /**last four digits only*/,
    status TEXT NOT NULL DEFAULT 'PENDING'
        CHECK(status in('PENDING', 'AUTHORIZED', 'CAPTURED', 'VOIDED', 'REFUNDED', 'FAILED', 'EXPIRED')),
    created_at TIMESTAMPTZ DEFAULT now()  NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL ,
    bank_auth_id TEXT,
    bank_capture_id TEXT,
    bank_refund_id TEXT,
    bank_void_id TEXT
);

CREATE TABLE payment_request(
    id  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_ref UUID NOT NULL REFERENCES payment(payment_ref),
    ficmart_key TEXT NOT NULL,
    bank_key  TEXT UNIQUE NOT NULL,
    hashed_body TEXT NOT NULL,
    operation TEXT NOT NULL
        CHECK(operation in('AUTHORIZE', 'CAPTURE', 'VOID', 'REFUND')),
    status      TEXT DEFAULT 'IN_PROGRESS' NOT NULL
        CHECK(status in('FAILED', 'SUCCESS', 'IN_PROGRESS')),
    response    TEXT ,
    created_at   TIMESTAMPTZ DEFAULT now() NOT NULL,
    UNIQUE(ficmart_key, operation)    
);

CREATE TABLE payment_history(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_ref UUID NOT NULL REFERENCES payment(payment_ref),
    from_state TEXT NOT NULL DEFAULT 'NONE',
    to_state TEXT NOT  NULL,
    reason TEXT,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

CREATE INDEX idx_payment_customer on payment(customer_id);
CREATE UNIQUE INDEX only_one_order_id_per_order on payment(order_id) WHERE status NOT IN ('FAILED', 'VOIDED', 'EXPIRED');
CREATE INDEX idx_payment_request_payment_ref on payment_request(payment_ref);
CREATE INDEX idx_payment_history on payment_history(payment_ref);
CREATE INDEX idx_payment_request_status_created_at on payment_request(status, created_at);