// The command bun PLAN/checks/split.ts. It reads README.md at BASE with
// git show and prints its units in order, one Unit a line as JSON: n,
// section, kind, text, and lead for an item that is no sentence by itself.
// It gives no outcome. When git fails, it prints nothing and exits 2.
import { blocks, sentences } from "./markdown";
import type { Block } from "./markdown";
import type { Unit } from "./movemap";

// The commit whose README.md the map is made from.
const BASE = "cfd7e76";

// A heading that names a section: ## or ###.
const SECTION = /^#{2,3}\s/;
// A piece that is only a bold label, with its marker and stop, as **Pass**.
const BOLD_LABEL = /^\s*(?:(?:[-*]|\d+\.)\s+)?\*\*[^*]+\*\*[.?!]?$/;
// The marker that begins an item.
const MARKER = /^(?:[-*]|\d+\.)\s+/;

// The units of one README, in order, with n from 1. Every line that is
// not blank is in exactly one unit. It reads no file.
export function split(readme: string): Unit[] {
  const units: Unit[] = [];
  let section = "";
  for (const block of blocks(readme)) {
    if (block.kind === "heading" && SECTION.test(block.text)) {
      section = block.text.replace(/^#+/, "").trim();
    }
    pieces(block).forEach((text, i) => {
      const unit: Unit = { n: units.length + 1, section, kind: kindOf(block), text };
      // An item with no unit above it leads in from nothing, and has no lead.
      const from = block.kind === "item" && i === 0 && leads(text)
        ? units.findLast((above) => above.lead === undefined) : undefined;
      units.push(from === undefined ? unit : { ...unit, lead: from.n });
    });
  }
  return units;
}

function kindOf(block: Block): Unit["kind"] {
  return block.kind === "paragraph" ? "sentence" : block.kind;
}

// The texts of a block's units: a code block whole, and else the pieces
// that sentences gives, a bold label joined to the next, without leading
// spaces.
function pieces(block: Block): string[] {
  if (block.kind === "code") {
    return [block.text];
  }
  const found: string[] = [];
  let label = "";
  for (const piece of sentences(block)) {
    const text = label === "" ? piece.trimStart() : `${label} ${piece.trimStart()}`;
    label = "";
    if (BOLD_LABEL.test(text)) {
      label = text;
    } else {
      found.push(text);
    }
  }
  if (label !== "") {
    found.push(label);
  }
  return found;
}

// Whether the first unit of an item leads in from the unit above: its
// first letter after the marker is small, or it ends in no ., ?, ! or :.
function leads(text: string): boolean {
  const first = /\p{L}/u.exec(text.replace(MARKER, ""))?.[0] ?? "";
  return /\p{Ll}/u.test(first) || !/[.?!:]$/.test(text);
}

if (import.meta.main) {
  const shown = Bun.spawnSync(["git", "show", `${BASE}:README.md`]);
  if (shown.exitCode !== 0) {
    process.exit(2);
  }
  for (const unit of split(shown.stdout.toString())) {
    console.log(JSON.stringify(unit));
  }
}
