import { expect, test } from "bun:test";
import { top } from "./top";

const RIGHT = "# R\n\n- [A](#a)\n- [Use it in CI](#use-it-in-ci)\n\n## A\n\nx\n\n## Use it in CI\n\ny\n";

function where(readme: string): string[] {
  return top(readme).findings.map((finding) => finding.where);
}

test("top right", () => {
  expect(top(RIGHT)).toEqual({ counted: 2, findings: [] });
});

test("top empty", () => {
  expect(top("").counted).toBe(0);
});

test("top line 26", () => {
  expect(where(RIGHT.replace("# R\n", `# R\n${"\n".repeat(22)}`))).toEqual(["README.md:26"]);
});

test("top line 25", () => {
  expect(where(RIGHT.replace("# R\n", `# R\n${"\n".repeat(21)}`))).toEqual([]);
});

test("top missing", () => {
  const { findings } = top(RIGHT.replace("- [A](#a)\n", ""));
  expect(findings).toHaveLength(1);
  expect(findings[0].what).toContain('"A"');
});

test("top order", () => {
  expect(where(RIGHT.replace("- [A](#a)\n- [Use it in CI](#use-it-in-ci)\n",
    "- [Use it in CI](#use-it-in-ci)\n- [A](#a)\n"))).toHaveLength(1);
});

test("top no CI", () => {
  const { findings } = top(RIGHT.replace("[Use it in CI](#use-it-in-ci)", "[B](#b)")
    .replace("## Use it in CI", "## B"));
  expect(findings).toHaveLength(1);
  expect(findings[0].what).toContain("Use it in CI");
});

test("top takes the anchors of all the file's headings in one seen", () => {
  const repeat = "# A\n\n- [A](#a-1)\n- [Use it in CI](#use-it-in-ci)\n\n## A\n\nx\n\n## Use it in CI\n";
  expect(where(repeat)).toEqual([]);
  expect(where(repeat.replace("#a-1", "#a"))).toHaveLength(1);
});

test("top takes the first run of items as the contents", () => {
  const later = RIGHT.replace("- [Use it in CI](#use-it-in-ci)\n",
    "\nText.\n\n- [Use it in CI](#use-it-in-ci)\n");
  expect(where(later)).toEqual(["README.md:13"]);
});

test("top finds a README with no contents list", () => {
  const { findings } = top("# R\n\n## A\n\n## Use it in CI\n");
  expect(findings.map((finding) => finding.where)).toEqual(["README.md:3", "README.md:5"]);
});

test("top ends the contents at the last line of its last item", () => {
  const wrapped = RIGHT.replace("# R\n", `# R\n${"\n".repeat(21)}`)
    .replace("[Use it in CI](#use-it-in-ci)\n", "[Use it in CI](#use-it-in-ci)\n  and more\n");
  expect(where(wrapped)).toEqual(["README.md:26"]);
});

test("top takes no link to another file as a link to a section", () => {
  expect(where(RIGHT.replace("(#a)", "(docs/a.md#a)"))).toEqual(["README.md:6"]);
});
