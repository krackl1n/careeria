import { isPage, vacancyPage } from "./vacancy-page";
import { parseDocument } from "htmlparser2";
type ChildNode = ReturnType<typeof parseDocument>["children"][number];

const allowed = new Set([
  "p",
  "h2",
  "h3",
  "ul",
  "ol",
  "li",
  "strong",
  "em",
  "u",
  "s",
  "code",
  "blockquote",
  "br",
  "hr",
]);
const aliases = new Map([
  ["b", "strong"],
  ["i", "em"],
  ["h1", "h2"],
  ["div", "p"],
]);
const excluded = new Set([
  "script",
  "style",
  "iframe",
  "svg",
  "math",
  "object",
  "template",
  "noscript",
  "form",
  "textarea",
  "video",
  "audio",
]);
export type Fragment = string | { tag: string; children: Fragment[] };
const escapeText = (text: string) =>
  text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");

function clean(nodes: ChildNode[], depth = 0): Fragment[] {
  if (depth > 32) return [];
  return nodes.flatMap<Fragment>((node) => {
    if (node.type === "text") return [node.data];
    if (node.type !== "tag" || excluded.has(node.name)) return [];
    const tag = aliases.get(node.name) ?? node.name;
    const children = clean(node.children, depth + 1);
    return allowed.has(tag) ? [{ tag, children }] : children;
  });
}
function serialize(nodes: Fragment[], plain: boolean): string {
  return nodes
    .map((n) => {
      if (typeof n === "string") return plain ? n : escapeText(n);
      const { tag, children } = n;
      if (tag === "br" || tag === "hr") return plain ? " " : "<" + tag + ">";
      const text = serialize(children, plain);
      if (plain)
        return /^(p|h2|h3|li|blockquote)$/.test(tag) ? text + " " : text;
      return "<" + tag + ">" + text + "</" + tag + ">";
    })
    .join("");
}
export const maxDescription = 32000;
export function descriptionContent(raw: string, forceHtml = false) {
  const value = raw.slice(0, maxDescription);
  if (isPage(value)) {
    const page = vacancyPage(value);
    return {
      nodes: [] as Fragment[],
      rich: true,
      text: page.text,
      html: page.html,
      length: Array.from(page.text).length,
    };
  }
  const rich = forceHtml || /^\s*<(?:[a-z][\w-]*\b|!--)/i.test(value);
  // Only text and known formatting elements survive. No user attributes or URLs.
  const nodes: Fragment[] = rich
    ? clean(parseDocument(value).children)
    : value.split(/\r?\n/).map((line) => ({ tag: "p", children: [line] }));
  const text = serialize(nodes, true)
    .replace(/[\u200B-\u200D\uFEFF]/g, "")
    .replace(/\s+/g, " ")
    .trim();
  return {
    nodes,
    rich,
    text,
    html: serialize(nodes, false),
    length: Array.from(text).length,
  };
}

export function experienceLabel(years: number, english = false) {
  if (!years) return english ? "No experience required" : "Без опыта";
  if (english) return years + "+ " + (years === 1 ? "year" : "years");
  const unit =
    years % 100 >= 11 && years % 100 <= 14
      ? "лет"
      : years % 10 === 1
        ? "года"
        : "лет";
  return "От " + years + " " + unit;
}

export const sampleDescription = `<blockquote><p><strong>Команда городских доставок</strong></p><p>Помогите курьерам выбирать короткие маршруты, а покупателям узнавать точное время доставки.</p></blockquote>
<h2>Чем предстоит заниматься</h2>
<ul><li><p>Проектировать API для расчёта маршрутов и отслеживания заказов.</p></li><li><p>Искать причины задержек по метрикам и трассировкам.</p></li><li><p>Вместе с аналитиком проверять, как изменения влияют на время в пути.</p></li></ul>
<h2>Что важно для команды</h2><p>Вы пишете на <strong>Go</strong>, читаете планы запросов PostgreSQL и умеете объяснить, что произойдёт при повторной доставке события в Kafka.</p>
<h2>Как мы работаем</h2><p>В первые две недели с вами будет работать наставник. Первая задача — разобраться, почему курьер иногда получает два уведомления об одном заказе.</p>
<hr><h3>Как проходит отбор</h3><ol><li><p>Знакомство с рекрутером, 20 минут.</p></li><li><p>Совместное решение задачи с инженером, 60 минут.</p></li><li><p>Встреча с руководителем команды, 30 минут.</p></li></ol>`;
