package dto

// CreateReviewRequestDTO defines the expected payload for creating a new review.
// Validations are applied to ensure required fields are present and ratings are within bounds.
type CreateReviewRequestDTO struct {
	UserId    int64  `json:"user_id" validate:"required"`                   // Required: User creating the review
	BookingId int64  `json:"booking_id" validate:"required"`                // Required: Associated booking
	HotelId   int64  `json:"hotel_id" validate:"required"`                  // Required: Associated hotel
	Comment   string `json:"comment" validate:"required,min=1,max=1000"`    // Required: Review text (1-1000 chars)
	Rating    int    `json:"rating" validate:"required,min=1,max=5"`        // Required: Rating must be 1 to 5
}

// UpdateReviewRequestDTO defines the payload for updating an existing review.
// Only the comment and rating can be updated after creation.
type UpdateReviewRequestDTO struct {
	Comment string `json:"comment" validate:"required,min=1,max=1000"` // Required: Updated review text
	Rating  int    `json:"rating" validate:"required,min=1,max=5"`     // Required: Updated rating
}

// ReviewResponseDTO defines the payload sent back to the client.
// It strips sensitive or unnecessary internal fields if needed, 
// though right now it largely mirrors the database model.
type ReviewResponseDTO struct {
	Id        int64   `json:"id"`
	UserId    int64   `json:"user_id"`
	BookingId int64   `json:"booking_id"`
	HotelId   int64   `json:"hotel_id"`
	Comment   string  `json:"comment"`
	Rating    int     `json:"rating"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	DeletedAt *string `json:"deleted_at,omitempty"` // Omitted in JSON if null (active review)
	IsSynced  bool    `json:"is_synced"`
}