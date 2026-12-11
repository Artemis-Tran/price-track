# Common tasks. Run `make help` for a list.
TEST_DB_PORT ?= 55432
TEST_DATABASE_URL ?= postgres://test:test@127.0.0.1:$(TEST_DB_PORT)/test?sslmode=disable

.PHONY: help up down logs test test-go test-ext test-db test-db-down vet

help: ## Show this help
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

up: ## Build and start the stack locally (needs .env, see .env.example)
	docker compose up -d --build

down: ## Stop the local stack (data volume is kept)
	docker compose down

logs: ## Follow logs of the local stack
	docker compose logs -f

test: test-go test-ext ## Run all tests

test-go: test-db ## Go tests, including integration tests against a throwaway Postgres
	cd backend && TEST_DATABASE_URL='$(TEST_DATABASE_URL)' go test ./...

test-ext: ## Extension tests
	cd frontend && npm ci --no-audit --no-fund && npm run test:run

test-db: ## Start the throwaway test Postgres (data lives in tmpfs)
	@docker start deals-testdb >/dev/null 2>&1 || docker run -d --name deals-testdb \
		-e POSTGRES_USER=test -e POSTGRES_PASSWORD=test -e POSTGRES_DB=test \
		-p 127.0.0.1:$(TEST_DB_PORT):5432 --tmpfs /var/lib/postgresql/data \
		postgres:17-alpine >/dev/null
	@until docker exec deals-testdb pg_isready -U test -d test >/dev/null 2>&1; do sleep 1; done

test-db-down: ## Remove the test Postgres
	docker rm -f deals-testdb

vet: ## Static checks
	cd backend && gofmt -l . | (! grep .) && go vet ./...
