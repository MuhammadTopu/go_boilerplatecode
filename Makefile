# Run `make help` to list the targets.

BINARY := bin/app
MODULE := $(shell go list -m)

.PHONY: help
help: ## List the targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

.PHONY: infra
infra: ## Start postgres, redis and rustfs in docker
	docker compose up -d postgres redis rustfs

.PHONY: dev
dev: ## Run the server with hot reload (needs air)
	air

.PHONY: server
server: ## Run the HTTP server
	go run ./cmd/main.go server

.PHONY: worker
worker: ## Run the background worker
	go run ./cmd/main.go worker

.PHONY: migrate
migrate: ## Apply all migrations
	go run ./cmd/main.go migrate up

.PHONY: migrate-down
migrate-down: ## Roll back the last migration
	go run ./cmd/main.go migrate down

.PHONY: migration
migration: ## Create a migration: make migration name=create_posts
	go run ./cmd/main.go migrate create $(name)

.PHONY: seed
seed: ## Create the system admin from SYSTEM_ADMIN_* env vars
	go run ./cmd/main.go seed

.PHONY: build
build: ## Build the binary into bin/app
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/main.go

.PHONY: test
test: ## Run the tests
	go test ./... -race -count=1

.PHONY: lint
lint: ## go vet + gofmt check
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)

.PHONY: tidy
tidy: ## go mod tidy
	go mod tidy

.PHONY: docker
docker: ## Build the docker image
	docker build -t go-boilerplate:latest .

.PHONY: rename
rename: ## Rename the Go module: make rename module=github.com/acme/billing
	@test -n "$(module)" || (echo "usage: make rename module=github.com/acme/billing"; exit 1)
	go mod edit -module $(module)
	grep -rl --include='*.go' '$(MODULE)' . | xargs sed -i.bak 's#$(MODULE)#$(module)#g'
	find . -name '*.go.bak' -delete
	go build ./...
	@echo "Module renamed to $(module)"
