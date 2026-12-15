package main

import (
	"net/http"
	"log"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"context"
	"os"
	"fmt"
)

type Conns struct{
	Pool *pgxpool.Pool
}

func (c Conns) healthChecker( w http.ResponseWriter, r *http.Request){
	
	check, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := c.Pool.Ping(check); err != nil {
		log.Printf("[HEALTH CHECK ERROR] database ping failed: %v", err)
		http.Error(w, "DATABASE UNAVAILABLE", http.StatusServiceUnavailable)
		return
	}
	
	
	fmt.Fprintln(w, "ok")
}

func main(){
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	config, err  := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("UNABLE TO CONNECT TO THE DB")
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil{
		log.Fatal("UNABLE TO CREATE POOL")
	}
	defer pool.Close()

	 c := Conns{Pool: pool}

	http.HandleFunc("/health", c.healthChecker)
	log.Fatal(http.ListenAndServe(":8080", nil))
}