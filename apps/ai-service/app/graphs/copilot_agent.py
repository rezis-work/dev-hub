from __future__ import annotations

import asyncio
import json
import math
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


def _estimate_tokens(text: str) -> int:
    return max(1, math.ceil(len(text) / 4))


def _sse(event: str, payload: dict[str, Any]) -> str:
    return f"event: {event}\ndata: {json.dumps(payload)}\n\n"


def _build_platform_tools(
    settings: Settings,
    user_id: str,
    collected_cards: list[dict[str, Any]],
    tool_events: list[dict[str, Any]],
):
    @tool
    async def get_my_profile_and_cv() -> str:
        """Read the current engineer's DevHub profile, tech stack, latest CV, and published projects."""
        tool_events.append({"tool": "get_my_profile_and_cv", "label": "Inspected your profile & CV"})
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
            {"tool": "search_hub_builders", "label": f"Searched builders for '{query[:40]}'"}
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
            {"tool": "search_hub_projects", "label": f"Searched projects for '{query[:40]}'"}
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


async def _run_smart_fallback_copilot(
    req: CopilotStreamRequest,
    settings: Settings,
    collected_cards: list[dict[str, Any]],
    tool_events: list[dict[str, Any]],
) -> tuple[str, list[dict[str, Any]]]:
    """Deterministic tool-grounded Copilot fallback when running in mock mode or if LLM key fails."""
    lower = req.message.lower()
    sections: list[str] = []

    if any(k in lower for k in ("cv", "resume", "profile", "review", "bullet")):
        tool_events.append({"tool": "get_my_profile_and_cv", "label": "Inspected your profile & CV"})
        ctx = await fetch_user_profile_and_cv(settings.database_url, req.user_id)
        profile = ctx.get("profile") or {}
        cv = ctx.get("latest_cv")
        if cv:
            collected_cards.append(
                CopilotCard(
                    kind="cv",
                    title=cv["title"],
                    subtitle="Open in AI CV Studio to refine & export PDF",
                    href=f"/cv/{cv['id']}",
                    badge="Public" if cv.get("is_public") else "Private",
                ).model_dump()
            )
            content = cv.get("content") or {}
            skills = content.get("skills") or profile.get("skills") or []
            exp_count = len(content.get("experience") or [])
            sections.append(
                f"### CV & Profile Audit (`{cv['title']}`)\n"
                f"- **Strengths**: Found {exp_count} experience section(s) and {len(skills)} listed skills"
                + (f" ({', '.join(skills[:5])})" if skills else "")
                + ".\n"
                "- **Top Upgrade**: Quantify 2–3 key bullets using the XYZ formula (e.g., latency reduced by `X%`, throughput `N req/s`, or users onboarded).\n"
                "- **Next Action**: Open your CV card below and click **✨ Enhance** on your top role or run **Tailor to Job Description**."
            )
        else:
            sections.append(
                "### CV & Profile Quick Start\n"
                "You haven't created a CV in DevHub yet. Head to **CV Studio (`/cv`)** to auto-generate one from your profile or paste raw resume notes into the LangGraph Bootstrapper."
            )

    if any(k in lower for k in ("co-founder", "cofounder", "builder", "engineer", "find", "partner", "team")):
        tool_events.append({"tool": "search_hub_builders", "label": "Searched builders with pgvector"})
        vecs, _ = await embed_texts([req.message], settings)
        builders = await semantic_search_builders(
            settings.database_url, vecs[0], req.message, exclude_user_id=req.user_id, limit=3
        )
        if builders:
            lines = ["### Matching Engineers & Potential Co-Founders"]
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
                lines.append(
                    f"- **{b['display_name']}** (`@{b['username']}`) — {b.get('headline') or 'Software Engineer'} · Stack: {', '.join((b.get('skills') or [])[:5]) or 'Generalist'}"
                )
            lines.append("Click any builder card below to inspect their profile or send a structured co-founder intro.")
            sections.append("\n".join(lines))

    if any(k in lower for k in ("project", "startup", "trending", "idea", "pitch", "mvp", "architecture")):
        tool_events.append({"tool": "search_hub_projects", "label": "Searched DevHub projects"})
        vecs, _ = await embed_texts([req.message], settings)
        projects = await semantic_search_projects(
            settings.database_url, vecs[0], req.message, cofounders_only="startup" in lower, limit=3
        )
        if projects:
            lines = ["### Relevant Projects & Startup Pitches on DevHub"]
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
                lines.append(f"- **{p['title']}** (`{p['stage']}`) — {p['tagline']}")
            sections.append("\n".join(lines))

        if any(k in lower for k in ("idea", "pitch", "mvp", "brainstorm", "architecture")):
            sections.append(
                "### Startup MVP Blueprint\n"
                "1. **Sharp Problem Statement**: Target one painful daily engineering workflow.\n"
                "2. **2-Week Vertical Slice**: Ship 1 core workflow end-to-end (SvelteKit UI + Go API + Postgres) and publish it on `/projects/new`.\n"
                "3. **Co-Founder Pitch**: Add 1–2 concrete open roles (e.g., *Systems Co-Founder* or *Design Engineer*) so it surfaces on `/startups`."
            )

    if not sections:
        sections.append(
            "I'm **DevHub Copilot** (powered by LangGraph). Ask me to:\n"
            "- **Review your CV** and suggest quantified engineering upgrades\n"
            "- **Find a co-founder** matching a specific tech stack (powered by `pgvector`)\n"
            "- **Discover side projects & startups** on the hub\n"
            "- **Brainstorm a startup pitch or MVP architecture**"
        )

    return ("\n\n".join(sections), collected_cards)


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
                    "You are DevHub Copilot, an expert engineering career & startup advisor embedded "
                    "in Software Engineers Hub (DevHub). You have real tools to inspect the signed-in "
                    f"user's profile & CV (@{req.username}), semantically search builders/co-founders, "
                    "search published projects, and draft startup pitches. Use tools whenever helpful, "
                    "keep replies crisp, practical, and formatted in clean Markdown."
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

            # Extract final AI text and exact token usage from LangChain AIMessage metadata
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
        model_name = f"{settings.openai_model} (local-fallback)" if settings.openai_api_key else "mock-devhub-llm"
        final_text, collected_cards = await _run_smart_fallback_copilot(
            req, settings, collected_cards, tool_events
        )
        completion_tokens = _estimate_tokens(final_text)

    # Emit tool activity status & clickable cards
    for ev in tool_events:
        yield _sse("status", {"step": "tool_done", "tool": ev["tool"], "label": ev["label"]})

    if collected_cards:
        # Deduplicate cards by href
        seen_href: set[str] = set()
        unique_cards = []
        for c in collected_cards:
            if c["href"] not in seen_href:
                seen_href.add(c["href"])
                unique_cards.append(c)
        yield _sse("cards", {"cards": unique_cards})
        collected_cards = unique_cards

    # Stream text smoothly in small word chunks for responsive UX
    words = final_text.split(" ")
    chunk_size = 6
    for i in range(0, len(words), chunk_size):
        piece = " ".join(words[i : i + chunk_size])
        if i + chunk_size < len(words):
            piece += " "
        yield _sse("token", {"text": piece})
        await asyncio.sleep(0.015)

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
