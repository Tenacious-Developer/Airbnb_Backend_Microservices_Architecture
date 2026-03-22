package router

import (
	"ReviewService/controllers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Router is an interface that requires implementations to define how they mount 
// routes onto a Chi router. Useful for isolating routing domains.
type Router interface {
	Register(r chi.Router)
}

// SetupRouter initializes the main HTTP multiplexer (router).
// It attaches global middleware and registers sub-routers.
func SetupRouter(ReviewRouter Router) *chi.Mux {

	chiRouter := chi.NewRouter()

	// Injects Chi's standard global logger into every request pipeline
	// This helps developers introspect HTTP verb, latency, and status code per request.
	chiRouter.Use(middleware.Logger) 

	// Global middlewares like RateLimit could be added here
	// chiRouter.Use(middlewares.RateLimitMiddleware)

	// A simple ping handler strictly for health checks 
	// Load balancers or orchestrators (e.g. k8s) use this to see if the server is healthy
	chiRouter.Get("/ping", controllers.PingHandler)

	// Delegate the mounting of review-specific domains to the ReviewRouter implementation
	ReviewRouter.Register(chiRouter)

	return chiRouter
}