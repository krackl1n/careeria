import { session } from "@/server/auth";
import { grant } from "@/server/access";
import { saveSession } from "@/server/session";
import { ApiError, gateway, id, route } from "@/server/gateway";
import { entries, lookup, put } from "@/server/index-db";
import type { Invitation, Member } from "@/domain/company";
import type { CompanyMemberRole } from "@/domain/types";
import type { CompanyIndex } from "@/server/vacancies";

async function getInvitation(i: Invitation, token: string) {
  return gateway<{ invitation: Invitation; companyVersion: string }>(
    "/companies/" + id(i.companyId) + "/invitations/" + id(i.id),
    token,
  );
}
export const dynamic = "force-dynamic";

export const GET = route(async () => {
  const { user, accessToken } = await session();
  const records = entries<Invitation>("invitation").filter(
    (i) => i.inviteeIdentityId === user.id,
  );
  const invitations = await Promise.all(
    records.map(async (record) => {
      const { invitation } = await getInvitation(record, accessToken);
      return {
        ...invitation,
        name: lookup<CompanyIndex>("company", record.companyId)?.companyName,
      };
    }),
  );
  return { invitations };
});

export const POST = route(async (req) => {
  const s = await session();
  const invitationId = id((await req.json()).id);
  const record = lookup<Invitation>("invitation", invitationId);
  if (record?.inviteeIdentityId !== s.user.id)
    throw new ApiError(404, "Приглашение не найдено");
  const key = id(record.companyId);
  if (s.user.companyId && s.user.companyId !== key)
    throw new ApiError(409, "Этот аккаунт уже связан с другой компанией");
  const { invitation: i, companyVersion } = await getInvitation(
    record,
    s.accessToken,
  );
  const { member, invitation } = await gateway<{
    member: Member;
    invitation: Invitation;
  }>(
    "/companies/" + key + "/invitations/" + invitationId + "/accept",
    s.accessToken,
    { expectedCompanyVersion: companyVersion, expectedVersion: i.version },
  );
  if (
    member.status !== "MEMBER_STATUS_ACTIVE" ||
    member.companyId !== key ||
    member.identityId !== s.user.id
  )
    throw new ApiError(403, "Приглашение не подтверждено");
  const companyRole = member.role.replace(
    "MEMBER_ROLE_",
    "",
  ) as CompanyMemberRole;
  const employer = {
    companyId: key,
    companyName: lookup<CompanyIndex>("company", key)?.companyName,
    companyRole,
  };
  put("invitation", invitationId, invitation);
  put("employer", s.user.id, employer);
  await grant(s.user.id, "company:" + key, [
    "read",
    "read_members",
    "view_template",
    "can_view_vacancies",
    ...(companyRole === "HIRING_MANAGER" ? [] : ["can_create_vacancy"]),
  ]);
  await grant(s.user.id, "platform:careeria", ["search_candidates"]);
  Object.assign(s.user, employer);
  saveSession(s);
  return { ok: true };
});
