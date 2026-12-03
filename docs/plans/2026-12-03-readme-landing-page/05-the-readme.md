# Task 11: the README, and the follow-up in the tool's design

Read the spec, sections 4, 5, 7 and 11; `README.md` at `BASE`; `docs/github-actions.md`,
sections 3 and 9; and the tool's design, section 14, point 34, before this task. It rests on Tasks
9 and 10. It builds the README from the map, and decides nothing that the map decides.

### Task 11: the README as a landing page, and its follow-up

**Files:**
- Modify: `README.md`, `PLAN/new-sentences.jsonl`, `docs/specs/2026-11-13-rollproof-design.md`
- Modify, only `now` or `short` of a row whose pointer must change, and `instead` of the two rows
  on the workflow: `PLAN/move-map.jsonl`
- Create, outside the repository: `WORK/words`, `WORK/msg-task11`, `WORK/msg-task11b`

**Interfaces:**
- Consumes: the map, whole; the pages of Tasks 9 and 10; `WORK/run`; the job's block.
- Produces: `README.md`
  The landing page, for an engineer who deploys to Kubernetes and scans
  before reading: the top, eleven sections in task order, and a job to
  copy whose run is dated.
- Produces: `docs/specs/2026-11-13-rollproof-design.md`
  The tool's design, whose point 34 ends with the ruling that "Use it in
  CI" leads with the action at the first release.

- [ ] **Step 1: Read the run and the map.** `WORK/run` gives `RUN` on line 1, the run's date on
  line 2 and `COMMIT` on line 3. Unless line 5 ends `success` and line 6 holds `exit 0`, stop and
  report. `bun PLAN/checks/check.ts map` must end `Result: PASS` first. The README holds each row
  whose `outcome` is `stays`, `short` or `copied`, in its `short`, else `now`, else `text`. Its
  section is the heading that the row's `in` names. Within a part, units keep the order of `n`.

- [ ] **Step 2: Write the top of the page.** Replace the whole of `README.md` with:
  ```markdown
  # rollproof

  It tests, in a CI job or on a laptop, whether deploying a new version of a Kubernetes workload, and rolling it back, causes downtime. It is one command-line tool, with a thin GitHub Action around it that does little more than start the tool. It is for any team that deploys to Kubernetes.

  > **Pre-release.** Nothing is released. The tool builds from its source and runs today. The action cannot yet be used from another repository.
  >
  > For CI today, read [Use it in CI](#use-it-in-ci).

  **Contents**

  - [Try it on your machine](#try-it-on-your-machine)
  - [Use it in CI](#use-it-in-ci)
  - [Configure it for your service](#configure-it-for-your-service)
  - [Other ways to use it](#other-ways-to-use-it)
  - [How a run works](#how-a-run-works)
  - [Verdicts and exit codes](#verdicts-and-exit-codes)
  - [Requirements and limits](#requirements-and-limits)
  - [What a pass shows](#what-a-pass-shows)
  - [Security](#security)
  - [Documentation](#documentation)
  - [Status](#status)
  ```
  The list ends at line 21. The note is two paragraphs, as a paragraph has three sentences at most.
  If the rows of the old line 3 differ from the first paragraph, stop.

- [ ] **Step 3: Write "Try it on your machine".** From "First run", and the prerequisites from
  "What you need, and what it cannot test yet": the four prerequisites and a clone; the six
  commands, byte for byte; the line for nerdctl; the table of windows, with its note on three
  columns; how long the run took. A sentence from "First run" has 20 words at most.

- [ ] **Step 4: Write "Use it in CI", parts 1 to 3.** First: "To use it in CI, add a
  `rollproof.yaml` and the job below to your repository." Then this comment:
  ```markdown
  <!-- At the first release, this job and the job under "From the first release" change places. See the tool's design, section 14, point 34, and docs/plans/2026-12-03-readme-landing-page/README.md, "What this plan does, and what it leaves". -->
  ```
  Then the job's block in a `yaml` fence, with `COMMIT` in the place of `<commit>`. Read the
  `uses:` lines of `git show COMMIT:.github/workflows/rollproof-go-install.yml`; change a pin
  only where that file has another. Under the job, write the notes of the spec's section 5,
  "Today's job", in sentences of 25 words at most. Then these, with `RUN`, and the run's date,
  not today's, as `DATE`:

  ```markdown
  On DATE, the workflow `rollproof-go-install.yml` ran four steps of this job on GitHub's hosted runner (`docs/github-actions.md`, section 9; run RUN):

  - the set-up of Go
  - the install
  - the start of the tool
  - the upload

  The run used the project's own fixture. The step that builds the image and the `rollproof.yaml` are your own, and no run has tried them. [Configure it for your service](#configure-it-for-your-service) says how to write that file.
  ```
  These are fixed: if `style` names one, report it; do not reword it.

- [ ] **Step 5: Write "Use it in CI", parts 4 to 7.** The four rules of the spec's section 5, as
  a list, and the sentence for another CI system, in their rows' words. Then: "For what the
  runner must hold, read [Requirements and limits](#requirements-and-limits)." Then the heading
  `### From the first release`, and: "The job below cannot be used yet. From the first release, a
  caller's job reads like this, and each `COMMIT` stays a placeholder." Then the yaml block of
  `docs/github-actions.md`, section 3, byte for byte; its `COMMIT` is that page's own.

- [ ] **Step 6: Write "Configure it for your service" and "Other ways to use it".** The first
  holds the `rollproof.yaml` of "The case the design is shaped for", what to change in it, and
  the command that runs it on a laptop; its names agree with the job's. The second holds the
  seven recipes of "Ways to adopt it", one item each.

- [ ] **Step 7: Write "How a run works" and "Verdicts and exit codes".** The first: the diagram
  of "How one run works"; the five terms of "Five words", as a table headed `| Term | Meaning |`;
  the two sentences from "Why it exists". The second, from "The three verdicts": the table of
  verdict, exit code and meaning; the four conditions; the sentence on the failure budget, its
  citation beside it; links to `docs/how-it-works.md`, sections 5 and 7.

- [ ] **Step 8: Write "Requirements and limits", "What a pass shows" and "Security".** The first,
  from "What you need, and what it cannot test yet": the needs in short, both drivers named, and
  the four limits whole. The second: three sentences of "What a pass shows, and what it does
  not", and its five main limits, one line each. The third: the three rules of "Before you run
  it", among them the two that `docs/registries.md`, line 3, counts (`WORK/two-rules`).

- [ ] **Step 9: Write "Documentation".** From "Where to read next" and "Project records": the
  table "To learn | Read"; the order of authority; the note on the marks, the `short` of the old
  line 332; the sentences on the commit map. Add these rows, the first two before the first row
  for `docs/how-it-works.md` and the third before "Everything else":
  ```markdown
  | What any run needs, the commands, the whole report, and the times and the machines | [`docs/first-run.md`](docs/first-run.md) |
  | How to write `rollproof.yaml` for a service of your own | [`docs/configuration.md`](docs/configuration.md) |
  | Why the tool exists, the prior art and the check of the name | [`docs/background.md`](docs/background.md) |
  ```
  The order of authority is a paragraph of its own: "Where the README and a page differ, the page
  wins; where a page and the design differ, the design wins."

- [ ] **Step 10: Write "Status".** That nothing is released; the plain sentence on what has run,
  with the citations of `docs/proofs/p24-hosted-runner.md`, `docs/proofs/p32-step6-workflows.md`
  and `docs/proofs/p34-graduation-runs.md` beside it; the list "What works now"; the sentence on
  Podman; the working name; the licence.

- [ ] **Step 11: Write the closing lines.** Each section but "Documentation" ends with one line:
  ```markdown
  More: [`docs/first-run.md`](docs/first-run.md). Sources: [design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does).
  ```
  "More:" links each `page` of the section's rows but `README.md`, in the order of first `n`.
  "Sources:" links each section of the design cited at `BASE` by a unit whose `cite` is
  `closing`, with the old anchor; with none, the line ends after "More:". The top of the page has
  no closing line: the closing line of "How a run works" carries the sources of its units. A
  section whose rows name no page is a finding: report it.

- [ ] **Step 12: Amend the tool's design.** After the item of point 34 that begins "The series'
  runner, a ruling for the release design." and before "## 15. Not in the first release", add:
  ```markdown
      - **The README at the first release, a ruling for the release design.** "Use it in CI"
        then leads with the action, once a dated run of the action from another repository, at
        the release's pin and with no `image` input, gives `pass`.
        `docs/specs/2026-12-03-readme-landing-page-design.md`, section 11, lists what else
        changes then.
  ```
  If the second line of dates lacks `DATE`, add it last ("…, 2026-12-01 and DATE."), within 100
  columns. `git diff docs/specs/2026-11-13-rollproof-design.md` shows nothing else.

- [ ] **Step 13: Record the new sentences.** For each sentence and code block of this task that
  neither file of the map holds, add a line to `PLAN/new-sentences.jsonl`:
  `{"file":"README.md","text":"<words>","kind":"<kind>","source":"<source>"}`.

  | Sentences | `kind` | `source` |
  | --- | --- | --- |
  | Step 4's first sentence, the job's block, its notes | `job` | `.github/workflows/rollproof-go-install.yml at COMMIT` |
  | The dated sentences | `job` | `docs/github-actions.md, section 9` |
  | Step 5's label and block | `job` | `docs/github-actions.md, section 3` |
  | Step 9's rows | `row` | the page's path |
  | The order of authority | `authority` | `the spec, section 7` |
  | The comment; the two pointers; "Contents" and its items; "For CI today, read …"; each closing line; the two lines that head the table of terms | `connects` | `""` |
  | The first three sentences of the status note | `restates` | the `n` of the unit that each says again |
  | Step 12's, `file` the design | `amends` | `the spec, section 11` |

  A claim that no row holds is not written: report it. When a pointer must change, change the
  row's `now` or `short` alone, and run `map` again. In the two rows that Task 8 retired as
  `false`, write the first of the dated sentences, as it stands in the README, into `instead`.

- [ ] **Step 14: Run the checks.** Run `bun PLAN/checks/check.ts <check>` for `map`, `cover`,
  `placed`, `fresh`, `pages`, `top`, `links`, `sections` and `style`, in that order, then
  `bun PLAN/checks/check.ts job README.md --at COMMIT`. Each must end `Result: PASS`, exit 0. On
  `FAIL`, correct the page, or the row when the row is wrong, and run it again. Report a
  `NOT VERIFIED`, or no `Result:` line, by name. If `job` names a difference that only a change
  to the workflow can remove, stop: the workflow changes first, in a pull request of its own, and
  is run again on the default branch (spec, 5).

- [ ] **Step 15: Read the uses of "first release", and count.** Each `Listed:` line of `style`
  is one of the two phrases of the style rules; the statement that nothing is released, in the
  status note or "Status"; Step 4's comment; or a unit kept whole. Report any other. Then run
  `wc -w README.md > WORK/words`. About 1,800 is a guide, not a limit.

- [ ] **Step 16: Commit the README and the map.** Run `go tool floor fix`, then
  `go tool floor check`, which must end `Result: PASS`. If `fix` changes another path, stop.
  ```
  printf '%s\n' 'Rewrite the README as a landing page, built from the move map' > WORK/msg-task11
  git add README.md docs/plans/2026-12-03-readme-landing-page/move-map.jsonl docs/plans/2026-12-03-readme-landing-page/new-sentences.jsonl
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task11
  ```
  The cached list holds those three paths alone.

- [ ] **Step 17: Commit the design's follow-up.** Run the floor again, as in Step 16.
  ```
  printf '%s\n' "Record in the tool's design how the README changes at the first release" > WORK/msg-task11b
  git add docs/specs/2026-11-13-rollproof-design.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task11b
  ```
  The cached list holds that path alone; `git log -2 --format=%s` prints both sentences.

**Done when:** each check of Step 14 ends `Result: PASS` or is reported by name, each `Listed:`
line is read, and both commits are made.
