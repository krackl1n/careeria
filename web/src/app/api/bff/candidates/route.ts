import { session } from "@/server/auth";
import { gateway, route } from "@/server/gateway";
import { grant } from "@/server/access";
import { entries } from "@/server/index-db";
import type { Card } from "@/server/candidates";

export const dynamic = "force-dynamic";

export const GET = route(async (req) => {
  const { user, accessToken } = await session(
    "RECRUITER",
    "HIRING_MANAGER",
    "COMPANY_ADMIN",
  );
  const q = req.nextUrl.searchParams.get("q")?.trim().toLowerCase() || "";
  for (const candidate of entries<string>("discoverable"))
    await grant(user.id, "candidate:" + candidate, ["view_candidate_profile"]);
  const cards: Card[] = [];
  let cursor = "";
  do {
    const query = new URLSearchParams({ pageSize: "50" });
    if (cursor) query.set("pageToken", cursor);
    const page = await gateway<{ candidates: Card[]; nextPageToken?: string }>(
      "/candidates?" + query,
      accessToken,
    );
    cards.push(...page.candidates);
    cursor = page.nextPageToken || "";
  } while (cursor);
  const candidates = cards.filter((c) =>
    [
      c.details.displayName,
      c.details.headline,
      c.details.location,
      ...c.skills.map((s) => s.displayName),
    ]
      .join(" ")
      .toLowerCase()
      .includes(q),
  );
  return { candidates };
});
