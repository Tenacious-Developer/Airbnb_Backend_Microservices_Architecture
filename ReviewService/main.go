package main

import (
	"ReviewService/app"
	config "ReviewService/config/env"
)

// The entry point to the Airbnb Review Microservice.
func main() {

	// Load configuration from local `.env` primarily
	// (or rely on system environment variables in production settings).
	config.Load()

	// Instantiate global configuration properties
	cfg := app.NewConfig() 
	
	// Initialize the overarching App orchestration structure
	appObj := app.NewApplication(cfg)

	// Run boots dependencies and permanently binds the HTTP server socket
	appObj.Run()
}