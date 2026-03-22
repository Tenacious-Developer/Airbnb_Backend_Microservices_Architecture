# 💳 BookingServices — Payment & Transaction Engine

<p align="center">
  <img src="https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white" />
  <img src="https://img.shields.io/badge/Express.js-4.x-000000?style=for-the-badge&logo=express&logoColor=white" />
  <img src="https://img.shields.io/badge/Prisma-ORM-2D3748?style=for-the-badge&logo=prisma&logoColor=white" />
  <img src="https://img.shields.io/badge/Redis-Redlock-DC382D?style=for-the-badge&logo=redis&logoColor=white" />
  <img src="https://img.shields.io/badge/BullMQ-Producer-FF6600?style=for-the-badge" />
</p>

The **BookingService** is the mission-critical financial engine of the Airbnb ecosystem. It handles booking creation, payment confirmation, and event publishing — all protected by **distributed locking** to prevent double-bookings in high-concurrency scenarios.

---

## 🎯 Core Responsibilities

### 1. Booking Creation with Redis Distributed Locks (Redlock)
When two users try to book the same hotel simultaneously, traditional database transactions alone cannot prevent race conditions in a distributed system. The BookingService addresses this with a **Redis Redlock** implementation:

```
1. Client sends POST /api/v1/booking
2. Service acquires a Redis lock on key "hotel:{hotelId}" with TTL
3. Creates a PENDING booking in MySQL
4. Calls HotelService to LOCK room inventory
5. Generates a UUID idempotency key
6. Returns bookingId + idempotencyKey to client
7. Redis lock auto-expires after TTL
```

If the lock cannot be acquired (another booking is in progress), the request fails immediately — preventing double-bookings.

### 2. Cross-Service Inventory Verification
Before finalizing a booking, the service makes a **synchronous HTTP call** to HotelService's inventory lock API:

```typescript
// BookingService → HotelService
POST http://localhost:3001/api/v1/hotels/{hotelId}/inventory/lock
{
  "roomCategoryId": 3,
  "startDate": "2026-04-01",
  "endDate": "2026-04-05",
  "bookingId": 42
}
```

If HotelService responds with `409 Conflict` (no rooms available), the booking is aborted. This ensures physical room availability is always verified before any financial commitment.

### 3. Idempotent Booking Confirmation
To prevent duplicate payments (e.g., client retries due to network timeout), the service uses **idempotency keys**:

```
1. Client receives idempotencyKey from booking creation
2. Client sends POST /api/v1/booking/confirm/{idempotencyKey}
3. Service acquires a row-level lock: SELECT * FROM IdempotencyKey WHERE idemKey = ? FOR UPDATE
4. Checks if already finalized → if yes, returns error (prevents double processing)
5. Updates booking status to CONFIRMED
6. Marks idempotency key as finalized
7. All within a single database transaction
```

### 4. Asynchronous Email Event Publishing (BullMQ)
After confirming a booking, the service publishes a `payload:mail` event to Redis via BullMQ. The NotificationService consumes this event asynchronously:

```typescript
await addEmailToQueue({
  to: "user@example.com",
  subject: "Your Booking is Confirmed!",
  templateId: "booking_confirmation",
  params: { name, hotelId, totalGuests, bookingAmount, appName }
});
```

The producer is configured with **exponential backoff retries** (3 attempts, starting at 2000ms delay) to handle transient failures gracefully.

### 5. Booking Retrieval (Cross-Service Verification)
Exposes a `GET /api/v1/booking/:id` endpoint that the ReviewService calls to verify a user actually has a valid booking before allowing them to submit a review.

---

## 🗄️ Database Design (`airbnb_booking_dev`)

```
┌──────────────────────────────┐
│          bookings             │
├──────────────────────────────┤
│ id              INT PK AUTO  │
│ user_id         INT          │
│ hotel_id        INT          │
│ total_guests    INT          │
│ booking_amount  FLOAT        │
│ status          ENUM         │  (PENDING | CONFIRMED | CANCELLED)
│ created_at      DATETIME     │
│ updated_at      DATETIME     │
└──────────────┬───────────────┘
               │ 1:1
               ▼
┌──────────────────────────────┐
│      idempotency_keys        │
├──────────────────────────────┤
│ idem_key       UUID PK      │  ← Generated unique key
│ booking_id     INT FK        │  → bookings.id
│ finalized      BOOLEAN       │  ← true = already processed
│ created_at     DATETIME      │
│ updated_at     DATETIME      │
└──────────────────────────────┘
```

**Key Design Decision:** The `SELECT ... FOR UPDATE` pattern on IdempotencyKey rows provides pessimistic locking within the MySQL transaction, ensuring exactly-once payment processing even under concurrent retry scenarios.

---

## 📁 Directory Structure

```
BookingServices/
└── src/
    ├── server.ts                        # Express bootstrap + middleware chain
    ├── config/
    │   ├── index.ts                     # Server config (PORT, LOCK_TTL, etc.)
    │   ├── logger.config.ts             # Winston logger
    │   └── redis.config.ts              # Redis + Redlock setup
    ├── controllers/
    │   ├── booking.controller.ts        # Create, Confirm, GetById handlers
    │   └── ping.controller.ts           # Health check
    ├── dto/
    │   ├── booking.dto.ts               # CreateBookingDTO (userId, hotelId, roomCategoryId, dates, guests, amount)
    │   └── notification.dto.ts          # NotificationDto (to, subject, templateId, params)
    ├── middlewares/
    │   ├── correlation.middleware.ts     # Request ID tracking
    │   └── error.middleware.ts          # Global error handler
    ├── prisma/
    │   └── client.ts                    # Prisma client initialization with query logging
    ├── producers/
    │   └── email.producer.ts            # BullMQ email producer with exponential backoff
    ├── queues/
    │   └── email.queue.ts               # BullMQ queue definition
    ├── repositories/
    │   └── booking.repository.ts        # All Prisma queries (create, confirm, lock, finalize, cancel)
    ├── routers/v1/
    │   ├── index.router.ts              # V1 route aggregator
    │   ├── booking.router.ts            # POST /, POST /confirm/:key, GET /:id
    │   └── ping.router.ts               # Health check route
    ├── services/
    │   └── booking.service.ts           # Core business logic (lock → create → inventory → confirm → email)
    ├── validators/
    │   ├── index.ts                     # Validation middleware factory
    │   ├── booking.validator.ts         # Zod booking schema
    │   └── ping.validator.ts            # Zod ping schema
    └── utils/
        ├── errors/app.error.ts          # Custom error hierarchy (BadRequest, NotFound, Internal)
        ├── generateIdempotencyKey.ts    # UUID v4 generator
        └── helpers/request.helpers.ts   # Request parsing utilities
```

---

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/booking` | Create a new booking (acquires Redis lock + inventory lock) |
| POST | `/api/v1/booking/confirm/:idempotencyKey` | Confirm booking + publish email event |
| GET | `/api/v1/booking/:id` | Get booking by ID (used by ReviewService) |
| GET | `/api/v1/ping` | Health check |

---

## 🔄 Complete Booking Flow

```
Client                  BookingService             Redis            HotelService          NotificationService
  │                          │                       │                    │                        │
  │── POST /booking ──────►  │                       │                    │                        │
  │                          │── ACQUIRE LOCK ──────►│                    │                        │
  │                          │◄── LOCK OK ──────────│                    │                        │
  │                          │── INSERT booking ──►  DB                   │                        │
  │                          │── POST /inventory/lock ──────────────────►│                        │
  │                          │◄── 200 OK (locked) ──────────────────────│                        │
  │                          │── GENERATE idem key ──►DB                  │                        │
  │◄── { bookingId, key } ──│                       │                    │                        │
  │                          │                       │                    │                        │
  │── POST /confirm/:key ──►│                       │                    │                        │
  │                          │── SELECT FOR UPDATE ──►DB                  │                        │
  │                          │── UPDATE CONFIRMED ──► DB                  │                        │
  │                          │── FINALIZE key ──────► DB                  │                        │
  │                          │── PUBLISH email ──────────────────────────────────────────────────►│
  │◄── { confirmed } ──────│                       │                    │                        │
  │                          │                       │                    │         SEND EMAIL ──► 📧
```

---

## 🚀 Setup & Execution

```bash
# 1. Configure .env
PORT=3002
DATABASE_URL="mysql://root:password@localhost:3306/airbnb_booking_dev"
REDIS_URL=redis://localhost:6379
LOCK_TTL=2000

# 2. Install dependencies
npm install

# 3. Generate Prisma client + push schema
npx prisma generate
npx prisma db push

# 4. Start the service
npm run dev
```

---

[← Back to Main README](../README.md)