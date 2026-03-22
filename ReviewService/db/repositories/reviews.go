package db

import (
	"ReviewService/models"
	"database/sql"
	"fmt"
)

// ReviewRepository defines the specific data access strategies and patterns to the persistence layer.
type ReviewRepository interface {
	GetByID(id int64) (*models.Review, error)
	Create(userId int64, bookingId int64, hotelId int64, comment string, rating int) (*models.Review, error)
	Update(id int64, comment string, rating int) (*models.Review, error)
	Delete(id int64) error
	GetAll() ([]*models.Review, error)
	GetByUserId(userId int64) ([]*models.Review, error)
	GetByHotelId(hotelId int64) ([]*models.Review, error)
	GetByBookingId(bookingId int64) ([]*models.Review, error)
}

// ReviewRepositoryImpl concretely implements ReviewRepository using Go's standard database/sql library.
type ReviewRepositoryImpl struct {
	db *sql.DB // Underlying pool-managed SQL connection
}

// NewReviewRepository instantiates the repository singleton injecting the *sql.DB.
func NewReviewRepository(_db *sql.DB) ReviewRepository {
	return &ReviewRepositoryImpl{
		db: _db,
	}
}

// GetAll dumps all the entries inside the review table excluding standard soft-deletes.
func (r *ReviewRepositoryImpl) GetAll() ([]*models.Review, error) {
	// Execute SQL raw query, specifically ignoring rows with deleted_at timestamps (soft deletions).
	query := "SELECT id, user_id, booking_id, hotel_id, comment, rating, created_at, updated_at, deleted_at, is_synced FROM reviews WHERE deleted_at IS NULL"
	rows, err := r.db.Query(query)
	if err != nil {
		fmt.Println("Error fetching reviews:", err)
		return nil, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		review := &models.Review{}
		// Scan sequentially matches the pointers of our struct variables to the retrieved raw columns mapping from the SQL row stream
		if err := rows.Scan(&review.Id, &review.UserId, &review.BookingId, &review.HotelId, &review.Comment, &review.Rating, &review.CreatedAt, &review.UpdatedAt, &review.DeletedAt, &review.IsSynced); err != nil {
			fmt.Println("Error scanning review:", err)
			return nil, err
		}
		reviews = append(reviews, review)
	}

	// Double-check iteration didn't silently truncate because of an underlying network error mid-flight
	if err := rows.Err(); err != nil {
		fmt.Println("Error with rows:", err)
		return nil, err
	}

	return reviews, nil
}

// GetByID maps a unique numeric ID to exactly one tuple mapping in the DB excluding soft deletes.
func (r *ReviewRepositoryImpl) GetByID(id int64) (*models.Review, error) {
	// ? handles prepared parameter injection to safely avoid exact SQL injection vectors!
	query := "SELECT id, user_id, booking_id, hotel_id, comment, rating, created_at, updated_at, deleted_at, is_synced FROM reviews WHERE id = ? AND deleted_at IS NULL"
	row := r.db.QueryRow(query, id)

	review := &models.Review{}
	err := row.Scan(&review.Id, &review.UserId, &review.BookingId, &review.HotelId, &review.Comment, &review.Rating, &review.CreatedAt, &review.UpdatedAt, &review.DeletedAt, &review.IsSynced)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No review found with the given ID") // Legitimate not-found flow
			return nil, err
		} else {
			fmt.Println("Error scanning review:", err) // Rare parsing anomalies 
			return nil, err
		}
	}

	return review, nil
}

// Create manually executes a SQL insertion row based on distinct structural boundaries
func (r *ReviewRepositoryImpl) Create(userId int64, bookingId int64, hotelId int64, comment string, rating int) (*models.Review, error) {
	// Let SQL handle its own primary-key and timestamps via DEFAULT blocks internally in real-time.
	query := "INSERT INTO reviews (user_id, booking_id, hotel_id, comment, rating) VALUES (?, ?, ?, ?, ?)"
	result, err := r.db.Exec(query, userId, bookingId, hotelId, comment, rating)

	if err != nil {
		fmt.Println("Error creating review:", err)
		return nil, err
	}

	// Capture the resulting auto-incrementing ID primary-key sequence from MySQL
	lastInsertID, rowErr := result.LastInsertId()
	if rowErr != nil {
		fmt.Println("Error getting last insert ID:", rowErr)
		return nil, rowErr
	}

	// Fill our application struct state and respond
	review := &models.Review{
		Id:        lastInsertID,
		UserId:    userId,
		BookingId: bookingId,
		HotelId:   hotelId,
		Comment:   comment,
		Rating:    rating,
		IsSynced:  false, // We assume false, waiting for async queue worker implementations!
	}

	fmt.Println("Review created successfully:", review)
	return review, nil
}

// Update mutates only specific fields on a tuple, while leveraging ON UPDATE CURRENT_TIMESTAMP behaviors internally in MySQL databases
func (r *ReviewRepositoryImpl) Update(id int64, comment string, rating int) (*models.Review, error) {
	// Specifically assert deletes handles preventing edge-cases from mistakenly reviving soft-removed data domains
	query := "UPDATE reviews SET comment = ?, rating = ? WHERE id = ? AND deleted_at IS NULL"
	result, err := r.db.Exec(query, comment, rating, id)

	if err != nil {
		fmt.Println("Error updating review:", err)
		return nil, err
	}

	// Verify we actually matched exactly 1 row (instead of 0)
	rowsAffected, rowErr := result.RowsAffected()
	if rowErr != nil {
		fmt.Println("Error getting rows affected:", rowErr)
		return nil, rowErr
	}
	if rowsAffected == 0 {
		fmt.Println("No rows were affected, review not found or already deleted")
		return nil, fmt.Errorf("review not found")
	}

	// Refetch the database object state post-application to keep precise synchronized memory views
	return r.GetByID(id)
}

// Delete acts as an application soft-deletion logic rather than executing a hard drop against disk (DELETE FROM).
func (r *ReviewRepositoryImpl) Delete(id int64) error {
	// Simply update the `deleted_at` timestamp. This preserves data logic internally if user issues happen.
	query := "UPDATE reviews SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL"
	result, err := r.db.Exec(query, id)

	if err != nil {
		fmt.Println("Error deleting review:", err)
		return err
	}

	// Verify it realistically succeeded
	rowsAffected, rowErr := result.RowsAffected()
	if rowErr != nil {
		fmt.Println("Error getting rows affected:", rowErr)
		return rowErr
	}
	if rowsAffected == 0 {
		fmt.Println("No rows were affected, review not found or already deleted")
		return fmt.Errorf("review not found")
	}
	fmt.Println("Review deleted successfully, rows affected:", rowsAffected)
	return nil
}

// GetByUserId strictly queries the database indexed rows by their specific author IDs.
func (r *ReviewRepositoryImpl) GetByUserId(userId int64) ([]*models.Review, error) {
	query := "SELECT id, user_id, booking_id, hotel_id, comment, rating, created_at, updated_at, deleted_at, is_synced FROM reviews WHERE user_id = ? AND deleted_at IS NULL"
	rows, err := r.db.Query(query, userId)
	if err != nil {
		fmt.Println("Error fetching reviews by user ID:", err)
		return nil, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		review := &models.Review{}
		if err := rows.Scan(&review.Id, &review.UserId, &review.BookingId, &review.HotelId, &review.Comment, &review.Rating, &review.CreatedAt, &review.UpdatedAt, &review.DeletedAt, &review.IsSynced); err != nil {
			fmt.Println("Error scanning review:", err)
			return nil, err
		}
		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Error with rows:", err)
		return nil, err
	}

	return reviews, nil
}

// GetByHotelId searches the table space retrieving all reviews given across distinct user bases to one specific underlying hotel entity.
func (r *ReviewRepositoryImpl) GetByHotelId(hotelId int64) ([]*models.Review, error) {
	query := "SELECT id, user_id, booking_id, hotel_id, comment, rating, created_at, updated_at, deleted_at, is_synced FROM reviews WHERE hotel_id = ? AND deleted_at IS NULL"
	rows, err := r.db.Query(query, hotelId)
	if err != nil {
		fmt.Println("Error fetching reviews by hotel ID:", err)
		return nil, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		review := &models.Review{}
		if err := rows.Scan(&review.Id, &review.UserId, &review.BookingId, &review.HotelId, &review.Comment, &review.Rating, &review.CreatedAt, &review.UpdatedAt, &review.DeletedAt, &review.IsSynced); err != nil {
			fmt.Println("Error scanning review:", err)
			return nil, err
		}
		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Error with rows:", err)
		return nil, err
	}

	return reviews, nil
}

// GetByBookingId filters specifically for the individual tuple tied to a particular booking-checkout receipt ID.
func (r *ReviewRepositoryImpl) GetByBookingId(bookingId int64) ([]*models.Review, error) {
	query := "SELECT id, user_id, booking_id, hotel_id, comment, rating, created_at, updated_at, deleted_at, is_synced FROM reviews WHERE booking_id = ? AND deleted_at IS NULL"
	rows, err := r.db.Query(query, bookingId)
	if err != nil {
		fmt.Println("Error fetching reviews by booking ID:", err)
		return nil, err
	}
	defer rows.Close()

	var reviews []*models.Review
	for rows.Next() {
		review := &models.Review{}
		if err := rows.Scan(&review.Id, &review.UserId, &review.BookingId, &review.HotelId, &review.Comment, &review.Rating, &review.CreatedAt, &review.UpdatedAt, &review.DeletedAt, &review.IsSynced); err != nil {
			fmt.Println("Error scanning review:", err)
			return nil, err
		}
		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Error with rows:", err)
		return nil, err
	}

	return reviews, nil
}