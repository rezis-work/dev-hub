from __future__ import annotations

import secrets
from typing import Annotated

from fastapi import Depends, FastAPI, Header, HTTPException, status
from fastapi.responses import StreamingResponse
from pydantic import BaseModel, Field

from app.config import Settings, get_settings
from app.evals.run_evals import run_copilot_evals
from app.graphs.copilot_agent import CopilotStreamRequest, stream_copilot_reply
from app.graphs.cv_workflows import (
    run_assist_cv,
    run_bootstrap_cv,
    run_enhance_bullet,
    run_generate_tailored_cv,
    run_tailor_cv,
)
from app.graphs.smoke import smoke_graph
from app.schemas.cv import (
    AssistCVRequest,
    AssistCVResponse,
    BootstrapCVRequest,
    BootstrapCVResponse,
    EnhanceBulletRequest,
    EnhanceBulletResponse,
    FetchJobRequest,
    FetchJobResponse,
    GenerateTailoredCVRequest,
    GenerateTailoredCVResponse,
    TailorCVRequest,
    TailorCVResponse,
)
from app.services.embeddings import EMBEDDING_DIM, cosine_similarity, embed_texts
from app.services.job_fetcher import fetch_job_posting

app = FastAPI(
    title="DevHub AI Service",
    version="0.4.0",
    docs_url="/docs",
    redoc_url=None,
)

SettingsDep = Annotated[Settings, Depends(get_settings)]


def verify_internal_token(
    settings: SettingsDep,
    x_internal_token: Annotated[str | None, Header()] = None,
) -> None:
    if not x_internal_token or not secrets.compare_digest(
        x_internal_token, settings.internal_ai_token
    ):
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Invalid or missing internal service token",
        )


class HealthResponse(BaseModel):
    status: str
    service: str
    version: str
    provider: str
    model: str
    eval_model: str
    langsmith_enabled: bool
    langgraph_ready: bool


class SmokeRequest(BaseModel):
    prompt: str = "ping"


class SmokeResponse(BaseModel):
    response: str
    provider: str


class EmbedRequest(BaseModel):
    texts: list[str] = Field(min_length=1, max_length=64)


class EmbedResponse(BaseModel):
    embeddings: list[list[float]]
    dimensions: int
    provider: str


class HybridCandidate(BaseModel):
    id: str
    text: str


class HybridSearchRequest(BaseModel):
    query: str = Field(min_length=1, max_length=1000)
    candidates: list[HybridCandidate] = Field(default_factory=list, max_length=200)


class HybridSearchHit(BaseModel):
    id: str
    score: float


class HybridSearchResponse(BaseModel):
    query_embedding: list[float]
    ranked: list[HybridSearchHit]
    provider: str


@app.get("/healthz", response_model=HealthResponse)
async def healthz(settings: SettingsDep) -> HealthResponse:
    return HealthResponse(
        status="ok",
        service="devhub-ai-service",
        version="0.5.0",
        provider=settings.resolved_provider(),
        model=settings.resolved_model(),
        eval_model=settings.openai_eval_model,
        langsmith_enabled=bool(settings.langchain_tracing_v2 and settings.langchain_api_key),
        langgraph_ready=smoke_graph is not None,
    )


@app.post(
    "/internal/smoke",
    response_model=SmokeResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def run_smoke_graph(
    payload: SmokeRequest,
    settings: SettingsDep,
) -> SmokeResponse:
    result = await smoke_graph.ainvoke({"prompt": payload.prompt, "response": ""})
    return SmokeResponse(
        response=result["response"],
        provider=settings.resolved_provider(),
    )


@app.post(
    "/internal/cv/enhance-bullet",
    response_model=EnhanceBulletResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def enhance_cv_bullet(
    payload: EnhanceBulletRequest,
    settings: SettingsDep,
) -> EnhanceBulletResponse:
    return await run_enhance_bullet(payload, settings)


@app.post(
    "/internal/cv/tailor",
    response_model=TailorCVResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def tailor_cv(
    payload: TailorCVRequest,
    settings: SettingsDep,
) -> TailorCVResponse:
    return await run_tailor_cv(payload, settings)


@app.post(
    "/internal/cv/bootstrap",
    response_model=BootstrapCVResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def bootstrap_cv(
    payload: BootstrapCVRequest,
    settings: SettingsDep,
) -> BootstrapCVResponse:
    return await run_bootstrap_cv(payload, settings)


@app.post(
    "/internal/cv/fetch-job",
    response_model=FetchJobResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def fetch_job_endpoint(payload: FetchJobRequest) -> FetchJobResponse:
    return await fetch_job_posting(payload.url)


@app.post(
    "/internal/cv/assist",
    response_model=AssistCVResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def assist_cv_endpoint(
    payload: AssistCVRequest,
    settings: SettingsDep,
) -> AssistCVResponse:
    return await run_assist_cv(payload, settings)


@app.post(
    "/internal/cv/generate-tailored",
    response_model=GenerateTailoredCVResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def generate_tailored_cv_endpoint(
    payload: GenerateTailoredCVRequest,
    settings: SettingsDep,
) -> GenerateTailoredCVResponse:
    return await run_generate_tailored_cv(payload, settings)


@app.post(
    "/internal/embed",
    response_model=EmbedResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def generate_embeddings(
    payload: EmbedRequest,
    settings: SettingsDep,
) -> EmbedResponse:
    vectors, provider = await embed_texts(payload.texts, settings)
    return EmbedResponse(
        embeddings=vectors,
        dimensions=EMBEDDING_DIM,
        provider=provider,
    )


@app.post(
    "/internal/search/hybrid",
    response_model=HybridSearchResponse,
    dependencies=[Depends(verify_internal_token)],
)
async def hybrid_search(
    payload: HybridSearchRequest,
    settings: SettingsDep,
) -> HybridSearchResponse:
    all_texts = [payload.query] + [c.text for c in payload.candidates]
    vectors, provider = await embed_texts(all_texts, settings)
    query_vec = vectors[0]

    hits = [
        HybridSearchHit(id=cand.id, score=round(cosine_similarity(query_vec, vec), 4))
        for cand, vec in zip(payload.candidates, vectors[1:], strict=True)
    ]
    hits.sort(key=lambda h: h.score, reverse=True)
    return HybridSearchResponse(
        query_embedding=query_vec,
        ranked=hits,
        provider=provider,
    )


@app.post(
    "/internal/copilot/stream",
    dependencies=[Depends(verify_internal_token)],
)
async def copilot_stream(
    payload: CopilotStreamRequest,
    settings: SettingsDep,
) -> StreamingResponse:
    return StreamingResponse(
        stream_copilot_reply(payload, settings),
        media_type="text/event-stream",
        headers={
            "Cache-Control": "no-cache",
            "Connection": "keep-alive",
            "X-Accel-Buffering": "no",
        },
    )


@app.post(
    "/internal/evals/run",
    dependencies=[Depends(verify_internal_token)],
)
async def run_evals_endpoint(settings: SettingsDep) -> dict:
    return await run_copilot_evals(settings)
