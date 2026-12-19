import { developerResource } from "@/server/developer-resources";
export function GET() {
  return developerResource(
    "/openapi/careeria.swagger.json",
    "application/json; charset=utf-8",
  );
}
