import { expect, test } from "bun:test";
import { fresh } from "./fresh";
import type { NewSentence, Unit } from "./movemap";
import type { Read } from "./result";

const NEW_PAGES = ["docs/first-run.md", "docs/configuration.md", "docs/background.md"];

// A Read that gives readme for README.md, the given pages, and "" for the other new pages.
function reader(readme: string, pages: Record<string, string> = {}): Read {
  return (path) => {
    if (path === "README.md") {
      return readme;
    }
    if (Object.hasOwn(pages, path)) {
      return pages[path];
    }
    if (NEW_PAGES.includes(path)) {
      return "";
    }
    throw new Error(`${path} is not there`);
  };
}

const UNIT_1: Unit = { n: 1, section: "", kind: "sentence", text: "It ran.", outcome: "stays" };
const NEW_1: NewSentence = { file: "README.md", text: "It is new.", kind: "opening", source: "1" };
const MOVED: Unit = {
  n: 2, section: "", kind: "sentence", text: "It flies.", outcome: "moves",
  page: "docs/first-run.md", heading: "3. The commands",
};

function where(units: Unit[], news: NewSentence[], read: Read): string[] {
  return fresh(units, news, read).findings.map((finding) => finding.where);
}

test("fresh right", () => {
  expect(fresh([UNIT_1], [NEW_1], reader("# R\n\nIt ran. It is new.\n")))
    .toEqual({ counted: 2, findings: [] });
});

test("fresh empty", () => {
  expect(fresh([], [], () => "")).toEqual({ counted: 0, findings: [] });
});

test("fresh new", () => {
  const { findings } = fresh([UNIT_1], [NEW_1], reader("# R\n\nIt ran. It is new. It flies.\n"));
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:3"]);
  expect(findings[0].what).toContain("It flies.");
});

test("fresh retired", () => {
  const gone: Unit = {
    n: 2, section: "", kind: "sentence", text: "It is gone.", outcome: "retired",
    why: "false", instead: "",
  };
  expect(where([UNIT_1, gone], [NEW_1], reader("# R\n\nIt ran. It is gone.\n")))
    .toEqual(["README.md:3"]);
});

test("fresh moved", () => {
  expect(where([UNIT_1, MOVED], [NEW_1], reader("# R\n\nIt ran. It flies.\n")))
    .toEqual(["README.md:3"]);
});

test("fresh old text", () => {
  const changed: Unit = { ...UNIT_1, now: "It runs.", changed: ["form"] };
  expect(where([changed], [NEW_1], reader("# R\n\nIt runs. It ran.\n"))).toEqual(["README.md:3"]);
});

test("fresh other page", () => {
  const read = reader("# R\n", { "docs/background.md": "# B\n\nIt flies.\n" });
  expect(where([MOVED], [], read)).toEqual(["docs/background.md:3"]);
  expect(where([MOVED], [], reader("# R\n", { "docs/first-run.md": "# F\n\nIt flies.\n" })))
    .toEqual([]);
});

test("fresh gives the line of the sentence within its block", () => {
  const { findings } = fresh([UNIT_1], [NEW_1], reader("# R\n\nIt ran.\nIt flies.\n"));
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:4"]);
});

test("fresh takes in the README the short of a short, and X of a copied", () => {
  const short: Unit = { ...MOVED, outcome: "short", in: "R", short: "Ran.", full: "moves" };
  expect(where([short], [], reader("# R\n\nRan.\n"))).toEqual([]);
  expect(where([short], [], reader("# R\n\nIt flies.\n"))).toEqual(["README.md:3"]);
  expect(where([short], [], reader("# R\n", { "docs/first-run.md": "# F\n\nIt flies.\n" })))
    .toEqual([]);
  const copied: Unit = { ...MOVED, outcome: "copied", in: "R" };
  expect(where([copied], [], reader("# R\n\nIt flies.\n",
    { "docs/first-run.md": "# F\n\nIt flies.\n" }))).toEqual([]);
});

test("fresh takes a new sentence of that file alone", () => {
  const elsewhere = { ...NEW_1, file: "docs/background.md" };
  expect(where([UNIT_1], [elsewhere], reader("# R\n\nIt is new.\n"))).toEqual(["README.md:3"]);
});

test("fresh reads the new pages, and compares code by its lines where the map places it", () => {
  const code: Unit = { ...MOVED, kind: "code", text: "```sh\nls\n```" };
  const block: NewSentence = {
    ...NEW_1, file: "docs/first-run.md", text: "```yaml\na: 1\n```", kind: "job",
  };
  const read = reader("# R\n\n```sh\nls\n```\n", {
    "docs/first-run.md": "# F\n\n```sh\nls\n```\n\n```yaml\na: 1\n```\n\n```sh\nls -l\n```\n",
  });
  const { counted, findings } = fresh([code], [block], read);
  expect(counted).toBe(4);
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:3", "docs/first-run.md:11"]);
});

test("fresh takes the short of a code unit as words, as placed does", () => {
  const code: Unit = {
    ...MOVED, kind: "code", text: "```sh\nls\n```", outcome: "short", in: "R", short: "Run ls.",
    full: "moves",
  };
  expect(where([code], [], reader("# R\n\nRun ls.\n"))).toEqual([]);
});

test("fresh short code", () => {
  const block = "```text\na  b\nc\n```";
  const code: Unit = {
    ...MOVED, kind: "code", text: "```sh\nls\n```", outcome: "short", in: "R", short: block,
    full: "moves",
  };
  expect(where([code], [], reader(`# R\n\n${block}\n`))).toEqual([]);
  expect(where([code], [], reader(`# R\n\n${block.replace("a  b", "a b")}\n`)))
    .toEqual(["README.md:3"]);
});

test("fresh takes a short with words after its block as words", () => {
  const mixed: Unit = {
    ...MOVED, kind: "code", text: "```sh\nls\n```", outcome: "short", in: "R",
    short: "```text\nx\n```\nThen run it.", full: "moves",
  };
  expect(where([mixed], [], reader("# R\n\n```text\nx\n```\n"))).toEqual(["README.md:3"]);
});
