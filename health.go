//handle func
//listenandserve
//responseWriter
//Request
package main

import (
	"io"
	"net/http"
	"log"
)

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