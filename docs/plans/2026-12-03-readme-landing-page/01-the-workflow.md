# Tasks 1 to 4: the check program and `job`, the workflow, the sentences it changes, the run

Read the plan's `README.md`, the spec's sections 5 and 9,
`.github/workflows/rollproof-action.yml` and `hack/actioncheck/main.go` first. Each task rests on
the one before it. Task 4 waits three times for the maintainer.

## The job's block

The job of the spec's section 5, with the pins of this repository's workflows on 2026-12-03.
`check.ts job` reads it as this file's first yaml block with a `jobs:` key; keep it so.

```yaml
jobs:
  rollproof:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - run: docker build -t orders:candidate .
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.27"
      - run: go install github.com/nzneit/rollproof/cmd/rollproof@<commit>
        env:
          CGO_ENABLED: "0"
          GOBIN: ${{ runner.temp }}/bin
      - id: rollproof
        run: exec "$RUNNER_TEMP/bin/rollproof" run
        env:
          PREVIOUS_VERSION: 1.4.2
      - if: always() && steps.rollproof.outputs.out != ''
        uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
        with:
          name: rollproof-results
          path: ${{ steps.rollproof.outputs.out }}
```

### Task 1: The check program and `job`

**Files:**
- Create: `PLAN/checks/check.ts`, `PLAN/checks/result.ts`, `PLAN/checks/markdown.ts`,
  `PLAN/checks/job.ts`
- Test: `PLAN/checks/result.test.ts`, `PLAN/checks/markdown.test.ts`, `PLAN/checks/job.test.ts`

**Interfaces:**
- Consumes: nothing of an earlier task; `Bun.YAML.parse` and `bun:test`.
- Produces: `module docs/plans/2026-12-03-readme-landing-page/checks/check.ts`
  The one command for this plan's checks. One run is one check, named by
  the first argument. It prints its findings, what it counted, and a last
  line that begins "Result:". It exits 0 for a pass, 1 for a fail and 2
  when the check is not verified.
- Produces: `type Finding = { where: string; what: string }`
  One fault that a check found. where is its place: a file and a line, as
  README.md:12; a row of the map, as map:41; or a step, as workflow step 3.
  what is one sentence.
- Produces: `type Checked = { counted: number; findings: Finding[] }`
  What one check saw. counted is the number of things that it looked at,
  in the check's own unit. A check that looked at nothing has counted 0.
- Produces: `report(check: string, checked: Checked): 0 | 1 | 2`
  Prints each finding as "where: what", then "Counted: n", then the Result
  line: PASS for no finding, FAIL for any, NOT VERIFIED when counted is 0.
  Returns the exit code of that line. It never throws.
- Produces: `type Read = (path: string) => string`
  The text of a file of the repository, by its path from the root. It
  throws when the file is not there, and the program then prints
  NOT VERIFIED with the path.
- Produces: `type Fence = { lang: string; line: number; body: string }`
  One fenced code block of a Markdown text. lang is the first word after
  the opening fence, or "". line is the opening fence's line, from 1.
  body is the lines between the fences, without the fence's indentation.
- Produces: `fences(text: string): Fence[]`
  The fenced code blocks of a Markdown text, in order. A fence inside
  another fence's body is part of that body, and is not a block.
- Produces: `job(markdown: string, workflow: string): Checked`
  Compares the job of the Markdown's first yaml block that has a jobs key
  with the one job of the workflow, both given as text. A finding is a
  difference that is not one of the five of the spec's section 5. It
  counts the steps compared. It throws when a side has no job or two.
- Produces: `PLAN/01-the-workflow.md, "The job's block"`
  The job of the spec's section 5 with the three real pins and <commit>.
  Task 2's workflow is checked against it, and Task 11 copies it into the
  README with COMMIT.

- [ ] **Step 0: Commit the plan.** Make the folder `WORK` outside the repository. Commit when
  `git status --short PLAN` shows the plan's files:
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the plan for the README as a landing page' > WORK/msg-plan
  git add PLAN/README.md PLAN/01-the-workflow.md PLAN/02-the-checks.md PLAN/03-the-move-map.md PLAN/04-the-pages.md PLAN/05-the-readme.md PLAN/06-verification-and-delivery.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-plan
  ```
  The floor ends `Result: PASS`; the staged list is those seven paths.

- [ ] **Step 1: Write the tests of `report`, and see them fail.** In `PLAN/checks/result.ts`,
  write `Finding`, `Checked`, `Read` and `report`, each with its interface comment from the
  Interfaces block; `report` returns 0 for now. In `PLAN/checks/result.test.ts`, with
  `console.log` spied and silenced, three tests:
  ```ts
  // printed: the first argument of each call to console.log, in order
  expect(report("job", { counted: 5, findings: [] })).toBe(0);
  expect(printed).toEqual(["Counted: 5", "Result: PASS (job)"]);

  const findings = [{ where: "workflow step 2", what: "The pin differs." }];
  expect(report("job", { counted: 5, findings })).toBe(1);
  expect(printed).toEqual(
    ["workflow step 2: The pin differs.", "Counted: 5", "Result: FAIL (job)"]);

  expect(report("job", { counted: 0, findings: [] })).toBe(2);
  expect(printed).toEqual(["Counted: 0", "Result: NOT VERIFIED (job): counted nothing"]);
  ```
  `bun test PLAN/checks` reports the three failing.

- [ ] **Step 2: Write `report`.** It prints with `console.log`. With `counted` 0 the line is
  `NOT VERIFIED`, whatever the findings. `bun test PLAN/checks` passes.

- [ ] **Step 3: Write the tests of `fences`, and see them fail.** In `PLAN/checks/markdown.ts`,
  write `Fence` and `fences` with their interface comments from the Interfaces block; `fences`
  returns `[]` for now. In `PLAN/checks/markdown.test.ts`, three tests:
  ```ts
  expect(fences("# T\n\n```yaml\na: 1\n```\n\ntext\n\n```\nb\nc\n```\n")).toEqual([
    { lang: "yaml", line: 3, body: "a: 1" }, { lang: "", line: 9, body: "b\nc" }]);
  expect(fences("````markdown\n```yaml\njobs: {}\n```\n````\n")).toEqual([
    { lang: "markdown", line: 1, body: "```yaml\njobs: {}\n```" }]);
  expect(fences("- item\n\n  ```yaml\n  a: 1\n  ```\n")).toEqual([
    { lang: "yaml", line: 3, body: "a: 1" }]);
  ```
  `bun test PLAN/checks` reports the three failing.

- [ ] **Step 4: Write `fences`.** An opening fence is a line of spaces, then three or more
  backticks or tildes, then an info string. A closing fence holds, between spaces, only the
  opening's character, at least as many times. A line of a body never opens a fence. An
  unclosed fence runs to the end. Each body line loses up to as many leading spaces as its
  opening fence had. `bun test PLAN/checks` passes.

- [ ] **Step 5: Write the tests of `job`.** In `PLAN/checks/job.ts`, write `job` with its
  interface comment from the Interfaces block; it returns `{ counted: 0, findings: [] }` for
  now. In `PLAN/checks/job.test.ts`:
  ```ts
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
  // one test for each fault:
  expect(workflow).not.toBe(GOOD);
  expect(job(MD, workflow).findings).toHaveLength(1);
  // and two more:
  expect(job(MD, GOOD)).toEqual({ counted: 5, findings: [] });
  expect(() => job("", GOOD)).toThrow();
  expect(() => job("No block.", GOOD)).toThrow();
  ```
  The empty Markdown is Review Focus 1's empty input.

- [ ] **Step 6: See each test of `job` fail.** `bun test PLAN/checks` reports every test of
  `job` failing. A planted fault that passes here is corrected first.

- [ ] **Step 7: Write `job`.** Its rule, in full:
  1. The Markdown's job is the one job of the first block of `fences(markdown)` whose `lang` is
     `yaml` and whose parse has a `jobs` key. The workflow's job is its one job. No such block,
     or more than one job on a side, is a thrown error, as is a YAML error.
  2. Five steps are matched by what they are, not by place: `uses` begins `actions/checkout@`;
     `uses` begins `actions/setup-go@`; `run` begins `go install `; `id: rollproof`; `uses`
     begins `actions/upload-artifact@`. A kind missing on a side is a finding, and so is a second
     step of one kind on a side.
  3. Each matched pair is equal key for key and value for value, with two allowances. In the
     install step's `run`, the text after the last `@` may differ. In the `rollproof` step, the
     Markdown's `env` is left out, and the workflow's `run` may end with
     ` -f docs/examples/first-run.yaml`. Each key that differs is one finding.
  4. The matched steps stand in the same order on both sides, or it is one finding.
  5. The Markdown's one other step has a `run` that begins `docker build `. The workflow's other
     steps have a `run` that holds `./fixtures/service`, but for one whose `run` holds
     `hack/actioncheck`, directly after the `rollproof` step. Any other step is a finding. A
     workflow with no such check step is a finding too.
  6. `runs-on` is equal. A `defaults` or an `env` key at the workflow's top or on its job is a
     finding. The workflow's `on` is `workflow_dispatch` alone, as a string, a list or a map, or
     it is a finding. A key of the workflow's job other than `runs-on`, `steps`, `name`,
     `permissions`, `timeout-minutes`, `defaults` and `env` is a finding.
  7. `counted` is the number of matched pairs compared.

  `where` is `workflow`, `markdown`, `workflow step <n>` or `markdown step <n>`, `n` counted
  from 1. `bun test PLAN/checks` passes.

- [ ] **Step 8: Write `check.ts`.** With its interface comment from the Interfaces block. An
  unknown check prints `Result: NOT VERIFIED (<name>): no such check`, and an error thrown in a
  check prints `Result: NOT VERIFIED (<check>): <the error's message>`; both exit 2. Otherwise
  the exit code is what `report` returns. For `job`, the second argument is the Markdown file.
  The workflow is `.github/workflows/rollproof-go-install.yml`, read with a `Read` built on
  `readFileSync`. With `--at <commit>`, it is the output of `git show <commit>:<that path>`, run
  with `Bun.spawnSync`; a non-zero exit throws with git's standard error.

- [ ] **Step 9: Run the program on what it cannot check.** Each prints one line and `exit 2`:
  ```
  sh -c 'bun PLAN/checks/check.ts nosuch; echo "exit $?"'
  sh -c 'bun PLAN/checks/check.ts job PLAN/01-the-workflow.md; echo "exit $?"'
  sh -c 'bun PLAN/checks/check.ts job PLAN/01-the-workflow.md --at BASE; echo "exit $?"'
  ```
  The first line is `Result: NOT VERIFIED (nosuch): no such check`. The other two begin
  `Result: NOT VERIFIED (job): ` and name `.github/workflows/rollproof-go-install.yml`.

- [ ] **Step 10: Commit.** `bun test PLAN/checks` passes. Then:
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the check program of the plan for the README and its first check' > WORK/msg-task1
  git add PLAN/checks/check.ts PLAN/checks/result.ts PLAN/checks/markdown.ts PLAN/checks/job.ts PLAN/checks/result.test.ts PLAN/checks/markdown.test.ts PLAN/checks/job.test.ts
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task1
  ```
  The floor ends `Result: PASS`; the staged list is those seven paths.

**Done when:** the tests pass, each planted fault failed first, and the commit is made.

### Task 2: The workflow

**Files:**
- Create: `.github/workflows/rollproof-go-install.yml`

**Interfaces:**
- Consumes: the job's block; `bun PLAN/checks/check.ts job`.
- Produces: `gh workflow run rollproof-go-install.yml --ref main`
  The test of a job without the action, started by hand only. Task 4
  starts it once on the default branch.

- [ ] **Step 1: See `job` find no workflow.**
  `bun PLAN/checks/check.ts job PLAN/01-the-workflow.md` ends with a line that begins
  `Result: NOT VERIFIED (job): `.

- [ ] **Step 2: Write the workflow.** In this order:
  - `name: rollproof go install`, a blank line, and this comment:
    ```
    # The test of a job without the action (docs/specs/2026-12-03-readme-landing-page-design.md,
    # section 5, "The verifying workflow"), started by hand only, on the default branch only. The
    # job builds the fixture's images as the suite's harness builds them, installs the tool with
    # go install at the commit of its own run, and starts it with a plain step on the first run's
    # file. hack/actioncheck then checks the step's outputs, its results folder and its job
    # summary. The checkout, the set-up of Go, the install, the start and the upload carry the keys
    # and the values of that section's job. No default and no variable is set for the whole job.
    ```
  - `on:` with `workflow_dispatch:` alone; `permissions:` with `contents: read`. No `defaults`,
    and no `env` at the top or on the job.
  - One job, `rollproof`, with `runs-on: ubuntu-24.04` and `timeout-minutes: 30`.
  - The checkout and the set-up of Go, with exactly the keys and values of the block.
  - The step "The fixture's images, built as the suite's harness builds them", copied from
    `rollproof-action.yml` with its `name` and `run`, and with its own `env`:
    `CGO_ENABLED: "0"`.
  - The install, as the block has it, with `${{ github.sha }}` after the `@`.
  - The start, with no other key:
    `run: exec "$RUNNER_TEMP/bin/rollproof" run -f docs/examples/first-run.yaml` and
    `id: rollproof`.
  - The check step, exactly:
    ```yaml
          - name: Check the step's outputs, its results folder and its job summary
            env:
              VERDICT: ${{ steps.rollproof.outputs.verdict }}
              OUT: ${{ steps.rollproof.outputs.out }}
            run: |
              if [ -z "$OUT" ]; then echo "the step's output out is empty" >&2; exit 1; fi
              case $OUT in
                "$RUNNER_TEMP"/*) ;;
                *) echo "the step's output out is $OUT; want a folder under $RUNNER_TEMP" >&2; exit 1 ;;
              esac
              go run ./hack/actioncheck -verdict "$VERDICT" -out "$OUT" -want-verdict pass -want-out "$OUT" -step-files "$RUNNER_TEMP/_runner_file_commands"
    ```
  - The upload, as the block has it. The five steps of the block get no `name`.

- [ ] **Step 3: Check the workflow against the block.**
  `bun PLAN/checks/check.ts job PLAN/01-the-workflow.md` prints two lines, `Counted: 5` and
  `Result: PASS (job)`. A finding is corrected in the workflow alone.

- [ ] **Step 4: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add a workflow that installs the tool with go install and checks the run of a plain step' > WORK/msg-task2
  git add .github/workflows/rollproof-go-install.yml
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task2
  ```
  The floor ends `Result: PASS`; the staged list is that one path.

**Done when:** `job` ends `Result: PASS (job)` and the commit is made.

### Task 3: The sentences that the workflow changes

**Files:**
- Modify: `docs/testing.md` (section 4), `README.md` (line 283), `hack/actioncheck/main.go` (its
  first comment), `docs/specs/2026-11-13-rollproof-design.md` (its dates and section 13)

**Interfaces:**
- Consumes: Task 2's workflow.
- Produces: `has not run yet (DATE)`
  The words in docs/testing.md, section 4, and in README.md, line 283,
  that say that the workflow has not run. Tasks 10 and 11 replace each
  with the place of the record of the run.

- [ ] **Step 1: `docs/testing.md`.** In section 4's sentence "The rest start by hand only: …",
  add after the clause on `rollproof-action.yml`, between semicolons: "`rollproof-go-install.yml`
  installs the tool with `go install` at the commit of its own run, starts it with a plain step on
  the first run's file and checks that step's outputs, and it has not run yet (DATE)".

- [ ] **Step 2: `README.md`.** On line 283, replace "But no workflow that installs the tool with
  `go install` is in this repository. None was run for this page." with "A workflow that installs
  the tool with `go install` is in this repository: `.github/workflows/rollproof-go-install.yml`.
  It has not run yet (DATE)." Nothing else on the line changes.

- [ ] **Step 3: `hack/actioncheck/main.go`.** Its first five lines become, and no other line
  changes:
  ```go
  // Command actioncheck checks one run of the tool on GitHub Actions, in the action's own test
  // (.github/workflows/rollproof-action.yml) or in the test of a step without the action
  // (.github/workflows/rollproof-go-install.yml): the step's two outputs, the results folder's
  // result.json, and the step's job summary, read in the runner's masked copy. It prints one line
  // for each fault and exits 1, or exits 0 when every check holds; a flag it cannot read exits 2.
  ```

- [ ] **Step 4: The tool's design.** Its fourth line becomes these two:
  ```
  2026-11-18, 2026-11-19, 2026-11-20, 2026-11-22, 2026-11-25, 2026-11-26, 2026-11-27, 2026-12-01 and
  DATE.
  ```
  In section 13's paragraph "After graduation", after the sentence that ends "start by hand only,
  as they did.", add: "So does `rollproof-go-install.yml`, which installs the tool with
  `go install` and starts it with a plain step, to verify the job that the README shows
  (`docs/specs/2026-12-03-readme-landing-page-design.md`, section 5)." Rewrap the rest of the
  paragraph at 100 columns.

- [ ] **Step 5: Read each sentence back.**
  ```
  grep -nF 'a time limit; `rollproof-go-install.yml` installs the tool with' docs/testing.md
  grep -nF 'has not run yet (DATE); `rollproof-proofs.yml`' docs/testing.md
  grep -nF 'is in this repository: `.github/workflows/rollproof-go-install.yml`. It has not run yet (DATE).' README.md
  grep -cF 'None was run for this page.' README.md
  sed -n 1,5p hack/actioncheck/main.go
  sed -n 4,5p docs/specs/2026-11-13-rollproof-design.md
  grep -n 'rollproof-go-install' docs/specs/2026-11-13-rollproof-design.md
  git diff --stat
  ```
  A pass, in order: line 31; line 31; line 283; `0`; the lines of Step 3; the lines of Step 4;
  one line, numbered 2854 or 2855; and the four files of this task, with no other.

- [ ] **Step 6: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Say in the pages, the design and actioncheck that a workflow installs the tool with go install' > WORK/msg-task3
  git add docs/testing.md README.md hack/actioncheck/main.go docs/specs/2026-11-13-rollproof-design.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task3
  ```
  The floor ends `Result: PASS`; the staged list is those four paths.

**Done when:** Step 5 passes and the commit is made.

### Task 4: Pull request 1 and the run

**Files:**
- Create, outside the repository: `WORK/pr1-body`, `WORK/run`, `WORK/run.log`

**Interfaces:**
- Consumes: the branch `readme-landing-page` with Tasks 1 to 3 committed.
- Produces: `WORK/run`
  The facts of the run that the README cites, one a line: its number, its
  date, its commit, the version of the runner's image, its conclusion, and
  the exit code of the check step. Tasks 10 and 11 write from it.

- [ ] **Step 1: Stop for the push.** Ask the maintainer: "May I push `readme-landing-page` and
  open pull request 1 to `main`? The workflow has not run." Wait for the word.

- [ ] **Step 2: Push and open the pull request.** Write `WORK/pr1-body`: what the pull request
  carries (the design, the plan, the check program's first check, the workflow, the four
  sentences), and that the workflow has not run. No attribution line. Then:
  ```
  git push -u origin readme-landing-page
  gh pr create --repo nzneit/rollproof --base main --head readme-landing-page --title "Add a workflow that installs rollproof with go install, and the plan for the README" --body-file WORK/pr1-body
  ```

- [ ] **Step 3: Read the required checks.**
  `gh pr checks readme-landing-page --repo nzneit/rollproof --watch` ends with `floor` and
  `unit` at `pass`. A check that fails is read, corrected in a commit made as in Task 3, Step 6,
  and pushed under the same word.

- [ ] **Step 4: Stop for the merge.** The merge is the maintainer's. Say that both checks pass,
  and wait for the merge. Then run `git fetch origin`.

- [ ] **Step 5: Stop for the run.** Ask: "Will you start `rollproof-go-install.yml` on `main`, or
  may I?" Wait. If the word is to start it, run
  `gh workflow run rollproof-go-install.yml --repo nzneit/rollproof --ref main`.

- [ ] **Step 6: Watch the run.** Take the run's `databaseId` as `RUN` and its `headSha` as
  `COMMIT`:
  ```
  gh run list --repo nzneit/rollproof --workflow rollproof-go-install.yml --limit 1 --json databaseId,headSha,conclusion,createdAt
  gh run watch RUN --repo nzneit/rollproof --exit-status
  ```
  The conclusion is `success`.

- [ ] **Step 7: If the run fails.** Read `gh run view RUN --repo nzneit/rollproof --log-failed`.
  Correct it on a branch made with `git switch -c rollproof-go-install-fix origin/main` (`-2`
  for a second), keeping `job` at `PASS`. Go again from Step 1: a pull request, its checks, the
  merge, a new run. Only a run that passed is recorded.

- [ ] **Step 8: Write `WORK/run`.** Run
  `gh run view RUN --repo nzneit/rollproof --log > WORK/run.log`. The image's version is the
  `Version:` line of the log's first group, "Runner Image":
  `grep -n -m 1 -A 3 'Runner Image' WORK/run.log`. The check step passed, so it exited 0, and
  `actioncheck` prints nothing when it finds no fault. `WORK/run` holds six lines:
  ```
  run: RUN
  date: <the date of createdAt, as YYYY-MM-DD>
  commit: COMMIT
  image: ubuntu-24.04 <the version>
  conclusion: success
  check step: exit 0; actioncheck printed nothing
  ```

- [ ] **Step 9: Confirm the commit is on the default branch.**
  `git merge-base --is-ancestor COMMIT origin/main` exits 0. This task makes no commit.

**Done when:** the run on `main` passed, `WORK/run` holds its six lines, and Step 9 exits 0.
