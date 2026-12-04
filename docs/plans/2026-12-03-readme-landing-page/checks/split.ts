// The command bun PLAN/checks/split.ts. It reads README.md at BASE with
// git show and prints its units in order, one Unit a line as JSON: n,
// section, kind, text, and lead for an item that a unit above leads into.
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
  const lists: List[] = [];
  let section = "";
  for (const block of blocks(readme)) {
    if (block.kind === "heading" && SECTION.test(block.text)) {
      section = block.text.replace(/^#+/, "").trim();
    }
    const above = listOf(block, lists, units.at(-1))?.above;
    const colon = above?.text.endsWith(":") ? above : undefined;
    pieces(block).forEach((text, i) => {
      const unit: Unit = { n: units.length + 1, section, kind: kindOf(block), text };
      // The colon's unit decides. An item with no unit above it leads in
      // from nothing, and has no lead.
      const nearest = () => units.findLast((earlier) => earlier.lead === undefined);
      const from = block.kind !== "item" || i > 0 ? undefined
        : colon ?? (leads(text) ? nearest() : undefined);
      units.push(from === undefined ? unit : { ...unit, lead: from.n });
    });
  }
  return units;
}

// A list still open: the depth of its items, and the unit just above its
// first item.
type List = { depth: number; above: Unit | undefined };

// The list that an item block is in, or undefined for a block that is no
// item. A block closes each open list deeper than its own depth, and a
// block that is no item closes the one at its depth too. An item opens a
// list at its depth when none is open there.
function listOf(block: Block, lists: List[], above: Unit | undefined): List | undefined {
  const depth = block.text.search(/\S/);
  const item = block.kind === "item";
  while (lists.length > 0 && closes(lists[lists.length - 1], depth, item)) {
    lists.pop();
  }
  if (!item) {
    return undefined;
  }
  if (lists.at(-1)?.depth !== depth) {
    lists.push({ depth, above });
  }
  return lists.at(-1);
}

function closes(list: List, depth: number, item: boolean): boolean {
  return list.depth > depth || (!item && list.depth === depth);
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

// README.md at BASE, or undefined when git cannot be started or fails.
function readmeAtBase(): string | undefined {
  try {
    const shown = Bun.spawnSync(["git", "show", `${BASE}:README.md`]);
    return shown.exitCode === 0 ? shown.stdout.toString() : undefined;
  } catch {
    // Bun.spawnSync throws when git is not on the PATH.
    return undefined;
  }
}

if (import.meta.main) {
  const readme = readmeAtBase();
  if (readme === undefined) {
    process.exit(2);
  }
  for (const unit of split(readme)) {
    console.log(JSON.stringify(unit));
  }
}
