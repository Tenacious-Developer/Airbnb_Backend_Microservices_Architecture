# ⭐ ReviewService — User Reviews Engine

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/Chi-v5-FF6347?style=for-the-badge" />
  <img src="https://img.shields.io/badge/GORM-ORM-00ADD8?style=for-the-badge" />
  <img src="https://img.shields.io/badge/MySQL-8.0-4479A1?style=for-the-badge&logo=mysql&logoColor=white" />
</p>

The **ReviewService** is a Go-based microservice optimized for the read-heavy nature of user reviews. In real-world platforms like Airbnb, reviews are read thousands of times more often than they are written — making Go's lightweight goroutines and minimal memory footprint ideal for this workload.

---

## 🎯 Core Responsibilities

### 1. Review CRUD Operations
Full lifecycle management for hotel reviews including creation, retrieval (by ID, user, hotel, or booking), updating, and soft deletion.

### 2. Zero-Trust Identity Enforcement
When a user creates a review, the request body contains a `user_id` field. However, a malicious user could easily forge this to post reviews as someone else.

**Security Implementation:**
```go
// The client-provided user_id is IGNORED
// Instead, we use the trusted X-User-ID header from AuthInGo
xUserId := r.Header.Get("X-User-ID")
if xUserId != "" {
    if id, err := strconv.ParseInt(xUserId, 10, 64); err == nil {
        payload.UserId = id  // Override with trusted value
    }
}
```

This ensures reviews are **always** attributed to the authenticated user, regardless of what the client sends in the JSON body.

### 3. Cross-Service Booking Verification
Before allowing a review to be created, the service verifies that the referenced `booking_id` actually exists by making a **synchronous HTTP call** to the BookingService:

```go
resp, err := http.Get(
    fmt.Sprintf("http://localhost:3002/api/v1/booking/%d", payload.BookingId)
)
if err != nil || resp.StatusCode != http.StatusOK {
    // Reject the review — booking doesn't exist
    WriteJsonErrorResponse(w, 400, "Invalid booking", err)
    return
}
```

This prevents:
- **Fake reviews** — Users cannot review hotels they never booked
- **Competitor spam** — Bots cannot flood hotels with fabricated reviews
- **Data integrity issues** — Every review is linked to a real, verified booking

### 4. Flexible Query Patterns
The service supports multiple retrieval patterns optimized for different frontend views:

| Endpoint | Use Case |
|----------|----------|
| `GET /reviews/:id` | Single review detail page |
| `GET /reviews` | Admin dashboard — all reviews |
| `GET /reviews/user?user_id=` | User profile — their reviews |
| `GET /reviews/hotel?hotel_id=` | Hotel page — all reviews for this hotel |
| `GET /reviews/booking?booking_id=` | Booking receipt — review for this booking |

### 5. Soft Deletion
Reviews are never physically deleted. Instead, the `deleted_at` timestamp is set, and queries filter by `deleted_at IS NULL`. This preserves historical data for analytics and audit trails.

---

## 🗄️ Database Design (`airbnb_reviews`)

```
┌──────────────────────────────┐
│           reviews             │
├──────────────────────────────┤
│ id            INT PK AUTO    │
│ user_id       INT            │  ← Injected from X-User-ID header
│ booking_id    INT            │  ← Verified against BookingService
│ hotel_id      INT            │
│ comment       TEXT           │  (1-1000 characters, validated)
│ rating        INT            │  (1-5, validated)
│ is_synced     BOOLEAN        │  ← Flag for external sync
│ created_at    DATETIME       │
│ updated_at    DATETIME       │
│ deleted_at    DATETIME NULL  │  ← Soft delete (NULL = active)
└──────────────────────────────┘
```

**Key Fields:**
- `user_id`: Never taken from the request body — always overridden by the `X-User-ID` header from the API Gateway
- `booking_id`: Verified via HTTP call to BookingService before insert
- `is_synced`: Flag indicating whether this review has been synchronized with external aggregation services
- `deleted_at`: Enables soft-delete pattern — `NULL` means the review is active

---

## 📁 Directory Structure

```
ReviewService/
├── main.go                         # Application entry point
├── app/
│   └── application.go              # Server bootstrap, DI wiring, HTTP config
├── config/
│   ├── db/db.go                    # MySQL + GORM connection setup
│   └── env/env.go                  # Environment variable loader
├── controllers/
│   ├── ping.go                     # Health check handler
│   └── review.go                   # All review handlers (CRUD + query variants)
│                                   #   - GetReviewById
│                                   #   - CreateReview (with X-User-ID override + booking verification)
│                                   #   - UpdateReview
│                                   #   - DeleteReview (soft delete)
│                                   #   - GetAllReviews
│                                   #   - GetReviewsByUserId
│                                   #   - GetReviewsByHotelId
│                                   #   - GetReviewsByBookingId
├── db/repositories/
│   └── reviews.go                  # GORM database operations
│                                   #   - Create, FindById, FindAll
│                                   #   - FindByUserId, FindByHotelId, FindByBookingId
│                                   #   - Update, SoftDelete
├── dto/
│   └── review.go                   # Request/Response DTOs
│                                   #   - CreateReviewRequestDTO (with validation tags)
│                                   #   - UpdateReviewRequestDTO
│                                   #   - ReviewResponseDTO
├── middlewares/
│   └── validator.go                # Request body validation using go-playground/validator
├── models/
│   └── review.go                   # Review struct (GORM model)
├── router/
│   ├── router.go                   # Main Chi mux setup
│   └── review_router.go            # Review route group with middleware chains
├── services/
│   └── review_service.go           # Business logic layer
├── utils/
│   └── json.go                     # JSON response helpers (success + error)
├── Makefile                        # Build & run commands
├── go.mod / go.sum                 # Go module dependencies
└── .env                            # Environment configuration
```

---

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/reviews/:id` | Get review by ID |
| GET | `/reviews` | Get all reviews |
| POST | `/reviews` | Create a new review (identity enforced + booking verified) |
| PUT | `/reviews/:id` | Update review (comment + rating only) |
| DELETE | `/reviews/:id` | Soft delete review |
| GET | `/reviews/user?user_id=` | Get reviews by user ID |
| GET | `/reviews/hotel?hotel_id=` | Get reviews by hotel ID |
| GET | `/reviews/booking?booking_id=` | Get reviews by booking ID |

---

## 🛡️ Security Flow for Review Creation

```
Client                    API Gateway (AuthInGo)         ReviewService              BookingService
  │                              │                            │                          │
  │── POST /reviews ────────────►│                            │                          │
  │   { user_id: 999,            │── Validate JWT ──►         │                          │
  │     booking_id: 42,          │── Extract real userId ──►  │                          │
  │     hotel_id: 5,             │── Set X-User-ID: 7 ──────►│                          │
  │     comment: "Great!",       │                            │                          │
  │     rating: 5 }              │                            │── Override user_id = 7   │
  │                              │                            │   (ignore client's 999)  │
  │                              │                            │                          │
  │                              │                            │── GET /booking/42 ──────►│
  │                              │                            │◄── 200 OK ──────────────│
  │                              │                            │                          │
  │                              │                            │── INSERT into reviews    │
  │                              │                            │   (user_id=7, verified)  │
  │◄── 201 Created ─────────────│◄────────────────────────────│                          │
```

---

## 🚀 Setup & Execution

```bash
# 1. Configure .env
PORT=:3004
DB_URL=root:password@tcp(localhost:3306)/airbnb_reviews?parseTime=true

# 2. Install dependencies
go mod tidy

# 3. Run the service (GORM auto-migrates on startup)
go run main.go
# OR use Makefile
make run
```

---

[← Back to Main README](../README.md)
