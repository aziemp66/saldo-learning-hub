# Saldo Learning Hub

A fintech learning platform built as a **Go `go.work` split monorepo**: four
independent services (three own a Postgres database, one is a pure BFF gateway),
shared `pkg/` + `api/` modules, and a full double-entry accounting core with FX.

It is a faithful **Phase 0 Foundation** implementation — clean layering
(`delivery → usecase → repository → domain`), sqlc + pgx/v5, the dual-ID scheme
(UUIDv7 internal PK / UUIDv4 public id), a `Money` value object, and the fintech
invariants: double-entry `sum == 0`, idempotency replay, account states, a
`FOR UPDATE` insufficient-funds guard, and two-entry FX conversion with a 1.5%
(`FeeBps = 150`) ceil fee.

## Architecture

```mermaid
flowchart LR
  client([Client]) -->|REST :6900| gw[Gateway BFF]
  gw -->|gRPC :6901| id[Identity]
  gw -->|gRPC :6902| acc[Accounting]
  gw -->|gRPC :6903| fx[Exchange]
  acc -->|gRPC| id
  fx  -->|gRPC| acc
  id  --> iddb[(identity_db)]
  acc --> accdb[(accounting_db)]
  fx  --> fxdb[(exchange_db)]
```

- **Gateway** — the only public entrypoint. Pure BFF: no database, translates
  REST ⇄ gRPC and maps errors to a stable HTTP contract.
- **Identity** — users (dual-ID, email format + uniqueness).
- **Accounting** — wallets + the double-entry ledger (the `FOR UPDATE` guard).
- **Exchange** — FX quote/convert; prices via rates, commits through Accounting.

Each DB service owns exactly one Postgres instance — no shared database.

## Prerequisites

- **Go 1.26+**
- **Docker** (compose stack + integration tests)
- Codegen tooling (only needed to regenerate): **buf**, **sqlc**,
  **golang-migrate** (`migrate`), **mockgen** (pinned in the `tools/` module).

## Quickstart

```bash
make up      # build + start 3 Postgres, run migrations, start all 4 services
make ps      # check status
make logs    # tail logs
make down    # stop and remove volumes
```

`make up` brings up the full stack via
[deploy/compose/docker-compose.yml](deploy/compose/docker-compose.yml). The
gateway is then reachable at **http://localhost:6900**.

### Ports

| Component   | Host port | Container | Protocol |
|-------------|-----------|-----------|----------|
| Gateway     | **6900**  | 8080      | REST     |
| Identity    | 6901      | 9001      | gRPC     |
| Accounting  | 6902      | 9002      | gRPC     |
| Exchange    | 6903      | 9003      | gRPC     |
| identity-db | 6701      | 5432      | Postgres |
| accounting-db | 6702    | 5432      | Postgres |
| exchange-db | 6703      | 5432      | Postgres |

## API walkthrough

All routes are under `/api/v1` on the gateway (`:6900`). Health: `GET /healthz`,
`GET /readyz`.

```bash
BASE=http://localhost:6900/api/v1

# 1) create a user  → returns a public id
curl -s -X POST $BASE/users \
  -H 'Content-Type: application/json' \
  -d '{"email":"azie@example.com","full_name":"Azie"}'
# malformed email → 400; a duplicate email → 409

# 2) create two IDR accounts for that user (use the user public id from step 1)
curl -s -X POST $BASE/accounts \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"<USER_PUBLIC_ID>","currency":"IDR"}'   # → account A public id
curl -s -X POST $BASE/accounts \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"<USER_PUBLIC_ID>","currency":"IDR"}'   # → account B public id

# 3) post a balanced double-entry (sum == 0), idempotent via the header
curl -s -X POST $BASE/ledger/entries \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: transfer-001' \
  -d '{"reference":"transfer","postings":[
        {"account_id":"<ACCOUNT_A>","amount":-1000,"currency":"IDR"},
        {"account_id":"<ACCOUNT_B>","amount": 1000,"currency":"IDR"}]}'
# replaying the same key returns the same entry; an unbalanced entry → 400

# 4) read a derived balance (SUM of postings)
curl -s $BASE/accounts/<ACCOUNT_B>/balance

# 5) FX: quote, then convert between the user's wallets
curl -s -X POST $BASE/exchange/quote \
  -H 'Content-Type: application/json' \
  -d '{"from":"USD","to":"IDR","amount":1000}'
curl -s -X POST $BASE/exchange \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: conv-001' \
  -d '{"user_id":"<USER_PUBLIC_ID>","from_account_id":"<USD_ACCOUNT>","to_account_id":"<IDR_ACCOUNT>","amount":1000}'
```

## Project layout

```
pkg/            shared kernel: apperror, domainerr, money, id, validate,
                config, logger, serve, grpckit, pgxdb (pool/tx/retry)
api/            buf modules: grpc/ (service contracts) + events/
services/
  identity/     users
  accounting/   wallets + double-entry ledger
  exchange/     FX quote/convert
  gateway/      pure BFF (REST → gRPC)
tools/          pins mockgen
deploy/compose/ docker-compose stack + Dockerfile
scripts/        cover-check.sh (behavioral coverage gate)
```

Each service follows `cmd/ → internal/{delivery,usecase,repository,domain,adapter}`
with `internal/platform/db/sqlcgen` for generated queries.

## Make targets

| Target              | Purpose |
|---------------------|---------|
| `make up` / `down`  | Start / stop the full compose stack |
| `make build`        | Standalone (`GOWORK=off`) build of every module |
| `make test`         | Unit tests across every module (fast, no Docker) |
| `make race`         | Unit tests with the race detector |
| `make cover`        | Per-module coverage totals |
| `make cover-check`  | Enforce the behavioral coverage floor (`COVER_MIN`, default 90) |
| `make test-integration` | `//go:build integration` tests — **Docker required** |
| `make tidy`         | `go mod tidy` every module |
| `make proto` / `sqlc` / `mocks` / `generate` | Code generation |
| `make migrate-up`   | Apply all services' migrations (needs running DBs) |
| `make lint`         | `buf lint` the proto modules |
| `make run-<svc>`    | Run one service locally against the compose DBs |

Run `make help` for the full annotated list.

## Testing

```bash
make test              # fast unit tests (mocked Querier / gRPC clients)
make race              # + race detector
make cover-check       # behavioral coverage gate (≥90%)
make test-integration  # real Postgres via testcontainers (Docker) — proves the
                       # FOR UPDATE guard: exactly one concurrent debit succeeds
```

See [CHANGES.md](CHANGES.md) for the hardening changes layered on the Phase 0
scaffold and the coverage baseline.
