import { describe, expect, it } from "vitest";
import {
  decodeSignedSession,
  encodeSignedSession,
  saveSession,
  forgetSession,
  generatePkcePair,
} from "./session";
import type { SessionUser } from "@/domain/types";

describe("Server BFF Session & PKCE Security", () => {
  it("signs and verifies HttpOnly session tokens and rejects tampered payloads", () => {
    const user = {
      role: "CANDIDATE",
      email: "user@example.invalid",
    } as SessionUser;
    const payload = {
      sessionId: "sess-123",
      user,
      accessToken: "jwt-access-123",
      refreshToken: "opaque-refresh-456",
      issuedAt: 1700000000000,
    };
    saveSession(payload);
    const signed = encodeSignedSession(payload);
    expect(Buffer.from(signed.split(".")[0], "base64url").toString()).toBe(
      JSON.stringify({ sessionId: payload.sessionId }),
    );
    const decoded = decodeSignedSession(signed);
    expect(decoded?.sessionId).toBe("sess-123");
    expect(decoded?.user.email).toBe("user@example.invalid");

    const tampered = `${signed.slice(0, -4)}aaaa`;
    expect(decodeSignedSession(tampered)).toBeNull();
    forgetSession(payload.sessionId);
    expect(decodeSignedSession(signed)).toBeNull();
  });

  it("generates RFC 7636 S256 PKCE verifier and challenge pairs", () => {
    const pkce = generatePkcePair();
    expect(pkce.codeVerifier.length).toBeGreaterThanOrEqual(40);
    expect(pkce.codeChallenge.length).toBeGreaterThanOrEqual(40);
    expect(pkce.codeVerifier).not.toBe(pkce.codeChallenge);
  });
});
