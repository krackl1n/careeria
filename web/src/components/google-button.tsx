"use client";
import { useEffect, useRef } from "react";
import { revision } from "@/domain/legal";
import Script from "next/script";
import { bffFetch } from "@/lib/bff-client";

type GoogleApi = {
  initialize(options: {
    client_id: string;
    nonce: string;
    callback: (value: { credential: string }) => void;
  }): void;
  renderButton(
    target: HTMLElement,
    options: { theme: string; size: string; text: string },
  ): void;
};
export function GoogleButton({
  onCredential,
  onError,
}: {
  onCredential: (credential: string) => void;
  onError: () => void;
}) {
  const target = useRef<HTMLDivElement>(null);
  const request = useRef<Promise<{ nonce: string; clientId: string }> | null>(
    null,
  );
  const active = useRef(false);
  useEffect(() => {
    active.current = true;
    return () => {
      active.current = false;
    };
  }, []);
  async function ready() {
    try {
      request.current ??= bffFetch("/api/bff/auth/google", {
        json: { termsRevision: revision },
      });
      const { nonce, clientId } = await request.current;
      if (!target.current) return;
      const api = (
        window as Window & { google?: { accounts: { id: GoogleApi } } }
      ).google?.accounts.id;
      if (!api) throw Error();
      api.initialize({
        client_id: clientId,
        nonce,
        callback: ({ credential }) => {
          if (active.current) onCredential(credential);
        },
      });
      api.renderButton(target.current, {
        theme: "outline",
        size: "large",
        text: "continue_with",
      });
    } catch {
      if (target.current) onError();
    }
  }
  return (
    <>
      <Script
        src="https://accounts.google.com/gsi/client"
        onReady={() => void ready()}
        onError={onError}
      />
      <div className="flex justify-center" ref={target} />
    </>
  );
}
