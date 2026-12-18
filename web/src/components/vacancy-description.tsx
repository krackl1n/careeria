import { isPage } from "@/domain/vacancy-page";
import { VacancyFrame } from "./vacancy-frame";
import { createElement, type ReactNode } from "react";
import { descriptionContent, type Fragment } from "@/domain/vacancy-content";

function render(nodes: Fragment[]): ReactNode {
  return nodes.map((node, key) => {
    if (typeof node === "string") return node;
    const empty = node.tag === "br" || node.tag === "hr";
    return createElement(
      node.tag,
      { key },
      empty ? undefined : render(node.children),
    );
  });
}
export function VacancyDescription({ value }: { value: string }) {
  if (isPage(value)) return <VacancyFrame value={value} />;
  const { nodes, rich } = descriptionContent(value);
  return rich ? (
    <div className="job-copy">{render(nodes)}</div>
  ) : (
    <p className="whitespace-pre-line [overflow-wrap:anywhere]">{value}</p>
  );
}
