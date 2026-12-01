# Task 22: `crap`

Read gofloor's `crap` design, sections 4 and 5.3 to 5.5; gofloor's spec, section 5, rule 14;
`AGENTS.md`; `measurements.md`, "At `v0.2.0`"; and the `crap` block of the check, before this
task.

This task rests on Task 21. Every fix before it can add a branch to a function, so it is the
last task that changes code.

### Task 22: every function that `crap` names is split or run by tests

Through this task the whole check ends `Result: FAIL (crap)`, exit 1, with no lint block and
`test ok` in both modules. After its last commit it ends `Result: PASS`, exit 0: the first
`PASS` of the whole check in this plan.

Every count of branches, of statements and of findings in this task, and every line number, is
2026-11-30's expectation, `Run, 2026-11-30, on a copy` of the tree after Task 1's steps, with
Task 2's `floor.json`, and after `fix` (Task 3), before Tasks 4 to 21. What this task says of
the tree's files, tests and helpers as they stand is `Read, 2026-11-30`, in that copy. This task
meets another tree: the fixes of Tasks 5 to 21 stand in these files, some inside the functions
(on 2026-11-30 the lint block named 17 lines in `hack/fetchhelm/main.go`, 7 in
`fixtures/service/main.go`, 5 in `fixtures/standin/main.go` and 5 in `internal/config/load.go`,
and none inside `Create` or `setUp`). The check's block is the authority (decision 9). The plan
gives the names, the signatures, the interface comments, which sections move, each test by its
name with what it sets up and its assertions, and the lines that change in a moved body. It
gives no function body and no test body: a section that moves is moved as it stands in the tree.

**Files:**
- Modify: `fixtures/service/main.go`, `internal/config/load.go`, `internal/config/validate.go`,
  `internal/probe/line.go`, `fixtures/standin/main.go`, `fixtures/standin/main_test.go`,
  `hack/fetchhelm/main.go`, `hack/fetchhelm/main_test.go`, `internal/cluster/create_test.go`,
  `internal/images/images.go`, `internal/run/run_test.go`
- Create: `internal/images/store_test.go`
- Create, outside the repository: `WORK/crap-start`
- Modify, outside the repository: `WORK/counts`, `WORK/suppressions`

**Interfaces:**
- Consumes: Task 21's tree and its whole check's `Result: FAIL (crap)`; the `crap` lines of
  `WORK/lint-baseline` and `WORK/counts`.
- Produces: `WORK/crap-start`, one line per finding of `crap` at Step 1,
  `<file> <function> <branches>`, for the record's second table (Task 23); five lines in
  `WORK/suppressions` that begin with `new`, for the dropped errors of the code this task writes
  (Task 23); the line `crap <from> -> 0` in `WORK/counts`; and a tree on which
  `go tool floor check` ends `Result: PASS`, which Task 23 runs five times.
- Produces: `type settings struct { mode string; startDelay, serveAfter, drain, failAfter, failFor time.Duration; addr string; failWork bool }`
  In `fixtures/service/main.go`.
  settings are the variables of a service that listens, read and checked.
- Produces: `func readSettings(env func(string) string) (settings, error)`
  In `fixtures/service/main.go`.
  readSettings reads the variables of a service that listens, with their
  defaults, and returns the first that is bad, in the order SHUTDOWN,
  START_DELAY, SERVE_AFTER_TERM, DRAIN_DEADLINE, FAIL_AFTER, FAIL_FOR, as an
  error that names it.
- Produces: `func newMux(pod string, failing func() bool) *http.ServeMux`
  In `fixtures/service/main.go`.
  newMux returns the service's three handlers. GET /work answers 500
  "failing" while failing says so, and otherwise sleeps ms and answers the
  pod and the version.
- Produces: `func (x *index) leafRejection(le *leafError) error`
  In `internal/config/load.go`.
  leafRejection rejects the value that le stands at, by the key path of the
  node at le's line and column, or by le's line alone when no node of the
  file stands there.
- Produces: `func (x *index) unknownKeyRejection(line int, key string) error`
  In `internal/config/load.go`.
  unknownKeyRejection rejects the key named key on line as unknown, by its
  key path, or by the line alone when no key of the file has that name on
  that line.
- Produces: `func (x *index) wrongTypeRejection(line int, rest, tag string) error`
  In `internal/config/load.go`.
  wrongTypeRejection rejects the value on line that the decoder could not put
  into its field; rest is the decoder's entry after its line number, and tag
  the YAML tag the entry names, such as !!str. The value is the leftmost node
  of that tag on the line whose value the entry quotes, else the leftmost
  node of that tag on the line, else the rejection names the line alone.
- Produces: `func typeProblem(goType string) string`
  In `internal/config/load.go`.
  typeProblem is the problem of a value that does not fit a field of the Go
  type goType, in words that name no Go type.
- Produces: `func validateImages(images map[string]Image, x *index) error`
  In `internal/config/validate.go`.
  validateImages returns the first rejection of the images, taken in the
  order of their names: the name, then exactly one of local and archive, then
  as, then the archive itself.
- Produces: `func validateHelm(h *Helm, x *index) error`
  In `internal/config/validate.go`.
  validateHelm returns the first rejection of deploy.helm: its release, its
  candidate, then the previous release and the candidate.
- Produces: `func validateCommands(k *Commands, x *index) error`
  In `internal/config/validate.go`.
  validateCommands returns the first rejection of deploy.commands: install is
  required, each of the three lists that is present must hold a program that
  is not empty, and rollback needs deploy.
- Produces: `func validateCustom(cu *Custom, x *index) error`
  In `internal/config/validate.go`.
  validateCustom returns the first rejection of probe.custom: its image is
  required, the program of its command, when it has one, must not be empty,
  and its image must name a digest.
- Produces: `func readT(fields map[string]json.RawMessage, obs *verdict.Observation, written, asked time.Time) string`
  In `internal/probe/line.go`.
  readT reads the line's t, when it has one, into obs.T, and returns the
  fault of a t that breaks the contract, or "". written and asked are
  ParseLine's.
- Produces: `func readN(fields map[string]json.RawMessage, obs *verdict.Observation) string`
  In `internal/probe/line.go`.
  readN reads the line's n, when it has one, into obs.N, and returns the
  fault of an n that breaks the contract, or "". obs.OK must already be read.
- Produces: `func readClassMsLagV(fields map[string]json.RawMessage, obs *verdict.Observation) string`
  In `internal/probe/line.go`.
  readClassMsLagV reads the line's class, ms, lag and v, in that order and
  each when the line has it, into obs, and returns the fault of the first
  that breaks the contract, or "".
- Produces: `func run(ctx context.Context, args []string) error`
  In `fixtures/standin/main.go`.
  run is the program for a test to call: it reads args, the command line
  without the program's name, and then does what the package comment says.
  It returns nil after a -check that got an answer; serving returns only
  with an error. A flag it cannot read exits 2 in the flag package, as
  flag.Parse does.
- Produces: `func run(args []string, base, kubectlBase string) error`
  In `hack/fetchhelm/main.go`.
  run is the program for a test to call: it reads args, the command line
  without the program's name, and fetches the binaries from base, Helm's
  release host, and kubectlBase, kubectl's, or with -print-checksums prints
  their checksums. A flag it cannot read exits 2 in the flag package, as
  flag.Parse does.
- Produces: `var ( clusterNodes = (*cluster.Cluster).Nodes; clusterExec = (*cluster.Cluster).Exec )`
  In `internal/images/images.go`.
  clusterNodes and clusterExec are the cluster's Nodes and Exec, as Store
  calls them. A test replaces them, since only Create gives a Cluster its
  nodes.

None of these is exported: the plan changes no exported name of rollproof. Each comment's first
line names the file the code goes in; the lines after it are the doc comment the code carries,
word for word. Test helpers are not in this block: each is given with its signature in its step.

- [ ] **Step 1: Read the block**

```
go tool floor check crap
```

**Check:** exit 1; `test ok` in both modules; in the root module, `crap FAIL` with 13 findings
(2026-11-30: `13 findings; 655 functions judged`); in `proofs`, `crap ok` with
`0 functions judged, <n> exempt`, with `<n>` the number in the section's entry (354 on
2026-11-30); the section `Not verified, allowed by floor.json` with its one entry, for `proofs`;
the `Result:` line reads exactly `Result: FAIL (crap)`, with nothing after it; the output has no
section `Not verified on this host`. gofloor may print a `Rerun one check:` line after it, so
read the `Result:` line and not the last line. A `crap` line that reads
`not run: the tests failed`, a missing `Result:` line or exit 2 is not this task's start: stop
and report the output.

Write `WORK/crap-start`, one line per finding in the block's order,
`<file> <function> <branches>`, as in `internal/config/validate.go validate 36`.
`wc -l WORK/crap-start` prints the count on the `crap` line. If that count is not the last one
recorded for `crap` (the `crap` line of `WORK/lint-baseline`, or the last `crap` line of
`WORK/counts`), write `crap <last> -> <n>` to `WORK/counts`.

Then read the block against this table, the block of 2026-11-30 in its order:

| Function | File | Branches | Statements run; needed | Cleared by | Step |
|---|---|---|---|---|---|
| `serve` | `fixtures/service/main.go` | 30 | from 30 branches no test clears it | split | 2 |
| `loads` | `fixtures/standin/main.go` | 5 | 0 of 7; at least 1 | tests | 6 |
| `main` | `fixtures/standin/main.go` | 10 | 0 of 37; at least 16 | `main` moved, and tests | 6 |
| `main` | `hack/fetchhelm/main.go` | 6 | 0 of 16; at least 3 | `main` moved, and tests | 7 |
| `printChecksums` | `hack/fetchhelm/main.go` | 7 | 0 of 21; at least 5 | tests | 7 |
| `Create` | `internal/cluster/cluster.go` | 26 | 35 of 61; at least 50 | tests | 8 |
| `writeRegistryFiles` | `internal/cluster/cluster.go` | 10 | 5 of 17; at least 8 | tests | 8 |
| `setNamespace` | `internal/cluster/cluster.go` | 5 | 0 of 12; at least 1 | tests | 8 |
| `decodeError` | `internal/config/load.go` | 31 | from 30 branches no test clears it | split | 3 |
| `validate` | `internal/config/validate.go` | 36 | from 30 branches no test clears it | split | 4 |
| `Store` | `internal/images/images.go` | 9 | 0 of 27; at least 10 | two variables, and tests | 9 |
| `ParseLine` | `internal/probe/line.go` | 33 | from 30 branches no test clears it | split | 5 |
| `setUp` | `internal/run/run.go` | 25 | 52 of 65; at least 53 | tests | 10 |

A function of the table that the block does not name is left as it is, and the task's report
names it: a step that is for it alone (Steps 2 to 5, 9 and 10) is skipped; in Steps 6 to 8 its
own tests are not written, and a `main` is moved only when the block names it; and the step's
expected fall in the count is the number of its functions that the block names. A finding the
table does not name is planned now, by Step 11's rule, before Step 2. When it needs more than
tests, Step 11's stop comes now. When tests alone clear it and its package has a step among
Steps 6 to 10, its tests are written in that step and go in that step's commit. Otherwise its
tests are a commit of their own after Step 10.

One finding outside the table can be foreseen. Task 7's request in `hashURL`
(`hack/fetchhelm/main.go`) adds a handled error, a fifth branch, to a function that no test runs
before Step 7 (counted by the crap design's 4.2; not run). When the block names `hashURL`, no
new test is needed: Step 7's tests run it through `printChecksums`, and Step 7's count falls by
three.

**The check before every commit of this task** is the whole check, `go tool floor check`: no
lint block (the commit's new code added no finding); `test ok` in both modules; the root's
`crap` count lower than before by the functions the step names; no line in the block for a
function the step made; the section `Not verified, allowed by floor.json` with its one entry;
the `Result:` line reads exactly `Result: FAIL (crap)`, with nothing after it, exit 1, before
every commit of this task but the last, and `Result: PASS`, exit 0, before the last; and the
output has no section `Not verified on this host`. Read the `Result:` line, not the last line; a
missing `Result:` line or exit 2 is unverified, never a pass. With the block of 2026-11-30 the
counts after the nine commits are 12, 11, 10, 9, 7, 5, 2, 1 and none (12, 11, 9 and none Run,
2026-11-30, on copies; the others computed from the table, not run): after the last, the root
reads `crap ok` (670 functions judged on the copy) and the line is `Result: PASS`, exit 0. A
count that did not fall as the step says is a finding: read the block, do not commit, and clear
it by Step 11's rule or stop.

**Steps 2 to 5 split the four functions of 30 branches or more** (decision 18), one step and one
commit each; from 30 branches no test clears a finding (the crap design, 4.4). The code is
moved, not rewritten: the same checks in the same order, every message's text word for word. The
old function keeps its signature, no exported name changes, and no test file changes: the tests
that run the function today are the proof, and each step names them. Each new function is
written with its interface comment from the Interfaces block. Each step's "Expected" gives
branch counts that were counted on the copy by the crap design's rule (4.2); the floor prints no
count for a function it passes, so what the step reads in the whole check is that the block
names neither the old function nor a new one. Each step's own check comes before the whole
check: `git status --short` names the one file; then `git diff` is read for the two things no
test proves (Review Focus 6): every string literal on a removed line stands on an added line,
word for word; and the calls stand where the sections stood, in the same order. Each step names
the statements that tests were not seen to run before or after the split, so that the reader of
the diff looks at those lines.

- [ ] **Step 2: Split `serve`**

In `fixtures/service/main.go`, `serve` gives the reading of its settings to the type `settings`
and the function `readSettings`, and its handlers to the function `newMux`, each with its
interface comment from the Interfaces block. Expected: `serve` from 30 branches to 16,
`readSettings` 14, `newMux` 3.

- `JOB_SLEEP` stays in `serve`, before the call `s, err := readSettings(env)`: with it set,
  nothing else is read or checked.
- `readSettings` is the run of checks from `SHUTDOWN` to `FAIL_WORK` as it stands in the tree,
  `FAIL_WORK` read last. Each `return err` is now `return settings{}, err`, each
  `return fmt.Errorf(...)` returns `settings{}` before its error, and the function returns the
  `settings` at its end.
- The three handlers move into `newMux` as they stand, and it returns the mux.
- The `failing` closure stays in `serve`, because it reads the two times, `failFrom` and
  `failUntil`, that `serve` writes after it listens; it reads `s.failWork`. `serve` builds its
  server with `Handler: newMux(pod, failing)` and keeps its own test of
  `env("FAIL_AFTER") != ""` where it sets the failing window. The rest of `serve` reads each
  setting from `s`: `s.mode`, `s.startDelay`, `s.serveAfter`, `s.drain`, `s.failAfter`,
  `s.failFor` and `s.addr`.

The tests that run it, unchanged: every test of `fixtures/service/main_test.go` but
`TestExitModeRegistersNoHandler`, directly or through `launch`: `TestWorkAndReadyz`,
`TestWorkFailsWhenAsked`, `TestVersion`, `TestFailsForAWhileAfterItListens`,
`TestJobSleepEndsWithoutListening`, `TestJobSleepZeroEndsWithoutListening`, `TestBadFailAfter`,
`TestBadDurations`, `TestFailAfterNeedsFailFor`, `TestBadSettings`, `TestStartDelay`,
`TestHelperServesOnThenDrains`, `TestDrainNow` and `TestNoReadyChannel`. No test of any package
runs five statements, before or after the split (82 of `serve`'s 87 were run before it): in
`readSettings`, the return after a bad `SERVE_AFTER_TERM` and the default `:8080`; in `serve`,
the return after the listen fails, the return of `case err := <-errc` and the return after
`Shutdown` fails.

**Check:** `git status --short` names `fixtures/service/main.go` alone; `git diff` reads as the
rules above say. Then the check before every commit, and the commit:

```
printf '%s\n' 'Split serve of the test service into the reading of its settings, its handlers and the serving' > WORK/msg-task22a
git add fixtures/service/main.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22a
```

**Check:** the `git diff --cached --name-only` line, between the `git add` and the commit, lists
exactly that path; `git log -1 --format=%s` prints the sentence.

- [ ] **Step 3: Split `decodeError`**

In `internal/config/load.go`, `decodeError` gives each kind of rejection to a method of its own,
`leafRejection`, `unknownKeyRejection` and `wrongTypeRejection`, and the words for a wrong type
to the function `typeProblem`, each with its interface comment from the Interfaces block.
Expected: `decodeError` from 31 branches to 8, `leafRejection` 4, `unknownKeyRejection` 5,
`wrongTypeRejection` 12, `typeProblem` 6.

- The three calls are direct returns, so `decodeError` gains no `if`:
  `return x.leafRejection(le)`, `return x.unknownKeyRejection(line, k[1])` and
  `return x.wrongTypeRejection(line, rest, t[1])`.
- `leafRejection` is the search of `x.entries` for a `leafError` and its fallback, as they
  stand; `unknownKeyRejection` is the search for an unknown key and its fallback, with `k[1]`
  read as `key`; `wrongTypeRejection` is the rest of the wrong-type section, with `t[1]` read as
  `tag`. It calls
  `problem := typeProblem(rest[strings.LastIndex(rest, " into ")+len(" into "):])`.
- `typeProblem` takes the place of the `problem` variable and its `switch`: each case returns
  its text, and the default text, "has the wrong type", is the last return.
- The texts "could not be decoded", "a key appears twice in one map" and "rejected" stay in
  `decodeError`.
- A comment must not put the parameter's name `tag` straight after the word "tag": `dupword`
  names it (Run, 2026-11-30, on a copy).

The tests that run it, through `Load`, unchanged: the rejection cases of `TestLoadRejects` for
the unknown keys and for the map key that is a list, and `TestRejectionTexts`, in
`internal/config/load_test.go`. The package's own tests do not run eight statements, before or
after the split (the tests of other packages were not measured for them): in `decodeError`, both
returns of "could not be decoded", the `if` of "already defined" and its return, and the last
return, "rejected"; the fallback returns of `leafRejection` and of `unknownKeyRejection`; and
the default of `typeProblem`, "has the wrong type".

**Check:** `git status --short` names `internal/config/load.go` alone; `git diff` reads as the
rules above say. Then the check before every commit, and the commit:

```
printf '%s\n' 'Split decodeError into one function for each kind of rejection' > WORK/msg-task22b
git add internal/config/load.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22b
```

**Check:** the `git diff --cached --name-only` line lists exactly that path;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 4: Split `validate`**

In `internal/config/validate.go`, `validate` gives four of its sections to `validateImages`,
`validateHelm`, `validateCommands` and `validateCustom`, each with its interface comment from
the Interfaces block. Expected: `validate` from 36 branches to 19, `validateImages` 9,
`validateHelm` 6, `validateCommands` 6, `validateCustom` 4.

- `validate` makes the calls in the old order, each as `if err := <the call>; err != nil`,
  returning the error:
  1. after the two "exactly one" checks, `validateImages(c.Images, x)`;
  2. inside `if h := d.Helm; h != nil`, `validateHelm(h, x)`;
  3. the loop over the setup commands, which stays in `validate`;
  4. inside `if k := d.Commands; k != nil`, `validateCommands(k, x)`;
  5. the namespace, the selector and the two limits, which stay;
  6. `validateHTTP`, unchanged;
  7. inside `if cu := c.Probe.Custom; cu != nil`, `validateCustom(cu, x)`;
  8. `validateRegistries`, last.
- The four `nil` checks, of `d.Helm`, `d.Commands`, `c.Probe.HTTP` and `c.Probe.Custom`, stay in
  `validate`, as the file does it for `validateHTTP` and `validateRelease`.
- `validateImages` is the making of the sorted names and the loop over them, as they stand, with
  each `c.Images` read as `images`; `validateHelm` the release, the candidate and the loop over
  the previous release and the candidate; `validateCommands` the install, the loop over the
  three lists and the rule that rollback needs deploy; `validateCustom` the image, the command
  and the digest. Each returns `nil` at its end.

The tests that run it, through `Load`, unchanged: in `internal/config/validate_test.go`,
`TestValidateRejects`, `TestValidateAccepts`, `TestVersionBesideAChartPath`, `TestChartPaths`,
`TestPathsAreRelativeToTheFile`, `TestPathsThroughALink`, `TestArchiveThatIsNotAnImage`,
`TestArchiveWithTwoImages`, `TestArchiveThatDoesNotExist`, `TestArchiveWithOneImage` and
`TestCustomImageForms`; and every accepted load in `internal/config/load_test.go`. They run
every statement of the five functions, before and after the split.

**Check:** `git status --short` names `internal/config/validate.go` alone; `git diff` reads as
the rules above say. Then the check before every commit, and the commit:

```
printf '%s\n' 'Split validate into one function each for the images, deploy.helm, deploy.commands and probe.custom' > WORK/msg-task22c
git add internal/config/validate.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22c
```

**Check:** the `git diff --cached --name-only` line lists exactly that path;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 5: Split `ParseLine`**

In `internal/probe/line.go`, `ParseLine` gives its reading of `t`, of `n`, and of `class`, `ms`,
`lag` and `v` to the readers `readT`, `readN` and `readClassMsLagV`, each with its interface
comment from the Interfaces block. Expected: `ParseLine` from 33 branches to 11, `readT` 7,
`readN` 6, `readClassMsLagV` 15.

- `ParseLine` keeps everything up to and including the check of `ok`, and the `bad` closure.
  Then it calls the readers in the order `readT(fields, &obs, written, asked)`,
  `readN(fields, &obs)`, `readClassMsLagV(fields, &obs)`, each as
  `if fault := <the call>; fault != ""`, and returns `bad(fault)` for the first that is not
  empty; after the three it returns the observed `Line` as before.
- Each reader is its section of the old function as it stands, and returns the fault's text or
  `""`: each `return bad(<text>)` in it is now `return <text>`. `readT` and `readN` begin with
  `r, ok := fields["t"]` (for `readN`, `fields["n"]`) and return `""` when `ok` is false. The
  text for `t` still uses `fmt.Sprintf` with `ClockBound`.
- The name `readClassMsLagV` stands: `class`, `ms`, `lag` and `v` were one section.

The tests that run it, unchanged: `TestParseLine`, `TestParseLineFloorOfT`,
`TestParseLineHasMsAndLag` and `TestParseLineFailedCheck`, the calls in
`internal/probe/http_test.go` and `cmd/rollproof/main_test.go`, and the follower in
`internal/probe/follow.go`. The `TestParseLine` tests alone run every statement of the four
functions, before and after the split.

**Check:** `git status --short` names `internal/probe/line.go` alone; `git diff` reads as the
rules above say. Then the check before every commit, and the commit:

```
printf '%s\n' 'Split ParseLine into one reader each for t, for n, and for class, ms, lag and v' > WORK/msg-task22d
git add internal/probe/line.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22d
```

**Check:** the `git diff --cached --name-only` line lists exactly that path;
`git log -1 --format=%s` prints the sentence.

**Steps 6 to 10 have the other nine functions run by tests** (decision 19), one step and one
commit for each package. No test needs a cluster, a container engine or the network: they use
servers in the test's own process on the loopback address, and fake engine scripts:
`internal/cluster`'s `fakeEngine`, and in `internal/images` a script that the test writes. No
test passes `run` a flag it cannot read: `flag.ExitOnError` would end the test binary. Where a
test needs a name that is not there yet (Steps 6, 7 and 9), the tests are written first and do
not compile (`undefined: run`, `undefined: clusterNodes`; not run); then the change, then they
pass. That build failure is not the test's failure: a test with no assertion fails to build in
the same way. Every new test is seen to fail once by one of its assertions (Review Focus 7). So
in every step, once its tests pass and before the commit, for each test function the step lists:
change one expected value in the test, run that test alone, read `--- FAIL` and the changed
value in its message, and undo the change. The command, with the test's name and its package in
place of `TestLoads` and `./fixtures/standin`:

```
go test -race -count=1 -run '^TestLoads$' ./fixtures/standin
```

On the copy each new test passed 20 times with `-race` (Run, 2026-11-30). The changed value that
makes a test fail was tried on a second copy for six of the new tests (Run, 2026-11-30), and for
the others it was not (not run). Every assertion the step lists is in the test.
`go.mod` and `go.sum` do not change: every new import comes from a module the root module
already requires (Run, 2026-11-30, on a copy), and `tidy ok` in the whole check shows it.

Two tests are there for margin: `TestCreateFailsAtAStepAfterKind` (Step 8) and
`TestASignalDuringEachSetUpStep` (Step 10). On the copy, without them `Create` ran 52 of its 61
statements where 50 are needed, and `setUp` 54 of its 65 where 53 are needed; by the crap
design's formula (4.4), one more `if` with one statement brings either finding back (computed,
not run). With them, 55 of 61 and 62 of 65. Each also checks what no test checked before.

**The new code adds no lint finding** (Run, 2026-11-30, on a copy). The first draft of these
tests added seven findings, and these forms avoid them: a struct literal names a promoted field
directly (`corev1.Node{Name: ...}`, not `ObjectMeta: metav1.ObjectMeta{...}`: `modernize`);
`wg.Go(...)` for a goroutine a `sync.WaitGroup` waits for; `strings.SplitSeq` in a `range`; a
row of a table whose literal opens on the brace's line closes on it (`gofumpt`); a listener from
`(&net.ListenConfig{}).Listen` and a server from `httptest`, never `net.Listen` or `http.Get`
(`noctx`); a `Close` or a `Write` whose error is not needed carries
`//nolint:errcheck // <reason>` at the end of its line, as decision 10 asks of every dropped
error, and is not assigned to `_`; nothing is printed with `fmt.Fprint` to a writer other than
`os.Stdout` and `os.Stderr` (`errcheck`). The new code has five such lines: two in Step 6, two
in Step 7 and one in Step 8 (Run, 2026-11-30, on a copy: no `nolintlint` finding, and
`Suppressions in this repo` read 5). Each step that writes one adds a line to
`WORK/suppressions`, `new errcheck <file>: <the reason>`. Two more forms keep two more rules
silent (Run, 2026-11-30, on a second copy, where the other form of each added a finding): a type
assertion is written `v, ok := x.(T)` with `!ok` handled, as on the object that the fake API
server decodes (`forcetypeassert`); and an error that a test expects exactly is read with
`verdict.AsCondition(err)` and the Condition compared, never the error itself with `==` or `!=`
(`errorlint`).

- [ ] **Step 6: `fixtures/standin`: `loads`, and `main`**

Write the tests first, in `fixtures/standin/main_test.go`:

- `TestLoads`: the values `rollproof/fixture=` followed by an absolute path of an archive, and
  `library/orders=b=c.tar`, give exactly two loads, the repository `rollproof/fixture` with that
  path as its archive, and `{repository: "library/orders", archive: "b=c.tar"}`, and a nil
  error, so the cut is at the first `=`; `loads(nil)` gives no loads and nil; each of
  `"fixture.tar"`, `"=fixture.tar"` and `"rollproof/fixture="`, after the good value
  `"a=b.tar"`, gives exactly `bad -load "<value>": want REPOSITORY=ARCHIVE`.
- `TestRunWithCheck`: an `httptest` TLS server that answers 401; `STANDIN_PASSWORD` empty;
  `run(t.Context(), []string{"-check", srv.URL})` returns nil.
- `TestRunRefusesBeforeServing`, three subtests. "no password": `STANDIN_PASSWORD` empty,
  `-load x=y.tar`; the error is exactly `STANDIN_PASSWORD is empty`. "a bad -load":
  `STANDIN_PASSWORD` is `p`, `-load a=b.tar -load fixture.tar`; the error is exactly
  `bad -load "fixture.tar": want REPOSITORY=ARCHIVE`. "a certificate that cannot be read":
  `STANDIN_PASSWORD` is `p`; an archive of one random image (`random.Image(256, 1)`), written
  with `tarball.WriteToFile` as `example.com/rollproof/fixture:latest`; `-listen 127.0.0.1:0`,
  `-cert` and `-key` naming files that do not exist, `-load rollproof/fixture=<the archive>`.
  Through the file's `captureStdout`, unchanged, whose `fn` returns nil and keeps `run`'s error
  in a variable, standard output is exactly `LOAD rollproof/fixture@<the image's digest>` and a
  newline, so the archive was pushed before the certificate was read; the error wraps
  `fs.ErrNotExist` and names the certificate's path.

Then the change, in `fixtures/standin/main.go`. `main` becomes the call of
`run(context.Background(), os.Args[1:])` and the one call of `fatal` when it returns an error,
with the comment "main runs run on the command line after the program's name, and exits 1 with
the error that run returns." `run`, with its interface comment from the Interfaces block, is
`main`'s body as it stands, with these changes and no other:

- the flags are defined on `flags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)`, so each
  `flag.String` and `flag.Var` of the body is `flags.String` and `flags.Var`, and they are read
  by `flags.Parse(args) //nolint:errcheck // with ExitOnError, Parse returns no error`, so a
  flag that cannot be read still exits 2 and `-h` still exits 0;
- each `fatal(err)` is `return err`, and the refusal of the empty password returns its error;
- the `-check` branch is `return check(ctx, ...)`, and the last statement is
  `return http.Serve(...)`;
- each `context.Background()` in the body is `ctx`;
- one new statement, after the plain listener is made, closes it when `run` returns,
  `defer plain.Close() //nolint:errcheck // the process ends when run returns; a close error changes no result`,
  under a comment that says it matters only to a test that calls `run`.

Not run by these tests: the return after the plain listener fails, the return after `loadImages`
fails, the return after the TLS listener fails, the `READY` line and the serving. Each of
`TestLoads`, `TestRunWithCheck` and `TestRunRefusesBeforeServing` is seen to fail once.

**Check:** the check before every commit, and the commit:

```
printf '%s\n' 'Move the body of the stand-in registry into a function that tests call, and test its flags and its refusals' > WORK/msg-task22e
git add fixtures/standin/main.go fixtures/standin/main_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22e
```

**Check:** the `git diff --cached --name-only` line lists exactly those two paths;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 7: `hack/fetchhelm`: `main`, and `printChecksums`**

Write the tests first, in `hack/fetchhelm/main_test.go`, with four helpers:

- `sum(s string) string`: the SHA-256 of `s` in hex.
- `fileServer(t *testing.T, files map[string]string) (string, func() []string)`: an `httptest`
  server that serves the text of each path of `files` and 404 for any other path; it returns its
  URL and a function that gives the paths it was asked for, in order.
- `stdoutOf(t *testing.T, fn func()) string`: runs `fn` with standard output replaced and
  returns what `fn` wrote to it.
- `releaseFiles() map[string]string`: the files of both release hosts that `-print-checksums`
  reads: each Helm archive of both architectures, `/helm-v<version>-linux-<arch>.tar.gz`, whose
  text is its file name, without the leading slash, and a newline, with its `.sha256sum`, whose
  text is `<sum of that text>  <archive>` and a newline; and kubectl's
  `/release/v1.37.0/bin/linux/amd64/kubectl`, whose text is `kubectl` and a newline, with its
  `.sha256`, whose text is the sum of the kubectl text, with no newline.

The tests, each against `fileServer(t, releaseFiles())` or a copy of those files, with its URL
as both hosts:

- `TestRunPrintsTheChecksums`: `run([]string{"-dir", D, "-print-checksums"}, base, base)`, `D` a
  path under `t.TempDir()`, returns nil and prints exactly ten lines: for 3.22.1 and 4.3.2, on
  amd64 and then arm64, `<version> <arch> <sum of the archive's text>` and
  `  published: <that sum>  <archive>`; then `kubectl 1.37.0 amd64 <sum of the kubectl text>`
  and `  published: <that sum>`. `D` is not made.
- `TestPrintChecksumsStopsAtAMissingFile`, three rows, each with one file missing: the published
  checksum `/helm-v4.3.2-linux-amd64.tar.gz.sha256sum`, after which the archives printed are
  `3.22.1 amd64`, `3.22.1 arm64` and `4.3.2 amd64`; kubectl's binary, after the four Helm
  archives; kubectl's `.sha256`, after the four Helm archives and `kubectl 1.37.0 amd64`. In
  each row `printChecksums(base, base)` returns exactly `<base><path>: status 404`, and the
  archives printed are exactly those before the missing file.
- `TestRunRefusesAnArchiveThatIsNotThePinnedOne`: `run([]string{"-dir", D}, base, base)`, with
  archives that are not the pinned ones, returns exactly
  `helm 3.22.1: checksum mismatch: got <sum of the archive's text for runtime.GOARCH>, want <checksums[key{"3.22.1", runtime.GOARCH}]>`,
  and `D`, here `t.TempDir()` itself, holds no entry afterwards.
- `TestRunLeavesPresentBinariesAndChecksKubectl`: it skips when the program pins no Helm for
  `runtime.GOARCH`. Both Helm binaries are in place under `D/<major>/helm`, each text
  `helm <version>` and a newline, each with its `helm.sha256` record, the table's checksum and
  the sum of the binary's text. The output begins `helm 3.22.1: already present` and
  `helm 4.3.2: already present`. On amd64, `run` returns exactly
  `kubectl 1.37.0: checksum mismatch: got <sum of the kubectl text>, want <kubectlSum>`, the
  only path asked for is `/release/v1.37.0/bin/linux/amd64/kubectl`, and `D/kubectl` does not
  exist. On another architecture, `run` returns nil and the output ends with the line
  `kubectl 1.37.0: skipped: it is fetched for linux/amd64 only, and the e2e suite needs it`.

No test runs the program against the real hosts.

Then the change, in `hack/fetchhelm/main.go`. `main` becomes the call of
`run(os.Args[1:], "https://get.helm.sh", "https://dl.k8s.io")`, the error on standard error and
exit 1, with the comment "main runs run on the command line after the program's name, against
the release hosts, and exits 1 with the error that run returns." `run`, with its interface
comment from the Interfaces block, is `main`'s body as it stands: the flags read as in Step 6;
the two hosts, which were constants, now its parameters `base` and `kubectlBase`; the
`-print-checksums` branch is `if *printSums { return printChecksums(base, kubectlBase) }`, with
no `else` (Task 10 gave the variable that name); the fetch, the `if`/`else if` for kubectl and
its skipped line follow it as they stand; and the last `if err != nil { ... }` becomes
`return err`. `printChecksums` does not change.
This step rests on Task 7's form for this file:
`printChecksums(base, kubectlBase string) error`, and `fetch` and `fetchKubectl` with the
parameters they had on 2026-11-30. If one of them takes a `context.Context` all the same, `run`
takes `ctx context.Context` as its first parameter and passes it on, `main` gives it
`context.Background()`, each test gives it `t.Context()`, and the task's report says so (not
tried).

Each of `TestRunPrintsTheChecksums`, `TestPrintChecksumsStopsAtAMissingFile`,
`TestRunRefusesAnArchiveThatIsNotThePinnedOne` and
`TestRunLeavesPresentBinariesAndChecksKubectl` is seen to fail once.

**Check:** the check before every commit, and the commit:

```
printf '%s\n' 'Move the body of fetchhelm into a function that tests call, and test both of its modes against a server in the test' > WORK/msg-task22f
git add hack/fetchhelm/main.go hack/fetchhelm/main_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22f
```

**Check:** the `git diff --cached --name-only` line lists exactly those two paths;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 8: `internal/cluster`: `Create`, `writeRegistryFiles` and `setNamespace`**

No file outside tests changes. Everything is in `internal/cluster/create_test.go`, which has the
build tag `linux`, and goes through the variables the package already lets a test replace
(`replaceKindSeams`) and the helpers it already has (`fakeEngine`, `fakeNode`, `engineCalls`).
The new helpers:

- `kubeconfigText(server, context string) string`: a kubeconfig as kind writes one, with one
  cluster at `server`, one user and one context, all named `context`, which is the current one.
- `readyAPIServer(t *testing.T, nodeNames ...string) (string, func() []string)`: an `httptest`
  API server of a ready cluster. It answers four request paths: `GET /api/v1/nodes`, each node
  of `nodeNames` Ready; `GET /apis/apps/v1/namespaces/kube-system/deployments/coredns`, 2
  replicas, 2 available; `POST /api/v1/namespaces`, which decodes the body, records the
  namespace's name and answers 201 with it; and `GET /version`, `v1.34.11`. Any other path gets
  404. It returns its URL and a function that gives the namespaces created, in order. It is a
  plain HTTP server (`httptest.NewServer`). Each answer is the typed object, with its `Kind` and
  `APIVersion` set, written as JSON under `Content-Type: application/json`; `GET /version`
  answers `version.Info{GitVersion: "v1.34.11"}`.
- `serveRegistryWhenRun(t *testing.T, log string) func() string`: it stands for the registry's
  container. It reads the fake engine's log every 10 ms until the log holds
  `-p 127.0.0.1:PORT:5000 `, the port the engine's run line published; it then listens on that
  port and answers 200 to every request until the test ends. It returns a function that gives
  the port, or `""` before the run.
- `type createFakes struct { spec Spec; engine Engine; log string; port func() string; created func() []string; mu sync.Mutex; written map[string]string }`
  and `newCreateFakes(t *testing.T, engineBody string) *createFakes`: these replace kind's seams
  for the cluster `rollproof-test-unit` until the test ends. `kindCreate` writes
  `kubeconfigText(<the API server's URL>, "kind-"+name)` to the run's folder as `kubeconfig`,
  with mode 0644, so that the mode 0600 a test reads afterwards is `setNamespace`'s;
  `kindListNodes` lists `fakeNode{"rollproof-test-unit-worker", "worker"}` before
  `fakeNode{"rollproof-test-unit-control-plane", "control-plane"}`; `kindDelete` succeeds;
  `writeNodeFile` records each file as `"NODE PATH"` to its text, in `written`. The fake engine
  answers `inspect` with the address `10.89.0.7` on the network `kind`, then runs `engineBody`.
  The Spec's RunDir is `rollproof-test-unit` under `t.TempDir()`, not yet made; it has 1 worker,
  the namespace `app`, a 30 s timeout, one registry `registry.example` with the username `ci`
  and the password `pw`, and the as host `registry.example`. `pullImage` is not replaced: the
  fake engine's `inspect` exits 0, so `pullIfMissing` finds the image held.

A test that counts kind's Delete, or forbids it, puts its own `kindDelete` in place after the
fakes are made: one that counts its calls in `TestCreateFailsAtAStepAfterKind`, and one that
fails the test in `TestCreateRefusesANameWithoutThePrefix`, which uses `replaceKindSeams` alone.
The row of `TestCreateFailsAtAStepAfterKind` whose node file cannot be written puts its own
`writeNodeFile` in place, which returns the row's error.

The tests:

- `TestCreateReturnsTheReadyCluster`: `Create` returns nil, the cluster has a kind provider, and
  `Nodes()` is the control-plane node, then the worker. With its provider and its nodes set
  aside, the Cluster is exactly: Name, RunDir, Kubeconfig `<RunDir>/kubeconfig`, Context
  `kind-rollproof-test-unit`, Engine, PushRegistry `127.0.0.1:PORT` with the port of the
  engine's run line, NodeRegistry `10.89.0.7:5000`, KubernetesVersion `v1.34.11`, NodeImage
  `DefaultNodeImage()` and Workers 1. Each node got
  `/etc/containerd/certs.d/registry.example/hosts.toml` and
  `/etc/containerd/certs.d/rollproof.test/hosts.toml`, each the run registry's text
  `[host."http://10.89.0.7:5000"]` and `  capabilities = ["pull"]`, and no other file. The
  namespaces made are exactly `ProbeNamespace`, then `app`. The kubeconfig's context has the
  namespace `app`. The kubeconfig and the node credentials file have mode 0600. The engine was
  asked to run
  `run -d --name rollproof-test-unit-registry --network kind -p 127.0.0.1:PORT:5000 <DefaultRegistryImage>`.
- `TestCreateRefusesANameWithoutThePrefix`: with the name `other`, `Create` returns exactly
  `verdict.Condition{Code: verdict.InternalError, Text: "refused to remove a cluster whose name does not start with rollproof-"}`.
  A file in the folder named after the cluster stays; the fake engine writes no log, because it
  is never called; kind's Delete is never called.
- `TestCreateFailsAtAStepAfterKind`, three rows. In each, the error is `ClusterFailed`, kind's
  Delete is called twice (for the leftovers and for the clean-up), and the run's folder is gone.
  The registry's container exits 125 after `Error: port is already allocated`: the text begins
  `start the registry: ` and ends `: exit status 125: Error: port is already allocated`. Writing
  a node file fails with `no space left on device`: the text begins
  `write the node settings: node rollproof-test-unit-worker: no space left on device`. The Spec
  names the node image `kindest/node:v1.34.11`, with no digest, and the engine's `image inspect`
  lists `[]`: the text begins
  `read the versions: the engine lists no digest for the node image`.
- `TestWriteRegistryFiles`: the entries are `registry.example`, with a CA whose text is
  `CORP CA` and a newline and the mirror `mirror.corp.example/registry-example`, and `docker.io`
  and `quay.io`, with credentials only; the as hosts are `docker.io` and `ghcr.io`; the run's
  registry is `10.89.0.5:5000`; the node is `rollproof-test-unit-worker`. Subtest "every file in
  order": the paths written are exactly, in order,
  `/etc/containerd/certs.d/registry.example/ca.pem`,
  `/etc/containerd/certs.d/registry.example/hosts.toml`,
  `/etc/containerd/certs.d/docker.io/hosts.toml` and
  `/etc/containerd/certs.d/ghcr.io/hosts.toml`; their texts are the CA's;
  `server = "https://mirror.corp.example/registry-example"` and
  `ca = "/etc/containerd/certs.d/registry.example/ca.pem"`; and the run registry's text,
  `[host."http://10.89.0.5:5000"]` and `  capabilities = ["pull"]`, twice. `quay.io` gets no
  file, and every file goes to the given node. The expected texts are literals, not calls to
  `HostSettings`. Two subtests, "a file that cannot be written: <path>", fail at the CA and at
  `docker.io`'s `hosts.toml`: the writer's error comes back (`errors.Is`), and nothing is
  written after it.
- `TestSetNamespace`: from
  `kubeconfigText("https://127.0.0.1:6443", "kind-rollproof-test-unit")`, written with mode
  0644, `setNamespace(path, "app")` returns `kind-rollproof-test-unit` and nil; read again with
  `clientcmd.LoadFromFile`, that context has the namespace `app` on the cluster
  `kind-rollproof-test-unit`, and the file has mode 0600. For a missing file the error wraps
  `fs.ErrNotExist`. For a kubeconfig whose `current-context` is `gone`, which names no context,
  the error is exactly `the kubeconfig has no current context`.

Three things this step must keep, each `Run, 2026-11-30, on a copy`. The fake API server decodes
the body of a namespace's create with the client's own scheme
(`scheme.Codecs.UniversalDeserializer()`), because the client sends it as protobuf and a JSON
decoder fails on it. No new test's name is the name of a test in the file behind `cluster`
(`TestRefusesANameWithoutThePrefix` is taken). A port that another process takes between the
engine's run line and the test's listen fails the test at the wait for the registry, and cannot
make it pass (the program has the same gap); no retry rule is written for it: a `test` line that
reads `FAIL` is a failed check here as everywhere in this plan, and the task reports it.

Each of `TestCreateReturnsTheReadyCluster`, `TestCreateRefusesANameWithoutThePrefix`,
`TestCreateFailsAtAStepAfterKind`, `TestWriteRegistryFiles` and `TestSetNamespace` is seen to
fail once.

**Check:** the check before every commit, and the commit:

```
printf '%s\n' 'Test Create, the registry files of a node and the namespace of the kubeconfig without a cluster' > WORK/msg-task22g
git add internal/cluster/create_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22g
```

**Check:** the `git diff --cached --name-only` line lists exactly that path;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 9: `internal/images`: `Store`**

Write the tests first, in a new file `internal/images/store_test.go` whose first line is
`//go:build linux`. Its helpers, beside `archiveRegistry`, `archiveOf` and `status`, which the
package's `archive_test.go` already has:

- `replaceNodes(t *testing.T, nodeNames []string, fails func(node string, args []string) bool) func() []string`:
  it replaces `clusterNodes` and `clusterExec` until the test ends, so that `Store` sees a
  cluster whose nodes are `nodeNames`, the control-plane node first, and records each command
  run in a node as `"NODE ARGS"`. A command for which `fails` reports true fails, as a full disk
  does, with the output `pulling`, then `fatal: no space left on device`, and the error
  `exit status 1`. It returns a function that gives the commands, in order.
- `probeBinary(t *testing.T) string`: writes a file that stands for the tool's binary and
  returns its path.
- `digestOf(t *testing.T, binary, file string) string`: the digest of the probe's image built
  from `binary`, or of the one image of the archive at `file` when `binary` is empty.

Its names do not clash with those of the tagged `images_test.go`. The tests, with the nodes
`rollproof-x-control-plane` and `rollproof-x-worker`:

- `TestStorePullsEachImageOnEveryNode`: two archive entries of one image each, `orders`, and
  `db` with the as name `registry.example:5000/team/db`. `Store` returns exactly the probe as
  `rollproof.test/rollproof` with the digest of the probe's image, `orders` as
  `rollproof.test/orders` and `db` as `registry.example:5000/team/db`, each with its archive's
  digest. The probe's manifest is in the run's registry by digest: a `GET` of
  `/v2/rollproof/manifests/<digest>` answers 200. The commands are exactly, in order, each
  `<node> crictl pull <reference>`: the control-plane node pulls the probe's image; then both
  nodes, the control-plane node first, pull `db`; then both pull `orders`.
- `TestStoreFailures`, six rows. Each asserts `ClusterFailed`, the text, the number of commands
  run in nodes, and a zero `Stored`. The probe's binary is missing: exactly
  `the probe's image: stat <path>: no such file or directory`, no command. The run's registry
  answers 403 to every request: the text begins `the probe's image: `, no command. The
  control-plane node cannot pull the probe's image: the text begins
  `rollproof-x-control-plane could not pull rollproof.test/rollproof@` and ends
  `: fatal: no space left on device`, one command. An archive holds two images: exactly
  `images.orders: the archive holds more than one image`, one command. A local image
  `orders:candidate` that the engine cannot save, the engine a script that the test writes,
  which prints `Error: no such image: orders:candidate` and exits 1; in this row the Cluster's
  `RunDir` is `t.TempDir()` and its `Engine` is `cluster.Engine{Binary: <the script>}`: exactly
  `images.orders: the engine could not save orders:candidate: Error: no such image: orders:candidate`,
  one command. A worker cannot pull an entry: the text begins
  `rollproof-x-worker could not pull rollproof.test/orders@` and ends
  `: fatal: no space left on device`, three commands.

Then the change, in `internal/images/images.go`, exactly this and no other. The two package
variables, with their interface comment from the Interfaces block, before the type `Stored`:

```
var (
	clusterNodes = (*cluster.Cluster).Nodes
	clusterExec  = (*cluster.Cluster).Exec
)
```

Inside `Store`, after `s := Stored{...}`, the calls go through them at the two places that
called `c.Nodes()` and `c.Exec`:

```
	exec := func(ctx context.Context, node string, args ...string) ([]byte, error) {
		return clusterExec(c, ctx, node, args...)
	}
	if err := pull(ctx, exec, clusterNodes(c)[0], s.Probe.Ref(), timeout); err != nil {
	...
		for _, node := range clusterNodes(c) {
			if err := pull(ctx, exec, node, ref.Ref(), timeout); err != nil {
```

`Store`'s signature does not change, and it keeps its 9 branches. Each of
`TestStorePullsEachImageOnEveryNode` and `TestStoreFailures` is seen to fail once.

**Check:** the check before every commit, and the commit:

```
printf '%s\n' 'Test Store without a cluster, through two variables that a test replaces' > WORK/msg-task22h
git add internal/images/images.go internal/images/store_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22h
```

**Check:** the `git diff --cached --name-only` line lists exactly those two paths;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 10: `internal/run`: `setUp`**

No file outside tests changes. In `internal/run/run_test.go`, two rows join the table of
`TestEachBeforeFailure`, each with its comment:

- after the row `store`, the row `deployer`, with the comment
  `// The command's Deployer returns no error today; the run places one as it places any step's.`:
  `w.cluster.deployerErr = verdict.Condition{Code: verdict.ClusterFailed, Text: "the command runner could not be made"}`;
  the code `cluster-failed`; the calls, in order, `load`, `check`, `create`, `store`,
  `deployer`, `end-commands` and `delete`;
- after the row `setup fails`, the row `watcher`, with the comment
  `// watch.Start's errors are plain, so the run reads one as its own fault.`:
  `w.cluster.watcherErr = errors.New("follow the deployments: the server could not find the requested resource")`;
  the code `internal-error`; the calls, in order, the set-up's seven, `load` to `setup`, then
  `watcher`, `end-commands` and `delete`.

And a new test, `TestASignalDuringEachSetUpStep`, with eight rows of a step and its next step:
`load` and `check`, `check` and `create`, `create` and `store`, `store` and `deployer`,
`deployer` and `fetch`, `fetch` and `setup`, `watcher` and `install`, `target` and `probe`. In
each row a hook on the step, through the hooks the test world already has, cancels the run's
context while the step runs, and the step then succeeds. Each row asserts exit 2, the reasons
exactly `interrupted` alone, that the step was called, and that neither the next step nor
`delete` was called.

`TestEachBeforeFailure`, with an expected value changed in each new row in turn, and
`TestASignalDuringEachSetUpStep` are each seen to fail once.

**Check:** the check before every commit, and the commit:

```
printf '%s\n' 'Test the failures of the Deployer and the Watcher in the set-up, and a signal during each of its steps' > WORK/msg-task22i
git add internal/run/run_test.go
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22i
```

**Check:** the `git diff --cached --name-only` line lists exactly that path;
`git log -1 --format=%s` prints the sentence.

- [ ] **Step 11: A finding the table does not name**

Only when the block names a function that the table does not, or a function that a step of this
task made (decision 20):

- When tests alone clear it, with no change to a file that is not a test file, write them by the
  rules of Steps 6 to 10: in the commit of that package's step when that step is one of Steps 6
  to 10 and its commit is not yet made; else in a commit of its own after Step 10, in the form
  of Step 10's, with the message file `WORK/msg-task22j`, then `k`, and so on, each a sentence
  of the form "Test <function> ...". No commit already made is changed. Name the finding and the
  tests in the task's report.
- When it needs a change outside test files (it has 30 branches or more, or it is a `main` that
  no test can call, or no test can reach it), or it could only be suppressed: stop, change
  nothing more, and ask, in these words or plainer: "`crap` names <the block's line>. Tests
  alone do not clear it; I tried <what was tried>. It needs <the change outside test files, or a
  suppression with its reason>. How do you rule?" The maintainer rules. No finding of `crap` is
  suppressed without that ruling; a suppression that is ruled is `//nolint:crap // <reason>` at
  the end of the `func` line (the crap design, 5.3), and it gets a line in `WORK/suppressions`.

**State while it waits:** the step's changes are in the working tree, and nothing of them is
committed.

- [ ] **Step 12: The first `PASS`**

After the last commit:

```
go tool floor check
```

**Check:** exit 0; all seven checks read `ok` in the root and in `proofs`; the root's `crap`
line gives the functions judged (670 on the copy), and `proofs`' reads
`0 functions judged, <n> exempt`, with `<n>` the number in the section's entry (354 on
2026-11-30); the section `Not verified, allowed by floor.json` holds its one entry;
`Suppressions in this repo` names the count that Task 21 recorded in `WORK/suppressions`, plus
the five of this task's new code (decision 10), plus one for each suppression the maintainer
ruled in Step 11; `WORK/suppressions` holds a line that begins with `new` for each of the five;
the output has no section `Not verified on this host`; the `Result:` line reads `Result: PASS`.
Read the `Result:` line, not the last line. A `FAIL`, a `not run`, a missing `Result:` line or
exit 2 is a finding, never a pass. Write `crap <the count of Step 1> -> 0` to `WORK/counts`. The
task's report names the functions under `proofs`, with the number the run printed, as not
verified by `crap`.

**Not verified.** No test behind `cluster`, `e2e` or `mirror` was run, so the default values of
the two variables of Step 9 are compiled and never run by the floor. The branch of
`TestRunLeavesPresentBinariesAndChecksKubectl` for a host that is not amd64 has not run. The
statements-run figures of functions that pass are a measurement of 2026-11-30 on a copy, since
the floor prints none for a function it passes.

**Done when:** the block of `crap` is gone, every line of `WORK/crap-start` has its commit or
its ruling, no lint count moved, no suppression was added but the five of decision 10 and any
that the maintainer ruled, and `go tool floor check` ends `Result: PASS`, exit 0. **What lost:**
see decisions 18 to 20.
