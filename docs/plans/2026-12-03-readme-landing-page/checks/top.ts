import { blocks, linksOf, slug } from "./markdown";
import type { Block } from "./markdown";
import type { Checked, Finding } from "./result";

const README = "README.md";

// The last line on which the contents list may end.
const LAST_LINE = 25;

// The section that the contents must name.
const CI = "Use it in CI";

// The check top. A finding is a contents list that ends after line 25, or
// lacks a link for a section. It counts sections.
export function top(readme: string): Checked {
  const found = blocks(readme);
  const findings: Finding[] = [];
  const add = (line: number, what: string) => findings.push({ where: `${README}:${line}`, what });
  const contents = firstItems(found);
  const last = contents.at(-1);
  const lastLine = last === undefined ? 0 : last.line + last.text.split("\n").length - 1;
  if (lastLine > LAST_LINE) {
    add(lastLine, `The contents list ends on line ${lastLine}, after line ${LAST_LINE}.`);
  }
  const anchors = contents.flatMap(linksOf).map((link) => link.target)
    .filter((target) => target.startsWith("#")).map((target) => target.slice(1));
  // One seen serves every heading of the file, so that a repeat is numbered.
  const seen = new Map<string, number>();
  const sections = found.filter((block) => block.kind === "heading")
    .map((block) => ({ block, anchor: slug(block.heading, seen) }))
    .filter(({ block }) => /^##(\s|$)/.test(block.text));
  const lacking = sections.filter(({ anchor }) => !anchors.includes(anchor));
  for (const { block, anchor } of lacking) {
    add(block.line,
      `The contents list has no link to the section "${block.heading}" (#${anchor}).`);
  }
  const wanted = sections.map(({ anchor }) => anchor);
  const given = anchors.filter((anchor) => wanted.includes(anchor));
  if (lacking.length === 0 && given.join("\n") !== wanted.join("\n")) {
    add(contents[0].line, "The contents list does not give the sections in their order.");
  }
  if (!sections.some(({ block }) => block.heading === CI)) {
    add(1, `The README has no section "${CI}".`);
  }
  return { counted: sections.length, findings };
}

// The first run of item blocks, or none when there is no item.
function firstItems(found: Block[]): Block[] {
  const first = found.findIndex((block) => block.kind === "item");
  if (first < 0) {
    return [];
  }
  let end = first + 1;
  while (end < found.length && found[end].kind === "item") {
    end++;
  }
  return found.slice(first, end);
}
