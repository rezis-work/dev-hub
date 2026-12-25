import json

from fastapi.testclient import TestClient

from app.config import get_settings
from app.main import app

client = TestClient(app)


def _headers() -> dict[str, str]:
    return {"X-Internal-Token": get_settings().internal_ai_token}


def test_copilot_stream_emits_status_tokens_and_done_usage():
    with client.stream(
        "POST",
        "/internal/copilot/stream",
        headers=_headers(),
        json={
            "thread_id": "test-thread-1",
            "user_id": "00000000-0000-0000-0000-000000000000",
            "username": "test_dev",
            "message": "Review my CV and help me brainstorm an AI startup MVP pitch",
            "history": [],
        },
    ) as resp:
        assert resp.status_code == 200
        raw = "".join(resp.iter_text())

    assert "event: status" in raw
    assert "event: token" in raw
    assert "event: done" in raw

    done_block = raw.split("event: done\ndata: ", 1)[1].split("\n\n", 1)[0]
    done = json.loads(done_block)
    assert done["total_tokens"] > 0
    assert len(done["content"]) > 20


def test_copilot_eval_suite_runs():
    resp = client.post("/internal/evals/run", headers=_headers())
    assert resp.status_code == 200
    body = resp.json()
    assert body["eval_model"] == "gpt-4o-mini"
    assert body["total"] == 3
    assert body["passed"] >= 2


def test_cv_audit_flags_missing_skills_as_gap_and_rewrites_unquantified_bullet():
    from app.graphs.copilot_agent import _build_cv_audit_section

    cards: list[dict] = []
    audit = _build_cv_audit_section(
        {
            "profile": {"skills": []},
            "latest_cv": {
                "id": "cv-123",
                "title": "Software Engineer CV",
                "is_public": False,
                "content": {
                    "summary": "",
                    "skills": [],
                    "experience": [
                        {
                            "role": "Backend Engineer",
                            "company": "Acme Corp",
                            "highlights": ["Built internal APIs for team workflows"],
                        }
                    ],
                    "projects": [],
                    "education": [],
                },
            },
            "projects": [],
        },
        cards,
    )

    assert "Readiness Score:" in audit
    assert "### High-Impact Fixes" in audit
    assert "0 skills listed" in audit
    assert "Built internal APIs for team workflows" in audit
    assert len(cards) == 1 and cards[0]["href"] == "/cv/cv-123"
