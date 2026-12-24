import pytest
from fastapi.testclient import TestClient

from app.main import app

client = TestClient(app)


@pytest.mark.parametrize(
    ("path", "payload"),
    [
        ("/internal/smoke", {"prompt": "hi"}),
        ("/internal/embed", {"texts": ["hello"]}),
        ("/internal/search/hybrid", {"query": "go", "candidates": []}),
        ("/internal/cv/enhance-bullet", {"bullet": "Built Go APIs"}),
        ("/internal/cv/bootstrap", {"raw_text": "Senior Go engineer building distributed systems"}),
        (
            "/internal/copilot/stream",
            {"thread_id": "t1", "user_id": "u1", "message": "hello"},
        ),
        ("/internal/evals/run", {}),
    ],
)
def test_internal_endpoints_reject_missing_or_wrong_token(path: str, payload: dict):
    r_missing = client.post(path, json=payload)
    assert r_missing.status_code == 401

    r_wrong = client.post(path, headers={"X-Internal-Token": "wrong-token"}, json=payload)
    assert r_wrong.status_code == 401
