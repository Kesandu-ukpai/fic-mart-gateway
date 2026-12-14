package main

import (
	"os"
	"github.com/jackc/pgx/v5/pgxpool"
	"context"
	"fmt"
)

func slowGood(wg *sync.WaitGroup){
	config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
if err != nil {
    fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
}



config.MaxConns = 10


pool, err := pgxpool.NewWithConfig(context.Background(), config)
if err != nil {
	fmt.Fprintf(os.Stderr, "Unable to connect to pool: %v\n", err)
		os.Exit(1)
}
defer pool.Close()

 	defer wg.Done
	wg.Add(1)
	_, err = pool.Exec(context.Background(), "SELECT pg_sleep(1)")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed context: %v\n", err)
		os.Exit(1)
	}
	
}