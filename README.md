# Robotinn

A scalable delivery platform backend built with **Go, Gin, PostgreSQL, JWT, and Onion Architecture**.

Robotinn is designed to support a complete delivery ecosystem consisting of customers, riders, and an administration system. The backend is being developed as a modular monolith with a strong separation of concerns and domain-driven business logic.

---

## Project Overview

Robotinn is a delivery platform consisting of:

* Customer Mobile Application
* Rider Mobile Application
* Admin Web Dashboard
* Go Backend API
* PostgreSQL Database
* REST APIs
* WebSocket-based real-time capabilities
* JWT Authentication
* Role-Based Access Control
* Google Maps integration
* Firebase Cloud Messaging for notifications

The current backend focuses on building the core delivery infrastructure incrementally using clean architecture principles.

---

## Technology Stack

### Backend

* **Go**
* **Gin**
* **PostgreSQL**
* **pgx**
* **SQL**
* **JWT**
* **Argon2**
* **UUID**
* REST API

### Architecture

* Onion Architecture
* Modular Monolith
* Domain-driven business logic
* Repository pattern
* Ports and adapters

### Development Tools

* Git
* GitHub
* Postman
* VS Code

---

## Architecture

Robotinn follows an **Onion Architecture** approach.

The main principle is that business logic should remain independent from external technologies such as HTTP, PostgreSQL, and infrastructure services.

```text
                    ┌─────────────────────┐
                    │   Presentation      │
                    │   HTTP / Gin        │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │   Application      │
                    │   Use Cases         │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │      Domain         │
                    │ Business Rules      │
                    └──────────▲──────────┘
                               │
                               │
                    ┌──────────┴──────────┐
                    │   Infrastructure    │
                    │ PostgreSQL / pgx    │
                    └─────────────────────┘
```

### Request Flow

A typical API request follows:

```text
HTTP Request
     ↓
Handler
     ↓
Application Service
     ↓
Domain Rules
     ↓
Repository Port
     ↓
PostgreSQL Repository
     ↓
PostgreSQL
```

This keeps the business logic independent from the transport and database layers.

---

## Backend Structure

```text
backend/
├── api/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── migrate/
│   ├── seed/
│   └── worker/
│
├── db/
│   ├── migrations/
│   ├── queries/
│   └── seeds/
│
└── internal/
    ├── modules/
    │   ├── addresses/
    │   ├── audit/
    │   ├── billing/
    │   ├── customers/
    │   ├── duty/
    │   ├── identity/
    │   ├── notifications/
    │   ├── orders/
    │   ├── reporting/
    │   ├── reviews/
    │   ├── riders/
    │   ├── support/
    │   └── tracking/
    │
    ├── platform/
    │   ├── auth/
    │   ├── config/
    │   ├── database/
    │   └── httpserver/
    │
    └── shared/
```

Each feature module is organized around its own domain, application logic, ports, infrastructure, and transport layers.

Example:

```text
orders/
├── application/
├── domain/
├── infrastructure/
│   └── postgres/
├── ports/
└── transport/
    └── http/
```

---

# Implemented Features
### Rider Live Location Tracking (WebSockets)

Implemented the initial real-time rider location tracking flow using WebSockets.

**Features**

* Established a WebSocket connection for riders to send location updates.
* Established a separate WebSocket connection for customers to receive rider location updates for a specific order.
* Used JWT Bearer access tokens to authenticate rider and customer connections.
* Broadcast rider location messages to the customer tracking connection.
* Included latitude, longitude, order ID, rider ID, and message type in location updates.

**WebSocket Endpoints**

| Purpose                    | Endpoint                                                              |
| -------------------------- | --------------------------------------------------------------------- |
| Rider sends location       | `ws://localhost:8080/api/v1/tracking/ws`                              |
| Customer receives location | `ws://localhost:8080/api/v1/tracking/customer/ws?order_id={order_id}` |

**Location Message Example**

```json
{
  "type": "rider_location",
  "latitude": 33.7,
  "longitude": 73.06,
  "order_id": "34b3d9b4-8c02-47b6-84a5-fbd69a41dcb9",
  "rider_id": "c7d9222a-ceab-4357-93bb-b8f95261b560"
}
```

**Verification**

* Tested rider and customer WebSocket connections using Postman.
* Verified that the customer connection received the rider location message for the specified order.
* Used separate access tokens for the rider and customer accounts.

**Current Scope:** Backend WebSocket location messaging has been tested successfully. Automatic GPS collection from the rider's device and live marker updates on the customer's mobile map remain separate integration tasks.


## Authentication

The identity module currently supports:

* User registration
* Login
* JWT access tokens
* Refresh tokens
* Logout
* Current user (`/me`)
* Forgot password
* OTP verification
* Password reset
* Argon2 password hashing

Authentication flow:

```text
Register
   ↓
Login
   ↓
Access Token
   ↓
Protected API
```

Password reset:

```text
Forgot Password
      ↓
     OTP
      ↓
Verify OTP
      ↓
Reset Password
```

---

## User Profiles

Customer/user profile management currently supports:

* Create profile
* Get profile
* Update profile

Profile information includes:

* First name
* Last name
* Phone
* Date of birth
* Gender
* Profile image
* Address
* Bio

---

## Addresses

Users can manage their delivery addresses.

Supported operations:

```text
POST    /addresses
GET     /addresses
GET     /addresses/:id
PUT     /addresses/:id
DELETE  /addresses/:id
```

Address information includes:

* Label
* Address line
* City
* Area
* Latitude
* Longitude
* Default address flag

---

# Rider Management

The rider module currently supports:

* Create rider profile
* Get rider profile
* Update rider profile
* Update rider availability status

Rider statuses:

```text
offline
online
busy
```

Current rider workflow:

```text
offline
   ↓
online
   ↓
busy
```

---

# Order Management

The order module supports the core customer order lifecycle.

Currently implemented:

* Create order
* Get order
* List customer orders
* Update order status
* Cancel order
* Assign rider
* List rider orders
* Rider order status updates

Orders contain:

* Customer
* Pickup address
* Delivery address
* Rider
* Status
* Notes
* Creation timestamp
* Update timestamp

---

# Rider Order Workflow

The rider delivery workflow follows a controlled state transition:

```text
pending
   ↓
assigned
   ↓
picked_up
   ↓
on_the_way
   ↓
delivered
```

Cancellation is supported from the pending state.

### Valid transitions

```text
pending → assigned
pending → cancelled

assigned → picked_up

picked_up → on_the_way

on_the_way → delivered
```

Invalid transitions are rejected by the application layer.

For example:

```text
delivered → on_the_way    ❌
delivered → picked_up     ❌
assigned → delivered      ❌
picked_up → delivered     ❌
```

This keeps order state changes consistent with the business workflow.

---

# Rider Order Security

A rider cannot update an arbitrary order.

Rider-specific order operations are scoped using the authenticated rider identity.

The backend verifies:

```text
Authenticated User
       ↓
Rider Profile
       ↓
Rider ID
       ↓
Assigned Order
       ↓
Order Status Update
```

This prevents a rider from updating an order that is not assigned to them.

---

# Current API Routes

## Authentication

```text
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
GET  /api/v1/auth/me
POST /api/v1/auth/forgot-password
POST /api/v1/auth/verify-otp
POST /api/v1/auth/reset-password
```

## Profile

```text
POST /api/v1/profile
GET  /api/v1/profile
PUT  /api/v1/profile
```

## Addresses

```text
POST   /api/v1/addresses
GET    /api/v1/addresses
GET    /api/v1/addresses/:id
PUT    /api/v1/addresses/:id
DELETE /api/v1/addresses/:id
```

## Orders

```text
POST /api/v1/orders
GET  /api/v1/orders
GET  /api/v1/orders/:id

POST /api/v1/orders/:id/status
POST /api/v1/orders/:id/cancel
POST /api/v1/orders/:id/assign
```

## Rider

```text
POST /api/v1/rider
GET  /api/v1/rider
PUT  /api/v1/rider
PUT  /api/v1/rider/status
POST /rider/location

## Tracking Routes
```text
GET /tracking/ws
GET /tracking/customer/ws
```

## Rider Orders

```text
GET  /api/v1/rider/orders
POST /api/v1/rider/orders/:id/status
```

---

# Database

Robotinn uses PostgreSQL as its primary database.

Current database migrations include:

```text
000001_create_identity_tables
000002_create_rbac_tables
000003_create_user_profiles
000004_create_addresses
000005_create_orders
000006_create_riders
000007_add_rider_to_orders
000008_create_rider_locations
```

Current core entities include:

```text
users
roles
permissions
user_profiles
addresses
orders
riders
```

Relationships include:

```text
User
 ├── Profile
 ├── Addresses
 ├── Orders
 └── Rider Profile
```

Orders are connected to:

```text
Customer
Pickup Address
Delivery Address
Rider
```

---

# Security

Robotinn currently uses:

* JWT authentication
* Protected API routes
* Role-based access control foundation
* Argon2 password hashing
* UUID identifiers
* Environment-based secrets
* User ownership checks
* Rider ownership checks
* Application-level business rules

Sensitive configuration is stored in `.env` and is excluded from Git.

---

# Environment Configuration

Create a local:

```text
backend/.env
```

Example:

```env
APP_ENV=development
APP_PORT=8080

DATABASE_URL=postgresql://username:password@localhost:5432/robotinn?sslmode=disable

JWT_SECRET=your-secret-key
```

Never commit the real `.env` file.

For deployment, environment variables should be configured through the hosting environment rather than committed to source control.

---

# Local Development

## Requirements

Install:

* Go
* PostgreSQL
* Git
* Postman

Optional:

* VS Code

---

## Clone the Repository

```bash
git clone https://github.com/Muhammad-ismail786/Robotinn.git
cd Robotinn
```

---

## Configure Environment

Create:

```text
backend/.env
```

and configure the PostgreSQL connection and JWT secret.

---

## Run Database

Make sure PostgreSQL is running and the Robotinn database exists.

Example:

```text
Database: robotinn
Port: 5432
```

---

## Run Migrations

From the backend directory:

```bash
cd backend
```

Then run the migration command using the project's migration configuration.

---

## Run the API

From:

```text
backend/
```

run:

```bash
go run ./cmd/api
```

The API runs on:

```text
http://localhost:8080
```

---

# API Testing

API development and manual testing are performed using Postman.

Recommended testing flow:

```text
Authentication
      ↓
Profile
      ↓
Addresses
      ↓
Rider
      ↓
Create Order
      ↓
Assign Rider
      ↓
Rider Orders
      ↓
Picked Up
      ↓
On The Way
      ↓
Delivered
```

---

# Order Lifecycle Example

A typical delivery lifecycle:

```text
Customer
   │
   ├── Creates order
   │
   ▼
pending
   │
   ├── Rider assigned
   │
   ▼
assigned
   │
   ├── Rider picks up order
   │
   ▼
picked_up
   │
   ├── Rider starts delivery
   │
   ▼
on_the_way
   │
   ├── Delivery completed
   │
   ▼
delivered
```

---

# Project Principles

The project follows these principles:

### Separation of Concerns

Each layer has a clear responsibility.

### Dependency Inversion

Business logic depends on interfaces rather than concrete infrastructure implementations.

### Modular Design

Features are organized into independent modules.

### Domain-Driven Business Rules

Important business rules remain close to the domain/application layer.

### Secure API Design

Authenticated users are scoped to their own resources and operations.

### Incremental Development

Features are implemented and manually verified before moving to the next module.

---

# Planned Features

The following features are planned for future development:

## Customer

* Customer dashboard
* Order history improvements
* Saved addresses improvements
* Order tracking
* Delivery history
* Reviews and ratings

## Rider

* Rider duty management
* Live location updates
* Delivery tracking
* Rider notifications
* Delivery history
* Rider earnings/reporting

## Orders

* Improved order validation
* Cancellation rules
* Rider assignment rules
* Billing calculations
* Delivery fee calculation
* Order history

## Notifications

* Push notifications
* Order status notifications
* Rider assignment notifications
* Delivery completion notifications

## Real-Time Tracking

* WebSocket communication
* Rider GPS updates
* Customer live tracking
* Real-time order status

## Admin

* Admin authentication
* User management
* Rider management
* Order management
* Reporting
* Audit logs
* Dashboard statistics

## Maps

* Google Maps integration
* Location selection
* Distance calculation
* Route information
* Rider tracking

---

# Project Status

The project is currently under active development.

### Completed

* Authentication
* JWT authorization
* Password reset and OTP flow
* User profiles
* Address management
* Rider management
* Order creation
* Order retrieval
* Rider assignment
* Rider order listing
* Rider order status workflow
* Order status transition validation
* PostgreSQL migrations
* Onion Architecture foundation

### In Progress / Planned

* Notifications
* Live tracking
* WebSockets
* Billing
* Reviews
* Admin dashboard
* Reporting
* Google Maps integration
* Firebase notifications
* Additional security and business rules

---

# Repository

GitHub:

https://github.com/Muhammad-ismail786/Robotinn

---

## License

This project is currently private and intended for authorized project development only.
