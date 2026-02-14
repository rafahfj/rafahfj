# Laundryku Backend API

Backend REST API untuk aplikasi Laundryku - Sistem SaaS kasir laundry dengan subscription berbasis Google Play Billing.

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Gin
- **Database**: PostgreSQL 15+
- **Authentication**: JWT (RS256)
- **Architecture**: Clean Architecture

## Features

- ✅ User authentication (register, login, refresh token)
- ✅ Multi-tenant support
- ✅ Subscription management (FREE & PRO plans)
- ✅ Google Play Billing integration
- ✅ Usage tracking & limits
- ✅ Public order tracking
- ✅ Rate limiting
- ✅ Subscription guard middleware

## Quick Start

### Prerequisites

- Go 1.22 or higher
- PostgreSQL 15 or higher
- Docker & Docker Compose (optional)

### Setup

1. Clone the repository
2. Run setup script:

```bash
chmod +x scripts/setup.sh
./scripts/setup.sh
```

Or manually:

```bash
# Copy environment file
cp .env.example .env

# Generate JWT keys
make gen-keys

# Start PostgreSQL
docker-compose up -d postgres

# Run migrations
make migrate-up

# Install dependencies
go mod download
```

### Run

```bash
# Development
make run

# With Docker
docker-compose up -d
```

## API Endpoints

### Authentication
- `POST /v1/auth/register` - Register new user (owner)
- `POST /v1/auth/login` - Login
- `POST /v1/auth/refresh` - Refresh access token
- `POST /v1/auth/logout` - Logout

### Subscription
- `GET /v1/subscription/plans` - Get available plans (public)
- `GET /v1/subscription/status` - Get subscription status (auth)
- `POST /v1/subscription/verify` - Verify Google Play purchase (auth)
- `GET /v1/subscription/usage` - Get usage statistics (auth)

### Public
- `GET /v1/public/orders/track?code=xxx&phone=xxx` - Track order
- `GET /v1/public/tenants/by-code?code=xxx` - Get tenant by tracking code

### Protected Endpoints
- `POST /v1/orders` - Create order (with order limit check)
- `POST /v1/employees` - Add employee (PRO only)
- `POST /v1/reports/export` - Export report (with export limit check)
- `PUT /v1/settings/logo` - Update logo (PRO only)
- `PUT /v1/settings/qris` - Update QRIS (PRO only)

## Database Migrations

Migrations are located in `migrations/` directory and run automatically on setup.

Manual migration:
```bash
make migrate-up
```

## Development

```bash
# Run tests
make test

# Build binary
make build

# Clean build artifacts
make clean

# View logs
make docker-logs
```

## Project Structure

```
laundryku-backend/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── domain/          # Business entities & interfaces
│   ├── usecase/         # Business logic
│   ├── repository/      # Data access implementations
│   ├── delivery/        # HTTP handlers & middleware
│   └── infrastructure/  # Config, database, external services
├── pkg/                 # Shared packages (JWT, response)
├── migrations/          # Database migrations
└── scripts/             # Setup & utility scripts
```

## Environment Variables

See `.env.example` for all available configuration options.

## License

Proprietary - All rights reserved
