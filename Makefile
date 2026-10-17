# Atlas Starter (Go + SvelteKit) — common tasks. Run `make` for the list.
#
# Go targets use the local toolchain when present and fall back to the
# golang Docker image otherwise (see GO_RUN).

SHELL := /bin/bash
.DEFAULT_GOAL := help

API_DIR      := apps/api
PROD_COMPOSE := docker compose -f docker-compose.prod.yml
PROFILE      ?= 1c1g
DATABASE_URL ?= postgres://atlas:atlas_secret@localhost:5434/atlas

HAS_GO := $(shell command -v go 2>/dev/null)
ifdef HAS_GO
GO_RUN = cd $(API_DIR) &&
GO_DB  = $(DATABASE_URL)
else
GO_RUN = docker run --rm -v "$(CURDIR)/$(API_DIR)":/src -w /src -v atlas-gomod:/go/pkg/mod golang:1
# Inside the container, the dev Postgres is reachable through the host.
GO_DB  = $(subst localhost,host.docker.internal,$(DATABASE_URL))
endif
# apps/api/.env is still loaded, but an exported DATABASE_URL wins over it.
GO_ENV = $(if $(HAS_GO),,DATABASE_URL=$(GO_DB))

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ── Setup ─────────────────────────────────────────────────────────────────

.PHONY: install
install: ## Install JS dependencies
	pnpm install

$(API_DIR)/.env:
	cp $(API_DIR)/.env.example $@

.PHONY: env
env: $(API_DIR)/.env ## Create apps/api/.env from the example (if missing)

.PHONY: setup
setup: install env db-up seed ## First-time setup: deps, env, Postgres, migrations + admin

# ── Development ───────────────────────────────────────────────────────────

.PHONY: dev
dev: ## Run api :3002, web :3000, admin :3001/admin (needs local Go)
	pnpm dev

.PHONY: db-up
db-up: ## Start dev Postgres (:5434) and wait until it is ready
	docker compose up -d --wait

.PHONY: db-down
db-down: ## Stop dev Postgres (keeps data)
	docker compose down

.PHONY: db-reset
db-reset: ## Drop dev Postgres data, start fresh and re-seed
	docker compose down -v
	$(MAKE) db-up seed

.PHONY: migrate
migrate: env ## Apply pending migrations
	$(GO_RUN) sh -c '$(GO_ENV) go run ./cmd/api migrate'

.PHONY: seed
seed: env ## Apply migrations and create the admin user
	$(GO_RUN) sh -c '$(GO_ENV) go run ./cmd/api seed'

# ── Quality ───────────────────────────────────────────────────────────────

.PHONY: check
check: check-web check-api ## All static checks

.PHONY: check-web
check-web: ## svelte-check + tsc
	pnpm turbo check --filter='!api'

.PHONY: check-api
check-api: ## gofmt, go vet, staticcheck
	$(GO_RUN) sh -c 'test -z "$$(gofmt -l .)" && go vet ./... && go tool staticcheck ./...'

.PHONY: test
test: ## API integration tests (needs dev Postgres: make db-up)
	$(GO_RUN) sh -c 'DATABASE_URL=$(GO_DB) go test ./...'

.PHONY: format
format: ## Prettier + gofmt
	pnpm format
	$(GO_RUN) gofmt -w .

.PHONY: gen-api
gen-api: ## Regenerate openapi.json and frontend types after API changes
	$(GO_RUN) sh -c 'go run ./cmd/api openapi > openapi.json'
	pnpm --filter @workspace/api-client generate

# ── Build & production ────────────────────────────────────────────────────

.PHONY: build
build: ## Build all apps
	pnpm build

.PHONY: prod-build
prod-build: ## Build production images
	$(PROD_COMPOSE) build

.PHONY: prod-up
prod-up: ## Start the production stack locally (Caddy on :80)
	$(PROD_COMPOSE) up -d

.PHONY: prod-down
prod-down: ## Stop the production stack
	$(PROD_COMPOSE) down

# ── Benchmark ─────────────────────────────────────────────────────────────

.PHONY: bench
bench: ## Simulated-VPS benchmark (PROFILE=1c1g|2c2g); needs `make prod-build`
	bench/stack.sh $(PROFILE)
	bench/run.sh $(PROFILE); status=$$?; bench/stack.sh down; exit $$status

# ── Software Factory ──────────────────────────────────────────────────────

BOARD_PORT ?= 4747

.PHONY: board
board: ## Live kanban of factory runs on http://localhost:4747 (override: BOARD_PORT=…)
	node .claude/factory/board.mjs --serve $(BOARD_PORT)

.PHONY: board-html
board-html: ## Write a static snapshot to docs/factory/board.html
	node .claude/factory/board.mjs

# ── Cleanup ───────────────────────────────────────────────────────────────

.PHONY: clean
clean: ## Remove build output
	rm -rf $(API_DIR)/bin apps/web/build apps/admin/build \
		apps/web/.svelte-kit apps/admin/.svelte-kit .turbo
