# 📫 NotificationService — Async Email Worker

<p align="center">
  <img src="https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white" />
  <img src="https://img.shields.io/badge/BullMQ-Consumer-FF6600?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Redis-7.x-DC382D?style=for-the-badge&logo=redis&logoColor=white" />
  <img src="https://img.shields.io/badge/Handlebars-Templates-F38020?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Nodemailer-SMTP-22B573?style=for-the-badge" />
</p>

The **NotificationService** is a **headless background worker** — it does not serve HTTP API traffic from clients. Instead, it continuously polls a Redis-backed BullMQ queue for email events published by other services (primarily BookingService) and dispatches personalized emails through SMTP.

This design completely **decouples** email delivery from the booking transaction, ensuring that booking responses are never delayed by slow email servers.

---

## 🎯 Core Responsibilities

### 1. BullMQ Event Consumption
The service registers a `Worker` that listens on the `mailer-queue` for jobs named `payload:mail`:

```typescript
const emailProcessor = new Worker<NotificationDto>(
  MAILER_QUEUE,
  async (job: Job) => {
    const payload = job.data;
    const emailContent = await renderMailTemplate(payload.templateId, payload.params);
    await sendEmail(payload.to, payload.subject, emailContent);
  },
  { connection: getRedisConnObject() }
);
```

### 2. Handlebars Email Templating
Email content is dynamically generated using **Handlebars** templates stored as `.hbs` files. The template handler:
1. Reads the template file from `templates/mailer/{templateId}.hbs`
2. Compiles it using `Handlebars.compile()`
3. Injects the payload parameters (name, hotelId, amount, etc.)
4. Returns the final HTML string

**Available Templates:**

| Template ID | File | Variables | Used By |
|-------------|------|-----------|---------|
| `welcome` | `welcome.hbs` | `name`, `appName` | User registration |
| `booking_confirmation` | `booking_confirmation.hbs` | `name`, `hotelId`, `totalGuests`, `bookingAmount`, `appName` | Booking confirmation |

### 3. Nodemailer SMTP Delivery
The compiled HTML is sent via `Nodemailer` through a configured SMTP transporter:

```typescript
await transporter.sendMail({
  from: serverConfig.MAIL_USER,
  to: payload.to,
  subject: payload.subject,
  html: emailContent
});
```

### 4. Resilient Retry Strategy
The BullMQ producer (in BookingService) configures jobs with exponential backoff:

```typescript
{
  attempts: 3,           // Max 3 retry attempts
  backoff: {
    type: 'exponential', // 2000ms → 4000ms → 8000ms
    delay: 2000
  },
  removeOnComplete: true,  // Clean up successful jobs
  removeOnFail: false      // Keep failed jobs for debugging
}
```

If an SMTP server goes down, BullMQ will:
1. Attempt 1: Immediate → fails → wait 2 seconds
2. Attempt 2: Retry → fails → wait 4 seconds
3. Attempt 3: Final retry → fails → job moves to failed state

Failed jobs are retained in Redis for debugging and manual re-processing.

---

## 📨 Notification Event Payload (DTO)

```typescript
interface NotificationDto {
  to: string;                    // Recipient email address
  subject: string;               // Email subject line
  templateId: string;            // Handlebars template filename (without .hbs)
  params: Record<string, any>;   // Template variables
}
```

**Example payload published by BookingService:**
```json
{
  "to": "user@example.com",
  "subject": "Your Booking is Confirmed!",
  "templateId": "booking_confirmation",
  "params": {
    "name": "Vivek Kumar",
    "hotelId": 5,
    "totalGuests": 2,
    "bookingAmount": 4500,
    "appName": "Airbnb Backend"
  }
}
```

---

## 📁 Directory Structure

```
NotificationService/
└── src/
    ├── server.ts                           # Worker bootstrap (sets up processor)
    ├── config/
    │   ├── index.ts                        # Server config (PORT, MAIL_USER, MAIL_PASS, etc.)
    │   ├── logger.config.ts                # Winston logger
    │   ├── mailer.config.ts                # Nodemailer transporter setup
    │   └── redis.config.ts                 # Redis connection for BullMQ
    ├── controllers/
    │   └── ping.controller.ts              # Health check
    ├── dto/
    │   └── notification.dto.ts             # NotificationDto interface
    ├── middlewares/
    │   ├── correlation.middleware.ts        # Request ID tracking
    │   └── error.middleware.ts             # Global error handler
    ├── processor/
    │   └── email.processor.ts              # BullMQ Worker — consumes + processes email jobs
    ├── producers/
    │   └── email.producer.ts               # Queue producer (used for testing)
    ├── queues/
    │   └── mailer.queue.ts                 # BullMQ queue definition
    ├── routers/v1/
    │   ├── index.router.ts                 # V1 route aggregator
    │   └── ping.router.ts                  # Health check route
    ├── services/
    │   └── mailer.service.ts               # sendEmail() via Nodemailer
    ├── templates/
    │   ├── templates.handler.ts            # Handlebars compile + render function
    │   └── mailer/
    │       ├── welcome.hbs                 # Welcome email template
    │       └── booking_confirmation.hbs    # Booking confirmation template
    ├── validators/
    │   ├── index.ts                        # Validation middleware
    │   └── ping.validator.ts               # Ping schema
    └── utils/
        ├── errors/app.error.ts             # Custom error classes
        └── helpers/request.helpers.ts      # Request utilities
```

---

## 🔄 Processing Flow

```
BookingService                  Redis Queue                NotificationService
     │                              │                              │
     │── addEmailToQueue() ────────►│                              │
     │   (payload:mail event)       │                              │
     │                              │◄──── Worker polling ────────│
     │                              │── Job dequeued ────────────►│
     │                              │                              │── renderMailTemplate()
     │                              │                              │── sendEmail() → SMTP
     │                              │                              │── logger.info()
     │                              │◄──── Job completed ────────│
     │                              │                              │
     │                         [On failure]                        │
     │                              │── Retry with backoff ──────►│
     │                              │   (2s → 4s → 8s)            │
```

---

## 🚀 Setup & Execution

```bash
# 1. Configure .env
PORT=3003
REDIS_URL=redis://localhost:6379
MAIL_HOST=smtp.gmail.com
MAIL_PORT=587
MAIL_USER=your_email@gmail.com
MAIL_PASS=your_app_password

# 2. Install dependencies
npm install

# 3. Start the worker
npm run dev
```

> **Note:** For Gmail, you need to generate an [App Password](https://myaccount.google.com/apppasswords) since regular passwords won't work with SMTP.

---

[← Back to Main README](../README.md)
