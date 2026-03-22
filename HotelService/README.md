# 🏨 HotelService — Property Management System

<p align="center">
  <img src="https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white" />
  <img src="https://img.shields.io/badge/Express.js-4.x-000000?style=for-the-badge&logo=express&logoColor=white" />
  <img src="https://img.shields.io/badge/Sequelize-6.x-52B0E7?style=for-the-badge&logo=sequelize&logoColor=white" />
  <img src="https://img.shields.io/badge/MySQL-8.0-4479A1?style=for-the-badge&logo=mysql&logoColor=white" />
  <img src="https://img.shields.io/badge/BullMQ-Worker-FF6600?style=for-the-badge" />
</p>

The **HotelService** is the central Property Management System (PMS) that manages the complete lifecycle of hotel properties, room categories, and the physical room availability inventory. It also exposes a critical **internal inventory locking API** consumed by the BookingService during payment transactions.

---

## 🎯 Core Responsibilities

### 1. Hotel Management (CRUD)
Full lifecycle management for hotel properties including creation, retrieval, update, and soft-delete operations. Each hotel has metadata including name, address, type, and aggregated rating scores.

### 2. Room Category System
Hotels contain multiple **Room Categories** defining the tier of accommodation:

| Category | Description |
|----------|-------------|
| `SINGLE` | Single occupancy room |
| `DOUBLE` | Double occupancy room |
| `FAMILY` | Family-sized room |
| `DELUXE` | Premium tier room |
| `SUITE` | Luxury suite |

Each category defines a `base_price` and `roomCount` (total physical rooms of that type).

### 3. Batch Room Generation Engine
The room generation system creates individual room availability records across date ranges. This is the engine that populates the availability matrix for the booking system.

**Performance Optimization — N+1 Query Elimination:**
The original implementation queried the database for each individual date to check if a room already existed — creating an O(N) query loop. For large date ranges (e.g., 365 days × 100 rooms = 36,500 queries), this caused severe performance degradation.

**Solution:** We refactored the implementation to:
1. **Batch-fetch** all existing rooms for the date range in a single query using `findByRoomCategoryIdAndDateRange()`
2. Build a **HashSet** of existing dates for O(1) lookup instead of O(N) array scanning
3. **Bulk-insert** all new rooms in a single database call using `bulkCreate()`

This reduced the operation from **36,500 queries** down to **2 queries** (one read, one write).

### 4. Inventory Locking API (Cross-Service)
When the BookingService begins a booking transaction, it calls this API to **lock room inventory** before processing payment:

```
POST /api/v1/hotels/:hotelId/inventory/lock

Body:
{
  "roomCategoryId": 3,
  "startDate": "2026-04-01",
  "endDate": "2026-04-05",
  "bookingId": 42
}

Response (200): { "success": true, "message": "Successfully locked 4 availability blocks" }
Response (409): { "success": false, "message": "No inventory available for requested dates" }
```

The lock is implemented by setting the `bookingId` column on matching room rows where `bookingId IS NULL`.

### 5. Scheduled Room Generation
A cron-based scheduler (`roomScheduler.ts`) automatically triggers room generation jobs via BullMQ to ensure room availability is always populated ahead of time.

---

## 🗄️ Database Design (`airbnb_hotel_dev`)

```
┌─────────────────────────────┐
│           hotels             │
├─────────────────────────────┤
│ id            INT PK AUTO   │
│ name          VARCHAR        │
│ address       VARCHAR        │
│ hotel_type    VARCHAR        │
│ rating_avg    FLOAT NULL     │
│ rating_count  INT NULL       │
│ created_at    DATETIME       │
│ updated_at    DATETIME       │
│ deleted_at    DATETIME NULL  │  ← Soft delete
└──────────────┬──────────────┘
               │ 1:N
               ▼
┌─────────────────────────────┐
│      room_categories         │
├─────────────────────────────┤
│ id            INT PK AUTO   │
│ hotel_id      INT FK        │ → hotels.id
│ room_type     ENUM          │   (SINGLE|DOUBLE|FAMILY|DELUXE|SUITE)
│ price         INT           │
│ room_count    INT           │
│ created_at    DATETIME       │
│ updated_at    DATETIME       │
│ deleted_at    DATETIME NULL  │
└──────────────┬──────────────┘
               │ 1:N
               ▼
┌─────────────────────────────┐
│           rooms              │
├─────────────────────────────┤
│ id                INT PK    │
│ hotel_id          INT FK    │ → hotels.id
│ room_category_id  INT FK    │ → room_categories.id
│ room_no           INT       │
│ date_of_availability DATE   │   ← One row per room per night
│ booking_id        INT NULL  │   ← NULL = available, SET = locked
│ created_at        DATETIME  │
│ updated_at        DATETIME  │
│ deleted_at        DATETIME  │
└─────────────────────────────┘
```

**Key Design Decision:** Each row in the `rooms` table represents one room for one night. This "exploded" calendar approach allows precise availability checking and atomic locking via simple `UPDATE` queries.

---

## 📁 Directory Structure

```
HotelService/
└── src/
    ├── server.ts                         # Express bootstrap + middleware registration
    ├── config/
    │   ├── config.ts                     # Environment variable loading
    │   ├── index.ts                      # Config exports
    │   ├── logger.config.ts              # Winston logger setup
    │   └── redis.config.ts               # Redis/BullMQ connection
    ├── controllers/
    │   ├── hotel.controller.ts           # Hotel CRUD + inventory lock handler
    │   ├── ping.controller.ts            # Health check
    │   ├── roomGeneration.controller.ts  # Manual room generation trigger
    │   └── roomScheduler.controller.ts   # Scheduler management
    ├── db/
    │   ├── models/
    │   │   ├── sequelize.ts              # Sequelize instance
    │   │   ├── hotel.ts                  # Hotel model definition
    │   │   ├── roomCategory.ts           # RoomCategory model + ENUM
    │   │   └── room.ts                   # Room model (with bookingId lock field)
    │   ├── migrations/                   # 9 Sequelize migration files
    │   └── seeders/                      # Test seed data
    ├── dto/
    │   ├── hotel.dto.ts                  # CreateHotelDTO type
    │   └── roomGeneration.dto.ts         # RoomGenerationJob type
    ├── middlewares/
    │   ├── correlation.middleware.ts      # Request correlation ID tracking
    │   └── error.middleware.ts            # Global error handler
    ├── processors/
    │   └── roomGeneration.processor.ts   # BullMQ worker for async room generation
    ├── producers/
    │   └── roomGeneration.producer.ts    # Adds room generation jobs to queue
    ├── queues/
    │   └── roomGeneration.queue.ts       # BullMQ queue definition
    ├── repositories/
    │   ├── base.repositories.ts          # Abstract base repository pattern
    │   ├── hotel.repositories.ts         # Hotel DB operations
    │   ├── room.repository.ts            # Room queries + lockAvailableRooms()
    │   └── roomCategory.repository.ts    # RoomCategory queries
    ├── routers/v1/
    │   ├── index.router.ts               # V1 route aggregator
    │   ├── hotel.router.ts               # Hotel routes + inventory lock route
    │   ├── ping.router.ts                # Ping routes
    │   ├── roomGeneration.router.ts      # Room generation routes
    │   └── roomScheduler.router.ts       # Scheduler routes
    ├── scheduler/
    │   └── roomScheduler.ts              # Cron job for auto room generation
    ├── services/
    │   ├── hotel.service.ts              # Hotel logic + lockInventoryService()
    │   └── roomGeneration.service.ts     # Batch room generation + N+1 fix
    ├── validators/
    │   ├── index.ts                      # Validation middleware factory
    │   ├── hotel.validator.ts            # Zod hotel schema
    │   └── ping.validator.ts             # Zod ping schema
    └── utils/
        ├── errors/app.error.ts           # Custom error classes
        └── helpers/request.helpers.ts    # Request parsing utilities
```

---

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/hotels` | List all hotels |
| GET | `/api/v1/hotels/:hotelId` | Get hotel by ID |
| POST | `/api/v1/hotels` | Create a new hotel |
| PUT | `/api/v1/hotels/:hotelId` | Update hotel |
| DELETE | `/api/v1/hotels/:hotelId` | Soft delete hotel |
| POST | `/api/v1/hotels/:hotelId/inventory/lock` | Lock room inventory (internal) |
| POST | `/api/v1/room-generation` | Trigger batch room generation |
| POST | `/api/v1/scheduler/start` | Start auto room generation scheduler |

---

## 🚀 Setup & Execution

```bash
# 1. Configure .env
PORT=3001
DB_HOST=localhost
DB_PORT=3306
DB_NAME=airbnb_hotel_dev
DB_USER=root
DB_PASSWORD=password
REDIS_URL=redis://localhost:6379

# 2. Install dependencies
npm install

# 3. Run migrations
npx sequelize-cli db:migrate

# 4. Start the service
npm run dev
```

---

[← Back to Main README](../README.md)
