from fastapi.testclient import TestClient

from app.config import get_settings
from app.main import app

client = TestClient(app)


def _headers() -> dict[str, str]:
    return {"X-Internal-Token": get_settings().internal_ai_token}


def test_enhance_bullet_workflow():
    resp = client.post(
        "/internal/cv/enhance-bullet",
        headers=_headers(),
        json={
            "bullet": "Worked on backend API endpoints for payments",
            "role": "Senior Go Engineer",
            "company": "Stripe-like Co",
            "tech_stack": ["Go", "PostgreSQL", "Redis"],
        },
    )
    assert resp.status_code == 200
    body = resp.json()
    assert len(body["variants"]) == 3
    assert body["critique"]
    assert body["provider"] in ("mock", "gemini", "openai")


def test_tailor_cv_workflow():
    resp = client.post(
        "/internal/cv/tailor",
        headers=_headers(),
        json={
            "target_role": "Founding Full-Stack & AI Engineer",
            "job_description": (
                "Looking for a strong engineer experienced with Go, SvelteKit, PostgreSQL, "
                "LangGraph, and Kubernetes to ship distributed AI developer tools."
            ),
            "cv": {
                "full_name": "Ada Lovelace",
                "title": "Senior Backend Engineer",
                "summary": "Backend engineer building Go APIs and Postgres systems.",
                "skills": ["Go", "PostgreSQL", "Docker"],
                "experience": [
                    {
                        "id": "exp-1",
                        "company": "CloudCorp",
                        "role": "Senior Engineer",
                        "highlights": ["Built high-throughput Go APIs backed by PostgreSQL"],
                    }
                ],
                "projects": [],
                "education": [],
            },
        },
    )
    assert resp.status_code == 200
    body = resp.json()
    assert 0 <= body["match_score"] <= 100
    assert "Go" in body["matched_skills"]
    assert "Kubernetes" in body["missing_skills"]
    assert body["tailored_summary"]
    assert len(body["bullet_suggestions"]) >= 1


def test_bootstrap_cv_workflow():
    raw_resume = """
    Grace Hopper
    grace@navy.dev
    https://github.com/gracehopper
    Senior Systems Engineer building Go, Python, PostgreSQL, and LangGraph platforms.
    - Designed compiler toolchain and automated testing harness for distributed systems.
    - Mentored 12 engineers across platform infrastructure teams.
    """
    resp = client.post(
        "/internal/cv/bootstrap",
        headers=_headers(),
        json={"raw_text": raw_resume},
    )
    assert resp.status_code == 200
    body = resp.json()
    cv = body["cv"]
    assert cv["email"] == "grace@navy.dev"
    assert "Go" in cv["skills"]
    assert len(cv["experience"]) >= 1
