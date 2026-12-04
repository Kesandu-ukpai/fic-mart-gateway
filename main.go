package main

import (
	"net/http"
	"log"
)

func main(){
	http.HandleFunc("/health", healthCheck)
	log.Fatal(http.ListenAndServe(":8080", nil))
}