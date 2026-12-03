import { expect, test } from "bun:test";
import { cover } from "./cover";
import type { Unit } from "./movemap";

// The units of the given texts, numbered from 1.
function units(...texts: string[]): Unit[] {
  return texts.map((text, i) => ({ n: i + 1, section: "", kind: "sentence", text }));
}

const BASE = "# T\n\nIt ran. It stopped.\n";

test("cover right", () => {
  expect(cover(units("# T", "It ran.", "It stopped."), BASE)).toEqual({ counted: 3, findings: [] });
});

test("cover gap", () => {
  const { findings } = cover(units("# T", "It stopped."), BASE);
  expect(findings.map((finding) => finding.where)).toEqual(["map:2"]);
  expect(findings[0].what).toContain('"stopped."');
  expect(findings[0].what).toContain('"ran. It stopped."');
});

test("cover order", () => {
  const { findings } = cover(units("# T", "It stopped.", "It ran."), BASE);
  expect(findings.map((finding) => finding.where)).toEqual(["map:2"]);
});

test("cover code", () => {
  const code = [...units("# T"), { n: 2, section: "", kind: "code", text: "```sh\nls  -l\n```" }];
  const { findings } = cover(code as Unit[], "# T\n\n```sh\nls -l\n```\n");
  expect(findings.map((finding) => finding.where)).toEqual(["map:2"]);
});

test("cover puts a difference after the last unit at the last unit", () => {
  const { findings } = cover(units("# T", "It ran."), BASE);
  expect(findings.map((finding) => finding.where)).toEqual(["map:2"]);
  expect(cover(units("# T", "It ran.", "It stopped.", "More."), BASE).findings
    .map((finding) => finding.where)).toEqual(["map:4"]);
});

test("cover counts nothing when there is no unit", () => {
  expect(cover([], BASE).counted).toBe(0);
});

test("cover empty", () => {
  expect(cover([], "")).toEqual({ counted: 0, findings: [] });
});
