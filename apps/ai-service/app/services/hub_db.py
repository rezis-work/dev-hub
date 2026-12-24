from __future__ import annotations

import json
import logging
from typing import Any

import psycopg
from psycopg.rows import dict_row

logger = logging.getLogger(__name__)


def _vec_literal(vec: list[float]) -> str:
    return "[" + ",".join(f"{v:.6f}" for v in vec) + "]"


async def fetch_user_profile_and_cv(database_url: str, user_id: str) -> dict[str, Any]:
    """Read the authenticated engineer's profile, latest CV, and published project titles."""
    if not database_url or not user_id:
        return {}
    try:
        async with (
            await psycopg.AsyncConnection.connect(
                database_url, row_factory=dict_row, connect_timeout=3
            ) as conn,
            conn.cursor() as cur,
        ):
            await cur.execute(
                """
                SELECT u.username, p.display_name, p.headline, p.bio, p.location,
                       p.availability, p.years_experience, p.skills
                FROM users u
                JOIN profiles p ON p.user_id = u.id
                WHERE u.id = %s::uuid
                """,
                (user_id,),
            )
            profile = await cur.fetchone()

            await cur.execute(
                """
                SELECT id::text, title, share_slug, template, is_public, content, updated_at
                FROM cvs
                WHERE user_id = %s::uuid
                ORDER BY updated_at DESC
                LIMIT 1
                """,
                (user_id,),
            )
            cv = await cur.fetchone()

            await cur.execute(
                """
                SELECT slug, title, tagline, stage, looking_for_cofounder, tech_stack, open_roles
                FROM projects
                WHERE user_id = %s::uuid
                ORDER BY created_at DESC
                LIMIT 5
                """,
                (user_id,),
            )
            projects = await cur.fetchall()

        if cv and isinstance(cv.get("content"), str):
            cv["content"] = json.loads(cv["content"])
        return {
            "profile": dict(profile) if profile else None,
            "latest_cv": {
                "id": cv["id"],
                "title": cv["title"],
                "share_slug": cv["share_slug"],
                "is_public": cv["is_public"],
                "content": cv["content"],
            }
            if cv
            else None,
            "projects": [dict(p) for p in projects],
        }
    except (psycopg.Error, OSError) as exc:
        logger.warning("fetch_user_profile_and_cv failed: %s", exc)
        return {}


async def semantic_search_builders(
    database_url: str,
    query_vec: list[float],
    query_text: str,
    exclude_user_id: str = "",
    limit: int = 5,
) -> list[dict[str, Any]]:
    if not database_url:
        return []
    vec_lit = _vec_literal(query_vec)
    q_like = f"%{query_text.lower()}%"
    try:
        async with (
            await psycopg.AsyncConnection.connect(
                database_url, row_factory=dict_row, connect_timeout=3
            ) as conn,
            conn.cursor() as cur,
        ):
            await cur.execute(
                """
                SELECT u.id::text AS user_id, u.username, p.display_name, p.headline,
                       p.bio, p.location, p.availability, p.years_experience, p.skills,
                       (
                         CASE WHEN p.embedding IS NOT NULL
                              THEN GREATEST(1.0 - (p.embedding <=> %s::vector), 0.0)
                              ELSE 0.0 END
                         + CASE WHEN lower(p.display_name || ' ' || p.headline || ' ' || p.bio || ' ' || array_to_string(p.skills, ' ')) LIKE %s
                                THEN 0.25 ELSE 0.0 END
                       ) AS score
                FROM users u
                JOIN profiles p ON p.user_id = u.id
                WHERE (%s = '' OR u.id::text <> %s)
                ORDER BY score DESC, p.updated_at DESC
                LIMIT %s
                """,
                (vec_lit, q_like, exclude_user_id, exclude_user_id, limit),
            )
            rows = await cur.fetchall()
        return [dict(r) for r in rows]
    except (psycopg.Error, OSError) as exc:
        logger.warning("semantic_search_builders failed: %s", exc)
        return []


async def semantic_search_projects(
    database_url: str,
    query_vec: list[float],
    query_text: str,
    cofounders_only: bool = False,
    limit: int = 5,
) -> list[dict[str, Any]]:
    if not database_url:
        return []
    vec_lit = _vec_literal(query_vec)
    q_like = f"%{query_text.lower()}%"
    try:
        async with (
            await psycopg.AsyncConnection.connect(
                database_url, row_factory=dict_row, connect_timeout=3
            ) as conn,
            conn.cursor() as cur,
        ):
            await cur.execute(
                """
                SELECT pr.slug, pr.title, pr.tagline, pr.stage, pr.looking_for_cofounder,
                       pr.tech_stack, pr.open_roles, pr.upvotes_count, u.username AS author_username,
                       (
                         CASE WHEN pr.embedding IS NOT NULL
                              THEN GREATEST(1.0 - (pr.embedding <=> %s::vector), 0.0)
                              ELSE 0.0 END
                         + CASE WHEN lower(pr.title || ' ' || pr.tagline || ' ' || pr.description || ' ' || array_to_string(pr.tech_stack, ' ')) LIKE %s
                                THEN 0.25 ELSE 0.0 END
                       ) AS score
                FROM projects pr
                JOIN users u ON u.id = pr.user_id
                WHERE (%s = false OR pr.looking_for_cofounder = true OR cardinality(pr.open_roles) > 0)
                ORDER BY score DESC, pr.upvotes_count DESC, pr.created_at DESC
                LIMIT %s
                """,
                (vec_lit, q_like, cofounders_only, limit),
            )
            rows = await cur.fetchall()
        return [dict(r) for r in rows]
    except (psycopg.Error, OSError) as exc:
        logger.warning("semantic_search_projects failed: %s", exc)
        return []
