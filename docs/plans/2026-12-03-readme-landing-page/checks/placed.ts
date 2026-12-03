import { blocks, codeLines, opensWithFence, plain, sentences } from "./markdown";
import type { Block } from "./markdown";
import { PAGES } from "./movemap";
import type { Unit } from "./movemap";
import type { Checked, Finding, Read } from "./result";

const README = "README.md";

// The files in which the instead of a retired unit may stand.
const ELSEWHERE = [
  README, ...PAGES, "docs/specs/2026-11-13-rollproof-design.md",
  ".github/workflows/rollproof-go-install.yml", "hack/actioncheck/main.go",
];

// The heading of each block in which the blocks hold x: a sentence with the
// plain text of x, or, when x is code, a code block with its lines.
function holders(found: Block[], x: string, code: boolean): string[] {
  if (code) {
    const lines = codeLines(x);
    return found.filter((block) => block.kind === "code" && codeLines(block.text) === lines)
      .map((block) => block.heading);
  }
  const words = plain(x);
  return found.flatMap((block) =>
    sentences(block).filter((sentence) => plain(sentence) === words).map(() => block.heading));
}

// The text with each link as its text.
function linkless(text: string): string {
  return text.replace(/\[([^\]]*)\]\([^)]*\)/g, "$1");
}

// The text with each link as its text, and each parenthesis that holds
// "design" removed with the space before it.
function uncited(text: string): string {
  return linkless(text).replace(/\s*\([^()]*design[^()]*\)/g, "");
}

// The check placed. A finding is a unit whose words are not under the
// heading that its row names, in the README or on its page, or are in that
// file twice. It counts the units looked for.
export function placed(units: Unit[], read: Read): Checked {
  const look = looker(read);
  const findings: Finding[] = [];
  let counted = 0;
  for (const unit of units) {
    // A retired unit whose instead has no words has nothing to look for.
    if (unit.outcome === "retired" && plain(unit.instead ?? "") === "") {
      continue;
    }
    counted++;
    const fault = citationFault(unit) ?? placeFault(unit, look, read);
    if (fault !== undefined) {
      findings.push({ where: `map:${unit.n}`, what: fault });
    }
  }
  return { counted, findings };
}

const LACKS = "Its row lacks a field that its outcome needs; the check map names it.";

// The two questions that placed asks of a file, each answered by a fault
// or undefined. once: does path hold x once, under heading? quoted: does
// path hold quote under heading?
type Look = {
  once: (path?: string, x?: string, heading?: string, code?: boolean) => string | undefined;
  quoted: (path?: string, heading?: string, quote?: string) => string | undefined;
};

// A Look that reads each file once.
function looker(read: Read): Look {
  const parsed = new Map<string, Block[]>();
  const blocksOf = (path: string) => {
    if (!parsed.has(path)) {
      parsed.set(path, blocks(read(path)));
    }
    return parsed.get(path) as Block[];
  };
  return {
    once: (path, x, heading, code = false) => {
      if (path === undefined || x === undefined || heading === undefined) {
        return LACKS;
      }
      const headings = holders(blocksOf(path), x, code);
      if (headings.length !== 1) {
        return `${path} holds its words ${headings.length} times, where once is wanted.`;
      }
      return headings[0] === heading ? undefined
        : `${path} holds its words under "${headings[0]}", not under "${heading}".`;
    },
    quoted: (path, heading, quote) => {
      if (path === undefined || heading === undefined || quote === undefined) {
        return LACKS;
      }
      return holders(blocksOf(path), quote, false).includes(heading) ? undefined
        : `${path} has no sentence "${quote}" under "${heading}".`;
    },
  };
}

// The fault when the unit is not where its outcome puts it, or undefined.
function placeFault(unit: Unit, look: Look, read: Read): string | undefined {
  const x = unit.now ?? unit.text;
  const code = unit.kind === "code";
  const asMoves = () => look.once(unit.page, x, unit.heading, code);
  const asThere = () => look.quoted(unit.page, unit.heading, unit.quote);
  switch (unit.outcome) {
    case "stays":
      return look.once(README, x, unit.in, code);
    case "copied":
      return look.once(README, x, unit.in, code) ?? asMoves();
    case "moves":
      return asMoves();
    case "there":
      return asThere();
    case "short":
      // A short that opens with a fence is code, compared by its lines.
      return look.once(README, unit.short, unit.in,
        unit.short !== undefined && opensWithFence(unit.short))
        ?? (unit.full === "moves" ? asMoves() : unit.full === "there" ? asThere()
          : "Its full is neither moves nor there.");
    case "retired":
      return insteadFault(unit.instead as string, read);
    default:
      return "It has no outcome that places it.";
  }
}

// When changed is citation alone, the fault if now neither keeps the
// citation, in the page's form, nor removes it. By plain, with each link
// read as its text: kept is text equal to now; removed is text without
// each parenthesis that holds "design" equal to now.
function citationFault(unit: Unit): string | undefined {
  if (unit.changed?.length !== 1 || unit.changed[0] !== "citation") {
    return undefined;
  }
  const now = plain(linkless(unit.now ?? ""));
  const kept = plain(linkless(unit.text)) === now;
  const removed = plain(uncited(unit.text)) === now;
  return kept || removed ? undefined
    : "Its now neither keeps its citation nor is its text without it.";
}

// The fault when no file of ELSEWHERE holds instead, by plain text. It
// reads the files in order and stops at the first that holds it.
function insteadFault(instead: string, read: Read): string | undefined {
  const words = plain(instead);
  return ELSEWHERE.some((path) => plain(read(path)).includes(words)) ? undefined
    : "Its instead is in no file where it may stand.";
}
