from __future__ import annotations

import os
from functools import lru_cache
from typing import Literal

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_file=("../../.env", ".env"),
        env_file_encoding="utf-8",
        extra="ignore",
    )

    ai_service_port: int = 18001
    internal_ai_token: str = "dev-internal-ai-secret-token"
    database_url: str = (
        "postgres://devhub:devhub_local_password@localhost:15432/devhub?sslmode=disable"
    )

    ai_provider: Literal["auto", "gemini", "openai", "mock"] = "auto"
    ai_fallback_to_mock: bool = True
    ai_free_plan_token_limit: int = 50_000

    gemini_api_key: str = ""
    gemini_model: str = "gemini-2.5-flash"
    gemini_embedding_model: str = "text-embedding-004"

    openai_api_key: str = ""
    openai_model: str = "gpt-4o-mini"
    openai_eval_model: str = "gpt-4o-mini"
    openai_embedding_model: str = "text-embedding-3-small"

    # LangSmith tracing & evals
    langchain_tracing_v2: bool = False
    langchain_endpoint: str = "https://api.smith.langchain.com"
    langchain_api_key: str = ""
    langchain_project: str = "devhub-copilot"

    def configure_langsmith_env(self) -> None:
        """Export LangSmith env vars so LangChain & LangGraph automatically emit traces."""
        if self.langchain_tracing_v2 and self.langchain_api_key:
            os.environ["LANGCHAIN_TRACING_V2"] = "true"
            os.environ["LANGCHAIN_ENDPOINT"] = self.langchain_endpoint
            os.environ["LANGCHAIN_API_KEY"] = self.langchain_api_key
            os.environ["LANGCHAIN_PROJECT"] = self.langchain_project
            os.environ["LANGSMITH_TRACING"] = "true"
            os.environ["LANGSMITH_ENDPOINT"] = self.langchain_endpoint
            os.environ["LANGSMITH_API_KEY"] = self.langchain_api_key
            os.environ["LANGSMITH_PROJECT"] = self.langchain_project

    def resolved_provider(self) -> Literal["gemini", "openai", "mock"]:
        if self.ai_provider == "openai" and self.openai_api_key:
            return "openai"
        if self.ai_provider == "gemini" and self.gemini_api_key:
            return "gemini"
        if self.ai_provider == "mock":
            return "mock"
        if self.openai_api_key:
            return "openai"
        if self.gemini_api_key:
            return "gemini"
        return "mock"

    def resolved_model(self) -> str:
        provider = self.resolved_provider()
        if provider == "openai":
            return self.openai_model
        if provider == "gemini":
            return self.gemini_model
        return "mock-devhub-llm"


@lru_cache
def get_settings() -> Settings:
    settings = Settings()
    settings.configure_langsmith_env()
    return settings
