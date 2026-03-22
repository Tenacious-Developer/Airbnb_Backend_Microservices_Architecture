package models

// Review represents the core database entity for a review.
// It maps directly to the `reviews` table in the database.
type Review struct {
	Id        int64   `json:"id"`         // Unique identifier for the review
	UserId    int64   `json:"user_id"`    // ID of the user who wrote the review
	BookingId int64   `json:"booking_id"` // ID of the specific booking this review belongs to
	HotelId   int64   `json:"hotel_id"`   // ID of the hotel being reviewed
	Comment   string  `json:"comment"`    // The text content of the review
	Rating    int     `json:"rating"`     // Rating score given by the user (usually 1-5)
	
	// Audit timestamps
	CreatedAt string  `json:"created_at"` // Timestamp when the review was created
	UpdatedAt string  `json:"updated_at"` // Timestamp when the review was last updated
	DeletedAt *string `json:"deleted_at"` // Timestamp for soft deletion (null if active)
	
	// Synchronization flag for eventual consistency with other services
	IsSynced  bool    `json:"is_synced"`  // Whether this review has been synced to external aggregators
}