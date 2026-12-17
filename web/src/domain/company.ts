export type Invitation = {
  id: string;
  companyId: string;
  proposedRole: string;
  inviteeIdentityId: string;
  status: string;
  version: string;
  expiresAt: string;
};
export type Member = {
  id: string;
  identityId: string;
  companyId: string;
  role: string;
  status: string;
  version: string;
};
export type Directory = {
  company: {
    id: string;
    version: string;
    details: { name: string; websiteUrl?: string; description?: string };
    verificationState: string;
  };
  members: Member[];
  invitations: Invitation[];
  owner: boolean;
};
export const labels: Record<string, string> = {
  MEMBER_ROLE_OWNER: "Владелец",
  MEMBER_ROLE_ADMIN: "Администратор",
  MEMBER_ROLE_HIRING_MANAGER: "Руководитель",
  MEMBER_ROLE_RECRUITER: "Рекрутер",
  MEMBER_STATUS_ACTIVE: "Активен",
  MEMBER_STATUS_SUSPENDED: "Приостановлен",
  MEMBER_STATUS_REMOVED: "Удалён",
  INVITATION_STATUS_PENDING: "Ожидает ответа",
  INVITATION_STATUS_ACCEPTED: "Принято",
  INVITATION_STATUS_REVOKED: "Отозвано",
  INVITATION_STATUS_EXPIRED: "Истекло",
};
