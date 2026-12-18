import { expect, it } from "vitest";
import {
  employers,
  matchesJob,
  jobCount,
  sharedIntroduction,
} from "../src/domain/employers";
import type { Vacancy } from "../src/domain/types";

const job = {
  companyId: "1",
  companyName: "Тёплый свет",
  location: "Казань",
  workFormat: "WORK_FORMAT_REMOTE",
  title: "Разработчик",
  skills: [{ displayName: "Go" }],
  description: "Создаём приложения.\n\nНам нужен разработчик.",
} as Vacancy;
it("keeps employers with the same name separate", () => {
  expect(
    employers([job, { ...job, companyId: "2" }, job]).map(
      (jobs) => jobs.length,
    ),
  ).toEqual([2, 1]);
});
it("matches city, format and skill on the same posting", () => {
  expect(matchesJob(job, " теплый ", "*", "*")).toBe(true);
  expect(matchesJob(job, "go", "Казань", "WORK_FORMAT_REMOTE")).toBe(true);
  expect(matchesJob(job, "go", "Казань", "WORK_FORMAT_OFFICE")).toBe(false);
});
it("only shows a shared plain text introduction", () => {
  expect(sharedIntroduction([job])).toBeUndefined();
  expect(
    sharedIntroduction([job, job, { ...job, description: "Другое" }]),
  ).toBe("Создаём приложения.");
  const html = { ...job, description: "<h1>Описание</h1>" };
  expect(sharedIntroduction([html, html])).toBeUndefined();
});
it("uses Russian plural forms", () => {
  expect([1, 4, 11, 21].map(jobCount)).toEqual([
    "1 вакансия",
    "4 вакансии",
    "11 вакансий",
    "21 вакансия",
  ]);
});
