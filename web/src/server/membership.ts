import { z } from "zod";
import { api, GatewayError } from "./gateway";

type Member = {
  displayName?: string;
  id: string;
  identityId: string;
  role: string;
  status: string;
  version: string;
};
type Invitation = {
  id: string;
  inviteeIdentityId: string;
  proposedRole: string;
  version: string;
};
const role = z.enum(["ADMIN", "RECRUITER", "HIRING_MANAGER"]);

export async function roster(base: string, token: string, owner: boolean) {
  async function list<T>(path: string, field: string) {
    const rows: T[] = [];
    let cursor = "";
    do {
      const result = await api<
        { nextPageToken?: string } & Record<string, T[]>
      >(
        base + path + "&page_size=100&page_token=" + encodeURIComponent(cursor),
        token,
      );
      rows.push(...(result[field] ?? []));
      cursor = result.nextPageToken ?? "";
    } while (cursor);
    return rows;
  }
  const [members, invitations] = await Promise.all([
    list<Member>(
      "/members?statuses=MEMBER_STATUS_ACTIVE&statuses=MEMBER_STATUS_SUSPENDED",
      "members",
    ),
    owner
      ? list<Invitation>(
          "/invitations?statuses=INVITATION_STATUS_PENDING",
          "invitations",
        )
      : [],
  ]);
  return [
    ...members,
    ...invitations.map((i) => ({
      id: i.id,
      identityId: i.inviteeIdentityId,
      displayName: "Приглашение",
      role: i.proposedRole,
      status: "INVITED",
      version: i.version,
    })),
  ].map((m, index) => ({
    ...m,
    memberId: m.id,
    fullName: m.displayName || "Сотрудник " + (index + 1),
    initials:
      m.displayName
        ?.split(" ")
        .slice(0, 2)
        .map((p) => p[0])
        .join("") || "С",
    role: m.role.replace("MEMBER_ROLE_", ""),
    status: m.status.replace("MEMBER_STATUS_", ""),
  }));
}

export async function membershipAction(
  base: string,
  token: string,
  expectedCompanyVersion: string,
  body: unknown,
  method: string,
) {
  const { action } = z.object({ action: z.string() }).parse(body);
  if (action === "invite_member" && method === "POST") {
    const input = z
      .object({
        identityId: z.string().uuid(),
        role,
        requestId: z.string().uuid(),
      })
      .parse(body);
    return api(base + "/invitations", token, {
      expectedCompanyVersion,
      createRequestId: input.requestId,
      inviteeIdentityId: input.identityId,
      proposedRole: "MEMBER_ROLE_" + input.role,
      expiresAt: new Date(Date.now() + 7 * 86400000).toISOString(),
    });
  }
  if (
    !["grant_ownership", "update_member_role", "revoke_invitation"].includes(
      action,
    )
  )
    return null;
  const input = z
    .object({
      memberId: z.string().uuid(),
      version: z.coerce.string().regex(/^[1-9]\d*$/),
      role: z.string().optional(),
      status: z.enum(["ACTIVE", "SUSPENDED", "REMOVED"]).optional(),
    })
    .parse(body);
  const versions = { expectedCompanyVersion, expectedVersion: input.version };
  if (action === "revoke_invitation" && method === "POST")
    return api(
      base + "/invitations/" + input.memberId + "/revoke",
      token,
      versions,
    );
  if (method !== "PATCH") throw new GatewayError(405, "Недопустимый метод");
  const path = base + "/members/" + input.memberId;
  if (action === "grant_ownership")
    return api(path + "/ownership", token, versions);
  if (input.status) {
    const operation = {
      ACTIVE: "restore",
      SUSPENDED: "suspend",
      REMOVED: "remove",
    }[input.status];
    return api(path + "/" + operation, token, versions);
  }
  return api(
    path + "/role",
    token,
    { ...versions, role: "MEMBER_ROLE_" + role.parse(input.role) },
    "PUT",
  );
}

export async function acceptInvitation(token: string, code: unknown) {
  const [company, id] = z
    .tuple([z.string().uuid(), z.string().uuid()])
    .parse(z.string().trim().parse(code).split("/"));
  const path = "/api/v1/companies/" + company + "/invitations/" + id;
  const current = await api<{ companyVersion: string; invitation: Invitation }>(
    path,
    token,
  );
  await api(path + "/accept", token, {
    expectedCompanyVersion: current.companyVersion,
    expectedVersion: current.invitation.version,
  });
  return company;
}

export async function verificationHistory(base: string, token: string) {
  type Request = {
    id: string;
    ordinal: string;
    submittedBy: string;
    status: string;
    submittedAt: string;
    decidedAt?: string;
    decisionReason?: string;
  };
  const labels: Record<string, string> = {
    PENDING: "На проверке",
    APPROVED: "Подтверждена",
    REJECTED: "Отклонена",
    CANCELLED: "Отменена",
    SUPERSEDED: "Заменена",
  };
  const params = new URLSearchParams({ page_size: "100" });
  for (const key of Object.keys(labels))
    params.append("statuses", "VERIFICATION_REQUEST_STATUS_" + key);
  const items: Request[] = [];
  for (;;) {
    const page = await api<{
      verificationRequests: Request[];
      nextPageToken?: string;
    }>(base + "/verification-requests?" + params, token);
    items.push(...(page.verificationRequests ?? []));
    if (!page.nextPageToken) break;
    params.set("page_token", page.nextPageToken);
  }
  return items.map((r) => ({
    id: r.id,
    actorName: "Заявка №" + r.ordinal,
    actorInitials: "№" + r.ordinal,
    badgeLabel:
      labels[r.status.replace("VERIFICATION_REQUEST_STATUS_", "")] ?? "Заявка",
    summary: r.decisionReason || "Проверка регистрационных данных компании",
    occurredAt:
      new Date(r.decidedAt || r.submittedAt).toLocaleString("ru-RU", {
        timeZone: "Europe/Moscow",
      }) + " МСК",
  }));
}
