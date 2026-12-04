import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import type { Mock } from "bun:test";
import type { Read } from "./result";
import { sections } from "./sections";

const PAGE = "# H\n\n## 5. Report\n";
const README = "# R\n\nSee it (`docs/h.md`, section 5).\n";

// A Read of the given files, which throws for any other path.
function reader(files: Record<string, string>): Read {
  return (path) => {
    if (!Object.hasOwn(files, path)) {
      throw new Error(`${path} is not there`);
    }
    return files[path];
  };
}

// The findings' places for the README and the page now, against PAGE at BASE.
function where(readme: string, page = PAGE, others: Record<string, string> = {}): string[] {
  const read = reader({ "README.md": readme, "docs/h.md": page, ...others });
  return sections(["README.md"], reader({ "docs/h.md": PAGE }), read).findings
    .map((finding) => finding.where);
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

test("sections right", () => {
  const read = reader({ "README.md": README, "docs/h.md": PAGE });
  expect(sections(["README.md"], reader({ "docs/h.md": PAGE }), read))
    .toEqual({ counted: 1, findings: [] });
  expect(printed).toEqual([]);
});

test("sections empty", () => {
  expect(sections([], reader({}), reader({}))).toEqual({ counted: 0, findings: [] });
});

test("sections changed", () => {
  expect(where(README, "# H\n\n## 5. The report\n")).toEqual(["README.md:3"]);
});

test("sections absent", () => {
  expect(where(README.replace("section 5", "section 6"))).toHaveLength(1);
});

test("sections new", () => {
  const readme = README.replace("docs/h.md", "docs/n.md");
  expect(where(readme, PAGE, { "docs/n.md": "# N\n\n## 5. S\n" })).toEqual([]);
  expect(printed).toEqual(["Skipped: the comparison with BASE for docs/n.md, which BASE does not hold"]);
});

test("sections takes each number of a citation as one", () => {
  const page = "# H\n\n## 4. A\n\n## 5. Report\n\n## 6. B\n";
  const base = reader({ "docs/h.md": page });
  const readme = "# R\n\nIt (`docs/h.md`, sections 4, 5 and 6). It (`docs/h.md`,\nSections 4 and 7).\n";
  const { counted, findings } = sections(["README.md"], base,
    reader({ "README.md": readme, "docs/h.md": page }));
  expect(counted).toBe(5);
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:3"]);
  expect(findings[0].what).toContain("section 7");
});

test("sections takes a heading whose words begin with the number and a full stop", () => {
  expect(where(README, "# H\n\n## 5.1 Report\n")).toHaveLength(1);
  expect(where(README, "# H\n\n## 15. Report\n")).toHaveLength(1);
});

test("sections finds a page with more headings for the number than at BASE", () => {
  expect(where(README, `${PAGE}\n### 5. Other\n`)).toHaveLength(1);
});

test("sections wants one heading for the number on a page not at BASE", () => {
  const readme = README.replace("docs/h.md", "docs/n.md");
  expect(where(readme, PAGE, { "docs/n.md": "# N\n\n## 5. S\n\n## 5. T\n" })).toHaveLength(1);
});

test("sections finds a cited page that read cannot give", () => {
  expect(where(README.replace("docs/h.md", "docs/z.md"))).toEqual(["README.md:3"]);
});

test("sections stops at a file of files that read cannot give", () => {
  expect(() => sections(["README.md", "docs/z.md"], reader({}), reader({ "README.md": README })))
    .toThrow("docs/z.md is not there");
});

test("sections reads a citation in a quotation, and none in a code block", () => {
  expect(sections(["README.md"], reader({ "docs/h.md": PAGE }), reader({
    "README.md": "# R\n\n> It (`docs/h.md`,\n> section 6).\n\n```\n(`docs/h.md`, section 6)\n```\n",
    "docs/h.md": PAGE,
  }))).toEqual({
    counted: 1, findings: [{ where: "README.md:3", what: expect.stringContaining("section 6") }],
  });
});

test("sections takes no citation without a path in code font", () => {
  expect(sections(["README.md"], reader({}), reader({ "README.md": "# R\n\nIt (design, section 5).\n" })))
    .toEqual({ counted: 0, findings: [] });
});

test("sections gives the line on which a citation begins within its block", () => {
  expect(where("# R\n\nIt ran.\nSee (`docs/h.md`, section 6).\n")).toEqual(["README.md:4"]);
});

test("sections takes no heading whose number only begins with the cited one", () => {
  const readme = README.replace("docs/h.md", "docs/n.md");
  expect(where(readme, PAGE, { "docs/n.md": "# N\n\n## 5. S\n\n## 5.1 T\n\n## 50. U\n" }))
    .toEqual([]);
});

test("sections link", () => {
  const readme = "# R\n\nSee [`docs/h.md`](docs/h.md#5-report), section 5.\n";
  expect(sections(["README.md"], reader({ "docs/h.md": PAGE }),
    reader({ "README.md": readme, "docs/h.md": PAGE }))).toEqual({ counted: 1, findings: [] });
});

test("sections link changed", () => {
  const readme = "# R\n\nSee [`docs/h.md`](docs/h.md#5-the-report), section 5.\n";
  expect(where(readme, "# H\n\n## 5. The report\n")).toEqual(["README.md:3"]);
});
