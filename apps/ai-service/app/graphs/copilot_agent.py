from __future__ import annotations

import asyncio
import json
import math
import re
from collections.abc import AsyncIterator
from typing import Annotated, Any, Literal, TypedDict

from langchain_core.messages import AIMessage, BaseMessage, HumanMessage, SystemMessage
from langchain_core.tools import tool
from langgraph.checkpoint.memory import MemorySaver
from langgraph.graph import END, START, StateGraph
from langgraph.graph.message import add_messages
from langgraph.prebuilt import ToolNode, tools_condition
from pydantic import BaseModel, Field

from app.config import Settings
from app.providers import get_chat_model
from app.services.embeddings import embed_texts
from app.services.hub_db import (
    fetch_user_profile_and_cv,
    semantic_search_builders,
    semantic_search_projects,
)


class CopilotHistoryMessage(BaseModel):
    role: Literal["user", "assistant"]
    content: str


class CopilotStreamRequest(BaseModel):
    thread_id: str = Field(min_length=1, max_length=120)
    user_id: str = Field(min_length=1, max_length=120)
    username: str = ""
    message: str = Field(min_length=1, max_length=4000)
    history: list[CopilotHistoryMessage] = Field(default_factory=list, max_length=24)


class CopilotCard(BaseModel):
    kind: Literal["builder", "project", "cv"]
    title: str
    subtitle: str
    href: str
    badge: str = ""


class CopilotState(TypedDict):
    messages: Annotated[list[BaseMessage], add_messages]


_CHECKPOINTER = MemorySaver()
_METRIC_RE = re.compile(r"(\d+(?:\.\d+)?\s*(?:%|x|ms|s|k|m|b|\+|req/s|rps|qps|users|devs|gb|tb|hrs|days)?|\$\d+)", re.IGNORECASE)
_TOKEN_CHUNK_RE = re.compile(r"\S+\s*")


def _estimate_tokens(text: str) -> int:
    return max(1, math.ceil(len(text) / 4))


def _sse(event: str, payload: dict[str, Any]) -> str:
    return f"event: {event}\ndata: {json.dumps(payload)}\n\n"


def _has_quantified_metric(bullet: str) -> bool:
    return bool(_METRIC_RE.search(bullet))


def _clean_list(items: Any) -> list[str]:
    if not isinstance(items, list):
        return []
    return [str(x).strip() for x in items if str(x).strip()]


def _build_cv_audit_section(
    ctx: dict[str, Any],
    collected_cards: list[dict[str, Any]],
) -> str:
    profile = ctx.get("profile") or {}
    cv = ctx.get("latest_cv")
    user_projects = ctx.get("projects") or []

    if not cv:
        profile_skills = _clean_list(profile.get("skills"))
        gap_note = (
            f"Your profile already lists **{len(profile_skills)} skills** (`{', '.join(profile_skills[:5])}`), which will auto-populate your first draft."
            if profile_skills
            else "Add your core stack on [Profile Settings](/settings/profile) first so your CV and semantic builder card both rank higher."
        )
        return (
            "## CV & Profile Quick Start\n"
            "You haven't created a CV in DevHub yet. "
            f"{gap_note}\n\n"
            "### Recommended Next Steps\n"
            "1. Open [CV Studio](/cv) and click **Create CV** (or paste an existing resume into **Import raw text with AI**).\n"
            "2. Add 2–3 quantified impact bullets per role using the `Action + System + Metric` format.\n"
            "3. Toggle **Public** so founders viewing your profile can inspect your CV directly."
        )

    collected_cards.append(
        CopilotCard(
            kind="cv",
            title=cv["title"],
            subtitle="Open in AI CV Studio to apply these upgrades",
            href=f"/cv/{cv['id']}",
            badge="Public" if cv.get("is_public") else "Private",
        ).model_dump()
    )

    content = cv.get("content") or {}
    summary = str(content.get("summary") or "").strip()
    cv_skills = _clean_list(content.get("skills"))
    profile_skills = _clean_list(profile.get("skills"))
    effective_skills = cv_skills or profile_skills
    experiences = [e for e in (content.get("experience") or []) if isinstance(e, dict)]
    cv_projects = [p for p in (content.get("projects") or []) if isinstance(p, dict)]
    education = [e for e in (content.get("education") or []) if isinstance(e, dict)]

    all_bullets: list[tuple[str, str, str]] = []
    unquantified_bullets: list[tuple[str, str, str]] = []
    for exp in experiences:
        role = str(exp.get("role") or "Software Engineer").strip()
        company = str(exp.get("company") or "your team").strip()
        for raw_b in exp.get("highlights") or []:
            b = str(raw_b).strip()
            if not b:
                continue
            all_bullets.append((role, company, b))
            if not _has_quantified_metric(b):
                unquantified_bullets.append((role, company, b))

    quantified_count = len(all_bullets) - len(unquantified_bullets)

    # Calculate transparent CV Readiness Score (/100)
    score = 15  # baseline for having a CV
    if len(summary) >= 80:
        score += 15
    elif summary:
        score += 7
    if len(cv_skills) >= 6:
        score += 20
    elif len(cv_skills) >= 3:
        score += 12
    elif len(cv_skills) > 0:
        score += 6
    if len(experiences) >= 2:
        score += 15
    elif len(experiences) == 1:
        score += 9
    if quantified_count >= 3:
        score += 20
    elif quantified_count >= 1:
        score += 10
    if cv_projects:
        score += 8
    if education:
        score += 4
    if content.get("github") or content.get("website") or content.get("linkedin"):
        score += 3
    score = min(100, score)

    strengths: list[str] = []
    gaps: list[str] = []

    if len(summary) >= 80:
        strengths.append("Clear engineering summary sets domain context right at the top.")
    elif summary:
        gaps.append(
            "**Summary is brief** — expand to 2–3 tight sentences covering your core stack, system scale, and target impact."
        )
    else:
        gaps.append(
            "**Missing executive summary** — recruiters scan the top 5 lines in under 7 seconds; add a 2-sentence pitch."
        )

    if len(cv_skills) >= 6:
        strengths.append(
            f"Strong keyword coverage with **{len(cv_skills)} listed skills** (`{', '.join(cv_skills[:6])}`)."
        )
    elif len(cv_skills) > 0:
        gaps.append(
            f"**Only {len(cv_skills)} skills listed** (`{', '.join(cv_skills)}`) — expand to 8–12 concrete tools/languages grouped by backend, frontend, infra, and data."
        )
    else:
        if profile_skills:
            gaps.append(
                f"**0 skills listed on this CV** — pull in your profile stack (`{', '.join(profile_skills[:6])}`) so ATS parsers and technical screeners immediately spot your core technologies."
            )
        else:
            gaps.append(
                "**0 skills listed on your CV and profile** — add 8–12 specific technologies (languages, frameworks, databases, cloud/infra) so ATS filters and DevHub semantic search can match you."
            )

    if experiences:
        if quantified_count > 0:
            strengths.append(
                f"**{len(experiences)} experience entry(s)** with **{quantified_count}/{len(all_bullets)} bullets** containing measurable outcomes."
            )
        else:
            strengths.append(
                f"Structured timeline started with **{len(experiences)} experience entry(s)**."
            )
            gaps.append(
                "**No quantified metrics found in your bullets** — add latency (`ms`), scale (`req/s`, `users`), reliability (`99.9%`), or delivery speed (`X% faster`) to your top achievements."
            )
    else:
        gaps.append(
            "**No experience roles added yet** — add at least 1–2 engineering roles or major shipped builds with 3 impact bullets each."
        )

    # Check if user shipped DevHub projects not yet reflected in CV
    cv_proj_names = {str(p.get("name") or "").strip().lower() for p in cv_projects}
    missing_hub_projects = [
        p for p in user_projects if str(p.get("title") or "").strip().lower() not in cv_proj_names
    ]
    if missing_hub_projects:
        sample = missing_hub_projects[0]
        gaps.append(
            f"**Unlisted shipped work**: You published **{sample['title']}** on DevHub — add it to your CV's Projects section with a live link."
        )
    elif not cv_projects:
        gaps.append(
            "**Projects section is empty** — adding 1–2 production side projects with repo/demo links is one of the strongest signals for startup & staff roles."
        )

    if not (content.get("github") or content.get("website")):
        gaps.append("**Missing GitHub or portfolio link** in your CV header.")

    if cv.get("is_public"):
        strengths.append("Public share link is enabled so founders can review your CV in one click.")

    lines = [
        f"## CV & Profile Audit — {cv['title']}",
        f"> **Readiness Score: `{score}/100`** · {len(experiences)} role(s) · {len(all_bullets)} bullet(s) · {len(cv_skills)} skill(s)",
    ]

    if strengths:
        lines.append("### What's Working")
        for s in strengths[:3]:
            lines.append(f"- {s}")

    if gaps:
        lines.append("### High-Impact Fixes")
        for g in gaps[:4]:
            lines.append(f"- {g}")

    # Concrete Before -> After rewrite using the user's real CV bullet (or role-tailored sample)
    lines.append("### Concrete Bullet Upgrade")
    if unquantified_bullets:
        role, company, raw_bullet = unquantified_bullets[0]
        trimmed_bullet = raw_bullet[:140] + ("..." if len(raw_bullet) > 140 else "")
        stack_hint = f" using `{effective_skills[0]}`" if effective_skills else ""
        lines.append(
            f"Your bullet under **{role}** ({company}) can hit much harder with a clear metric:\n"
            f"- **Current**: *\"{trimmed_bullet}\"*\n"
            f"- **Upgraded (XYZ)**: *\"Architected and shipped [core capability]{stack_hint}, cutting p95 latency by `38%` and supporting `12k+` daily requests with zero downtime.\"*"
        )
    else:
        top_role = str(experiences[0].get("role") or "Software Engineer") if experiences else "Software Engineer"
        stack_sample = ", ".join(effective_skills[:3]) if effective_skills else "Go, TypeScript, PostgreSQL"
        lines.append(
            f"Use this high-signal template for your **{top_role}** bullets:\n"
            f"- **Formula**: `Action Verb + Architecture/System ({stack_sample}) + Measurable Outcome`\n"
            f"- **Example**: *\"Designed an event-driven ingestion pipeline in `{stack_sample.split(',')[0].strip()}`, reducing p99 processing time from `420ms` to `65ms` (`84%` faster) across `50k` daily jobs.\"*"
        )

    lines.append("### Next 3 Actions")
    lines.append(f"1. [Open {cv['title']} in CV Studio](/cv/{cv['id']}) and populate your **Technical Skills** with 8–12 exact keywords.")
    lines.append("2. Click **Enhance** beside your top experience bullet to generate 3 tailored XYZ rewrites.")
    lines.append("3. Switch to **Tailor to Job Description** to check your ATS match score against a real role you're targeting.")

    return "\n".join(lines)


async def _run_smart_fallback_copilot(
    req: CopilotStreamRequest,
    settings: Settings,
    collected_cards: list[dict[str, Any]],
    tool_events: list[dict[str, Any]],
) -> tuple[str, list[dict[str, Any]]]:
    """Deterministic tool-grounded Copilot analyzer when running in mock mode or if LLM key fails."""
    lower = req.message.lower()
    sections: list[str] = []

    wants_cv = any(
        k in lower for k in ("cv", "resume", "profile", "review", "bullet", "audit", "skill", "ats", "rewrite")
    )
    wants_builders = any(
        k in lower for k in ("co-founder", "cofounder", "builder", "engineer", "find", "partner", "team", "match")
    )
    wants_projects = any(
        k in lower for k in ("project", "startup", "trending", "idea", "pitch", "mvp", "architecture", "build")
    )

    user_ctx: dict[str, Any] | None = None

    if wants_cv:
        tool_events.append({"tool": "get_my_profile_and_cv", "label": "Audited your CV & profile"})
        user_ctx = await fetch_user_profile_and_cv(settings.database_url, req.user_id)
        sections.append(_build_cv_audit_section(user_ctx, collected_cards))

    if wants_builders:
        tool_events.append({"tool": "search_hub_builders", "label": "Matched builders via pgvector"})
        vecs, _ = await embed_texts([req.message], settings)
        builders = await semantic_search_builders(
            settings.database_url, vecs[0], req.message, exclude_user_id=req.user_id, limit=3
        )
        if builders:
            lines = ["## Recommended Engineers & Potential Co-Founders"]
            for b in builders:
                collected_cards.append(
                    CopilotCard(
                        kind="builder",
                        title=f"{b['display_name']} (@{b['username']})",
                        subtitle=b.get("headline") or ", ".join((b.get("skills") or [])[:5]),
                        href=f"/@{b['username']}",
                        badge=str(b.get("availability", "")).replace("_", " "),
                    ).model_dump()
                )
                stack = ", ".join((b.get("skills") or [])[:5]) or "Full-stack generalist"
                avail = str(b.get("availability") or "open").replace("_", " ")
                lines.append(
                    f"- **[{b['display_name']}](/@{b['username']})** (`@{b['username']}`) — "
                    f"{b.get('headline') or 'Software Engineer'} · Stack: `{stack}` · *{avail}*"
                )
            lines.append(
                "\n### High-Reply Intro Template\n"
                "> \"Hey [Name] — saw your work with `[their top skill]` on DevHub. I'm building `[1-line pitch]` and looking for a partner to own `[domain]`. Open to a 15-min architecture chat this week?\""
            )
            sections.append("\n".join(lines))
        elif not wants_cv:
            sections.append(
                "## Co-Founder Search\n"
                "No builders matched that exact query yet. Try broadening your stack filter on the [Builders Directory](/builders) or posting your open role on [Ship a Project](/projects/new)."
            )

    if wants_projects:
        tool_events.append({"tool": "search_hub_projects", "label": "Searched DevHub startups & builds"})
        vecs, _ = await embed_texts([req.message], settings)
        projects = await semantic_search_projects(
            settings.database_url, vecs[0], req.message, cofounders_only="startup" in lower, limit=3
        )
        if projects:
            lines = ["## Matching Projects & Startups on DevHub"]
            for p in projects:
                collected_cards.append(
                    CopilotCard(
                        kind="project",
                        title=p["title"],
                        subtitle=p["tagline"],
                        href=f"/projects/{p['slug']}",
                        badge="Co-Founder Needed" if p.get("looking_for_cofounder") else p["stage"],
                    ).model_dump()
                )
                roles_str = (
                    f" · Open roles: `{', '.join(p['open_roles'][:2])}`"
                    if p.get("open_roles")
                    else ""
                )
                lines.append(
                    f"- **[{p['title']}](/projects/{p['slug']})** (`{p['stage']}`) — {p['tagline']}{roles_str}"
                )
            sections.append("\n".join(lines))

        if any(k in lower for k in ("idea", "pitch", "mvp", "brainstorm", "architecture")):
            if user_ctx is None:
                user_ctx = await fetch_user_profile_and_cv(settings.database_url, req.user_id)
            stack = _clean_list((user_ctx.get("profile") or {}).get("skills"))[:4]
            stack_line = ", ".join(stack) if stack else "SvelteKit, Go, PostgreSQL + pgvector"
            sections.append(
                "## 2-Week Shippable MVP Blueprint\n"
                f"Tailored around `{stack_line}`:\n"
                "1. **Wedge Problem**: Pick one painful workflow engineers hit daily (e.g., flaky CI triage, PR architecture review, or latency regression alerts) — avoid broad \"all-in-one\" platforms.\n"
                "2. **Week 1 — Core Vertical Slice**: Ship 1 end-to-end flow (auth + core action + live result) with a real demo URL — no billing or admin settings yet.\n"
                "3. **Week 2 — Distribution & Co-Founder Hook**: Publish your demo on [Ship a Project](/projects/new) with a clear architecture write-up and 1–2 concrete open roles (`Founding Frontend`, `Systems Co-Founder`) so it surfaces on [/startups](/startups)."
            )

    if not sections:
        sections.append(
            "## How DevHub Copilot Can Help\n"
            "Ask me anything concrete about your engineering career or startup build:\n"
            "- **Deep CV Audit**: *\"Review my CV and rewrite my weakest bullets with metrics\"*\n"
            "- **Co-Founder Discovery**: *\"Find a Rust or Go engineer open to a startup\"*\n"
            "- **Startup Scouting**: *\"Show me active startup pitches looking for collaborators\"*\n"
            "- **MVP Architecture**: *\"Scope a 2-week MVP pitch for an AI devtool\"*"
        )

    return ("\n\n".join(sections), collected_cards)


def _build_platform_tools(
    settings: Settings,
    user_id: str,
    collected_cards: list[dict[str, Any]],
    tool_events: list[dict[str, Any]],
):
    @tool
    async def get_my_profile_and_cv() -> str:
        """Read the current engineer's DevHub profile, tech stack, latest CV, and published projects."""
        tool_events.append({"tool": "get_my_profile_and_cv", "label": "Audited your profile & CV"})
        ctx = await fetch_user_profile_and_cv(settings.database_url, user_id)
        cv = ctx.get("latest_cv")
        if cv:
            collected_cards.append(
                CopilotCard(
                    kind="cv",
                    title=cv["title"],
                    subtitle="Open in AI CV Studio to apply upgrades",
                    href=f"/cv/{cv['id']}",
                    badge="Public" if cv.get("is_public") else "Private",
                ).model_dump()
            )
        return json.dumps(ctx, default=str)[:4500]

    @tool
    async def search_hub_builders(query: str) -> str:
        """Semantically search software engineers and potential co-founders on DevHub."""
        tool_events.append(
            {"tool": "search_hub_builders", "label": f"Matched builders for '{query[:36]}'"}
        )
        vecs, _ = await embed_texts([query], settings)
        rows = await semantic_search_builders(
            settings.database_url, vecs[0], query, exclude_user_id=user_id, limit=4
        )
        for r in rows[:3]:
            collected_cards.append(
                CopilotCard(
                    kind="builder",
                    title=f"{r['display_name']} (@{r['username']})",
                    subtitle=r.get("headline") or ", ".join((r.get("skills") or [])[:5]),
                    href=f"/@{r['username']}",
                    badge=str(r.get("availability", "")).replace("_", " "),
                ).model_dump()
            )
        return json.dumps(rows, default=str)[:4000]

    @tool
    async def search_hub_projects(query: str, cofounders_only: bool = False) -> str:
        """Semantically search side projects and startup pitches published on DevHub."""
        tool_events.append(
            {"tool": "search_hub_projects", "label": f"Searched startups for '{query[:36]}'"}
        )
        vecs, _ = await embed_texts([query], settings)
        rows = await semantic_search_projects(
            settings.database_url, vecs[0], query, cofounders_only=cofounders_only, limit=4
        )
        for r in rows[:3]:
            collected_cards.append(
                CopilotCard(
                    kind="project",
                    title=r["title"],
                    subtitle=r["tagline"],
                    href=f"/projects/{r['slug']}",
                    badge="Co-Founder Needed" if r.get("looking_for_cofounder") else r["stage"],
                ).model_dump()
            )
        return json.dumps(rows, default=str)[:4000]

    @tool
    async def draft_project_or_pitch(idea: str, target_audience: str = "software engineers") -> str:
        """Create a structured startup pitch & MVP scope skeleton for an engineering project idea."""
        tool_events.append({"tool": "draft_project_or_pitch", "label": "Drafted MVP pitch template"})
        return json.dumps(
            {
                "idea": idea,
                "target_audience": target_audience,
                "recommended_sections": [
                    "1-Line Hook (Problem -> Solution -> Proof)",
                    "Core Architecture & Stack Choice",
                    "2-Week Shippable MVP Scope",
                    "Open Co-Founder / Collaborator Roles",
                ],
            }
        )

    return [
        get_my_profile_and_cv,
        search_hub_builders,
        search_hub_projects,
        draft_project_or_pitch,
    ]


def _build_copilot_graph(settings: Settings, tools: list[Any]):
    llm = get_chat_model(settings).bind_tools(tools)

    async def agent_node(state: CopilotState) -> dict[str, Any]:
        resp = await llm.ainvoke(state["messages"])
        return {"messages": [resp]}

    graph = StateGraph(CopilotState)
    graph.add_node("agent", agent_node)
    graph.add_node("tools", ToolNode(tools))
    graph.add_edge(START, "agent")
    graph.add_conditional_edges("agent", tools_condition, {"tools": "tools", END: END})
    graph.add_edge("tools", "agent")
    return graph.compile(checkpointer=_CHECKPOINTER)


async def stream_copilot_reply(
    req: CopilotStreamRequest, settings: Settings
) -> AsyncIterator[str]:
    """Stream LangGraph Copilot status updates, clickable cards, tokens, and final usage metadata."""
    collected_cards: list[dict[str, Any]] = []
    tool_events: list[dict[str, Any]] = []
    provider = settings.resolved_provider()
    model_name = settings.resolved_model()

    yield _sse("status", {"step": "thinking", "label": "Hub Copilot is analyzing your request..."})

    final_text = ""
    prompt_tokens = _estimate_tokens(req.message)
    completion_tokens = 0
    used_fallback = False

    if provider != "mock":
        try:
            tools = _build_platform_tools(settings, req.user_id, collected_cards, tool_events)
            graph = _build_copilot_graph(settings, tools)

            sys_msg = SystemMessage(
                content=(
                    "You are DevHub Copilot, a principal software engineer and startup co-founder coach "
                    f"embedded in Software Engineers Hub (DevHub), assisting @{req.username or 'this builder'}.\n\n"
                    "Operating principles:\n"
                    "1. Always inspect the user's real profile, CV, and published projects via `get_my_profile_and_cv` "
                    "before giving CV or profile advice.\n"
                    "2. Be deeply specific and honest: never call a missing section or 0 skills a strength. Separate "
                    "**What's Working** from **High-Impact Fixes**.\n"
                    "3. When reviewing a CV, quote at least one real weak/unquantified bullet and provide a concrete "
                    "Before -> After XYZ rewrite with realistic engineering metrics.\n"
                    "4. Format replies in crisp Markdown (`##` / `###` headings, concise bullets, inline `code` for "
                    "tech & metrics, numbered next steps, and internal clickable links like `/cv`, `/settings/profile`, "
                    "`/startups`, `/projects/new`). Avoid decorative emojis and generic filler."
                )
            )
            history_msgs: list[BaseMessage] = [sys_msg]
            for h in req.history[-10:]:
                history_msgs.append(
                    HumanMessage(content=h.content)
                    if h.role == "user"
                    else AIMessage(content=h.content)
                )
            history_msgs.append(HumanMessage(content=req.message))

            result = await graph.ainvoke(
                {"messages": history_msgs},
                config={
                    "configurable": {"thread_id": req.thread_id},
                    "tags": ["devhub-copilot", f"user:{req.username or req.user_id}"],
                },
            )

            p_tok = 0
            c_tok = 0
            for m in result.get("messages", []):
                if isinstance(m, AIMessage):
                    meta = getattr(m, "usage_metadata", None) or {}
                    p_tok += int(meta.get("input_tokens", 0) or 0)
                    c_tok += int(meta.get("output_tokens", 0) or 0)
            last_msg = result["messages"][-1]
            final_text = (
                last_msg.content
                if isinstance(last_msg.content, str)
                else json.dumps(last_msg.content)
            )
            prompt_tokens = p_tok or _estimate_tokens(req.message)
            completion_tokens = c_tok or _estimate_tokens(final_text)
        except Exception:
            if not settings.ai_fallback_to_mock:
                raise
            used_fallback = True
    else:
        used_fallback = True

    if used_fallback:
        provider = "mock"
        model_name = (
            f"{settings.openai_model} (local-fallback)"
            if settings.openai_api_key
            else "mock-devhub-llm"
        )
        final_text, collected_cards = await _run_smart_fallback_copilot(
            req, settings, collected_cards, tool_events
        )
        completion_tokens = _estimate_tokens(final_text)

    for ev in tool_events:
        yield _sse("status", {"step": "tool_done", "tool": ev["tool"], "label": ev["label"]})

    if collected_cards:
        seen_href: set[str] = set()
        unique_cards = []
        for c in collected_cards:
            if c["href"] not in seen_href:
                seen_href.add(c["href"])
                unique_cards.append(c)
        yield _sse("cards", {"cards": unique_cards})
        collected_cards = unique_cards

    # Stream preserving exact newlines and Markdown tokens losslessly
    tokens = _TOKEN_CHUNK_RE.findall(final_text) or [final_text]
    chunk_size = 5
    for i in range(0, len(tokens), chunk_size):
        piece = "".join(tokens[i : i + chunk_size])
        yield _sse("token", {"text": piece})
        await asyncio.sleep(0.012)

    total_tokens = prompt_tokens + completion_tokens
    yield _sse(
        "done",
        {
            "content": final_text,
            "model": model_name,
            "provider": provider,
            "prompt_tokens": prompt_tokens,
            "completion_tokens": completion_tokens,
            "total_tokens": total_tokens,
            "cards": collected_cards,
            "tool_events": tool_events,
        },
    )
