from fastapi.testclient import TestClient

from app.config import get_settings
from app.main import app

client = TestClient(app)


def test_healthz():
    resp = client.get("/healthz")
    assert resp.status_code == 200
    body = resp.json()
    assert body["status"] == "ok"
    assert body["service"] == "devhub-ai-service"
    assert body["langgraph_ready"] is True


def test_smoke_requires_internal_token():
    resp = client.post("/internal/smoke", json={"prompt": "hello"})
    assert resp.status_code == 401


def test_smoke_graph_executes_with_valid_token():
    token = get_settings().internal_ai_token
    resp = client.post(
        "/internal/smoke",
        headers={"X-Internal-Token": token},
        json={"prompt": "build startup"},
    )
    assert resp.status_code == 200
    assert "build startup" in resp.json()["response"]
