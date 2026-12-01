# Tasks 5 to 16: the twelve mechanical tasks

Read gofloor's spec, section 5 (rules 1 to 14); gofloor's `crap` design, section 4.2; gofloor's
`docs/ledger.md`, the rows for
`thelper`, `modernize`, `noctx`, `forcetypeassert`, `errorlint`, `predeclared`, `musttag`,
`exhaustive`, `gocritic`, `errchkjson`, `dupword`, `ineffassign` and `wastedassign`;
`measurements.md`, "The lint counts"; and the lint block of the check, before this file.

These tasks rest on Tasks 1 to 4: the pin, the toolchain, the formatting and a `test` line that
means something. Task 5 rests on Task 4; each later task rests on the one before it.

### How each task in this file runs

Each task begins with Step 1, which runs `go tool floor check lint` and reads the rule's block; the
count in `measurements.md` is the expectation, and the block is the authority. Step 2 makes the
fix. The check runs `go tool floor check`; the rule's block must be gone, no other line of
`WORK/lint-baseline` changed beyond the lines written to `WORK/counts`, and `test` is `ok`; a
count that moved is written to `WORK/counts`
and stops the task only for a finding of a shape the task does not name. The `Result:` line reads
`Result: FAIL (lint, crap)` until the last lint rule. `Result: FAIL (lint, test)` is a failed test,
a finding to fix in the task: with it `crap` is `not run` and its count is unverified. gofloor may
print a `Rerun one check:` line after it, so read the `Result:` line and not the last line. The
section `Not verified, allowed by floor.json` holds its one entry,
`crap: <n> functions in proofs are exempt`; a second entry, or an entry for another folder, stops
the task, which reports it (decision 16). A
missing `Result:` line or an exit 2 is unverified, never a pass. The last step commits. Task 11
adds a step before its check.

`crap`'s count in the root module is a count like the others. A fix that adds an `if`, a `for`, a
`case` that is not `default`, an `&&` or an `||` adds a branch to its function (the crap design,
4.2); a `default` adds none. When a whole
check then prints another number for `crap` than the last one recorded, which is the last `crap`
line of `WORK/counts` or, when it has none, the `crap` line of `WORK/lint-baseline`, the task
writes `crap <from> -> <to>` to `WORK/counts` and goes on; Task 22 clears it. A finding of `crap`
never stops a rule task.

Each commit stages the paths the block names, written out as the block printed them, plus the
callers the task changed and the files it created; never a folder. `git diff --cached --name-only`,
on its own line between the `git add` and the commit, lists exactly those paths. A suppression,
where a task allows one, is `//nolint:<rule> // <reason>` at the end of the line it is for, and the
reason says why the rule is wrong there.

### Task 5: `thelper`

**Files:** the files the `thelper` block lists (119 findings in 18 root files and 4 in 1
`proofs` file).

**Interfaces:** consumes Task 4's green `test`; produces a `thelper` count of 0.

- [ ] **Step 1: Read the block.** `go tool floor check lint` prints 123 findings (119 root, 4
  `proofs`), each "test helper function should start from t.Helper()". Record the count.
- [ ] **Step 2: Fix.** Make `t.Helper()` the first line of every helper the block names. The row's
  fix: "make t.Helper() the first line of the helper, and pass the *testing.T first, named t".
  Where a helper takes a `*testing.T` after another parameter, move it first and name it `t`, and
  update its callers; the block held only the first shape on 2026-11-29, so the second is a check
  and not an expected edit.
- [ ] **Step 3: Check.** `go tool floor check` has no `thelper` block; no other count moved
  beyond the lines written to `WORK/counts`; `test`
  is `ok`. When `WORK/lint-baseline` holds `crap not-run`, write `crap not-run -> <n>` to
  `WORK/counts`, `<n>` the root module's count of `crap` that this check prints.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task5`, and commit:
  ```
  printf '%s\n' 'Make every test helper call t.Helper first' > WORK/msg-task5
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task5
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the `thelper` block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, and the commit is made. **What lost:** keeping
a
setup line before `t.Helper()`, which would report its
failure at the helper's line; the row puts `t.Helper()` first, so the caller's line is named.

### Task 6: `modernize`

**Files:** the files the `modernize` block lists (93 findings in 45 root files; 21 findings in
`proofs`, as the block lists).

**Interfaces:** consumes Task 5; produces a `modernize` count of 0.

- [ ] **Step 1: Read the block.** The block has 114 findings. Its messages name the forms:
  `embedlit`, `stringsseq`, `newexpr`, `reflecttypefor`, `errorsastype`, `slicescontains`,
  `mapsloop`, `rangeint`, `slicesbackward`, `stringsbuilder`, `stringscut`, `stditerators` and
  `waitgroupgo`. Record the count.
- [ ] **Step 2: Fix.** Rewrite each finding in the form its message names. The row's fix: "rewrite
  the code in the form the message names, such as slices.Contains". Where `newexpr` or `embedlit`
  changes what a literal means, name the test that reads the literal and run it before and after
  the change, for example `go test ./internal/config` for a finding in `internal/config`, from the
  module that holds it (`go -C proofs test ./...` in `proofs`); where no test reads it, add one that
  pins the literal's value, and run it. Each run prints `ok` on the package's line and exits 0; a
  `FAIL` before the change means the test does not decide this finding, and the literal is left
  as it is with a sentence in the task's report.
- [ ] **Step 3: Check.** `go tool floor check` has no `modernize` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task6`, and commit:
  ```
  printf '%s\n' 'Rewrite the older forms modernize names' > WORK/msg-task6
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task6
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the `modernize` block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the tests that cover the rewritten literals
pass,
and the commit is made. **What lost:** rewriting `embedlit` where the embedded type is there to make
the field's meaning clear; the test decides, and a rewrite that reads worse is left for a comment
in the task's report.

### Task 7: `noctx`

**Files:** the files the `noctx` block lists (69 findings; the block lists the files), and the
callers of the signatures it changes.

**Interfaces:** consumes Task 6; produces a `noctx` count of 0. Signatures change, so the
`unparam` block may move; Task 17 reads it again.

- [ ] **Step 1: Read the block.** The block has 69 findings: `exec.Command` 37, `net.Listen` 13,
  `http.Get` 7, `httptest.NewRequest` 5, `(*http.Client).Get` 4, `net.Dial` 2, `net.DialTimeout`
  1. Record the count.
- [ ] **Step 2: Fix.** Pass the caller's `context.Context` to the function the message names:
  `exec.CommandContext`, `(*net.ListenConfig).Listen`, `http.NewRequestWithContext` and
  `(*http.Client).Do`, `httptest.NewRequestWithContext`, `(*net.Dialer).DialContext`, and a
  `net.Dialer` with `Timeout` for `net.DialTimeout`. A test uses `t.Context()`; code with no
  caller context uses the context it already has. `hack/fetchhelm/main.go` has neither: there each
  of its four requests is made with `context.Background()` at the call, and no signature changes,
  because Task 22's Step 7 rests on `printChecksums(base, kubectlBase string) error` and on `fetch`
  and `fetchKubectl` as they are; the file has no caller's context to lose.
- [ ] **Step 3: Check.** `go tool floor check` has no `noctx` block; `test` is `ok`. If another
  rule's count moved because a signature changed, record it; the move is not a finding of this
  task unless the new finding is of a shape this task does not name.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task7`, and commit:
  ```
  printf '%s\n' "Pass the caller's context where noctx names a call" > WORK/msg-task7
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task7
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the `noctx` block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, every changed signature has its callers
updated, and the
commit is made. **What lost:** a `context.Background()` in place of the caller's context, which
would satisfy the rule and remove the cancellation the rule is for.

### Task 8: `forcetypeassert`

**Files:** the files the `forcetypeassert` block lists (41 findings; the block lists the files).

**Interfaces:** consumes Task 7; produces a `forcetypeassert` count of 0.

- [ ] **Step 1: Read the block.** The block has 41 findings: "type assertion must be checked" 29,
  and "right hand must be only type assertion" 12. Record the count.
- [ ] **Step 2: Fix.** Write `v, ok := x.(T)` and handle the false case. For "right hand must be
  only type assertion", split `x.(T).F` into the assertion and a use of `v`. The row's fix:
  "write v, ok := x.(T) and handle the case where ok is false". In a test, `t.Fatalf` on `!ok`;
  in code, return an error when the function already returns one; otherwise return the value the
  code already uses for an unknown type. Never a panic that hides the case.
- [ ] **Step 3: Check.** `go tool floor check` has no `forcetypeassert` block; no other count
  moved beyond the lines written to `WORK/counts`; `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task8`, and commit:
  ```
  printf '%s\n' 'Check every type assertion' > WORK/msg-task8
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task8
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, every false case is handled, and the commit is
made. **What
lost:** a `panic` on `!ok` where the code treats the type as impossible; if the reason is real,
say it in a comment and keep the panic, but the rule then needs a suppression.

### Task 9: `errorlint`

**Files:** the files the `errorlint` block lists (27 findings; the block lists the files).

**Interfaces:** consumes Task 8; produces an `errorlint` count of 0.

- [ ] **Step 1: Read the block.** The block has 27 findings: a non-wrapping format verb 20,
  a comparison with `!=` 6, and one with `==`. Record the count.
- [ ] **Step 2: Fix.** Format the error with `%w`; compare with `errors.Is`; convert with
  `errors.As`. The row's fix: "format the error with %w; compare with errors.Is and convert with
  errors.As". Where the code compares against a sentinel from another package, use
  `errors.Is` even when the error is not wrapped today.
- [ ] **Step 3: Check.** `go tool floor check` has no `errorlint` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task9`, and commit:
  ```
  printf '%s\n' 'Wrap and match errors where errorlint names one' > WORK/msg-task9
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task9
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the tests that match the errors pass, and the
commit is made.
**What lost:** `%v` where the message is for a person and not for `errors.Is`; the rule cannot tell
the two apart, so the task checks the call site.

### Task 10: `predeclared`

**Files:** the files the `predeclared` block lists (19 findings; the block lists the files).

**Interfaces:** consumes Task 9; produces a `predeclared` count of 0.

- [ ] **Step 1: Read the block.** The block has 19 findings: `real` 13, `max` 3, `min` 1, `new` 1,
  `print` 1. Record the count.
- [ ] **Step 2: Fix.** Rename each to a name that says what it is: `real` becomes `realHost` where
  it names a host and `realValue` otherwise; `max` becomes `maxValue`, `min` becomes `minValue`,
  `new` becomes `newValue`; `print`, the variable of the flag `-print-checksums` in
  `hack/fetchhelm/main.go`, becomes `printSums`. The row's fix: "rename it, for example new to
  newValue". Update every use in the scope.
- [ ] **Step 3: Check.** `go tool floor check` has no `predeclared` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task10`, and commit:
  ```
  printf '%s\n' 'Rename the variables that shadow a built-in' > WORK/msg-task10
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task10
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the new names read better at each use, and the
commit is made.
**What lost:** a mechanical `real1`, which would satisfy the rule and tell a reader nothing.

### Task 11: `musttag`

**Files:** the files the `musttag` block lists (12 findings; the block lists the files).

**Interfaces:** consumes Task 10; produces a `musttag` count of 0 and a pinned wire format.

- [ ] **Step 1: Read the block.** The block has 12 findings, each "the given struct should be
  annotated with the `json` tag". Record the count.
- [ ] **Step 2: Pin the keys first.** For each struct the block names, run the test that marshals
  it: `go test ./<its package> -run <that test>`, `ok` and exit 0. Where no test marshals it, add
  `Test<Struct>JSONKeys` to the same package, comparing the JSON keys with the field names, and
  run it the same way.
- [ ] **Step 3: Fix.** Add to every exported field of the named struct a `json:"<name>"` tag whose
  name is the field's current name. The row's fix: "add a json:\"<name>\" tag (or xml:\"<name>\")
  to every exported field of the struct passed at this line". A rename of a field is not this
  task.
- [ ] **Step 4: Check the keys.** The same tests print `ok`, and `git diff -- '*testdata*'` prints
  nothing; a key that changed is a finding whose tag is rewritten to keep the old name. Then the
  floor check: `go tool floor check` has no `musttag` block; no other count moved beyond the
  lines written to `WORK/counts`; `test` is `ok`.
- [ ] **Step 5: Commit.** Stage the paths of the findings you fixed and the tests you added, never
  a folder; write `WORK/msg-task11`, and commit:
  ```
  printf '%s\n' 'Tag the structs that are encoded as JSON' > WORK/msg-task11
  git add <the paths the block names and the tests you added>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task11
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the JSON keys are the same as before, a test
pins them, and the
commit is made. **What lost:** a tag that follows Go's field name where the wire name differs,
which would change the format the suite's golden files hold.

### Task 12: `exhaustive`

**Files:** the files the `exhaustive` block lists (9 findings; the block lists the files).

**Interfaces:** consumes Task 11; produces an `exhaustive` count of 0.

- [ ] **Step 1: Read the block.** The block has 9 findings: switches on `reflect.Kind` 5, on
  verdict codes 1, on yaml nodes 1, on `asked` 1, and on `Text` 1. Record the count.
- [ ] **Step 2: Fix.** Add a case for each constant the message names. The row's fix: "add a case
  for each constant the message names, or a default case". A new `default` is allowed only where
  the switch is over a type another package can extend (`reflect.Kind`, yaml's node kinds), and it
  needs the comment: a new constant falls to it, and the comment names what the default does then.
  For the verdict codes, which this repository owns, add the cases and no `default`.
- [ ] **Step 3: Check.** `go tool floor check` has no `exhaustive` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task12`, and commit:
  ```
  printf '%s\n' 'Give every switch on an enum its missing cases' > WORK/msg-task12
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task12
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, each new `default` says what it hides in a
comment, and the
commit is made. **What lost:** a `default` that silently returns zero for a new constant; the
comment is the price of the smaller diff.

### Task 13: `gocritic`

**Files:** the files the `gocritic` block lists (5 findings; the block lists the files).

**Interfaces:** consumes Task 12; produces a `gocritic` count of 0.

- [ ] **Step 1: Read the block.** The block has 5 findings: `appendAssign` 2, `exitAfterDefer` 1,
  `ifElseChain` 1, `unlambda` 1. Record the count.
- [ ] **Step 2: Fix.** Assign an `append` result back to the same slice; rewrite an if-else chain
  as a switch; replace a `func` that only calls a method with the method value. The row's fix:
  "rewrite the code as the message says, or suppress with //nolint:gocritic // <reason>".
  `exitAfterDefer` is a real defect: in the fixture service's `main`, `log.Fatal` exits and the
  deferred `stop` does not run. The `defer` goes, not only the leak: `exitAfterDefer` warns at
  every `log.Fatal` that follows a `defer` in the function (go-critic v0.15.0's checker, read
  2026-11-29), so `stop` is called on both paths and nothing is deferred:

  ```
  stop := func() {}
  if handlesTerm(mode) {
      ctx, stop = signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
  }
  err := serve(ctx, os.Getenv, nil)
  stop()
  if err != nil {
      log.Fatal(err)
  }
  ```

  No test runs `main`, so the diff is read: `stop` is called once, after `serve` returns and before
  `log.Fatal`, and `signal.NotifyContext` is reached only when `handlesTerm(mode)` holds. This form
  keeps `main` at the 4 branches it has. A form that tests `stop` for nil gives it 5, and `crap`
  refuses a function of 5 branches that no test runs (the crap design, 4.4): the check then reads
  `14 findings` where the baseline read 13 (Run, 2026-12-01, on a copy).
- [ ] **Step 3: Check.** `go tool floor check` has no `gocritic` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task13`, and commit:
  ```
  printf '%s\n' 'Rewrite the forms gocritic names, including the exit after a defer' > WORK/msg-task13
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task13
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the `exitAfterDefer` path calls `stop`, and
the commit is made.
**What lost:** a suppression on `exitAfterDefer`, which would leave a real defect in place.

### Task 14: `errchkjson`

**Files:** the files the `errchkjson` block lists (4 findings; the block lists the files), and the
callers of a signature it changes.

**Interfaces:** consumes Task 13; produces an `errchkjson` count of 0.

- [ ] **Step 1: Read the block.** The block has 4 findings: the error of `json.Marshal`,
  `json.MarshalIndent` or `(*json.Encoder).Encode` is thrown away. Record the count.
- [ ] **Step 2: Fix.** Check the error. In production, return it wrapped with `fmt.Errorf` and
  `%w`; in a test, `t.Fatalf` or `t.Errorf`. The row's fix: "check the error that json.Marshal
  returns, or suppress with //nolint:errchkjson // <reason>". Prefer the check; a value that
  cannot fail is still checked unless the reason is real and written.
- [ ] **Step 3: Check.** `go tool floor check` has no `errchkjson` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task14`, and commit:
  ```
  printf '%s\n' 'Check the errors of json.Marshal' > WORK/msg-task14
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task14
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, every error is returned or reported, and the
commit is made.
**What lost:** a suppression, which would leave a caller sending empty output.

### Task 15: `dupword`

**Files:** the files the `dupword` block lists (3 findings; the block lists the files).

**Interfaces:** consumes Task 14; produces a `dupword` count of 0.

- [ ] **Step 1: Read the block.** The block has 3 findings: "Duplicate words (as) found",
  "(x\*\*\*)" and "(at)". Record the count.
- [ ] **Step 2: Fix.** Delete the repeated word. The row's fix: "delete the repeated word". For
  `x***`, the duplicate is in a test's string; change the string so the duplicate is gone and the
  test still tests what its name says.
- [ ] **Step 3: Check.** `go tool floor check` has no `dupword` block; no other count moved
  beyond the lines written to `WORK/counts`;
  `test` is `ok`.
- [ ] **Step 4: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task15`, and commit:
  ```
  printf '%s\n' 'Delete the repeated words dupword names' > WORK/msg-task15
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task15
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** the block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, the sentences read as they were meant to, and
the commit is
made. **What lost:** a reworded sentence that changes a message's text; the test that compares the
message decides.

### Task 16: `ineffassign` and `wastedassign`

**Files:** the files the two blocks list (2 findings in 1 root file and 2 in 1 `proofs` file, on
the same two lines): `internal/probe/follow.go` (the `reopen` assignment) and
`proofs/p19-proxy/main.go` (the `err` assignment).

**Interfaces:** consumes Task 15; produces `ineffassign` and `wastedassign` counts of 0. It also
removes staticcheck's `SA4006` on the same `err` line, so Task 19's `staticcheck` count is one
lower than the table's 10.

- [ ] **Step 1: Read the blocks.** `ineffassign` has 2 findings (1 root, 1 `proofs`); `wastedassign`
  has 2 on the same two lines. Record both counts.
- [ ] **Step 2: Fix.** The two findings are not of one kind. In `internal/probe/follow.go` the
  `reopen` assignment is dead: remove it, or use the value before it is overwritten, as the rows
  say ("remove the assignment, or use the value before it is overwritten"; "declare the variable
  with var instead (var port int), or remove the first assignment"). In `proofs/p19-proxy/main.go`
  the `err` assignment is dead only as an assignment: its call writes the proxy's `main.go`, which
  `goBuild` then builds, so the call stays and its error is checked, as the calls around it are;
  the `go.mod` write before it, which the old code left unchecked too, gets the same check:

  ```
  if err := os.WriteFile(filepath.Join(src, "go.mod"), []byte(fwdProxyGoMod), 0o644); err != nil {
      c.fail("the proxy's go.mod: %v", err)
      return
  }
  if err := os.WriteFile(filepath.Join(src, "main.go"), []byte(fwdProxyGo), 0o644); err != nil {
      c.fail("the proxy's main.go: %v", err)
      return
  }
  ```

  (Run, 2026-11-29, on a copy: with these lines the `proofs` blocks of `ineffassign` and
  `wastedassign` are gone and its `staticcheck` block holds 1.)

- [ ] **Step 3: Check.** `go tool floor check` has no `ineffassign` or `wastedassign` block; the
  `staticcheck` count fell by one; no other count moved beyond the lines written to
  `WORK/counts`; `test` is `ok`. `go -C proofs vet ./...`
  exits 0 (`./proofs/...` from the root is not a pattern of the root module).
- [ ] **Step 4: Commit.** Stage the two files, never a folder; write `WORK/msg-task16`, and commit:
  ```
  printf '%s\n' 'Fix the dead assignments in the follower and the proxy proof' > WORK/msg-task16
  git add internal/probe/follow.go proofs/p19-proxy/main.go
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task16
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence.

**Done when:** both blocks are gone, the `staticcheck` count is one lower and recorded, no other
count moved beyond the lines written to `WORK/counts`, read against `WORK/lint-baseline`, and the
commit is made.
