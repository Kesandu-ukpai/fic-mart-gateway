a payment gateway for a fictional shop (FicMart) that sits in front of a mock bank. will update it as i build


**NOTED FROM THE LOCALHOST:8787**
* About 5% of calls fail randomly with 500 internal_error ("Random failure injection"). Retrying with the same key works.
* Reusing an Idempotency-Key returns the first response with X-Idempotent-Replayed: true, even if the request body changed (different amount, card or action). The bank ignores the new body.
* A new key on an already captured or voided authorization gives 400 authorization_already_used. The same error appears for double capture and void-after-capture.
* A second refund on the same capture gives 400 already_refunded.
* A bad capture ID gives capture_not_found with message "invalid capture ID format". One error name covers two situations.
* The expired card was rejected as expired.

**State machine**
PENDING      (receipt created, bank hasn't answered yet; only the gateway moves it)
  allowed:   none from outside. Gateway moves it to AUTHORIZED if bank approves,
             or FAILED if bank refuses
  error:     "payment is still being processed"

AUTHORIZED   (funds held, not charged)
  allowed:   capture, void
  forbidden: authorize again, refund
  error:     refund -> "payment must be captured before it can be refunded"
             authorize -> "payment is already authorized"

CAPTURED     (card charged)
  allowed:   refund
  forbidden: authorize, capture, void
  error:     "payment is already captured"

REFUNDED     (dead end)
  allowed:   nothing
  error:     "payment was already refunded"

VOIDED       (dead end)
  allowed:   nothing
  error:     "payment was voided"

FAILED       (dead end, bank refused: insufficient funds, expired card)
  allowed:   nothing
  error:     "payment was declined"


**OUR FLOW**
* FicMart's request arrives.
* Save a PENDING receipt, including the key you'll send the bank.
* Call the bank with that key.
* Bank answers.
* Update the receipt to AUTHORIZED or FAILED.
* Reply to FicMart.