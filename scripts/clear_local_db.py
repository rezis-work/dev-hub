#!/usr/bin/env python3
"""
Clears all application rows from the local DevHub PostgreSQL database while keeping
schema & applied migrations intact.
"""

from __future__ import annotations

import os
from pathlib import Path

import psycopg


def load_database_url() -> str:
    if os.environ.get("DATABASE_URL"):
        return os.environ["DATABASE_URL"]
    env_file = Path(__file__).resolve().parent.parent / ".env"
    if env_file.exists():
        for line in env_file.read_text().splitlines():
            if line.startswith("DATABASE_URL="):
                return line.split("=", 1)[1].strip()
    return "postgres://devhub:devhub_local_password@localhost:15432/devhub?sslmode=disable"


def main() -> None:
    db_url = load_database_url()
    if "localhost" not in db_url and "127.0.0.1" not in db_url:
        raise SystemExit("Refusing to clear non-local DATABASE_URL.")

    with psycopg.connect(db_url, autocommit=True) as conn, conn.cursor() as cur:
        cur.execute(
            """
            TRUNCATE TABLE
                ai_token_ledger,
                copilot_messages,
                copilot_threads,
                user_ai_quotas,
                messages,
                conversations,
                connection_requests,
                project_comments,
                project_bookmarks,
                project_upvotes,
                projects,
                cv_versions,
                cvs,
                oauth_accounts,
                sessions,
                profiles,
                users
            RESTART IDENTITY CASCADE;
            """
        )
    print("Local DevHub database cleared cleanly (schema & migrations preserved).")


if __name__ == "__main__":
    main()
