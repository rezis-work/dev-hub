from __future__ import annotations

from pydantic import BaseModel, Field


class CVExperience(BaseModel):
    id: str = ""
    company: str = ""
    role: str = ""
    location: str = ""
    start_date: str = ""
    end_date: str = ""
    highlights: list[str] = Field(default_factory=list)


class CVProject(BaseModel):
    id: str = ""
    name: str = ""
    url: str = ""
    tech: list[str] = Field(default_factory=list)
    description: str = ""


class CVEducation(BaseModel):
    id: str = ""
    school: str = ""
    degree: str = ""
    period: str = ""


class CVContent(BaseModel):
    full_name: str = ""
    title: str = ""
    email: str = ""
    location: str = ""
    website: str = ""
    github: str = ""
    linkedin: str = ""
    summary: str = ""
    skills: list[str] = Field(default_factory=list)
    experience: list[CVExperience] = Field(default_factory=list)
    projects: list[CVProject] = Field(default_factory=list)
    education: list[CVEducation] = Field(default_factory=list)


class EnhanceBulletRequest(BaseModel):
    bullet: str = Field(min_length=3, max_length=600)
    role: str = ""
    company: str = ""
    tech_stack: list[str] = Field(default_factory=list)


class BulletVariant(BaseModel):
    style: str
    text: str
    rationale: str


class EnhanceBulletResponse(BaseModel):
    critique: str
    variants: list[BulletVariant]
    provider: str


class TailorCVRequest(BaseModel):
    cv: CVContent
    job_description: str = Field(min_length=20, max_length=8000)
    target_role: str = ""


class TailorBulletSuggestion(BaseModel):
    company: str
    original: str
    suggested: str
    reason: str


class TailorCVResponse(BaseModel):
    match_score: int = Field(ge=0, le=100)
    matched_skills: list[str]
    missing_skills: list[str]
    tailored_summary: str
    bullet_suggestions: list[TailorBulletSuggestion]
    advice: list[str]
    provider: str


class BootstrapCVRequest(BaseModel):
    raw_text: str = Field(min_length=20, max_length=12000)


class BootstrapCVResponse(BaseModel):
    cv: CVContent
    notes: str
    provider: str


class FetchJobRequest(BaseModel):
    url: str = Field(min_length=8, max_length=2048)


class FetchJobResponse(BaseModel):
    ok: bool
    url: str
    company: str = ""
    role: str = ""
    description: str = ""
    source: str = ""
    fallback_needed: bool = False
    reason: str = ""


class AssistCVRequest(BaseModel):
    instruction: str = Field(min_length=5, max_length=8000)
    current_cv: CVContent | None = None
    profile_context: str = Field(default="", max_length=6000)
    section: str = Field(default="", max_length=32)  # "" | summary | skills | experience | projects | education


class AssistCVResponse(BaseModel):
    cv: CVContent
    suggested_title: str = ""
    changes_summary: list[str] = Field(default_factory=list)
    provider: str


class GenerateTailoredCVRequest(BaseModel):
    master_cv: CVContent
    job_description: str = Field(min_length=20, max_length=12000)
    target_company: str = Field(default="", max_length=120)
    target_role: str = Field(default="", max_length=140)
    instructions: str = Field(default="", max_length=2000)


class GenerateTailoredCVResponse(BaseModel):
    cv: CVContent
    suggested_title: str
    target_company: str
    target_role: str
    match_score: int = Field(ge=0, le=100)
    matched_skills: list[str] = Field(default_factory=list)
    missing_skills: list[str] = Field(default_factory=list)
    key_changes: list[str] = Field(default_factory=list)
    advice: list[str] = Field(default_factory=list)
    cover_pitch: str = ""
    provider: str
