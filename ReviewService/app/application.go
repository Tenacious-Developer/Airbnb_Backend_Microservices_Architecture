package app

import (
	dbConfig "ReviewService/config/db"
	config "ReviewService/config/env"
	"ReviewService/controllers"
	repo "ReviewService/db/repositories"
	"ReviewService/router"
	"ReviewService/services"
	"fmt"
	"net/http"
	"time"
)

// Config holds the internal application state settings for the server.
type Config struct {
	Addr string // The HTTP PORT binding addresses, e.g. ":8081"
}

// Application struct acts as the core orchestration framework holding the top-level execution contexts.
type Application struct {
	Config Config
}

// NewConfig looks up environment variables or assigns sensible defaults.
func NewConfig() Config {

	// Grab PORT from environment or fallback to 8081
	port := config.GetString("PORT", ":8081")

	return Config{
		Addr: port,
	}
}

// NewApplication is the constructor building the application entity.
func NewApplication(cfg Config) *Application {
	return &Application{
		Config: cfg,
	}
}

// Run is responsible for connecting databases, instantiating dependency-injected 
// layers, mounting routes, and binding to the network socket. This is an executing block.
func (app *Application) Run() error {

	// 1. Establish database connection pool
	db, err := dbConfig.SetupDB()

	if err != nil {
		fmt.Println("Error setting up database:", err)
		return err
	}

	// 2. Dependency Injection Graph
	// The Repository interacts with the raw database connection.
	rr := repo.NewReviewRepository(db)
	
	// The Service interacts with the Repository (business rules level).
	rs := services.NewReviewService(rr)
	
	// The Controller interacts with the Service (HTTP transmission level).
	rc := controllers.NewReviewController(rs)
	
	// The Router binds HTTP paths to Controller logic block execution.
	rRouter := router.NewReviewRouter(rc)

	// 3. Configure HTTP Server Runtime
	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      router.SetupRouter(rRouter),
		ReadTimeout:  10 * time.Second, // Security: Prevents slow-loris DOS attacks holding open reads
		WriteTimeout: 10 * time.Second, // Security: Prevents hanging clients on slow connections
	}

	fmt.Println("Starting Review Service on", app.Config.Addr)

	// ListenAndServe physically binds to TCP and blocks indefinitely unless it crashes
	return server.ListenAndServe()
}