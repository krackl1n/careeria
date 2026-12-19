import { beforeEach, describe, expect, it, vi } from "vitest";
import { NextRequest } from "next/server";
import {
  resolveInvitation,
  workspaceUsers,
  registerStoreUser,
  authenticateStoreUser,
  resolveGatewayUser,
  getPersonaUser,
  getStore,
  upsertStoreVacancy,
} from "./store";
import { getServerSession } from "./session";
import {
  GET as candidate,
  POST as invite,
} from "./candidates/[id]/route";
import {
  GET as inbox,
  PATCH as respond,
} from "./notifications/route";
import {
  GET as myProfile,
  POST as upload,
} from "./candidates/me/route";
import {
  POST as apply,
  GET as applications,
} from "./applications/route";
import { getAllowedNextStages } from "@/domain/policies";
import type { UserRole } from "@/domain/types";
import {
  GET as detail,
  PATCH as change,
} from "./applications/[id]/route";
import {
  POST as review,
  PATCH as saveCode,
} from "./interviews/[id]/route";
import {
  GET as conversations,
  POST as message,
} from "./conversations/route";
import {
  GET as admin,
  PATCH as editMember,
  POST as sync,
} from "./admin/route";
import { GET as download } from "./resumes/[id]/route";
import {
  GET as quizzes,
  POST as answer,
} from "./assessments/route";
import { GET as offerPdf } from "./applications/[id]/offer/route";
import {
  POST as attach,
  GET as attachment,
} from "./conversations/[id]/attachments/route";

vi.mock("./session", () => ({
  getServerSession: vi.fn(),
  verifyCsrfRequest: () => null,
}));
const request = (json: unknown) =>
  new NextRequest("http://localhost/api/bff", {
    method: "POST",
    body: JSON.stringify(json),
  });
const asRole = (role: UserRole) =>
  vi.mocked(getServerSession).mockReturnValue({
    user: getPersonaUser(role),
    sessionId: "test",
    issuedAt: 0,
  });
const params = { params: Promise.resolve({ id: "cand-sokolov" }) };
const view = async () =>
  (
    await (
      await candidate(
        new NextRequest("http://localhost/api/bff/candidates/cand-sokolov"),
        params,
      )
    ).json()
  ).candidate;
const vacancyId = "vac-go-senior";
beforeEach(() => {
  globalThis.__careeriaStore = undefined;
  asRole("RECRUITER");
});

describe("Обмен контактами по приглашению", () => {
  it.each([true, false])(
    "учитывает решение кандидата (%s), не раскрывает контакты при отправке",
    async (accept) => {
      expect((await view()).contactsUnlocked).toBe(false);
      const result = await invite(
        request({ action: "invite_to_vacancy", vacancyId }),
        params,
      );
      expect(result.ok).toBe(true);
      expect((await view()).contactsUnlocked).toBe(false);
      asRole("CANDIDATE");
      const { id } = (await (await inbox()).json()).notifications[0];
      const reply = () => respond(request({ action: "respond", id, accept }));
      expect((await reply()).ok).toBe(true);
      expect((await reply()).status).toBe(409);
      asRole("RECRUITER");
      expect((await view()).contactsUnlocked).toBe(accept);
    },
  );
  it("не показывает чужой запрос и не позволяет ответить вместо адресата", async () => {
    await invite(request({ action: "request_contacts" }), {
      params: Promise.resolve({ id: "cand-vasilyev" }),
    });
    const { id } = getStore().notifications[0];
    asRole("CANDIDATE");
    expect((await (await inbox()).json()).notifications).not.toContainEqual(
      expect.objectContaining({ id }),
    );
    expect(
      (await respond(request({ action: "respond", id, accept: true }))).status,
    ).toBe(403);
  });
  it("отклик открывает контакты только компании вакансии и только от имени соискателя", async () => {
    const vacancy = getStore().vacancies.find(
      (v) => v.companyId === "comp-fintech",
    )!;
    const send = () => apply(request({ vacancyId: vacancy.vacancyId }));
    expect((await send()).status).toBe(403);
    asRole("CANDIDATE");
    expect((await send()).status).toBe(201);
    expect(getStore().candidates[0].contactsUnlockedForCompanyIds).toEqual([
      vacancy.companyId,
    ]);
  });
});

it("выбор тестового задания сохраняется в вакансии и меняет допустимые переходы", () => {
  const v = getStore().vacancies[0];
  for (const includeAssessment of [false, true]) {
    const result = upsertStoreVacancy({
      actor: getPersonaUser("RECRUITER"),
      publish: true,
      vacancyId: v.vacancyId,
      input: {
        ...v,
        checklistId: v.checklistId!,
        salaryMin: 350000,
        salaryMax: 420000,
        taxBasis: v.compensation.taxBasis,
        includeAssessment,
      },
    });
    expect(result.ok).toBe(true);
    expect(v.pipelineStages).toHaveLength(includeAssessment ? 5 : 4);
    expect(
      getAllowedNextStages("SCREENING", v.pipelineStages).includes(
        "TECH_ASSESSMENT",
      ),
    ).toBe(includeAssessment);
  }
});

it("checks local passwords and portal membership without assigning a default role", () => {
  const { email, password } = getStore().users["dmitry.sokolov@mail.ru"];
  expect(
    authenticateStoreUser(email, "wrong-password", "CANDIDATE"),
  ).toBeNull();
  expect(authenticateStoreUser(email, password, "EMPLOYER")).toBeNull();
  expect(
    authenticateStoreUser("missing@example.org", password, "EMPLOYER"),
  ).toBeNull();
  expect(authenticateStoreUser(email, password, "CANDIDATE")).toEqual(
    getPersonaUser("CANDIDATE"),
  );
  expect(resolveGatewayUser({ email }, "CANDIDATE")).toBeNull();
  expect(
    resolveGatewayUser({ email, emailVerified: true }, "CANDIDATE"),
  ).toEqual(getPersonaUser("CANDIDATE"));
});

it("does not substitute a sample profile for an employer", async () => {
  asRole("RECRUITER");
  expect((await myProfile()).status).toBe(403);
  asRole("CANDIDATE");
  expect((await myProfile()).status).toBe(200);
});

it("stores the shortlist per vacancy without granting access to contacts", async () => {
  const change = (action: string) =>
    invite(request({ action, vacancyId }), params);
  expect((await change("shortlist")).ok).toBe(true);
  expect(await view()).toMatchObject({
    shortlisted: true,
    contactsUnlocked: false,
  });
  asRole("HIRING_MANAGER");
  expect((await change("remove_shortlist")).status).toBe(403);
  asRole("RECRUITER");
  expect((await change("remove_shortlist")).ok).toBe(true);
  expect((await view()).shortlisted).toBe(false);
});

const at = (id: string) => ({ params: Promise.resolve({ id }) });
const update = (id: string, fields: Record<string, unknown>) =>
  change(request({ reason: "Проверка процесса", ...fields }), at(id));
const future = new Date(Date.now() + 86400000).toISOString();
const offerInput = {
  action: "create_offer",
  positionTitle: "Аналитик",
  department: "Разработка",
  salaryNet: 200000,
  workFormatLabel: "Гибрид",
  startDate: future.slice(0, 10),
};

it("согласование, выбор времени, перенос, оценка и акцепт по конкретному отклику", async () => {
  const store = getStore();
  const vacancy = store.vacancies.find((v) => v.companyId === "comp-fintech")!;
  // Exercise the same vacancy with members of its own company.
  const staff = (role: "RECRUITER" | "HIRING_MANAGER") => {
    asRole(role);
    getServerSession()!.user.companyId = vacancy.companyId;
  };
  asRole("CANDIDATE");
  const send = () => apply(request({ vacancyId: vacancy.vacancyId }));
  const id = (await (await send()).json()).application.applicationId;
  expect((await (await send()).json()).alreadyApplied).toBe(true);
  const schedule = { toStage: "INTERVIEW", scheduledAt: future };
  const move = (data: Record<string, unknown>) => update(id, data);
  asRole("RECRUITER");
  expect((await move({ toStage: "SCREENING" })).status).toBe(403);
  staff("RECRUITER");
  expect((await move({ toStage: "SCREENING" })).ok).toBe(true);
  expect((await move(schedule)).status).toBe(409);
  expect((await move({ action: "manager_approve" })).status).toBe(403);
  staff("HIRING_MANAGER");
  expect((await move({ action: "manager_approve" })).ok).toBe(true);
  staff("RECRUITER");
  expect(
    (await move({ ...schedule, scheduledAt: "2020-01-01T00:00:00Z" })).status,
  ).toBe(409);
  expect((await move(schedule)).ok).toBe(true);
  const iv = store.interviews.find((i) => i.applicationId === id)!;
  const template = store.checklists.find(
    (c) => c.checklistId === vacancy.checklistId,
  )!;
  expect(iv).toMatchObject({
    scheduledAt: future,
    taskTitle: template.taskTitle,
    scoringStrategy: "RUBRIC",
    code: "",
    testResults: [],
  });
  expect(iv.checklistCriteria.map((c) => c.title)).toEqual(
    template.criteria.map((c) => c.title),
  );
  expect((await move(offerInput)).status).toBe(409);
  const submit = () =>
    review(
      request({
        action: "submit_protocol",
        criteria: iv.checklistCriteria.map((c) => ({
          ...c,
          score: 5,
          weight: 400,
        })),
      }),
      at(iv.interviewId),
    );
  const slot = { interviewId: iv.interviewId, scheduledAt: future };
  expect((await submit()).status).toBe(409);
  asRole("CANDIDATE");
  expect((await submit()).status).toBe(403);
  expect((await move({ ...slot, action: "decline_slot" })).ok).toBe(true);
  staff("RECRUITER");
  const later = new Date(Date.now() + 172800000).toISOString();
  expect(
    (await move({ ...slot, action: "reschedule", scheduledAt: later })).ok,
  ).toBe(true);
  asRole("CANDIDATE");
  expect((await move({ ...slot, action: "confirm_slot" })).status).toBe(409);
  expect(
    (await move({ ...slot, action: "confirm_slot", scheduledAt: later })).ok,
  ).toBe(true);
  staff("HIRING_MANAGER");
  expect((await submit()).ok).toBe(true);
  expect(iv.feedback?.criteria[0].weight).toBe(template.criteria[0].weight);
  expect((await submit()).status).toBe(409);
  staff("RECRUITER");
  expect((await move(offerInput)).ok).toBe(true);
  expect((await move(offerInput)).status).toBe(409);
  expect((await move({ toStage: "OFFER_ACCEPTED" })).status).toBe(409);
  asRole("CANDIDATE");
  expect((await move({ action: "accept_offer" })).ok).toBe(true);
  expect((await move({ action: "decline_offer" })).status).toBe(409);
  const result = await (await detail(request({}), at(id))).json();
  expect(result.offer.status).toBe("ACCEPTED");
  expect(result.application.currentStage).toBe("OFFER_ACCEPTED");
  expect(result.interview.feedback).toBeUndefined();
  expect(result.conversation.messages.at(-1).body).toContain("Принимаю");
});

it("чужие отклики, диалоги и кабинет компании недоступны", async () => {
  asRole("CANDIDATE");
  const listing = await (await applications(request({}))).json();
  expect(
    listing.applications.every(
      (a: { candidateId: string }) => a.candidateId === "cand-sokolov",
    ),
  ).toBe(true);
  expect((await detail(request({}), at("app-kan-morozov"))).status).toBe(403);
  expect((await admin()).status).toBe(403);
  asRole("RECRUITER");
  expect(
    (await (await conversations()).json()).conversations.every(
      (c: { applicationId: string }) => c.applicationId !== "app-sokolov-cloud",
    ),
  ).toBe(true);
  expect((await message(request({ body: "Добрый день" }))).status).toBe(403);
  vi.mocked(getServerSession).mockReturnValue(null);
  expect((await applications(request({}))).status).toBe(403);
  expect((await conversations()).status).toBe(403);
  expect((await update("app-kan-morozov", offerInput)).status).toBe(403);
});

it("кадровая синхронизация не создаёт фиктивный приказ", async () => {
  asRole("COMPANY_ADMIN");
  const app = getStore().applications[0];
  app.currentStage = "OFFER_ACCEPTED";
  expect((await sync(request({ action: "sync_hris_now" }))).status).toBe(503);
  expect(app.currentStage).toBe("OFFER_ACCEPTED");
  expect(app.hrisDocumentNumber).toBeUndefined();
  const owner = registerStoreUser({
    role: "COMPANY_ADMIN",
    email: "owner@example.org",
    companyName: "Новое ООО",
    familyName: "Тест",
    givenName: "Анна",
    password: "test-password",
  });
  vi.mocked(getServerSession).mockReturnValue({
    user: owner,
    sessionId: "new",
    issuedAt: 0,
  });
  const data = await (await admin()).json();
  expect(data.company.name).toBe("Новое ООО");
  expect(data.members).toHaveLength(1);
  expect(data.auditEvents).toEqual([]);
  expect(data.hrisConfig.deliveries).toEqual([]);
});

it("файл резюме можно получить до удаления только с правом доступа", async () => {
  asRole("CANDIDATE");
  const data = new FormData();
  data.append(
    "file",
    new Blob(["%PDF-1.7\n%%EOF"], { type: "application/pdf" }),
    "резюме.pdf",
  );
  const res = await upload(
    new NextRequest("http://localhost/api/bff/candidates/me", {
      method: "POST",
      body: data,
    }),
  );
  expect(res.status).toBe(201);
  const { resume } = await res.json();
  const read = () => download(request({}), at(resume.resumeId));
  expect(await (await read()).text()).toBe("%PDF-1.7\n%%EOF");
  asRole("RECRUITER");
  expect((await read()).status).toBe(403);
  asRole("CANDIDATE");
  await upload(request({ action: "delete_resume", resumeId: resume.resumeId }));
  expect((await read()).status).toBe(403);
});

it("правильные ответы скрыты, незавершённый или повторный тест не принимается", async () => {
  asRole("CANDIDATE");
  const data = await (await quizzes()).json();
  expect(JSON.stringify(data)).not.toContain("correctIndex");
  const quiz = getStore().assessments.find((a) => a.status !== "EVALUATED")!;
  const send = (answers: Record<string, number>) =>
    answer(request({ answers, sessionId: quiz.sessionId }));
  expect((await send({})).status).toBe(400);
  const correct = Object.fromEntries(
    quiz.questions.map((q) => [q.id, q.correctIndex]),
  );
  expect((await send(correct)).status).toBe(200);
  expect(quiz.finalScore).toBe(100);
  expect((await send(correct)).status).toBe(409);
});

it("конкурирующие изменения решения не затирают уже сохранённую версию", async () => {
  const room = at("iv-sokolov-go");
  const save = (code: string, revision: number) =>
    saveCode(request({ code, revision }), room);
  asRole("CANDIDATE");
  expect((await save("first", 0)).ok).toBe(true);
  asRole("HIRING_MANAGER");
  expect((await save("stale", 0)).status).toBe(409);
  expect(getStore().interviews[0].code).toBe("first");
  expect((await save("second", 1)).ok).toBe(true);
  expect(getStore().interviews[0].testResults).toEqual([]);
});

it("формирует PDF конкретного оффера, доступ ограничен участниками", async () => {
  const read = () => offerPdf(request({}), at("app-2026-481"));
  asRole("CANDIDATE");
  const snapshot = structuredClone(getStore().offers);
  const pdf = await read();
  expect(pdf.headers.get("content-type")).toBe("application/pdf");
  expect(
    Buffer.from(await pdf.arrayBuffer())
      .subarray(0, 5)
      .toString(),
  ).toBe("%PDF-");
  expect(getStore().offers).toEqual(snapshot);
  asRole("COMPANY_ADMIN");
  expect((await read()).status).toBe(403);
});

it("пересылает файл по связанному диалогу, отзыв закрывает переписку", async () => {
  const id = "app-2026-481";
  const conv = getStore().conversations.find((c) => c.applicationId === id)!;
  const form = new FormData();
  form.append("file", new Blob(["conference"]), "agenda.txt");
  const uploadFile = () =>
    attach(
      new NextRequest("http://localhost/api/bff", {
        method: "POST",
        body: form,
      }),
      at(conv.conversationId),
    );
  const result = await (await uploadFile()).json();
  const read = () =>
    attachment(
      new NextRequest("http://localhost/?message=" + result.message.messageId),
      at(conv.conversationId),
    );
  asRole("CANDIDATE");
  expect(await (await read()).text()).toBe("conference");
  expect((await update(id, { action: "withdraw" })).ok).toBe(true);
  expect((await uploadFile()).status).toBe(409);
  asRole("COMPANY_ADMIN");
  expect((await read()).status).toBe(403);
});

it("создаёт тест из чек-листа вакансии и требует проходной балл перед интервью", async () => {
  const id = "app-kan-sokolov-screen";
  const move = (toStage: string) =>
    update(id, { toStage, scheduledAt: future });
  const store = getStore();
  asRole("HIRING_MANAGER");
  const checklist = await answer(
    request({
      action: "create_checklist",
      title: "Контракты",
      taskTitle: "Спроектировать API",
      scoringStrategy: "RUBRIC",
      criteria: ["Согласованность"],
      passingScore: 80,
      quiz: [
        { prompt: "Метод чтения?", options: ["GET", "POST"], correctIndex: 0 },
      ],
    }),
  );
  expect(checklist.status).toBe(201);
  store.vacancies[0].checklistId = (
    await checklist.json()
  ).checklist.checklistId;
  asRole("RECRUITER");
  expect((await move("TECH_ASSESSMENT")).ok).toBe(true);
  const task = store.assessments.find((a) => a.applicationId === id)!;
  expect(task.questions[0].prompt).toBe("Метод чтения?");
  expect((await move("INTERVIEW")).status).toBe(409);
  asRole("CANDIDATE");
  expect(
    (
      await answer(
        request({
          sessionId: task.sessionId,
          answers: { [task.questions[0].id]: 0 },
        }),
      )
    ).ok,
  ).toBe(true);
  asRole("RECRUITER");
  expect((await move("INTERVIEW")).ok).toBe(true);
});

it("аналитика учитывает решения по офферам и не засчитывает автоответ", async () => {
  const store = getStore();
  const stats = async () =>
    (
      await applications(
        new NextRequest(
          "http://localhost/api/bff/applications?scope=analytics",
        ),
      )
    ).json();
  const initial = await stats();
  expect(initial.total).toBe(
    store.applications.filter((a) => a.companyId === "comp-careeria").length,
  );
  expect(initial.acceptance).toBe(0);
  asRole("CANDIDATE");
  await update("app-2026-481", { action: "accept_offer" });
  expect(
    (await applications(new NextRequest("http://localhost/?scope=analytics")))
      .status,
  ).toBe(403);
  asRole("RECRUITER");
  expect((await stats()).acceptance).toBe(100);
  for (const conv of store.conversations)
    for (const m of conv.messages) m.automatic = true;
  expect((await stats()).firstResponseHours).toBeNull();
});

describe("Доступ к компании", () => {
  const payload = {
    action: "invite_member",
    email: "dmitry.sokolov@mail.ru",
    role: "RECRUITER",
    department: "ИТ",
    accessibleDepartments: "ИТ",
  };
  it("приглашение нельзя принять от чужого имени, после истечения или отзыва", async () => {
    asRole("COMPANY_ADMIN");
    const post = (data: object) => sync(request({ ...payload, ...data }));
    expect((await post({ role: "OWNER" })).status).toBe(400);
    expect((await post({ email: "unknown@example.com" })).status).toBe(404);
    const { member } = await (await post({})).json();
    expect((await post({})).status).toBe(409);
    const accept = () =>
      resolveInvitation(member.memberId, getPersonaUser("CANDIDATE"), true);
    expect(
      resolveInvitation(member.memberId, getPersonaUser("RECRUITER"), true),
    ).toBeUndefined();
    const company = getStore().companies.find(
      (c) => c.companyId === member.companyId,
    )!;
    company.status = "BLOCKED";
    expect(accept()).toBeUndefined();
    company.status = "ACTIVE";
    expect(
      (await post({ action: "revoke_invitation", memberId: member.memberId }))
        .status,
    ).toBe(200);
    expect(accept()).toBeUndefined();
    const next = await (await post({})).json();
    getStore().invitations![0].expiresAt = new Date(0).toISOString();
    expect(
      resolveInvitation(
        next.member.memberId,
        getPersonaUser("CANDIDATE"),
        true,
      ),
    ).toBeUndefined();
  });
  it("сверяет версию, сохраняет личный кабинет и восстанавливает членство по приглашению", async () => {
    asRole("COMPANY_ADMIN");
    const candidate = getPersonaUser("CANDIDATE");
    const join = async () => {
      const { member } = await (await sync(request(payload))).json();
      expect(resolveInvitation(member.memberId, candidate, true)).toBe(
        "comp-careeria",
      );
      expect(
        resolveInvitation(
          member.memberId,
          getPersonaUser("COMPANY_ADMIN"),
          false,
        ),
      ).toBeUndefined();
      return getStore().companyMembers.find(
        (m) => m.identityId === candidate.id,
      )!;
    };
    const m = await join();
    const roles = () => workspaceUsers(candidate.id).map((u) => u.role);
    expect(roles()).toEqual(["CANDIDATE", "RECRUITER"]);
    const change = (fields: object) =>
      editMember(
        request({
          action: "update_member_role",
          memberId: m.memberId,
          role: m.role,
          version: m.version,
          ...fields,
        }),
      );
    expect((await change({ role: "OWNER" })).status).toBe(403);
    expect((await change({ role: "HIRING_MANAGER" })).status).toBe(200);
    expect((await change({ status: "SUSPENDED", version: 1 })).status).toBe(
      409,
    );
    expect((await change({ status: "SUSPENDED" })).status).toBe(200);
    expect(roles()).toEqual(["CANDIDATE"]);
    expect((await change({ status: "ACTIVE" })).status).toBe(200);
    expect(roles()).toContain("HIRING_MANAGER");
    expect((await change({ status: "REMOVED" })).status).toBe(200);
    expect(roles()).toEqual(["CANDIDATE"]);
    expect(await join()).toBe(m);
    expect(roles()).toContain("RECRUITER");
    expect(
      (await change({ action: "grant_ownership", role: "OWNER" })).status,
    ).toBe(200);
    expect(roles()).toContain("COMPANY_ADMIN");
  });
});

it("демонстрация обмена принадлежит компании и не меняет статус найма", async () => {
  asRole("COMPANY_ADMIN");
  const store = getStore();
  const snapshot = structuredClone(store.applications);
  const response = await sync(request({ action: "simulate_hris" }));
  expect(response.status).toBe(200);
  expect((await response.json()).simulation.count).toEqual(
    snapshot.filter(
      (a) =>
        a.companyId === "comp-careeria" && a.currentStage === "OFFER_ACCEPTED",
    ).length,
  );
  expect(store.applications).toEqual(snapshot);
  expect(store.auditEvents[0].category).toBe("HRIS_SYNC");
  asRole("CANDIDATE");
  expect((await sync(request({ action: "simulate_hris" }))).status).toBe(403);
});
