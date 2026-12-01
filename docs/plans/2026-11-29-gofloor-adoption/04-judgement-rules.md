# Tasks 17 to 20: the judgement rules

Read gofloor's spec, section 5 (rules 1 to 14); gofloor's `crap` design, section 4.2; gofloor's
`docs/ledger.md`, the rows for
`unparam`, `unused`, `staticcheck` and `nilerr`; `measurements.md`, "The lint counts"; and the
lint block of the check, before this file.

These tasks rest on Tasks 5 to 16. The mechanical rules have changed signatures and removed dead
code, so each block here is read again when its task starts.

### How each task in this file runs

Each task begins with Step 1, which runs `go tool floor check lint` and reads the rule's block; the
count in `measurements.md` is the expectation, and the block is the authority. Step 2 makes the
change. The check runs `go tool floor check`; the rule's block must be gone, no other line of
`WORK/lint-baseline` changed beyond the lines written to `WORK/counts`, and `test` is `ok`; a count
that moved is written to `WORK/counts`.
The `Result:` line reads `Result: FAIL (lint, crap)` until the last lint rule.
`Result: FAIL (lint, test)` is a failed test, a finding to fix in the task: with it `crap` is
`not run` and its count is unverified. gofloor may print a `Rerun one check:` line after it, so read
the `Result:` line and not the last line. The section `Not verified, allowed by floor.json` holds
its one entry, `crap: <n> functions in proofs are exempt`; a second entry, or an entry for another
folder, stops the task, which reports it (decision 16). A missing
`Result:` line or an exit 2 is unverified, never a pass. The last step commits. Tasks 18 and 19 add
a check before it.

`crap`'s count in the root module is a count like the others. A fix that adds an `if`, a `for`, a
`case` that is not `default`, an `&&` or an `||` adds a branch to its function (the crap design,
4.2); a `default` adds none. When a whole
check then prints another number for `crap` than the last one recorded, which is the last `crap`
line of `WORK/counts` or, when it has none, the `crap` line of `WORK/lint-baseline`, the task
writes `crap <from> -> <to>` to `WORK/counts` and goes on; Task 22 clears it. A finding of `crap`
never stops a rule task.

Each commit stages the paths the block names, written out as the block printed them, plus the
callers the task changed and the files it created; never a folder. `git diff --cached --name-only`,
on its own line between the `git add` and the commit, lists exactly those paths. A suppression is
`//nolint:<rule> // <reason>` at the end of the line it is for, and the reason says why the rule is
wrong there.

### Task 17: `unparam`

**Files:** the files the `unparam` block lists (16 findings; the block lists the files), and the
callers of the parameters and results it removes.

**Interfaces:** consumes Task 16; produces a `unparam` count of 0.

- [ ] **Step 1: Read the block.** The block has 16 findings: "always receives X" 11, "X is unused"
  3, "result X is never used" 2. Record the count. The `noctx` task changed some signatures, so the
  block may differ from the day's list. Five of the findings sit in `e2e/config_test.go` and
  `e2e/harness_test.go`, files whose callers may build only under the `e2e` tag (Run, 2026-11-29);
  read their uses under the tag sets before changing a signature (Global Constraints).
- [ ] **Step 2: Fix.** Remove the parameter or result and update the callers unless an interface or
  a test double fixes its signature; where one does, suppress with that reason. The row's fix:
  "remove the parameter or result and update the callers, or use the parameter".
  `TestHelperProcess(t *testing.T)` is one: the test binary runs a function of that signature, so
  the `*testing.T` cannot go; suppress with the reason that the test binary runs it as a test.
- [ ] **Step 3: Check.** `go tool floor check` has no `unparam` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task17`, and commit:
  ```
  printf '%s\n' 'Remove the parameters and results that do nothing' > WORK/msg-task17
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task17
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, every removed parameter has its callers
updated, and the commit
is made. **What lost:** a suppression on a parameter that only a test double needs today; the task
reads the call sites first, and removes the parameter when no double needs it.

### Task 18: `unused`

**Files:** `e2e/harness_test.go` (13 of the 15), `e2e/config_test.go` (the field `keepsCluster`)
and `hack/action/action_test.go` (the var `toolStopLine`): 15 findings in 3 files.

**Interfaces:** consumes Task 17; produces an `unused` count of 0, with fifteen suppressions and
nothing deleted.

- [ ] **Step 1: Read the block.** The block has 15 findings. In `e2e/harness_test.go`: the types
  `transitionResult`, `record`, `recordReason`, `recordWindow`, `recordInstall`, `recordTransition`
  and `recordWorkload`; the funcs `readTransitions`, `readRecord` and `readConsole`; and the methods
  `record.window`, `record.transition` and `record.workload`. In `e2e/config_test.go`: the field
  `keepsCluster`. In `hack/action/action_test.go`: the var `toolStopLine`. Record the count.
- [ ] **Step 2: Read each declaration against the tag sets.** The `record*` cluster is the suite's
  reader of `result.json`, and the e2e tests call it: `e2e/fixtures_test.go`, `e2e/commands_test.go`
  and `e2e/custom_test.go` all carry `//go:build e2e` and call `readTransitions`, `readRecord`,
  `readConsole` and the methods `record.window`, `record.transition` and `record.workload`. The
  block lists the declarations in the tag sets that do not compile those tests — `mirror` for
  `e2e/harness_test.go`, `none` and `cluster` for `e2e/config_test.go` — so they are not dead, and
  the fix is a suppression with that reason, not a deletion. `keepsCluster` is set in
  `e2e/fixtures_test.go`. `toolStopLine` is read by `hack/action/action_cluster_test.go`, which
  builds only under the `cluster` tag.
- [ ] **Step 3: Suppress the fifteen.** At the end of the line of each of the thirteen declarations
  in `e2e/harness_test.go`, put
  `//nolint:unused // used by the e2e tests, which build only under the e2e tag`; on `keepsCluster`
  in `e2e/config_test.go`, the same reason; on `toolStopLine` in `hack/action/action_test.go`,
  `//nolint:unused // read by action_cluster_test.go, which builds only under the cluster tag`.
  A suppression is a finding of `nolintlint` only when every tag set that compiles its file reports
  it as matching nothing (gofloor's spec, 5, rule 3, and 7, rule 6; and the `nolintlint` row of
  the ledger); here the set that holds the finding is silenced, so the comment stands.
- [ ] **Step 4: Check.** `go vet ./...`, `go vet -tags cluster ./...`, `go vet -tags e2e ./...`
  and `go vet -tags mirror ./...` each exit 0; `go tool floor check` has no `unused` block; no
  other count moved beyond the lines written to `WORK/counts`; `test` is `ok`.
- [ ] **Step 5: Commit.** Stage the three files, never a folder:
  ```
  printf '%s\n' 'Suppress the declarations that the other tag sets cannot see as used' > WORK/msg-task18
  git add e2e/harness_test.go e2e/config_test.go hack/action/action_test.go
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task18
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the `unused` block is gone, the fifteen suppressions are in the one form, the four
vets pass, no other count moved beyond the lines written to `WORK/counts`, read against
`WORK/lint-baseline`, and the commit is made. **What lost:** a deletion, which would break the
e2e build
and delete assertions from live tests.

### Task 19: `staticcheck`

**Files:** the files the `staticcheck` block lists (9 findings: 8 in the root and 1 in `proofs`;
the block lists the files).

**Interfaces:** consumes Task 18; produces a `staticcheck` count of 0. Task 16 removed the
`SA4006` on `proofs/p19-proxy/main.go`, so the block holds 9, not 10.

- [ ] **Step 1: Read the block.** The block has 9 findings after Task 16: 8 in the root (QF1001 2,
  QF1002 1, S1016 2, ST1018 3) and 1 in `proofs` (ST1005). A `SA4006` still in the block means
  Task 16 did not clear it: stop and report. Record the count it prints.
- [ ] **Step 2: Fix the other messages.** Do what each message says: apply De Morgan's law, use a
  tagged switch, convert instead of a struct literal, and, in `proofs/p02b-mirror-forms/main.go`,
  lower-case the error string. The row's fix:
  "change the code as the message says, or suppress with //nolint:staticcheck // <reason>".
- [ ] **Step 3: Write the Unicode escapes with a script.** Do not type the character: a backslash
  followed by `u` and four hex digits typed into a tool can arrive as the character itself. Write
  `WORK/escape.py` with this text, with no leading space on any line:
  ```
  import sys
  path = sys.argv[1]
  text = open(path, encoding="utf-8").read()
  for cp in (0x202a, 0x202b, 0x202c, 0x202d, 0x202e, 0x2066, 0x2067, 0x2068, 0x2069, 0x200e, 0x200f, 0x061c):
      text = text.replace(chr(cp), chr(92) + "u%04x" % cp)
  open(path, "w", encoding="utf-8").write(text)
  ```
  Run it once for each file the block names: `python3 WORK/escape.py FILE`; `FILE` is the path the
  block names, one at a time. Then read the line and say in the task's report which character it
  was, for example `U+202E`.
- [ ] **Step 4: Check the escapes.** `grep -n 'u[0-9a-f]\{4\}' FILE` prints the lines with the
  escapes; `grep -nP '[\x{202a}-\x{202e}\x{2066}-\x{2069}\x{200e}\x{200f}\x{061c}]' FILE` prints
  nothing, so no format character of the script's list is left. If `grep -P` is not available,
  report that check as `not run`, not as a pass. Then `go tool floor check` has no `staticcheck`
  block; no other count moved beyond the lines written to `WORK/counts`; `test` is `ok`.
- [ ] **Step 5: Commit.** Stage the paths of the findings you fixed and the tests you added, never
  a folder; write `WORK/msg-task19`, and commit:
  ```
  printf '%s\n' "Apply staticcheck's changes, and write the Unicode escapes with a script" > WORK/msg-task19
  git add <the paths the block names and the files you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task19
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the format characters are escapes and a check
shows the
character is gone, and the commit is made. **What lost:** typing the escape by hand, which is the
one way the character can arrive in the file again.

### Task 20: `nilerr`

**Files:** `internal/run/run.go`, the `(*evidence).open` method the block names, and any caller it
changes.

**Interfaces:** consumes Task 19; produces a `nilerr` count of 0.

- [ ] **Step 1: Read the block.** The block has 1 finding: "error is not nil ... but it returns
  nil". Read the function the block names: `open` calls `e.files(name)`, and when that fails it
  warns and returns a discard writer with a nil error, because the run continues without that
  evidence file. Record the count.
- [ ] **Step 2: Suppress, with the reason.** The row's fix: "return the error (wrap it with
  fmt.Errorf and %w to add
  context), or suppress with //nolint:nilerr // <reason>". Suppress, at the end of the
  `return discardCloser{}, nil` line, with the reason:
  `//nolint:nilerr // the run goes on without this evidence file; the type's comment says a file that cannot be opened is a warning`.
- [ ] **Step 3: Check.** `go tool floor check` has no `nilerr` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task20`, and commit:
  ```
  printf '%s\n' 'Say why the nil error is right' > WORK/msg-task20
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task20
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the reason says what the run does when the
evidence file cannot
be opened, and the commit is made. **What lost:** returning the error, which would stop a run the
code lets continue.
