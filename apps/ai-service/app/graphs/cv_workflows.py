from __future__ import annotations

import re
from typing import TypedDict

from langchain_core.messages import HumanMessage, SystemMessage
from langgraph.graph import END, START, StateGraph
from pydantic import BaseModel, Field

from app.config import Settings
from app.providers import get_chat_model
from app.schemas.cv import (
    BootstrapCVRequest,
    BootstrapCVResponse,
    BulletVariant,
    CVContent,
    CVEducation,
    CVExperience,
    CVProject,
    EnhanceBulletRequest,
    EnhanceBulletResponse,
    TailorBulletSuggestion,
    TailorCVRequest,
    TailorCVResponse,
)

# ---------------------------------------------------------------------------
# 1. LangGraph Workflow: Bullet Point Impact Enhancer
# ---------------------------------------------------------------------------


class _BulletLLMOutput(BaseModel):
    critique: str = Field(description="1-2 sentence critique identifying missing metrics/verbs.")
    variants: list[BulletVariant] = Field(
        min_length=3,
        max_length=3,
        description="Exactly 3 rewrites: Impact & Metrics, Technical Depth, Concise.",
    )


class BulletState(TypedDict):
    bullet: str
    role: str
    company: str
    tech_stack: list[str]
    provider: str
    signals: dict[str, bool]
    critique: str
    variants: list[BulletVariant]


def _analyze_bullet_node(state: BulletState) -> dict:
    text = state["bullet"].strip()
    has_metric = bool(re.search(r"\b\d+[%xXkKmMbB+]?\b", text))
    starts_weak = bool(
        re.match(r"^(worked on|helped|responsible for|did|made|assisted)\b", text, re.IGNORECASE)
    )
    return {
        "signals": {
            "has_metric": has_metric,
            "starts_weak": starts_weak,
            "is_short": len(text.split()) < 8,
        }
    }


def _make_bullet_graph(settings: Settings):
    async def generate_variants_node(state: BulletState) -> dict:
        provider = settings.resolved_provider()
        if provider == "mock":
            return _mock_enhance_bullet(state)

        llm = get_chat_model(settings).with_structured_output(_BulletLLMOutput)
        sys_prompt = (
            "You are a staff software engineering career coach. Rewrite resume bullets using the "
            "Google XYZ formula (Accomplished X as measured by Y, by doing Z). Never invent fake "
            "numbers — use clear placeholders like [X%] or [N ms] where metrics are missing."
        )
        user_prompt = (
            f"Role: {state['role'] or 'Software Engineer'}\n"
            f"Company: {state['company'] or 'N/A'}\n"
            f"Tech stack context: {', '.join(state['tech_stack']) or 'General software engineering'}\n"
            f"Automated audit signals: {state['signals']}\n"
            f"Original bullet: {state['bullet']}\n\n"
            "Return a concise critique and exactly 3 variants with styles: "
            "'Impact & Metrics', 'Technical Depth', and 'Concise'."
        )
        try:
            out: _BulletLLMOutput = await llm.ainvoke(
                [SystemMessage(content=sys_prompt), HumanMessage(content=user_prompt)]
            )
            return {"critique": out.critique, "variants": out.variants, "provider": provider}
        except Exception:
            if settings.ai_fallback_to_mock:
                return _mock_enhance_bullet(state)
            raise

    g = StateGraph(BulletState)
    g.add_node("analyze", _analyze_bullet_node)
    g.add_node("generate", generate_variants_node)
    g.add_edge(START, "analyze")
    g.add_edge("analyze", "generate")
    g.add_edge("generate", END)
    return g.compile()


def _mock_enhance_bullet(state: BulletState) -> dict:
    raw = state["bullet"].strip().rstrip(".")
    cleaned = re.sub(
        r"^(worked on|helped with|helped|responsible for|assisted with|made)\s+",
        "",
        raw,
        flags=re.IGNORECASE,
    )
    cleaned_cap = cleaned[:1].lower() + cleaned[1:] if cleaned else raw
    stack_hint = f" using {', '.join(state['tech_stack'][:3])}" if state["tech_stack"] else ""
    signals = state["signals"]

    issues: list[str] = []
    if signals.get("starts_weak"):
        issues.append("starts with a passive verb")
    if not signals.get("has_metric"):
        issues.append("lacks a quantified engineering outcome")
    critique = (
        f"This bullet {' and '.join(issues)}. Lead with ownership and tie the work to latency, "
        "reliability, or developer velocity."
        if issues
        else "Solid foundation — tightening phrasing and spotlighting scale will make it stand out to hiring engineers."
    )

    variants = [
        BulletVariant(
            style="Impact & Metrics",
            text=f"Architected and delivered {cleaned_cap}{stack_hint}, improving throughput by [X%] and reducing p99 latency by [Y ms].",
            rationale="Applies the XYZ impact pattern with clear placeholders for real metrics.",
        ),
        BulletVariant(
            style="Technical Depth",
            text=f"Engineered {cleaned_cap}{stack_hint}, hardening observability, automated test coverage, and fault tolerance in production.",
            rationale="Highlights engineering rigor and production ownership.",
        ),
        BulletVariant(
            style="Concise",
            text=f"Led end-to-end delivery of {cleaned_cap}{stack_hint}, accelerating team release velocity.",
            rationale="Crisp one-liner suited for senior/staff engineering resumes.",
        ),
    ]
    return {"critique": critique, "variants": variants, "provider": "mock"}


async def run_enhance_bullet(
    req: EnhanceBulletRequest, settings: Settings
) -> EnhanceBulletResponse:
    graph = _make_bullet_graph(settings)
    result = await graph.ainvoke(
        {
            "bullet": req.bullet,
            "role": req.role,
            "company": req.company,
            "tech_stack": req.tech_stack,
            "provider": settings.resolved_provider(),
            "signals": {},
            "critique": "",
            "variants": [],
        }
    )
    return EnhanceBulletResponse(
        critique=result["critique"],
        variants=result["variants"],
        provider=result["provider"],
    )


# ---------------------------------------------------------------------------
# 2. LangGraph Workflow: Job Description Tailoring
# ---------------------------------------------------------------------------

KNOWN_TECH_KEYWORDS = [
    "Go",
    "Golang",
    "Python",
    "TypeScript",
    "JavaScript",
    "Rust",
    "Java",
    "C++",
    "Svelte",
    "SvelteKit",
    "React",
    "Next.js",
    "Node.js",
    "FastAPI",
    "PostgreSQL",
    "Redis",
    "Kafka",
    "Docker",
    "Kubernetes",
    "AWS",
    "GCP",
    "Terraform",
    "GraphQL",
    "gRPC",
    "LangChain",
    "LangGraph",
    "LLM",
    "pgvector",
    "RAG",
    "CI/CD",
    "Microservices",
    "Distributed Systems",
]


class _TailorLLMOutput(BaseModel):
    match_score: int = Field(ge=0, le=100)
    matched_skills: list[str]
    missing_skills: list[str]
    tailored_summary: str
    bullet_suggestions: list[TailorBulletSuggestion]
    advice: list[str]


class TailorState(TypedDict):
    cv: CVContent
    job_description: str
    target_role: str
    jd_keywords: list[str]
    cv_keywords: list[str]
    output: _TailorLLMOutput | None
    provider: str


def _extract_signals_node(state: TailorState) -> dict:
    jd_lower = state["job_description"].lower()
    jd_kw = [kw for kw in KNOWN_TECH_KEYWORDS if re.search(rf"\b{re.escape(kw.lower())}\b", jd_lower)]

    cv_blob = " ".join(
        [
            state["cv"].title,
            state["cv"].summary,
            " ".join(state["cv"].skills),
            " ".join(
                " ".join([e.role, e.company, *e.highlights]) for e in state["cv"].experience
            ),
            " ".join(" ".join([p.name, p.description, *p.tech]) for p in state["cv"].projects),
        ]
    ).lower()
    cv_kw = [kw for kw in KNOWN_TECH_KEYWORDS if re.search(rf"\b{re.escape(kw.lower())}\b", cv_blob)]
    return {"jd_keywords": jd_kw, "cv_keywords": cv_kw}


def _make_tailor_graph(settings: Settings):
    async def tailor_node(state: TailorState) -> dict:
        provider = settings.resolved_provider()
        if provider == "mock":
            return {"output": _mock_tailor_cv(state), "provider": "mock"}

        llm = get_chat_model(settings).with_structured_output(_TailorLLMOutput)
        sys_prompt = (
            "You are a technical recruiter and staff engineer helping tailor a developer's CV to "
            "a target job description. Be honest about skill gaps, never fabricate experience, and "
            "propose crisp summary and bullet refinements."
        )
        user_prompt = (
            f"Target role: {state['target_role'] or 'As described in JD'}\n"
            f"Extracted JD keywords: {state['jd_keywords']}\n"
            f"Extracted CV keywords: {state['cv_keywords']}\n\n"
            f"Job Description:\n{state['job_description']}\n\n"
            f"Candidate CV JSON:\n{state['cv'].model_dump_json(indent=2)}"
        )
        try:
            out: _TailorLLMOutput = await llm.ainvoke(
                [SystemMessage(content=sys_prompt), HumanMessage(content=user_prompt)]
            )
            return {"output": out, "provider": provider}
        except Exception:
            if settings.ai_fallback_to_mock:
                return {"output": _mock_tailor_cv(state), "provider": "mock"}
            raise

    g = StateGraph(TailorState)
    g.add_node("extract_signals", _extract_signals_node)
    g.add_node("tailor", tailor_node)
    g.add_edge(START, "extract_signals")
    g.add_edge("extract_signals", "tailor")
    g.add_edge("tailor", END)
    return g.compile()


def _mock_tailor_cv(state: TailorState) -> _TailorLLMOutput:
    jd_kw = state["jd_keywords"] or ["System Design", "APIs", "Testing"]
    cv_set = {k.lower() for k in state["cv_keywords"]}
    matched = [k for k in jd_kw if k.lower() in cv_set]
    missing = [k for k in jd_kw if k.lower() not in cv_set]

    ratio = len(matched) / max(len(jd_kw), 1)
    score = max(35, min(96, int(40 + ratio * 55)))

    role_label = state["target_role"].strip() or state["cv"].title or "Software Engineer"
    top_matched = ", ".join((matched or state["cv"].skills)[:4]) or "modern full-stack systems"
    tailored_summary = (
        f"{role_label} focused on building reliable, high-leverage software with {top_matched}. "
        f"Experienced taking products from architecture to production and collaborating in fast-moving teams."
    )

    suggestions: list[TailorBulletSuggestion] = []
    for exp in state["cv"].experience[:2]:
        if exp.highlights:
            first = exp.highlights[0]
            focus = matched[0] if matched else (jd_kw[0] if jd_kw else "production reliability")
            suggestions.append(
                TailorBulletSuggestion(
                    company=exp.company or "Experience",
                    original=first,
                    suggested=f"{first.rstrip('.')} — directly reinforcing {focus} performance and measurable production impact.",
                    reason=f"Aligns your existing accomplishment with the JD's emphasis on {focus}.",
                )
            )

    advice = [
        f"Surface your hands-on work with {', '.join(matched[:3])} near the top of your summary."
        if matched
        else "Mirror the exact terminology from the job description in your summary and top experience.",
        f"If you have real exposure to {', '.join(missing[:3])}, add a concrete project or bullet demonstrating it."
        if missing
        else "Great keyword coverage — focus next on quantifying latency, scale, or revenue impact.",
    ]

    return _TailorLLMOutput(
        match_score=score,
        matched_skills=matched,
        missing_skills=missing,
        tailored_summary=tailored_summary,
        bullet_suggestions=suggestions,
        advice=advice,
    )


async def run_tailor_cv(req: TailorCVRequest, settings: Settings) -> TailorCVResponse:
    graph = _make_tailor_graph(settings)
    result = await graph.ainvoke(
        {
            "cv": req.cv,
            "job_description": req.job_description,
            "target_role": req.target_role,
            "jd_keywords": [],
            "cv_keywords": [],
            "output": None,
            "provider": settings.resolved_provider(),
        }
    )
    out: _TailorLLMOutput = result["output"]
    return TailorCVResponse(
        match_score=out.match_score,
        matched_skills=out.matched_skills,
        missing_skills=out.missing_skills,
        tailored_summary=out.tailored_summary,
        bullet_suggestions=out.bullet_suggestions,
        advice=out.advice,
        provider=result["provider"],
    )


# ---------------------------------------------------------------------------
# 3. LangGraph Workflow: Raw Text -> Structured CV Bootstrapper
# ---------------------------------------------------------------------------


class BootstrapState(TypedDict):
    raw_text: str
    cv: CVContent | None
    notes: str
    provider: str


def _make_bootstrap_graph(settings: Settings):
    async def parse_node(state: BootstrapState) -> dict:
        provider = settings.resolved_provider()
        if provider == "mock":
            return _mock_bootstrap_cv(state["raw_text"])

        llm = get_chat_model(settings).with_structured_output(CVContent)
        sys_prompt = (
            "Extract a clean, structured software engineering CV JSON object from the provided raw "
            "resume or bio text. Keep bullets crisp and preserve factual accuracy without fabricating details."
        )
        try:
            cv: CVContent = await llm.ainvoke(
                [SystemMessage(content=sys_prompt), HumanMessage(content=state["raw_text"])]
            )
            return {
                "cv": cv,
                "notes": f"Parsed structured CV via {provider}.",
                "provider": provider,
            }
        except Exception:
            if settings.ai_fallback_to_mock:
                return _mock_bootstrap_cv(state["raw_text"])
            raise

    g = StateGraph(BootstrapState)
    g.add_node("parse", parse_node)
    g.add_edge(START, "parse")
    g.add_edge("parse", END)
    return g.compile()


def _mock_bootstrap_cv(raw_text: str) -> dict:
    lines = [ln.strip() for ln in raw_text.splitlines() if ln.strip()]
    email_match = re.search(r"[\w.+-]+@[\w-]+\.[\w.-]+", raw_text)
    github_match = re.search(r"https?://github\.com/[\w-]+", raw_text)
    linkedin_match = re.search(r"https?://(?:www\.)?linkedin\.com/in/[\w-]+", raw_text)

    detected_skills = [
        kw
        for kw in KNOWN_TECH_KEYWORDS
        if re.search(rf"\b{re.escape(kw.lower())}\b", raw_text.lower())
    ]

    bullet_lines = [
        re.sub(r"^[-*•]\s*", "", ln)
        for ln in lines
        if ln.startswith(("-", "*", "•")) and len(ln) > 10
    ]

    full_name = lines[0][:60] if lines else "Software Engineer"
    if "@" in full_name or len(full_name.split()) > 5:
        full_name = "Software Engineer"

    summary = " ".join(lines[:3])[:320]
    experience = [
        CVExperience(
            id="exp-1",
            company="Previous Engineering Role",
            role="Software Engineer",
            location="Remote",
            start_date="2022",
            end_date="Present",
            highlights=bullet_lines[:4]
            if bullet_lines
            else ["Delivered production features and backend services from imported resume notes."],
        )
    ]

    cv = CVContent(
        full_name=full_name,
        title="Software Engineer",
        email=email_match.group(0) if email_match else "",
        github=github_match.group(0) if github_match else "",
        linkedin=linkedin_match.group(0) if linkedin_match else "",
        summary=summary,
        skills=detected_skills[:12],
        experience=experience,
        projects=[
            CVProject(
                id="proj-1",
                name="Featured Side Project",
                tech=detected_skills[:4],
                description="Add a side project from your DevHub portfolio.",
            )
        ],
        education=[
            CVEducation(
                id="edu-1",
                school="University / Self-Taught",
                degree="Computer Science / Software Engineering",
                period="",
            )
        ],
    )
    return {
        "cv": cv,
        "notes": "Parsed heuristically in mock AI mode. Add GEMINI_API_KEY or OPENAI_API_KEY in .env for full LLM extraction.",
        "provider": "mock",
    }


async def run_bootstrap_cv(req: BootstrapCVRequest, settings: Settings) -> BootstrapCVResponse:
    graph = _make_bootstrap_graph(settings)
    result = await graph.ainvoke(
        {
            "raw_text": req.raw_text,
            "cv": None,
            "notes": "",
            "provider": settings.resolved_provider(),
        }
    )
    return BootstrapCVResponse(
        cv=result["cv"],
        notes=result["notes"],
        provider=result["provider"],
    )
