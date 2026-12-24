from fastapi.testclient import TestClient

from app.config import get_settings
from app.main import app

client = TestClient(app)


def _headers() -> dict[str, str]:
    return {"X-Internal-Token": get_settings().internal_ai_token}


def test_embed_returns_1536_dimensions():
    resp = client.post(
        "/internal/embed",
        headers=_headers(),
        json={"texts": ["Rust and Go systems engineer looking for a startup co-founder"]},
    )
    assert resp.status_code == 200
    body = resp.json()
    assert body["dimensions"] == 1536
    assert len(body["embeddings"]) == 1
    assert len(body["embeddings"][0]) == 1536


def test_hybrid_search_ranks_matching_engineer_first():
    resp = client.post(
        "/internal/search/hybrid",
        headers=_headers(),
        json={
            "query": "Go and LangGraph AI backend co-founder",
            "candidates": [
                {"id": "mobile", "text": "iOS Swift UI designer building fitness apps"},
                {
                    "id": "ai-go",
                    "text": "Staff Go and Python engineer shipping LangGraph LLM agents, looking for startup cofounder",
                },
            ],
        },
    )
    assert resp.status_code == 200
    ranked = resp.json()["ranked"]
    assert ranked[0]["id"] == "ai-go"
    assert ranked[0]["score"] > ranked[1]["score"]
