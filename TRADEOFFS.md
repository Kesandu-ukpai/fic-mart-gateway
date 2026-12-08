1. when i tested the swagger api, if you change the body and leave the key the same ot returns the info of the key that is there and doesnt process the new body, so i am adding hashed key to my db to smulate that when the body changes but the key remains the same it should return an error.

2. split the tables in migration cause a senior dev taught me seperation of concern. one table willl be doing way to much being called almost eight times. Spliting it into smaller tables with their own responsibility makes the whole thing easier to understand but adds more complexity to it.
**payments** handles the current state of the transaction(where is the money)
**payment_request** handles the current request(what was i askedd to do(capture, authorize, refund etc))
**payment_history** handles how the state changes over time(pending-authorizes-captured/void-refunded)