// Runs the steps "The examples are in this commit" and "Six runs passed" of rollproof-examples.yml
// against planted faults, and holds the workflow to the pins and limits of rollproof-e2e.yml.
import { expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

const root = join(import.meta.dir, "..", "..", "..", "..");
const examplesPath = join(root, ".github", "workflows", "rollproof-examples.yml");
const e2ePath = join(root, ".github", "workflows", "rollproof-e2e.yml");

const text = readFileSync(examplesPath, "utf8");
const examples = Bun.YAML.parse(text) as any;
const e2e = Bun.YAML.parse(readFileSync(e2ePath, "utf8")) as any;
const job = examples.jobs.examples;

// stepsOf returns every step of every job of a parsed workflow.
function stepsOf(workflow: any): any[] {
  return Object.values<any>(workflow.jobs).flatMap((j) => j.steps ?? []);
}

// usesOf returns the pinned action of each step that has one.
function usesOf(workflow: any): string[] {
  return stepsOf(workflow)
    .map((s) => s.uses)
    .filter((u): u is string => typeof u === "string");
}

// runOf returns the text of the step that has this name.
function runOf(name: string): string {
  const step = job.steps.find((s: any) => s.name === name);
  if (!step || typeof step.run !== "string") {
    throw new Error(`the workflow has no step named "${name}" with a run text`);
  }
  return step.run;
}

// runStep runs a step's text as GitHub runs a bash step, in a folder of its own, and
// returns its exit code and its output.
function runStep(
  name: string,
  setup: (work: string, runnerTemp: string) => void,
): { code: number; out: string } {
  const work = mkdtempSync(join(tmpdir(), "examples-work-"));
  const runnerTemp = mkdtempSync(join(tmpdir(), "examples-temp-"));
  try {
    setup(work, runnerTemp);
    const r = Bun.spawnSync(["bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", runOf(name)], {
      cwd: work,
      env: { PATH: process.env.PATH ?? "", RUNNER_TEMP: runnerTemp },
    });
    return { code: r.exitCode ?? -1, out: r.stdout.toString() + r.stderr.toString() };
  } finally {
    rmSync(work, { recursive: true, force: true });
    rmSync(runnerTemp, { recursive: true, force: true });
  }
}

// guard makes the named files and runs the step "The examples are in this commit".
function guard(files: string[]): { code: number; out: string } {
  return runStep("The examples are in this commit", (work) => {
    for (const f of files) {
      const p = join(work, f);
      mkdirSync(dirname(p), { recursive: true });
      writeFileSync(p, "");
    }
  });
}

// count writes the lines to examples.log and runs the step "Six runs passed".
function count(lines: string[]): { code: number; out: string } {
  return runStep("Six runs passed", (_work, runnerTemp) => {
    writeFileSync(join(runnerTemp, "examples.log"), lines.map((l) => l + "\n").join(""));
  });
}

const names = [
  "TestExampleAMQPWorkers/helm-3",
  "TestExampleAMQPWorkers/helm-4",
  "TestExampleAMQPWorkersBad/helm-4",
  "TestExampleAMQPLeader/helm-3",
  "TestExampleAMQPLeader/helm-4",
  "TestExampleAMQPLeaderBad/helm-4",
];
const six = names.map((n) => `    --- PASS: ${n} (201.10s)`);

test("the step that looks for the examples", () => {
  expect(guard([]).code).toBe(1);
  expect(guard([]).out).toContain("::error::");
  expect(guard(["examples/go.mod"]).code).toBe(1);
  expect(guard(["e2e/examples_test.go"]).code).toBe(1);
  expect(guard(["examples/go.mod", "e2e/examples_test.go"]).code).toBe(0);
});

test("the step that counts the runs wants exactly six", () => {
  expect(count(six).code).toBe(0);
  expect(count(six.slice(1)).code).toBe(1); // five
  expect(count([...six, six[0]]).code).toBe(1); // seven
  expect(count(["testing: warning: no tests to run", "PASS"]).code).toBe(1);
  expect(count(six.map((l) => l.trimStart())).code).toBe(1); // a test's own line is no run
  expect(count(six.map((l) => l.replace("PASS", "FAIL"))).code).toBe(1);
});

test("the workflow keeps the pins and the limits of the suite's workflow", () => {
  // every action's pin is one that rollproof-e2e.yml has
  expect(usesOf(e2e)).toEqual(expect.arrayContaining(usesOf(examples)));
  expect(text).toContain("\non:\n  workflow_dispatch:\n\npermissions:\n  contents: read\n");
  expect(job["runs-on"]).toBe("ubuntu-24.04");
  expect(job["timeout-minutes"]).toBeGreaterThan(60); // above go test's -timeout 60m
});
