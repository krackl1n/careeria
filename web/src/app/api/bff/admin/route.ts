import { session } from "@/server/auth";
import { ApiError, gateway, id, route } from "@/server/gateway";
import { lookup, put } from "@/server/index-db";
import type { Directory, Invitation } from "@/domain/company";
import { z } from "zod";

export const dynamic = "force-dynamic";

export const GET = route(async () => {
  const { user, accessToken: token } = await session(
    "COMPANY_ADMIN",
    "RECRUITER",
    "HIRING_MANAGER",
  );
  const base = "/companies/" + id(user.companyId);
  const owner = user.companyRole === "OWNER";
  const [{ company }, { members }, { invitations }] = await Promise.all([
    gateway<Pick<Directory, "company">>(base, token),
    gateway<Pick<Directory, "members">>(
      base +
        "/members?pageSize=100&statuses=MEMBER_STATUS_ACTIVE&statuses=MEMBER_STATUS_SUSPENDED&statuses=MEMBER_STATUS_REMOVED",
      token,
    ),
    owner
      ? gateway<Pick<Directory, "invitations">>(
          base +
            "/invitations?pageSize=100&statuses=INVITATION_STATUS_PENDING&statuses=INVITATION_STATUS_ACCEPTED&statuses=INVITATION_STATUS_REVOKED&statuses=INVITATION_STATUS_EXPIRED",
          token,
        )
      : { invitations: [] },
  ]);
  return { company, members, invitations, owner };
});

export const POST = route(async (req) => {
  const { user, accessToken: token } = await session("COMPANY_ADMIN");
  if (user.companyRole !== "OWNER")
    throw new ApiError(403, "Нужны права владельца");
  const key = id(user.companyId),
    base = "/companies/" + key;
  const body = await req.json();
  const expectedCompanyVersion = z
    .string()
    .regex(/^\d+$/)
    .parse(body.companyVersion);
  if (body.action === "company") {
    const { company } = await gateway<Pick<Directory, "company">>(base, token);
    const name = z.string().trim().min(2).parse(body.name);
    const description = z.string().trim().max(2000).parse(body.description);
    const result = await gateway<Pick<Directory, "company">>(
      base,
      token,
      {
        expectedVersion: expectedCompanyVersion,
        details: { ...company.details, name, description },
      },
      "PUT",
    );
    put("company", key, {
      companyId: key,
      owner: user.id,
      companyName: result.company.details.name,
      description: result.company.details.description,
    });
    return result;
  }
  if (body.action === "invite") {
    const invited = id(body.identityId);
    const proposedRole = z
      .enum([
        "MEMBER_ROLE_RECRUITER",
        "MEMBER_ROLE_HIRING_MANAGER",
        "MEMBER_ROLE_ADMIN",
      ])
      .parse(body.role);
    const result = await gateway<{ invitation: Invitation }>(
      base + "/invitations",
      token,
      {
        expectedCompanyVersion,
        inviteeIdentityId: invited,
        proposedRole,
        createRequestId: crypto.randomUUID(),
        expiresAt: new Date(Date.now() + 7 * 86400000).toISOString(),
      },
    );
    put("invitation", result.invitation.id, result.invitation);
    return result;
  }
  const invitationId = id(body.invitationId);
  const record = lookup<Invitation>("invitation", invitationId);
  if (body.action !== "revoke" || record?.companyId !== key)
    throw new ApiError(404, "Приглашение не найдено");
  const { invitation } = await gateway<{ invitation: Invitation }>(
    base + "/invitations/" + invitationId + "/revoke",
    token,
    { expectedCompanyVersion, expectedVersion: body.version },
  );
  put("invitation", invitationId, invitation);
  return { invitation };
});
