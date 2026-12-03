import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import type { Mock } from "bun:test";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import {
  atBase, loadMap, loadNew, PAGES, readAt, rowsFor, shortIsCode, wellFormed,
} from "./movemap";
import type { NewSentence, Unit } from "./movemap";
import type { Read } from "./result";

let folder: string;
// printed: the first argument of each call to console.log, in order
let printed: unknown[];
let log: Mock<typeof console.log>;

beforeEach(() => {
  folder = mkdtempSync(join(tmpdir(), "movemap-"));
  printed = [];
  log = spyOn(console, "log").mockImplementation((first?: unknown) => {
    printed.push(first);
  });
});

afterEach(() => {
  rmSync(folder, { recursive: true });
  log.mockRestore();
});

function file(text: string): string {
  const path = join(folder, "rows.jsonl");
  writeFileSync(path, text);
  return path;
}

test("loadMap gives the rows in order", () => {
  const path = file('{"n":1,"kind":"heading","text":"# T"}\n{"n":2,"kind":"sentence","text":"It ran."}\n');
  expect(loadMap(path).map((unit) => [unit.n, unit.text])).toEqual([[1, "# T"], [2, "It ran."]]);
});

test("loadMap throws on a missing file, a line not JSON, a missing field, and a gap", () => {
  expect(() => loadMap(join(folder, "none.jsonl"))).toThrow();
  expect(() => loadMap(file('{"n":1,\n'))).toThrow();
  expect(() => loadMap(file('{"n":1,"text":"x"}\n'))).toThrow();
  expect(() => loadMap(file(
    '{"n":1,"kind":"sentence","text":"x"}\n{"n":3,"kind":"sentence","text":"y"}\n'))).toThrow();
});

test("loadNew gives the rows, and throws on a missing file and a line not JSON", () => {
  const path = file('{"file":"README.md","text":"New.","kind":"opening","source":"1"}\n');
  expect(loadNew(path)).toEqual(
    [{ file: "README.md", text: "New.", kind: "opening", source: "1" }]);
  expect(() => loadNew(join(folder, "none.jsonl"))).toThrow();
  expect(() => loadNew(file("{\n"))).toThrow();
});

test("PAGES holds the seven pages", () => {
  expect(PAGES).toHaveLength(7);
  expect(PAGES).toContain("docs/first-run.md");
  expect(PAGES).toContain("docs/github-actions.md");
});

test("atBase reads a file at BASE, and throws for a file not there", () => {
  expect(atBase("README.md")).toStartWith("# rollproof\n");
  expect(() => atBase("no-such-file.md")).toThrow();
});

const TESTING = "# T\n\n## 2. S\n\nIt ran.\n";
const read: Read = (path) => {
  if (path === "docs/testing.md") {
    return TESTING;
  }
  throw new Error(`${path} is not there`);
};
const UNIT_1: Unit = {
  n: 1, section: "", kind: "sentence", text: "It ran.", outcome: "there",
  page: "docs/testing.md", heading: "2. S", quote: "It ran.", cite: "none",
};
const UNIT_2: Unit = {
  n: 2, section: "", kind: "heading", text: "## Status", outcome: "retired",
  why: "heading", instead: "",
};
const NEW_1: NewSentence = { file: "README.md", text: "New.", kind: "opening", source: "1" };

function findings(units: Unit[], news: NewSentence[] = [NEW_1]): string[] {
  return wellFormed(units, news, read).findings.map((finding) => finding.where);
}

test("map right", () => {
  expect(wellFormed([UNIT_1, UNIT_2], [NEW_1], read)).toEqual({ counted: 3, findings: [] });
});

test("map field", () => {
  const { cite: _, ...noCite } = UNIT_1;
  expect(findings([noCite, UNIT_2])).toEqual(["map:1"]);
});

test("map now", () => {
  expect(findings([{ ...UNIT_1, now: "It ran today." }, UNIT_2])).toEqual(["map:1"]);
});

test("map quote", () => {
  expect(findings([{ ...UNIT_1, quote: "It walked." }, UNIT_2])).toEqual(["map:1"]);
});

test("map finds a row with no outcome, or a value not allowed", () => {
  const { outcome: _, ...noOutcome } = UNIT_1;
  expect(findings([noOutcome, UNIT_2])).toEqual(["map:1"]);
  expect(findings([{ ...UNIT_1, cite: "above" } as unknown as Unit, UNIT_2])).toEqual(["map:1"]);
  expect(findings([{ ...UNIT_1, kind: "line" } as unknown as Unit, UNIT_2])).toEqual(["map:1"]);
});

test("map finds each field missing for its outcome", () => {
  const stays: Unit = { n: 1, section: "", kind: "sentence", text: "A.", outcome: "stays" };
  expect(findings([stays, UNIT_2]).length).toBe(2);
  expect(findings([{ ...stays, kind: "code", in: "rollproof" }, UNIT_2])).toEqual([]);
  const short: Unit = { ...UNIT_1, outcome: "short", in: "rollproof", short: "Ran." };
  expect(findings([{ ...short, full: "moves" }, UNIT_2])).toEqual([]);
  const { quote: _, ...shortNoQuote } = short;
  expect(findings([{ ...shortNoQuote, full: "there" }, UNIT_2])).toEqual(["map:1"]);
  expect(findings([{ ...short, outcome: "moves" }, UNIT_2])).toEqual([]);
  expect(findings([{ ...short, outcome: "copied", in: undefined }, UNIT_2])).toEqual(["map:1"]);
  const { why: __, ...noWhy } = UNIT_2;
  expect(findings([UNIT_1, noWhy])).toEqual(["map:2"]);
});

test("map finds changed without now, and an empty changed", () => {
  expect(findings([{ ...UNIT_1, changed: ["form"] }, UNIT_2])).toEqual(["map:1"]);
  expect(findings([{ ...UNIT_1, now: "It ran.", changed: [] }, UNIT_2])).toEqual(["map:1"]);
  expect(findings([{ ...UNIT_1, now: "It ran.", changed: ["form"] }, UNIT_2])).toEqual([]);
});

test("map finds a page not in PAGES and a heading not on its page", () => {
  expect(findings([{ ...UNIT_1, page: "docs/other.md" }, UNIT_2])).toEqual(["map:1"]);
  expect(findings([{ ...UNIT_1, heading: "3. O" }, UNIT_2])).toEqual(["map:1", "map:1"]);
});

test("map takes the new heading of docs/github-actions.md, but no quote under it", () => {
  const unit: Unit = {
    ...UNIT_1, outcome: "moves", page: "docs/github-actions.md",
    heading: "9. A job without the action, and its run", quote: undefined,
  };
  expect(findings([unit, UNIT_2])).toEqual([]);
  expect(printed).toEqual(
    ["Skipped: the headings of docs/github-actions.md, which is not written"]);
  expect(findings([{ ...unit, outcome: "there", quote: "It ran." }, UNIT_2])).toEqual(["map:1"]);
});

test("map skips the headings of a page not written, once, and finds a quote there", () => {
  const unit: Unit = { ...UNIT_1, page: "docs/first-run.md", heading: "3. The commands" };
  expect(findings([unit, { ...unit, n: 2 }])).toEqual(["map:1", "map:2"]);
  expect(printed).toEqual(["Skipped: the headings of docs/first-run.md, which is not written"]);
});

test("map finds a new sentence with a field missing, a corrects with no replaces, and a restates of no unit", () => {
  const { source: _, ...noSource } = NEW_1;
  expect(findings([UNIT_1, UNIT_2], [noSource as NewSentence])).toEqual(["new:1"]);
  expect(findings([UNIT_1, UNIT_2], [{ ...NEW_1, source: "" }])).toEqual([]);
  expect(findings([UNIT_1, UNIT_2], [NEW_1, { ...NEW_1, kind: "corrects", replaces: "" }]))
    .toEqual(["new:2"]);
  expect(findings([UNIT_1, UNIT_2], [{ ...NEW_1, kind: "corrects", replaces: "Old." }]))
    .toEqual([]);
  expect(findings([UNIT_1, UNIT_2], [{ ...NEW_1, kind: "restates", source: "3" }]))
    .toEqual(["new:1"]);
  expect(findings([UNIT_1, UNIT_2], [{ ...NEW_1, kind: "restates", source: "2" }])).toEqual([]);
  expect(findings([UNIT_1, UNIT_2], [{ ...NEW_1, kind: "said" } as unknown as NewSentence]))
    .toEqual(["new:1"]);
});

test("map empty", () => {
  expect(wellFormed([], [], () => "")).toEqual({ counted: 0, findings: [] });
});

test("readAt reads a file at a commit, and throws with git's message", () => {
  expect(readAt("cfd7e76")("README.md")).toStartWith("# rollproof\n");
  expect(() => readAt("zzz")("README.md")).toThrow("zzz");
});

test("rowsFor gives the units placed in a file and the new sentences of that file", () => {
  const unit = (n: number, more: Partial<Unit>): Unit =>
    ({ n, section: "", kind: "sentence", text: `${n}.`, ...more });
  const units = [
    unit(1, { outcome: "stays", in: "R" }),
    unit(2, { outcome: "moves", page: "docs/first-run.md", heading: "1. Status" }),
    unit(3, { outcome: "copied", in: "R", page: "docs/testing.md", heading: "2. S" }),
    unit(4, { outcome: "retired", why: "false", instead: "" }),
    unit(5, { outcome: "short", in: "R", short: "5", full: "moves", page: "docs/testing.md" }),
  ];
  const news = ["README.md", "docs/first-run.md", "docs/testing.md"]
    .map((file): NewSentence => ({ file, text: file, kind: "connects", source: "" }));
  const numbers = (path: string) => {
    const rows = rowsFor(units, news, path);
    return [rows.units.map((row) => row.n), rows.news.map((row) => row.file)];
  };
  expect(numbers("README.md")).toEqual([[1, 3, 5], ["README.md"]]);
  expect(numbers("docs/first-run.md")).toEqual([[2], ["docs/first-run.md"]]);
  expect(numbers("docs/testing.md")).toEqual([[3, 5], ["docs/testing.md"]]);
  expect(numbers("docs/registries.md")).toEqual([[], []]);
});

test("shortIsCode takes a short that is one fenced block as code", () => {
  const unit: Unit = { n: 1, section: "", kind: "code", text: "```sh\nls\n```", outcome: "short" };
  expect(shortIsCode({ ...unit, short: "```text\nx\n```" })).toBe(true);
  expect(shortIsCode({ ...unit, short: "```text\nx\n```\nThen run it." })).toBe(false);
  expect(shortIsCode({ ...unit, short: "Run ls." })).toBe(false);
  expect(shortIsCode(unit)).toBe(false);
});
