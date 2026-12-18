"use client";
import { clientId } from "@/lib/client-id";
import { useEffect, useRef, useState } from "react";
import { vacancyPage } from "@/domain/vacancy-page";
import { Button } from "@/components/ui/button";

export function VacancyFrame({ value }: { value: string }) {
  const frame = useRef<HTMLIFrameElement>(null);
  const [height, setHeight] = useState(600);
  const [consent, setConsent] = useState("");
  const page = vacancyPage(value);
  const showMedia = consent === value;
  useEffect(() => {
    const target = frame.current!;
    const nonce = clientId().replaceAll("-", "");
    const policy =
      "default-src 'none'; base-uri 'none'; form-action 'none'; style-src 'unsafe-inline'; script-src 'nonce-" +
      nonce +
      "';" +
      (showMedia ? " img-src https:; media-src https:;" : "");
    // Only this sizing script can run. The document has an opaque origin.
    const head =
      '<meta http-equiv="Content-Security-Policy" content="' +
      policy +
      '"><meta name="referrer" content="no-referrer"><style>body{display:flow-root;margin:0;font:16px/1.55 system-ui;overflow-wrap:anywhere}*{box-sizing:border-box}img,video{max-width:100%}@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}</style>';
    const script =
      '<script nonce="' +
      nonce +
      '">new ResizeObserver(()=>parent.postMessage({jobHeight:Math.ceil(document.body.getBoundingClientRect().height)},"*")).observe(document.body)</script>';
    function resize(e: MessageEvent) {
      if (
        e.source === target.contentWindow &&
        Number.isFinite(e.data?.jobHeight)
      )
        setHeight(Math.max(100, Math.min(12000, e.data.jobHeight + 2)));
    }
    window.addEventListener("message", resize);
    target.srcdoc = page.html
      .replace("<head>", () => "<head>" + head)
      .replace("</body>", () => script + "</body>");
    return () => window.removeEventListener("message", resize);
  }, [page.html, showMedia]);
  return (
    <div className="overflow-hidden rounded-xl bg-white">
      {page.media && !showMedia && (
        <div className="flex flex-wrap items-center justify-between gap-2 bg-muted p-3 text-xs text-foreground">
          Фото и видео загружаются с внешних сайтов.
          <Button type="button" size="sm" onClick={() => setConsent(value)}>
            Загрузить медиа
          </Button>
        </div>
      )}
      <iframe
        ref={frame}
        title="Страница работодателя"
        sandbox="allow-scripts"
        referrerPolicy="no-referrer"
        className="block w-full border-0"
        style={{ height }}
      />
    </div>
  );
}
