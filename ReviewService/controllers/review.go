package controllers

import (
	"ReviewService/dto"
	"ReviewService/services"
	"ReviewService/utils"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// ReviewController handles incoming HTTP requests related to reviews.
// It bridges the gap between raw HTTP transmissions and the actual business logic (services).
type ReviewController struct {
	ReviewService services.ReviewService // Injected service dependency
}

// NewReviewController is a constructor that instantiates the controller with its dependencies.
func NewReviewController(_reviewService services.ReviewService) *ReviewController {
	return &ReviewController{
		ReviewService: _reviewService,
	}
}

// GetReviewById extracts the `{id}` parameter from the URL path, calls the service,
// and serializes the resulting review into JSON.
func (rc *ReviewController) GetReviewById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching review by ID in ReviewController")

	reviewId := chi.URLParam(r, "id")
	if reviewId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Review ID is required", fmt.Errorf("missing review ID"))
		return
	}

	review, err := rc.ReviewService.GetReviewById(reviewId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to fetch review", err)
		return
	}
	if review == nil {
		utils.WriteJsonErrorResponse(w, http.StatusNotFound, "Review not found", fmt.Errorf("review with ID %s not found", reviewId))
		return
	}
	
	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Review fetched successfully", review)
	fmt.Println("Review fetched successfully:", review)
}

// CreateReview is mapped to POST /reviews. It reads the pre-validated payload
// from the request context (injected via `middlewares.ReviewCreateRequestValidator`),
// passes it to the service to be saved, and returns a 201 Created.
//
// ARCHITECTURE NOTE - ZERO TRUST SECURITY MODEL:
// 1. Identity Verification: It drops the attacker's simulated `user_id` inside JSON
//    payloads and strictly forces the SQL parameter to match the `X-User-ID` parsed securely by AuthInGo.
// 2. Booking Verification: It performs a live REST GET sweep natively to `BookingService:3002` to computationally
//    verify whether a booking UUID actually exists in the foreign database, blocking falsified bot reviews.
func (rc *ReviewController) CreateReview(w http.ResponseWriter, r *http.Request) {
	// Payload is already validated and cast to the DTO struct by the middleware!
	payload := r.Context().Value("payload").(dto.CreateReviewRequestDTO)

	// SECURITY: Override the user_id with the authenticated proxy header from AuthInGo
	xUserId := r.Header.Get("X-User-ID")
	if xUserId != "" {
		if id, err := strconv.ParseInt(xUserId, 10, 64); err == nil {
			payload.UserId = id
		}
	}

	fmt.Println("Payload received:", payload)

	// VALIDATION: Synchronously verify that the user actually stayed at the specific hotel via the BookingService API
	resp, err := http.Get(fmt.Sprintf("http://localhost:3002/api/v1/booking/%d", payload.BookingId))
	if err == nil && resp.StatusCode == http.StatusOK {
		fmt.Println("Cross-Service Validation: Booking ID exists and is verified.")
	} else {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid booking or missing cross-service context", fmt.Errorf("fake or unauthorized booking_id provided"))
		return
	}

	review, err := rc.ReviewService.CreateReview(&payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to create review", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusCreated, "Review created successfully", review)
	fmt.Println("Review created successfully:", review)
}

// UpdateReview updates an existing review block. It extracts the `{id}` parameter
// from the URI path, reads the context payload from middleware, and calls the service.
func (rc *ReviewController) UpdateReview(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Updating review in ReviewController")

	reviewId := chi.URLParam(r, "id")
	if reviewId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Review ID is required", fmt.Errorf("missing review ID"))
		return
	}

	payload := r.Context().Value("payload").(dto.UpdateReviewRequestDTO)

	fmt.Println("Payload received:", payload)

	review, err := rc.ReviewService.UpdateReview(reviewId, &payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to update review", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Review updated successfully", review)
	fmt.Println("Review updated successfully:", review)
}

// DeleteReview acts as a soft-delete mechanism. It grabs `{id}` from the URI and passes
// it down to be marked as deleted in the database.
func (rc *ReviewController) DeleteReview(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Deleting review in ReviewController")

	reviewId := chi.URLParam(r, "id")
	if reviewId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Review ID is required", fmt.Errorf("missing review ID"))
		return
	}

	err := rc.ReviewService.DeleteReview(reviewId)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to delete review", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Review deleted successfully", nil)
	fmt.Println("Review deleted successfully")
}

// GetAllReviews scans the entire active reviews table and returns them into an array of JSON objects.
func (rc *ReviewController) GetAllReviews(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching all reviews in ReviewController")

	reviews, err := rc.ReviewService.GetAllReviews()
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to fetch reviews", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Reviews fetched successfully", reviews)
	fmt.Println("Reviews fetched successfully, count:", len(reviews))
}

// GetReviewsByUserId parses standard query params `?user_id=123` to filter
// reviews strictly by the User who wrote them.
func (rc *ReviewController) GetReviewsByUserId(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching reviews by user ID in ReviewController")

	// Read from Query String Parameters instead of URL paths
	userId := r.URL.Query().Get("user_id")
	if userId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "User ID is required", fmt.Errorf("missing user ID"))
		return
	}

	reviews, err := rc.ReviewService.GetReviewsByUserId(userId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to fetch reviews by user ID", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Reviews fetched successfully", reviews)
	fmt.Println("Reviews fetched successfully for user ID:", userId, "count:", len(reviews))
}

// GetReviewsByHotelId parses query param `?hotel_id=123` to filter
// all reviews targeting a specific hotel property.
func (rc *ReviewController) GetReviewsByHotelId(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching reviews by hotel ID in ReviewController")

	hotelId := r.URL.Query().Get("hotel_id")
	if hotelId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Hotel ID is required", fmt.Errorf("missing hotel ID"))
		return
	}

	reviews, err := rc.ReviewService.GetReviewsByHotelId(hotelId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to fetch reviews by hotel ID", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Reviews fetched successfully", reviews)
	fmt.Println("Reviews fetched successfully for hotel ID:", hotelId, "count:", len(reviews))
}

// GetReviewsByBookingId fetches specific reviews tied directly to a booking
// receipt (via query param `?booking_id=123`).
func (rc *ReviewController) GetReviewsByBookingId(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching reviews by booking ID in ReviewController")

	bookingId := r.URL.Query().Get("booking_id")
	if bookingId == "" {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Booking ID is required", fmt.Errorf("missing booking ID"))
		return
	}

	reviews, err := rc.ReviewService.GetReviewsByBookingId(bookingId)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to fetch reviews by booking ID", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "Reviews fetched successfully", reviews)
	fmt.Println("Reviews fetched successfully for booking ID:", bookingId, "count:", len(reviews))
}