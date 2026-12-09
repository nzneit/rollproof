# Tasks 11 to 14: the page, the pointers, the verification, the delivery

Read the plan's `README.md`, the spec's sections 8, 9 and 10, and `PLAN/record.md` as it stands
first. Task 14 waits twice for the maintainer.

### Task 11: The page

**Files:**
- Create: `docs/message-systems.md`
- Modify: `e2e/examples_helpers_test.go` (one test)

**Interfaces:**
- Consumes: the two examples as they are; `rabbitmqRef` (Task 8); the record's notes and numbers.
- Produces: `docs/message-systems.md`
  The page for an engineer whose system consumes messages and who does
  not know the probe contract. It leads from a kind of system to an
  example, and gives the commands that run one and that copy one.
- Produces: `func TestThePageNamesTheBrokersImage(t *testing.T)`
  Fails unless the page holds rabbitmqRef twice or more: in the command
  that pulls the image and in the command that tags it.

**The page's headings**, in this order: `# Probes for systems that consume messages`;
`## 1. Status`; `## 2. Find your case`; `## 3. The pattern`; `## 4. What each trace can show`;
`## 5. The limits to set, and the report to expect`; `## 6. Run an example, and copy one`;
`## 7. What a pass shows, and what it does not show`; `## 8. The core's rules in words`.

- [ ] **Step 1: Write the test, and see it fail.** `TestThePageNamesTheBrokersImage` reads
  `../docs/message-systems.md`. `go test ./e2e/ -run TestThePageNamesTheBrokersImage` fails,
  because the page is not there.

- [ ] **Step 2: Write sections 1 to 5 and 7 to 8.** Each sentence follows the style rules of
  "Global Constraints". What each section holds comes from the spec's section 8, part by part:
  - **1.** The page is written from the spec and from the examples under `examples/`. "Run" marks
    a statement that was executed, "read" one taken from a source, "reasoned" one that no example
    uses yet; a date is the day of either. Where the page and the contract differ, the contract
    wins.
  - **2.** A table from a kind of system to a folder, with the two examples that are built. One
    line names the three that are planned, and says that none is built.
  - **3.** The three things that a team decides: how a message goes in, where its trace is read,
    and the deadline. Then the two conditions of the spec's section 8, part 2, each with its
    reason.
  - **4.** The spec's table of traces. A row that no example uses is marked "reasoned".
  - **5.** `limits.silence` and `limits.settle` with the rule for each; the limit of 8 s and its
    reason; the classes `late` and `send`; the closing note with its twelve fields, from the
    README of the plan; the report's lines on a custom probe (contract, section 11).
  - **7.** The five items of the spec's section 8, part 6, as a list. Then what this work did not
    verify, as a second list: a broker as a managed service, arm64, Podman, and the three examples
    that are planned.
  - **8.** The rules of the spec's section 6 in words, for a team that writes its probe in
    another language: the id, the rate, one send at a time, the four rows of judging, the first
    decision, the stop and its wait, and the rule on a part's own output.

- [ ] **Step 3: Write section 6, with these commands.** `<ref>` is `rabbitmqRef`, written out.
  The section says, as `docs/first-run.md` does, what to write when the engine is nerdctl and what
  to put before the last command on a machine with two engines. The first block runs example 1,
  from the root of a clone:
  ```sh
  env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
  env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/system ./system
  docker build -t rollproof-example-system:dev -f examples/system/Dockerfile bin
  env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-workers/probe
  docker build -t rollproof-example-amqp-workers-probe:dev -f examples/amqp-workers/probe/Dockerfile bin
  docker pull --platform linux/amd64 <ref>
  docker tag <ref> rollproof-example-rabbitmq:dev
  ./bin/rollproof run -f examples/amqp-workers/rollproof.yaml
  ```
  The second block runs example 2: its probe's two lines with `amqp-leader` in the place of
  `amqp-workers`, and the run of `examples/amqp-leader/rollproof.yaml`. One sentence says that
  `rollproof-bad.yaml` in either folder gives a fail, and what the report then shows. The third
  block copies example 1, from the root of the team's repository, where `<clone>` is the path of
  a clone of rollproof:
  ```sh
  mkdir -p rollout-test/internal
  cp -R <clone>/examples/amqp-workers rollout-test/amqp-workers
  cp -R <clone>/examples/internal/msgprobe rollout-test/internal/msgprobe
  go -C rollout-test mod init example.com/team/rollout-test
  go -C rollout-test get github.com/rabbitmq/amqp091-go@v1.17.0
  go -C rollout-test test ./...
  env CGO_ENABLED=0 go -C rollout-test build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-workers/probe
  docker build -t rollout-test-probe:dev -f rollout-test/amqp-workers/probe/Dockerfile bin
  rollproof run -f rollout-test/amqp-workers/rollproof.yaml
  ```
  Around that block the section gives the five steps of the spec's section 7 in its order, and
  says for each which line of the block does it or what the reader edits by hand:
  1. The module: the fourth and fifth lines.
  2. The import path: in `probe/main.go`, `rollproof-examples/internal/msgprobe` becomes
     `example.com/team/rollout-test/internal/msgprobe`. The sixth line then passes.
  3. The chart: in `rollproof.yaml`, both `chart:` lines name the team's chart, the values are
     the team's, and `images.system` names the team's image.
  4. The two parts and the configuration: the bodies of `send` and `watch`, the queues' names,
     `PROBE_DEADLINE` and the limits.
  5. The image: the last lines but one, and `images.probe.local` becomes `rollout-test-probe:dev`.

  The section leaves a place for each measured time, written as `TIME-1` to `TIME-3`, which Task
  13 fills. The test of Step 1 passes.

- [ ] **Step 4: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Add the page for probes of systems that consume messages' > WORK/msg-page
  git add docs/message-systems.md e2e/examples_helpers_test.go
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-page
  ```
  The task's reviewer reads the page against the spec's section 8 part by part, and against each
  style rule, and names every sentence that breaks one.

### Task 12: The pointers

**Files:**
- Modify: `README.md`, `docs/probe-contract.md`, `docs/testing.md`,
  `docs/specs/2026-11-13-rollproof-design.md`, `.github/dependabot.yml`

**Interfaces:**
- Consumes: the page (Task 11); the workflow (Task 1); the command of "The cluster runs".
- Produces: `the pointers of the spec's section 8`
  One line in each of three places of the README, one line in the
  contract's section 2, the examples in docs/testing.md and in the tool's
  design, and Dependabot's entry for the examples' module.

- [ ] **Step 1: The README, three lines.** Each is one sentence of 25 words at most, and each
  links `docs/message-systems.md`. Nothing under `docs/plans/2026-12-03-readme-landing-page/`
  changes: the three lines are no rows of that plan's map (spec, 8).
  - In "Other ways to use it", the item "With a probe of your own" gains a second sentence: a
    system that consumes messages has a core and two examples to start from.
  - In "Requirements and limits", a paragraph of one sentence follows the paragraph that ends
    "which `docs/probe-contract.md` describes": the page shows a custom probe for a system that
    consumes messages. That paragraph has three sentences already, so it takes no fourth.
  - In "Documentation", a row follows the row of `docs/probe-contract.md`: to learn how to probe a
    system that consumes messages, with two examples, read the page.

- [ ] **Step 2: The contract, one line.** At the end of section 2 of `docs/probe-contract.md`,
  one sentence: a probe for a system that consumes messages need not be written from this page,
  because `docs/message-systems.md` has a core that keeps the contract.

- [ ] **Step 3: `docs/testing.md`.** In section 4, `rollproof-examples.yml` joins the workflows
  that start by hand only, with what it runs and that it fails on a commit without the examples.
  A new section at the page's end, `## 8. The examples`, says how the examples are tested: their
  unit tests run under the floor as a third module; the six cluster runs, their tag and their
  command; that a run with no `result.json` or no closing note fails; where the record is. No
  section that exists gets another number.

- [ ] **Step 4: The tool's design.** In section 13, the layout gains one line for `examples/`
  with its four folders, and the paragraph "After graduation" gains one sentence on
  `rollproof-examples.yml`. At the end of section 12, one paragraph headed "**The examples.**"
  says what section 8 of `docs/testing.md` says, with `DATE` and the spec's path. Section 6
  does not change.

- [ ] **Step 5: Dependabot.** `.github/dependabot.yml` gains an entry for `gomod` in `/examples`,
  as the entry for `/proofs` is written.

- [ ] **Step 6: Read each line back, and commit.**
  ```
  grep -n "message-systems.md" README.md docs/probe-contract.md docs/testing.md
  grep -n "rollproof-examples.yml" docs/testing.md docs/specs/2026-11-13-rollproof-design.md
  grep -n "examples" .github/dependabot.yml
  git diff --stat
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Point to the page for message systems from the README, the contract, the testing page and the design' > WORK/msg-pointers
  git add README.md docs/probe-contract.md docs/testing.md docs/specs/2026-11-13-rollproof-design.md .github/dependabot.yml
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-pointers
  ```
  The first `grep` shows three lines of the README and one of the contract. `git diff --stat`
  names those five files and no other.

### Task 13: The verification and its record

**Files:**
- Modify: `PLAN/record.md`
- Modify: `docs/message-systems.md` (the three times)
- Modify, only by decision 11: the four configurations

**Interfaces:**
- Consumes: everything before it.
- Produces: `PLAN/record.md, whole but for "The hosted run"`
  What each check showed, with its command, its result and its date; the
  list of what is not verified, by name; and each agent of the work with
  its model and its effort, read from the run's record.

- [ ] **Step 1: Twenty runs.** Each of the four configurations five times in a row, under the
  newer Helm major:
  ```
  env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 -count=5 ./e2e/ -run '^TestExample/^helm-4$' -v -timeout 150m
  ```
  Keep the output as `WORK/twenty`. Then:
  ```
  grep -c -E "^ +--- PASS: TestExample[A-Za-z0-9]+/helm-4 " WORK/twenty
  grep -c -E "^ +--- FAIL" WORK/twenty
  ```
  The first prints 20 and the second 0. With any other number, find the cause in the results
  folder that the test logs, mend it, and make all twenty again: five in a row is not four and
  one.

- [ ] **Step 2: Open point 2, and the last form of the values.** From `WORK/twenty`, take the
  `slowest_in_time_ms` of the ten runs that pass. `S` is the largest of example 2's five. Apply
  decision 11. When it changes a value, change all four configurations alike and the page's
  section 5, commit, and make Step 1 again. Write under "Open point 2": the ten numbers; `S`; the
  bound from the library's source, 1.1 s for a lease that was given up (a retry period of 0.5 s
  times 2.2); the deadline and the three limits as they now stand; `DATE`. Write under "The
  cluster runs", beside the count, the spec's own caution: the count shows little, and the margin
  below half the deadline in every run that passed is the stronger evidence.

- [ ] **Step 3: The page's commands, in bash and in fish.** Take every line of the three blocks
  of the page's section 6, with `nerdctl` in the place of `docker`, and
  `env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0` before each `rollproof run`. Run the
  first two blocks from the root of a clean clone, once with `bash -c '<line>'` for each line and
  once with `fish -c '<line>'`. Run the third block in a new empty repository outside this one, in
  both shells, as far as its sixth line, which fails until the import path is changed; change it
  by hand, and run the rest. Each line must do the same in both shells. Measure the two
  `rollproof run` commands of the examples and the whole third block, and put the three times in
  the place of `TIME-1` to `TIME-3` on the page, each with "run", `DATE` and the machine, as
  `docs/first-run.md` words its times. Write the lines, the shells and the results under "The
  page's commands".

- [ ] **Step 4: The cold reader.** Make a new repository outside this one, `WORK/team`, with
  `git init`. Put into it `chart/`, a copy of `examples/system/chart`, and two files:
  `system-values.yaml` with `queue: billing.in`, `resultQueue: billing.out` and
  `idFrom: field:invoice`, and `system-values-fault.yaml` with those three lines and
  `fault: ack-on-receipt`. Commit them there. Start one agent on a Sonnet model at high effort
  that has seen neither the spec nor this plan, with this brief and nothing else:

  > You are an engineer on a team. Your team's system consumes messages from RabbitMQ. It takes
  > JSON messages from the queue `billing.in`, and for each it publishes the same JSON to the
  > queue `billing.out`. A message's id is the string field `invoice` of that JSON. The system's
  > chart is the folder `chart/` of this repository, its values for a test are in
  > `system-values.yaml`, and its image is `rollproof-example-system:dev` in the container
  > engine. You want rollproof's first verdict on a rolling update of this system. Read
  > `<clone>/docs/message-systems.md` and copy the example `amqp-workers` into this repository as
  > it says. Beyond the steps of that copy, change only the two parts in the probe's `main.go`,
  > its test, and `rollproof.yaml`. Read nothing under `<clone>/docs/specs` or
  > `<clone>/docs/plans`, and change nothing in `<clone>`. The tool is `<clone>/bin/rollproof`;
  > `helm` is in `<work>/helm-only`; the engine is nerdctl, so put
  > `env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0` before each run. Reach a run whose
  > verdict is pass. Then make a second run with `system-values-fault.yaml` in the place of
  > `system-values.yaml`: with it the system loses messages when a pod stops, and the run must
  > fail. Report each command that you ran, each file that you changed, each place where the page
  > left you to guess, and each run's results folder.

  Then check its work yourself, and do not take its report for it:
  ```
  diff -r <clone>/examples/internal/msgprobe WORK/team/rollout-test/internal/msgprobe
  git -C WORK/team status --short
  jq -r .verdict <first results folder>/result.json
  jq -c "[.verdict, (.windows[] | [.name, .result, .failed_by_class])]" <second results folder>/result.json
  tail -n 1 <second results folder>/evidence/probe.log
  ```
  The `diff` prints nothing. The files that differ from the example's are `probe/main.go`, its
  test, `rollproof.yaml`, and the module's two files. The first verdict is `pass`. The second is
  `fail`, with `late` in the deploy's window and `never_handled` above 0, which shows that the
  probe does not pass by reading its own messages. When the agent did not get there, or changed
  another file, the page is what is mended, in a commit of its own, and a new agent starts from
  the same brief. Write under "The cold reader": the brief's place in this file, each attempt, the
  agent's model and effort as the run's record gives them, what the page left to guess, and the
  five results above.

- [ ] **Step 5: Finish the record.** Under "Not verified", name each of these with its reason:
  the four that the page names (a broker as a managed service, arm64, Podman, the three planned
  examples); the hosted runner's numbers of open points 2 and 3, until Task 14; the three things
  that the review wrote from memory (spec, 14), each with what this work showed of it or that it
  showed nothing; each `broker: not measured` line; each check of this plan that died or was
  skipped. Under "The agents", list every agent that worked on the plan, with its task, its
  model and its effort, each read from the run's record; an effort that the record does not give
  is written as "not recorded", and never guessed.

- [ ] **Step 6: Commit.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Record the verification of the message-system examples, and put the measured times on the page' > WORK/msg-record
  git add PLAN/record.md docs/message-systems.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-record
  ```

### Task 14: The hosted run, the acceptance and pull request 2

**Files:**
- Modify: `PLAN/record.md` ("The hosted run", "Open point 2", "Open point 3", "The agents")
- Modify: `docs/specs/2026-12-06-message-system-examples-design.md` (its status)

**Interfaces:**
- Consumes: the record (Task 13); the workflow on the default branch (Task 1).
- Produces: `pull request 2`
  The core, the sample system, the two examples, the tests, the page, the
  pointers and the record, from the branch message-system-examples-2, for
  the maintainer to merge.

- [ ] **Step 1: Bring the default branch in.** Run `git fetch origin`. When
  `git merge-base --is-ancestor origin/main HEAD` exits with 1, run `git merge origin/main`, and
  then `go tool floor check`. A conflict is resolved by hand and reported.

- [ ] **Step 2: The push and the hosted run, at the maintainer's word.** Show the maintainer the
  record's "Not verified" and the branch's commits, and wait for the word for both.
  ```
  git push -u origin message-system-examples-2
  gh workflow run rollproof-examples.yml --ref message-system-examples-2
  gh run list --workflow rollproof-examples.yml --limit 1 --json databaseId,headSha,status
  gh run watch <id> --exit-status
  gh run view <id> --log > WORK/hosted-log
  ```
  The run's conclusion is `success`, and its commit is the branch's tip. From `WORK/hosted-log`
  take the six lines of a passed run, each run's closing note and each `broker:` line. Write
  under "The hosted run": the run's number, its commit, `DATE`, the runner's image and its
  version from the log's first lines, the conclusion and the count. Add the hosted runner's
  numbers to "Open point 2" and "Open point 3", and take them out of "Not verified". One run is
  one run: when it fails, read its artifact, mend the cause, and ask for the word again before a
  second.

- [ ] **Step 3: Decision 11 once more.** With the hosted runner's `S` in hand, apply the rule.
  A changed value means Task 13's Steps 1 and 2 again, and a second word for a second hosted run.

- [ ] **Step 4: The spec's status.** Add one sentence to the status: the first slice is built,
  with `DATE`, and its record is `docs/plans/2026-12-09-message-system-examples/record.md`.

- [ ] **Step 5: The final acceptance.** Start one agent on a Fable model at high effort. It is
  the only agent on a Fable model in this plan. Its brief:

  > Read `docs/specs/2026-12-06-message-system-examples-design.md`, the `README.md` and the
  > `record.md` of `docs/plans/2026-12-09-message-system-examples/`, and the changes of
  > `git diff main...HEAD`. For each of the four criteria of the spec's section 1 and each of the
  > four items of its section 9, "Before the examples count as done", say whether the record
  > shows it, and name the line of the record or the file that shows it. Name every claim of
  > `docs/message-systems.md` that no run or source in the record stands behind. Say whether the
  > list "Not verified" is complete. Then give one verdict: accept, or send back with the
  > findings that must be mended first. Run nothing that starts a cluster.

  A send-back is mended, and the same agent reads the mended parts again. Write its verdict, its
  findings, its model and its effort, as the run's record gives them, into the record.

- [ ] **Step 6: Commit, and pull request 2 at the maintainer's word.**
  ```
  go tool floor fix
  go tool floor check
  printf '%s\n' 'Record the hosted run and the final acceptance of the message-system examples' > WORK/msg-acceptance
  git add PLAN/record.md docs/specs/2026-12-06-message-system-examples-design.md
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-acceptance
  git push
  gh pr create --base main --head message-system-examples-2 --title "Add a core and two examples of probes for systems that consume messages" --body-file WORK/pr2-body
  ```
  `WORK/pr2-body` says in plain sentences what the pull request carries, where the record is,
  what is not verified, and that the tool does not change. It carries no mark of an AI. The
  maintainer merges.
