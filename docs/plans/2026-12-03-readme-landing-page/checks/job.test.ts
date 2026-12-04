import { expect, test } from "bun:test";
import { job } from "./job";

const CO = "{ uses: actions/checkout@aaa, with: { persist-credentials: false } }";
const SG = '{ uses: actions/setup-go@bbb, with: { go-version: "1.27" } }';
const GO = "{ run: go install x.org/cmd/rollproof@abc, env: { GOBIN: /tmp/bin } }";
const RP = "{ id: rollproof, run: exec rollproof run -f docs/examples/first-run.yaml }";
const UP = "{ if: always(), uses: actions/upload-artifact@ccc }";
const FIX = "{ run: go build ./fixtures/service }";
const CHECK = "{ run: go run ./hack/actioncheck }";
const jobs = (steps: string[], onJob = "") =>
  `jobs:\n  rollproof:\n    runs-on: ubuntu-24.04\n${onJob}    steps:\n` +
  steps.map((s) => `      - ${s}\n`).join("");
const MD = "Text.\n\n```yaml\n" + jobs([CO, "{ run: docker build -t orders:candidate . }", SG,
  GO.replace("@abc", "@<commit>"),
  "{ id: rollproof, run: exec rollproof run, env: { PREVIOUS_VERSION: 1.4.2 } }", UP]) + "```\n";
const TOP = "name: t\non: workflow_dispatch\npermissions: { contents: read }\n";
const JOB = "    timeout-minutes: 30\n";
const GOOD = TOP + jobs([CO, SG, FIX, GO, RP, CHECK, UP], JOB);
const faults: [string, string][] = [
  ["a pin changed on setup-go", GOOD.replace("setup-go@bbb", "setup-go@bbx")],
  ["a defaults block", GOOD.replace("jobs:", "defaults: { run: { shell: bash } }\njobs:")],
  ["an env on the job", GOOD.replace("    steps:", "    env: { A: b }\n    steps:")],
  ["a sixth step of no allowed kind",
    TOP + jobs([CO, SG, FIX, GO, RP, CHECK, "{ run: echo hi }", UP], JOB)],
  ["two matched steps in another order", TOP + jobs([SG, CO, FIX, GO, RP, CHECK, UP], JOB)],
  ["another argument on the rollproof step", GOOD.replace("first-run.yaml", "first-run.yaml -v")],
  ["an env on the workflow's rollproof step",
    GOOD.replace("first-run.yaml }", "first-run.yaml, env: { A: b } }")],
  ["a pull_request trigger",
    GOOD.replace("on: workflow_dispatch", "on: [workflow_dispatch, pull_request]")],
  ["no check step", TOP + jobs([CO, SG, FIX, GO, RP, UP], JOB)],
];

for (const [fault, workflow] of faults) {
  test(`job finds one difference for ${fault}`, () => {
    expect(workflow).not.toBe(GOOD);
    expect(job(MD, workflow).findings).toHaveLength(1);
  });
}

test("job passes a workflow that differs only in the five allowed ways", () => {
  expect(job(MD, GOOD)).toEqual({ counted: 5, findings: [] });
});

test("job throws on a Markdown with no job", () => {
  expect(() => job("", GOOD)).toThrow();
  expect(() => job("No block.", GOOD)).toThrow();
});

test("job finds a Markdown job with no step that builds an image", () => {
  const unbuilt = MD.replace("      - { run: docker build -t orders:candidate . }\n", "");
  expect(unbuilt).not.toBe(MD);
  expect(job(unbuilt, GOOD).findings).toEqual([
    { where: "markdown", what: "It has no step whose run begins docker build." }]);
});
