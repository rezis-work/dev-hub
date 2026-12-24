.PHONY: help infra-up infra-down infra-logs dev-web dev-api dev-ai test-web test-api test-ai test-e2e test-all seed db-clear check-env

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

check-env: ## Verify local runtimes (Node, Go, Python/uv, Docker)
	@echo "Node:   $$(node -v 2>/dev/null || echo 'MISSING')"
	@echo "Go:     $$(go version 2>/dev/null || echo 'MISSING (install via: brew install go)')"
	@echo "Python: $$(python3 --version 2>/dev/null || echo 'MISSING')"
	@echo "uv:     $$(uv --version 2>/dev/null || echo 'MISSING')"
	@echo "Docker: $$(docker --version 2>/dev/null || echo 'MISSING')"

infra-up: ## Start Postgres (pgvector), Redis, and MinIO
	docker-compose -f infra/docker-compose.yml --env-file .env up -d

infra-down: ## Stop local infrastructure containers
	docker-compose -f infra/docker-compose.yml down

infra-logs: ## Tail infrastructure logs
	docker-compose -f infra/docker-compose.yml logs -f

dev-web: ## Run SvelteKit frontend dev server (http://localhost:5173)
	cd apps/web && npm run dev

dev-api: ## Run Go core API server (http://localhost:8080)
	cd apps/api && go run ./cmd/server

dev-ai: ## Run Python LangChain/LangGraph AI service
	cd apps/ai-service && uv run uvicorn app.main:app --reload --port $${AI_SERVICE_PORT:-18001}

test-web: ## Run SvelteKit typecheck
	cd apps/web && npm run check

test-api: ## Run Go tests
	cd apps/api && go test ./...

test-ai: ## Run Python AI service tests
	cd apps/ai-service && uv run ruff check . && uv run pytest -v

test-e2e: ## Run Playwright E2E smoke suite against running local stack
	cd apps/web && npm run test:e2e

test-all: test-web test-api test-ai ## Run all unit & lint checks across Web, Go API, and AI service

seed: ## Seed demo data (16 builders, 8 CVs, 20 projects, comments) into API_URL
	python3 scripts/seed.py

db-clear: ## Clear all local DevHub database rows (keeps schema & migrations)
	cd apps/ai-service && uv run python ../../scripts/clear_local_db.py
