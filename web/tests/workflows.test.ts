import { expect, it, vi, afterEach } from "vitest";
import { NextRequest } from "next/server";
import { interviewSummary, type InterviewRow } from "@/server/interview";
import { checkOfferEligibility } from "@/domain/policies";
import type { JobApplication } from "@/domain/types";
import { assessmentSession } from "@/server/assessment";

afterEach(() => vi.unstubAllGlobals());

it("uses completed interview feedback only from an eligible participant on this application", () => {
  const app = { applicationId: "application" } as JobApplication;
  const row: InterviewRow = {
    id: "interview",
    applicationId: "application",
    interviewType: "INTERVIEW_TYPE_TECHNICAL",
    status: "INTERVIEW_STATUS_COMPLETED",
    format: "MEETING_FORMAT_ONSITE",
    scheduledStartAt: "2026-01-01T10:00:00Z",
    scheduledEndAt: "2026-01-01T11:00:00Z",
    participants: [
      { identityId: "reviewer", role: "PARTICIPANT_ROLE_INTERVIEWER" },
    ],
    feedback: [{ interviewerIdentityId: "reviewer", score: 3 }],
  };
  const eligible = () =>
    checkOfferEligibility("INTERVIEW", [interviewSummary(row, app)]).eligible;
  expect(eligible()).toBe(true);
  row.applicationId = "other";
  expect(eligible()).toBe(false);
  row.applicationId = "application";
  row.participants[0].role = "PARTICIPANT_ROLE_OBSERVER";
  expect(eligible()).toBe(false);
});

it("forwards the session version and request id and rejects invalid code requests before calling the gateway", async () => {
  const fetch = vi
    .fn()
    .mockResolvedValue(
      new Response(
        JSON.stringify({ submission: { id: "attempt" }, sessionVersion: "3" }),
      ),
    );
  vi.stubGlobal("fetch", fetch);
  const id = crypto.randomUUID();
  const path = ["assessments", id, "submissions"];
  const send = (data: unknown) =>
    assessmentSession(
      new NextRequest("http://localhost/api/bff/" + path.join("/"), {
        method: "POST",
        body: JSON.stringify(data),
      }),
      path,
      "access",
    );
  const body = {
    expectedSessionVersion: "2",
    language: "go",
    createRequestId: crypto.randomUUID(),
    sourceCode: "package main",
    taskId: crypto.randomUUID(),
  };
  await expect(send({ ...body, language: "shell" })).rejects.toThrow();
  await expect(
    send({ ...body, sourceCode: "а".repeat(131073) }),
  ).rejects.toThrow();
  expect(fetch).not.toHaveBeenCalled();
  await send({ ...body, sessionId: "foreign" });
  expect(fetch).toHaveBeenCalledOnce();
  expect(fetch.mock.calls[0][0]).toMatch(
    "/assessment/sessions/" + id + "/submissions",
  );
  expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual(body);
});
