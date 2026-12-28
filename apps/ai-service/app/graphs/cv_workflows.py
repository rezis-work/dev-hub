from __future__ import annotations

import logging
import re
from typing import TypedDict

from langchain_core.messages import HumanMessage, SystemMessage
from langgraph.graph import END, START, StateGraph
from pydantic import BaseModel, Field

from app.config import Settings
from app.providers import get_chat_model

logger = logging.getLogger(__name__)


def _structured_llm(settings: Settings, schema: type[BaseModel]):
    model = get_chat_model(settings)
    if settings.resolved_provider() == "openai":
        return model.with_structured_output(schema, method="function_calling")
    return model.with_structured_output(schema)
from app.schemas.cv import (
    AssistCVRequest,
    AssistCVResponse,
    BootstrapCVRequest,
    BootstrapCVResponse,
    BulletVariant,
    CVContent,
    CVEducation,
    CVExperience,
    CVProject,
    EnhanceBulletRequest,
    EnhanceBulletResponse,
    GenerateTailoredCVRequest,
    GenerateTailoredCVResponse,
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

        llm = _structured_llm(settings, _BulletLLMOutput)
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

        llm = _structured_llm(settings, _TailorLLMOutput)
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

        llm = _structured_llm(settings, CVContent)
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


# ---------------------------------------------------------------------------
# 4. LangGraph Workflow: Conversational AI CV Creator / Editor ("Tell AI")
# ---------------------------------------------------------------------------


class _AssistCVLLMOutput(BaseModel):
    cv: CVContent
    suggested_title: str = Field(description="Short crisp title for this CV, e.g. 'Senior Backend Engineer CV'")
    changes_summary: list[str] = Field(
        min_length=1,
        max_length=5,
        description="Bullet summary of what was created or improved.",
    )


class AssistCVState(TypedDict):
    instruction: str
    current_cv: CVContent | None
    profile_context: str
    section: str
    mode: str
    output: _AssistCVLLMOutput | None
    provider: str


def _classify_assist_mode(state: AssistCVState) -> dict:
    has_existing = state["current_cv"] is not None and bool(
        state["current_cv"].experience
        or state["current_cv"].summary.strip()
        or state["current_cv"].skills
    )
    return {"mode": "edit" if has_existing else "create"}


def _ensure_cv_ids(cv: CVContent) -> CVContent:
    for i, exp in enumerate(cv.experience, start=1):
        if not exp.id:
            exp.id = f"exp-{i}"
    for i, proj in enumerate(cv.projects, start=1):
        if not proj.id:
            proj.id = f"proj-{i}"
    for i, edu in enumerate(cv.education, start=1):
        if not edu.id:
            edu.id = f"edu-{i}"
    return cv


def _merge_section_only(original: CVContent | None, updated: CVContent, section: str) -> CVContent:
    """When editing a single CV section, keep all other sections strictly preserved."""
    if original is None or not section:
        return _ensure_cv_ids(updated)
    merged = original.model_copy(deep=True)
    sec = section.strip().lower()
    if sec == "summary":
        if updated.full_name:
            merged.full_name = updated.full_name
        if updated.title:
            merged.title = updated.title
        if updated.location:
            merged.location = updated.location
        if updated.summary:
            merged.summary = updated.summary
    elif sec == "skills":
        merged.skills = updated.skills
    elif sec == "experience":
        merged.experience = updated.experience
    elif sec == "projects":
        merged.projects = updated.projects
    elif sec == "education":
        merged.education = updated.education
    else:
        return _ensure_cv_ids(updated)
    return _ensure_cv_ids(merged)


def _make_assist_graph(settings: Settings):
    async def synthesize_node(state: AssistCVState) -> dict:
        provider = settings.resolved_provider()
        if provider == "mock":
            return {"output": _mock_assist_cv(state), "provider": "mock"}

        llm = _structured_llm(settings, _AssistCVLLMOutput)
        section_rule = ""
        if state["section"]:
            section_rule = (
                f"\n6. TARGET SECTION ONLY: Focus strictly on updating the '{state['section']}' section "
                "based on the user's request (which may be dictated by voice). Leave all other sections intact."
            )
        sys_prompt = (
            "You are an elite technical resume writer and staff engineer career coach. "
            "Given the user's natural-language or voice-dictated instructions, optional DevHub profile/projects context, "
            "and optional existing CV JSON, output an ATS-ready structured CVContent JSON.\n"
            "Rules:\n"
            "1. Never invent fake employers, fake degrees, or fabricated metrics. If metrics are missing, "
            "write crisp, strong action-oriented engineering bullets.\n"
            "2. When editing an existing CV, preserve all existing truthful sections unless the user asked to modify/remove them.\n"
            "3. Deduplicate skills and put the strongest core technologies first.\n"
            "4. Keep the executive summary 2–3 tight sentences focused on impact, stack, and domain.\n"
            "5. Ensure every experience, project, and education item has a stable string id."
            + section_rule
        )
        parts = [f"Mode: {state['mode']}"]
        if state["section"]:
            parts.append(f"Target Section: {state['section']}")
        if state["profile_context"]:
            parts.append(f"DevHub Profile & Shipped Projects Context:\n{state['profile_context']}")
        if state["current_cv"] is not None:
            parts.append(f"Current CV JSON:\n{state['current_cv'].model_dump_json(indent=2)}")
        parts.append(f"User Instruction:\n{state['instruction']}")

        try:
            out: _AssistCVLLMOutput = await llm.ainvoke(
                [SystemMessage(content=sys_prompt), HumanMessage(content="\n\n".join(parts))]
            )
            out.cv = _merge_section_only(state["current_cv"], out.cv, state["section"])
            return {"output": out, "provider": provider}
        except Exception as exc:
            logger.warning("cv_assist_llm_failed: %s", exc)
            if settings.ai_fallback_to_mock:
                return {"output": _mock_assist_cv(state), "provider": "mock"}
            raise

    g = StateGraph(AssistCVState)
    g.add_node("classify", _classify_assist_mode)
    g.add_node("synthesize", synthesize_node)
    g.add_edge(START, "classify")
    g.add_edge("classify", "synthesize")
    g.add_edge("synthesize", END)
    return g.compile()


def _mock_assist_cv(state: AssistCVState) -> _AssistCVLLMOutput:
    combined = f"{state['instruction']}\n{state['profile_context']}"
    detected_skills = [
        kw
        for kw in KNOWN_TECH_KEYWORDS
        if re.search(rf"\b{re.escape(kw.lower())}\b", combined.lower())
    ]

    if state["current_cv"] is not None:
        base = state["current_cv"].model_copy(deep=True)
    else:
        boot = _mock_bootstrap_cv(combined)["cv"]
        base = boot

    # Merge detected skills without duplicates
    seen = {s.lower() for s in base.skills}
    for sk in detected_skills:
        if sk.lower() not in seen:
            base.skills.append(sk)
            seen.add(sk.lower())

    changes: list[str] = []
    sec = state.get("section", "").strip().lower()
    inst = state["instruction"].strip()

    if state["mode"] == "create":
        if not base.summary:
            top = ", ".join(base.skills[:5]) or "full-stack systems"
            base.summary = (
                f"Product-minded engineer specializing in {top}, delivering reliable architecture, "
                "clean APIs, and measurable customer impact."
            )
        changes.append("Generated structured CV from your natural-language description and DevHub context.")
        if detected_skills:
            changes.append(f"Extracted {len(detected_skills)} core skills ({', '.join(detected_skills[:4])}).")
    elif sec == "summary":
        top = ", ".join(base.skills[:5]) or "modern web & backend systems"
        base.summary = (
            f"{base.title or 'Software Engineer'} specializing in {top}. "
            f"{inst.rstrip('.')}. Focused on shipping reliable, high-impact systems from architecture to production."
        )
        changes.append("Rewrote your executive summary using your prompt and current stack.")
    elif sec == "skills":
        # Also pull keywords from existing experience/projects
        exp_blob = " ".join(
            [base.title, base.summary]
            + [" ".join([e.role, e.company, *e.highlights]) for e in base.experience]
            + [" ".join([p.name, p.description, *p.tech]) for p in base.projects]
        ).lower()
        for kw in KNOWN_TECH_KEYWORDS:
            if re.search(rf"\b{re.escape(kw.lower())}\b", exp_blob) and kw.lower() not in seen:
                base.skills.append(kw)
                seen.add(kw.lower())
        changes.append(f"Updated skills list ({len(base.skills)} total technologies) from your prompt and experience.")
    elif sec == "experience":
        company_match = re.search(r"\bat\s+([A-Z][A-Za-z0-9 &._-]{1,40})", inst)
        role_match = re.search(r"\b((?:Senior|Staff|Lead|Founding|Principal|Junior)?\s*(?:Software|Backend|Frontend|Full[- ]?Stack|AI|Platform|Growth|Product)?\s*(?:Engineer|Developer|Architect|Lead|Manager))\b", inst, re.IGNORECASE)
        years_match = re.search(r"\b(20\d{2})\s*(?:[-–to]+)\s*(20\d{2}|present|now)\b", inst, re.IGNORECASE)
        if any(w in inst.lower() for w in ("add", "worked", "at ", "role", "joined", "led")):
            new_exp = CVExperience(
                id=f"exp-{len(base.experience) + 1}",
                company=company_match.group(1).strip(" .,") if company_match else "Engineering Team",
                role=role_match.group(1).strip() if role_match else (base.title or "Software Engineer"),
                location=base.location or "Remote",
                start_date=years_match.group(1) if years_match else "2023",
                end_date=years_match.group(2).title() if years_match else "Present",
                highlights=[inst.rstrip(".") + "."],
            )
            base.experience = [new_exp, *base.experience]
            changes.append(f"Added experience entry for {new_exp.role} at {new_exp.company}.")
        elif base.experience:
            for exp in base.experience[:2]:
                if exp.highlights:
                    exp.highlights[0] = (
                        f"{exp.highlights[0].rstrip('.')} — delivered with measurable reliability and production impact."
                    )
            changes.append("Strengthened experience bullets with clearer ownership and impact phrasing.")
    elif sec == "projects":
        name_match = re.search(r"(?:called|named|project|built)\s+([A-Z][A-Za-z0-9._-]{1,36})", inst)
        proj_name = name_match.group(1).strip(" .,") if name_match else "Featured Engineering Project"
        new_proj = CVProject(
            id=f"proj-{len(base.projects) + 1}",
            name=proj_name,
            url=base.github,
            tech=(detected_skills or base.skills)[:5],
            description=inst.rstrip(".") + ".",
        )
        base.projects = [new_proj, *base.projects]
        changes.append(f"Added project '{proj_name}' with {len(new_proj.tech)} tech tags.")
    elif sec == "education":
        period_match = re.search(r"\b(19\d{2}|20\d{2})\s*[-–to]+\s*(20\d{2}|present)\b", inst, re.IGNORECASE)
        school_match = re.search(r"(?:at|from)\s+([A-Z][A-Za-z0-9 .&-]{2,50})", inst)
        degree_match = re.search(r"\b((?:B\.?S\.?|M\.?S\.?|B\.?A\.?|Ph\.?D\.?|Bachelor|Master)[^,.;\n]{0,45})", inst, re.IGNORECASE)
        new_edu = CVEducation(
            id=f"edu-{len(base.education) + 1}",
            school=school_match.group(1).strip(" .,") if school_match else inst[:60],
            degree=degree_match.group(1).strip(" .,") if degree_match else "Computer Science / Engineering",
            period=f"{period_match.group(1)} – {period_match.group(2).title()}" if period_match else "",
        )
        base.education = [new_edu, *base.education]
        changes.append(f"Updated education section with {new_edu.school}.")
    else:
        if not base.summary or "summary" in inst.lower():
            top = ", ".join(base.skills[:5]) or "modern web & backend systems"
            base.summary = (
                f"{base.title or 'Software Engineer'} with deep hands-on expertise in {top}. "
                f"Focused on {inst[:140].rstrip('.')}."
            )
            changes.append("Refined executive summary to reflect your instruction.")
        if detected_skills:
            changes.append(f"Synced relevant skills ({', '.join(detected_skills[:4])}).")
        if base.experience and ("quantif" in inst.lower() or "bullet" in inst.lower() or "polish" in inst.lower()):
            exp0 = base.experience[0]
            if exp0.highlights:
                exp0.highlights[0] = (
                    f"{exp0.highlights[0].rstrip('.')} — engineered for high reliability and measurable production throughput."
                )
                changes.append(f"Strengthened impact phrasing on {exp0.company or 'top experience'}.")
        if not changes:
            changes.append("Updated CV structure and phrasing based on your AI instruction.")

    base = _merge_section_only(state["current_cv"], base, sec)
    suggested_title = f"{base.title or 'Software Engineer'} CV"
    return _AssistCVLLMOutput(
        cv=base,
        suggested_title=suggested_title[:100],
        changes_summary=changes,
    )


async def run_assist_cv(req: AssistCVRequest, settings: Settings) -> AssistCVResponse:
    graph = _make_assist_graph(settings)
    result = await graph.ainvoke(
        {
            "instruction": req.instruction,
            "current_cv": req.current_cv,
            "profile_context": req.profile_context,
            "section": req.section.strip().lower(),
            "mode": "create",
            "output": None,
            "provider": settings.resolved_provider(),
        }
    )
    out: _AssistCVLLMOutput = result["output"]
    return AssistCVResponse(
        cv=out.cv,
        suggested_title=out.suggested_title,
        changes_summary=out.changes_summary,
        provider=result["provider"],
    )


# ---------------------------------------------------------------------------
# 5. LangGraph Workflow: Full Personalized Per-Job CV Synthesizer
# ---------------------------------------------------------------------------


class _GeneratedTailoredLLMOutput(BaseModel):
    cv: CVContent
    suggested_title: str = Field(description="Short title like 'Senior Go Engineer @ Stripe'")
    target_company: str = Field(description="Detected or provided company name")
    target_role: str = Field(description="Detected or provided role title")
    match_score: int = Field(ge=0, le=100, description="Honest ATS match score after tailoring")
    matched_skills: list[str]
    missing_skills: list[str]
    key_changes: list[str] = Field(min_length=2, max_length=6)
    advice: list[str] = Field(min_length=1, max_length=4)
    cover_pitch: str = Field(description="Crisp 2-3 sentence tailored opener for the application or recruiter DM")


class GenerateTailoredState(TypedDict):
    master_cv: CVContent
    job_description: str
    target_company: str
    target_role: str
    instructions: str
    jd_keywords: list[str]
    cv_keywords: list[str]
    output: _GeneratedTailoredLLMOutput | None
    provider: str


def _extract_job_signals_node(state: GenerateTailoredState) -> dict:
    jd_lower = state["job_description"].lower()
    jd_kw = [kw for kw in KNOWN_TECH_KEYWORDS if re.search(rf"\b{re.escape(kw.lower())}\b", jd_lower)]
    cv_blob = " ".join(
        [
            state["master_cv"].title,
            state["master_cv"].summary,
            " ".join(state["master_cv"].skills),
            " ".join(
                " ".join([e.role, e.company, *e.highlights]) for e in state["master_cv"].experience
            ),
            " ".join(
                " ".join([p.name, p.description, *p.tech]) for p in state["master_cv"].projects
            ),
        ]
    ).lower()
    cv_kw = [kw for kw in KNOWN_TECH_KEYWORDS if re.search(rf"\b{re.escape(kw.lower())}\b", cv_blob)]
    return {"jd_keywords": jd_kw, "cv_keywords": cv_kw}


def _make_generate_tailored_graph(settings: Settings):
    async def synthesize_tailored_node(state: GenerateTailoredState) -> dict:
        provider = settings.resolved_provider()
        if provider == "mock":
            return {"output": _mock_generate_tailored(state), "provider": "mock"}

        llm = _structured_llm(settings, _GeneratedTailoredLLMOutput)
        sys_prompt = (
            "You are a principal software engineer and technical recruiter creating a personalized, "
            "ATS-optimized CV for a specific job posting from the candidate's Master CV.\n"
            "Strict truthfulness & quality rules:\n"
            "1. NEVER fabricate employers, job titles, degrees, dates, or fake metrics.\n"
            "2. Rewrite the candidate's headline/title and executive summary specifically for this role & company.\n"
            "3. Reorder the candidate's skills so skills matching the job description appear first (keep only truthful skills from their Master CV).\n"
            "4. Rewrite and reorder existing experience bullets using the XYZ impact formula to spotlight the exact responsibilities, technologies, and outcomes this job cares about.\n"
            "5. Reorder projects so the most job-relevant projects appear first.\n"
            "6. Extract the exact target_company and target_role from the JD if not explicitly given.\n"
            "7. Provide an honest match_score (0-100), matched_skills, missing_skills, key_changes (what you tailored), concise advice, and a sharp 2-3 sentence cover_pitch."
        )
        user_prompt = (
            f"Target Company (hint): {state['target_company'] or 'Extract from JD'}\n"
            f"Target Role (hint): {state['target_role'] or 'Extract from JD'}\n"
            f"Extra Candidate Steering Instructions: {state['instructions'] or 'None'}\n"
            f"Detected JD Keywords: {state['jd_keywords']}\n"
            f"Detected Master CV Keywords: {state['cv_keywords']}\n\n"
            f"Job Description:\n{state['job_description']}\n\n"
            f"Master CV JSON:\n{state['master_cv'].model_dump_json(indent=2)}"
        )
        try:
            out: _GeneratedTailoredLLMOutput = await llm.ainvoke(
                [SystemMessage(content=sys_prompt), HumanMessage(content=user_prompt)]
            )
            out.cv = _ensure_cv_ids(out.cv)
            return {"output": out, "provider": provider}
        except Exception as exc:
            logger.warning("cv_generate_tailored_llm_failed: %s", exc)
            if settings.ai_fallback_to_mock:
                return {"output": _mock_generate_tailored(state), "provider": "mock"}
            raise

    g = StateGraph(GenerateTailoredState)
    g.add_node("extract_signals", _extract_job_signals_node)
    g.add_node("synthesize", synthesize_tailored_node)
    g.add_edge(START, "extract_signals")
    g.add_edge("extract_signals", "synthesize")
    g.add_edge("synthesize", END)
    return g.compile()


def _mock_generate_tailored(state: GenerateTailoredState) -> _GeneratedTailoredLLMOutput:
    jd_kw = state["jd_keywords"] or ["System Design", "APIs", "Testing"]
    cv_set = {k.lower() for k in state["cv_keywords"]}
    matched = [k for k in jd_kw if k.lower() in cv_set]
    missing = [k for k in jd_kw if k.lower() not in cv_set]

    ratio = len(matched) / max(len(jd_kw), 1)
    score = max(48, min(96, int(52 + ratio * 44)))

    role = state["target_role"].strip() or state["master_cv"].title or "Software Engineer"
    company = state["target_company"].strip() or "Target Company"

    tailored = state["master_cv"].model_copy(deep=True)
    tailored.title = role

    # Prioritize matched skills first
    matched_lower = {m.lower() for m in matched}
    prioritized_skills = [s for s in tailored.skills if s.lower() in matched_lower]
    other_skills = [s for s in tailored.skills if s.lower() not in matched_lower]
    tailored.skills = prioritized_skills + other_skills

    focus_stack = ", ".join((matched or tailored.skills)[:4]) or "production software systems"
    tailored.summary = (
        f"{role} targeting {company}, bringing hands-on depth across {focus_stack}. "
        "Proven track record owning end-to-end architecture, shipping high-reliability systems, "
        "and partnering tightly with product and engineering teams."
    )

    if tailored.experience and tailored.experience[0].highlights:
        lead_kw = matched[0] if matched else jd_kw[0]
        tailored.experience[0].highlights[0] = (
            f"{tailored.experience[0].highlights[0].rstrip('.')} — directly aligned with {company}'s {lead_kw} priorities."
        )

    tailored = _ensure_cv_ids(tailored)
    suggested_title = f"{role} @ {company}" if company and company != "Target Company" else f"{role} (Tailored)"

    key_changes = [
        f"Aligned CV headline and executive summary to {role} at {company}.",
        f"Reordered skills to put {len(prioritized_skills)} JD-matched technologies at the top.",
        "Tailored top experience highlight to emphasize role-relevant architecture and impact.",
    ]
    if state["instructions"].strip():
        key_changes.append("Incorporated your custom focus instructions.")

    advice = [
        f"Prepare concrete metrics around {', '.join(matched[:3])} for technical screens."
        if matched
        else "Highlight specific production metrics in your top two experience bullets.",
        f"Be ready to address adjacent experience for {', '.join(missing[:3])} if asked."
        if missing
        else "Strong keyword coverage across the entire job description.",
    ]

    cover_pitch = (
        f"Hi {company} team — I'm excited to apply for the {role} position. "
        f"My background shipping production systems with {focus_stack} maps closely to your roadmap, "
        "and I'd love to share how I've driven measurable engineering velocity and reliability."
    )

    return _GeneratedTailoredLLMOutput(
        cv=tailored,
        suggested_title=suggested_title[:115],
        target_company=company,
        target_role=role,
        match_score=score,
        matched_skills=matched,
        missing_skills=missing,
        key_changes=key_changes,
        advice=advice,
        cover_pitch=cover_pitch,
    )


async def run_generate_tailored_cv(
    req: GenerateTailoredCVRequest, settings: Settings
) -> GenerateTailoredCVResponse:
    graph = _make_generate_tailored_graph(settings)
    result = await graph.ainvoke(
        {
            "master_cv": req.master_cv,
            "job_description": req.job_description,
            "target_company": req.target_company,
            "target_role": req.target_role,
            "instructions": req.instructions,
            "jd_keywords": [],
            "cv_keywords": [],
            "output": None,
            "provider": settings.resolved_provider(),
        }
    )
    out: _GeneratedTailoredLLMOutput = result["output"]
    return GenerateTailoredCVResponse(
        cv=out.cv,
        suggested_title=out.suggested_title,
        target_company=out.target_company,
        target_role=out.target_role,
        match_score=out.match_score,
        matched_skills=out.matched_skills,
        missing_skills=out.missing_skills,
        key_changes=out.key_changes,
        advice=out.advice,
        cover_pitch=out.cover_pitch,
        provider=result["provider"],
    )
