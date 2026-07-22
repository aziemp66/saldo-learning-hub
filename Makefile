# Saldo — multi-module monorepo Makefile.
#
# Authored for this go.work layout: shared `pkg/` + `api/` modules, four service
# modules under `services/`, and a `tools/` module pinning mockgen. Recipes loop
# over the per-service `db/` + `sqlc.yaml`, the two buf modules, per-module
# `go test`, and the compose stack.

# Service modules. DB_SERVICES own a Postgres DB (migrations + sqlc); the gateway
# is a pure BFF with neither.
SERVICES      := identity accounting exchange gateway
DB_SERVICES   := identity accounting exchange
GO_MODULES    := pkg api $(addprefix services/,$(SERVICES)) tools

# Per-service Postgres URLs (host ports from docker-compose; override as needed).
IDENTITY_DB_URL   ?= postgres://saldo:saldo@localhost:5432/identity_db?sslmode=disable
ACCOUNTING_DB_URL ?= postgres://saldo:saldo@localhost:5433/accounting_db?sslmode=disable
EXCHANGE_DB_URL   ?= postgres://saldo:saldo@localhost:5434/exchange_db?sslmode=disable

COMPOSE := docker compose -f deploy/compose/docker-compose.yml
MOCKGEN := go run go.uber.org/mock/mockgen

.PHONY: help
help: ## List targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

# --- codegen ------------------------------------------------------------------

.PHONY: proto
proto: ## Generate gRPC + event stubs from the two buf modules
	cd api/grpc && buf generate
	cd api/events && buf generate

.PHONY: sqlc
sqlc: ## Generate sqlc code for every DB-backed service
	@for svc in $(DB_SERVICES); do \
		echo ">> sqlc: $$svc"; \
		( cd services/$$svc && sqlc generate ); \
	done

.PHONY: mocks
mocks: ## Regenerate all gomock doubles
	# identity
	$(MOCKGEN) -typed -source=services/identity/internal/domain/user.go \
		-destination=services/identity/internal/mocks/user_mock.go -package=mocks
	$(MOCKGEN) -typed -source=services/identity/internal/platform/db/sqlcgen/querier.go \
		-destination=services/identity/internal/platform/db/sqlcgen/mocks/querier_mock.go -package=mocks
	# accounting
	$(MOCKGEN) -typed -source=services/accounting/internal/domain/account.go \
		-destination=services/accounting/internal/mocks/account_mock.go -package=mocks
	$(MOCKGEN) -typed -source=services/accounting/internal/domain/ledger.go \
		-destination=services/accounting/internal/mocks/ledger_mock.go -package=mocks
	$(MOCKGEN) -typed -source=services/accounting/internal/platform/db/sqlcgen/querier.go \
		-destination=services/accounting/internal/platform/db/sqlcgen/mocks/querier_mock.go -package=mocks
	# exchange
	$(MOCKGEN) -typed -source=services/exchange/internal/domain/exchange.go \
		-destination=services/exchange/internal/mocks/exchange_mock.go -package=mocks
	$(MOCKGEN) -typed -source=services/exchange/internal/platform/db/sqlcgen/querier.go \
		-destination=services/exchange/internal/platform/db/sqlcgen/mocks/querier_mock.go -package=mocks
	# gateway (reflect mode over the generated gRPC client interfaces)
	$(MOCKGEN) -typed -destination=services/gateway/internal/mocks/identity_mock.go -package=mocks \
		github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity IdentityClient
	$(MOCKGEN) -typed -destination=services/gateway/internal/mocks/accounting_mock.go -package=mocks \
		github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/accounting AccountingClient
	$(MOCKGEN) -typed -destination=services/gateway/internal/mocks/exchange_mock.go -package=mocks \
		github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/exchange ExchangeClient

.PHONY: generate
generate: proto sqlc mocks ## Run all code generation

# --- build & test -------------------------------------------------------------

.PHONY: tidy
tidy: ## go mod tidy every module
	@for m in $(GO_MODULES); do echo ">> tidy: $$m"; ( cd $$m && go mod tidy ); done

.PHONY: build
build: ## Standalone (GOWORK=off) build of every module — proves self-sufficiency
	@for m in $(GO_MODULES); do \
		echo ">> build: $$m"; \
		( cd $$m && GOWORK=off go build ./... ) || exit 1; \
	done

# Modules that actually contain tests (pkg + the four services).
TEST_MODULES := pkg $(addprefix services/,$(SERVICES))

.PHONY: test
test: ## Run unit tests across every module
	@for m in $(TEST_MODULES); do echo ">> test: $$m"; ( cd $$m && go test ./... ) || exit 1; done

.PHONY: race
race: ## Run tests with the race detector
	@for m in $(TEST_MODULES); do echo ">> race: $$m"; ( cd $$m && go test -race ./... ) || exit 1; done

.PHONY: cover
cover: ## Run tests with coverage; print each module's total
	@for m in $(TEST_MODULES); do \
		echo ">> cover: $$m"; \
		( cd $$m && go test -coverprofile=coverage.out ./... >/dev/null && go tool cover -func=coverage.out | tail -1 ); \
	done

# Behavioral coverage floor. Excludes generated + infra + DB-only code (see
# scripts/cover-check.sh and CHANGES.md). Override with COVER_MIN=NN.
COVER_MIN ?= 90

.PHONY: cover-check
cover-check: ## Enforce the behavioral-layer coverage floor (COVER_MIN, default 90)
	@COVER_MIN=$(COVER_MIN) ./scripts/cover-check.sh $(TEST_MODULES)

.PHONY: test-integration
test-integration: ## Run //go:build integration tests (Docker required) per DB module
	@for m in $(DB_SERVICES); do \
		echo ">> test-integration: services/$$m"; \
		( cd services/$$m && go test -race -tags=integration ./... ) || exit 1; \
	done

.PHONY: lint
lint: ## buf lint the proto modules
	cd api/grpc && buf lint
	cd api/events && buf lint

# --- migrations ---------------------------------------------------------------
# `migrate` CLI; per-service path + URL. Usage: make migrate-up-identity

define migrate_tmpl
.PHONY: migrate-up-$(1) migrate-down-$(1)
migrate-up-$(1): ## Apply $(1) migrations
	migrate -path services/$(1)/db/migrations -database "$($(shell echo $(1) | tr a-z A-Z)_DB_URL)" up
migrate-down-$(1): ## Roll back the last $(1) migration
	migrate -path services/$(1)/db/migrations -database "$($(shell echo $(1) | tr a-z A-Z)_DB_URL)" down 1
endef
$(foreach svc,$(DB_SERVICES),$(eval $(call migrate_tmpl,$(svc))))

.PHONY: migrate-up
migrate-up: $(addprefix migrate-up-,$(DB_SERVICES)) ## Apply all services' migrations

# --- run (local, against compose DBs) ----------------------------------------

.PHONY: run-identity run-accounting run-exchange run-gateway
run-identity: ## Run the identity service locally
	cd services/identity && go run ./cmd/identity
run-accounting: ## Run the accounting service locally
	cd services/accounting && go run ./cmd/accounting
run-exchange: ## Run the exchange service locally
	cd services/exchange && go run ./cmd/exchange
run-gateway: ## Run the gateway locally
	cd services/gateway && go run ./cmd/gateway

# --- compose stack ------------------------------------------------------------

.PHONY: up
up: ## Build + start the full stack (3 DBs, migrations, 4 services)
	$(COMPOSE) up --build -d

.PHONY: down
down: ## Stop the stack and remove volumes
	$(COMPOSE) down

.PHONY: logs
logs: ## Tail the stack logs
	$(COMPOSE) logs -f

.PHONY: ps
ps: ## Show stack status
	$(COMPOSE) ps
