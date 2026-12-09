import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import {
  addExperienceSchema,
  addSkillSchema,
  candidateProfileUpdateSchema,
} from "@/domain/schemas";
import { callApiGateway } from "@/server/gateway";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { addStoreResumeUpload, getStore } from "@/server/store";

function resolveCurrentCandidate() {
  const store = getStore();
  const session = getServerSession();
  const candId = session?.user?.candidateId || "cand-sokolov";
  return (
    store.candidates.find((c) => c.candidateId === candId) ?? store.candidates[0]
  );
}

export const dynamic = "force-dynamic";

export async function GET() {
  const profile = resolveCurrentCandidate();
  return NextResponse.json({ profile });
}

export async function PATCH(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const session = getServerSession();
  const profile = resolveCurrentCandidate();
  const raw = await request.json().catch(() => null);
  const parsed = candidateProfileUpdateSchema.safeParse(raw);

  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message: parsed.error.issues[0]?.message || "Проверьте поля профиля",
        },
      },
      { status: 400 }
    );
  }

  if (session?.accessToken) {
    await callApiGateway({
      method: "PATCH",
      path: `/api/v1/candidates/${profile.candidateId}`,
      accessToken: session.accessToken,
      body: {
        expectedVersion: profile.version,
        details: {
          displayName: parsed.data.displayName,
          headline: parsed.data.headline,
          location: parsed.data.location,
          about: parsed.data.about,
        },
      },
    });
  }

  profile.displayName = parsed.data.displayName;
  profile.headline = parsed.data.headline;
  profile.location = parsed.data.location;
  profile.expectedSalaryNet = parsed.data.expectedSalaryNet;
  profile.about = parsed.data.about ?? "";
  profile.searchStatus = parsed.data.searchStatus;
  profile.visibility = parsed.data.visibility;
  profile.contactVisibility = parsed.data.contactVisibility;
  profile.version += 1;
  profile.updatedAt = new Date().toISOString();

  return NextResponse.json({ profile });
}

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const profile = resolveCurrentCandidate();
  const raw = await request.json().catch(() => null);
  const action = raw?.action as string | undefined;

  if (action === "add_skill") {
    const parsed = addSkillSchema.safeParse(raw);
    if (!parsed.success) {
      return NextResponse.json(
        {
          error: {
            code: "INVALID_ARGUMENT",
            message: parsed.error.issues[0]?.message || "Проверьте поля навыка",
          },
        },
        { status: 400 }
      );
    }
    const key = parsed.data.displayName
      .toLowerCase()
      .replace(/[^a-zа-я0-9]+/gi, "-");
    const existingIdx = profile.skills.findIndex((s) => s.skillKey === key);
    const newSkill = {
      skillKey: key,
      displayName: parsed.data.displayName,
      selfAssessedLevel: parsed.data.selfAssessedLevel,
      years: parsed.data.years,
      subTags: parsed.data.subTags
        ? parsed.data.subTags.split(",").map((t) => t.trim()).filter(Boolean)
        : [],
    };
    if (existingIdx >= 0) {
      profile.skills[existingIdx] = newSkill;
    } else {
      profile.skills.push(newSkill);
    }
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  if (action === "remove_skill") {
    profile.skills = profile.skills.filter((s) => s.skillKey !== raw?.skillKey);
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  if (action === "add_experience") {
    const parsed = addExperienceSchema.safeParse(raw);
    if (!parsed.success) {
      return NextResponse.json(
        {
          error: {
            code: "INVALID_ARGUMENT",
            message: parsed.error.issues[0]?.message || "Проверьте поля опыта работы",
          },
        },
        { status: 400 }
      );
    }
    profile.experiences.unshift({
      experienceId: `exp-${crypto.randomUUID().slice(0, 8)}`,
      title: parsed.data.title,
      companyName: parsed.data.companyName,
      description: parsed.data.description,
      startedOn: { year: parsed.data.startYear, month: 1, day: 1 },
      endedOn: parsed.data.endYear
        ? { year: parsed.data.endYear, month: 12, day: 31 }
        : undefined,
      tags: parsed.data.tags
        ? parsed.data.tags.split(",").map((t) => t.trim()).filter(Boolean)
        : [],
      version: 1,
    });
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  if (action === "upload_resume") {
    const res = addStoreResumeUpload({
      candidateId: profile.candidateId,
      filename: String(raw?.filename || "Resume.pdf"),
      mimeType: String(raw?.mimeType || "application/pdf"),
      sizeBytes: Number(raw?.sizeBytes || 512000),
    });
    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "INVALID_FILE", message: res.error } },
        { status: 400 }
      );
    }
    return NextResponse.json({
      profile,
      resume: res.resume,
      presignedUploadSimulated: true,
    });
  }

  if (action === "set_primary_resume") {
    for (const r of profile.resumes) {
      r.isPrimary = r.resumeId === raw?.resumeId;
    }
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  if (action === "delete_resume") {
    profile.resumes = profile.resumes.filter((r) => r.resumeId !== raw?.resumeId);
    if (profile.resumes.length > 0 && !profile.resumes.some((r) => r.isPrimary)) {
      profile.resumes[0].isPrimary = true;
    }
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  return NextResponse.json(
    { error: { code: "UNKNOWN_ACTION", message: "Неизвестная операция профиля" } },
    { status: 400 }
  );
}
