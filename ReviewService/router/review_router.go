package router

import (
	"ReviewService/controllers"
	"ReviewService/middlewares"

	"github.com/go-chi/chi/v5"
)

// ReviewRouter encompasses routing concerns specifically for user reviews.
// It wraps a ReviewController to defer HTTP processing.
type ReviewRouter struct {
	reviewController *controllers.ReviewController
}

// NewReviewRouter creates a new instance of the router implementation with injected dependencies.
func NewReviewRouter(_reviewController *controllers.ReviewController) Router {
	return &ReviewRouter{
		reviewController: _reviewController,
	}
}

// Register attaches the specific URLs (endpoints) for the Review domain 
// to the root Chi router mapped to their corresponding controller functions.
func (rr *ReviewRouter) Register(r chi.Router) {
	
	// ---- CRUD Operations ----
	// Notice we use inline middleware `.With(...)` to validate requests before they even hit the controller!
	r.With(middlewares.ReviewCreateRequestValidator).Post("/reviews", rr.reviewController.CreateReview)
	r.Get("/reviews", rr.reviewController.GetAllReviews)
	
	// `{id}` utilizes Chi's pattern-matching routing to capture variables from the URI
	r.Get("/reviews/{id}", rr.reviewController.GetReviewById)
	r.With(middlewares.ReviewUpdateRequestValidator).Put("/reviews/{id}", rr.reviewController.UpdateReview)
	r.Delete("/reviews/{id}", rr.reviewController.DeleteReview)

	// ---- Filter Operations (Search) ----
	r.Get("/reviews/user", rr.reviewController.GetReviewsByUserId)
	r.Get("/reviews/hotel", rr.reviewController.GetReviewsByHotelId)
	r.Get("/reviews/booking", rr.reviewController.GetReviewsByBookingId)
}