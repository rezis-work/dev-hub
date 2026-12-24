FROM ghcr.io/astral-sh/uv:python3.12-bookworm-slim
WORKDIR /app

COPY pyproject.toml uv.lock* ./
RUN uv sync --no-dev --frozen || uv sync --no-dev

COPY app ./app

EXPOSE 8001
CMD ["uv", "run", "uvicorn", "app.main:app", "--host", "::", "--port", "8001"]
