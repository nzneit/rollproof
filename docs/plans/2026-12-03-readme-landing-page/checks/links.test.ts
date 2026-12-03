import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import type { Mock } from "bun:test";
import { links } from "./links";
import type { Read } from "./result";

const README = "# R\n\n[a](docs/a.md#x) [b](#r) [c](https://e.org)\n";
const PAGE = "# A\n\n## X\n";

// A Read of the given files, which throws for any other path.
function reader(files: Record<string, string>): Read {
  return (path) => {
    if (!Object.hasOwn(files, path)) {
      throw new Error(`${path} is not there`);
    }
    return files[path];
  };
}

function where(readme: string, page = PAGE): string[] {
  const read = reader({ "README.md": readme, "docs/a.md": page });
  return links(["README.md", "docs/a.md"], read).findings.map((finding) => finding.where);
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

test("links right", () => {
  const read = reader({ "README.md": README, "docs/a.md": PAGE });
  expect(links(["README.md", "docs/a.md"], read)).toEqual({ counted: 2, findings: [] });
  expect(printed).toEqual(["Skipped: 1 links to other sites"]);
});

test("links empty", () => {
  expect(links([], reader({}))).toEqual({ counted: 0, findings: [] });
  expect(printed).toEqual([]);
});

test("links file", () => {
  expect(where(README.replace("[a](docs/a.md#x)", "[a](docs/b.md)"))).toEqual(["README.md:3"]);
});

test("links anchor", () => {
  expect(where(README.replace("#x", "#y"))).toHaveLength(1);
});

test("links repeat", () => {
  expect(where(README.replace("#x", "#x-1"), `${PAGE}\n## X\n`)).toEqual([]);
});

test("links repeat absent", () => {
  expect(where(README.replace("#x", "#x-2"), `${PAGE}\n## X\n`)).toHaveLength(1);
});

test("links code", () => {
  expect(where(README, "# A\n\n```\n## X\n```\n")).toHaveLength(1);
});

test("links takes a relative path from its file's folder", () => {
  const page = "# A\n\n## X\n\n[r](../README.md#r) [x](#x)\n\n[b](docs/a.md)\n";
  const { counted, findings } = links(["README.md", "docs/a.md"],
    reader({ "README.md": README, "docs/a.md": page }));
  expect(counted).toBe(5);
  expect(findings.map((finding) => finding.where)).toEqual(["docs/a.md:7"]);
});

test("links stops at a file of files that read cannot give", () => {
  expect(() => links(["README.md", "docs/z.md"], reader({ "README.md": README })))
    .toThrow("docs/z.md is not there");
});

test("links reads a link in a code span, and none in a code block", () => {
  const read = reader({ "README.md": "# R\n\nRun `[c](c.md)`.\n\n```\n[d](d.md)\n```\n" });
  expect(links(["README.md"], read)).toEqual({
    counted: 1, findings: [{ where: "README.md:3", what: expect.stringContaining("c.md") }],
  });
});

test("links counts a link to another site only in the Skipped line", () => {
  const read = reader({ "README.md": "# R\n\n[a](http://e.org) [b](HTTPS://e.org) [r](#r)\n" });
  expect(links(["README.md"], read)).toEqual({ counted: 1, findings: [] });
  expect(printed).toEqual(["Skipped: 2 links to other sites"]);
});

test("links finds a link that leaves the files of the repository, or has no target", () => {
  const read = reader({ "README.md": "# R\n\n[a](../R.md) [b](/README.md) [c]()\n", "../R.md": "" });
  expect(links(["README.md"], read).findings).toHaveLength(3);
});

test("links takes an anchor from a heading alone", () => {
  expect(where(README.replace("#x", "#x-1"), `${PAGE}\nText.\n`)).toHaveLength(1);
});
