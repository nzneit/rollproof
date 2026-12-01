# Tasks 24 to 25: the pull-request workflows, the documents, the design, the stop

Read gofloor's spec, sections 4.2, 4.4, 10 and 13.1 to 13.3; gofloor's README, "CI";
`docs/specs/2026-11-13-rollproof-design.md`, the header and three of its amendment paragraphs,
section 13 and the build order; `docs/testing.md`; `README.md`; `.github/workflows/floor.yml`;
`.github/workflows/rollproof-unit.yml`; the README's "For rollproof's design and pages" list; and
`docs/plans/2026-11-29-gofloor-adoption/record.md`, before this file.

Task 24 rests on Task 23. Task 25 rests on Task 24 and waits twice for the maintainer.

### Task 24: the pull-request workflow loses the steps the floor covers

**Files:**
- Modify: `.github/workflows/rollproof-unit.yml`
- Leave: `.github/workflows/floor.yml`, byte for byte

**Interfaces:**
- Consumes: Task 23's green tree and the `floor.yml` that Task 2 committed.
- Produces: the two pull-request workflows whose first hosted runs Task 25 watches.

- [ ] **Step 1: Read the mapping.** Read the table "What the floor replaces" in the plan's
  `README.md`. The two vet steps are replaced by `build`'s tag sets `none`, `cluster`, `e2e` and
  `mirror`; "Unit tests" is replaced by `test`'s first run, with the race detector and the
  shuffled order, and its second run where files differ; the floor also runs `tidy`,
  `compromised`, `lint`, `vulnerabilities` and `crap`, which the unit workflow never ran.
  `floor.yml` stays as `init` wrote it; only `rollproof-unit.yml` changes.

  **Check:** name each of the three old steps and the floor check that replaces it.

- [ ] **Step 2: Remove the three steps.** Delete "Vet" (`go vet ./...`), "Vet the code under each
  build tag" (the three tagged vets) and "Unit tests" (`go test ./...`) from
  `.github/workflows/rollproof-unit.yml`. Keep the file's name, its `name`, its job `unit`, its
  runner, its checkout and setup-go, `go-version: "1.27"` and `cache-dependency-path: go.sum`, and
  the four build steps with their checks.

  **Check:** `grep -n 'go vet\|go test' .github/workflows/rollproof-unit.yml` prints nothing; the
  four build steps are still there — `Build`, `The binary is statically linked`, `Build for arm64`
  and `The arm64 binary is statically linked` — the two statically-linked steps still running
  `file` on their binary and `grep -q` for `statically linked`, and the arm64 one also for
  `ARM aarch64`; `git diff --stat` names only that file. gofloor's spec, 13.2, step 5, says
  "Replace the steps of rollproof's pull-request workflow": the steps the floor covers are
  replaced, and the four build steps stay, because the floor analyses linux/amd64 alone (gofloor's
  README, "What is not in this version") and none of its checks builds the binary for arm64 or
  checks that a binary is statically linked (gofloor's README, "What it checks").

- [ ] **Step 3: Parse both workflows**

```
python3 -c 'import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]' .github/workflows/floor.yml .github/workflows/rollproof-unit.yml
```

**Check:** exit 0. A non-zero exit whose output holds `ModuleNotFoundError` is a parse that did
not run; report it as `not run`, not as a pass. Any other non-zero exit is a YAML error: report
the command's output as a finding.

- [ ] **Step 4: Commit.** Before the commit, `go tool floor check` ends `Result: PASS`, exit 0, with
  the one entry of decision 15 under `Not verified, allowed by floor.json`: from Task 22's last
  commit on, `AGENTS.md`'s rule holds for every commit.
  ```
  printf '%s\n' 'Let the floor run the vets and the unit tests' > WORK/msg-task24
  git add .github/workflows/rollproof-unit.yml
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task24
  ```
  `git diff --cached --name-only` lists that file and nothing else; `git log -1 --format=%s` prints
  the sentence.

**Done when:** `rollproof-unit.yml` keeps its four build steps and loses the three the floor
covers, both workflows parse or are reported `not run`, and the commit is made; Task 25 Step 3 runs
the floor on the tree that is pushed.

### Task 25: the documents, the design's amendment, the stop, the push

**Files:**
- Modify: `docs/testing.md` (section 4 and section 6), `README.md` (the row and "What you need"),
  `docs/specs/2026-11-13-rollproof-design.md` (the header's "Amended on" line, the status text, the
  paragraph after "Graduation is done when ...", and the build order's new paragraph)
- Modify after the hosted run: `docs/plans/2026-11-29-gofloor-adoption/record.md`

**Interfaces:**
- Consumes: Task 24's workflows and Task 23's record.
- Produces: the design's paragraph, the pages that name the floor, and the record's duration.

- [ ] **Step 1: Apply the pages.** Apply the sentences in the README's "For rollproof's design and
  pages" list: `docs/testing.md` section 4's opening clause and last sentence and section 6's
  sentence; `README.md`'s row and its "What you need" sentence. Quote each old text as the list
  gives it and leave the new one in its place, with the list that follows it still there. The design
  and its pages wrap sentences across lines; search for a distinctive phrase of each old sentence,
  not the whole sentence on one line. The README's Go sentence is marked as the maintainer's to
  keep or drop.
- [ ] **Step 2: Amend the design.** In `docs/specs/2026-11-13-rollproof-design.md`: add the day to
  the "Amended on" line; add the paragraph of item 2 after "Graduation is done when ... Its plan is
  `docs/plans/2026-11-25-step7/`." and before "### Build order"; add the quality floor's paragraph
  of item 3 after step 7 of the build order, before the paragraph that begins "Step 3 was built"
  (that paragraph names the plan, so the paragraph that lists the plans gains nothing); leave the
  "During incubation" third bullet as it is, because it was true of the incubation and the section
  describes eras. Write the status paragraph only in Step 5.
- [ ] **Step 3: Check the diff.** `git diff` names only `docs/testing.md`, `README.md` and the
  design; read each changed sentence against the README's list; no other sentence changed. Then
  `go tool floor check` ends `Result: PASS`, exit 0, so the tree the first push carries is green.
  The section `Not verified, allowed by floor.json` holds its one entry,
  `crap: <n> functions in proofs are exempt`; a second entry, or an entry for another folder, stops
  the task, which reports it (decision 16). The task's report names the functions under `proofs`,
  with the number the run printed, as not verified by `crap`.
- [ ] **Step 4: Stop for the maintainer's word on each sentence.** Ask, in these words or plainer:
  "Do you agree each sentence in 'For rollproof's design and pages'? The Go sentence in the README
  is the one you may keep or drop." Take a word on each; a sentence the maintainer strikes is not
  written.

  **State while it waits:** the sentences are in the working tree, nothing is committed.

- [ ] **Step 5: Write the status paragraph, and commit the documents.** After the word, add to the
  status text: "On DATE the maintainer accepted gofloor 0.2.0 as the quality floor; the plan is
  `docs/plans/2026-11-29-gofloor-adoption/`." Then:
  ```
  printf '%s\n' 'Record the quality floor in the design and the pages' > WORK/msg-task25
  git add docs/testing.md README.md docs/specs/2026-11-13-rollproof-design.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task25
  ```
  `git diff --cached --name-only` lists exactly those three paths; `git log -1 --format=%s` prints
  the sentence.

- [ ] **Step 6: Stop for the push.** Ask: "May I push the branch `gofloor-adoption`, open its pull
  request to `main`, and push the record after the first run and any fix that run needs? The
  floor's first run is estimated at 7 to 11 minutes cold and 4 to 8 minutes warm; nothing is pushed
  before this word." The word covers both pushes and the pull request. Then:

  ```
  git push origin gofloor-adoption
  gh pr create --repo nzneit/rollproof --base main --head gofloor-adoption --title "Adopt the quality floor gofloor 0.2.0" --body-file WORK/pr-body
  ```

  Write `WORK/pr-body` before the second command: one paragraph on what the adoption does, one on
  the five green runs, one on the two workflows, and one on what is not verified: the functions
  under `proofs` that `floor.json` exempts from `crap`, with the number the runs print and the
  reason, and any other check a task reported as unverified. No attribution.

- [ ] **Step 7: Watch the floor's run.** List the runs of the pull request:

  ```
  gh run list -R nzneit/rollproof --workflow floor.yml --limit 3
  ```

  Pick the run whose event is `pull_request`; the push's run has its job skipped by `floor.yml`'s
  job-level `if`. Take the run's ID; call it `RUN` from here. Write its log:
  ```
  gh run view RUN --log > WORK/floor-run.log
  ```

  **Check:** `grep -n 'Successfully set up Go version' WORK/floor-run.log` names `1.27.4`;
  `grep -n 'Result: PASS' WORK/floor-run.log` prints the floor's result;
  `gh run watch RUN --exit-status`
  ends with success and exit 0 (without `--exit-status` the command exits 0 for a failed run too).
  A run in progress is waited for. A failure is a finding: fix it, commit, push with the same word,
  and watch the next run.

- [ ] **Step 8: Read the unit job's Go version.** List the `rollproof-unit.yml` run of the same
  pull request. Take the unit run's ID; call it `RUN` for this step, with its log in its own file.
  Write its log, and read the line that names the Go version `actions/setup-go` set up:

  ```
  gh run list -R nzneit/rollproof --workflow rollproof-unit.yml --limit 3
  gh run view RUN --log > WORK/unit-run.log
  grep -n 'Setup go version\|Successfully set up Go version' WORK/unit-run.log
  ```

  **Check:** the run is `success`, watched with `gh run watch RUN --exit-status`; write the
  version the log names in `record.md`'s `## Machine and versions`, as
  `The unit job's Go: <version>, as its log names it.` Do not assume it is 1.27.4: the workflow
  names `1.27`, and the
  log decides. Then, with both runs of the pull request watched,
  `gh pr checks gofloor-adoption --repo nzneit/rollproof` exits 0 (it exits 8 while a check is
  pending and 1 when one failed).

- [ ] **Step 9: Record the run's duration.** The floor run's `RUN` is the one from Step 7. Read its
  start and end with `gh run view RUN --json startedAt,updatedAt`; write
  `The first hosted run: <start> to <end>, <duration>.` at the end of `record.md`'s `## Result`.
  Then commit and push the record:

  ```
  printf '%s\n' "Record the first floor run's duration and the unit job's Go version" > WORK/msg-task25b
  git add docs/plans/2026-11-29-gofloor-adoption/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task25b
  git push origin gofloor-adoption
  ```

  **Check:** the record names the duration and the unit job's Go version. After the push,
  `gh run list -R nzneit/rollproof --workflow floor.yml --limit 2` names the run whose event is
  `pull_request` and whose head commit is the record's (the push's run has its job skipped by
  `floor.yml`'s job-level `if`, as in Step 7); take its ID as `RUN` for this check, and
  `gh run watch RUN --exit-status` ends with success and exit 0; then
  `gh pr checks gofloor-adoption --repo nzneit/rollproof` exits 0. A run still in progress is waited
  for, not read as green.

**Done when:** the pages and the design carry the agreed sentences, the pull request's `floor` run
is green with 1.27.4 in its log, the unit job's Go version is in the record, the duration is in the
record, the record's commit is pushed, the pull request is open and green, and its merge is the
maintainer's alone.
