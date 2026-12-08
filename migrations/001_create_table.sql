/**this is a payment table*/
CREATE TABLE payment(
    payment_ref UUID PRIMARY KEY DEFAULT gen_random_uuid() ,
    order_id TEXT NOT NULL UNIQUE,
    customer_id TEXT NOT NULL,
    amount_cents INT NOT NULL,
    currency TEXT NOT NULL,
    card_last4 TEXT /**last four digits only*/,
    status TEXT NOT NULL DEFAULT 'PENDING',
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
    Ficmart_key TEXT NOT NULL,
    bank_key  TEXT UNIQUE NOT NULL,
    hashed_body TEXT NOT NULL,
    operation TEXT NOT NULL,
    status      TEXT DEFAULT 'IN_PROGRESS' NOT NULL,
    response    TEXT ,
    created_at   TIMESTAMPTZ DEFAULT now() NOT NULL,
    UNIQUE(Ficmart_key, operation)
);

CREATE TABLE payment_history(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_ref UUID NOT NULL REFERENCES payment(payment_ref),
    from_state TEXT NOT NULL,
    to_state TEXT NOT NULL,
    reason TEXT,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL
);

