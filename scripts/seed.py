#!/usr/bin/env python3
"""
Realistic idempotent seed script for Software Engineers Hub (DevHub).
Creates 16 software engineer profiles, 8 public sample CVs, 20 side projects & startup pitches,
threaded comments, upvotes, and triggers pgvector embedding indexing.

Usage:
    API_URL=http://127.0.0.1:18080 python3 scripts/seed.py
"""

from __future__ import annotations

import http.cookiejar
import json
import os
import urllib.error
import urllib.request

API = os.environ.get("API_URL", "http://127.0.0.1:18080").rstrip("/")
DEFAULT_PASSWORD = os.environ.get("SEED_PASSWORD", "DevHubDemo!2026")

BUILDERS = [
    ("maya_rust", "Maya Chen", "Systems & GPU Engineer · Rust, WebGPU, Go", "Berlin / Remote", "looking_for_cofounder", 7, ["Rust", "WebGPU", "Go", "PostgreSQL", "WASM"]),
    ("leo_ai", "Leo Alvarez", "AI Product Founder · SvelteKit, Python, LangGraph", "San Francisco / Remote", "looking_for_cofounder", 5, ["SvelteKit", "TypeScript", "Python", "LangGraph", "PostgreSQL"]),
    ("nino_go", "Nino Beridze", "Staff Distributed Systems Engineer · Go & Kafka", "Tbilisi / Remote", "open_to_side_projects", 8, ["Go", "Kafka", "PostgreSQL", "Kubernetes", "gRPC"]),
    ("arjun_ml", "Arjun Patel", "Applied ML & Retrieval Engineer · RAG & pgvector", "London / Remote", "looking_for_cofounder", 6, ["Python", "LangChain", "LangGraph", "pgvector", "FastAPI"]),
    ("sofia_ui", "Sofia Lindholm", "Design Engineer · Svelte 5, Tailwind, Motion", "Stockholm / Remote", "looking_for_cofounder", 6, ["SvelteKit", "TypeScript", "CSS", "Figma", "WebGL"]),
    ("diego_sec", "Diego Morales", "AppSec & Cloud Infrastructure Lead · Terraform & Go", "Madrid / Remote", "open_to_work", 9, ["Go", "Terraform", "AWS", "Kubernetes", "Security"]),
    ("hana_data", "Hana Takahashi", "Analytics & ClickHouse Engineer · Real-Time Telemetry", "Tokyo / Remote", "open_to_side_projects", 5, ["ClickHouse", "Go", "Python", "SQL", "Rust"]),
    ("omar_edge", "Omar Hassan", "Edge Runtime & Compiler Hacker · Zig, Rust, V8", "Dubai / Remote", "looking_for_cofounder", 7, ["Rust", "Zig", "C++", "TypeScript", "WebAssembly"]),
    ("claire_fe", "Claire Dubois", "Principal Frontend Architect · Local-First Sync", "Paris / Remote", "open_to_side_projects", 8, ["TypeScript", "SvelteKit", "SQLite", "CRDTs", "React"]),
    ("lukas_k8s", "Lukas Novak", "Platform Engineer · Fly.io, Nomad, eBPF", "Prague / Remote", "hiring", 10, ["Go", "eBPF", "Linux", "Kubernetes", "Docker"]),
    ("priya_api", "Priya Nair", "FinTech Backend Engineer · Ledger & Idempotency", "Bengaluru / Remote", "open_to_work", 6, ["Go", "PostgreSQL", "Redis", "gRPC", "Microservices"]),
    ("tomas_dev", "Tomas Silva", "CLI & DevTools Builder · Terminal UIs in Go & Rust", "Lisbon / Remote", "open_to_side_projects", 4, ["Go", "Rust", "CLI", "TUI", "Git"]),
    ("elena_ai", "Elena Popescu", "Multi-Agent Evaluation Specialist · LangSmith & Evals", "Bucharest / Remote", "looking_for_cofounder", 5, ["Python", "LangGraph", "LangSmith", "OpenAI", "FastAPI"]),
    ("kenji_db", "Kenji Sato", "Storage Engine Internals · Postgres Extensions & Vector Index", "Osaka / Remote", "open_to_side_projects", 9, ["C", "Rust", "PostgreSQL", "pgvector", "SQL"]),
    ("zara_mob", "Zara Mensah", "Cross-Platform & Voice AI Engineer · WebRTC", "Toronto / Remote", "looking_for_cofounder", 5, ["TypeScript", "WebRTC", "Swift", "Python", "Realtime AI"]),
    ("david_ops", "David Kim", "Observability Founder · OpenTelemetry & Traces", "Seoul / Remote", "hiring", 8, ["Go", "OpenTelemetry", "ClickHouse", "SvelteKit", "Docker"]),
]

PROJECTS = [
    ("maya_rust", "ShaderFlow AI", "Browser-native WebGPU inference + visual LangGraph pipeline studio", "building", True, ["Rust", "WebGPU", "SvelteKit", "LangGraph"], ["Technical Co-Founder (Frontend)", "Systems Engineer"]),
    ("leo_ai", "PromptDiff", "Git-style regression testing and gpt-4o-mini eval runner for LangGraph", "launched", True, ["Python", "LangGraph", "LangSmith", "SvelteKit"], ["Founding Backend Engineer (Go)"]),
    ("nino_go", "PgQueueX", "Zero-dependency transactional job queue built natively on PostgreSQL SKIP LOCKED", "launched", False, ["Go", "PostgreSQL", "SQL"], []),
    ("arjun_ml", "HybridVec", "Benchmarked BM25 + pgvector HNSW hybrid retrieval library for developer docs", "building", True, ["Python", "PostgreSQL", "pgvector", "FastAPI"], ["Co-Founder (Product/GTM)"]),
    ("sofia_ui", "SvelteCraft Kit", "Accessible developer dashboard primitives built with Svelte 5 runes", "growing", False, ["SvelteKit", "TypeScript", "Tailwind"], []),
    ("diego_sec", "ZeroTrust Tunnel", "Ephemeral mTLS preview tunnels for local microservices in a single Go binary", "building", True, ["Go", "Security", "Docker", "Networking"], ["Co-Founder (DevTools Growth)"]),
    ("hana_data", "PulseClick", "Sub-second product analytics dashboard powered by ClickHouse and Go ingest", "launched", False, ["Go", "ClickHouse", "SvelteKit"], []),
    ("omar_edge", "SandBoxlet", "10ms cold-start WASM micro-sandboxes for running untrusted AI agent code", "building", True, ["Rust", "WebAssembly", "Go"], ["Technical Co-Founder (Cloud Infra)"]),
    ("claire_fe", "LocalSync DB", "CRDT offline-first sync layer from SQLite in browser to Postgres on Fly.io", "launched", True, ["TypeScript", "SQLite", "PostgreSQL", "SvelteKit"], ["Founding Distributed Systems Engineer"]),
    ("lukas_k8s", "PacketLens eBPF", "Zero-overhead Kubernetes service latency map using Linux eBPF probes", "growing", False, ["Go", "eBPF", "Kubernetes"], ["Senior Rust/eBPF Engineer"]),
    ("priya_api", "LedgerGuard", "Double-entry accounting microservice with automatic idempotency keys in Go", "launched", False, ["Go", "PostgreSQL", "Redis"], []),
    ("tomas_dev", "GitOrbit TUI", "Keyboard-driven terminal UI for managing multi-repo stacks and PR reviews", "launched", False, ["Go", "Rust", "CLI", "Git"], []),
    ("elena_ai", "EvalBench Hub", "Crowdsourced LangGraph agent benchmarks with cost-per-task leaderboards", "idea", True, ["Python", "LangGraph", "LangSmith", "TypeScript"], ["Co-Founder (Full-Stack SvelteKit)"]),
    ("kenji_db", "PgShardViz", "Visual query planner and index advisor for pgvector and partitioned tables", "building", False, ["Rust", "PostgreSQL", "pgvector", "SvelteKit"], []),
    ("zara_mob", "PairVoice AI", "Ultra-low-latency WebRTC voice coding partner for system design interviews", "building", True, ["TypeScript", "WebRTC", "Python", "Realtime AI"], ["Co-Founder (ML Audio / LLM)"]),
    ("david_ops", "TraceLite", "Self-hosted OpenTelemetry collector + UI that fits on a 512MB Fly VM", "growing", True, ["Go", "OpenTelemetry", "SvelteKit", "Docker"], ["Founding Frontend Engineer"]),
    ("maya_rust", "WasmAudio DSP", "Real-time Rust DSP audio synth compiled to WebAssembly AudioWorklets", "launched", False, ["Rust", "WebAssembly", "TypeScript"], []),
    ("leo_ai", "ResumeLint CLI", "Open-source ATS resume checker for software engineers using XYZ bullet scoring", "launched", False, ["Python", "CLI", "LangChain"], []),
    ("arjun_ml", "CodeGraph RAG", "AST-aware repository indexer feeding precise symbol graphs into coding agents", "building", True, ["Python", "Rust", "LangGraph", "pgvector"], ["Co-Founder (IDE Extensions)"]),
    ("sofia_ui", "MonoGrid Docs", "Minimalist API documentation generator tailored for Go and OpenAPI specs", "idea", True, ["SvelteKit", "TypeScript", "Go"], ["Co-Founder (Backend / OpenAPI)"]),
]


def make_opener() -> urllib.request.OpenerDirector:
    return urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))


def api_call(opener, method: str, path: str, body=None):
    data = json.dumps(body).encode() if body is not None else None
    headers = {"Content-Type": "application/json"} if body is not None else {}
    req = urllib.request.Request(API + path, data=data, headers=headers, method=method)
    with opener.open(req, timeout=15) as resp:
        return resp.status, json.loads(resp.read().decode())


def main() -> None:
    clients: dict[str, urllib.request.OpenerDirector] = {}

    for username, name, headline, loc, avail, yrs, skills in BUILDERS:
        email = f"{username}@devhub.demo"
        client = make_opener()
        try:
            api_call(client, "POST", "/api/v1/auth/register", {
                "email": email,
                "username": username,
                "display_name": name,
                "password": DEFAULT_PASSWORD,
            })
        except urllib.error.HTTPError:
            api_call(client, "POST", "/api/v1/auth/login", {"email": email, "password": DEFAULT_PASSWORD})

        api_call(client, "PATCH", "/api/v1/profile", {
            "display_name": name,
            "headline": headline,
            "bio": f"{headline}. Passionate about shipping resilient open-source developer tools and collaborating with high-agency engineers.",
            "location": loc,
            "avatar_url": "",
            "github_url": f"https://github.com/{username}",
            "linkedin_url": "",
            "website_url": "",
            "availability": avail,
            "years_experience": yrs,
            "skills": skills,
        })
        clients[username] = client

    print(f"Seeded {len(clients)} developer profiles.")

    # Create 8 public engineering CVs
    for username, name, headline, loc, _, _, skills in BUILDERS[:8]:
        client = clients[username]
        _, existing = api_call(client, "GET", "/api/v1/cvs")
        if existing.get("cvs"):
            continue
        api_call(client, "POST", "/api/v1/cvs", {
            "title": f"{name.split()[0]}'s Engineering CV",
            "template": "modern",
            "is_public": True,
            "content": {
                "full_name": name,
                "title": headline,
                "email": f"{username}@devhub.demo",
                "location": loc,
                "website": "",
                "github": f"https://github.com/{username}",
                "linkedin": "",
                "summary": f"Hands-on engineer specializing in {', '.join(skills[:4])}. Track record of shipping low-latency developer infrastructure and zero-to-one products.",
                "skills": skills,
                "experience": [{
                    "id": "exp-1",
                    "company": "ScaleTech Systems",
                    "role": "Senior Software Engineer",
                    "location": loc,
                    "start_date": "2022",
                    "end_date": "Present",
                    "highlights": [
                        f"Architected core services in {skills[0]} cutting p99 latency by 44% across 80k req/s.",
                        "Mentored 5 engineers and led zero-downtime PostgreSQL + pgvector migrations.",
                    ],
                }],
                "projects": [],
                "education": [{"id": "edu-1", "school": "Institute of Technology", "degree": "B.S. Computer Science", "period": "2016 – 2020"}],
            },
        })

    print("Seeded 8 public sample CVs.")

    # Publish 20 projects + upvotes + threaded comments
    created_slugs: list[str] = []
    for owner, title, tagline, stage, cofounder, stack, roles in PROJECTS:
        client = clients[owner]
        _, out = api_call(client, "POST", "/api/v1/projects", {
            "title": title,
            "tagline": tagline,
            "description": f"{tagline}\n\nBuilt with {', '.join(stack)}. Looking for candid architecture feedback from DevHub engineers.",
            "stage": stage,
            "looking_for_cofounder": cofounder,
            "tech_stack": stack,
            "open_roles": roles,
            "repo_url": f"https://github.com/{owner}/{title.lower().replace(' ', '-')}",
            "demo_url": "",
            "cover_image_url": "",
        })
        created_slugs.append(out["project"]["slug"])

    # Add realistic upvotes & comments
    voter_names = list(clients.keys())
    for i, slug in enumerate(created_slugs):
        for v_idx in range((i % 5) + 1):
            voter = clients[voter_names[(i + v_idx) % len(voter_names)]]
            api_call(voter, "POST", f"/api/v1/projects/{slug}/upvote")
        if i < 6:
            commenter = clients[voter_names[(i + 2) % len(voter_names)]]
            _, c1 = api_call(commenter, "POST", f"/api/v1/projects/{slug}/comments", {
                "body": "Really clean architecture! How are you handling cold-start latency in production?"
            })
            replier = clients[PROJECTS[i][0]]
            api_call(replier, "POST", f"/api/v1/projects/{slug}/comments", {
                "parent_id": c1["comment"]["id"],
                "body": "Great question — we keep connection pools warm and pre-index hot paths asynchronously."
            })

    print(f"Seeded {len(created_slugs)} projects, upvotes, and threaded comments.")


if __name__ == "__main__":
    main()
