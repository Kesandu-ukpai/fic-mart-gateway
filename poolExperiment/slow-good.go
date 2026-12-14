package main

import (
	"os"
	"github.com/jackc/pgx/v5/pgxpool"
	"context"
	"fmt"
	"sync"
)

func slowGood(pool *pgxpool.Pool, wg *sync.WaitGroup, i int){

defer wg.Done()
 _, err := pool.Exec(context.Background(), "SELECT pg_sleep(1)")
	if err != nil{
	fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
		return
	}
}


