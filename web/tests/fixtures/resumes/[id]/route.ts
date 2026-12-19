
import { readFile } from "../../objects";
import { getServerSession } from "../../session";
import { getStore } from "../../store";
import { denied, canReadApplication } from "../../access";

async function handleGET(
  _request: Request,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const user = getServerSession()?.user;
  const store = getStore();
  const resume = store.candidates
    .flatMap((c) => c.resumes)
    .find((r) => r.resumeId === params.id);
  if (
    !user ||
    !resume ||
    !(
      user.candidateId === resume.candidateId ||
      store.applications.some(
        (a) => a.resumeId === resume.resumeId && canReadApplication(user, a),
      )
    )
  )
    return denied();
  const file = await readFile(store, params.id);
  if (!file) return denied("Файл недоступен", 404);
  return new Response(file, {
    headers: {
      "Cache-Control": "private, no-store",
      "Content-Disposition":
        "attachment; filename*=UTF-8''" +
        encodeURIComponent(resume.title).replace(/'/g, "%27"),
    },
  });
}

export const GET = handleGET;
