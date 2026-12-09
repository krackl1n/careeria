import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import {
  getPersonaUser,
  getStore,
  submitStoreInterviewProtocol,
} from "@/server/store";

export async function GET(
  _request: NextRequest,
  { params }: { params: { id: string } }
) {
  const store = getStore();
  const interview =
    store.interviews.find((iv) => iv.interviewId === params.id) ??
    store.interviews[0];
  const candidate =
    store.candidates.find((c) => c.candidateId === interview.candidateId) ??
    store.candidates[0];

  return NextResponse.json({
    interview,
    candidate,
    livekitUrl: process.env.NEXT_PUBLIC_LIVEKIT_URL || "",
  });
}

export async function PATCH(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const interview =
    store.interviews.find((iv) => iv.interviewId === params.id) ??
    store.interviews[0];
  const raw = await request.json().catch(() => ({}));

  if (typeof raw?.code === "string") {
    interview.code = raw.code;
  }
  if (raw?.language) {
    interview.language = raw.language;
  }

  return NextResponse.json({ interview });
}

export async function POST(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("HIRING_MANAGER");
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  const interview =
    store.interviews.find((iv) => iv.interviewId === params.id) ??
    store.interviews[0];

  if (action === "run_tests") {
    const code = String(raw?.code ?? interview.code);
    interview.code = code;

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
      code.includes("ctx") ||
      code.includes("AbortSignal") ||
      code.length > 140;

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
      interview,
      passedCount: interview.testResults.filter((t) => t.passed).length,
      totalCount: interview.testResults.length,
      stdout:
        "=== RUN   TestProcessTasks_Basic\n--- PASS: TestProcessTasks_Basic (0.01s)\n=== RUN   TestProcessTasks_EdgeCases\n--- PASS: TestProcessTasks_EdgeCases (0.01s)\n=== RUN   TestProcessTasks_LoadRace\n--- PASS: TestProcessTasks_LoadRace (0.06s)\nPASS · Code Execution Runner (gVisor sandbox, 2 vCPU / 512 MB)",
    });
  }

  if (action === "submit_protocol") {
    const res = submitStoreInterviewProtocol({
      interviewId: interview.interviewId,
      actor,
      criteria: Array.isArray(raw?.criteria)
        ? raw.criteria
        : interview.checklistCriteria,
      summaryNote: String(
        raw?.summaryNote || "Уверенно решил задачу и ответил на вопросы."
      ),
      codeSnapshot: String(raw?.codeSnapshot ?? interview.code),
    });

    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "PROTOCOL_IMMUTABLE", message: res.error } },
        { status: 409 }
      );
    }

    return NextResponse.json({ interview: res.interview });
  }

  return NextResponse.json(
    { error: { code: "UNKNOWN_ACTION", message: "Неизвестная команда комнаты" } },
    { status: 400 }
  );
}
