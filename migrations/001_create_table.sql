/**this is a payment table*/
CREATE TABLE receipt{
 payment_ref text unique
 order_id text required
 customer_id text required
 amount int required
 card_number text /**last four digits only*/
 status text required default PENDING
 created_at TIMESTAMP default CURRENT_TIMESTAMP
 updated_at TIMESTAMP default CURRENT_TIMESTAMP

}


CREATE TABLE keys{
    Ficmart_key text unique required
    bank_key  text unique required
    hashed_body text required
}

CREATE TABLE operations{
    bank_auth_id text null
    bank_capture_id text null
    bank_refund_id text null
    bank_void_id text null
    failure_reason text null
    created_at TIMESTAMP

}

