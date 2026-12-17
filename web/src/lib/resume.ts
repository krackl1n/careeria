import { bffFetch } from "./bff-client";
const url = "/api/bff/candidates/me";
type Progress = {
  resumeVersion: { resumeVersionId: string; version: string; status: string };
};
export async function uploadResume(file: File) {
  if (
    !file.size ||
    file.size > 50 * 1024 * 1024 ||
    !/\.(pdf|docx)$/i.test(file.name)
  )
    throw new Error("Выберите непустой файл PDF или DOCX до 50 МБ");
  const { upload, resumeVersion } = await bffFetch<
    Progress & {
      upload: { url: string; method: string; headers: Record<string, string> };
    }
  >(url, { json: { action: "upload_resume", filename: file.name } });
  let current = resumeVersion;
  const next = (action: string) =>
    bffFetch<Progress>(url, {
      json: {
        action,
        versionId: current.resumeVersionId,
        version: current.version,
      },
    });
  try {
    const put = await fetch(upload.url, {
      method: upload.method,
      headers: upload.headers,
      body: file,
      credentials: "omit",
      redirect: "error",
      signal: AbortSignal.timeout(120000),
    });
    if (!put.ok) throw new Error("Хранилище не приняло файл");
  } catch (e) {
    await next("cancel").catch(() => undefined);
    throw e;
  }
  for (let i = 0; i < 50; i++) {
    current = (await next("complete")).resumeVersion;
    if (current.status === "RESUME_VERSION_STATUS_READY") return;
    if (
      ![
        "RESUME_VERSION_STATUS_UPLOADING",
        "RESUME_VERSION_STATUS_CHECKING",
      ].includes(current.status)
    )
      throw new Error("Файл не прошёл проверку");
    await new Promise((resolve) => setTimeout(resolve, 900));
  }
  throw new Error("Проверка ещё не завершена. Обновите список резюме позже.");
}
