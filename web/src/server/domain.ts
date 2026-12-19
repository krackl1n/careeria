import { roster, membershipAction, verificationHistory } from "./membership";
import { assessmentSession } from "./assessment";
import { NextRequest, NextResponse } from "next/server";
import type { ServerSessionPayload } from "./session";
import { api, GatewayError } from "./gateway";
import { vacancies } from "./vacancies";
import { candidates, downloadResume } from "./candidates";
import { hiring } from "./hiring";
import { z } from "zod";
import { chatMessageSchema } from "@/domain/schemas";

async function conversations(
  req: NextRequest,
  token: string,
  user: ServerSessionPayload["user"],
) {
  const base = "/api/v1/communication/conversations";
  if (req.method === "POST") {
    const data = await req.json();
    const { body } = chatMessageSchema.parse(data);
    let id: string;
    if (data.vacancyId || data.candidateId) {
      let peerIdentityId: string;
      if (data.candidateId) {
        if (!user.companyId || user.role === "CANDIDATE")
          throw new GatewayError(403, "Нужен профиль работодателя");
        const candidateId = z.string().uuid().parse(data.candidateId);
        const result = await api<{ peerIdentityId?: string }>(
          "/api/v1/candidates/" + candidateId + "?resolve_chat_recipient=true",
          token,
        );
        peerIdentityId = z.string().uuid().parse(result.peerIdentityId);
      } else {
        if (user.role !== "CANDIDATE")
          throw new GatewayError(403, "Нужен профиль соискателя");
        const vacancy = z.string().uuid().parse(data.vacancyId);
        ({ peerIdentityId } = await api<{ peerIdentityId: string }>(
          "/api/v1/vacancies/" + vacancy + "/contact",
          token,
        ));
      }
      if (peerIdentityId === user.id)
        throw new GatewayError(409, "Нельзя написать самому себе");
      const result = await api<{ conversation: { id: string } }>(
        "/api/v1/communication/direct-conversations",
        token,
        { operationId: crypto.randomUUID(), peerIdentityId },
      );
      id = result.conversation.id;
    } else id = z.string().uuid().parse(data.conversationId);

    const { conversation } = await api<{ conversation: { version: string } }>(
      base + "/" + id,
      token,
    );
    await api(base + "/" + id + "/messages", token, {
      operationId: crypto.randomUUID(),
      expectedConversationVersion: conversation.version,
      content: body,
    });
    return NextResponse.json({ conversationId: id });
  }
  type Summary = {
    conversation: {
      id: string;
      contextId: string;
      type: string;
      status: string;
      lastMessageSequence: string;
    };
    lastReadSequence: string;
  };
  const { conversations } = await api<{ conversations: Summary[] }>(
    base + "?page_size=50",
    token,
  );
  const items = await Promise.all(
    (conversations ?? []).map(async ({ conversation: c, lastReadSequence }) => {
      const meta = api<{
        participants: { identityId: string; displayName?: string }[];
      }>(base + "/" + c.id, token).catch(() => null);
      const { messages = [] } = await api<{
        messages: {
          message: {
            id: string;
            content: string;
            senderId: string;
            sequence: string;
            createdAt: string;
          };
        }[];
      }>(base + "/" + c.id + "/messages?page_size=50", token);
      const contextType = c.type.replace("CONVERSATION_TYPE_", "");
      const participants = (await meta)?.participants ?? [];
      const peer = participants
        .find((p) => p.identityId !== user.id)
        ?.displayName?.trim();
      const name =
        peer && !/^test\s+user$/i.test(peer)
          ? peer
          : contextType === "APPLICATION"
            ? "Обсуждение отклика"
            : user.role === "CANDIDATE"
              ? "Представитель компании"
              : "Соискатель";
      return {
        conversationId: c.id,
        contextType,
        applicationId: contextType === "APPLICATION" ? c.contextId : undefined,
        participantName: name,
        participantInitials: name
          .split(/\s+/)
          .slice(0, 2)
          .map((p) => p[0])
          .join("")
          .toUpperCase(),
        participantSubtitle: "",
        readOnly: c.status !== "CONVERSATION_STATUS_ACTIVE",
        unreadCount:
          Number(c.lastMessageSequence) - Number(lastReadSequence ?? 0),
        messages: messages
          .sort(
            (a, b) => Number(a.message.sequence) - Number(b.message.sequence),
          )
          .map(({ message: m }) => ({
            messageId: m.id,
            conversationId: c.id,
            senderId: m.senderId,
            senderName: m.senderId === user.id ? "Вы" : name,
            body: m.content,
            createdAt: m.createdAt,
            reactions: [],
          })),
      };
    }),
  );
  return NextResponse.json({ conversations: items });
}
async function admin(
  req: NextRequest,
  token: string,
  id: string,
  owner: boolean,
) {
  const base = "/api/v1/companies/" + id;
  const { company } = await api<{
    company: {
      details: {
        name: string;
        description: string;
        websiteUrl: string;
        registration?: { legalName: string; country: string; number: string };
      };
      version: string;
      verificationState: string;
    };
  }>(base, token);
  const hrisConfig = {
    systemName: "1С (демонстрация)",
    connected: false,
    deliveries: [],
    exportOnOfferAccepted: false,
    importHireConfirmation: false,
    endpointUrl: "",
    signingKeyFingerprint: "",
    lastTransferredSummary: "Обмен отключён",
  };
  if (req.method === "PATCH" || req.method === "POST") {
    const input = await req.json();
    if (input.action === "update_company_profile" && req.method === "PATCH") {
      const row = z
        .object({
          version: z.string().regex(/^[1-9]\d*$/),
          name: z.string().trim().min(1).max(200),
          website: z
            .string()
            .trim()
            .regex(/^(https?:\/\/.+)?$/),
          description: z.string().trim(),
          legalName: z.string().trim(),
          country: z
            .string()
            .trim()
            .toUpperCase()
            .regex(/^([A-Z]{2})?$/),
          registrationNumber: z.string().trim(),
        })
        .parse(input);
      return NextResponse.json(
        await api(
          base,
          token,
          {
            expectedVersion: row.version,
            details: {
              name: row.name,
              description: row.description,
              websiteUrl: row.website,
              registration: {
                legalName: row.legalName,
                country: row.country,
                number: row.registrationNumber,
              },
            },
          },
          "PUT",
        ),
      );
    }
    if (input.action === "submit_verification" && req.method === "POST")
      return NextResponse.json(
        await api(base + "/verification-requests", token, {
          expectedCompanyVersion: z
            .string()
            .regex(/^[1-9]\d*$/)
            .parse(input.version),
          createRequestId: crypto.randomUUID(),
        }),
      );
    const result = await membershipAction(
      base,
      token,
      company.version,
      input,
      req.method,
    );
    if (result) return NextResponse.json(result);
    if (input.action !== "simulate_hris" || req.method !== "POST")
      throw new GatewayError(501, "Операция Company не подключена");
    return NextResponse.json({
      hrisConfig: {
        ...hrisConfig,
        simulation: {
          count: 1,
          at: new Date().toISOString(),
          exportEnabled: false,
          importEnabled: false,
        },
      },
    });
  }
  return NextResponse.json({
    company: {
      ...company.details,
      canManage: owner,
      companyId: id,
      version: company.version,
      verification: company.verificationState.replace(
        "VERIFICATION_STATE_",
        "",
      ),
      legalName: company.details.registration?.legalName ?? "",
      country: company.details.registration?.country ?? "",
      registrationNumber: company.details.registration?.number ?? "",
      website: company.details.websiteUrl,
      verified: company.verificationState === "VERIFICATION_STATE_VERIFIED",
      departments: [],
    },
    members: await roster(base, token, owner),
    auditEvents: owner ? await verificationHistory(base, token) : [],
    hrisConfig,
  });
}
export async function domain(
  req: NextRequest,
  path: string[],
  session: ServerSessionPayload | null,
): Promise<Response> {
  const [area, id, sub] = path;
  const token = session?.accessToken,
    user = session?.user;
  const method = req.method;
  const read = method === "GET";
  if (
    area === "vacancies" &&
    !sub &&
    (read || (!id && method === "POST") || (id && method === "PATCH"))
  )
    return vacancies(req, id, token, user);
  if (!user || !token) throw new GatewayError(401, "Войдите в систему");
  if (
    area === "candidates" &&
    !sub &&
    (read || (id === "me" && ["PATCH", "POST"].includes(method)))
  )
    return candidates(req, id, token, user);
  if (area === "resumes" && id && !sub && read)
    return downloadResume(id, token);
  if (
    (area === "applications" &&
      ((read &&
        (!sub ||
          sub === "offer" ||
          (id && sub === "resume" && path.length === 3))) ||
        (!sub && (id ? method === "PATCH" : method === "POST")))) ||
    (area === "interviews" && (read || (sub === "join" && method === "POST")))
  )
    return hiring(req, path, token, user);
  if (area === "notifications" && !id && read) {
    const { notifications } = await api<{ notifications: unknown[] }>(
      "/api/v1/notifications/inbox?page_size=50",
      token,
    );
    return NextResponse.json({ notifications, unreadCount: 0 });
  }
  if (area === "conversations" && !id && (read || method === "POST"))
    return conversations(req, token, user);
  if (area === "assessments" && id && (user.candidateId || user.companyId))
    return assessmentSession(req, path, token);
  if (area === "assessments" && !id && read) {
    if (user.companyId) {
      const { templates } = await api<{
        templates: { id: string; title: string }[];
      }>(
        "/api/v1/assessment/companies/" +
          user.companyId +
          "/templates?page_size=50",
        token,
      );
      return NextResponse.json({
        assessments: [],
        checklists: templates.map((t) => ({
          ...t,
          checklistId: t.id,
          criteria: [],
        })),
      });
    }
    const { assessments } = await api<{ assessments: unknown[] }>(
      "/api/v1/assessment/me/sessions?page_size=50",
      token,
    );
    return NextResponse.json({ assessments, checklists: [] });
  }
  if (
    area === "admin" &&
    !id &&
    user.companyId &&
    user.role === "COMPANY_ADMIN" &&
    (read || method === "POST" || method === "PATCH")
  )
    return admin(req, token, user.companyId, user.companyRole === "OWNER");
  throw new GatewayError(501, "Операция не подключена к доменному сервису");
}
