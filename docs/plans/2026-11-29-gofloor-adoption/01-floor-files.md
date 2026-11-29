# Tasks 1 to 3: the module files, the files `init` writes, and the one mechanical commit

Read gofloor's spec, sections 4.1, 4.2, 4.5, 6.2, 8 (mechanic 2), 10 and 13.2 (steps 1 to 3);
`docs/specs/2026-11-13-rollproof-design.md`, section 13 (the build order, and the quality
floor's paragraph that Task
24 adds); `go.mod`, `proofs/go.mod`, `.gitattributes`,
`.github/workflows/rollproof-unit.yml`, and `measurements.md` in this folder, before this task.

Task 1 rests on nothing; Task 2 rests on Task 1; Task 3 rests on Tasks 1 and 2; every later task
rests on Task 3. Task 1 ends with the first check in the checkout; Task 2 adds the files `init`
writes; Task 3 makes the one commit that `fix` writes.

### Task 1: the pin, the toolchain line, the two raises and the first check

**Files:**
- Modify: `go.mod`, `go.sum`, `proofs/go.mod`, `proofs/go.sum`
- Create, outside the repository: `WORK/adoption-start`

**Interfaces:**
- Consumes: nothing from another task.
- Produces: the pinned tool and the toolchain line, which every later task runs under;
  `WORK/adoption-start`, the first clock reading for Task 22's record.

- [ ] **Step 0: Commit the plan, before anything else**

Run this only when `git status --porcelain` names the plan's folder and nothing else. When the
folder is already
tracked and the tree is clean, say so and do nothing.

Make the folder that `WORK` stands for, outside the repository, if it does not exist; the
commands below write `WORK/...`, and the worker substitutes that folder's path. Then:

```
printf '%s\n' 'Plan the adoption of the quality floor gofloor 0.1.0' > WORK/msg-plan
git add docs/plans/2026-11-29-gofloor-adoption/README.md docs/plans/2026-11-29-gofloor-adoption/measurements.md docs/plans/2026-11-29-gofloor-adoption/01-floor-files.md docs/plans/2026-11-29-gofloor-adoption/02-the-race.md docs/plans/2026-11-29-gofloor-adoption/03-mechanical-rules.md docs/plans/2026-11-29-gofloor-adoption/04-judgement-rules.md docs/plans/2026-11-29-gofloor-adoption/05-errcheck.md docs/plans/2026-11-29-gofloor-adoption/06-green-and-record.md docs/plans/2026-11-29-gofloor-adoption/07-workflow-and-docs.md
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-plan
```

**Check:** the `git diff --cached --name-only` line, between the `git add` and the commit, lists
the plan's nine files; after the commit, `git show --stat HEAD` lists them and
`git status --porcelain` prints nothing.

- [ ] **Step 1: Stop for the word to download**

Ask, in these words or plainer: "May I download gofloor v0.1.0, go1.27.4, the raised modules and
the tools' modules into the Go caches, read the Go vulnerability database, download the OSV
archive, and run the first check? Nothing is pushed." The first run of the build fetches the
module, the toolchain and the tools' modules; this word covers the downloads of this plan. If the
answer is no, stop.

**State while it waits:** nothing changed; every later task waits for this one.

- [ ] **Step 2: Record the start**

The folder that `WORK` stands for exists from Step 0. Then:

```
date -u +%Y-%m-%dT%H:%M:%SZ > WORK/adoption-start
```

**Check:** `cat WORK/adoption-start` prints one UTC time.

- [ ] **Step 3: Pin gofloor**

```
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0
```

**Check:** exit 0. `go.mod` gains `github.com/nzneit/gofloor v0.1.0 // indirect` and, at the
end, `tool github.com/nzneit/gofloor/cmd/floor`; `go.sum` gains two lines; `proofs/go.mod` does
not name gofloor.

- [ ] **Step 4: Name the toolchain in the root module**

```
go get toolchain@go1.27.4
```

**Check:** exit 0; `go.mod` holds `toolchain go1.27.4` below `go 1.27`, with a blank line between
them. go1.27.3 cannot reach green: the standard library advisory `GO-2026-6859` is past grace
there and its fix is `go get toolchain@go1.27.4`.

- [ ] **Step 5: Raise the two dependencies in the root module**

```
go get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2
```

**Check:** exit 0; all `// indirect`, compress 1.19.2 to 1.20.2, x/net 0.57.0 to 0.60.0, and with
them x/sync 0.22.0 to 0.23.0, x/sys 0.47.0 to 0.48.0, x/term 0.45.0 to 0.46.0, x/text 0.40.0 to
0.42.0.

- [ ] **Step 6: Do the same in `proofs`**

```
go -C proofs get toolchain@go1.27.4
go -C proofs get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2
```

**Check:** each exits 0; `proofs/go.mod` gains `toolchain go1.27.4` below `go 1.27`, with a blank
line between them, and the same six upgrades.

- [ ] **Step 7: Tidy both modules**

```
go mod tidy
go -C proofs mod tidy
```

**Check:** each exits 0 and prints nothing. `go.sum` drops the old versions' lines and gains
`golang.org/x/mod v0.41.0` and its `/go.mod` line.

- [ ] **Step 8: Check that tidy has nothing left**

```
go mod tidy -diff
go -C proofs mod tidy -diff
```

**Check:** each exits 0 and prints nothing.

- [ ] **Step 9: The first check**

```
go tool floor check vulnerabilities
```

**Check:** the header reads `floor v0.1.0 · profile standard · go1.27.4 · target linux/amd64`;
`build` runs first and is `ok`; `vulnerabilities` is `ok` in both modules; the `Result:` line reads
`Result: PASS`; exit 0. Exit 2, or any `FAIL`, is a check that could not run or a finding: report
the output and do not change code.

- [ ] **Step 10: The commit**

Write the message, stage the four paths, and commit:

```
printf '%s\n' 'Pin gofloor 0.1.0 and name the toolchain go1.27.4 and the two dependency versions with a published fix' > WORK/msg-task1
git add go.mod go.sum proofs/go.mod proofs/go.sum
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task1
```

**Check:** the `git diff --cached --name-only` line, between the `git add` and the commit, lists
exactly those four paths; `git log -1 --format=%s` prints the sentence; `git status --porcelain`
prints nothing.

**Done when:** the pin, the toolchain and the two raises are committed, `go mod tidy -diff` is
clean in both modules, and `vulnerabilities` is `ok` in both.

### Task 2: the files `init` writes, and the `/proofs` entry

**Files:**
- Create: `AGENTS.md`, `CLAUDE.md`, `.github/workflows/floor.yml`, `.github/dependabot.yml`
- Modify: `.github/dependabot.yml` (a second `gomod` entry)
- Leave: `.gitattributes`, byte for byte

**Interfaces:**
- Consumes: Task 1's pin.
- Produces: `floor.yml`, which Task 23 leaves untouched and the pull request runs; `AGENTS.md`,
  whose "make it pass" holds per commit from Task 21's Step 4 on.

- [ ] **Step 1: Run `init`**

```
go tool floor init
```

**Check:** exit 0, and these nine lines in this order: `wrote AGENTS.md`, `wrote CLAUDE.md`,
`wrote .github/workflows/floor.yml`, `wrote .github/dependabot.yml`,
`skipped .gitattributes: it is already there`, an empty line, the sentence that making the job
`floor` required is a setting of the repository, an empty line, `Result: DONE`.

- [ ] **Step 2: Read the files against gofloor's spec, section 10**

Read each file whole. `floor.yml` is 25 lines, with one job `floor`, the job-level `if` for a push
to the default branch, `runs-on: ubuntu-latest`, `timeout-minutes: 30`, the two pinned actions and
the two `go tool floor check` steps. `dependabot.yml` is 12 lines with the `gomod` and
`github-actions` entries. `CLAUDE.md` is one line, `@AGENTS.md`. `AGENTS.md` is the heading, the
line under it, and its five bullets.

**Check:** `git status --porcelain` names exactly `AGENTS.md`, `CLAUDE.md`,
`.github/workflows/floor.yml` and `.github/dependabot.yml` as new, and no other file; `git diff`
prints nothing; `wc -l` prints 25 for `.github/workflows/floor.yml`, 12 for
`.github/dependabot.yml` and 1 for `CLAUDE.md`; `grep -c '^- ' AGENTS.md` prints 5.

- [ ] **Step 3: Commit the files as `init` wrote them**

```
printf '%s\n' "Add the quality floor's starting files as gofloor init wrote them" > WORK/msg-task2a
git add AGENTS.md CLAUDE.md .github/workflows/floor.yml .github/dependabot.yml
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task2a
```

**Check:** the `git diff --cached --name-only` line lists exactly those four paths;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names the four files.

- [ ] **Step 4: Add the second `gomod` entry**

After the first `gomod` entry in `.github/dependabot.yml`, add:

```
  - package-ecosystem: gomod
    directory: "/proofs"
    schedule:
      interval: weekly
    allow:
      - dependency-type: all
```

**Check:** the file holds three entries — `gomod` at `/`, `gomod` at `/proofs` and
`github-actions` at `/` — each with `interval: weekly`, and each of the two `gomod` entries with
`allow:` and `- dependency-type: all`.

- [ ] **Step 5: Parse the YAML**

```
python3 -c 'import yaml,sys; yaml.safe_load(open(sys.argv[1]))' .github/dependabot.yml
```

**Check:** exit 0. A non-zero exit whose output holds `ModuleNotFoundError` is a parse that did
not run; report it as `not run`, not as a pass. Any other non-zero exit is a YAML error: report
the command's output as a finding.

- [ ] **Step 6: Commit the second entry**

```
printf '%s\n' 'Propose dependency updates for the proofs module too' > WORK/msg-task2b
git add .github/dependabot.yml
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task2b
```

**Check:** the `git diff --cached --name-only` line lists only `.github/dependabot.yml`;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names only
`.github/dependabot.yml`.

**Done when:** the four files are committed as `init` wrote them, the `/proofs` entry is in its
own commit, and the YAML parses or is reported `not run`.

### Task 3: the one mechanical commit from `fix`

**Files:**
- Modify: the `.go` files `fix` formats (76 in all: 68 in the root module and 8 in `proofs`)
- Create, outside the repository: `WORK/lint-baseline`

**Interfaces:**
- Consumes: Tasks 1 and 2.
- Produces: `WORK/lint-baseline`, the two totals and every rule's count that Task 22's record
  starts from, and a tree whose only later changes are the tasks' own.

- [ ] **Step 1: Run `fix`**

```
go tool floor fix
```

**Check:** exit 0; the header names go1.27.4; `tidy ok nothing to change` in both modules;
`lint ok formatted 68 files` in the root and `formatted 8 files` in `proofs`; `Result: DONE`. If a
count differs, record what it printed in the task's report; do not edit a file by hand.

- [ ] **Step 2: Check that `fix` is the only command that wrote**

```
git status --porcelain
git diff --stat
```

**Check:** every changed path ends `.go`; no `go.mod`, `go.sum` or other file changed. If one did,
stop and report it; `fix` is the only command allowed to write in this task.

- [ ] **Step 3: Check the formatting**

```
gofmt -l .
gofmt -l proofs
```

**Check:** each prints nothing.

- [ ] **Step 4: Record the baseline**

```
go tool floor check
```

**Check:** header go1.27.4; `lint FAIL` with 567 findings in the root and 94 in `proofs`;
`vulnerabilities ok` in both; `test` is `ok`, or `FAIL` whose output holds `WARNING: DATA RACE` for
`TestPodEvidenceWhenThePodCannotBeRead`; any other `test` failure is a finding to fix in this task
before the commit. The `Result:` line reads `Result: FAIL (lint)` or
`Result: FAIL (lint, test)`; gofloor may print a
`Rerun one check:` line after it, so read the `Result:` line and not the last line. Read the
`Not verified on this host` lines. Any named gap is a finding: record it and do not count the run.

Write the two numbers the `lint` line printed: `printf '%s %s\n' N1 N2 > WORK/lint-baseline`, with
`N1` and `N2` in place of `567` and `94`; if they differ from `measurements.md`, say so in the
task's report; the block is the authority (decision 9). Then write one line per rule below the
totals, `<rule> <root> <proofs>`, the counts of this check; this file is what every later task's
"no other count moved" is read against.

- [ ] **Step 5: The commit**

```
printf '%s\n' "Apply gofloor's formatting" > WORK/msg-task3
git add <the 76 paths that git diff --name-only lists>
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task3
```

**Check:** the `git diff --cached --name-only` line, between the `git add` and the commit, lists 76
paths, each ending `.go`; after the commit, `git show --stat HEAD` lists 76 files and
`git log -1 --format=%s` prints the sentence.

**Done when:** `fix` is the only command that wrote, the diff is `.go` only, `gofmt -l` prints
nothing in both modules, the baseline is recorded, and the commit is made.
