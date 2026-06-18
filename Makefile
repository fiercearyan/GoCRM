# GoCRM developer workflow.
# Modules are tied together by go.work; most Go commands run from the repo root.

SHELL := /bin/bash
COMPOSE := docker compose -f deploy/docker-compose.yml
MODULES := ./pkg/... ./services/auth/...

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

.PHONY: tidy
tidy: ## Resolve dependencies for every module
	cd pkg && go mod tidy
	cd services/auth && go mod tidy

.PHONY: build
build: ## Build all binaries
	cd services/auth && go build ./...

.PHONY: test
test: ## Run unit tests with race detector
	go test -race -count=1 $(MODULES)

.PHONY: cover
cover: ## Run tests and print coverage summary
	go test -covermode=atomic -coverprofile=coverage.out $(MODULES)
	go tool cover -func=coverage.out | tail -n 1

.PHONY: lint
lint: ## Run golangci-lint (install: https://golangci-lint.run)
	golangci-lint run ./...

.PHONY: vet
vet: ## go vet across modules
	go vet $(MODULES)

.PHONY: proto
proto: ## Generate gRPC stubs (requires buf: https://buf.build)
	cd proto && buf generate

.PHONY: up
up: ## Start the local stack (postgres, redis, kafka, auth)
	$(COMPOSE) up --build -d

.PHONY: down
down: ## Stop the local stack and remove volumes
	$(COMPOSE) down -v

.PHONY: logs
logs: ## Tail auth service logs
	$(COMPOSE) logs -f auth

.PHONY: migrate
migrate: ## Run auth migrations against the local database
	$(COMPOSE) run --rm auth-migrate

.PHONY: security
security: ## Run gosec + govulncheck
	gosec ./... || true
	govulncheck $(MODULES)
