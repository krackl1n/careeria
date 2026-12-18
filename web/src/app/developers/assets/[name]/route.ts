import { developerResource } from "@/server/developer-resources";
export async function GET(
  _: Request,
  context: { params: Promise<{ name: string }> },
) {
  const { name } = await context.params;
  if (name === "swagger-ui.css")
    return developerResource("/swagger/swagger-ui.css", "text/css");
  if (name === "swagger-ui-bundle.js")
    return developerResource(
      "/swagger/swagger-ui-bundle.js",
      "application/javascript",
    );
  return new Response(null, { status: 404 });
}
