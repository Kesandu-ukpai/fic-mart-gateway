
**poolExperiment** is to test what happens when you have a spike in connections to your database.
1. slowBad has just one connection that is running multipe request one after another. experiment data for 10 jobs showed that it took about 1s to finish each job and 10sec for all 10 jobs. if the scale of job increace the time required to do the job increase linearlly O(1).
2. slowGood creates a pool of MaxConns(depending on the number of connection you want to open). these connection are created once and then are open and can be reused by any incoming request if they are
free. data from experiment showed that 10 jobs with 10MaxConns has an measured time of 1.7sec, factoring in connecting all 10 conections to the db probably takes .7sec, also noted that 10 jobs with 2 MaxConns has an measured time of 5.5sec. total time is about (jobs ÷ connections) × time per job 

*creating the pool in main.go*
1. Read the DB address from the environment (.env loaded by godotenv).
    why: cause go standard library doesn't have dotenv package you need a godotenv package to load it from .env. either that or load your env in the terminalyou are working with.
2. Build the pool once at startup.
    why: to reduce bottlenecks and crashes, using pool allows request to wait/queue. refere to poolExperiment above.
3. Put the pool in a struct, so handlers get it handed to them.
    why: okay so how i understand this is, the pool lives inside man and other files cannot see it so what is the solution, we put the pool in a struct and then pass the loaded pool to it so that the handler in the other file can then use the struct as a method to get access to the pool, so it can see what is in the pool cause of the struct. same as dependency injecting in nestjs,  injecting a pool into a service constructor, **c.Pool** is **this.pool**
4. Handlers are methods on that struct with the (w, r) signature.
    why: w is the response writer and r is the incoming request. now i don't have indepth knowledge of w and r but i do know that you can wirte a response to the incoming request coming from the caller in this case localhost(for now). the request has a context which is where we got the timeout from
5. The health handler pings with a timeout and returns 503 on failure.
    why: yeah you dont want to leak critical info the client side also timeout is a condition for the handler to close request that take to long you dont want you db to hang forever 


Keeping the time in UTC cause changing timezon can cause a bug due to direfferent time zone time, the only thing they agree on is utc so use utc then convert. 