package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"os"
	"time"
)

func slowBad() {

	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())
	start := time.Now()
	for i := 0; i < 10; i++ {
		_, err = conn.Exec(context.Background(), "SELECT pg_sleep(1)")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed context: %v\n", err)
			os.Exit(1)
		}
		elapsed := time.Since(start)
		fmt.Println("Loop took %s\n", elapsed)
	}

}
