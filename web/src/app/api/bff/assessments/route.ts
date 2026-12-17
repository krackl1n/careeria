import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { getPersonaUser, getStore } from "@/server/store";

export const dynamic = "force-dynamic";

export async function GET() {
  const store = getStore();
  return NextResponse.json({
    assessments: store.assessments,
    checklists: store.checklists,
  });
}

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const raw = await request.json().catch(() => ({}));

  if (raw?.action === "create_checklist") {
    const actor = session?.user ?? getPersonaUser("HIRING_MANAGER");
    const created = {
      checklistId: `chk-${crypto.randomUUID().slice(0, 8)}`,
      title: String(raw?.title || "Новый эталонный чек-лист оценки"),
      department: String(raw?.department || "Отдел платформы"),
      seniority: (raw?.seniority || "SENIORITY_LEVEL_SENIOR") as
        | "SENIORITY_LEVEL_JUNIOR"
        | "SENIORITY_LEVEL_MIDDLE"
        | "SENIORITY_LEVEL_SENIOR"
        | "SENIORITY_LEVEL_LEAD",
      scoringStrategy: (raw?.scoringStrategy || "WEIGHTED") as
        | "STRICT_AUTO"
        | "WEIGHTED"
        | "RUBRIC",
      autoWeightPercent: 40,
      manualWeightPercent: 60,
      passingScore: Number(raw?.passingScore || 75),
      criteria: [
        {
          id: `c-${crypto.randomUUID().slice(0, 6)}`,
          title: "1. Архитектура и алгоритмы",
          description: "Структура решения и вычислительная сложность",
          weight: 1,
        },
        {
          id: `c-${crypto.randomUUID().slice(0, 6)}`,
          title: "2. Чистота кода и обработка ошибок",
          description: "Читаемость, покрытие граничных сценариев",
          weight: 1,
        },
      ],
      taskTitle: String(raw?.taskTitle || "Практическая задача Live Coding"),
      taskType: "LIVE_CODING" as const,
      timeLimitMinutes: 45,
      updatedAt: new Date().toISOString(),
    };
    store.checklists.unshift(created);
    store.auditEvents.unshift({
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "APPROVAL",
      badgeLabel: "Чек-лист",
      summary: `${actor.displayName} утвердил новый эталонный чек-лист «${created.title}»`,
      occurredAt: "Только что",
    });
    return NextResponse.json({ checklist: created }, { status: 201 });
  }

  // Submit candidate quiz answers
  const target = store.assessments.find((a) => a.sessionId === raw?.sessionId);
  if (!target) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Тестовая сессия не найдена" } },
      { status: 404 }
    );
  }

  const answers = (raw?.answers || {}) as Record<string, number>;
  let correct = 0;
  for (const q of target.questions) {
    if (typeof answers[q.id] === "number") {
      q.selectedIndex = answers[q.id];
    }
    if (q.selectedIndex === q.correctIndex) {
      correct += 1;
    }
  }

  target.finalScore = Math.round(
    (correct / Math.max(1, target.questions.length)) * 100
  );
  target.status = "EVALUATED";

  return NextResponse.json({ assessment: target });
}
