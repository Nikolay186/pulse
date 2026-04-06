# Pulse

Event ingestion and analytics platform built with Go microservices.

External services send structured events to Pulse. Pulse deduplicates them, streams them through Kafka, aggregates real-time statistics, and exposes a query API.

## Services

| Service | Description |
|---------|-------------|
| **ingestion-api** | HTTP API that receives, deduplicates, and publishes events |
| **query-service** | Kafka consumer that aggregates stats and serves a gRPC API |
| **event-generator** | Dev tool that generates synthetic events for testing |
| **migrate** | One-shot migration runner for Postgres and ClickHouse |

## Stack

- **Go 1.25** — all services
- **PostgreSQL** — event storage and aggregated statistics
- **Redis** — event deduplication
- **Kafka** — event streaming
- **ClickHouse** — raw event analytics storage
- **OpenTelemetry** — distributed tracing (Jaeger) and metrics (Prometheus)
- **gRPC** — internal communication between services

## Running locally

**Prerequisites:** Docker, Docker Compose

```bash
cp .env.docker.example .env.docker
docker compose up
```

Services will be available at:

| Endpoint | Description |
|----------|-------------|
| `http://localhost:8080` | ingestion-api |
| `http://localhost:16686` | Jaeger (traces) |
| `http://localhost:9090` | Prometheus (metrics) |

## API

### POST /events
Submit an event for ingestion.

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"source": "payment-service", "type": "request", "timestamp": "2024-01-01T00:00:00Z"}'
```

Event types: `request`, `auth`, `payment`, `error`

### GET /stats/summary
Returns aggregated stats for all sources. Requires a JWT token.

```bash
curl http://localhost:8080/stats/summary \
  -H "Authorization: Bearer <token>"
```

### GET /stats/source/:source
Returns stats for a specific source over a time range.

```bash
curl "http://localhost:8080/stats/source/payment-service?from=2024-01-01T00:00:00Z&to=2024-12-31T23:59:59Z" \
  -H "Authorization: Bearer <token>"
```
