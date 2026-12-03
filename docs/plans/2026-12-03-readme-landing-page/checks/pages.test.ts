import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import type { Mock } from "bun:test";
import type { NewSentence, Unit } from "./movemap";
import { pages } from "./pages";
import type { Read } from "./result";

const OTHERS = [
  "docs/how-it-works.md", "docs/github-actions.md", "docs/registries.md",
  "docs/specs/2026-11-13-rollproof-design.md",
];
const BASE_TESTING = "# T\n\n## 2. S\n\nOld one. Kept.\n";
const NOW_TESTING = "# T\n\n## 2. S\n\nNew one. Kept. It stopped.\n";

// A Read of docs/testing.md as testing, and of each other page as "x".
function reader(testing: string): Read {
  return (path) => {
    if (path === "docs/testing.md") {
      return testing;
    }
    if (OTHERS.includes(path)) {
      return "x";
    }
    throw new Error(`${path} is not there`);
  };
}

const UNIT_2: Unit = {
  n: 2, section: "", kind: "sentence", text: "It stopped.", outcome: "moves",
  page: "docs/testing.md", heading: "2. S",
};
const NEW_1: NewSentence = {
  file: "docs/testing.md", text: "New one.", kind: "corrects", source: "", replaces: "Old one.",
};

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

test("pages right", () => {
  expect(pages([UNIT_2], [NEW_1], reader(BASE_TESTING), reader(NOW_TESTING)))
    .toEqual({ counted: 3, findings: [] });
  expect(printed).toEqual(OTHERS.map((page) => `Skipped: ${page} has no difference`));
});

test("pages added", () => {
  const { findings } = pages([UNIT_2], [NEW_1], reader(BASE_TESTING),
    reader(NOW_TESTING.replace("It stopped.", "It stopped. It flies.")));
  expect(findings.map((finding) => finding.where)).toEqual(["docs/testing.md:5"]);
  expect(findings[0].what).toContain("It flies.");
});

test("pages removed", () => {
  const { replaces: _, ...noReplaces } = NEW_1;
  const { findings } = pages([UNIT_2], [noReplaces], reader(BASE_TESTING), reader(NOW_TESTING));
  expect(findings).toHaveLength(1);
  expect(findings[0].what).toContain('"Old one."');
});

test("pages takes a unit only for its own page and an outcome that adds it", () => {
  const elsewhere = { ...UNIT_2, page: "docs/registries.md" };
  expect(pages([elsewhere], [NEW_1], reader(BASE_TESTING), reader(NOW_TESTING)).findings)
    .toHaveLength(1);
  const there = { ...UNIT_2, outcome: "there" as const };
  expect(pages([there], [NEW_1], reader(BASE_TESTING), reader(NOW_TESTING)).findings)
    .toHaveLength(1);
  for (const unit of [
    { ...UNIT_2, outcome: "copied" as const },
    { ...UNIT_2, outcome: "short" as const, full: "moves" as const },
    { ...UNIT_2, text: "It halted.", now: "It stopped.", changed: ["form" as const] },
  ]) {
    expect(pages([unit], [NEW_1], reader(BASE_TESTING), reader(NOW_TESTING)).findings)
      .toEqual([]);
  }
  const shortThere = { ...UNIT_2, outcome: "short" as const, full: "there" as const };
  expect(pages([shortThere], [NEW_1], reader(BASE_TESTING), reader(NOW_TESTING)).findings)
    .toHaveLength(1);
});

test("pages takes a new sentence of that file alone", () => {
  const elsewhere = { ...NEW_1, file: "docs/registries.md" };
  expect(pages([UNIT_2], [elsewhere], reader(BASE_TESTING), reader(NOW_TESTING)).findings)
    .toHaveLength(2);
});

test("pages counts nothing when no page differs", () => {
  expect(pages([], [], reader(BASE_TESTING), reader(BASE_TESTING)).counted).toBe(0);
});

test("pages empty", () => {
  expect(pages([], [], () => "", () => "")).toEqual({ counted: 0, findings: [] });
});

const OLD_YAML = "```yaml\na:\n  b: 1\n```";
const NEW_YAML = "```yaml\na:\nb: 1\n```";

test("pages code", () => {
  const moved: Unit = { ...UNIT_2, n: 3, kind: "code", text: OLD_YAML };
  const now = `${NOW_TESTING}\n${NEW_YAML}\n`;
  const { findings } = pages([UNIT_2, moved], [NEW_1], reader(BASE_TESTING), reader(now));
  expect(findings.map((finding) => finding.where)).toEqual(["docs/testing.md:7"]);
  const changed = pages([UNIT_2], [NEW_1], reader(`${BASE_TESTING}\n${OLD_YAML}\n`), reader(now));
  expect(changed.findings.map((finding) => finding.where))
    .toEqual(["docs/testing.md:7", "docs/testing.md:7 at BASE"]);
});

test("pages takes a code block of a unit or a new sentence by its lines", () => {
  const moved: Unit = { ...UNIT_2, n: 3, kind: "code", text: NEW_YAML };
  const now = `${NOW_TESTING}\n${NEW_YAML}\n`;
  expect(pages([UNIT_2, moved], [NEW_1], reader(BASE_TESTING), reader(now)).findings)
    .toEqual([]);
  const corrects: NewSentence = { ...NEW_1, text: NEW_YAML, replaces: OLD_YAML };
  expect(pages([UNIT_2], [NEW_1, corrects], reader(`${BASE_TESTING}\n${OLD_YAML}\n`),
    reader(now))).toEqual({ counted: 5, findings: [] });
});

test("pages takes no code block for a code unit with no fence", () => {
  const unfenced: Unit = { ...UNIT_2, n: 3, kind: "code", text: "a:" };
  const now = `${NOW_TESTING}\n\`\`\`\n\`\`\`\n`;
  expect(pages([UNIT_2, unfenced], [NEW_1], reader(BASE_TESTING), reader(now)).findings
    .map((finding) => finding.where)).toEqual(["docs/testing.md:7"]);
});
