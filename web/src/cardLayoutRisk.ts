import viewports from "../../server/card_viewports.json";
import { nodeValue, visible, type Node } from "./cardDesign";

export type PreviewFamily = keyof typeof viewports;
export const previewViewports = viewports;

export function previewLayoutRisks(
  root: Node,
  state: any,
  family: PreviewFamily,
  lang: "en" | "zh",
  familyRows: number,
  textWidth: (text: string, fontSize: number, weight: string) => number,
  legacy = false,
) {
  const risks = new Map<string, string>();
  function visit(node: Node, item: any, width: number, fixedContainer: boolean) {
    if (!legacy && !visible(node, state, item)) return;
    const inner = Math.max(0, width - 2 * (node.padding ?? 0));
    fixedContainer ||= ["row", "column", "grid", "list"].includes(node.type) && node.flex === 0;
    if (node.type === "text" && (fixedContainer || node.flex === 0)) {
      const source = item ? item.fields : state?.fields;
      const field = source?.[node.bind?.split(".")[1] ?? ""];
      const text = nodeValue(node, field, lang);
      const size = node.font_size ?? 13;
      if (text.split("\n").some(line => textWidth(line, size, node.weight ?? "regular") > inner)) {
        risks.set(node.id, "fixed-text");
      } else if (fixedContainer && node.bind && field?.value == null) {
        risks.set(node.id, "sample");
      }
    }
    for (const child of node.children ?? []) visit(child, item, inner, fixedContainer);
    if (node.row) {
      const row = node.row;
      const rows = (state?.items ?? []).filter((item: any) => legacy || visible(row, state, item));
      for (const record of rows.slice(0, Math.min(familyRows, node.limit ?? 3))) {
        visit(row, record, inner, fixedContainer);
      }
      if (!rows.length && fixedContainer) risks.set(row.id, "sample");
    }
  }
  visit(root, undefined, viewports[family].width, false);
  return Array.from(risks, ([id, reason]) => ({ id, reason }));
}
