package router

import (
	"AuthInGo/controllers"
	"AuthInGo/utils"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Router interface {
	Register(r chi.Router)
}

// SetupRouter initializes the primary Chi multiplexer for the AuthInGo API Gateway.
// It maps core authentication routes directly while universally trapping unmatched
// requests to route them through transparent Reverse Proxies toward downstream internal microservices.
func SetupRouter(UserRouter Router, RoleRouter Router) *chi.Mux {

	chiRouter := chi.NewRouter()

	// middleware.Logger logs HTTP request metadata (Method, Path, RemoteAddr, Duration) to standard output.
	chiRouter.Use(middleware.Logger) 

	chiRouter.Get("/ping", controllers.PingHandler)

	// =========================================================================
	// MICROSERVICE REVERSE PROXY ROUTING LOGIC
	// =========================================================================
	// To prevent CORS hell and unify the frontend experience, the AuthInGo service 
	// acts as a single point of entry API Gateway (Running externally on port 3000).
	// Incoming requests matching these prefixes are stripped of their paths and
	// intelligently streamed (via TCP) to independent backend Node.js or Go services.

	// ---> HOTEL SERVICE (Runs locally on port 3001) <---
	// Manages Property Management System (PMS), room inventories, and scheduler jobs.
	chiRouter.HandleFunc("/api/v1/hotels/*", utils.ProxyToService("http://localhost:3001", "/api/v1/hotels"))
	chiRouter.HandleFunc("/api/v1/room-generation/*", utils.ProxyToService("http://localhost:3001", "/api/v1/room-generation"))
	chiRouter.HandleFunc("/api/v1/scheduler/*", utils.ProxyToService("http://localhost:3001", "/api/v1/scheduler"))
	
	// ---> BOOKING SERVICE (Runs locally on port 3002) <---
	// Owns financial transactional data, Redis Redlocks, and publishes BullMQ Kafka-esque events.
	chiRouter.HandleFunc("/api/v1/booking/*", utils.ProxyToService("http://localhost:3002", "/api/v1/booking"))

	// ---> REVIEW SERVICE (Runs locally on port 3004) <---
	// Read-heavy Golang service managing user-generated public hotel reviews.
	chiRouter.HandleFunc("/reviews/*", utils.ProxyToService("http://localhost:3004", "/reviews"))

	// Standard Auth controllers (Users and Roles DB configurations)
	UserRouter.Register(chiRouter)
	RoleRouter.Register(chiRouter)

	return chiRouter
}