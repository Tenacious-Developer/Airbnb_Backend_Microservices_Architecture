package services

import (
	db "ReviewService/db/repositories"
	"ReviewService/dto"
	"ReviewService/models"
	"fmt"
	"strconv"
)

// ReviewService dictates the contract for business-logic operations on reviews.
// It sits between the raw database access layer (repositories) and the HTTP transport layer (controllers).
type ReviewService interface {
	GetReviewById(id string) (*models.Review, error)
	CreateReview(payload *dto.CreateReviewRequestDTO) (*models.Review, error)
	UpdateReview(id string, payload *dto.UpdateReviewRequestDTO) (*models.Review, error)
	DeleteReview(id string) error
	GetAllReviews() ([]*models.Review, error)
	GetReviewsByUserId(userId string) ([]*models.Review, error)
	GetReviewsByHotelId(hotelId string) ([]*models.Review, error)
	GetReviewsByBookingId(bookingId string) ([]*models.Review, error)
}

// ReviewServiceImpl is the concrete implementation of the ReviewService abstraction.
type ReviewServiceImpl struct {
	reviewRepository db.ReviewRepository // Dependency on a raw database abstraction interface
}

// NewReviewService constructs a new service with the database repository injected.
func NewReviewService(_reviewRepository db.ReviewRepository) ReviewService {
	return &ReviewServiceImpl{
		reviewRepository: _reviewRepository,
	}
}

// GetReviewById parses a string HTTP parameter ID to an INT64 to fulfill the DB call.
func (r *ReviewServiceImpl) GetReviewById(id string) (*models.Review, error) {
	fmt.Println("Fetching review in ReviewService")

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		fmt.Println("Error parsing review ID:", err)
		return nil, fmt.Errorf("invalid review ID")
	}

	review, err := r.reviewRepository.GetByID(idInt)
	if err != nil {
		fmt.Println("Error fetching review:", err)
		return nil, err
	}
	return review, nil
}

// CreateReview executes business logic validation (ratings boundaries)
// prior to orchestrating a SQL INSERT via the repository.
func (r *ReviewServiceImpl) CreateReview(payload *dto.CreateReviewRequestDTO) (*models.Review, error) {
	fmt.Println("Creating review in ReviewService")

	// Validate rating range to prevent saving bad data in SQL
	if payload.Rating < 1 || payload.Rating > 5 {
		return nil, fmt.Errorf("rating must be between 1 and 5")
	}

	// Call the repository to create the review and retrieve the mapped object
	review, err := r.reviewRepository.Create(payload.UserId, payload.BookingId, payload.HotelId, payload.Comment, payload.Rating)
	if err != nil {
		fmt.Println("Error creating review:", err)
		return nil, err
	}

	fmt.Println("Review created successfully:", review)
	return review, nil
}

// UpdateReview handles modifying the comment or rating score.
func (r *ReviewServiceImpl) UpdateReview(id string, payload *dto.UpdateReviewRequestDTO) (*models.Review, error) {
	fmt.Println("Updating review in ReviewService")

	// Parse the URL string into an actual integer identifier
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		fmt.Println("Error parsing review ID:", err)
		return nil, fmt.Errorf("invalid review ID")
	}

	// Validate rating bounds
	if payload.Rating < 1 || payload.Rating > 5 {
		return nil, fmt.Errorf("rating must be between 1 and 5")
	}

	// Call the repository to update the actual database row
	review, err := r.reviewRepository.Update(idInt, payload.Comment, payload.Rating)
	if err != nil {
		fmt.Println("Error updating review:", err)
		return nil, err
	}

	fmt.Println("Review updated successfully:", review)
	return review, nil
}

// DeleteReview handles a soft deletion.
func (r *ReviewServiceImpl) DeleteReview(id string) error {
	fmt.Println("Deleting review in ReviewService")

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		fmt.Println("Error parsing review ID:", err)
		return fmt.Errorf("invalid review ID")
	}

	// Call the repository to execute soft deletion
	err = r.reviewRepository.Delete(idInt)
	if err != nil {
		fmt.Println("Error deleting review:", err)
		return err
	}

	fmt.Println("Review deleted successfully")
	return nil
}

// GetAllReviews instructs the repository to dump all visible rows.
func (r *ReviewServiceImpl) GetAllReviews() ([]*models.Review, error) {
	fmt.Println("Fetching all reviews in ReviewService")

	reviews, err := r.reviewRepository.GetAll()
	if err != nil {
		fmt.Println("Error fetching reviews:", err)
		return nil, err
	}
	return reviews, nil
}

// GetReviewsByUserId retrieves all reviews written by a single int64 User ID parameter.
func (r *ReviewServiceImpl) GetReviewsByUserId(userId string) ([]*models.Review, error) {
	fmt.Println("Fetching reviews by user ID in ReviewService")

	userIdInt, err := strconv.ParseInt(userId, 10, 64)
	if err != nil {
		fmt.Println("Error parsing user ID:", err)
		return nil, fmt.Errorf("invalid user ID")
	}

	reviews, err := r.reviewRepository.GetByUserId(userIdInt)
	if err != nil {
		fmt.Println("Error fetching reviews by user ID:", err)
		return nil, err
	}
	return reviews, nil
}

// GetReviewsByHotelId filters database lookup isolating all reviews against a specific Hotel ID parameter.
func (r *ReviewServiceImpl) GetReviewsByHotelId(hotelId string) ([]*models.Review, error) {
	fmt.Println("Fetching reviews by hotel ID in ReviewService")

	hotelIdInt, err := strconv.ParseInt(hotelId, 10, 64)
	if err != nil {
		fmt.Println("Error parsing hotel ID:", err)
		return nil, fmt.Errorf("invalid hotel ID")
	}

	reviews, err := r.reviewRepository.GetByHotelId(hotelIdInt)
	if err != nil {
		fmt.Println("Error fetching reviews by hotel ID:", err)
		return nil, err
	}
	return reviews, nil
}

// GetReviewsByBookingId filters db rows uniquely against a specific booking transaction ID parameter.
func (r *ReviewServiceImpl) GetReviewsByBookingId(bookingId string) ([]*models.Review, error) {
	fmt.Println("Fetching reviews by booking ID in ReviewService")

	bookingIdInt, err := strconv.ParseInt(bookingId, 10, 64)
	if err != nil {
		fmt.Println("Error parsing booking ID:", err)
		return nil, fmt.Errorf("invalid booking ID")
	}

	reviews, err := r.reviewRepository.GetByBookingId(bookingIdInt)
	if err != nil {
		fmt.Println("Error fetching reviews by booking ID:", err)
		return nil, err
	}
	return reviews, nil
}