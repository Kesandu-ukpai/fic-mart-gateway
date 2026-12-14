package main

import(
	"os"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"context"
	"fmt"
	"time"
	"log"
	"sync"
)

func main(){
err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}
// 1. confi from ParseConfig(os.Getenv("DATABASE_URL")), check err
config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
if err != nil{
	fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
}
// 2. set config.MaxConns = 10
config.MaxConns = 10
// 3. pool from NewWithConfig(context.Background(), config), check err
pool, err := pgxpool.NewWithConfig(context.Background(), config)
if err != nil{
	fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
}

defer pool.Close()

var wg sync.WaitGroup

start := time.Now()
   for i := 0; i < 10; i++ {
      wg.Add(1)
        go slowGood(pool, &wg, i)
    }
	 wg.Wait()



elapsed := time.Since(start)
fmt.Println(elapsed)

	slowBad()
	
}