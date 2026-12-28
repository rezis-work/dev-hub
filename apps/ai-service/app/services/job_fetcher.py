from __future__ import annotations

import asyncio
import html
import ipaddress
import json
import re
import socket
from html.parser import HTMLParser
from urllib.parse import urljoin, urlparse

import httpx

from app.schemas.cv import FetchJobResponse

MAX_HTML_BYTES = 1_500_000
MAX_REDIRECTS = 4
MIN_JOB_TEXT_LEN = 120
MAX_DESCRIPTION_LEN = 12_000

BLOCKED_HOST_SUFFIXES = (".internal", ".local", ".localhost", ".lan", ".home", ".arpa")

BOT_WALL_MARKERS = (
    "just a moment...",
    "attention required! | cloudflare",
    "verify you are human",
    "enable javascript and cookies to continue",
    "checking your browser before accessing",
    "please verify you are a human",
    "access denied",
    "sign in to view this job",
    "join linkedin to see",
    "authwall",
)


def _is_public_ip(ip_str: str) -> bool:
    try:
        ip = ipaddress.ip_address(ip_str)
    except ValueError:
        return False
    # Reject private, loopback, link-local, multicast, reserved, unspecified, and Fly 6PN (fdaa::/16)
    if (
        ip.is_private
        or ip.is_loopback
        or ip.is_link_local
        or ip.is_multicast
        or ip.is_reserved
        or ip.is_unspecified
    ):
        return False
    return True


async def validate_public_url(raw_url: str) -> tuple[bool, str]:
    url = raw_url.strip()
    try:
        parsed = urlparse(url)
    except Exception:
        return False, "Invalid URL format."

    if parsed.scheme not in ("http", "https"):
        return False, "Only http:// and https:// URLs are supported."
    if not parsed.hostname:
        return False, "URL is missing a hostname."
    if parsed.username or parsed.password:
        return False, "URLs with embedded credentials are not allowed."

    host = parsed.hostname.lower().rstrip(".")
    if host in ("localhost", "0.0.0.0") or any(host.endswith(s) for s in BLOCKED_HOST_SUFFIXES):
        return False, "Private or internal hostnames cannot be fetched."

    # Check if host is a literal IP
    try:
        ipaddress.ip_address(host)
        if not _is_public_ip(host):
            return False, "Private or loopback IP addresses cannot be fetched."
        return True, ""
    except ValueError:
        pass

    # Resolve DNS and verify every resolved IP is public
    loop = asyncio.get_running_loop()
    try:
        infos = await loop.getaddrinfo(host, parsed.port or (443 if parsed.scheme == "https" else 80))
    except socket.gaierror:
        return False, "Could not resolve that domain name."
    except Exception:
        return False, "Could not verify hostname."

    if not infos:
        return False, "Domain resolved to no IP addresses."

    for info in infos:
        sockaddr = info[4]
        ip_str = sockaddr[0]
        if not _is_public_ip(ip_str):
            return False, "Destination resolves to a non-public IP address."

    return True, ""


class _ReadableHTMLParser(HTMLParser):
    """Lightweight HTML extractor for readable job posting content, JSON-LD, and metadata."""

    SKIP_TAGS = {"script", "style", "noscript", "svg", "iframe", "nav", "footer", "header"}
    BLOCK_TAGS = {
        "p",
        "div",
        "section",
        "article",
        "main",
        "h1",
        "h2",
        "h3",
        "h4",
        "li",
        "br",
        "tr",
        "dt",
        "dd",
    }

    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.skip_depth = 0
        self.in_jsonld = False
        self.in_title = False
        self.in_h1 = False
        self.jsonld_chunks: list[str] = []
        self._current_jsonld: list[str] = []
        self.title_parts: list[str] = []
        self.h1_parts: list[str] = []
        self.meta: dict[str, str] = {}
        self.text_parts: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        t = tag.lower()
        attr_map = {k.lower(): (v or "") for k, v in attrs}

        if t == "script":
            script_type = attr_map.get("type", "").lower()
            if "ld+json" in script_type:
                self.in_jsonld = True
                self._current_jsonld = []
            else:
                self.skip_depth += 1
            return

        if t in self.SKIP_TAGS:
            self.skip_depth += 1
            return

        if t == "meta":
            key = (attr_map.get("property") or attr_map.get("name") or "").lower().strip()
            val = attr_map.get("content", "").strip()
            if key and val and key not in self.meta:
                self.meta[key] = val
            return

        if t == "title":
            self.in_title = True
            return

        if self.skip_depth > 0:
            return

        if t == "h1" and not self.h1_parts:
            self.in_h1 = True
        if t == "li":
            self.text_parts.append("\n- ")
        elif t in self.BLOCK_TAGS:
            self.text_parts.append("\n")

    def handle_endtag(self, tag: str) -> None:
        t = tag.lower()
        if t == "script":
            if self.in_jsonld:
                self.in_jsonld = False
                joined = "".join(self._current_jsonld).strip()
                if joined:
                    self.jsonld_chunks.append(joined)
                self._current_jsonld = []
            elif self.skip_depth > 0:
                self.skip_depth -= 1
            return

        if t in self.SKIP_TAGS:
            if self.skip_depth > 0:
                self.skip_depth -= 1
            return

        if t == "title":
            self.in_title = False
            return
        if t == "h1":
            self.in_h1 = False
        if self.skip_depth == 0 and t in self.BLOCK_TAGS:
            self.text_parts.append("\n")

    def handle_data(self, data: str) -> None:
        if self.in_jsonld:
            self._current_jsonld.append(data)
            return
        if self.in_title:
            self.title_parts.append(data)
            return
        if self.skip_depth > 0:
            return
        if self.in_h1:
            self.h1_parts.append(data)
        self.text_parts.append(data)


def _strip_html_fragment(fragment: str) -> str:
    if not fragment:
        return ""
    unescaped = html.unescape(fragment)
    if "<" not in unescaped:
        return _clean_whitespace(unescaped)
    parser = _ReadableHTMLParser()
    parser.feed(unescaped)
    return _clean_whitespace("".join(parser.text_parts))


def _clean_whitespace(text: str) -> str:
    lines = [re.sub(r"[ \t]+", " ", ln).strip() for ln in text.splitlines()]
    compact: list[str] = []
    blank_run = 0
    for ln in lines:
        if not ln:
            blank_run += 1
            if blank_run <= 1 and compact:
                compact.append("")
        else:
            blank_run = 0
            compact.append(ln)
    return "\n".join(compact).strip()


def _find_job_posting_jsonld(chunks: list[str]) -> dict | None:
    def walk(node: object) -> dict | None:
        if isinstance(node, dict):
            node_type = node.get("@type")
            if node_type == "JobPosting" or (
                isinstance(node_type, list) and "JobPosting" in node_type
            ):
                return node
            graph = node.get("@graph")
            if graph is not None:
                found = walk(graph)
                if found:
                    return found
        elif isinstance(node, list):
            for item in node:
                found = walk(item)
                if found:
                    return found
        return None

    for raw in chunks:
        try:
            data = json.loads(raw)
        except Exception:
            continue
        found = walk(data)
        if found:
            return found
    return None


def _split_role_and_company(raw_title: str, site_name: str = "") -> tuple[str, str]:
    title = re.sub(r"\s+", " ", raw_title or "").strip()
    company = re.sub(r"\s+", " ", site_name or "").strip()
    if not title:
        return "", company

    # Common ATS title patterns: "Senior Go Engineer at Stripe", "Backend Engineer - Acme | Careers"
    at_match = re.match(r"^(.+?)\s+(?:at|@)\s+([^|\-–—]+)", title, re.IGNORECASE)
    if at_match:
        return at_match.group(1).strip(), at_match.group(2).strip()

    parts = [p.strip() for p in re.split(r"\s+[|\-–—]\s+", title) if p.strip()]
    if len(parts) >= 2:
        role = parts[0]
        if not company:
            candidate = parts[1]
            if candidate.lower() not in ("careers", "jobs", "apply", "greenhouse", "lever", "ashby"):
                company = candidate
        return role, company

    return title, company


def extract_job_from_html(url: str, html_text: str) -> FetchJobResponse:
    lower_sample = html_text[:20_000].lower()
    for marker in BOT_WALL_MARKERS:
        if marker in lower_sample:
            return FetchJobResponse(
                ok=False,
                url=url,
                fallback_needed=True,
                reason="This job site blocks automated reading or requires signing in. Paste the job description below instead!",
            )

    parser = _ReadableHTMLParser()
    parser.feed(html_text)

    # 1. Prefer structured schema.org JobPosting JSON-LD (Greenhouse, Lever, Ashby, Workable, etc.)
    jp = _find_job_posting_jsonld(parser.jsonld_chunks)
    if jp:
        role = str(jp.get("title") or "").strip()
        org = jp.get("hiringOrganization")
        company = ""
        if isinstance(org, dict):
            company = str(org.get("name") or "").strip()
        elif isinstance(org, str):
            company = org.strip()

        raw_desc = str(jp.get("description") or "")
        desc = _strip_html_fragment(raw_desc)
        if len(desc) >= MIN_JOB_TEXT_LEN:
            if not company:
                _, company = _split_role_and_company(
                    "".join(parser.title_parts), parser.meta.get("og:site_name", "")
                )
            return FetchJobResponse(
                ok=True,
                url=url,
                company=company[:120],
                role=role[:140],
                description=desc[:MAX_DESCRIPTION_LEN],
                source="jsonld",
                fallback_needed=False,
            )

    # 2. Fallback to readable page text + metadata
    raw_title = (
        parser.meta.get("og:title")
        or "".join(parser.h1_parts).strip()
        or "".join(parser.title_parts).strip()
    )
    site_name = parser.meta.get("og:site_name", "")
    role, company = _split_role_and_company(raw_title, site_name)
    if not company:
        host = (urlparse(url).hostname or "").lower()
        host = re.sub(r"^(www|jobs|careers|boards|apply)\.", "", host)
        base = host.split(".")[0] if host else ""
        if base and base not in ("greenhouse", "lever", "ashbyhq", "workable", "linkedin", "indeed"):
            company = base.replace("-", " ").title()

    body_text = _clean_whitespace("".join(parser.text_parts))
    if len(body_text) < MIN_JOB_TEXT_LEN:
        og_desc = parser.meta.get("og:description") or parser.meta.get("description") or ""
        if len(og_desc) >= MIN_JOB_TEXT_LEN:
            body_text = _clean_whitespace(og_desc)

    if len(body_text) < MIN_JOB_TEXT_LEN:
        return FetchJobResponse(
            ok=False,
            url=url,
            company=company[:120],
            role=role[:140],
            fallback_needed=True,
            reason="This page loads its job description dynamically or requires sign-in. Copy and paste the job description below!",
        )

    return FetchJobResponse(
        ok=True,
        url=url,
        company=company[:120],
        role=role[:140],
        description=body_text[:MAX_DESCRIPTION_LEN],
        source="html",
        fallback_needed=False,
    )


async def fetch_job_posting(raw_url: str) -> FetchJobResponse:
    current_url = raw_url.strip()
    ok, err = await validate_public_url(current_url)
    if not ok:
        return FetchJobResponse(
            ok=False,
            url=current_url,
            fallback_needed=True,
            reason=f"{err} You can paste the job description directly below.",
        )

    headers = {
        "User-Agent": (
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) "
            "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
        ),
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Accept-Language": "en-US,en;q=0.9",
    }

    try:
        async with httpx.AsyncClient(
            timeout=httpx.Timeout(10.0, connect=5.0),
            follow_redirects=False,
            headers=headers,
        ) as client:
            resp: httpx.Response | None = None
            for _ in range(MAX_REDIRECTS + 1):
                resp = await client.get(current_url)
                if resp.status_code in (301, 302, 303, 307, 308):
                    location = resp.headers.get("location", "").strip()
                    if not location:
                        break
                    next_url = urljoin(current_url, location)
                    valid, reason = await validate_public_url(next_url)
                    if not valid:
                        return FetchJobResponse(
                            ok=False,
                            url=current_url,
                            fallback_needed=True,
                            reason=f"Redirect blocked ({reason}). Paste the job description below instead.",
                        )
                    current_url = next_url
                    continue
                break

            if resp is None:
                return FetchJobResponse(
                    ok=False,
                    url=current_url,
                    fallback_needed=True,
                    reason="No response received from that URL. Paste the job description below instead.",
                )

            if resp.status_code in (401, 403, 429):
                return FetchJobResponse(
                    ok=False,
                    url=current_url,
                    fallback_needed=True,
                    reason=f"That job board blocked automated reading (HTTP {resp.status_code}). Just copy & paste the job description below!",
                )
            if resp.status_code >= 400:
                return FetchJobResponse(
                    ok=False,
                    url=current_url,
                    fallback_needed=True,
                    reason=f"Could not open that job URL (HTTP {resp.status_code}). Paste the job description below instead.",
                )

            ctype = resp.headers.get("content-type", "").lower()
            if ctype and not any(t in ctype for t in ("text/html", "text/plain", "application/xhtml", "application/json")):
                return FetchJobResponse(
                    ok=False,
                    url=current_url,
                    fallback_needed=True,
                    reason="That URL does not point to a readable web page. Paste the job description below instead.",
                )

            raw_bytes = resp.content[:MAX_HTML_BYTES]
            text = raw_bytes.decode(resp.encoding or "utf-8", errors="replace")

            if "text/plain" in ctype:
                cleaned = _clean_whitespace(text)
                if len(cleaned) < MIN_JOB_TEXT_LEN:
                    return FetchJobResponse(
                        ok=False,
                        url=current_url,
                        fallback_needed=True,
                        reason="That page had too little text. Paste the job description below instead.",
                    )
                return FetchJobResponse(
                    ok=True,
                    url=current_url,
                    description=cleaned[:MAX_DESCRIPTION_LEN],
                    source="text",
                    fallback_needed=False,
                )

            return extract_job_from_html(current_url, text)
    except httpx.TimeoutException:
        return FetchJobResponse(
            ok=False,
            url=current_url,
            fallback_needed=True,
            reason="Timed out waiting for that job page. Paste the job description below instead!",
        )
    except Exception:
        return FetchJobResponse(
            ok=False,
            url=current_url,
            fallback_needed=True,
            reason="Couldn't fetch that URL directly. Copy & paste the job description below!",
        )
