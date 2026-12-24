# DevHub API Contract

SvelteKit (`apps/web`) communicates **only** with the Go Core API (`apps/api`).
Go authenticates requests via `httpOnly` session cookies (`devhub_session`) and communicates internally with the Python AI service (`apps/ai-service`) using `X-Internal-Token`.

## Implemented Endpoints (Phases 0–3)

### System Health (Phase 0)
- `GET /healthz` & `GET /api/v1/status` — Go API + Postgres, Redis, and Python AI service status
- `GET /api/v1/ai/smoke` — Internal LangGraph smoke verification

### Auth & Developer Profiles (Phase 1)
- `GET /api/v1/auth/providers`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me` (auth)
- `GET /api/v1/auth/github` (OAuth start when configured)
- `GET /api/v1/users/{username}`
- `PATCH /api/v1/profile` (auth)

### AI-Powered CV Builder (Phase 2)
- `GET /api/v1/cvs` (auth)
- `POST /api/v1/cvs` (auth)
- `GET /api/v1/cvs/{id}` (auth)
- `PUT /api/v1/cvs/{id}` (auth — creates automatic `cv_versions` snapshot)
- `DELETE /api/v1/cvs/{id}` (auth)
- `GET /api/v1/cvs/public/{slug}`
- `GET /api/v1/users/{username}/cvs`
- `POST /api/v1/cvs/{id}/ai/enhance-bullet` (auth → Python LangGraph `bullet_enhance_graph`)
- `POST /api/v1/cvs/{id}/ai/tailor` (auth → Python LangGraph `jd_tailor_graph`)
- `POST /api/v1/cvs/ai/bootstrap` (auth → Python LangGraph `cv_bootstrap_graph`)

### Project Publishing & Interactive Feed (Phase 3)
- `GET /api/v1/feed?sort=trending|latest|cofounders&tag=...&q=...&bookmarked=true`
- `GET /api/v1/users/{username}/projects`
- `POST /api/v1/projects` (auth)
- `GET /api/v1/projects/{slug}` (returns `{ project, comments }`)
- `PUT /api/v1/projects/{slug}` (auth, owner)
- `DELETE /api/v1/projects/{slug}` (auth, owner)
- `POST /api/v1/projects/{slug}/upvote` (auth, atomic toggle)
- `POST /api/v1/projects/{slug}/bookmark` (auth, toggle)
- `GET /api/v1/projects/{slug}/comments`
- `POST /api/v1/projects/{slug}/comments` (auth, supports `parent_id` threaded replies)
- `DELETE /api/v1/projects/{slug}/comments/{commentID}` (auth, owner)

## Co-Founder Discovery, Startup Matching & Messaging (Phase 4)
- `GET /api/v1/builders?q=...&availability=...&skill=...` (hybrid `pgvector` cosine similarity + SQL filters)
- `GET /api/v1/startups?q=...&stage=...&role=...&tag=...` (active pitches seeking co-founders or with open roles)
- `GET /api/v1/connections` (auth — incoming & outgoing intro pitches)
- `POST /api/v1/connections` (auth — send structured co-founder/collaborator intro)
- `POST /api/v1/connections/{id}/respond` (auth — `accept` or `decline`; accepting auto-opens 1:1 conversation)
- `GET /api/v1/messages/conversations` (auth)
- `POST /api/v1/messages/conversations` (auth — open 1:1 conversation by username)
- `GET /api/v1/messages/conversations/{id}` (auth)
- `POST /api/v1/messages/conversations/{id}` (auth — send DM + broadcast via SSE)
- `GET /api/v1/messages/stream` (auth — live `text/event-stream` updates)

## Helper AI ("Hub Copilot") & 50k Free-Plan Quota (Phase 5)
- `GET /api/v1/ai/quota` (auth — returns `free` plan `50,000` token limit, `tokens_used`, `tokens_remaining`)
- `GET /api/v1/ai/threads` (auth)
- `POST /api/v1/ai/threads` (auth)
- `GET /api/v1/ai/threads/{id}` (auth — thread + persisted messages & cards)
- `DELETE /api/v1/ai/threads/{id}` (auth)
- `POST /api/v1/ai/threads/{id}/messages` (auth — LangGraph SSE stream + live `event: quota` update; returns `402` if 50k quota exhausted)
