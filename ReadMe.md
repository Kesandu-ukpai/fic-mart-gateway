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

EXPIRED


**OUR FLOW**
* FicMart's request arrives.
* Save a PENDING receipt, including the key you'll send the bank.
* Call the bank with that key.
* Bank answers.
* Update the receipt to AUTHORIZED or FAILED.
* Reply to FicMart.

**POINT OF FAILURE AND WHAT HAPPENS**
* *FicMart's request arrives*: Bad input, card fails, negative amount or a crash, return a 400, here a retry is fine, since nothing is saved.
* *Save a PENDING recipt, including the key you'll send to the bank*: If there is a Db crash or failure while saving a retry is also fine.
* *call the bank with that key*: in cases of timeout or something the key is savedd in the DB from the earlier process so retry with the saved key and leave the trasaction as PENDING, tell ficmart that the transaction is still in progress.
* *Bank answers*: Approved save as AUTHORIZED, if not FAILED, for timmeout request leave as PENDING
* *Update the reciept to Authorized or Failed*: Timeout or random 500, retry, use the key to get a replay from the bank using what you get back to either mark the transacction as success or failed, save the response to your db.
* *Reply to Ficmart* reply is lost or crash, fic mart reply with its id key and we see it and provide the saved information, with no cal to the bank.

**NOTE: WE USE PENDING FOR A TIMEDOUT TRANSACTION AND NOT FAILED BECAUSE WE DON'T KNOW THE ACTUAL STATE OF THE TRANSACTION. IT COULD HAVE SUCCEDED ON THE BANKS SIDE BUT WHILE OUR RECORD SHOWS FAILED, WHICH MEANS THAT THE BANK HAS APPROVED AND IS HOLDING THE MONEY WHILE OUR RECORD SAYS OTHERWISE. SO FOR A SITUATINOO WE CANNOT CONFIRM YET PENDING GIVE US TIME TO VERIFY THE STATE OF THE TRANSACTION.**



All right so this is how this schema makes sense to me based on the above flow.
one **Payment** can have many operations(one to many), so **Payment** gets updated.
**Payment_request** stores the idem keys so when it comes from ficmart we save and create a bank idem key to get authorize id, also save that in the **Payment_request**. Payment request is one to one, it is always generated for a new request.

![Payment gateway schema](Schema.PNG)

