import { addExperienceSchema } from "../src/domain/schemas";
import { describe, expect, it } from "vitest";
import { durationLabel, experienceMonths } from "../src/domain/experience";
const date = (year: number, month: number) => ({ year, month, day: 1 });
describe("Стаж", () => {
  it("учитывает оба крайних месяца", () => {
    expect(
      durationLabel(
        experienceMonths([
          { startedOn: date(2020, 3), endedOn: date(2022, 5) },
        ]),
      ),
    ).toBe("2 года 3 месяца");
  });
  it("суммирует параллельные работы без повторов и пропускает перерывы", () => {
    expect(
      experienceMonths(
        [
          { startedOn: date(2023, 6) },
          { startedOn: date(2023, 4), endedOn: date(2023, 7) },
          { startedOn: date(2023, 1), endedOn: date(2023, 1) },
        ],
        date(2023, 9),
      ),
    ).toBe(7);
  });
  it("склоняет годы и месяцы", () => {
    expect([1, 11, 12, 65, 253].map(durationLabel)).toEqual([
      "1 месяц",
      "11 месяцев",
      "1 год",
      "5 лет 5 месяцев",
      "21 год 1 месяц",
    ]);
  });
});

describe("Периоды работы", () => {
  const role = {
    companyName: "Бюро",
    title: "Аналитик",
    startYear: 2020,
    startMonth: 4,
  };
  it.each([
    { endMonth: 5 },
    { endMonth: 3, endYear: 2020 },
    { startMonth: 13 },
    { startYear: 9999 },
    { endYear: 9999 },
  ])("отклоняет некорректный период %o", (change) => {
    expect(addExperienceSchema.safeParse({ ...role, ...change }).success).toBe(
      false,
    );
  });
  it("разрешает текущую работу и работу в пределах месяца", () => {
    expect(addExperienceSchema.parse(role).endYear).toBeUndefined();
    expect(
      addExperienceSchema.parse({ ...role, endMonth: 4, endYear: 2020 })
        .endMonth,
    ).toBe(4);
  });
});
