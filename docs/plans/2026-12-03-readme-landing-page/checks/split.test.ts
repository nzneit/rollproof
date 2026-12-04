import { expect, test } from "bun:test";
import { tmpdir } from "node:os";
import { cover } from "./cover";
import { split } from "./split";

const SAMPLE = [
  "## Status",
  "Nothing is released. The design is the source. What works now:",
  "",
  "- creates its own kind cluster",
  "- **Pass.** All four hold. The list is below.",
  "",
  "```sh",
  "go build ./...",
  "```",
  "| Window | Result |",
  "| --- | --- |",
  "| steady | pass |",
].join("\n");

test("split gives each kind", () => {
  expect(split(SAMPLE)).toEqual([
    { n: 1, section: "Status", kind: "heading", text: "## Status" },
    { n: 2, section: "Status", kind: "sentence", text: "Nothing is released." },
    { n: 3, section: "Status", kind: "sentence", text: "The design is the source." },
    { n: 4, section: "Status", kind: "sentence", text: "What works now:" },
    { n: 5, section: "Status", kind: "item", text: "- creates its own kind cluster", lead: 4 },
    { n: 6, section: "Status", kind: "item", text: "- **Pass.** All four hold.", lead: 4 },
    { n: 7, section: "Status", kind: "item", text: "The list is below." },
    { n: 8, section: "Status", kind: "code", text: "```sh\ngo build ./...\n```" },
    { n: 9, section: "Status", kind: "row", text: "| Window | Result |\n| --- | --- |" },
    { n: 10, section: "Status", kind: "row", text: "| steady | pass |" },
  ]);
});

test("split covers its README", () => {
  expect(cover(split(SAMPLE), SAMPLE)).toEqual({ counted: 10, findings: [] });
});

test("split gives a lead inside an item", () => {
  const units = split([
    "- **Not verified.** The run could not judge. Among the causes:",
    "",
    "  - the configuration was rejected;",
    "  - or the run was interrupted.",
  ].join("\n"));
  expect(units).toHaveLength(4);
  expect(units.map((unit) => [unit.kind, unit.section])).toEqual(Array(4).fill(["item", ""]));
  expect(units.map((unit) => unit.lead)).toEqual([undefined, undefined, 2, 2]);
});

test("split makes each later line of a table one row", () => {
  const units = split("| A | B |\n| - | - |\n| 1 | 2 |\n| 3 | 4 |\n");
  expect(units.map((unit) => [unit.kind, unit.text])).toEqual([
    ["row", "| A | B |\n| - | - |"],
    ["row", "| 1 | 2 |"],
    ["row", "| 3 | 4 |"],
  ]);
});

test("split takes the section from a ## or ### heading, and gives none above the first ##", () => {
  const units = split("# T\n\nIt ran.\n\n## A\n\nB ran.\n\n### C\n\nD ran.\n");
  expect(units.map((unit) => [unit.text, unit.section])).toEqual([
    ["# T", ""],
    ["It ran.", ""],
    ["## A", "A"],
    ["B ran.", "A"],
    ["### C", "C"],
    ["D ran.", "C"],
  ]);
});

test("split joins a piece that is only a bold label to the next", () => {
  expect(split("**Pass**. All four hold. Done.").map((unit) => unit.text))
    .toEqual(["**Pass**. All four hold.", "Done."]);
  expect(split("- **Pass**. All four hold.").map((unit) => unit.text))
    .toEqual(["- **Pass**. All four hold."]);
});

test("split keeps a bold label that has no piece after it", () => {
  expect(split("It ran. **Pass**.").map((unit) => unit.text)).toEqual(["It ran.", "**Pass**."]);
});

test("split drops leading spaces from every text but a code block's", () => {
  const units = split("- A ran:\n\n  The rest ran.\n\n  ```sh\n  ls\n  ```\n");
  expect(units.map((unit) => [unit.kind, unit.text])).toEqual([
    ["item", "- A ran:"],
    ["sentence", "The rest ran."],
    ["code", "  ```sh\n  ls\n  ```"],
  ]);
});

test("split gives a lead to an item that begins with a small letter or ends in no stop", () => {
  const units = split([
    "It needs this.",
    "",
    "- **Go**, to build it;",
    "- `go` builds it.",
    "- A ran.",
    "- A ran? B ran.",
    "- A ran!",
    "- A ran:",
    "1. the first",
  ].join("\n"));
  expect(units.map((unit) => [unit.n, unit.lead])).toEqual([
    [1, undefined],
    [2, 1],
    [3, 1],
    [4, undefined],
    [5, undefined],
    [6, undefined],
    [7, undefined],
    [8, undefined],
    [9, 8],
  ]);
});

test("split takes an item with no letter by its stop alone", () => {
  expect(split("It needs this.\n\n- 42.\n- 42\n").map((unit) => unit.lead))
    .toEqual([undefined, undefined, 2]);
});

test("split gives no lead to an item with no unit above it", () => {
  expect(split("- the first\n")).toStrictEqual([
    { n: 1, section: "", kind: "item", text: "- the first" },
  ]);
});

test("split leads each item of a list from a line above it that ends in a colon", () => {
  const units = split([
    "To make it you need:",
    "",
    "- **Go 1.27**, to build it. The module names it.",
    "- **A container engine**, Docker or nerdctl.",
  ].join("\n"));
  expect(units.map((unit) => [unit.n, unit.lead])).toEqual([
    [1, undefined],
    [2, 1],
    [3, undefined],
    [4, 1],
  ]);
});

test("split leads a nested list from the item that holds it, and not the next outer item", () => {
  const units = split([
    "- **Pass.** All four hold.",
    "- **Fail.** One of the following happened:",
    "  - Downtime was seen.",
    "  - A transition stalled.",
    "  - The command failed.",
    "- **Not verified.** The run could not judge.",
  ].join("\n"));
  expect(units.map((unit) => [unit.n, unit.lead])).toEqual([
    [1, undefined],
    [2, undefined],
    [3, 2],
    [4, 2],
    [5, 2],
    [6, undefined],
  ]);
});

test("split leads a numbered list from a line above it that ends in a colon", () => {
  const units = split("A run passes when:\n\n1. Every transition finished.\n2. The probe ran. It"
    + " reported.\n");
  expect(units.map((unit) => [unit.n, unit.lead])).toEqual([
    [1, undefined],
    [2, 1],
    [3, 1],
    [4, undefined],
  ]);
});

test("split gives no lead to full sentences in a list whose line above ends in no colon", () => {
  const units = split("It ran.\n\n- The steady window lasts 10 s.\n- Every settle is 15 s.\n");
  expect(units.map((unit) => unit.lead)).toEqual([undefined, undefined, undefined]);
});

test("split takes the colon's unit as the lead where the two rules differ", () => {
  const units = split("You need:\n\n- Go is one. It builds.\n- the engine\n");
  expect(units.map((unit) => [unit.n, unit.lead])).toEqual([
    [1, undefined],
    [2, 1],
    [3, undefined],
    [4, 1],
  ]);
});

test("the command prints nothing and exits 2 when git fails", () => {
  const run = Bun.spawnSync(["bun", `${import.meta.dir}/split.ts`], { cwd: tmpdir() });
  expect([run.exitCode, run.stdout.toString(), run.stderr.toString()]).toEqual([2, "", ""]);
});

test("the command prints nothing and exits 2 when git is not on the PATH", () => {
  const run = Bun.spawnSync([process.execPath, `${import.meta.dir}/split.ts`],
    { cwd: import.meta.dir, env: { PATH: "/nonexistent" } });
  expect([run.exitCode, run.stdout.toString(), run.stderr.toString()]).toEqual([2, "", ""]);
});
