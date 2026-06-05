# E-Commerce Order Processing Service

A Go backend service for e-commerce order processing with JWT authentication, PostgreSQL persistence, and asynchronous order completion using goroutines and channels.

## Architecture

```mermaid
flowchart TB
    Client[Client]
    API[REST_API]
    AuthMW[JWT_Middleware]
    Handlers[handlers]
    Services[services]
    Repo[repository]
    DB[(PostgreSQL)]
    Queue[orderChannel]
    Workers[Worker_Goroutines]

    Client --> API
    API --> AuthMW
    AuthMW --> Handlers
    Handlers --> Services
    Services --> Repo
    Repo --> DB
    Services --> Queue
    Queue --> Workers
    Workers --> Repo
```

## Tech Stack

- **Go** — layered handlers → services → repository
- **REST** — Chi router
- **PostgreSQL** — pgx driver, golang-migrate
- **JWT** — HS256 auth for protected routes
- **Concurrency** — buffered channel + worker pool
- **Docker** — multi-stage build, docker-compose

## Quick Start

```bash
docker compose up --build
```

API available at `http://localhost:8080`.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP port |
| `DATABASE_URL` | (see `.env.example`) | PostgreSQL connection string |
| `JWT_SECRET` | — | Secret for signing JWTs |
| `WORKER_COUNT` | `3` | Number of order worker goroutines |
| `ORDER_QUEUE_SIZE` | `100` | Buffered channel capacity |

## API Endpoints

### Health

```bash
curl http://localhost:8080/health
```

### Register

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'
```

### Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'
```

### List Products (public)

```bash
curl http://localhost:8080/products
```

Response:

```json
[
  {"id":10,"name":"Wireless Mouse","priceCents":2999},
  {"id":11,"name":"Mechanical Keyboard","priceCents":8999},
  {"id":12,"name":"USB-C Hub","priceCents":4999}
]
```

### Get Product (public)

```bash
curl http://localhost:8080/products/10
```

### Create Order (requires JWT)

Use product IDs from `GET /products` when building an order.

```bash
TOKEN="<your-jwt-token>"

curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"items":[{"productId":10,"quantity":2}]}'
```

Response:

```json
{"id":1,"status":"pending"}
```

### Get Order

```bash
curl http://localhost:8080/orders/1 \
  -H "Authorization: Bearer $TOKEN"
```

Wait ~3 seconds for workers to set status to `completed`.

### List Orders

```bash
curl http://localhost:8080/orders \
  -H "Authorization: Bearer $TOKEN"
```

## Local Development (without Docker)

1. Start PostgreSQL and set `DATABASE_URL`.
2. Run migrations: `make migrate-up` (requires [migrate CLI](https://github.com/golang-migrate/migrate)).
3. Run API: `make run`.

## Project Structure

```
cmd/api/           — application entrypoint
internal/handlers/ — HTTP handlers + JWT middleware
internal/services/ — business logic
internal/repository/ — PostgreSQL access
internal/models/   — domain types
internal/worker/   — async order processors
migrations/        — SQL migrations
docker/            — Dockerfile and entrypoint
```

## Portfolio Talking Points

- **Go**: clean architecture with separation of concerns
- **REST**: resource-oriented API with consistent JSON errors
- **PostgreSQL**: normalized schema, transactional order creation
- **Concurrency**: channel-based job queue with configurable worker pool
- **E-commerce**: multi-item orders, product validation, status lifecycle
- **Scalability**: queue interface ready to swap for SQS; idempotent status updates

## Order Processing Flow

1. Authenticated client creates order → saved as `pending`
2. Order ID sent to buffered channel
3. Worker goroutine picks up job, sleeps 3s (simulated processing)
4. Status updated to `completed` (idempotent: only if still `pending`)

If the queue is full, the API returns `503 Service Unavailable`.
