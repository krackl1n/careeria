
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import {
  addExperienceSchema,
  addSkillSchema,
  candidateProfileUpdateSchema,
} from "@/domain/schemas";
import { callApiGateway } from "@/server/gateway";
import { getServerSession, verifyCsrfRequest } from "../../session";
import { addStoreResumeUpload, getStore } from "../../store";

function resolveCurrentCandidate() {
  const store = getStore();
  const session = getServerSession();
  if (session?.user.role !== "CANDIDATE") return;
  return store.candidates.find(
    (c) => c.candidateId === session.user.candidateId,
  );
}

function profileDenied() {
  return NextResponse.json(
    {
      error: {
        code: "PERMISSION_DENIED",
        message: "Профиль кандидата недоступен",
      },
    },
    { status: 403 },
  );
}

export const dynamic = "force-dynamic";

async function handleGET() {
  const profile = resolveCurrentCandidate();
  if (!profile) return profileDenied();
  return NextResponse.json({ profile });
}

async function handlePATCH(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const session = getServerSession();
  const profile = resolveCurrentCandidate();
  if (!profile) return profileDenied();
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
      { status: 400 },
    );
  }

  if (session?.accessToken) {
    const forwarded = await callApiGateway({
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
    if (!forwarded.ok)
      return NextResponse.json(
        {
          error: {
            message: forwarded.errorMessage || "Сервис не подтвердил изменение",
          },
        },
        { status: forwarded.status >= 400 ? forwarded.status : 502 },
      );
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

async function handlePOST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const profile = resolveCurrentCandidate();
  if (!profile) return profileDenied();
  if (request.headers.get("content-type")?.startsWith("multipart/form-data")) {
    const max = 50 * 1024 * 1024;
    if (Number(request.headers.get("content-length")) > max + 65536)
      return NextResponse.json(
        { error: { message: "Лимит файла 50 МБ" } },
        { status: 413 },
      );
    const file = (await request.formData().catch(() => null))?.get("file");
    if (!file || typeof file === "string" || !file.size || file.size > max)
      return NextResponse.json(
        { error: { message: "Выберите файл до 50 МБ" } },
        { status: 400 },
      );
    const res = addStoreResumeUpload({
      candidateId: profile.candidateId,
      filename: file.name,
      mimeType: file.type,
      sizeBytes: file.size,
      content: Buffer.from(await file.arrayBuffer()),
    });
    if (!res.ok)
      return NextResponse.json(
        { error: { message: res.error } },
        { status: 400 },
      );
    return NextResponse.json({ profile, resume: res.resume }, { status: 201 });
  }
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
        { status: 400 },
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
        ? parsed.data.subTags
            .split(",")
            .map((t) => t.trim())
            .filter(Boolean)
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
            message:
              parsed.error.issues[0]?.message || "Проверьте поля опыта работы",
          },
        },
        { status: 400 },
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
        ? parsed.data.tags
            .split(",")
            .map((t) => t.trim())
            .filter(Boolean)
        : [],
      version: 1,
    });
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  if (
    ["set_primary_resume", "delete_resume"].includes(action ?? "") &&
    !profile.resumes.some((r) => r.resumeId === raw?.resumeId)
  )
    return NextResponse.json(
      { error: { message: "Резюме не найдено" } },
      { status: 404 },
    );
  if (action === "set_primary_resume") {
    for (const r of profile.resumes) {
      r.isPrimary = r.resumeId === raw?.resumeId;
    }
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  if (action === "delete_resume") {
    getStore().files?.delete(raw.resumeId);
    getStore().objects?.delete(raw.resumeId);
    profile.resumes = profile.resumes.filter(
      (r) => r.resumeId !== raw?.resumeId,
    );
    if (
      profile.resumes.length > 0 &&
      !profile.resumes.some((r) => r.isPrimary)
    ) {
      profile.resumes[0].isPrimary = true;
    }
    profile.version += 1;
    return NextResponse.json({ profile });
  }

  return NextResponse.json(
    {
      error: {
        code: "UNKNOWN_ACTION",
        message: "Неизвестная операция профиля",
      },
    },
    { status: 400 },
  );
}

export const GET = handleGET;

export const PATCH = handlePATCH;

export const POST = handlePOST;
