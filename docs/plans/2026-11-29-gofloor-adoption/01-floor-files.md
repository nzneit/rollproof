# Tasks 1 to 3: the module files, the files `init` writes, and the one mechanical commit

Read gofloor's spec, sections 4.1, 4.2, 4.5, 6.2, 6.3, 8 (mechanic 2), 10 and 13.2 (steps 1 to 3),
and section 5, rule 14; gofloor's `crap` design, section 5.4;
`docs/specs/2026-11-13-rollproof-design.md`, section 13 (the build order, and the quality
floor's paragraph that Task
25 adds); `go.mod`, `proofs/go.mod`, `.gitattributes`,
`.github/workflows/rollproof-unit.yml`, and `measurements.md` in this folder, before this task.

Task 1 rests on nothing; Task 2 rests on Task 1; Task 3 rests on Tasks 1 and 2; every later task
rests on Task 3. Task 1 ends with the first check in the checkout; Task 2 adds the files `init`
writes and `floor.json`; Task 3 makes the one commit that `fix` writes.

### Task 1: the pin, the toolchain line, the two raises and the first check

**Files:**
- Modify: `go.mod`, `go.sum`, `proofs/go.mod`, `proofs/go.sum`
- Create, outside the repository: `WORK/adoption-start`

**Interfaces:**
- Consumes: nothing from another task.
- Produces: the pinned tool and the toolchain line, which every later task runs under;
  `WORK/adoption-start`, the first clock reading for Task 23's record.

- [ ] **Step 0: Commit the plan, before anything else**

Run this only when `git status --porcelain` lists paths under the plan's folder and nothing else,
whether the folder is tracked or not; a path that was removed or renamed under the folder is staged
by its path too. When the tree is clean, say so and do nothing.

Make the folder that `WORK` stands for, outside the repository, if it does not exist; the
commands below write `WORK/...`, and the worker substitutes that folder's path. Then:

```
printf '%s\n' 'Plan the adoption of the quality floor gofloor 0.2.0' > WORK/msg-plan
git add docs/plans/2026-11-29-gofloor-adoption/README.md docs/plans/2026-11-29-gofloor-adoption/measurements.md docs/plans/2026-11-29-gofloor-adoption/01-floor-files.md docs/plans/2026-11-29-gofloor-adoption/02-the-race.md docs/plans/2026-11-29-gofloor-adoption/03-mechanical-rules.md docs/plans/2026-11-29-gofloor-adoption/04-judgement-rules.md docs/plans/2026-11-29-gofloor-adoption/05-errcheck.md docs/plans/2026-11-29-gofloor-adoption/06-crap.md docs/plans/2026-11-29-gofloor-adoption/07-green-and-record.md docs/plans/2026-11-29-gofloor-adoption/08-workflow-and-docs.md
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-plan
```

**Check:** the `git diff --cached --name-only` line, between the `git add` and the commit, lists
the plan's ten files, or for a plan that was tracked already those of its paths that changed, and
nothing else; after the commit, `git show --stat HEAD` lists them and
`git status --porcelain` prints nothing.

- [ ] **Step 1: Stop for the word to download**

Ask, in these words or plainer: "May I download gofloor v0.2.0, go1.27.4, the raised modules and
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
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.2.0
```

**Check:** exit 0. `go.mod` gains `github.com/nzneit/gofloor v0.2.0 // indirect` and, at the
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

**Check:** each exits 0 and prints nothing. After them `go.sum` and `proofs/go.sum` each hold no
line of an old version (compress 1.19.2, x/net 0.57.0, x/sync 0.22.0, x/sys 0.47.0, x/term 0.45.0,
x/text 0.40.0 and x/mod 0.39.0) and both lines of `golang.org/x/mod v0.41.0`.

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

**Check:** the header reads `floor v0.2.0 · profile standard · go1.27.4 · target linux/amd64`;
`build` runs first and is `ok`; `vulnerabilities` is `ok` in both modules; the `Result:` line reads
`Result: PASS`; exit 0. Exit 2, or any `FAIL`, is a check that could not run or a finding: report
the output and do not change code.

- [ ] **Step 10: The commit**

Write the message, stage the four paths, and commit:

```
printf '%s\n' 'Pin gofloor 0.2.0 and name the toolchain go1.27.4 and the two dependency versions with a published fix' > WORK/msg-task1
git add go.mod go.sum proofs/go.mod proofs/go.sum
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task1
```

**Check:** the `git diff --cached --name-only` line, between the `git add` and the commit, lists
exactly those four paths; `git log -1 --format=%s` prints the sentence; `git status --porcelain`
prints nothing.

**Done when:** the pin, the toolchain and the two raises are committed, `go mod tidy -diff` is
clean in both modules, and `vulnerabilities` is `ok` in both.

### Task 2: the files `init` writes, the `/proofs` entry, and `floor.json`

**Files:**
- Create: `AGENTS.md`, `CLAUDE.md`, `.github/workflows/floor.yml`, `.github/dependabot.yml`
- Modify: `.github/dependabot.yml` (a second `gomod` entry)
- Create: `floor.json`, the one setting of decision 15
- Leave: `.gitattributes`, byte for byte

**Interfaces:**
- Consumes: Task 1's pin.
- Produces: `floor.yml`, which Task 24 leaves untouched and the pull request runs; `AGENTS.md`,
  whose "make it pass" holds per commit from Task 22's last commit on; `floor.json`, which
  exempts `proofs` from `crap` with its reason, and which no later task changes.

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
line under it, and its six bullets, the sixth on `crap`.

**Check:** `git status --porcelain` names exactly `AGENTS.md`, `CLAUDE.md`,
`.github/workflows/floor.yml` and `.github/dependabot.yml` as new, and no other file; `git diff`
prints nothing; `wc -l` prints 25 for `.github/workflows/floor.yml`, 12 for
`.github/dependabot.yml` and 1 for `CLAUDE.md`; `grep -c '^- ' AGENTS.md` prints 6.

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

- [ ] **Step 7: Write `floor.json`**

`AGENTS.md`, which this task has just committed, tells every agent not to edit `floor.json`; this
step is the one place a task writes it, on the maintainer's decision 15, and no later task
changes it. Write `floor.json` at the repository's root, exactly these six lines, ending with a
newline:

```
{
  "crap": {
    "exempt": ["proofs"],
    "reason": "Programs run by hand against a cluster."
  }
}
```

**Check:** read the file whole: it holds those six lines and nothing else, and ends with a
newline; `git status --porcelain` names `floor.json` as new, and no other file.

- [ ] **Step 8: Check `floor.json`**

```
go tool floor check tidy
```

**Check:** exit 0; `tidy ok` in both modules; the section `Not verified, allowed by floor.json`
holds one entry, `crap: 354 functions in proofs are exempt`, with its line
`Reason: Programs run by hand against a cluster.` and its line
`Left unchecked: whether tests run the branches of those functions.`; the output has no section
`Not verified on this host`; the `Result:` line reads `Result: PASS`. (Run, 2026-11-30, on a copy of
the tree after `fix`, which Task 3 makes.) The
number is the one the run prints; 354 is 2026-11-30's. An entry that gofloor refuses is exit 2
(the crap design, 5.4): report the output, and change nothing.

- [ ] **Step 9: Commit `floor.json` alone**

```
printf '%s\n' 'Exempt the proofs from the check crap, with the reason' > WORK/msg-task2c
git add floor.json
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task2c
```

**Check:** the `git diff --cached --name-only` line lists only `floor.json`;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names only `floor.json`.

**Done when:** the four files are committed as `init` wrote them, the `/proofs` entry is in its
own commit, the YAML parses or is reported `not run`, and `floor.json` holds its six lines in a
commit of its own, with `go tool floor check tidy` listing its one entry.

### Task 3: the one mechanical commit from `fix`

**Files:**
- Modify: the `.go` files `fix` formats (76 in all: 68 in the root module and 8 in `proofs`)
- Create, outside the repository: `WORK/lint-baseline`

**Interfaces:**
- Consumes: Tasks 1 and 2.
- Produces: `WORK/lint-baseline`, the two totals, every rule's count and the root module's count
  of `crap` that Task 23's record starts from, and a tree whose only later changes are the tasks'
  own.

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
before the commit. With `test ok` in both modules, the root's `crap` line reads `FAIL` with
`13 findings; 655 functions judged`, the `crap` line of `proofs` reads `ok` with
`0 functions judged, 354 exempt`, and the `Result:` line reads `Result: FAIL (lint, crap)` (Run,
2026-11-30). Where the race fails `test`, the root's `crap` reads `not run: the tests failed` (5,
rule 14: Read, 2026-11-30, not run) and the `Result:` line reads `Result: FAIL (lint, test)`.
gofloor may print a
`Rerun one check:` line after it, so read the `Result:` line and not the last line. Read the
`Not verified on this host` lines. Any named gap is a finding: record it and do not count the run.
Read the section `Not verified, allowed by floor.json`: it holds one entry,
`crap: 354 functions in proofs are exempt`, with its `Reason:` and `Left unchecked:` lines; a
second entry, or an entry for another folder, is a finding: stop and report it. The task's report
names the functions under `proofs`, with the number the run printed, as not verified by `crap`.

Write the two numbers the `lint` line printed: `printf '%s %s\n' N1 N2 > WORK/lint-baseline`, with
`N1` and `N2` in place of `567` and `94`; if they differ from `measurements.md`, say so in the
task's report; the block is the authority (decision 9). Then write one line per rule that either
module's block names, below the totals, in the order of the root's block and then the rules that
only `proofs` names, `<rule> <root> <proofs>`, the counts of this check, with `0` for a module whose
block does not name the rule; then one line after the rules' lines,
`crap <root>`, the root module's count of `crap` on this check (13 on 2026-11-30), or
`crap not-run` when `test` failed. This file is what every later task's "no other count moved" is
read against. When it holds `crap not-run`, the first later whole check that runs `crap`, Task 5's
Step 3, writes `crap not-run -> <n>` to `WORK/counts`.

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
