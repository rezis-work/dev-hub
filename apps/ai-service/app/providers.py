from __future__ import annotations

from langchain_core.language_models.chat_models import BaseChatModel
from langchain_core.language_models.fake_chat_models import GenericFakeChatModel
from langchain_core.messages import AIMessage

from app.config import Settings


def get_chat_model(settings: Settings) -> BaseChatModel:
    """Return a configured LangChain chat model (Gemini, OpenAI, or deterministic mock)."""
    provider = settings.resolved_provider()

    if provider == "gemini":
        from langchain_google_genai import ChatGoogleGenerativeAI

        return ChatGoogleGenerativeAI(
            model=settings.gemini_model,
            google_api_key=settings.gemini_api_key,
            temperature=0.3,
        )

    if provider == "openai":
        from langchain_openai import ChatOpenAI

        return ChatOpenAI(
            model=settings.openai_model,
            api_key=settings.openai_api_key,
            temperature=0.3,
        )

    return GenericFakeChatModel(
        messages=iter(
            [
                AIMessage(
                    content=(
                        "[DevHub Mock AI] Configure GEMINI_API_KEY or OPENAI_API_KEY in .env "
                        "to enable live LLM generation."
                    )
                )
            ]
        )
    )
