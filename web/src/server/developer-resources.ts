import { getApiGatewayUrl } from "./gateway";

// Only fixed, public gateway resources are exposed. Never forward browser credentials.
export async function developerResource(path: string, mime: string) {
  try {
    const upstream = await fetch(getApiGatewayUrl() + path, {
      cache: "no-store",
      redirect: "error",
      signal: AbortSignal.timeout(12000),
    });
    if (upstream.ok)
      return new Response(upstream.body, {
        headers: { "Content-Type": mime, "Cache-Control": "no-store" },
      });
    if (upstream.status === 400)
      return Response.json(
        { error: "Проверьте параметры запроса" },
        { status: 400 },
      );
  } catch {}
  return Response.json(
    { error: "Ресурс API временно недоступен" },
    { status: 503 },
  );
}
