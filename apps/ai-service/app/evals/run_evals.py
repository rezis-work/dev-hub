from __future__ import annotations

import asyncio
import json
import logging
from dataclasses import dataclass

from langchain_core.messages import HumanMessage, SystemMessage
from pydantic import BaseModel, Field

from app.config import Settings, get_settings
from app.graphs.copilot_agent import CopilotStreamRequest, stream_copilot_reply

logger = logging.getLogger(__name__)


@dataclass
class EvalCase:
    name: str
    prompt: str
    expected_keywords: list[str]
    expected_tool: str


DEFAULT_EVAL_CASES = [
    EvalCase(
        name="cv_audit_actionable",
        prompt="Review my CV and tell me how to improve my engineering bullets",
        expected_keywords=["CV", "bullet", "quantif"],
        expected_tool="get_my_profile_and_cv",
    ),
    EvalCase(
        name="cofounder_discovery",
        prompt="Find a Rust or Go co-founder open to building a startup",
        expected_keywords=["co-founder", "engineer"],
        expected_tool="search_hub_builders",
    ),
    EvalCase(
        name="startup_mvp_brainstorm",
        prompt="Help me brainstorm an AI devtool startup pitch and MVP architecture",
        expected_keywords=["MVP", "pitch"],
        expected_tool="search_hub_projects",
    ),
]


class JudgeVerdict(BaseModel):
    score: float = Field(ge=0.0, le=1.0)
    passed: bool
    reason: str


async def _judge_with_gpt4o_mini(
    case: EvalCase, response_text: str, settings: Settings
) -> JudgeVerdict:
    if settings.openai_api_key:
        try:
            from langchain_openai import ChatOpenAI

            judge = ChatOpenAI(
                model=settings.openai_eval_model,
                api_key=settings.openai_api_key,
                temperature=0.0,
            ).with_structured_output(JudgeVerdict)
            verdict: JudgeVerdict = await judge.ainvoke(
                [
                    SystemMessage(
                        content=(
                            "You are a strict AI evaluator grading DevHub Copilot responses for "
                            "software engineers on relevance, specificity, and actionability (0.0 to 1.0)."
                        )
                    ),
                    HumanMessage(
                        content=(
                            f"Eval Case: {case.name}\n"
                            f"User Prompt: {case.prompt}\n"
                            f"Expected concepts: {case.expected_keywords}\n\n"
                            f"Assistant Response:\n{response_text}"
                        )
                    ),
                ]
            )
            return verdict
        except Exception as exc:  # noqa: BLE001
            logger.warning("LLM judge unavailable, falling back to offline rubric: %s", exc)

    lower = response_text.lower()
    hits = sum(1 for kw in case.expected_keywords if kw.lower() in lower)
    score = round(hits / max(len(case.expected_keywords), 1), 2)
    return JudgeVerdict(
        score=score,
        passed=score >= 0.5,
        reason=f"Offline rubric judge ({hits}/{len(case.expected_keywords)} key engineering signals matched).",
    )


async def run_copilot_evals(settings: Settings | None = None) -> dict:
    cfg = settings or get_settings()
    results = []

    for case in DEFAULT_EVAL_CASES:
        req = CopilotStreamRequest(
            thread_id=f"eval-{case.name}",
            user_id="00000000-0000-0000-0000-000000000000",
            username="eval_runner",
            message=case.prompt,
        )
        done_payload: dict = {}
        async for frame in stream_copilot_reply(req, cfg):
            if frame.startswith("event: done\n"):
                data_line = frame.split("data: ", 1)[1].strip()
                done_payload = json.loads(data_line)

        verdict = await _judge_with_gpt4o_mini(case, done_payload.get("content", ""), cfg)
        tools_used = [t.get("tool") for t in done_payload.get("tool_events", [])]
        results.append(
            {
                "case": case.name,
                "eval_model": cfg.openai_eval_model,
                "score": verdict.score,
                "passed": verdict.passed,
                "reason": verdict.reason,
                "tools_used": tools_used,
                "tokens_used": done_payload.get("total_tokens", 0),
            }
        )

    passed_count = sum(1 for r in results if r["passed"])
    return {
        "eval_model": cfg.openai_eval_model,
        "langsmith_tracing": bool(cfg.langchain_tracing_v2 and cfg.langchain_api_key),
        "passed": passed_count,
        "total": len(results),
        "results": results,
    }


if __name__ == "__main__":
    summary = asyncio.run(run_copilot_evals())
    print(json.dumps(summary, indent=2))
