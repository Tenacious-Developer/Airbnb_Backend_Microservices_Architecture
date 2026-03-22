# 🏨 Airbnb Backend — Distributed Microservices Architecture

<p align="center">
  <img src="https://img.shields.io/badge/Architecture-Microservices-blue?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Go-1.22-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white" />
  <img src="https://img.shields.io/badge/MySQL-8.0-4479A1?style=for-the-badge&logo=mysql&logoColor=white" />
  <img src="https://img.shields.io/badge/Redis-7.x-DC382D?style=for-the-badge&logo=redis&logoColor=white" />
  <img src="https://img.shields.io/badge/BullMQ-Queue-FF6600?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Prisma-ORM-2D3748?style=for-the-badge&logo=prisma&logoColor=white" />
  <img src="https://img.shields.io/badge/Sequelize-ORM-52B0E7?style=for-the-badge&logo=sequelize&logoColor=white" />
</p>

---

A production-grade, fully distributed backend system modeled after **Airbnb**, built from the ground up to demonstrate real-world software engineering practices. The system is composed of **5 independently deployable microservices**, each owning its own database, business logic, and communication protocols — connected through an **API Gateway** that handles authentication, authorization, and intelligent traffic routing.

This is **not** a simple CRUD app. It demonstrates:
- Distributed transaction management with **Redis Redlocks**
- Asynchronous event-driven communication via **BullMQ**
- Cross-service synchronous verification (inventory locking, booking validation)
- Role-Based Access Control (RBAC) with **JWT + middleware chains**
- N+1 query elimination and batch database optimization strategies
- Zero-trust identity propagation across service boundaries

---

## 📐 High-Level System Architecture

```
                                    ┌─────────────────────────────┐
                                    │         CLIENT APPS         │
                                    │   (Web / Mobile / Postman)  │
                                    └──────────────┬──────────────┘
                                                   │ HTTP/REST
                                                   ▼
                              ┌─────────────────────────────────────────┐
                              │         🔐 AuthInGo (API Gateway)       │
                              │              Go · Port 3000             │
                              │                                         │
                              │  • JWT Authentication & Validation      │
                              │  • RBAC (Role-Based Access Control)     │
                              │  • Reverse Proxy to internal services   │
                              │  • X-User-ID Header Injection           │
                              │  • Rate Limiting                        │
                              └──┬──────────┬──────────┬───────────────┘
                                 │          │          │
                    ┌────────────┘          │          └──────────────┐
                    ▼                       ▼                        ▼
    ┌───────────────────────┐  ┌────────────────────────┐  ┌──────────────────────┐
    │  🏨 HotelService      │  │  💳 BookingService      │  │  ⭐ ReviewService     │
    │  TypeScript · :3001   │  │  TypeScript · :3002     │  │  Go · :3004          │
    │                       │  │                        │  │                      │
    │  • Hotel CRUD         │  │  • Booking creation    │  │  • Review CRUD       │
    │  • Room Generation    │  │  • Idempotency Keys    │  │  • Identity override │
    │  • Inventory Locking  │  │  • Distributed Locks   │  │  • Booking verify    │
    │  • Scheduler Jobs     │  │  • Payment flow        │  │                      │
    │                       │  │  • Email event publish  │  │                      │
    │  DB: airbnb_hotel_dev │  │  DB: airbnb_booking_dev│  │  DB: airbnb_reviews  │
    │  ORM: Sequelize       │  │  ORM: Prisma           │  │  ORM: GORM           │
    └───────────────────────┘  └───────────┬────────────┘  └──────────────────────┘
                    ▲                      │                        │
                    │ HTTP (Lock Inventory)│                        │ HTTP (Verify Booking)
                    └──────────────────────┘                        │
                                                                   ▼
                                           ┌────────────────────────────────────┐
                                           │  💳 BookingService (GET /booking)   │
                                           └────────────────────────────────────┘
    
    ┌─────────────────────────────────────────────────────────────────────────────┐
    │                        📫 NotificationService (Worker)                      │
    │                         TypeScript · Port 3003                              │
    │                                                                             │
    │  • BullMQ Consumer (listens on Redis queue)                                │
    │  • Handlebars email templating                                              │
    │  • Nodemailer SMTP delivery                                                │
    │  • Exponential backoff retry (3 attempts)                                  │
    └────────────────────────────────┬────────────────────────────────────────────┘
                                     │
                                     ▼
                              ┌──────────────┐
                              │ Redis Cluster │
                              │  (BullMQ +    │
                              │   Redlocks)   │
                              └──────────────┘
```

---

## 🧩 Microservices Overview

### 🔐 [AuthInGo — API Gateway & Identity Service](./AuthInGo/README.md)
| Property | Detail |
|----------|--------|
| **Language** | Go 1.22 |
| **Router** | go-chi/chi v5 |
| **Database** | MySQL (`auth_dev`) |
| **Port** | 3000 |
| **Key Features** | JWT auth, RBAC middleware, reverse proxy, `X-User-ID` injection, rate limiting |

The single entry point for all client traffic. Validates JWTs, enforces role-based permissions, and transparently proxies requests to downstream services with trusted identity headers.

---

### 🏨 [HotelService — Property Management System](./HotelService/README.md)
| Property | Detail |
|----------|--------|
| **Language** | TypeScript (Node.js) |
| **Framework** | Express.js |
| **ORM** | Sequelize |
| **Database** | MySQL (`airbnb_hotel_dev`) |
| **Port** | 3001 |
| **Key Features** | Hotel CRUD, batch room generation, inventory locking API, BullMQ room scheduler |

Manages the complete lifecycle of hotel properties, room categories (SINGLE, DOUBLE, FAMILY, DELUXE, SUITE), and the physical room availability matrix. Exposes a critical internal API for BookingService to lock inventory before payment finalization.

---

### 💳 [BookingServices — Payment & Transaction Engine](./BookingServices/README.md)
| Property | Detail |
|----------|--------|
| **Language** | TypeScript (Node.js) |
| **Framework** | Express.js |
| **ORM** | Prisma |
| **Database** | MySQL (`airbnb_booking_dev`) |
| **Port** | 3002 |
| **Key Features** | Redis Redlocks, idempotency keys, cross-service inventory locking, BullMQ event publishing |

The financial heart of the system. Handles booking creation with distributed locking to prevent double-bookings, communicates with HotelService to reserve rooms, and publishes confirmation events to the notification queue.

---

### 📫 [NotificationService — Async Email Worker](./NotificationService/README.md)
| Property | Detail |
|----------|--------|
| **Language** | TypeScript (Node.js) |
| **Queue** | BullMQ (Redis-backed) |
| **Templating** | Handlebars (.hbs) |
| **Email** | Nodemailer (SMTP) |
| **Port** | 3003 |
| **Key Features** | Event-driven consumer, exponential backoff retries, dynamic email templates |

A headless background worker that consumes booking events from the Redis queue and dispatches personalized emails using Handlebars templates. Completely decoupled from the request-response cycle.

---

### ⭐ [ReviewService — User Reviews Engine](./ReviewService/README.md)
| Property | Detail |
|----------|--------|
| **Language** | Go 1.20+ |
| **Router** | go-chi/chi v5 |
| **ORM** | GORM |
| **Database** | MySQL (`airbnb_reviews`) |
| **Port** | 3004 |
| **Key Features** | Zero-trust identity enforcement, cross-service booking verification, soft deletes |

Go-based service optimized for read-heavy review operations. Enforces that only authenticated users with verified bookings can submit reviews — preventing fake review attacks.

---

## 🔄 Inter-Service Communication Flow

The microservices communicate through two patterns:

### 1. Synchronous HTTP (Request-Response)
```
BookingService ──POST──► HotelService:/inventory/lock
                         (Lock rooms before payment)

ReviewService  ──GET───► BookingService:/booking/:id
                         (Verify booking exists before review)
```

### 2. Asynchronous Events (Fire-and-Forget via BullMQ)
```
BookingService ──PUBLISH──► Redis Queue ──CONSUME──► NotificationService
                           (payload:mail)            (Send confirmation email)
```

---

## 🗃️ Database Architecture

Each microservice owns its own isolated database (Database-per-Service pattern):

| Service | Database | ORM | Tables |
|---------|----------|-----|--------|
| AuthInGo | `auth_dev` | Raw SQL | `users`, `roles`, `permissions`, `role_permissions`, `user_roles` |
| HotelService | `airbnb_hotel_dev` | Sequelize | `hotels`, `room_categories`, `rooms` |
| BookingService | `airbnb_booking_dev` | Prisma | `bookings`, `idempotency_keys` |
| ReviewService | `airbnb_reviews` | GORM | `reviews` |

---

## 🛡️ Security Architecture

| Layer | Mechanism | Description |
|-------|-----------|-------------|
| **Authentication** | JWT (Bearer Token) | Clients authenticate via `/register` and `/login` endpoints in AuthInGo |
| **Authorization** | RBAC Middleware | `RequireAllRoles()` and `RequireAnyRole()` enforce fine-grained access |
| **Identity Propagation** | `X-User-ID` Header | Gateway injects trusted user identity; downstream services never trust client-provided user IDs |
| **Idempotency** | UUID-based Keys | BookingService generates unique idempotency keys to prevent duplicate payment processing |
| **Distributed Locking** | Redis Redlock | Prevents concurrent bookings for the same hotel from causing race conditions |

---

## 🧰 Complete Technology Stack

| Category | Technologies |
|----------|-------------|
| **Languages** | Go 1.22, TypeScript 5.x |
| **Frameworks** | Express.js, go-chi/chi |
| **ORMs** | Sequelize, Prisma, GORM |
| **Databases** | MySQL 8.0 (4 isolated databases) |
| **Caching/Queue** | Redis, BullMQ, Redlock |
| **Auth** | JWT (golang-jwt), Bcrypt |
| **Email** | Nodemailer, Handlebars |
| **Validation** | Zod (TS), go-playground/validator (Go) |
| **Logging** | Winston (TS), fmt (Go) |
| **Architecture** | Microservices, API Gateway, Event-Driven, Database-per-Service |

---

## 📁 Project Structure

```
Airbnb/
├── AuthInGo/                    # 🔐 API Gateway + Auth (Go)
│   ├── app/                     #    Application bootstrap
│   ├── config/                  #    DB + env configuration
│   ├── controllers/             #    User, Role, Ping handlers
│   ├── db/repositories/         #    User, Role, Permission repos
│   ├── dto/                     #    Auth & Role DTOs
│   ├── middlewares/             #    JWT Auth, RBAC, Rate Limiter
│   ├── models/                  #    User, Role, Permission models
│   ├── router/                  #    Chi router + proxy routes
│   ├── services/                #    User & Role services
│   ├── utils/                   #    Proxy, JWT, JSON helpers
│   └── main.go                  #    Entry point
│
├── HotelService/                # 🏨 Property Management (TS)
│   └── src/
│       ├── config/              #    Server, Redis, Logger config
│       ├── controllers/         #    Hotel, RoomGen, Scheduler
│       ├── db/models/           #    Hotel, Room, RoomCategory
│       ├── db/migrations/       #    9 Sequelize migrations
│       ├── dto/                 #    Hotel & RoomGen DTOs
│       ├── middlewares/         #    Correlation ID, Error handler
│       ├── processors/          #    BullMQ room generation worker
│       ├── producers/           #    Room generation job producer
│       ├── queues/              #    Room generation queue
│       ├── repositories/        #    Base, Hotel, Room, Category repos
│       ├── routers/v1/          #    Hotel, RoomGen, Scheduler routes
│       ├── scheduler/           #    Cron-based room scheduler
│       ├── services/            #    Hotel + RoomGen business logic
│       ├── validators/          #    Zod schemas
│       └── server.ts            #    Express bootstrap
│
├── BookingServices/             # 💳 Booking Engine (TS)
│   └── src/
│       ├── config/              #    Server, Redis, Logger config
│       ├── controllers/         #    Booking + Ping handlers
│       ├── dto/                 #    Booking + Notification DTOs
│       ├── middlewares/         #    Correlation ID, Error handler
│       ├── prisma/              #    Prisma client setup
│       ├── producers/           #    BullMQ email producer
│       ├── queues/              #    Email queue definition
│       ├── repositories/        #    Booking repo (Prisma)
│       ├── routers/v1/          #    Booking + Ping routes
│       ├── services/            #    Booking business logic
│       ├── validators/          #    Zod booking schemas
│       └── server.ts            #    Express bootstrap
│
├── NotificationService/         # 📫 Email Worker (TS)
│   └── src/
│       ├── config/              #    Redis, Mailer, Logger config
│       ├── processor/           #    BullMQ email consumer
│       ├── producers/           #    Email producer (shared queue)
│       ├── queues/              #    Mailer queue definition
│       ├── services/            #    Nodemailer send logic
│       ├── templates/mailer/    #    Handlebars email templates
│       └── server.ts            #    Worker bootstrap
│
├── ReviewService/               # ⭐ Reviews Engine (Go)
│   ├── app/                     #    Application bootstrap
│   ├── config/                  #    DB + env configuration
│   ├── controllers/             #    Review + Ping handlers
│   ├── db/repositories/         #    Review repository (GORM)
│   ├── dto/                     #    Review request/response DTOs
│   ├── middlewares/             #    Request validator
│   ├── models/                  #    Review model
│   ├── router/                  #    Chi router setup
│   ├── services/                #    Review business logic
│   ├── utils/                   #    JSON response helpers
│   └── main.go                  #    Entry point
│
└── README.md                    #  ← You are here
```

---

## 🚀 Getting Started

### Prerequisites
- **Go** 1.20+
- **Node.js** 18+
- **MySQL** 8.0
- **Redis** 7.x

### Quick Start
```bash
# 1. Start all databases (MySQL + Redis must be running)

# 2. AuthInGo (Terminal 1)
cd AuthInGo && go mod tidy && go run main.go

# 3. HotelService (Terminal 2)
cd HotelService && npm install && npm run dev

# 4. BookingService (Terminal 3)
cd BookingServices && npm install && npx prisma generate && npm run dev

# 5. NotificationService (Terminal 4)
cd NotificationService && npm install && npm run dev

# 6. ReviewService (Terminal 5)
cd ReviewService && go mod tidy && go run main.go
```

All traffic flows through the API Gateway at `http://localhost:3000`.

---

## 📝 API Reference (via Gateway)

| Method | Endpoint | Service | Description |
|--------|----------|---------|-------------|
| POST | `/register` | AuthInGo | Register a new user |
| POST | `/login` | AuthInGo | Login and receive JWT |
| GET | `/api/v1/hotels` | HotelService | List all hotels |
| POST | `/api/v1/hotels` | HotelService | Create a new hotel |
| GET | `/api/v1/hotels/:id` | HotelService | Get hotel by ID |
| PUT | `/api/v1/hotels/:id` | HotelService | Update hotel |
| DELETE | `/api/v1/hotels/:id` | HotelService | Soft delete hotel |
| POST | `/api/v1/hotels/:id/inventory/lock` | HotelService | Lock room inventory (internal) |
| POST | `/api/v1/booking` | BookingService | Create a new booking |
| POST | `/api/v1/booking/confirm/:key` | BookingService | Confirm booking with idempotency key |
| GET | `/api/v1/booking/:id` | BookingService | Get booking details |
| GET | `/reviews` | ReviewService | Get all reviews |
| POST | `/reviews` | ReviewService | Create a review |
| PUT | `/reviews/:id` | ReviewService | Update a review |
| DELETE | `/reviews/:id` | ReviewService | Soft delete a review |
| GET | `/reviews/user?user_id=` | ReviewService | Get reviews by user |
| GET | `/reviews/hotel?hotel_id=` | ReviewService | Get reviews by hotel |
| GET | `/reviews/booking?booking_id=` | ReviewService | Get reviews by booking |

---

## 🎯 Key Engineering Decisions

1. **Database-per-Service**: Each microservice has its own MySQL database, ensuring loose coupling and independent scaling.
2. **API Gateway Pattern**: Single entry point simplifies client integration and centralizes cross-cutting concerns (auth, logging, rate limiting).
3. **Distributed Locking**: Redis Redlocks prevent race conditions in high-concurrency booking scenarios.
4. **Event-Driven Architecture**: BullMQ decouples the booking confirmation from email delivery, improving response times and resilience.
5. **Zero-Trust Identity**: Downstream services never trust client-provided user IDs — only the gateway-injected `X-User-ID` header.
6. **Idempotency Keys**: UUID-based keys prevent duplicate payment processing in case of network retries.

---

<p align="center">
  <b>Built as a comprehensive demonstration of production-grade distributed systems engineering.</b>
</p>
