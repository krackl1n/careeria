import { parseDocument } from "htmlparser2";
type Node = ReturnType<typeof parseDocument>["children"][number];
const tags = new Set(
  "header main section article footer aside figure figcaption picture div span h1 h2 h3 h4 h5 h6 p br hr ol ul li dl dt dd b strong i em s u small mark sub sup code pre blockquote q cite address time details summary table thead tbody tr th td img video source".split(
    " ",
  ),
);
const attrs = new Set(
  "class id style title lang dir alt width height colspan rowspan open aria-label aria-hidden data-office data-lat data-lon".split(
    " ",
  ),
);
const escape = (s: string) =>
  s
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
export const isPage = (raw: string) =>
  /^\s*<(?:!doctype\s+html\b|html\b|style\b|body\b)/i.test(raw);
export function vacancyPage(source: string) {
  let css = "",
    media = false;
  let office: { name: string; lat: number; lon: number } | undefined;
  const copy: string[] = [];
  function render(nodes: Node[], depth = 0): string {
    if (depth > 32) return "";
    return nodes
      .map((n) => {
        if (n.type === "text") {
          copy.push(n.data);
          return escape(n.data);
        }
        if (n.type === "style") {
          css +=
            n.children
              .map((c) => (c.type === "text" ? c.data : ""))
              .join("")
              .replace(/</g, "\\3c ") + "\n";
          return "";
        }
        if (n.type !== "tag") return "";
        const tag = n.name === "body" ? "div" : n.name;
        if (["html", "head", "a"].includes(tag))
          return render(n.children, depth + 1);
        if (!tags.has(tag)) return "";
        const a = n.attribs;
        if (n.name === "body" && !Object.keys(a).length)
          return render(n.children, depth + 1);
        if (
          a["data-office"] &&
          a["data-lat"] &&
          a["data-lon"] &&
          Math.abs(+a["data-lat"]) <= 85 &&
          Math.abs(+a["data-lon"]) <= 180
        )
          office = {
            name: a["data-office"],
            lat: +a["data-lat"],
            lon: +a["data-lon"],
          };
        let attributes = "";
        for (const [key, value] of Object.entries(a)) {
          if (
            (key === "src" || key === "poster") &&
            ["img", "video", "source"].includes(tag) &&
            /^https:\/\//i.test(value)
          ) {
            media = true;
          } else if (!attrs.has(key)) continue;
          attributes += " " + key + '="' + escape(value) + '"';
        }
        if (tag === "video")
          attributes += ' controls playsinline preload="none"';
        const start = "<" + tag + attributes + ">";
        return ["br", "hr", "img", "source"].includes(tag)
          ? start
          : start + render(n.children, depth + 1) + "</" + tag + ">";
      })
      .join("");
  }
  const body = render(parseDocument(source).children);
  const text = copy
    .join(" ")
    .replace(/[\u200B-\u200D\uFEFF]/g, "")
    .replace(/\s+/g, " ")
    .trim();
  return {
    html:
      "<!doctype html><html><head><style>" +
      css.trim() +
      "</style></head><body>" +
      body +
      "</body></html>",
    text,
    media,
    office,
  };
}
