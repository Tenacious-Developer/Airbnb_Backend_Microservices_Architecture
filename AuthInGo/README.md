# 🔐 AuthInGo — API Gateway & Identity Service

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/Chi-v5-FF6347?style=for-the-badge" />
  <img src="https://img.shields.io/badge/MySQL-8.0-4479A1?style=for-the-badge&logo=mysql&logoColor=white" />
  <img src="https://img.shields.io/badge/JWT-Auth-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white" />
</p>

**AuthInGo** serves as the **unified API Gateway** and **Identity Provider** for the entire Airbnb microservices ecosystem. Every client request — whether for hotels, bookings, or reviews — passes through this service first.

---

## 🎯 Core Responsibilities

### 1. Authentication (JWT)
- Users register and login via `/register` and `/login` endpoints
- On successful login, a cryptographically signed **JSON Web Token (JWT)** is issued containing the user's `id` and `email`
- All subsequent requests must include `Authorization: Bearer <token>` 
- The `JWTAuthMiddleware` validates tokens using `golang-jwt/jwt/v5` and extracts claims into the request context

### 2. Role-Based Access Control (RBAC)
The system implements a full RBAC model with three middleware variants:
- **`JWTAuthMiddleware`** — Validates the JWT token and injects `UserID` + `Email` into context
- **`RequireAllRoles(roles...)`** — User must have ALL specified roles (AND logic)
- **`RequireAnyRole(roles...)`** — User must have AT LEAST ONE role (OR logic)

Roles are queried from the database via the injected `UserRoleRepository`, avoiding per-request DB connection leaks.

### 3. Reverse Proxy (API Gateway)
AuthInGo uses Go's `net/http/httputil.ReverseProxy` to transparently route traffic to internal microservices:

| Incoming Route | Target Service | Port |
|---------------|----------------|------|
| `/api/v1/hotels/*` | HotelService | 3001 |
| `/api/v1/room-generation/*` | HotelService | 3001 |
| `/api/v1/scheduler/*` | HotelService | 3001 |
| `/api/v1/booking/*` | BookingService | 3002 |
| `/reviews/*` | ReviewService | 3004 |

### 4. Zero-Trust Identity Injection
The proxy's custom `Director` function:
1. Strips the route prefix before forwarding (e.g., `/api/v1/hotels/5` → `/5`)
2. Extracts the authenticated `UserID` from the Go context
3. Injects it as an `X-User-ID` HTTP header into the proxied request
4. Downstream services **trust this header exclusively** — never the client body

---

## 🗄️ Database Design (`auth_dev`)

```
┌─────────────────────┐       ┌──────────────────────┐
│       users          │       │        roles          │
├─────────────────────┤       ├──────────────────────┤
│ id         INT PK   │       │ id          INT PK   │
│ username   VARCHAR   │       │ name        VARCHAR   │
│ email      VARCHAR   │       │ description VARCHAR   │
│ password   VARCHAR   │       │ created_at  DATETIME  │
│ created_at DATETIME  │       │ updated_at  DATETIME  │
│ updated_at DATETIME  │       └──────────┬───────────┘
└──────────┬──────────┘                   │
           │                              │
           │          ┌───────────────────┴───────────┐
           │          │         user_roles             │
           └──────────┤  user_id      INT FK           │
                      │  role_id      INT FK           │
                      └───────────────────────────────┘

┌─────────────────────────┐      ┌──────────────────────────┐
│      permissions         │      │    role_permissions       │
├─────────────────────────┤      ├──────────────────────────┤
│ id          INT PK      │      │ id              INT PK   │
│ name        VARCHAR      │      │ role_id         INT FK   │
│ description VARCHAR      │      │ permission_id   INT FK   │
│ resource    VARCHAR      │      │ created_at      DATETIME │
│ action      VARCHAR      │      │ updated_at      DATETIME │
│ created_at  DATETIME     │      └──────────────────────────┘
│ updated_at  DATETIME     │
└─────────────────────────┘
```

---

## 📁 Directory Structure

```
AuthInGo/
├── main.go                      # Application entry point
├── app/
│   └── application.go           # Server bootstrap, DI wiring, HTTP server config
├── config/
│   ├── db/db.go                 # MySQL connection setup
│   └── env/env.go               # Environment variable loader
├── controllers/
│   ├── ping.go                  # Health check handler
│   ├── user.go                  # Register, Login, Profile handlers
│   └── role.go                  # Role CRUD, assignment handlers
├── db/repositories/
│   ├── users.go                 # User CRUD operations
│   ├── roles.go                 # Role CRUD operations
│   ├── permissions.go           # Permission queries
│   ├── role_permissions.go      # Role-Permission junction
│   └── user_roles.go            # User-Role junction + HasAllRoles/HasAnyRole
├── dto/
│   ├── auth.go                  # RegisterDTO, LoginDTO
│   └── role.go                  # CreateRoleDTO, AssignRoleDTO
├── middlewares/
│   ├── auth.go                  # JWTAuthMiddleware, RequireAllRoles, RequireAnyRole
│   ├── rate_limiter.go          # Token bucket rate limiter
│   ├── sample.go                # Example middleware
│   └── validator.go             # Request body validation
├── models/
│   ├── user.go                  # User struct
│   └── rbac.go                  # Role, Permission, RolePermission structs
├── router/
│   ├── router.go                # Main Chi mux + proxy route registration
│   ├── user_router.go           # User route group
│   └── role_router.go           # Role route group
├── services/
│   ├── user_service.go          # User business logic
│   └── role_service.go          # Role business logic
├── utils/
│   ├── auth.go                  # JWT generation, password hashing (bcrypt)
│   ├── context.go               # Type-safe context keys
│   ├── json.go                  # JSON response helpers
│   ├── proxy.go                 # ReverseProxy + X-User-ID injection
│   └── stringformat.go          # String utilities
├── Makefile                     # Build & run commands
├── go.mod / go.sum              # Go module dependencies
└── .env                         # Environment configuration
```

---

## 🚀 Setup & Execution

```bash
# 1. Configure .env
PORT=:3000
DB_URL=root:password@tcp(localhost:3306)/auth_dev?parseTime=true
JWT_SECRET=your_secret_key

# 2. Install dependencies
go mod tidy

# 3. Run the service
go run main.go
# OR use Makefile
make run
```

---

## 🔌 API Endpoints

| Method | Endpoint | Auth Required | Description |
|--------|----------|:------------:|-------------|
| GET | `/ping` | ❌ | Health check |
| POST | `/register` | ❌ | Register new user |
| POST | `/login` | ❌ | Login and get JWT |
| GET | `/profile` | ✅ | Get current user profile |
| POST | `/roles` | ✅ + ADMIN | Create a new role |
| POST | `/roles/assign` | ✅ + ADMIN | Assign role to user |
| `/*` | Proxied routes | ✅ | Forwarded to internal services |

---

[← Back to Main README](../README.md)
