# Saldo — Phase 0: Foundation (MVP Wallet)

> Saldo is a cloud-native digital wallet — P2P transfers, merchant payments, and a tamper-proof double-entry ledger — built in Go and evolved across seven phases into a production-grade distributed system.

## About the project
Saldo is a realistic fintech wallet used as a single, evolving codebase for learning senior-level backend engineering. Instead of throwaway demos, one system grows tier by tier: P2P transfers, merchant payments, and a tamper-proof double-entry ledger where money is stored as int64 minor units (cents) and every journal entry balances to zero.

## Purpose & goals
- Build ONE realistic system that grows from an MVP into a production-grade distributed platform.
- Demonstrate senior backend skills: clean architecture, correctness under concurrency, observability, operability.
- Keep money correct by construction: int64 minor units, immutable postings, idempotent money-moving endpoints.
- Every phase ends with a reproducible demo, a measurable target, and an Architecture Decision Record (ADR).

## What's new in this phase
Phase 0 is the foundation — everything else builds on it.
- Dockerized Go microservices: REST at the edge, gRPC internally.
- Double-entry ledger (journal_entries + postings) on Postgres; balance = SUM(postings).
- Idempotency contract on every money-moving endpoint (Redis SET NX guard + persisted Postgres row).
- RabbitMQ work queue + notification consumer; transactional outbox to avoid dual-write loss.
- Prometheus + Grafana RED dashboards; /healthz and /readyz on every service.

## Architecture & services
Services (Phase 0):
- gateway — REST/JSON edge (BFF); calls services over gRPC.
- accounting — account lifecycle + double-entry journal/balances MERGED into one service & DB (stays merged for atomic double-entry); balance = SUM(postings).
- transfers — orchestrates debit + credit in one DB transaction.
- payments — authorize/hold then capture against a mock PSP.
- notification — consumes RabbitMQ events.

Infrastructure: PostgreSQL (per service), Redis (idempotency + balance cache), RabbitMQ, Prometheus, Grafana.

## Tech stack
Go · gRPC · REST · Docker / docker-compose · PostgreSQL · Redis · RabbitMQ · Prometheus · Grafana

## Prerequisites
- Go 1.22+
- Docker + Docker Compose
- protoc + buf (gRPC codegen)
- make

## Quick start
    git clone https://github.com/<you>/saldo.git
    cd saldo
    cp .env.example .env
    docker compose up --build
    # gateway: http://localhost:8080  |  Grafana: http://localhost:3000

Smoke test (create accounts, fund one, transfer, read balance):
    make demo

## Development environment setup
    # 1. install codegen toolchain
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    # 2. generate gRPC stubs
    make proto
    # 3. start dependencies only
    docker compose up -d postgres redis rabbitmq prometheus grafana
    # 4. run database migrations
    make migrate
    # 5. run a service locally
    make dev SERVICE=ledger

## Production environment setup
Phase 0 deploys as a Docker Compose stack on a single host/VM.
    cp .env.example .env.prod          # strong secrets, real DB creds
    docker compose -f docker-compose.prod.yml --env-file .env.prod up -d
Notes:
- Put the gateway behind a TLS-terminating reverse proxy (Caddy/Nginx/Traefik).
- Use a managed/persistent Postgres volume and back it up.
- Redis is a cache; Postgres is the source of truth.
- Scrape /metrics with Prometheus and import the "Wallet RED" Grafana dashboard.
(Kubernetes, Helm, and cloud delivery arrive in Phase 1 / Phase 2C.)

## Configuration
Key environment variables (see .env.example):
- DATABASE_URL   — Postgres DSN
- REDIS_ADDR     — Redis host:port
- RABBITMQ_URL   — AMQP URL
- HTTP_PORT / GRPC_PORT — service ports
- LOG_LEVEL      — structured log level

## Observability & verification
- Metrics: each service exposes /metrics (RED histograms).
- Dashboards: Grafana at :3000 (change the default admin password).
- Health: /healthz (liveness), /readyz (readiness).
- Done signal: `docker compose up` → a transfer succeeds end-to-end with an idempotency key; RED metrics visible in Grafana.

## Roadmap
Phase 0 (here) → 1 (K8s, Kafka, OpenTelemetry, Jaeger) → 2A (CQRS+ES, Saga) → 2B (mesh, Vault, OIDC) → 2C (Terraform, ArgoCD) → 3 (cloud, pprof, Raft, eBPF, WASM) → 4 (data at scale) → 5 (SRE/resilience) → 6 (consistency) → 7 (API & platform).