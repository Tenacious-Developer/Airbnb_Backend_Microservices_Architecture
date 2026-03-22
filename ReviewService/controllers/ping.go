package controllers

import (
	"net/http"
)

// PingHandler is a very simple HTTP handler specifically mapped to `/ping`.
// It is used exclusively to respond to Load Balancers or orchestration
// health checks to verify that the HTTP server is up and accepting TCP traffic.
func PingHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK) // 200 OK
	w.Write([]byte("pong")) // Plain text response
}