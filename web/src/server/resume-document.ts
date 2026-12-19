import PdfPrinter from "pdfmake";
import fonts from "pdfmake/build/vfs_fonts";
import type { Content } from "pdfmake/interfaces";
import type { CandidateProfile } from "@/domain/types";
import {
  durationLabel,
  experienceMonths,
  periodLabel,
} from "@/domain/experience";
import { formatRubles, WORK_FORMAT_LABELS } from "@/lib/utils";
export type ResumeProfile = Pick<
  CandidateProfile,
  | "displayName"
  | "headline"
  | "location"
  | "about"
  | "skills"
  | "experiences"
  | "educations"
  | "expectedSalaryNet"
  | "preferredFormats"
>;
export async function renderResume(p: ResumeProfile) {
  const printer = new PdfPrinter({
    Roboto: {
      normal: Buffer.from(fonts["Roboto-Regular.ttf"], "base64"),
      bold: Buffer.from(fonts["Roboto-Medium.ttf"], "base64"),
    },
  });
  const blue = "#1d4ed8";
  const section = (text: string): Content => ({
    text,
    fontSize: 14,
    bold: true,
    color: blue,
    margin: [0, 16, 0, 6],
  });
  const details = [
    p.location,
    ...p.preferredFormats.map((f) => WORK_FORMAT_LABELS[f]),
    p.expectedSalaryNet > 0
      ? "от " + formatRubles(p.expectedSalaryNet) + " в месяц"
      : "",
  ]
    .filter(Boolean)
    .join("   ·   ");
  const content: Content[] = [
    { text: p.displayName, fontSize: 24, bold: true },
    { text: p.headline || "", fontSize: 16, color: blue, margin: [0, 4, 0, 6] },
    { text: details, color: "#475569" },
  ];
  if (p.about) content.push(section("О себе"), p.about);
  if (p.skills.length)
    content.push(
      section("Навыки"),
      p.skills.map((s) => s.displayName).join("  ·  "),
    );
  if (p.experiences.length) {
    content.push(
      section(
        "Опыт работы  ·  " + durationLabel(experienceMonths(p.experiences)),
      ),
    );
    for (const job of p.experiences) {
      content.push({
        unbreakable: true,
        stack: [
          { text: job.title, fontSize: 13, bold: true },
          job.companyName,
          {
            text:
              periodLabel(job) +
              "  ·  " +
              durationLabel(experienceMonths([job])),
            color: "#475569",
            fontSize: 10,
          },
        ],
        margin: [0, 6, 0, 4],
      });
      if (job.description)
        content.push({ text: job.description, margin: [0, 0, 0, 6] });
    }
  }
  if (p.educations.length) {
    content.push(section("Образование"));
    for (const e of p.educations)
      content.push(
        { text: e.institution, bold: true, margin: [0, 4, 0, 0] },
        [e.degree, e.program, e.fieldOfStudy].filter(Boolean).join(" · "),
      );
  }
  const doc = printer.createPdfKitDocument({
    pageSize: "A4",
    pageMargins: [48, 42, 48, 48],
    defaultStyle: {
      font: "Roboto",
      fontSize: 11,
      lineHeight: 1.28,
      color: "#172338",
    },
    content,
    footer: (page, count) => ({
      text: "Careeria     /     " + page + " из " + count,
      fontSize: 9,
      color: "#64748b",
      alignment: "right",
      margin: [0, 12, 48, 0],
    }),
  });
  const chunks: Buffer[] = [];
  return new Promise<Buffer>((resolve, reject) => {
    doc.on("data", (chunk) => chunks.push(chunk));
    doc.on("error", reject);
    doc.on("end", () => resolve(Buffer.concat(chunks)));
    doc.end();
  });
}
