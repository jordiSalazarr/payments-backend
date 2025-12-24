# Local Runbook

Steps to run the service and its dependencies locally.

## Prerequisites
- Go 1.24+
- Docker + Docker Compose
- `sql-migrate` CLI: `go install github.com/rubenv/sql-migrate/...@latest`

## Environment
The API reads `.env.local` automatically via `godotenv`. Use the defaults or adjust as needed:
```
KURRENT_URI=kurrentdb://localhost:2113?tls=false
DATABASE_URL=postgresql://postgres:password@localhost:5432/paymentsdb?sslmode=disable
```

## Start infrastructure
From the repo root:
```
docker-compose up -d
```
- KurrentDB (event store) → `localhost:2113`
- PostgreSQL (projections/read models) → `localhost:5432` (`postgres/password`, db `paymentsdb`)

## Apply migrations
With Docker services running:
```
sql-migrate up -config=dbconfig.yml -env=development
```
Migrations live in `db/migrations`.

## Run the API
```
go run .
```
- Server listens on `0.0.0.0:8088`
- Health check: `curl http://localhost:8088/health`
- API routes are under `/v1` (see `api/routes.go` for handlers)

## Kurrent dashboard
The KurrentDB UI is available once the container is up:
- URL: `http://localhost:2113/web/index.html#/streams` (or simply `http://localhost:2113`)
- Auth: none (container runs with `--insecure`)
- Use it to inspect event streams and projections while developing.

## Stopping services
```
docker-compose down          # stop
docker-compose down -v       # stop and delete local volumes (drops data)
```
