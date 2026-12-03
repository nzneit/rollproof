# Tasks 12 and 13: every check and its record; the acceptance and pull request 2

Read the plan's `README.md`, the spec's sections 1, 6, 8 and 9, and `PLAN/record.md` first.
Task 12 rests on Task 11's commits on `readme-landing-page-2`, none of them pushed. Task 13 rests
on Task 12.

### Task 12: every check and its record

**Files:**
- Modify: `docs/plans/2026-12-03-readme-landing-page/record.md`
- Modify: `docs/specs/2026-12-03-readme-landing-page-design.md` (its status)

**Interfaces:**
- Consumes: Task 11's branch, with the map, the record and the ten checks; `WORK/run`;
  `WORK/two-rules`.
- Produces: `docs/plans/2026-12-03-readme-landing-page/record.md`
  Every check of the spec's section 8, in its order, but the look.
- Produces: `docs/specs/2026-12-03-readme-landing-page-design.md`
  Its status names the plan that built it.

**The record.** Under `## The checks`, one `###` section for each check of the spec's section 8,
in its order, headed by its words in bold; "The page renders" is "The page as rendered". Each
gives what was checked, the command, the `Counted:`, `Skipped:` and `Result:` lines as printed,
and DATE. A check that is not verified is written "not verified", with the reason.

**A fail** stops the task. Report it. The file is corrected by the rules of the task that wrote
it, and this task starts again at Step 1; a reading runs again only for what changed.

- [ ] **Step 1: The README at `BASE`.**
  ```
  mkdir -p WORK/base
  git archive --output=WORK/base.tar cfd7e76 README.md
  tar -xf WORK/base.tar -C WORK/base
  ```
  **Check:** `head -n 1 WORK/base/README.md` prints `# rollproof`.

- [ ] **Step 2: The ten checks and the floor, from a clean tree.** `git status --porcelain`
  prints nothing. For each `<check>` of `map`, `cover`, `placed`, `fresh`, `pages`, `top`,
  `links`, `sections` and `style`, run alone:
  ```
  bun PLAN/checks/check.ts <check> > WORK/check-<check> && echo 'exit code 0'
  ```
  Then, with `COMMIT` from `WORK/run`:
  ```
  bun PLAN/checks/check.ts job README.md --at COMMIT > WORK/check-job && echo 'exit code 0'
  go tool floor check > WORK/check-floor && echo 'exit code 0'
  ```
  **Check:** each prints `exit code 0`, and its file's `Result:` line reads `Result: PASS`.

- [ ] **Step 3: `COMMIT` is on the default branch.**
  ```
  git fetch origin
  git merge-base --is-ancestor COMMIT origin/main
  git merge-base COMMIT origin/main
  ```
  **Check:** the second prints nothing and exits 0; the third prints `COMMIT`'s full hash. Record
  both under "The CI job ran".

- [ ] **Step 4: The second reading, for meaning.**
  ```
  jq -c 'select(.outcome == "short" or .outcome == "there" or ((.changed // []) | tostring | test("pointer|reference|form")))' PLAN/move-map.jsonl > WORK/reading-rows
  jq -c 'select(.kind == "restates")' PLAN/new-sentences.jsonl >> WORK/reading-rows
  ```
  Start a new agent on an Opus model at high effort, which neither wrote the map nor made the
  first reading. Its brief, exact, with `WORK/reading-rows` at its end:
  ```
  Each line is a unit of the old README, as JSON. Read its "text" beside its words now, in
  README.md and under "heading" on "page": its "short", "quote" or "now". A line whose "kind" is
  "restates" is a sentence of the new README: read it beside the unit whose "n" is its "source",
  in docs/plans/2026-12-03-readme-landing-page/move-map.jsonl. Change no file. For each, write
  its "n" or its "text", then "same" or each claim, qualifier, date or mark lost or added.
  ```
  **Check:** `WORK/second-reading` has one line for each row. The maintainer rules on each row
  not `same`. The record gives the model and effort from the run's record, and each ruling.

- [ ] **Step 5: The sample of the citations that moved.**
  ```
  jq -c 'select(.outcome == "moves" and (.text | test("rollproof-design.md|design, section"))) | .n' PLAN/move-map.jsonl > WORK/cited-moves
  awk -v k=5 'NR % k == 1' WORK/cited-moves
  ```
  Under 20, run it with `k` at 4, then 3, then 2, and keep the first that gives 20. If none does,
  take every row. The record gives `k` and each `n`.

- [ ] **Step 6: The sentences about the README elsewhere.**
  ```
  git grep -n README -- . ':(exclude)docs/plans' ':(exclude)docs/proofs' ':(exclude)docs/specs'
  ```
  Write one line for each line printed and each of the nine items of the spec's section 6 under
  that title: where, what it says, and `true` or what is now false. The line for "the two rules"
  names the units of `WORK/two-rules` in "Security".

- [ ] **Step 7: The reviewer.** Start a new agent on an Opus model at high effort, which wrote
  none of the README, the pages or the map. Its brief, exact, with Step 5's `n` and the `Listed:`
  lines of `WORK/check-style` at its end:
  ```
  Change no file. Read README.md and the pages under docs/ that changed since cfd7e76. One line
  for each finding. (1) For each n, open the section of docs/specs/2026-11-13-rollproof-design.md
  that the unit's citation names where it now stands, as
  docs/plans/2026-12-03-readme-landing-page/move-map.jsonl gives it. Write n, then "supports" or
  what it does not.
  (2) Name each list of three or more items not set as a list.
  (3) Name each new or shortened sentence whose instruction is not alone with its condition first.
  (4) Name each code block that is not what a reader runs or writes, the diagram or the report.
  (5) For each Listed: line, write "right", or how it breaks the two phrases on the first release.
  (6) List each command that a reader types in a shell that the file lacks at cfd7e76.
  ```
  **Check:** `WORK/review` holds its answer. A finding in (1) to (5) is a fail.

- [ ] **Step 8: Bash and fish, and the six commands.** Write each command of (6) into
  `WORK/cmd-<k>`; run `bash WORK/cmd-<k>` and `fish WORK/cmd-<k>`. **Check:** the same exit code
  and lines, times aside. With no command, the record says "none". Then:
  ```
  jq -c 'select(.kind == "code" and .outcome == "copied") | .n' PLAN/move-map.jsonl
  ```
  **Check:** it prints the `n` of each code block that is copied, the six commands among them.
  The record names that row and says that `placed` compared the block with the block at `BASE`.

- [ ] **Step 9: The cold reader.** Three runs on `README.md` and three on `WORK/base/README.md`,
  each by a new agent on a Sonnet model at medium effort that has seen nothing of this work.
  Stage 1's text is `sed -n '1,<L>p' README.md`, with `<L>` the contents' last line, or
  `sed -n '1,9p' WORK/base/README.md`. Its brief, exact:
  ```
  You deploy to Kubernetes and know Helm and GitHub Actions. Use only this message. For each task,
  name the one section of the README below that you would open, as "1: <heading>".

  1. You want to run this tool in your CI today. What do you add to your repository?
  2. Can your repository use the GitHub Action today? If not, what do you use?
  3. A run ended with exit code 2. What does that mean?
  4. Your CI job runs inside a container. Can it run this tool?

  <the text of stage 1>
  ```
  Stage 2: one message to the same agent for each task, with the section to the next heading of
  its level or higher:
  ```
  Here is the section you named for task <k>. Answer task <k> from it alone, in three sentences
  at most. Task <k>: <the task's words>

  <the section's text>
  ```
  The key:

  | Task | Section of the new README | Section of the old README | A right answer says |
  | --- | --- | --- | --- |
  | 1 | Use it in CI | Ways to adopt it | A `rollproof.yaml` and a job; the job installs the tool with `go install` and starts it with `rollproof run` |
  | 2 | Use it in CI | On GitHub Actions | No, not before the first release; a job that installs the tool from its source |
  | 3 | Verdicts and exit codes | The three verdicts | Not verified: the run could not judge; it fails the job, as a fail does |
  | 4 | Requirements and limits, or Use it in CI | What you need, and what it cannot test yet | No |

  Link text names the section that it leads to. A task is right when the section is the key's
  and the answer says every part of its cell. A run whose agent used a tool is replaced.

  **Check:** the new README has all four right in all three runs. If the old one does too, the
  check is not verified. The record gives, for each run, the model and effort from the run's
  record, the section named for each task, and whether each answer was right.

- [ ] **Step 10: The stop.** The record ends with `## Not verified`: "none", with no stop, or
  each name and reason. Ask: "These checks are not verified: <names>. Do you accept each by name,
  or shall the work go on?" Write "accepted on DATE", or the work that followed.

- [ ] **Step 11: The spec's status.** In the status paragraph of
  `docs/specs/2026-12-03-readme-landing-page-design.md`, the last three sentences, from "This
  written form waits" to the plan's folder, become: "The maintainer approved this written form on
  2026-12-03. The plan `docs/plans/2026-12-03-readme-landing-page/` built it, on DATE." **Check:**
  the spec's diff is in that paragraph alone.

- [ ] **Step 12: Commit.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`; record that run under "The quality floor holds".
  ```
  printf '%s\n' 'Record every check of the landing page, and mark its spec as built' > WORK/msg-task12
  git add PLAN/record.md docs/specs/2026-12-03-readme-landing-page-design.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task12
  ```
  **Check:** the third command lists those two paths alone.

**Done when:** each section but "The page as rendered" holds its result; each check is `PASS` or
accepted by its name; the commit is made.

### Task 13: the acceptance and pull request 2

**Files:**
- Modify: `docs/plans/2026-12-03-readme-landing-page/record.md`

**Interfaces:**
- Consumes: Task 12's commit.
- Produces: `docs/plans/2026-12-03-readme-landing-page/record.md`
  The whole record, with the acceptance and the look.
- Produces: `WORK/pr2-body`
  The body of pull request 2.

- [ ] **Step 1: The final acceptance.** Run `git fetch origin` and `git status --porcelain`, each
  alone; the second prints nothing. Start one new agent on a Fable model at high effort, the
  only one in this plan. Its brief, exact:
  ```
  Give the final acceptance of the branch readme-landing-page-2. Read the spec,
  docs/specs/2026-12-03-readme-landing-page-design.md; the plan,
  docs/plans/2026-12-03-readme-landing-page/README.md; the record,
  docs/plans/2026-12-03-readme-landing-page/record.md; and the output of
  "git diff origin/main...readme-landing-page-2". Change no file. Your first line is "accept" or
  "refuse". For a refusal, name each requirement of the spec that the branch does not meet, with
  the file and the line.
  ```
  **Check:** `WORK/acceptance-1` holds its answer; `git status --porcelain` prints nothing.

- [ ] **Step 2: After a refusal.** Correct each line by the rules of the task that wrote the file.
  Run again each check that reads that file, and record it with DATE. Commit as in Task 12's Step
  12, with `WORK/msg-fix-<k>`. Ask a new agent, with the same brief, into `WORK/acceptance-<k>`.

- [ ] **Step 3: Record the acceptance.** Under `## The final acceptance`, give each agent's model
  and effort as the run's record has them, its answer, and DATE. Then the floor, as in Task 12's
  Step 12.
  ```
  printf '%s\n' 'Record the final acceptance of the landing page' > WORK/msg-task13
  git add PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task13
  ```
  **Check:** the third command lists the record alone.

- [ ] **Step 4: Stop 1, the push and pull request 2.** Write `WORK/pr2-body`: what the pull
  request carries; the run that the README cites (`RUN`, its date, `COMMIT`); each check accepted
  as not verified; what is not run (spec, 5). No attribution line.
  ```
  git log --format=%B origin/main..readme-landing-page-2
  ```
  **Check:** no line of it, or of the body, holds `Co-Authored-By`, `Generated with` or a link
  to a session. Show the body and ask: "May I push and open pull request 2 with this body?"
  **State while it waits:** nothing is pushed. After the word:
  ```
  git push -u origin readme-landing-page-2
  gh pr create --repo nzneit/rollproof --base main --head readme-landing-page-2 --title "Make the README a landing page and move its detail to pages under docs" --body-file WORK/pr2-body
  gh pr checks readme-landing-page-2 --repo nzneit/rollproof --watch && echo 'exit code 0'
  ```
  **Check:** the last prints `exit code 0`, and its lines `floor` and `unit` read `pass`. A
  failure is a finding: report it, and push a fix only on the maintainer's word.

- [ ] **Step 5: Stop 2, the maintainer's look.** Ask: "Open the README on the branch and on
  `main` on GitHub. Give the window's size. For each, on which screen do 'Use it in CI' ('Ways
  to adopt it' on `main`) and its job begin, from the top of the repository's page and from the
  top of the README? May I commit and push them?" The old README has no job: write "none". Write
  them under "The page as rendered", with DATE. That look is the acceptance. Then the floor, as
  in Task 12's Step 12.
  ```
  printf '%s\n' 'Record where the CI section begins on the rendered page' > WORK/msg-task13b
  git add PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task13b
  git push origin readme-landing-page-2
  ```
  **Check:** the third command lists the record alone; `gh pr checks` passes again, as in Step 4.

**Stop 3: the merge is the maintainer's.** To undo the work, pull request 2 is reverted first:
without pull request 1, the README would claim a run of a workflow that is gone (spec, 9).

**Done when:** pull request 2 is open, the record is whole, and the three stops are passed.
