# Rakenlabas Backend

Go (Fiber) API for container hosting + AI marketplace. Postgres for data, Redis for
refresh tokens and Asynq jobs, Docker Engine via the Docker SDK (no CLI shell-out).

## Run locally

```bash
cp .env.example .env
docker compose up -d postgres redis
go run ./cmd/api        # migrations run automatically
go run ./cmd/worker     # billing sweep every minute (15 min billing periods)
```

API listens on `:8080`. `GET /healthz` checks Postgres and Redis.

Payment: with `MIDTRANS_SERVER_KEY` empty the backend runs a local mock provider
(redirect URL `/payment/mock/<id>`). To simulate its webhook, sign the raw body with
HMAC-SHA256 using `JWT_SECRET` and send header `X-Mock-Signature: <hex>` to
`POST /webhooks/payment/midtrans`.

## Contract

The request/response shapes follow `../CHANGELOG.md`. Auth uses an httpOnly
`access_token` cookie; `Authorization: Bearer` is still accepted. Containers get a
full hostname in `subdomain` (`<name>-<short-id>.<CONTAINER_DOMAIN>`) and Traefik
labels so a reverse proxy can route it.

WebSocket logs: client sends `Sec-WebSocket-Protocol: bearer, <access_token>`, server
answers with `bearer`; frames are `{"log_line": "...", "created_at": "..."}`.

## Tests

```bash
go test ./...
```

Wallet ledger and webhook idempotency are covered by unit tests; the race-sensitive
Postgres paths (concurrent credit, concurrent debit, duplicate webhook) run only when
`TEST_DATABASE_URL` points at a disposable database:

```bash
TEST_DATABASE_URL=postgres://raken:raken@localhost:5432/rakenlabas_test?sslmode=disable \
  go test ./internal/wallet -run Integration -v
```

## Not production-hardened yet

- Docker socket is mounted into api/worker; containers share the default bridge
  network and only get memory/CPU/pids limits.
- `per_image` AI products have no upstream implementation.
- Billing charges the current 15-minute period; periods missed while the worker was
  down are not backfilled.
