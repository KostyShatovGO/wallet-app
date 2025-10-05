# Wallet App

Production-grade wallet service in Go: deposit/withdraw and balance retrieval with PostgreSQL, safe concurrency (row-level locking), full Docker support, and comprehensive tests.

## Highlights
- Golang + Gin HTTP server
- PostgreSQL with transactional logic and SELECT ... FOR UPDATE
- Graceful shutdown and timeouts
- Configuration via config.env (Viper)
- Unit + integration tests (sqlmock, httptest)
- Dockerfile and docker-compose (Postgres + app + goose migrations)

## REST API
- POST `/api/v1/wallet`
  - Body:
    {
      "walletId": "<UUID>",
      "operationType": "DEPOSIT" | "WITHDRAW",
      "amount": 1000
    }
  - 200 on success; 400 on invalid input; 404 if wallet not found.
- GET `/api/v1/wallets/{walletId}`
  - 200: { "balance": <int64> }
  - 400: invalid UUID; 404: not found

## Quick Start (Docker)
1) Build and start:
- docker compose up -d --build
2) App listens on :8080 (mapped from container).

Example requests:
- POST deposit:
  curl -X POST http://localhost:8080/api/v1/wallet \
    -H 'Content-Type: application/json' \
    -d '{"walletId":"00000000-0000-0000-0000-000000000000","operationType":"DEPOSIT","amount":100}'
- GET balance:
  curl http://localhost:8080/api/v1/wallets/00000000-0000-0000-0000-000000000000

## Local Development
- Requirements: Go 1.22+, Docker, docker-compose
- Env: create config.env at repo root, e.g.:
  DBHost=localhost
  DBPort=5433
  DBUser=postgres
  DBPassword=1357924680q
  DBName=mydb
  AppPort=8080
- Run DB (compose):
  docker compose up -d postgres goose
- Run app locally:
  go run ./cmd/main.go

## Testing
- go test ./...
- Unit tests use sqlmock for DB and httptest for HTTP.
- Integration tests use a real Postgres (via compose) and goose migrations.

## Concurrency & Safety
- Each mutation runs in a transaction with SELECT balance FOR UPDATE.
- Isolation via sql.TxOptions{Isolation: sql.LevelReadCommitted}.
- Context timeouts guard long-running requests; Gin recovery prevents panics from bringing the service down.

## Project Structure
- cmd/ — application entrypoint
- internal/handler/ — HTTP handlers and router
- internal/service/ — business logic
- internal/wallet/ — storage implementation (Postgres)
- internal/db/ — DB init and migrations integration
- migrations/ — SQL migrations

## Deploy to GitHub
1) Create a repo on GitHub under your account (e.g. wallet-app).
2) Push code:
- git init
- git add .
- git commit -m "feat: wallet app with docker and tests"
- git remote add origin <your-repo-url>
- git branch -M main
- git push -u origin main

Your GitHub: https://github.com/KostyShatovGO

## License
MIT
