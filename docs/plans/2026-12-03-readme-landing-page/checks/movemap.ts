// The move map's rows and loaders, the pages, and a file at BASE.
import { readFileSync } from "node:fs";
import { blocks, plain, sentences } from "./markdown";
import type { Checked, Finding, Read } from "./result";

// The commit whose README.md the map is made from.
const BASE = "cfd7e76";

// One row of move-map.jsonl, with the fields of the plan's table.
export type Unit = {
  n: number;
  section: string;
  kind: "heading" | "sentence" | "item" | "row" | "code";
  text: string;
  lead?: number;
  outcome?: "stays" | "short" | "moves" | "copied" | "there" | "retired";
  in?: string;
  page?: string;
  heading?: string;
  full?: "moves" | "there";
  short?: string;
  now?: string;
  changed?: ("citation" | "pointer" | "reference" | "form")[];
  quote?: string;
  cite?: "beside" | "closing" | "none";
  why?: "points" | "false" | "heading";
  instead?: string;
};

// One row of new-sentences.jsonl, with the fields of the plan's table.
export type NewSentence = {
  file: string;
  text: string;
  kind: "job" | "authority" | "opening" | "row" | "connects" | "corrects" | "amends" | "restates";
  source: string;
  replaces?: string;
};

// The seven pages of the plan's table "The headings of the pages".
export const PAGES: string[] = [
  "docs/first-run.md",
  "docs/configuration.md",
  "docs/background.md",
  "docs/github-actions.md",
  "docs/how-it-works.md",
  "docs/registries.md",
  "docs/testing.md",
];

// The section that Task 9 adds at the end of docs/github-actions.md.
const NEW_SECTION = {
  page: "docs/github-actions.md",
  heading: "9. A job without the action, and its run",
};

type Outcome = NonNullable<Unit["outcome"]>;

// The fields that each outcome needs, before the rules for cite and quote.
const NEEDS: Record<Outcome, (keyof Unit)[]> = {
  stays: ["in"],
  short: ["in", "short", "full", "page", "heading", "cite"],
  moves: ["page", "heading", "cite"],
  copied: ["page", "heading", "cite", "in"],
  there: ["page", "heading", "cite", "quote"],
  retired: ["why", "instead"],
};

// The values that a field of a unit may hold.
const UNIT_VALUES: [keyof Unit, readonly string[]][] = [
  ["kind", ["heading", "sentence", "item", "row", "code"]],
  ["outcome", Object.keys(NEEDS)],
  ["full", ["moves", "there"]],
  ["cite", ["beside", "closing", "none"]],
  ["why", ["points", "false", "heading"]],
];

const CHANGES = ["citation", "pointer", "reference", "form"];

const NEW_KINDS = [
  "job", "authority", "opening", "row", "connects", "corrects", "amends", "restates",
];

// The rows of a JSON Lines file, one value a line. It throws when the
// file is not there and on a line that is not JSON.
function rows(path: string): unknown[] {
  const lines = readFileSync(path, "utf8").split("\n");
  if (lines.at(-1) === "") {
    lines.pop();
  }
  return lines.map((line, i) => {
    try {
      return JSON.parse(line);
    } catch {
      throw new Error(`${path}:${i + 1} is not JSON`);
    }
  });
}

// The map's rows in order. It throws when the file is not there, on a
// line that is not JSON, on a row with no n, kind or text, and when n does
// not run from 1 with no gap.
export function loadMap(path: string): Unit[] {
  return rows(path).map((row, i) => {
    const fields = (typeof row === "object" && row !== null ? row : {}) as Record<string, unknown>;
    if (typeof fields.n !== "number" || typeof fields.kind !== "string"
      || typeof fields.text !== "string") {
      throw new Error(`${path}:${i + 1} has no n, kind or text`);
    }
    if (fields.n !== i + 1) {
      throw new Error(`${path}:${i + 1} has n ${fields.n}, where ${i + 1} is wanted`);
    }
    return row as Unit;
  });
}

// The rows of new-sentences.jsonl. It throws when the file is not there
// and on a line that is not JSON.
export function loadNew(path: string): NewSentence[] {
  return rows(path) as NewSentence[];
}

// A Read of the repository as it stood at a commit, by git show. It
// throws with git's message on a non-zero exit.
export function readAt(commit: string): Read {
  return (path) => {
    const shown = Bun.spawnSync(["git", "show", `${commit}:${path}`]);
    if (shown.exitCode !== 0) {
      throw new Error(shown.stderr.toString().trim());
    }
    return shown.stdout.toString();
  };
}

// A Read of the file at commit cfd7e76, by git show.
export const atBase: (path: string) => string = readAt(BASE);

// The rows of the map that one file is checked against: the units placed
// in path, by their page or, for README.md, by their in; and the new
// sentences whose file is path. A path that no row names gives none.
export function rowsFor(units: Unit[], news: NewSentence[], path: string):
  { units: Unit[]; news: NewSentence[] } {
  return {
    units: units.filter((unit) =>
      unit.page === path || (path === "README.md" && unit.in !== undefined)),
    news: news.filter((sentence) => sentence.file === path),
  };
}

// Whether a page gains the unit's words: the unit moves to it, is copied
// to it, or is short in the README with its full form moved to it.
export function movesTo(unit: Unit, page: string): boolean {
  return unit.page === page && (unit.outcome === "moves" || unit.outcome === "copied"
    || (unit.outcome === "short" && unit.full === "moves"));
}

// The check map. A finding is a row with a field missing for its outcome,
// a place that is not a heading of its page, or a quote that is not on its
// page. It counts rows.
export function wellFormed(units: Unit[], news: NewSentence[], read: Read): Checked {
  const findings: Finding[] = [];
  const pageText = written(read);
  for (const unit of units) {
    const add = (what: string) => findings.push({ where: `map:${unit.n}`, what });
    checkFields(unit, add);
    checkPlace(unit, pageText, add);
  }
  const numbers = new Set(units.map((unit) => String(unit.n)));
  news.forEach((sentence, i) => {
    checkNew(sentence, numbers, (what) => findings.push({ where: `new:${i + 1}`, what }));
  });
  return { counted: units.length + news.length, findings };
}

// The text of a page by read, or null for a page that read cannot give,
// for which it prints one Skipped line the first time.
function written(read: Read): (page: string) => string | null {
  const texts = new Map<string, string | null>();
  return (page) => {
    if (!texts.has(page)) {
      try {
        texts.set(page, read(page));
      } catch {
        console.log(`Skipped: the headings of ${page}, which is not written`);
        texts.set(page, null);
      }
    }
    return texts.get(page) ?? null;
  };
}

function missing(unit: Unit, field: keyof Unit): boolean {
  const value = unit[field];
  return value === undefined || (value === "" && field !== "instead");
}

function checkFields(unit: Unit, add: (what: string) => void) {
  for (const [field, allowed] of UNIT_VALUES) {
    const value = unit[field];
    if (value !== undefined && !allowed.includes(value as string)) {
      add(`Its ${field} ${JSON.stringify(value)} is not one of ${allowed.join(", ")}.`);
    }
  }
  if (unit.outcome === undefined) {
    add("It has no outcome.");
  } else if (Object.hasOwn(NEEDS, unit.outcome)) {
    const needs = [...NEEDS[unit.outcome]];
    if (unit.outcome === "stays" && unit.kind !== "heading" && unit.kind !== "code") {
      needs.push("cite");
    }
    if (unit.outcome === "short" && unit.full === "there") {
      needs.push("quote");
    }
    for (const field of needs.filter((need) => missing(unit, need))) {
      add(`It has no ${field}, which the outcome ${unit.outcome} needs.`);
    }
  }
  if ((unit.now === undefined) !== (unit.changed === undefined)) {
    add("It has one of now and changed without the other.");
  }
  if (unit.changed !== undefined && (!Array.isArray(unit.changed) || unit.changed.length === 0
    || unit.changed.some((change) => !CHANGES.includes(change)))) {
    add(`Its changed is not one or more of ${CHANGES.join(", ")}.`);
  }
}

function checkPlace(unit: Unit, pageText: (page: string) => string | null,
  add: (what: string) => void) {
  const { page, heading, quote } = unit;
  if (page === undefined) {
    return;
  }
  if (!PAGES.includes(page)) {
    add(`Its page ${page} is not one of the pages.`);
    return;
  }
  const text = pageText(page);
  const found = text === null ? [] : blocks(text);
  const isNew = page === NEW_SECTION.page && heading === NEW_SECTION.heading;
  if (text !== null && heading !== undefined && !isNew
    && !found.some((block) => block.kind === "heading" && block.heading === heading)) {
    add(`Its heading "${heading}" is not a heading of ${page}.`);
  }
  if (quote === undefined) {
    return;
  }
  const under = found.filter((block) => block.kind !== "heading" && block.heading === heading);
  if (!under.flatMap(sentences).some((sentence) => plain(sentence) === plain(quote))) {
    add(`Its quote is not a sentence under "${heading}" on ${page}.`);
  }
}

function checkNew(sentence: NewSentence, numbers: Set<string>, add: (what: string) => void) {
  for (const field of ["file", "text", "kind"] as const) {
    if (typeof sentence[field] !== "string" || sentence[field] === "") {
      add(`It has no ${field}.`);
    }
  }
  if (typeof sentence.source !== "string") {
    add("It has no source.");
  }
  if (sentence.kind !== undefined && !NEW_KINDS.includes(sentence.kind)) {
    add(`Its kind ${JSON.stringify(sentence.kind)} is not one of ${NEW_KINDS.join(", ")}.`);
  }
  if (sentence.kind === "corrects" && !sentence.replaces) {
    add("It is a corrects with no replaces.");
  }
  if (sentence.kind === "restates" && !numbers.has(sentence.source)) {
    add(`Its source ${JSON.stringify(sentence.source)} is not the n of a unit.`);
  }
}
