import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import type { Mock } from "bun:test";
import type { Unit } from "./movemap";
import type { Read } from "./result";
import { style } from "./style";

// A sentence of k words.
function w(k: number): string {
  return `${"w ".repeat(k - 1)}w.`;
}

// The README of the step, with "It ran." on line 7 replaced by it.
function readme(it = w(25)): string {
  return `# R\n\nIt ran.\n\n## A\n\n${it}\n\nMore: [x](x.md)\n\n## Documentation\n\nx\n`;
}

// A Read of README.md as the given text and docs/first-run.md as firstRun.
function reader(text: string, firstRun = "# F\n"): Read {
  return (path) => {
    if (path === "README.md") {
      return text;
    }
    if (path === "docs/first-run.md") {
      return firstRun;
    }
    throw new Error(`${path} is not there`);
  };
}

// A unit of the section "First run" with the given words.
function firstRun(fields: Partial<Unit>): Unit {
  return { n: 1, section: "First run", kind: "sentence", text: "Old.", outcome: "moves", ...fields };
}

function where(text: string, units: Unit[] = [], page?: string): string[] {
  return style(units, reader(text, page)).findings.map((finding) => finding.where);
}

// printed: the first argument of each call to console.log, in order
let printed: unknown[];
let log: Mock<typeof console.log>;

beforeEach(() => {
  printed = [];
  log = spyOn(console, "log").mockImplementation((first?: unknown) => {
    printed.push(first);
  });
});

afterEach(() => {
  log.mockRestore();
});

test("style right", () => {
  expect(style([], reader(readme()))).toEqual({ counted: 4, findings: [] });
  expect(printed).toEqual([]);
});

test("style empty", () => {
  expect(style([], () => "")).toEqual({ counted: 0, findings: [] });
});

test("style 26", () => {
  expect(where(readme(w(26)))).toEqual(["README.md:7"]);
});

test("style first run", () => {
  expect(where(readme(w(21)), [firstRun({ text: w(21) })])).toHaveLength(1);
});

test("style item", () => {
  expect(where(readme().replace("More:", "- A a. B b. C c. D d.\n\nMore:"))).toHaveLength(1);
});

test("style closing", () => {
  expect(where(readme().replace("More: [x](x.md)\n\n", ""))).toHaveLength(1);
});

test("style listed", () => {
  expect(where(readme("Not in the first release."))).toEqual([]);
  expect(printed).toEqual(["Listed: README.md:7: Not in the first release."]);
});

test("style takes the now and the short of a unit of First run, there and on its page", () => {
  expect(where(readme(w(21)), [firstRun({ now: w(21), changed: ["form"] })])).toEqual(["README.md:7"]);
  expect(where(readme(w(21)), [firstRun({ short: w(21) })])).toEqual(["README.md:7"]);
  expect(where(readme(w(21)), [firstRun({ text: w(21), section: "Status" })])).toEqual([]);
  expect(where(readme(w(20)), [firstRun({ text: w(20) })])).toEqual([]);
  const page = `# F\n\n## 3. The commands\n\n- ${w(21)}\n`;
  expect(where(readme(), [firstRun({ text: `- ${w(21)}` })], page)).toEqual(["docs/first-run.md:5"]);
  expect(where(readme(), [], page)).toEqual([]);
});

test("style wants three sentences at most in a paragraph of the README", () => {
  expect(where(readme("A a. B b. C c."))).toEqual([]);
  expect(where(readme("A a. B b. C c. D d."))).toEqual(["README.md:7"]);
  expect(where(readme(), [], "# F\n\nA a. B b. C c. D d.\n")).toEqual([]);
});

test("style counts the sentences of paragraphs and items of both files", () => {
  expect(style([], reader(readme("A a. B b."), "# F\n\n## 1. S\n\n- C c.\n\n| D d. |\n")).counted)
    .toBe(6);
});

test("style takes a ### heading as within its ## section", () => {
  expect(where(readme().replace("More:", "### B\n\nIt ran.\n\nMore:"))).toEqual([]);
  expect(where(readme().replace("More: [x](x.md)", "More: [x](x.md)\n\n### B\n\nIt ran.")))
    .toEqual(["README.md:5"]);
});

test("style takes Sources: as a closing line, and wants it as a paragraph of its own", () => {
  expect(where(readme().replace("More:", "Sources:"))).toEqual([]);
  expect(where(readme().replace("More: [x](x.md)", "More: [x](x.md).\nSources: [y](y.md)."))).toEqual([]);
  expect(where(readme().replace("\n\nMore:", "\nMore:"))).toEqual(["README.md:5"]);
  expect(where(readme().replace("More: [x](x.md)", "More: [x](x.md)\n\n```\nls\n```"))).toEqual(["README.md:5"]);
  expect(where(readme().replace("More: [x](x.md)", "- More: [x](x.md)"))).toEqual(["README.md:5"]);
});

test("style lists each use of first release, in any case, in a heading or a row too", () => {
  expect(where(readme("From the First\nrelease on, it runs.")
    .replace("\n\nx\n", "\n\n| Not in the first release |\n"))).toEqual([]);
  expect(printed).toEqual([
    "Listed: README.md:7: From the First release on, it runs.",
    "Listed: README.md:14: Not in the first release",
  ]);
});

test("style wants the last line of the closing paragraph to begin More: or Sources:", () => {
  expect(where(readme().replace("More: [x](x.md)", "More: [x](x.md)\nand more."))).toEqual(["README.md:5"]);
});

test("style limits every sentence of docs/first-run.md", () => {
  expect(where(readme(), [], `# F\n\n${w(26)}\n`)).toEqual(["docs/first-run.md:3"]);
  expect(where(readme(), [], `# F\n\n${w(25)}\n`)).toEqual([]);
  expect(where(readme(), [firstRun({ text: w(21) })], `# F\n\n${w(21)}\n`))
    .toEqual(["docs/first-run.md:3"]);
});

test("style finds a section with nothing under its heading", () => {
  expect(where(readme().replace("## Documentation", "## B\n\n## Documentation")))
    .toEqual(["README.md:11"]);
});
