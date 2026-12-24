from __future__ import annotations

from typing import TypedDict

from langgraph.graph import END, START, StateGraph


class SmokeState(TypedDict):
    prompt: str
    response: str


def _respond(state: SmokeState) -> SmokeState:
    return {
        "prompt": state["prompt"],
        "response": f"LangGraph pipeline online. Echo: {state['prompt']}",
    }


def build_smoke_graph():
    graph = StateGraph(SmokeState)
    graph.add_node("respond", _respond)
    graph.add_edge(START, "respond")
    graph.add_edge("respond", END)
    return graph.compile()


smoke_graph = build_smoke_graph()
