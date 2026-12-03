import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import type { Mock } from "bun:test";
import { report } from "./result";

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

test("report passes a check with no finding", () => {
  expect(report("job", { counted: 5, findings: [] })).toBe(0);
  expect(printed).toEqual(["Counted: 5", "Result: PASS (job)"]);
});

test("report fails a check with a finding, and prints the finding", () => {
  const findings = [{ where: "workflow step 2", what: "The pin differs." }];
  expect(report("job", { counted: 5, findings })).toBe(1);
  expect(printed).toEqual(
    ["workflow step 2: The pin differs.", "Counted: 5", "Result: FAIL (job)"]);
});

test("report does not verify a check that counted nothing", () => {
  expect(report("job", { counted: 0, findings: [] })).toBe(2);
  expect(printed).toEqual(["Counted: 0", "Result: NOT VERIFIED (job): counted nothing"]);
});
