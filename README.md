# Minggat Dulu Backend (V 1.1.0-prealpha)

This is the backend repository for the Minggat Dulu application, built with Go. It follows a microservices architecture using the standard Go project layout.

## Microservices

- **User Service:** Handles user authentication and management.
- **Booking Service:** Handles the booking flow.
- **Catalog Service:** Handles flight catalog listings, search, routes, and seat-hold inventory.

## Project Structure

```text
minggat-dulu-backend/
├── api/                          # OpenAPI/Swagger specs, Protocol Buffers, JSON schema files
├── cmd/                          # Main applications for this project
│   ├── booking/                  # Entry point for the Booking Service
│   │   └── main.go
│   ├── catalog/                  # Entry point for the Catalog Service (Flights)
│   │   └── main.go
│   └── user/                     # Entry point for the User Service
│       └── main.go
├── configs/                      # Configuration file templates or default configs
├── deployments/                  # Deployment configurations (e.g., Dockerfiles, docker-compose)
├── internal/                     # Private application and library code
│   ├── booking/                  # Core logic for the Booking Service
│   │   ├── handler/              # HTTP handlers
│   │   │   └── booking_handler.go
│   │   ├── model/                # Generic booking & traveler models
│   │   │   └── booking_model.go
│   │   ├── repository/           # Database access layer
│   │   │   └── booking_repository.go
│   │   └── service/              # Business logic layer
│   │       └── booking_service.go
│   ├── catalog/                  # Core logic for the Flight Catalog Service
│   │   ├── handler/              # HTTP handlers
│   │   │   └── flight_handler.go
│   │   ├── model/                # Flight, fare, search & seat-hold models
│   │   │   └── flight_model.go
│   │   ├── repository/           # MongoDB & Redis access layer
│   │   │   └── flight_repository.go
│   │   └── service/              # Business logic & seat-hold orchestration
│   │       └── flight_service.go
│   ├── pkg/                      # Internal packages shared across microservices
│   │   ├── config/               # Shared environment & OAuth configuration loader
│   │   │   └── config.go
│   │   ├── database/             # Shared database client singletons
│   │   │   ├── mongodb.go        # MongoDB connection setup
│   │   │   └── redis.go          # Redis connection setup
│   │   ├── logger/               # Shared logging setup
│   │   └── middleware/           # Shared HTTP middleware (JWT auth & API key validation)
│   │       └── middleware.go
│   └── user/                     # Core logic for the User Service
│       ├── handler/              # HTTP handlers
│       │   ├── auth_handler.go
│       │   └── user_handler.go
│       ├── model/                # Domain & request/token models
│       │   ├── token_model.go
│       │   └── user_model.go
│       ├── repository/           # MongoDB & Redis access layer
│       │   ├── auth_repository.go
│       │   └── user_repository.go
│       └── service/              # Business logic layer
│           ├── auth_service.go
│           └── user_service.go
├── pkg/                          # Library code that is okay to use by external applications
├── scripts/                      # Scripts for build, install, analysis, DB migrations, etc.
├── Dockerfile.user               # Multi-stage Docker build for the User Service (Cloud Run)
├── cloudbuild.user.yaml          # Google Cloud Build CI/CD pipeline for the User Service
├── go.mod                        # Go module definition
├── go.sum                        # Go dependencies checksums
└── README.md                     # Project documentation
```

## Running the Services

You can start the services locally by running the `main.go` files from the root directory:

**Start the User Service:**
```powershell
go run cmd/user/main.go
```
*(The user service runs on `:8082` with API routes under `/api/v1`)*

**Start the Booking Service:**
```powershell
go run cmd/booking/main.go
```
*(The booking service runs on `:8083` with API routes under `/api/v1/bookings`)*

**Start the Catalog Service (Flights):**
```powershell
go run cmd/catalog/main.go
```
*(The catalog service runs on `:8084` with API routes under `/api/v1/flights`)*
