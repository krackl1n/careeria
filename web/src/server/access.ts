import { ApiError, id } from "./gateway";
import type { SessionUser, UserRole } from "@/domain/types";

export function roles(user: SessionUser): UserRole[] {
  const options: UserRole[] = [];
  if (user.candidateId) options.push("CANDIDATE");
  if (user.companyId && user.companyRole) {
    if (user.companyRole !== "HIRING_MANAGER") options.push("RECRUITER");
    if (user.companyRole !== "RECRUITER") options.push("HIRING_MANAGER");
    if (["OWNER", "ADMIN"].includes(user.companyRole))
      options.push("COMPANY_ADMIN");
  }
  return options;
}

export async function grant(
  subject: string,
  resource: string,
  permissions: string[],
) {
  const url = process.env.LOCAL_OPENFGA_URL;
  if (!url || !permissions.length) return;
  const store = process.env.OPENFGA_STORE_ID,
    model = process.env.OPENFGA_AUTHORIZATION_MODEL_ID;
  if (!store || !model)
    throw new ApiError(503, "Не настроены права локального стенда");
  const user = "user:" + id(subject);
  const object = resource;
  const request = async (op: string, data: unknown) => {
    const response = await fetch(url + "/stores/" + store + "/" + op, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data),
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    if (!response.ok)
      throw new ApiError(503, "Не удалось обновить права доступа");
    return response.json();
  };
  const existing: { tuples?: { key: { relation: string } }[] } = await request(
    "read",
    { tuple_key: { user, object }, page_size: 100 },
  );
  const keys = permissions
    .filter((p) => !existing.tuples?.some((t) => t.key.relation === p))
    .map((relation) => ({ user, object, relation }));
  if (keys.length)
    await request("write", {
      authorization_model_id: model,
      writes: { tuple_keys: keys },
    });
}

export const platformRights = [
  "list_conversations",
  "read_conversation",
  "send_message",
  "mark_read",
  "create_context_conversation",
  "create_direct_conversation",
  "archive_conversation",
  "react",
];
export const ownerRights = [
  "owner",
  "read",
  "read_members",
  "read_invitations",
  "read_invitation",
  "update",
  "invite_member",
  "revoke_invitation",
  "create_template",
  "manage_template",
  "view_template",
  "view_revision",
  "assign_assessment",
  "can_view_vacancies",
  "can_create_vacancy",
];
export const vacancyRights = [
  "can_edit",
  "can_publish",
  "can_close",
  "can_archive",
  "can_restore",
  "can_view",
];
