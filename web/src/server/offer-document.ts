import PdfPrinter from "pdfmake";
import fonts from "pdfmake/build/vfs_fonts";
import { pdflibAddPlaceholder } from "@signpdf/placeholder-pdf-lib";
import { SignPdf, Signer } from "@signpdf/signpdf";
import { PDFDocument } from "pdf-lib";
import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync, rmSync } from "node:fs";
import type { JobApplication, JobOffer } from "@/domain/types";

export async function renderOffer(
  app: JobApplication,
  offer: JobOffer,
  sign = false,
) {
  const printer = new PdfPrinter({
    Roboto: {
      normal: Buffer.from(fonts["Roboto-Regular.ttf"], "base64"),
      bold: Buffer.from(fonts["Roboto-Medium.ttf"], "base64"),
    },
  });
  const status = {
    DRAFT: "Черновик",
    SENT: "Ожидает решения",
    ACCEPTED: "Принято",
    DECLINED: "Отклонено",
    REVOKED: "Отозвано",
    EXPIRED: "Срок истёк",
  }[offer.status];
  const doc = printer.createPdfKitDocument({
    pageSize: "A4",
    pageMargins: 54,
    defaultStyle: {
      font: "Roboto",
      fontSize: 11,
      lineHeight: 1.35,
      color: "#1e293b",
    },
    content: [
      { text: offer.companyName, color: "#1d4ed8", bold: true, fontSize: 14 },
      {
        text: "Предложение о работе",
        fontSize: 24,
        bold: true,
        margin: [0, 28, 0, 4],
      },
      {
        text: offer.offerNumber + "   /   " + status,
        color: "#475569",
        margin: [0, 0, 0, 30],
      },
      {
        layout: "lightHorizontalLines",
        table: {
          widths: [150, "*"],
          body: [
            ["Кандидат", app.candidateName],
            ["Должность", offer.positionTitle],
            ["Подразделение", offer.department],
            [
              "Оклад на руки",
              offer.salaryNet.toLocaleString("ru-RU") +
                " " +
                offer.currency +
                " в месяц",
            ],
            ["Формат", offer.workFormatLabel],
            ["Дата выхода", offer.startDate],
            ["Действительно до", offer.expiresAt],
          ],
        },
      },
      ...(offer.benefits.length
        ? [
            {
              text: "Дополнительные условия",
              bold: true,
              margin: [0, 24, 0, 8] as [number, number, number, number],
            },
            { ul: [...offer.benefits] },
          ]
        : []),
      {
        text: sign
          ? "Документ подписан сервисом Careeria. Ответ кандидата фиксируется отдельно."
          : "Сформировано в Careeria без электронной подписи.",
        margin: [0, 40, 0, 0],
        fontSize: 10,
        color: "#475569",
      },
    ],
  });
  const chunks: Buffer[] = [];
  const pdf = new Promise<Buffer>((resolve, reject) => {
    doc.on("data", (chunk) => chunks.push(chunk));
    doc.on("end", () => resolve(Buffer.concat(chunks)));
    doc.on("error", reject);
  });
  doc.end();

  if (!sign) return pdf;
  const pdfDoc = await PDFDocument.load(await pdf);
  pdflibAddPlaceholder({
    pdfDoc,
    name: "Careeria",
    reason: "Offer " + offer.offerNumber,
    contactInfo: "",
    location: "",
    signatureLength: 16384,
  });
  const data = await pdfDoc.save({ useObjectStreams: false });
  return new SignPdf().sign(data, new ServiceSigner());
}

// Check the detached CMS against the configured signer before publishing any PDF.
class ServiceSigner extends Signer {
  async sign(bytes: Buffer) {
    const cert = "/run/secrets/offer.crt";
    const options = { input: bytes, timeout: 10000 };
    const signature = execFileSync(
      "openssl",
      [
        "cms",
        "-sign",
        "-binary",
        "-md",
        "sha256",
        "-signer",
        cert,
        "-inkey",
        "/run/secrets/offer.p12",
        "-keyform",
        "P12",
        "-passin",
        "file:/run/secrets/signing",
        "-outform",
        "DER",
      ],
      options,
    );
    const dir = mkdtempSync("/tmp/cms-");
    try {
      writeFileSync(dir + "/content", bytes, { mode: 0o600 });
      execFileSync(
        "openssl",
        [
          "cms",
          "-verify",
          "-binary",
          "-inform",
          "DER",
          "-content",
          dir + "/content",
          "-nointern",
          "-certfile",
          cert,
          "-CAfile",
          cert,
          "-purpose",
          "any",
          "-out",
          "/dev/null",
        ],
        { ...options, input: signature, stdio: ["pipe", "pipe", "pipe"] },
      );
      return signature;
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  }
}
