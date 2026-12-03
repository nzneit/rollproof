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

test("fresh passes sentences that the map holds, and counts them", () => {
  expect(fresh([UNIT_1], [NEW_1], reader("# R\n\nIt ran. It is new.\n")))
    .toEqual({ counted: 2, findings: [] });
});

test("fresh new", () => {
  const { findings } = fresh([UNIT_1], [NEW_1], reader("# R\n\nIt ran. It is new. It flies.\n"));
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:3"]);
  expect(findings[0].what).toContain("It flies.");
});

test("fresh gives the line of the sentence within its block", () => {
  const { findings } = fresh([UNIT_1], [NEW_1], reader("# R\n\nIt ran.\nIt flies.\n"));
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:4"]);
});

test("fresh takes a unit's now and short, and a new sentence of that file alone", () => {
  const unit: Unit = { ...UNIT_1, now: "It sped.", short: "Ran." };
  expect(fresh([unit], [], reader("# R\n\nIt sped. Ran.\n")).findings).toEqual([]);
  const elsewhere = { ...NEW_1, file: "docs/background.md" };
  expect(fresh([UNIT_1], [elsewhere], reader("# R\n\nIt is new.\n")).findings
    .map((finding) => finding.where)).toEqual(["README.md:3"]);
});

test("fresh reads the new pages, and compares code by its lines", () => {
  const code: Unit = { ...UNIT_1, kind: "code", text: "```sh\nls\n```" };
  const block: NewSentence = {
    ...NEW_1, file: "docs/first-run.md", text: "```yaml\na: 1\n```", kind: "job",
  };
  const read = reader("# R\n", {
    "docs/first-run.md": "# F\n\n```sh\nls\n```\n\n```yaml\na: 1\n```\n\n```sh\nls -l\n```\n",
  });
  const { counted, findings } = fresh([code], [block], read);
  expect(counted).toBe(3);
  expect(findings.map((finding) => finding.where)).toEqual(["docs/first-run.md:11"]);
});
