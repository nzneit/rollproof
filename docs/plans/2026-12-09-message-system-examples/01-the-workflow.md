# Task 1: the workflow, its test, and pull request 1

Read the plan's `README.md`, the spec's sections 9 and 10, and
`.github/workflows/rollproof-e2e.yml` first. The task waits twice for the maintainer.

### Task 1: The workflow, and pull request 1

**Files:**
- Create: `.github/workflows/rollproof-examples.yml`
- Create: `PLAN/checks/workflow.test.ts`
- Modify: `docs/specs/2026-12-06-message-system-examples-design.md` (its status, at the
  maintainer's word)

**Interfaces:**
- Consumes: the test names and the command of "The cluster runs" in the plan's `README.md`.
- Produces: `.github/workflows/rollproof-examples.yml`
  The six cluster runs of the examples, started by hand, with no input. Its
  one conclusion is success only when the commit holds the examples and
  exactly six runs passed. It fails on a commit without the examples.
- Produces: `step "The examples are in this commit"`
  Exits 1, with a line that begins ::error::, unless the working folder
  holds examples/go.mod and e2e/examples_test.go.
- Produces: `step "Six runs passed"`
  Reads the file examples.log under RUNNER_TEMP. Exits 0 when exactly six
  of its lines are a passed run of the form given in the plan's README,
  and 1 for any other number.

- [ ] **Step 1: Make `WORK`, and write the test.** Make the folder `WORK` outside the repository.
  In `PLAN/checks/workflow.test.ts`, with `bun:test`, read the workflow with `Bun.YAML.parse`,
  take a step's `run` text by the step's `name`, and run it as GitHub does, with
  `bash --noprofile --norc -eo pipefail -c <text>`, in a temporary folder, with `RUNNER_TEMP` set
  to a second temporary folder. `guard(files)` makes the named files and runs the first step;
  `count(lines)` writes the lines to `examples.log` and runs the second. Each returns the exit
  code and the output. `six` is the six lines of "The cluster runs", each as
  `    --- PASS: TestExampleAMQPWorkers/helm-3 (201.10s)` with its own name.
  ```ts
  expect(guard([]).code).toBe(1);
  expect(guard([]).out).toContain("::error::");
  expect(guard(["examples/go.mod"]).code).toBe(1);
  expect(guard(["e2e/examples_test.go"]).code).toBe(1);
  expect(guard(["examples/go.mod", "e2e/examples_test.go"]).code).toBe(0);

  expect(count(six).code).toBe(0);
  expect(count(six.slice(1)).code).toBe(1);                    // five
  expect(count([...six, six[0]]).code).toBe(1);                // seven
  expect(count(["testing: warning: no tests to run", "PASS"]).code).toBe(1);
  expect(count(six.map((l) => l.trimStart())).code).toBe(1);   // a test's own line is no run
  expect(count(six.map((l) => l.replace("PASS", "FAIL"))).code).toBe(1);

  // every action's pin is one that rollproof-e2e.yml has
  expect(usesOf(e2e)).toEqual(expect.arrayContaining(usesOf(examples)));
  expect(text).toContain("\non:\n  workflow_dispatch:\n\npermissions:\n  contents: read\n");
  expect(job["runs-on"]).toBe("ubuntu-24.04");
  expect(job["timeout-minutes"]).toBeGreaterThan(60);          // above go test's -timeout 60m
  ```
  Run `bun test PLAN/checks`. It fails, because the workflow is not there.

- [ ] **Step 2: Write the workflow.** This is its whole text. The three pins are those of
  `rollproof-e2e.yml` on 2026-12-09; when that file has others on the day, take them from it.
  ```yaml
  name: rollproof examples

  # The cluster runs of the examples under examples/, on Docker, started by hand only
  # (docs/specs/2026-12-06-message-system-examples-design.md, section 9): each example under Helm 3
  # and under Helm 4, and each variant with a fault under Helm 4. The job fails on a commit that
  # has no examples, and when another number than six runs passed, so it never passes with nothing
  # run. go test's limit is below the job's, so that its report is not cut off. A job that fails
  # uploads the results folders that the harness keeps, for three days.

  on:
    workflow_dispatch:

  permissions:
    contents: read

  defaults:
    run:
      shell: bash

  jobs:
    examples:
      runs-on: ubuntu-24.04
      timeout-minutes: 75
      env:
        CGO_ENABLED: "0"
        KIND_EXPERIMENTAL_PROVIDER: docker
      steps:
        - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
          with:
            persist-credentials: false
        - name: The examples are in this commit
          run: |
            if [ ! -f examples/go.mod ] || [ ! -f e2e/examples_test.go ]; then
              echo "::error::this commit has no examples/go.mod or no e2e/examples_test.go, so there is nothing to run"
              exit 1
            fi
        - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
          with:
            go-version: "1.27"
            cache-dependency-path: |
              go.sum
              examples/go.sum
        - name: Helm and kubectl
          run: go run ./hack/fetchhelm
        - name: The six runs
          run: go test -tags examples -p 1 -count=1 ./e2e/ -run '^TestExample' -v -timeout 60m 2>&1 | tee "$RUNNER_TEMP/examples.log"
        - name: Six runs passed
          run: |
            passed="$(grep -c -E '^ +--- PASS: TestExample[A-Za-z0-9]+/helm-[34] ' "$RUNNER_TEMP/examples.log" || true)"
            echo "runs that passed: $passed"
            if [ "$passed" != "6" ]; then
              echo "::error::$passed runs passed, and six are wanted"
              exit 1
            fi
        - name: Where the harness keeps the results
          id: results
          if: failure()
          run: echo "dir=${TMPDIR:-/tmp}/rollproof-e2e-results" >> "$GITHUB_OUTPUT"
        - uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
          if: failure()
          with:
            name: examples-results
            path: ${{ steps.results.outputs.dir }}
            retention-days: 3
            if-no-files-found: warn
  ```
  GitHub runs a `bash` step with `-eo pipefail`, so the step "The six runs" fails when `go test`
  fails, whatever `tee` returns.

- [ ] **Step 3: Run the test, and see each planted fault fail.** `bun test PLAN/checks` passes.
  Then change `"6"` to `"5"` in the workflow, run the test and see `count(six)` fail; put it back.
  Remove `|| [ ! -f e2e/examples_test.go ]`, see `guard(["examples/go.mod"])` fail; put it back.
  `git diff --stat .github/workflows/rollproof-examples.yml` then shows the file as new and whole.

- [ ] **Step 4: The spec's status, at the maintainer's word.** Ask the maintainer whether the
  spec's written form is approved. With a yes, replace the status's last sentence, "The maintainer
  has not yet approved this written form.", with "The maintainer approved this written form on
  DATE. The plan is `docs/plans/2026-12-09-message-system-examples/`." With no answer, leave the
  status as it is, add only the plan's sentence, and say so in the report.

- [ ] **Step 5: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the plan for the message-system examples, and the workflow that runs them' > WORK/msg-plan
  git add PLAN/README.md PLAN/01-the-workflow.md PLAN/02-open-points.md PLAN/03-the-core.md PLAN/04-the-sample-system.md PLAN/05-the-runs-and-example-1.md PLAN/06-example-2.md PLAN/07-the-page-and-delivery.md PLAN/checks/workflow.test.ts .github/workflows/rollproof-examples.yml docs/specs/2026-12-06-message-system-examples-design.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-plan
  ```
  The floor ends `Result: PASS`; the staged list is those eleven paths. In this command and every
  later one, `PLAN` stands for the plan's folder, and the worker writes the folder's path.

- [ ] **Step 6: Pull request 1, at the maintainer's word.** Show the maintainer the branch's
  commits (`git log --oneline main..message-system-examples`) and wait for the word. Then:
  ```
  git push -u origin message-system-examples
  gh pr create --base main --head message-system-examples --title "Add the design and the plan for the message-system examples, and the workflow that runs them" --body-file WORK/pr1-body
  ```
  `WORK/pr1-body` says three things in plain sentences: what the pull request carries; that the
  workflow fails by design until pull request 2 brings the examples; and that nothing of the tool
  changes. It carries no mark of an AI. The maintainer merges. `gh pr checks` then shows the
  required checks; a check that fails is reported with its output.
