# XM Company Service

Production-ready REST API for managing companies. Built with **Go**, **Gin**, **GORM**, and **PostgreSQL**.

## Features

- CRUD operations: create, get, patch, delete companies
- JWT authentication for mutating endpoints
- Input validation with proper HTTP status codes
- GORM auto-migrations
- Event publishing on create, update, and delete (`company.created`, `company.updated`, `company.deleted`)
- Docker and Docker Compose support
- Clean architecture: `handler -> service -> repository`

## Requirements

- [Go](https://go.dev/dl/) 1.26+
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose (recommended)

## Quick Start (Docker)

The fastest way to run the full stack:

```bash
git clone https://github.com/MythCursorDev/xm-company-service.git
cd xm-company-service
docker compose up --build -d
```

Verify the service is healthy:

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{"status":"ok"}
```

Stop the stack:

```bash
docker compose down
```

## Local Development

### 1. Start PostgreSQL

```bash
docker compose up -d postgres
```

### 2. Configure environment

```bash
cp .env.example .env
```

Edit `.env` if needed. Defaults work with the bundled `docker-compose.yml` Postgres service.

### 3. Run the API

```bash
go run ./cmd/server
```

The server listens on `http://localhost:8080`.

## Configuration

| Variable        | Required | Default                                                      | Description                          |
|-----------------|----------|--------------------------------------------------------------|--------------------------------------|
| `PORT`          | No       | `8080`                                                       | HTTP server port                     |
| `DATABASE_URL`  | Yes      | `postgres://xm:xm@localhost:5432/companies?sslmode=disable` | PostgreSQL connection string         |
| `JWT_SECRET`    | Yes      | —                                                            | Secret used to sign JWT tokens       |
| `AUTH_USERNAME` | No       | `admin`                                                      | Login username (testing)             |
| `AUTH_PASSWORD` | No       | `admin`                                                      | Login password (testing)             |

## API

### Authentication

Mutating endpoints require a JWT in the `Authorization` header:

```
Authorization: Bearer <token>
```

Obtain a token via the login endpoint (for testing):

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin"}'
```

### Endpoints

| Method   | Path               | Auth | Description        |
|----------|--------------------|------|--------------------|
| `GET`    | `/health`          | No   | Health check       |
| `POST`   | `/login`           | No   | Get JWT token      |
| `POST`   | `/companies`       | Yes  | Create a company   |
| `GET`    | `/companies/:id`   | No   | Get one company    |
| `PATCH`  | `/companies/:id`   | Yes  | Update a company   |
| `DELETE` | `/companies/:id`   | Yes  | Delete a company   |

### Company model

| Field         | Type     | Rules                                                                 |
|---------------|----------|-----------------------------------------------------------------------|
| `id`          | UUID     | Auto-generated                                                        |
| `name`        | string   | Required, unique, max 15 characters                                   |
| `description` | string   | Optional, max 3000 characters                                       |
| `employees`   | integer  | Required, non-negative                                                |
| `registered`  | boolean  | Required                                                              |
| `type`        | enum     | Required: `Corporations`, `NonProfit`, `Cooperative`, `Sole Proprietorship` |

### Example workflow

```bash
# 1. Login
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin"}' | jq -r '.token')

# 2. Create a company
curl -X POST http://localhost:8080/companies \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Acme Corp",
    "description": "A sample company",
    "employees": 50,
    "registered": true,
    "type": "Corporations"
  }'

# 3. Get a company (no auth required)
curl http://localhost:8080/companies/<company-id>

# 4. Update a company
curl -X PATCH http://localhost:8080/companies/<company-id> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"employees": 75}'

# 5. Delete a company
curl -X DELETE http://localhost:8080/companies/<company-id> \
  -H "Authorization: Bearer $TOKEN"
```

### HTTP status codes

| Code | Meaning                                      |
|------|----------------------------------------------|
| 200  | Success (GET, PATCH)                         |
| 201  | Created (POST)                               |
| 204  | Deleted (DELETE)                             |
| 400  | Validation error or invalid request          |
| 401  | Missing or invalid JWT                       |
| 404  | Company not found                            |
| 409  | Duplicate company name                       |
| 500  | Internal server error                        |
| 503  | Health check failed (database unreachable)   |

## Events

On every successful create, update, or delete, the service publishes an event:

- `company.created`
- `company.updated`
- `company.deleted`

Events are logged as structured JSON to stdout. The `events.Producer` interface allows swapping in Kafka or another broker later without changing business logic.

## Project structure

```
cmd/server/           Application entry point
internal/
  auth/               JWT token service and login handler
  company/            Domain model, validation, handler, service, repository
  config/             Environment configuration
  database/           PostgreSQL connection and migrations
  events/             Event producer interface and logging implementation
  middleware/         JWT authentication middleware
  apperror/           Shared application errors
```

## Build

```bash
go build -o server ./cmd/server
./server
```

## Docker (API only)

```bash
docker build -t xm-company-service .
docker run --rm -p 8080:8080 \
  -e DATABASE_URL=postgres://xm:xm@host.docker.internal:5432/companies?sslmode=disable \
  -e JWT_SECRET=change-me-in-production \
  xm-company-service
```

## Development commands

```bash
go mod tidy          # Sync dependencies
go vet ./...         # Static analysis
go build ./...       # Verify build
```

## License

MIT
