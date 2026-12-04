//handle func
//listenandserve
//responseWriter
//Request
package main

import (
	"io"
	"net/http"
)

func healthCheck(w http.ResponseWriter, r *http.Request) {
	 io.WriteString(w, "Healthy")
	
}