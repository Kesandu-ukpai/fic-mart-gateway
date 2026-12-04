a payment gateway for a fictional shop (FicMart) that sits in front of a mock bank. will update it as i build


**NOTED FROM THE LOCALHOST:8787**
* About 5% of calls fail randomly with 500 internal_error ("Random failure injection"). Retrying with the same key works.
* Reusing an Idempotency-Key returns the first response with X-Idempotent-Replayed: true, even if the request body changed (different amount, card or action). The bank ignores the new body.
* A new key on an already captured or voided authorization gives 400 authorization_already_used. The same error appears for double capture and void-after-capture.
* A second refund on the same capture gives 400 already_refunded.
* A bad capture ID gives capture_not_found with message "invalid capture ID format". One error name covers two situations.
* The expired card was rejected as expired.

**State machine**
Authorized: allowed next = capture, void
            forbidden = refund
            refund attempt gets: "payment must be captured before it can be refunded"
Captured: allowed next  = refund
         forbidden = void
         void attempts gets: "payment is already completed"
Refunded: allowed next = 
        forbidden = void, authorization
Void = allowed next = 
        forbidden = capture, refund, athorization