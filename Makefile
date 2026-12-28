.DEFAULT_GOAL := help
-include .env
export

ENV     ?= dev
VERSION ?= HEAD
TICKET  ?=
DEPLOY  := go run ./cmd/deploymcp -env $(ENV)

.PHONY: help setup build run test lint policy ci evals evals-check rehearse \
	gate approve approve-release release status rollback stop traffic watch \
	diagnose fix-mode-on fix-mode-off

help: ## List the commands
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

setup: ## Check tools, create the database and load sample data
	@scripts/check-tools.sh
	@go run ./cmd/migrate
	@go run ./cmd/seed

build: ## Compile every command
	@go build -o bin/ ./cmd/... && echo "Build succeeded"

run: ## Run the API on localhost:8080
	@go run ./cmd/rest

test: ## Run the tests with the race detector
	@go test -race ./...

lint: ## Check formatting, go vet and staticcheck
	@test -z "$$(gofmt -l cmd internal modules)" || { echo "run gofmt on:"; gofmt -l cmd internal modules; exit 1; }
	@go vet ./...
	@go tool staticcheck ./...
	@echo "Lint clean"

policy: ## Check the layer and redirect rules
	@scripts/check-policy.sh

ci: ## Run what GitHub Actions runs on a pull request
	@$(MAKE) build lint policy test evals-check rehearse
	@echo "CI passed"

evals-check: ## Test the eval checker (no model calls)
	@evals/selftest.sh

evals: ## Run the evals with Claude (uses your plan): make evals [ONLY=name]
	@evals/run.sh $(ONLY)

rehearse: ## Release and roll back in a throwaway copy
	@scripts/rehearse-release.sh

gate: ## Check that protected code at VERSION has a human approval
	@go run ./cmd/approve check -version $(VERSION) $(if $(TICKET),-ticket $(TICKET))

approve: ## People only: review and approve protected code
	@go run ./cmd/approve code

approve-release: ## People only: authorize a tag for production: VERSION=v1.0.0
	@go run ./cmd/approve release -version $(VERSION)

release: ## Release VERSION to ENV. Prod needs VERSION=v1.0.0 TICKET=CHG-0001
	@$(DEPLOY) release $(VERSION) $(TICKET)

status: ## Health of ENV under a little traffic
	@$(DEPLOY) status

rollback: ## Make the previous version live in ENV
	@$(DEPLOY) rollback

stop: ## Stop dev, staging and prod
	@for env in dev staging prod; do go run ./cmd/deploymcp -env $$env stop; done; echo "stopped"

traffic: ## Send production traffic and store one metrics reading
	@go run ./cmd/trafficgen -env prod

watch: ## Compare the newest production reading with its normal range
	@go run ./cmd/bandcheck -env prod

diagnose: ## Ask Claude to diagnose the current alert (uses your plan)
	@ops/diagnose.sh

fix-mode-on: ## Stop Claude editing test files while it fixes a bug
	@touch .fix-mode; echo "fix mode on: Claude cannot edit *_test.go"

fix-mode-off: ## Let Claude edit test files again
	@rm -f .fix-mode; echo "fix mode off"
