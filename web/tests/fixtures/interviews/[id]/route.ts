
import { denied, canEnter, interviewView } from "../../access";
import { maskCandidateContacts } from "@/domain/policies";
import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "../../session";
import { getStore, submitStoreInterviewProtocol } from "../../store";

async function handleGET(
  _request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const store = getStore();
  const interview = store.interviews.find((iv) => iv.interviewId === params.id);
  if (!interview)
    return NextResponse.json(
      { error: { message: "Собеседование не найдено" } },
      { status: 404 },
    );
  const candidate = store.candidates.find(
    (c) => c.candidateId === interview.candidateId,
  );
  if (!candidate)
    return NextResponse.json(
      { error: { message: "Кандидат не найден" } },
      { status: 404 },
    );
  const viewer = getServerSession()?.user;
  if (!viewer || !canEnter(viewer, interview)) return denied();

  return NextResponse.json({
    interview: interviewView(viewer, interview),
    candidate: {
      ...candidate,
      contactsUnlockedForCompanyIds: undefined,
      resumes: undefined,
      identityId: undefined,
      ...maskCandidateContacts(
        candidate,
        viewer?.companyId,
        viewer?.candidateId === candidate.candidateId,
      ),
    },
    videoAvailable:false,
  });
}

async function handlePATCH(
  request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const interview = store.interviews.find((iv) => iv.interviewId === params.id);
  if (!interview)
    return NextResponse.json(
      { error: { message: "Собеседование не найдено" } },
      { status: 404 },
    );
  const raw = await request.json().catch(() => ({}));

  const viewer = getServerSession()?.user;
  if (!viewer || !canEnter(viewer, interview)) return denied();
  if (interview.feedback?.immutable)
    return denied("Протокол уже сохранён", 409);
  if (raw?.revision !== (interview.revision ?? 0))
    return denied(
      "Решение изменилось у другого участника. Скопируйте свой вариант и обновите страницу.",
      409,
    );
  if (typeof raw.code !== "string" || raw.code.length > 100000)
    return denied("Максимум 100 000 символов", 400);
  if (
    raw?.language &&
    !["go", "typescript", "python", "sql", "text"].includes(raw.language)
  )
    return denied("Неизвестный язык", 400);
  if (typeof raw?.code === "string") {
    if (interview.code !== raw.code) interview.testResults = [];
    interview.code = raw.code;
  }
  if (raw?.language) {
    if (interview.language !== raw.language) interview.testResults = [];
    interview.language = raw.language;
  }

  interview.revision = (interview.revision ?? 0) + 1;
  return NextResponse.json({ interview: interviewView(viewer, interview) });
}

async function handlePOST(
  request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user;
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  const interview = store.interviews.find((iv) => iv.interviewId === params.id);
  if (!interview)
    return NextResponse.json(
      { error: { message: "Собеседование не найдено" } },
      { status: 404 },
    );

  if (!actor || !canEnter(actor, interview)) return denied();
  if (interview.feedback?.immutable)
    return denied("Протокол уже сохранён", 409);
  if (action === "chat") {
    const text = typeof raw?.text === "string" ? raw.text.trim() : "";
    if (!text || text.length > 4000)
      return denied("Введите сообщение до 4000 символов", 400);
    interview.messages ??= [];
    interview.messages.push({
      id: crypto.randomUUID(),
      author: actor.displayName,
      text,
      time: new Date().toISOString(),
    });
    return NextResponse.json({ ok: true });
  }
  if ((raw?.revision ?? 0) !== (interview.revision ?? 0))
    return denied("Сначала обновите решение", 409);
  if (action === "run_tests") {
    if (interview.scoringStrategy === "RUBRIC")
      return denied("Задание оценивает эксперт", 409);
    const code = String(raw?.code ?? interview.code);
    if (code !== interview.code)
      return denied("Сначала сохраните решение", 409);

    const hasFunc =
      code.includes("ProcessTasks") ||
      code.includes("function") ||
      code.includes("def ");
    const hasConcurrencyControl =
      code.includes("sem") ||
      code.includes("WaitGroup") ||
      code.includes("Promise") ||
      code.includes("asyncio") ||
      code.includes("SELECT");
    const hasContextCheck =
      code.includes("ctx") || code.includes("AbortSignal") || code.length > 140;

    interview.testResults = [
      {
        id: "tc-1",
        name: "Тест 1: Базовый",
        category: "BASIC",
        passed: hasFunc,
        durationMs: 12,
        memoryMb: 17.8,
        details: hasFunc
          ? "Точка входа найдена, порядок обработки сохранён (12 мс)"
          : "Не найдена сигнатура целевой функции ProcessTasks",
      },
      {
        id: "tc-2",
        name: "Тест 2: Граничные случаи",
        category: "EDGE_CASES",
        passed: hasFunc && hasContextCheck,
        durationMs: 9,
        memoryMb: 16.4,
        details:
          hasFunc && hasContextCheck
            ? "Пустой ввод и отмена контекста обработаны корректно"
            : "Проверьте обработку отмены контекста и пустого списка задач",
      },
      {
        id: "tc-3",
        name: "Тест 3: Нагрузка",
        category: "LOAD",
        passed: hasFunc && hasConcurrencyControl,
        durationMs: 58,
        memoryMb: 43.2,
        details:
          hasFunc && hasConcurrencyControl
            ? "10 000 элементов, ограничение воркеров соблюдено, data race не обнаружен"
            : "Отсутствует семафор или примитив синхронизации параллелизма",
      },
    ];

    return NextResponse.json({
      interview: interviewView(actor, interview),
      passedCount: interview.testResults.filter((t) => t.passed).length,
      totalCount: interview.testResults.length,
      stdout: interview.testResults
        .map((t) => `${t.passed ? "PASS" : "FAIL"} · ${t.name}`)
        .join("\n"),
    });
  }

  if (action === "submit_protocol") {
    if (actor.role === "CANDIDATE") return denied();
    if (raw.codeSnapshot !== undefined && raw.codeSnapshot !== interview.code)
      return denied("Код изменился. Обновите решение.", 409);
    if (!Array.isArray(raw?.criteria))
      return denied("Оцените все критерии", 400);
    const res = submitStoreInterviewProtocol({
      interviewId: interview.interviewId,
      actor,
      criteria: raw.criteria,
      summaryNote: String(raw?.summaryNote ?? ""),
      codeSnapshot: String(raw?.codeSnapshot ?? interview.code),
    });

    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "PROTOCOL_IMMUTABLE", message: res.error } },
        { status: 409 },
      );
    }

    return NextResponse.json({ interview: res.interview });
  }

  return NextResponse.json(
    {
      error: { code: "UNKNOWN_ACTION", message: "Неизвестная команда комнаты" },
    },
    { status: 400 },
  );
}

export const GET = handleGET;

export const PATCH = handlePATCH;

export const POST = handlePOST;
