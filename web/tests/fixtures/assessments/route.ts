
import { denied, applicationIds } from "../access";
import { z } from "zod";
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "../session";
import { getStore } from "../store";

import type {
  CandidateAssessmentAssignment,
  EvaluationChecklistTemplate,
} from "@/domain/types";
function publicAssessment(a: CandidateAssessmentAssignment) {
  return {
    ...a,
    questions: a.questions.map(({ correctIndex: _answer, ...q }) => q),
  };
}
export const dynamic = "force-dynamic";

async function handleGET() {
  const store = getStore();
  const user = getServerSession()?.user;
  if (!user) return denied();
  const ids = applicationIds(user);
  return NextResponse.json({
    assessments: store.assessments
      .filter((a) => ids.has(a.applicationId))
      .map(publicAssessment),
    checklists: store.checklists.filter((c) => c.companyId === user.companyId),
  });
}

async function handlePOST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const raw = await request.json().catch(() => ({}));

  if (raw?.action === "create_checklist") {
    const actor = session?.user;
    if (actor?.role !== "HIRING_MANAGER" || !actor.companyId) return denied();
    const parsed = z
      .object({
        title: z.string().trim().min(3).max(180),
        taskTitle: z.string().trim().min(3).max(400),
        criteria: z.array(z.string().trim().min(2).max(220)).min(1).max(20),
        scoringStrategy: z.enum(["STRICT_AUTO", "WEIGHTED", "RUBRIC"]),
        passingScore: z.number().int().min(1).max(100),
        quiz: z
          .array(
            z
              .object({
                prompt: z.string().trim().min(3).max(400),
                options: z
                  .array(z.string().trim().min(1).max(200))
                  .min(2)
                  .max(8),
                correctIndex: z.number().int().nonnegative(),
              })
              .refine((q) => q.correctIndex < q.options.length),
          )
          .max(30)
          .optional(),
      })
      .safeParse(raw);
    if (!parsed.success)
      return denied(
        "Заполните название, задание, критерии и проверьте проходной балл",
        400,
      );
    const input = parsed.data;
    const autoWeightPercent =
      input.scoringStrategy === "RUBRIC"
        ? 0
        : input.scoringStrategy === "STRICT_AUTO"
          ? 100
          : 40;
    const created: EvaluationChecklistTemplate = {
      companyId: actor.companyId,
      checklistId: crypto.randomUUID(),
      title: input.title,
      taskTitle: input.taskTitle,
      department: actor.department ?? "Отдел подбора",
      seniority: "SENIORITY_LEVEL_SENIOR",
      scoringStrategy: input.scoringStrategy,
      passingScore: input.passingScore,
      autoWeightPercent,
      manualWeightPercent: 100 - autoWeightPercent,
      criteria: input.criteria.map((title, i) => ({
        id: crypto.randomUUID(),
        title: i + 1 + ". " + title,
        description: title,
        weight: 1,
      })),
      quiz: input.quiz?.length
        ? input.quiz.map((q) => ({ ...q, id: crypto.randomUUID() }))
        : undefined,
      taskType:
        input.scoringStrategy === "RUBRIC" ? "PRACTICAL_CODE" : "LIVE_CODING",
      timeLimitMinutes: 45,
      updatedAt: new Date().toISOString(),
    };
    store.checklists.unshift(created);
    store.auditEvents.unshift({
      companyId: actor.companyId,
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
      { status: 404 },
    );
  }

  if (
    session?.user.role !== "CANDIDATE" ||
    !applicationIds(session.user).has(target.applicationId)
  )
    return denied();
  if (target.status === "EVALUATED")
    return denied("Ответы уже отправлены", 409);
  if (
    !target.questions.every(
      (q) =>
        Number.isInteger(raw?.answers?.[q.id]) &&
        raw.answers[q.id] >= 0 &&
        raw.answers[q.id] < q.options.length,
    )
  )
    return denied("Ответьте на все вопросы", 400);
  if (Date.parse(target.dueAt) < Date.now())
    return denied("Срок сдачи истёк", 409);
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
    (correct / Math.max(1, target.questions.length)) * 100,
  );
  target.status = "EVALUATED";
  const app = store.applications.find(
    (a) => a.applicationId === target.applicationId,
  );
  if (app)
    store.notifications.unshift({
      id: crypto.randomUUID(),
      companyId: app.companyId,
      recipientRole: "RECRUITER",
      category: "APPLICATION",
      title: "Тест проверен",
      body: app.candidateName + " • " + target.finalScore + "/100",
      href: "/recruiter/pipeline",
      read: false,
      createdAt: new Date().toISOString(),
    });

  return NextResponse.json({ assessment: publicAssessment(target) });
}

export const GET = handleGET;

export const POST = handlePOST;
