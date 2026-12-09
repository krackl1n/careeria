import crypto from "crypto";

export interface GatewayCallOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  path: string;
  body?: unknown;
  accessToken?: string;
  timeoutMs?: number;
}

export interface GatewayCallResult<T> {
  ok: boolean;
  reachable: boolean;
  status: number;
  data?: T;
  errorMessage?: string;
  requestId: string;
}

export function getBffMode(): "auto" | "gateway" | "demo" {
  const raw = (process.env.BFF_MODE || "auto").toLowerCase();
  if (raw === "gateway" || raw === "demo") return raw;
  return "auto";
}

export function getApiGatewayUrl(): string {
  return (process.env.API_GATEWAY_URL || "http://localhost:8080").replace(/\/+$/, "");
}

export async function callApiGateway<T>(
  options: GatewayCallOptions
): Promise<GatewayCallResult<T>> {
  const requestId = crypto.randomUUID();
  const mode = getBffMode();
  if (mode === "demo") {
    return {
      ok: false,
      reachable: false,
      status: 0,
      requestId,
    };
  }

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), options.timeoutMs ?? 1200);

  try {
    const headers: Record<string, string> = {
      Accept: "application/json",
      "X-Request-ID": requestId,
    };
    if (options.body !== undefined) {
      headers["Content-Type"] = "application/json";
    }
    if (options.accessToken) {
      headers["Authorization"] = `Bearer ${options.accessToken}`;
    }

    const res = await fetch(`${getApiGatewayUrl()}${options.path}`, {
      method: options.method ?? "GET",
      headers,
      body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
      signal: controller.signal,
      cache: "no-store",
    });

    const respReqId = res.headers.get("x-request-id") || requestId;
    const text = await res.text();
    const parsed = text ? (JSON.parse(text) as T & { error?: { message?: string } }) : undefined;

    if (!res.ok) {
      return {
        ok: false,
        reachable: true,
        status: res.status,
        errorMessage:
          (parsed as { error?: { message?: string } } | undefined)?.error?.message ||
          `API Gateway returned HTTP ${res.status}`,
        requestId: respReqId,
      };
    }

    return {
      ok: true,
      reachable: true,
      status: res.status,
      data: parsed as T,
      requestId: respReqId,
    };
  } catch {
    return {
      ok: false,
      reachable: false,
      status: 0,
      errorMessage: "API Gateway unreachable",
      requestId,
    };
  } finally {
    clearTimeout(timer);
  }
}

export async function checkGatewayHealth(): Promise<boolean> {
  if (getBffMode() === "demo") return false;
  const res = await callApiGateway<unknown>({
    path: "/.well-known/openid-configuration",
    timeoutMs: 600,
  });
  return res.reachable;
}
