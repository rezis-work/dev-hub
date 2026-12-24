# Production Deployment Guide (Fly.io + Vercel)

## Live Production Topology
- **Frontend (`apps/web`)**: Deployed on **Vercel** (`https://software-engineer-hub-eta.vercel.app`, Node 22).
- **Go Core API (`apps/api`)**: Deployed on **Fly.io** (`https://sehub-api.fly.dev`, `apps/api/fly.toml`).
- **Python LangGraph AI Service (`apps/ai-service`)**: Deployed on **Fly.io** (`http://sehub-ai.internal:8001`, `apps/ai-service/fly.toml`).
- **Database & Cache**: Fly.io private machines `sehub-db` (`pgvector/pgvector:pg16`) and `sehub-redis` (`redis:7-alpine`).
- **Object Storage**: Fly.io **Tigris** global S3-compatible bucket `sehub-media` (`https://fly.storage.tigris.dev`) for profile avatars & startup cover images.

---

## 1. Install & Authenticate Fly CLI

```bash
brew install flyctl
flyctl auth login
```

## 2. Provision Postgres (`pgvector`) & Deploy Python AI Service on Fly.io

```bash
# Create Postgres with pgvector (or use Managed Postgres / Neon with pgvector enabled)
flyctl postgres create --name devhub-db --region fra

# Create & deploy internal Python LangGraph AI service
cd apps/ai-service
flyctl apps create devhub-ai-service
flyctl secrets set \
  DATABASE_URL="postgres://..." \
  INTERNAL_AI_TOKEN="$(openssl rand -hex 32)" \
  OPENAI_API_KEY="sk-..." \
  OPENAI_MODEL="gpt-4o-mini" \
  OPENAI_EVAL_MODEL="gpt-4o-mini" \
  LANGCHAIN_API_KEY="lsv2_pt_..."
flyctl deploy
```

## 3. Deploy Go Core API on Fly.io

```bash
cd ../api
flyctl apps create devhub-api
flyctl secrets set \
  DATABASE_URL="postgres://..." \
  REDIS_URL="rediss://..." \
  INTERNAL_AI_TOKEN="<SAME_INTERNAL_TOKEN_AS_AI_SERVICE>" \
  SESSION_SECRET="$(openssl rand -hex 32)" \
  APP_ORIGIN="https://<YOUR_VERCEL_DOMAIN>"
flyctl deploy
```

Your Go API will be live at `https://devhub-api.fly.dev` (and will auto-apply migrations `00001`–`00005` on boot!).

## 4. Point Vercel Frontend to Fly.io Backend

In Vercel (or via CLI inside `apps/web`):
```bash
cd apps/web
vercel env add PRIVATE_API_URL production   # https://devhub-api.fly.dev
vercel env add PUBLIC_API_URL production    # https://devhub-api.fly.dev
vercel --prod
```

*(Optional)* Seed initial demo builders & projects into production if desired:
```bash
API_URL=https://devhub-api.fly.dev python3 scripts/seed.py
```
