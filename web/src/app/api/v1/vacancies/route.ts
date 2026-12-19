import { developerResource } from "@/server/developer-resources";
export function GET(request: Request) {
  const query = new URL(request.url).searchParams;
  const size = query.get("pageSize") ?? "10";
  const cursor = query.get("pageToken");
  if (!/^[1-9]\d?$|^100$/.test(size) || (cursor && cursor.length > 4096))
    return Response.json(
      { error: "Укажите pageSize от 1 до 100 и корректный pageToken" },
      { status: 400 },
    );
  const params = new URLSearchParams({ pageSize: size });
  if (cursor) params.set("pageToken", cursor);
  return developerResource(
    "/api/v1/vacancies?" + params,
    "application/json; charset=utf-8",
  );
}
