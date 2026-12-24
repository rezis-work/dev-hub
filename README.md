# Software Engineers Hub (DevHub)

A builder-first platform for software engineers to create AI-powered CVs, publish side projects & startups, engage on a developer feed, find co-founders, and collaborate with a LangGraph Helper AI.

## Monorepo Architecture

- `apps/web` — **SvelteKit 2 + Svelte 5** (TypeScript, Tailwind CSS v4, SSR + Form Actions + SSE)
- `apps/api` — **Go Core API** (`chi`, `pgx/v5`, `go-redis`, `log/slog`, single API Gateway / System of Record)
- `apps/ai-service` — **Python AI Service** (`uv`, FastAPI, LangChain, LangGraph, `pgvector` embeddings)
- `infra/` — Local Docker Compose stack (PostgreSQL 16 + `pgvector`, Redis 7, MinIO)
- `docs/` — API contracts & architecture documentation

## Quick Start

1. Copy environment config:
   ```bash
   cp .env.example .env
   ```
2. Start local infrastructure:
   ```bash
   make infra-up
   ```
3. Run the three services in separate terminals:
   ```bash
   make dev-ai    # http://localhost:8001
   make dev-api   # http://localhost:8080
   make dev-web   # http://localhost:5173
   ```
