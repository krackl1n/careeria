import { describe, expect, it } from "vitest";
import {
  decodeSignedSession,
  encodeSignedSession,
  generatePkcePair,
} from "@/server/session";
import { getPersonaUser } from "./fixtures/store";

describe("Server BFF Session & PKCE Security", () => {
  it("signs and verifies HttpOnly session tokens and rejects tampered payloads", () => {
    const user = getPersonaUser("CANDIDATE");
    const signed = encodeSignedSession({
      sessionId: "sess-123",
      user,
      accessToken: "jwt-access-123",
      refreshToken: "opaque-refresh-456",
      issuedAt: 1700000000000,
    });

    const decoded = decodeSignedSession(signed);
    expect(decoded?.sessionId).toBe("sess-123");
    expect(decoded?.user.email).toBe("dmitry.sokolov@mail.ru");

    const tampered = `${signed.slice(0, -4)}aaaa`;
    expect(decodeSignedSession(tampered)).toBeNull();
  });

  it("generates RFC 7636 S256 PKCE verifier and challenge pairs", () => {
    const pkce = generatePkcePair();
    expect(pkce.codeVerifier.length).toBeGreaterThanOrEqual(40);
    expect(pkce.codeChallenge.length).toBeGreaterThanOrEqual(40);
    expect(pkce.codeVerifier).not.toBe(pkce.codeChallenge);
  });
});
