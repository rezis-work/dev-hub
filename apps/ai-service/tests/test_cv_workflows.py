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


def test_fetch_job_blocks_private_ssrf_urls():
    resp = client.post(
        "/internal/cv/fetch-job",
        headers=_headers(),
        json={"url": "http://127.0.0.1:8080/internal-admin"},
    )
    assert resp.status_code == 200
    body = resp.json()
    assert body["ok"] is False
    assert body["fallback_needed"] is True


def test_job_html_jsonld_extraction():
    from app.services.job_fetcher import extract_job_from_html

    sample_html = """
    <html><head>
      <title>Senior Go Engineer at Acme Cloud</title>
      <script type="application/ld+json">
      {
        "@context": "https://schema.org/",
        "@type": "JobPosting",
        "title": "Senior Go Engineer",
        "hiringOrganization": {"@type": "Organization", "name": "Acme Cloud"},
        "description": "<p>We are hiring a Senior Go Engineer to build distributed PostgreSQL and Kubernetes systems. Experience with Go, Redis, gRPC, and observability at scale is required to lead core platform services.</p>"
      }
      </script>
    </head><body></body></html>
    """
    res = extract_job_from_html("https://boards.greenhouse.io/acme/jobs/123", sample_html)
    assert res.ok is True
    assert res.company == "Acme Cloud"
    assert res.role == "Senior Go Engineer"
    assert "PostgreSQL" in res.description
    assert res.source == "jsonld"


def test_assist_cv_create_and_edit():
    resp = client.post(
        "/internal/cv/assist",
        headers=_headers(),
        json={
            "instruction": (
                "I'm a Senior Go and SvelteKit engineer with 5 years experience building "
                "PostgreSQL and Redis distributed APIs. Create a strong backend-focused CV."
            ),
            "profile_context": "Name: Rezi Dev, GitHub: https://github.com/rezi",
        },
    )
    assert resp.status_code == 200
    body = resp.json()
    assert body["cv"]["summary"]
    assert "Go" in body["cv"]["skills"]
    assert len(body["changes_summary"]) >= 1


def test_assist_cv_section_scoped_preserves_other_sections():
    base_cv = {
        "full_name": "Ada Lovelace",
        "title": "Senior Backend Engineer",
        "summary": "Original summary that must stay intact.",
        "skills": ["Go", "PostgreSQL"],
        "experience": [
            {
                "id": "exp-1",
                "company": "Acme",
                "role": "Senior Engineer",
                "highlights": ["Original bullet."],
            }
        ],
        "projects": [],
        "education": [],
    }
    resp = client.post(
        "/internal/cv/assist",
        headers=_headers(),
        json={
            "section": "projects",
            "instruction": "Add my project called DevHub built with Go, SvelteKit, and LangGraph.",
            "current_cv": base_cv,
        },
    )
    assert resp.status_code == 200
    cv = resp.json()["cv"]
    assert cv["summary"] == "Original summary that must stay intact."
    assert len(cv["experience"]) == 1
    assert len(cv["projects"]) == 1
    assert cv["projects"][0]["name"] == "DevHub"


def test_generate_tailored_cv_for_job():
    resp = client.post(
        "/internal/cv/generate-tailored",
        headers=_headers(),
        json={
            "target_company": "Linear",
            "target_role": "Staff Full-Stack Engineer",
            "instructions": "Emphasize TypeScript, Go, and real-time performance",
            "job_description": (
                "Linear is seeking a Staff Full-Stack Engineer skilled in TypeScript, Go, "
                "PostgreSQL, Redis, and distributed systems to build ultra-fast developer workflows."
            ),
            "master_cv": {
                "full_name": "Ada Lovelace",
                "title": "Senior Software Engineer",
                "summary": "Full-stack engineer.",
                "skills": ["Docker", "TypeScript", "Go", "PostgreSQL"],
                "experience": [
                    {
                        "id": "exp-1",
                        "company": "Acme",
                        "role": "Senior Engineer",
                        "highlights": ["Built real-time sync engine in Go and TypeScript."],
                    }
                ],
                "projects": [],
                "education": [],
            },
        },
    )
    assert resp.status_code == 200
    body = resp.json()
    assert body["target_company"] == "Linear"
    assert body["target_role"] == "Staff Full-Stack Engineer"
    assert 0 <= body["match_score"] <= 100
    assert body["cv"]["title"] == "Staff Full-Stack Engineer"
    assert body["cover_pitch"]
    assert len(body["key_changes"]) >= 2
