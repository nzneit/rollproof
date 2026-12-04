import { expect, test } from "bun:test";
import type { Unit } from "./movemap";
import { placed } from "./placed";
import type { Read } from "./result";

const README = "# R\n\nIt ran.\n";
const TESTING = "# T\n\n## 2. S\n\nIt went.\n\n## 3. O\n\nIt stopped.\n\n```sh\nls\n```\n";

// A Read of the given files, which throws for any other path.
function reader(files: Record<string, string>): Read {
  return (path) => {
    if (!Object.hasOwn(files, path)) {
      throw new Error(`${path} is not there`);
    }
    return files[path];
  };
}

const UNIT_1: Unit = {
  n: 1, section: "", kind: "sentence", text: "It ran ([design, section 4](d.md#4)).",
  outcome: "stays", in: "R", now: "It ran.", changed: ["citation"],
};
const UNIT_2: Unit = {
  n: 2, section: "", kind: "sentence", text: "It stopped.", outcome: "moves",
  page: "docs/testing.md", heading: "3. O",
};
const UNIT_3: Unit = {
  n: 3, section: "", kind: "code", text: "```sh\nls\n```", outcome: "moves",
  page: "docs/testing.md", heading: "3. O",
};

function where(units: Unit[], readme = README, testing = TESTING): string[] {
  const read = reader({ "README.md": readme, "docs/testing.md": testing });
  return placed(units, read).findings.map((finding) => finding.where);
}

test("placed right", () => {
  const read = reader({ "README.md": README, "docs/testing.md": TESTING });
  expect(placed([UNIT_1, UNIT_2, UNIT_3], read)).toEqual({ counted: 3, findings: [] });
});

test("placed heading", () => {
  expect(where([UNIT_1, { ...UNIT_2, heading: "2. S" }, UNIT_3])).toEqual(["map:2"]);
});

test("placed twice", () => {
  const twice = TESTING.replace("It went.", "It went. It stopped.");
  expect(where([UNIT_1, UNIT_2, UNIT_3], README, twice)).toEqual(["map:2"]);
});

test("placed finds words twice under the one heading", () => {
  const twice = TESTING.replace("It stopped.", "It stopped. It stopped.");
  const read = reader({ "README.md": README, "docs/testing.md": twice });
  const { findings } = placed([UNIT_1, UNIT_2, UNIT_3], read);
  expect(findings.map((finding) => finding.where)).toEqual(["map:2"]);
  expect(findings[0].what).toContain("2 times");
});

test("placed code", () => {
  const changed = TESTING.replace("ls\n", "ls -l\n");
  expect(where([UNIT_1, UNIT_2, UNIT_3], README, changed)).toEqual(["map:3"]);
});

test("placed citation", () => {
  expect(where([{ ...UNIT_1, now: "It walked." }, UNIT_2, UNIT_3], "# R\n\nIt walked.\n"))
    .toEqual(["map:1"]);
});

test("placed finds a stays that is not in the README, or not under its in", () => {
  expect(where([{ ...UNIT_1, now: "It went.", changed: ["form"] }])).toEqual(["map:1"]);
  expect(where([{ ...UNIT_1, in: "rollproof" }])).toEqual(["map:1"]);
});

test("placed looks for a copied unit in the README and on its page", () => {
  const copied: Unit = { ...UNIT_2, outcome: "copied", in: "R" };
  expect(where([copied], "# R\n\nIt stopped.\n")).toEqual([]);
  expect(where([copied])).toEqual(["map:2"]);
  expect(where([copied], "# R\n\nIt stopped.\n", TESTING.replace("It stopped.", ""))).toEqual(["map:2"]);
});

test("placed looks for the quote of a there under its heading", () => {
  const there: Unit = { ...UNIT_2, outcome: "there", quote: "It went." };
  expect(where([{ ...there, heading: "2. S" }])).toEqual([]);
  expect(where([there])).toEqual(["map:2"]);
});

test("placed looks for a short in the README and its full unit as full says", () => {
  const short: Unit = { ...UNIT_2, outcome: "short", in: "R", short: "It ran.", full: "moves" };
  expect(where([short])).toEqual([]);
  expect(where([{ ...short, short: "It sped." }])).toEqual(["map:2"]);
  expect(where([{ ...short, heading: "2. S" }])).toEqual(["map:2"]);
  const there: Unit = { ...short, full: "there", heading: "2. S", quote: "It went." };
  expect(where([there])).toEqual([]);
  expect(where([{ ...there, quote: "It flew." }])).toEqual(["map:2"]);
  expect(where([{ ...short, full: undefined }])).toEqual(["map:2"]);
});

test("placed looks for a retired unit's instead, and leaves out one with none", () => {
  const retired: Unit = {
    n: 1, section: "", kind: "heading", text: "## Status", outcome: "retired",
    why: "points", instead: "It   stopped.",
  };
  expect(placed([retired], reader({ "README.md": README, "docs/first-run.md": "x",
    "docs/configuration.md": "x", "docs/background.md": "x", "docs/github-actions.md": "x",
    "docs/how-it-works.md": "x", "docs/registries.md": "x", "docs/testing.md": TESTING })))
    .toEqual({ counted: 1, findings: [] });
  const elsewhere = reader({ "README.md": README, "docs/first-run.md": "x",
    "docs/configuration.md": "x", "docs/background.md": "x", "docs/github-actions.md": "x",
    "docs/how-it-works.md": "x", "docs/registries.md": "x", "docs/testing.md": "x",
    "docs/specs/2026-11-13-rollproof-design.md": "x",
    ".github/workflows/rollproof-go-install.yml": "x", "hack/actioncheck/main.go": "x" });
  expect(placed([retired], elsewhere).findings.map((finding) => finding.where))
    .toEqual(["map:1"]);
  expect(placed([{ ...retired, instead: "" }], elsewhere)).toEqual({ counted: 0, findings: [] });
});

test("placed finds a unit with no outcome, or a field its outcome needs", () => {
  const { outcome: _, ...noOutcome } = UNIT_2;
  expect(where([noOutcome])).toEqual(["map:2"]);
  expect(where([{ ...UNIT_2, page: undefined }])).toEqual(["map:2"]);
});

test("placed gives one finding at most for a unit", () => {
  expect(where([{ ...UNIT_1, now: "It walked.", in: "rollproof" }])).toEqual(["map:1"]);
});

test("placed empty", () => {
  expect(placed([], () => "")).toEqual({ counted: 0, findings: [] });
});

test("placed leaves out a retired unit whose instead is white space only", () => {
  const retired: Unit = {
    n: 1, section: "", kind: "heading", text: "## Status", outcome: "retired",
    why: "heading", instead: " \n ",
  };
  expect(placed([retired], () => "")).toEqual({ counted: 0, findings: [] });
});

const SECTION_8 = "2026-11-13-rollproof-design.md#8-configuration-and-the-action";
const CITED: Unit = {
  ...UNIT_1,
  text: `It runs the test with one step ([design, section 8](docs/specs/${SECTION_8})).`,
  now: "It runs the test with one step (design, section 8).",
};

// Where placed finds a fault in unit, with the README holding its now under "R".
function whereNow(unit: Unit): string[] {
  return where([unit], `# R\n\n${unit.now}\n`);
}

test("placed citation kept", () => {
  expect(whereNow(CITED)).toEqual([]);
});

test("placed citation link", () => {
  const now = `It runs the test with one step ([design, section 8](specs/${SECTION_8})).`;
  expect(whereNow({ ...CITED, now })).toEqual([]);
});

const CITATION_FAULT = "Its now neither keeps its citation nor is its text without it.";

// The findings of placed for unit, with the README holding its now under "R".
function findingsNow(unit: Unit) {
  const read = reader({ "README.md": `# R\n\n${unit.now}\n`, "docs/testing.md": TESTING });
  return placed([unit], read).findings;
}

test("placed citation words", () => {
  expect(findingsNow({ ...CITED, now: "It runs the test with one step (design, section 9)." }))
    .toEqual([{ where: "map:1", what: CITATION_FAULT }]);
});

test("placed citation other", () => {
  expect(findingsNow({ ...CITED, now: "It runs the test with two steps." }))
    .toEqual([{ where: "map:1", what: CITATION_FAULT }]);
});

test("placed citation removed, with a link that is no design citation kept", () => {
  expect(whereNow({ ...CITED, now: "It runs the test with one step." })).toEqual([]);
  const linked: Unit = {
    ...UNIT_1, text: "It ran, as [the page](p.md) says ([design, section 4](d.md#4)).",
    now: "It ran, as [the page](p.md) says.",
  };
  expect(whereNow(linked)).toEqual([]);
});

const SHORT_BLOCK = "```text\na  b\nc\n```";
const SHORT_CODE: Unit = {
  ...UNIT_3, n: 2, outcome: "short", in: "R", short: SHORT_BLOCK, full: "moves",
};

test("placed short code", () => {
  expect(where([SHORT_CODE], `# R\n\n${SHORT_BLOCK}\n`)).toEqual([]);
  expect(where([SHORT_CODE], `# R\n\n${SHORT_BLOCK.replace("a  b", "a b")}\n`))
    .toEqual(["map:2"]);
  expect(where([SHORT_CODE], `# R\n\n## Other\n\n${SHORT_BLOCK}\n`)).toEqual(["map:2"]);
});

test("placed takes a short with words after its block as words", () => {
  const mixed: Unit = { ...SHORT_CODE, short: "```text\nx\n```\nThen run it." };
  expect(where([mixed], "# R\n\n```text\nx\n```\n")).toEqual(["map:2"]);
});

test("placed takes the sentence short of a code unit as words", () => {
  const sentence: Unit = { ...SHORT_CODE, short: "Run ls." };
  expect(where([sentence], "# R\n\nRun ls.\n")).toEqual([]);
});

test("placed finds a code short that the README holds twice", () => {
  expect(where([SHORT_CODE], `# R\n\n${SHORT_BLOCK}\n\n${SHORT_BLOCK}\n`)).toEqual(["map:2"]);
});

const ONLY_PAGE = "docs/testing.md";
const COPIED: Unit = { ...UNIT_2, outcome: "copied", in: "R" };

// placed with only, on the given README and page.
function only(units: Unit[], readme: string, testing: string, file?: string) {
  return placed(units, reader({ "README.md": readme, "docs/testing.md": testing }), file);
}

test("placed only page", () => {
  expect(only([COPIED], README, TESTING, ONLY_PAGE)).toEqual({ counted: 1, findings: [] });
  expect(only([COPIED], README, TESTING).findings.map((finding) => finding.where))
    .toEqual(["map:2"]);
});

test("placed only readme", () => {
  const lacking = TESTING.replace("It stopped.", "");
  expect(only([COPIED], "# R\n\nIt stopped.\n", lacking, "README.md"))
    .toEqual({ counted: 1, findings: [] });
  expect(only([COPIED], "# R\n\nIt stopped.\n", lacking, ONLY_PAGE).findings
    .map((finding) => finding.where)).toEqual(["map:2"]);
  expect(only([COPIED], "# R\n\nIt stopped.\n", lacking).findings
    .map((finding) => finding.where)).toEqual(["map:2"]);
});

test("placed only short", () => {
  const short: Unit = { ...UNIT_2, outcome: "short", in: "R", short: "Ran.", full: "moves" };
  const lacking = TESTING.replace("It stopped.", "");
  expect(only([short], README, TESTING, ONLY_PAGE)).toEqual({ counted: 1, findings: [] });
  expect(only([short], "# R\n\nRan.\n", lacking, "README.md"))
    .toEqual({ counted: 1, findings: [] });
  expect(only([short], "# R\n\nRan.\n", lacking, ONLY_PAGE).findings
    .map((finding) => finding.where)).toEqual(["map:2"]);
  expect(only([short], README, TESTING, "README.md").findings.map((finding) => finding.where))
    .toEqual(["map:2"]);
});

test("placed only there", () => {
  const short: Unit = {
    ...UNIT_2, outcome: "short", in: "R", short: "Ran.", full: "there", heading: "2. S",
    quote: "It went.",
  };
  expect(only([short], README, TESTING, ONLY_PAGE)).toEqual({ counted: 1, findings: [] });
  expect(only([{ ...short, quote: "It flew." }], README, TESTING, ONLY_PAGE).findings
    .map((finding) => finding.where)).toEqual(["map:2"]);
});

test("placed only counts no row whose side in that file is nothing to look for", () => {
  expect(only([UNIT_1], README, TESTING, ONLY_PAGE)).toEqual({ counted: 0, findings: [] });
  expect(only([UNIT_2], README, TESTING, "README.md")).toEqual({ counted: 0, findings: [] });
  const { outcome: _, ...noOutcome } = UNIT_2;
  expect(only([noOutcome], README, TESTING, ONLY_PAGE).findings.map((finding) => finding.where))
    .toEqual(["map:2"]);
});
