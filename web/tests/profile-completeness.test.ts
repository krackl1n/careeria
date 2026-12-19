import { expect, it } from "vitest";
import { calculateProfileCompleteness } from "@/domain/policies";
import type { CandidateProfile } from "@/domain/types";

it("suggests the first missing profile section and counts completed sections once", () => {
  const profile = {
    displayName: "Анна Петрова",
    headline: "",
    about: "",
    expectedSalaryNet: 0,
    preferredFormats: [],
    skills: [],
    experiences: [],
    educations: [],
    resumes: [],
  } as unknown as CandidateProfile;
  expect(calculateProfileCompleteness(profile)).toEqual({
    percent: 0,
    hint: "Укажите желаемую должность.",
  });
  profile.headline = "Аналитик";
  profile.expectedSalaryNet = 125000;
  expect(calculateProfileCompleteness(profile).percent).toBe(20);
  profile.preferredFormats = ["WORK_FORMAT_REMOTE", "WORK_FORMAT_HYBRID"];
  expect(calculateProfileCompleteness(profile).percent).toBe(35);
  profile.about = "А".repeat(80);
  profile.skills = Array(4).fill({});
  profile.experiences = Array(2).fill({});
  profile.educations = Array(1).fill({});
  expect(calculateProfileCompleteness(profile)).toEqual({
    percent: 93,
    hint: "Загрузите файл резюме.",
  });
  profile.resumes = Array(2).fill({});
  expect(calculateProfileCompleteness(profile)).toEqual({
    percent: 100,
    hint: "Все разделы заполнены.",
  });
});
