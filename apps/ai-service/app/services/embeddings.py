from __future__ import annotations

import hashlib
import math
import re
from typing import Literal

from app.config import Settings

EMBEDDING_DIM = 1536

# Lightweight concept aliases so local mock embeddings behave semantically for engineering queries.
_CONCEPT_SYNONYMS: dict[str, list[str]] = {
    "go": ["golang", "backend", "systems", "microservices"],
    "golang": ["go", "backend", "systems"],
    "rust": ["systems", "wasm", "webgpu", "performance", "backend"],
    "svelte": ["sveltekit", "frontend", "typescript", "ui"],
    "sveltekit": ["svelte", "frontend", "fullstack", "typescript"],
    "react": ["nextjs", "frontend", "typescript", "ui"],
    "python": ["ai", "ml", "fastapi", "langchain", "langgraph", "backend"],
    "ai": ["llm", "ml", "langchain", "langgraph", "rag", "agents", "pgvector"],
    "llm": ["ai", "langchain", "langgraph", "agents", "rag"],
    "langgraph": ["ai", "langchain", "agents", "llm", "python"],
    "langchain": ["ai", "langgraph", "agents", "llm", "python"],
    "cofounder": ["startup", "founder", "founding", "co-founder", "venture"],
    "co-founder": ["startup", "founder", "founding", "cofounder"],
    "founder": ["startup", "cofounder", "founding"],
    "startup": ["cofounder", "founder", "mvp", "product"],
    "postgres": ["postgresql", "sql", "database", "pgvector", "backend"],
    "postgresql": ["postgres", "sql", "database", "pgvector"],
    "kubernetes": ["k8s", "devops", "infra", "cloud", "docker"],
    "frontend": ["ui", "design", "svelte", "react", "typescript", "css"],
    "backend": ["api", "distributed", "systems", "database", "go", "python"],
    "fullstack": ["frontend", "backend", "product", "typescript"],
}

_TOKEN_RE = re.compile(r"[a-z0-9+#._-]{2,}")


def _normalize(vec: list[float], target_dim: int = EMBEDDING_DIM) -> list[float]:
    if len(vec) < target_dim:
        vec = vec + [0.0] * (target_dim - len(vec))
    elif len(vec) > target_dim:
        vec = vec[:target_dim]

    norm = math.sqrt(sum(v * v for v in vec))
    if norm <= 1e-12:
        return vec
    return [v / norm for v in vec]


def _mock_embed(text: str, dim: int = EMBEDDING_DIM) -> list[float]:
    """Deterministic 1536-dim semantic feature-hashed embedding with concept expansion."""
    vec = [0.0] * dim
    tokens = _TOKEN_RE.findall(text.lower())

    def add_feature(feat: str, weight: float) -> None:
        digest = hashlib.blake2b(feat.encode("utf-8"), digest_size=8).digest()
        idx = int.from_bytes(digest[:4], "little") % dim
        sign = 1.0 if (digest[4] & 1) == 0 else -1.0
        vec[idx] += sign * weight

    for tok in tokens:
        add_feature(f"tok:{tok}", 1.5)
        for syn in _CONCEPT_SYNONYMS.get(tok, ()):
            add_feature(f"tok:{syn}", 0.55)
        # Character 3-grams catch partial matches (e.g., distributed / distribution)
        if len(tok) >= 4:
            for i in range(len(tok) - 2):
                add_feature(f"tri:{tok[i : i + 3]}", 0.25)

    for i in range(len(tokens) - 1):
        add_feature(f"bi:{tokens[i]}_{tokens[i + 1]}", 0.8)

    return _normalize(vec, dim)


def cosine_similarity(a: list[float], b: list[float]) -> float:
    dot = sum(x * y for x, y in zip(a, b, strict=False))
    na = math.sqrt(sum(x * x for x in a))
    nb = math.sqrt(sum(y * y for y in b))
    if na <= 1e-12 or nb <= 1e-12:
        return 0.0
    return max(-1.0, min(1.0, dot / (na * nb)))


async def embed_texts(
    texts: list[str], settings: Settings
) -> tuple[list[list[float]], Literal["gemini", "openai", "mock"]]:
    provider = settings.resolved_provider()
    cleaned = [t.strip() or "software engineer" for t in texts]

    if provider == "openai":
        try:
            from langchain_openai import OpenAIEmbeddings

            model = OpenAIEmbeddings(
                model=settings.openai_embedding_model,
                api_key=settings.openai_api_key,
                dimensions=EMBEDDING_DIM,
            )
            raw = await model.aembed_documents(cleaned)
            return ([_normalize(v, EMBEDDING_DIM) for v in raw], "openai")
        except Exception:
            if not settings.ai_fallback_to_mock:
                raise

    if provider == "gemini":
        try:
            from langchain_google_genai import GoogleGenerativeAIEmbeddings

            model = GoogleGenerativeAIEmbeddings(
                model=settings.gemini_embedding_model,
                google_api_key=settings.gemini_api_key,
            )
            raw = await model.aembed_documents(cleaned)
            return ([_normalize(v, EMBEDDING_DIM) for v in raw], "gemini")
        except Exception:
            if not settings.ai_fallback_to_mock:
                raise

    return ([_mock_embed(t, EMBEDDING_DIM) for t in cleaned], "mock")
