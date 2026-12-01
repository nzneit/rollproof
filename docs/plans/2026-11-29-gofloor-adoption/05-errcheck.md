# Task 21: `errcheck`

Read gofloor's spec, section 7 (rules 6 and 7) and section 4.4; gofloor's `docs/ledger.md`, the
`errcheck` row; `AGENTS.md`; `measurements.md`, "The lint counts"; and the `errcheck` block of the
check, before this task.

This task rests on Task 20. It is the largest and least mechanical rule; it is the last lint rule,
so that the other rules' changes cannot move its count. Task 22 changes code after it and must leave
its count at zero.

### Task 21: every dropped error is handled or suppressed with a reason

**Files:**
- Modify: the files the `errcheck` block lists (164 findings in 35 root files and 25 in 11
  `proofs` files), and the callers of a signature it changes
- Modify, outside the repository: `WORK/counts`
- Create, outside the repository: `WORK/suppressions`

**Interfaces:**
- Consumes: Task 20's tree and the `errcheck` count of 189.
- Produces: an `errcheck` count of 0, and the suppressions list that Task 23 records.

- [ ] **Step 1: Read the block.** `go tool floor check lint` prints 164 findings in the root and
  25 in `proofs`; if it prints another number, write that, because the block is the authority.
  Record the count; the task writes it to `WORK/counts`, one line per count that moved. The block
  lists every file; read it whole before changing a line.

- [ ] **Step 2: Work through the root module, folder by folder.** Go in this order, the block's by
  count: `internal/probe` 53, `cmd/rollproof` 25, `internal/report` 14, `hack/fetchhelm` 13,
  `fixtures/standin` 13, `internal/cluster` 9, `fixtures/service` 8, `e2e` 7, `internal/images` 5,
  `fixtures/probe` 5, `internal/run` 4, then `internal/watch` 3, `internal/deploy` 2,
  `hack/actioncheck` 2, `hack/action` 1. A folder with no finding in the block is skipped. Over
  both modules (189 findings), the calls are: `Close` 57 and `resp.Body.Close` 21,
  `fmt.Fprintln` 22,
  `fmt.Fprint` 11, `fmt.Fprintf` 8, `os.RemoveAll` 15, `io.WriteString` 12, `Write` 6 and
  `r.out.Write` 1, `os.Remove` 6 and `Delete` 3, `s.pod.Stop` 7, `s.pod.Start` 3, `Stop` 4, "Error
  return value is not checked" 4, `Kill` 2, `Chmod` 2, and one each of `Serve`, `p.l.Exec`,
  `SetLinger`, `halt` and `Down` (Run, 2026-11-29). For each finding, use one of the four
  categories:

  **(a) A write to a process's output or a test's writer, where a failure has no reader to
  tell.** `fmt.Fprint*` to a writer that carries the process's output, a `w.Write` in a test's
  fake: suppress with a reason of that shape. Example:
  `fmt.Fprintln(out, line) //nolint:errcheck // the process's own output; a failed write has no reader to tell`.
  A line whose writer is written as `os.Stdout` or `os.Stderr` is no finding of `errcheck` (Run,
  2026-11-30: none of the 41 findings on a `fmt.Fprint*` is one) and gets no suppression, which
  would match nothing.

  **(b) A `Close` or a `Remove` after a read, or in a cleanup, whose error cannot change what the
  code does.** `resp.Body.Close()` after the body was read, `os.RemoveAll` of a temporary folder
  at the end: suppress with a reason of that shape. Example:
  `defer resp.Body.Close() //nolint:errcheck // the body has been read; a close error changes no result`.

  **(c) A `Close` after a write, a `Create`, a `Sync`, a `Remove` whose failure the caller must
  know, or a `Write` on the path to `result.json` or the evidence.** Handle it: return it wrapped
  with `fmt.Errorf` and `%w`, or record it as the code already records a failure. Example:
  `if err := f.Close(); err != nil { return fmt.Errorf("close result.json: %w", err) }`. A
  handled error adds a branch to its function; if `crap` then names the function, write the
  count to `WORK/counts`, `crap <from> -> <to>`, and go on (decision 17).

  **(d) In a test, an error the test can report.** Use `t.Errorf` or `t.Fatalf`; a cleanup's error
  is reported by the test. Example:
  `if err := w.Close(); err != nil { t.Errorf("close: %v", err) }`.

  Do not use `_ =` for a finding of `errcheck`: only a `//nolint` is counted, and the count per
  rule that section 13.2 asks for must be honest (decision 10).

- [ ] **Step 3: Work through `proofs`.** Do the same, module first file by file. The block has 25
  findings in `proofs`, in this order: `p02b-mirror-forms` 7, `p01b-mirror` 4,
  `p02-mirror-credentials` 3, `internal` 3, `p12-keys` 2, `p11-log-rotation` 2, and one each in
  `p19-proxy`, `p08-kind-library`, `p05-helm-cli` and `p01-registry-order`.

- [ ] **Step 4: Check, and read the suppressions.** `go tool floor check` prints no `errcheck`
  block; `Suppressions in this repo` names the count; Step 5 reads the list rule by rule; a
  `nolintlint` finding means a suppression is in the wrong form, names a rule outside this floor,
  or matches nothing. Fix that before going on. With every lint block gone, the `Result:` line
  reads `Result: FAIL (crap)`, exit 1, and the `crap` block is Task 22's;
  gofloor may print a `Rerun one check:` line after it, so read the `Result:` line and not the last
  line. The section `Not verified, allowed by floor.json` holds its one entry,
  `crap: <n> functions in proofs are exempt`; a second entry, or an entry for another folder, stops
  the task, which reports it (decision 16). A lint block, a `FAIL` of a check other than `crap`, a
  missing `Result:` line or exit 2 is
  a finding: name the rule and the file it
  names, fix it in this task in that rule's own shape, and report it before the commit.

- [ ] **Step 5: Record the suppressions.** `grep -rn '//nolint:' --include='*.go' .` lists every
  candidate, comments that describe the form included; keep only the lines the floor counts (the
  kept lines total the number on `Suppressions in this repo`, and each rule's name totals its
  count). Write each kept rule and its reason into `WORK/suppressions`, one per line, for Task 23.

- [ ] **Step 6: Commit.** Stage the paths of the findings you fixed and the callers you changed,
  never a folder; write `WORK/msg-task21`, and commit:
  ```
  printf '%s\n' 'Handle or suppress every dropped error' > WORK/msg-task21
  git add <the paths the block names and the callers you changed>
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task21
  ```
  `git diff --cached --name-only` lists them and nothing else; `git log -1 --format=%s` prints the
  sentence; `git show --stat HEAD` names the files the block listed and the callers the task
  changed.

**Done when:** the `errcheck` block is gone, no other count moved beyond the lines written to
`WORK/counts`, read against `WORK/lint-baseline`, every suppression is in the one form and
matches a
line, the suppressions are recorded, and `go tool floor check` ends `Result: FAIL (crap)`, exit 1,
with no lint block and no `nolintlint` finding.
