ifneq ($(wildcard .env),)
include .env
export
else
$(warning WARNING: .env file not found! Using .env.example)
include .env.example
export
endif

BASE_STACK = docker compose -f docker-compose.yml
GO ?= go
GOCACHE ?= $(CURDIR)/.tmp/gocache
GO_RUN = mkdir -p $(GOCACHE) && GOCACHE=$(GOCACHE) $(GO)

.PHONY: help
help: ## Display this help screen
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Docker
compose-up: ## Start the app container
	$(BASE_STACK) up --build -d app
.PHONY: compose-up

compose-down: ## Stop docker compose services
	$(BASE_STACK) down --remove-orphans
.PHONY: compose-down

##@ Development
init-env: ## Copy .env.example to .env when missing
	@test -f .env || cp .env.example .env
.PHONY: init-env

deps: ## Download and verify Go dependencies
	$(GO_RUN) mod download
	$(GO_RUN) mod verify
.PHONY: deps

run: ## Run the application
	$(GO_RUN) run ./cmd/app
.PHONY: run

format: ## Run gofmt on the project
	$(GO_RUN) fmt ./...
.PHONY: format

test: ## Run Go tests
	$(GO_RUN) test -v ./...
.PHONY: test

build: ## Build the application binary
	$(GO_RUN) build -o ./bin/app ./cmd/app
.PHONY: build

##@ Docs
swag-v1: ## Generate Swagger docs
	$(GO_RUN) run github.com/swaggo/swag/cmd/swag@v1.16.6 init -d internal/router,internal/modules/test,pkg/response -g router.go -o docs
.PHONY: swag-v1

##@ Utilities
ls-deps: ## List outdated dependencies
	$(GO_RUN) list -m -u all
.PHONY: ls-deps

upgrade-deps: ## Upgrade dependencies and tidy the module file
	$(GO_RUN) get -u ./...
	$(GO_RUN) mod tidy
.PHONY: upgrade-deps
