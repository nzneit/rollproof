import { fences } from "./markdown";
import type { Checked, Finding } from "./result";

type Fields = Record<string, unknown>;
type Places = Record<string, number>;

// The five steps that are matched by what they are, not by place.
const KINDS: { name: string; is: (step: Fields) => boolean }[] = [
  { name: "checkout", is: (step) => begins(step.uses, "actions/checkout@") },
  { name: "setup-go", is: (step) => begins(step.uses, "actions/setup-go@") },
  { name: "install", is: (step) => begins(step.run, "go install ") },
  { name: "rollproof", is: (step) => step.id === "rollproof" },
  { name: "upload", is: (step) => begins(step.uses, "actions/upload-artifact@") },
];

const RUN_FILE = " -f docs/examples/first-run.yaml";

const JOB_KEYS = new Set([
  "runs-on", "steps", "name", "permissions", "timeout-minutes", "defaults", "env",
]);

// Compares the job of the Markdown's first yaml block that has a jobs key
// with the one job of the workflow, both given as text. A finding is a
// difference that is not one of the five of the spec's section 5. It
// counts the steps compared. It throws when a side has no job or two.
export function job(markdown: string, workflow: string): Checked {
  const wanted = markdownJob(markdown);
  const top = Bun.YAML.parse(workflow);
  const got = onlyJob(top, "workflow");
  const findings: Finding[] = [];
  const counted = compareSteps(stepsOf(wanted), stepsOf(got), findings);
  compareSettings(top as Fields, wanted, got, findings);
  return { counted, findings };
}

function markdownJob(markdown: string): Fields {
  for (const fence of fences(markdown)) {
    if (fence.lang !== "yaml") {
      continue;
    }
    const parsed = Bun.YAML.parse(fence.body);
    if (isMap(parsed) && "jobs" in parsed) {
      return onlyJob(parsed, "markdown");
    }
  }
  throw new Error("the markdown has no yaml block with a jobs key");
}

function onlyJob(doc: unknown, side: string): Fields {
  const jobs = isMap(doc) ? doc.jobs : undefined;
  const names = isMap(jobs) ? Object.keys(jobs) : [];
  if (names.length !== 1) {
    throw new Error(`the ${side} has ${names.length} jobs, where one is wanted`);
  }
  const found = (jobs as Fields)[names[0]];
  if (!isMap(found)) {
    throw new Error(`the ${side}'s job ${names[0]} is not a map`);
  }
  return found;
}

function stepsOf(job: Fields): Fields[] {
  return Array.isArray(job.steps) ? job.steps.map((step) => (isMap(step) ? step : {})) : [];
}

function kindOf(step: Fields): string | undefined {
  return KINDS.find((kind) => kind.is(step))?.name;
}

// The place of the first step of each kind on one side. A kind that is
// missing, or a second step of one kind, is a finding.
function placeKinds(steps: Fields[], side: string, findings: Finding[]): Places {
  const places: Places = {};
  steps.forEach((step, i) => {
    const kind = kindOf(step);
    if (kind === undefined) {
      return;
    }
    if (kind in places) {
      findings.push({ where: `${side} step ${i + 1}`, what: `It is a second ${kind} step.` });
      return;
    }
    places[kind] = i;
  });
  for (const kind of KINDS) {
    if (!(kind.name in places)) {
      findings.push({ where: side, what: `It has no ${kind.name} step.` });
    }
  }
  return places;
}

function compareSteps(wanted: Fields[], got: Fields[], findings: Finding[]): number {
  const wantedPlaces = placeKinds(wanted, "markdown", findings);
  const gotPlaces = placeKinds(got, "workflow", findings);
  const paired = KINDS.map((kind) => kind.name)
    .filter((name) => name in wantedPlaces && name in gotPlaces);
  for (const name of paired) {
    const place = gotPlaces[name];
    comparePair(name, wanted[wantedPlaces[name]], got[place], place, findings);
  }
  const order = (places: Places) =>
    [...paired].sort((a, b) => places[a] - places[b]).join(" ");
  if (order(wantedPlaces) !== order(gotPlaces)) {
    findings.push({
      where: "workflow",
      what: "Its matched steps stand in another order than the markdown's.",
    });
  }
  compareOtherSteps(wanted, got, gotPlaces.rollproof, findings);
  return paired.length;
}

// Compares one matched pair key for key, with the allowances of the
// install step's commit and the rollproof step's file and env.
function comparePair(
  kind: string, wanted: Fields, got: Fields, place: number, findings: Finding[],
) {
  const left = { ...wanted };
  const right = { ...got };
  if (kind === "install") {
    left.run = beforeCommit(left.run as string);
    right.run = beforeCommit(right.run as string);
  }
  if (kind === "rollproof") {
    delete left.env;
    if (typeof right.run === "string" && right.run.endsWith(RUN_FILE)) {
      right.run = right.run.slice(0, -RUN_FILE.length);
    }
  }
  for (const key of new Set([...Object.keys(left), ...Object.keys(right)])) {
    if (!Bun.deepEquals(left[key], right[key])) {
      findings.push({
        where: `workflow step ${place + 1}`,
        what: `The ${kind} step's ${key} differs from the markdown's.`,
      });
    }
  }
}

// The install's run up to its last @, so that the commit after it may differ.
// The install step's run is a string, as its kind is told by the run.
function beforeCommit(run: string): string {
  return run.replace(/@[^@]*$/, "@");
}

// The markdown's one other step builds the image. The workflow's other
// steps build the fixture, but for the check step after the rollproof step.
function compareOtherSteps(
  wanted: Fields[], got: Fields[], rollproof: number | undefined, findings: Finding[],
) {
  let built = false;
  wanted.forEach((step, i) => {
    if (kindOf(step) !== undefined) {
      return;
    }
    if (!built && begins(step.run, "docker build ")) {
      built = true;
      return;
    }
    findings.push({ where: `markdown step ${i + 1}`, what: "It is a step of no allowed kind." });
  });
  if (!built) {
    findings.push({ where: "markdown", what: "It has no step whose run begins docker build." });
  }
  const check = rollproof === undefined ? -1 : rollproof + 1;
  let checked = false;
  got.forEach((step, i) => {
    if (kindOf(step) !== undefined || holds(step.run, "./fixtures/service")) {
      return;
    }
    if (i === check && holds(step.run, "hack/actioncheck")) {
      checked = true;
      return;
    }
    findings.push({ where: `workflow step ${i + 1}`, what: "It is a step of no allowed kind." });
  });
  if (!checked) {
    findings.push({
      where: "workflow",
      what: "No step runs hack/actioncheck directly after the rollproof step.",
    });
  }
}

function compareSettings(top: Fields, wanted: Fields, got: Fields, findings: Finding[]) {
  const add = (what: string) => findings.push({ where: "workflow", what });
  if (!Bun.deepEquals(wanted["runs-on"], got["runs-on"])) {
    add("Its job's runs-on differs from the markdown's.");
  }
  for (const key of ["defaults", "env"]) {
    if (key in top) {
      add(`It sets ${key} at its top.`);
    }
    if (key in got) {
      add(`Its job sets ${key}.`);
    }
  }
  if (!dispatchOnly(top.on)) {
    add("Its on is not workflow_dispatch alone.");
  }
  for (const key of Object.keys(got)) {
    if (!JOB_KEYS.has(key)) {
      add(`Its job has the key ${key}, which is not allowed.`);
    }
  }
}

function dispatchOnly(on: unknown): boolean {
  const names = Array.isArray(on) ? on : isMap(on) ? Object.keys(on) : [on];
  return names.length === 1 && names[0] === "workflow_dispatch";
}

function isMap(value: unknown): value is Fields {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function begins(value: unknown, prefix: string): boolean {
  return typeof value === "string" && value.startsWith(prefix);
}

function holds(value: unknown, part: string): boolean {
  return typeof value === "string" && value.includes(part);
}
