# rollproof: the quality floor — Implementation Plan

> **For the implementer:** work through the task files in order, one task at a time, and have
> each task reviewed before the next starts. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Adopt gofloor 0.2.0 as rollproof's quality floor, whose `go tool floor check` runs
seven checks, `crap` the last: pin it as a tool, name the toolchain
`go1.27.4` and raise the two dependencies the vulnerability scan names, write the files `init`
writes, exempt `proofs` from `crap` in `floor.json` with a reason, take the one mechanical commit
`fix` makes, fix the data race the floor found, clear the 661 findings in 18 rules, clear the
findings of `crap` in the root module (13 on 2026-11-30, Run), make `go tool floor check` end
`Result: PASS` five times in a row, put
the floor's job on every pull request in place of the unit tests and the four vets, and record
what the adoption measured, with the design's amendment waiting for the maintainer's word.

**Architecture:** No new software is built. The adoption is order and proof: the module files
first, then the files `init` writes, then `fix`, then the race, then one task per rule, with
`ineffassign` and `wastedassign` paired, from the
mechanical to the judgement to `errcheck`, then `crap`, the seventh and last of the floor's
checks, because the fixes before it add branches and `crap` counts them, then five green runs,
then the workflows and the documents.
The plan runs step 2's raises in Task 1, before step 1's `init` in Task 2, because
the first check needs the raises and `init`'s files do not. So Task 1
implements 13.2's step 1 pin and its step 2, and Task 2 implements step 1's `init`. Nothing is
pushed until the fifth
`PASS`; the first push carries the green tree and both workflows, and one pull request. Each
task ends with its files staged by path and its message file written; the commit command is the
one in the Global Constraints.

**Tech Stack:** As built. Go 1.27.4, the module's toolchain; gofloor 0.2.0, pinned as a tool;
golangci-lint 2.15.0 and govulncheck 1.10.0, which gofloor builds (Read, 2026-11-29, gofloor's
ledger); GitHub Actions on `ubuntu-latest` for `floor.yml` and on `ubuntu-24.04` for
`rollproof-unit.yml`; Python 3 with PyYAML 6.0.3 for the YAML parses (Run, 2026-11-29); bash and
fish for every command a person types.

**Spec:** `docs/specs/2026-11-13-rollproof-design.md`, section 13 (the build order; Task 25 adds the
quality floor's paragraph) and section 14 point 34. gofloor's spec,
`2026-11-18-gofloor-design.md`, sections 4 to
10 and 13.2, holds the tool's rules; a citation of the form "(5, rule 4)", "(8, mechanic 2)" or
"13.2" is gofloor's. gofloor's `crap` design, `2026-11-29-crap-check-design.md`, holds the rule of
the check `crap`, its suppression, its exemption and its output; a citation of the form "the crap
design, 4.2" is that design's. gofloor's two documents are read as released at `v0.2.0`, where
rules 1 to 13 of the spec's section 5 keep their numbers and rule 14 is `crap`'s (Read,
2026-11-30). Where the three documents are silent, this plan's decisions below stand.

## Global Constraints

Every task's requirements include these.

- **The publication rule** (point 34, verbatim): "Nothing published may name the incubating
  repository, quote its decision log or cite its research files. Generic mentions of the host
  repository and of its rule files by name may stay." This plan's files are published, so they
  follow it from their first commit, as does every file a task writes.
- **No local path, model, agent, session identifier or working paper** appears in a committed
  file. `WORK` is a folder outside the repository that the tasks make; give it no absolute path.
  The names of the files `init` writes, `AGENTS.md` and `CLAUDE.md`, are paths gofloor's
  section 10 requires, not a model's or an agent's name.
- **Commands behave the same in bash and in fish:** no unquoted glob, no `VAR=value command`
  (write `env VAR=value command`), no `$(...)`. The `run:` blocks of workflows are bash and may
  use bash's forms.
- **Git.** Every git command runs on its own: never inside a compound command, a pipe or a
  redirection. Stage the paths a task names, never `git add -A` or `git add .`. No branch is
  deleted and no history is rewritten.
- **Verification fails closed.** A check that dies, returns nothing, is skipped or exits 2 is
  unverified, never a pass. A task reports its unverified checks by name.
- **A named gap** (gofloor's spec, 5.1) is unverified too, even when the run exits 0: a line
  that reads `gap`, or an output that lists `Not verified on this host`, is not a pass.
- **What `floor.json` exempts is not verified, and every report says so.** From Task 2 on, every
  run of `check` prints the section `Not verified, allowed by floor.json` with one entry:
  `crap: <n> functions in proofs are exempt`, its reason, and what is left unchecked (gofloor's
  spec, 6.4; the crap design, 5.4; 354 functions on 2026-11-30, Run). The entry does not change the
  `Result:` line, and a run that prints that entry alone can be a pass of the checks that ran. It
  is not a pass of `crap` for those functions: a task's report that quotes a whole check,
  `record.md` and the pull request's description each name them as not verified by `crap`. A
  second entry in that section, or an entry for another folder, is a finding: stop and report it
  (decision 16).
- **A finding that one tag set shows and another does not** may be an artifact of which files
  the tag set compiles. Before a task changes a declaration's signature or removes it, grep its
  uses under the floor's four tag sets (`none`, `cluster`, `e2e`, `mirror`:
  `go vet -tags e2e ./...` and the like); where the use is under a tag the finding's set did not
  compile, suppress with that reason and change nothing.
- **The floor's settings are the profile and one exemption.** The profile stays `standard`.
  `floor.json` holds one setting, the exemption of `proofs` from `crap` with its reason (decision
  15), which Task 2 writes; no other task creates or changes `floor.json`. `strict` was run once
  for evidence on 2026-11-29 in the measurement copy (`measurements.md`, "The profile") and is not
  adopted.
- **A suppression** is `//nolint:<rule> // <reason>` at the end of the line it is for, never on
  a line of its own; it names rules of this floor only; one that matches nothing, or that a
  linter would apply to the next line, is a finding (gofloor's spec, 7, rule 6). A `go vet`
  finding cannot be suppressed.
- **A test is never deleted to get to green.**
- **`AGENTS.md`'s "make it pass" holds per commit from Task 22's last commit on,** which is the
first tree where `go tool floor check` ends `Result: PASS`. Until then a task's floor line is the
one its file states: for a rule task, "my rule's count is zero and no other count moved beyond
what the task wrote to `WORK/counts`".
- **Code comments cite gofloor's spec by section, rule, mechanic, point or bullet, never by
  line.** A sentence that tells what the code does names the lines or the calls it means.
- **Commits.** One plain sentence that says what changed. No `Co-Authored-By` trailer, no
  "Generated with" line, no session link, whatever a harness reminder asks. The command is:
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-<name>`,
  where `<name>` is the file the step names — `msg-taskN` for a task of one commit,
  `msg-task2a`, `msg-task2b` and `msg-task2c` for Task 2, `msg-task22a` to `msg-task22i` for Task
  22 (and `msg-task22j` on, for a commit of its Step 11), `msg-task25` and `msg-task25b` for Task
  25, `msg-plan` for the plan.
- **Nothing leaves the machine without the maintainer's word.** No push, no pull request and no
  hosted run before Task 25's second stop. The downloads of the adoption have Task 1's stop.
- **Placeholders.** `WORK` is a folder outside the repository that the tasks make. `DATE` is the
  day a task runs. `FILE` is the path the block names, one at a time (Task 19). `RUN` is the
  run's ID in Task 25's `gh` commands, each log to its own file. `N1` and `N2` are the two
  numbers the `lint` lines print (Task 3); `END` is the end field of the first line of `WORK/passes`
  (Task 23). In any command, text between angle brackets is a placeholder that the worker replaces
  before running it: in a `git add` line, the list of paths the brackets describe, written out in
  one command; in `go test ./<its package> -run <that test>` (Task 11), the package's path and the
  test's name; in `WORK/msg-<name>`, the message file's name.
- **British spelling**, as the rest of the repository writes it. Linux only; Apache-2.0.

## Review Focus

The design implies these and names no check for them. Each has its check in the task that owns it.

1. **A reactor added while a client call runs** (the race), in any test, not only the one that
showed: Task 4's scan and Task 23's five runs.
2. **A suppression that silences nothing, or another line than the one it is for:** Task 21 Step
4's `go tool floor check` prints no `nolintlint` block, and Task 21 Step 5's list agrees with
`Suppressions in this repo` name by name; Task 23's first run repeats the check.
3. **A check that could not run, read as a pass:** each rule task's whole check is read against the
`Result:` line its file states (`Result: FAIL (lint, crap)` through Task 20, and
`Result: FAIL (crap)` at Task 21's Step 4), and Task 22 Step 12, Task 23 Step 1 and Task 25 Step 3
name `Result: PASS`; exit 2, a missing `Result:` line and a check that did not run are unverified
(Task 21 Step 4, Global Constraints).
4. **A formatting commit that carries a change:** Task 3's `gofmt -l` and the rule that `fix` is
the only command that wrote.
5. **A `musttag` fix that renames a wire field:** the JSON keys before and after are compared on
the golden files the suite already pins (Task 11), or a test is added where none pins them.
6. **A split that changes what the code does: the order of the rejections, a message's text:**
Task 22, Steps 2 to 5: the reading of `git diff` (every string literal of a removed line on an
added line, the calls in the order of the sections), and the tests that run each function,
unchanged.
7. **A test that runs statements and checks nothing, which clears a finding of `crap` and proves
nothing** (the crap design, 4.6): Task 22, Steps 6 to 10: every new test is seen to fail once,
and every assertion the step lists is in the test.

## What this plan does, and what it leaves

| Part | In this plan | Left for a later design |
|---|---|---|
| The quality floor (new) | Tasks 1 to 24: the pin, the module files, `init`'s files, `floor.json`, `fix`, the race, the 18 rules, `crap`, five green runs, the workflows | Nothing |
| The quality floor, its record and its documents | Task 25: the pages, the design's amendment, the record's finish, the push and the pull request | The merge; making `floor` a required check, which is the repository's setting; the first release |
| After | Nothing | The first release, the fixture series and the automation of kind's updates (step 7's second design), which follows the floor |

**Done when:** `go tool floor check` ends `Result: PASS` five times in a row; `floor.yml` runs
on every pull request; the design carries the quality floor's paragraph and its sentence; and
`record.md` holds what the adoption measured.

**Not this plan's:** making the `floor` job a required check before a merge is a setting of the
repository, the maintainer's alone; gofloor cannot make it (gofloor's README, "CI"). The pull
request is open and green; its merge is the maintainer's alone, and this plan ends there.

## Decisions made in this plan

The design left these open or silent. Each is the smaller choice. The maintainer reviews them
with the plan; the ones marked **public** change something a user sees or depends on.

1. **One branch, one pull request, pushed when green.** This plan's commit and the adoption's
commits sit on `gofloor-adoption`; nothing is pushed until `go tool floor check` ends
`Result: PASS` five times in a row; the first push carries the green tree and both workflows.
What lost: a pull request of the workflow's own, which would need a second merge and a second
word; and early runs of a red job on every push, which show nothing but the red the tasks
already know.
2. **`toolchain go1.27.4`, written in Task 1's commit with the pin.** Why: go1.27.3 cannot reach
green: `GO-2026-6859` is past grace in the standard library at go1.27.3, and its fix is
`go get toolchain@go1.27.4`. What lost: go1.27.3, the Go on this machine; and a commit of its
own after a first check, which would download go1.27.0 on the way.
3. **The raises are `golang.org/x/net v0.60.0` and `github.com/klauspost/compress v1.20.2`, then
`go mod tidy` in both modules; the rest is Dependabot's.** Why: the maintainer's rule is to
raise a dependency only where the run names it. What lost: `golang.org/x/net v0.62.0`, which
`strict` would ask for and `standard` does not.
4. **`floor.yml` is committed byte for byte.** Why: a later reader can hold it against a fresh
`init`, and an upgrade is a diff. What lost: `runs-on: ubuntu-24.04`, which would satisfy the
design's rule on `ubuntu-latest` at the price of that check; the design gets the exception
instead (decision 11).
5. **`rollproof-unit.yml` keeps its name, its `name` and its job `unit`, and loses the three
steps the floor covers; the four build steps stay, as do `go-version: "1.27"` and the cache
line.** Why: the smallest diff, and a required-check setting on `unit`, if one exists, keeps
working. What lost: a rename to what the file now does; and `go-version-file: go.mod`, which
would tie the binaries' Go to the `toolchain` line.
6. **`dependabot.yml` gains a second `gomod` entry for `/proofs`, in a commit of its own after
the files as `init` wrote them.** Why: the weekly scan checks both modules, and without the
entry nobody proposes the fix for `proofs`. What lost: the file exactly as `init` wrote it,
which leaves `proofs` to be raised by hand.
7. **The race is fixed in the test, before the lint rules.** The reactor is installed before
`Start` and passes through until an `atomic.Bool` is set after `Start` returns; Task 4 shows the
race first and runs 1000 clean iterations after. Why: every later task's `test` line must mean
something. What lost: changing `Pod` to make `Stop` wait, which would change what the production
code does for a test's sake.
8. **One task and one commit per rule, in the order mechanical, judgement, `errcheck`.** The one
paired task is `ineffassign` and `wastedassign`, whose findings sit on the same two lines, so
one edit clears both; the record attributes both counts. Why: mechanical first, judgement next,
the largest and least mechanical last; a later rule's signature change can move an earlier
count. What lost: the order by count; and, for Task 16, one commit per rule: the two counts move
together and cannot be bisected. `crap` is one task with nine commits: one for each function
that is split, because a split changes production code and is read alone, and one for each
package whose functions tests now run, because the tests of a package share their helpers. What
lost, for `crap`: one commit for the whole task, which would put four splits and five packages'
tests into one diff.
9. **The count is a check and the list is the authority.** A rule task starts with
`go tool floor check lint`, reads the rule's block, fixes every finding the block lists, and
writes the number it saw to the record; it stops only for a finding of a shape the task does not
name. Why: the table's numbers are one day's. What lost: trusting the table, which a later
rule's signature change can move. It holds for `crap` too: Task 22 reads the check's block, and
the thirteen of 2026-11-30 are the expectation.
10. **A dropped error is handled, or suppressed with `//nolint:errcheck // <reason>`; `_ =` is
not used for a finding of `errcheck`.** Why: handle where one is dropped; suppress with a reason
only where handling would change what the code does, and only a `//nolint` is counted, so the
count per rule that 13.2 asks for is honest. gofloor's own tree drops cleanup errors with `_ =`
in about twenty lines outside its tests and carries two `//nolint` suppressions (Read,
2026-11-29). **The maintainer may overturn this one.** What lost: `_ =`, which is shorter and
quieter and leaves the rule's count at zero; the alternative's cost is that the count per rule
would no longer say what was suppressed. A handled error adds a branch to its function, and
`crap` counts it (the crap design, 4.2); Task 22 clears what that adds. The rule holds for the code
this adoption writes as for the 189 findings. Task 22's new code drops five errors, and each carries
`//nolint:errcheck // <reason>`: `flags.Parse` under `flag.ExitOnError`, which returns no error, in
two programs; the `Close` of a listener when the function that made it returns; and, in two tests, a
`Write` and a `Close` whose failure changes no assertion (Run, 2026-11-30, on a copy: no lint
finding, `Suppressions in this repo: 5` and, in the root, `crap ok`). The tree's own lines that
assign a call's error to `_`, more than twenty outside its test files on 2026-11-30 (Run), are no
finding of `errcheck` and stay as they are. If the maintainer overturns this decision, the five are
written `_ =` as those lines are, which was tried too (Run, 2026-11-30, on a copy: no lint finding).
11. **The design's rule on `ubuntu-latest` gains an exception for `floor.yml`.** Its job runs no
Helm and no container engine, so the image's versions do not reach it. Why: decision 4. What
lost: `runs-on: ubuntu-24.04` in `floor.yml`.
12. **The measurements live in this plan's folder:** `measurements.md` now, and `record.md`,
written by Task 23 and finished by Task 25. Why: the proofs settle open points of section 14,
and the adoption is none. What lost: a record under `docs/proofs/` in the form of its README,
which would need a point of its own in the design.
13. **This document commits nothing but the plan; Task 1's Step 0 commits it when
`git status --porcelain` lists paths under the plan's folder and nothing else, whether the folder is
tracked or not, and each task's last step gives its own commit command.** Why: the plan is one
commit, and each task's files are its own. What lost: a plan that commits itself, which would put
its text in the same commit as the first code change.
14. **The documents change after the code is green (Task 25), and the design's amendment waits
for the maintainer's word; every sentence the plan replaces is quoted in the two sections
below.** Why: a document that describes what is not yet true is worse than one that waits. What
lost: amending the design first, which would describe a state the code has not reached.
15. **`floor.json` exempts `proofs` from `crap`, with the reason "Programs run by hand against a
cluster."; Task 2 writes it, in a commit of its own.** **The maintainer may keep or overturn this
one.** Why: `crap` refuses 125 of the 354 functions under `proofs` (Run, 2026-11-30), because the
proofs are programs that a person runs against a cluster and no test runs them; gofloor's `crap`
design gives this exemption, with this reason, as rollproof's own example (the crap design, 5.4).
What lost: `crap` on every function under `proofs`, those written later included, because an
exempt folder takes in every new function with no change to `floor.json` (the crap design, 5.4);
and the alternative of 125 suppressions, which would say the same reason 125 times.
16. **A run that prints the one entry of decision 15 under "Not verified, allowed by floor.json"
can be a `PASS`, and what the entry leaves unchecked is reported as not verified, never counted
as checked.** **The maintainer may keep or overturn this one.** Why: with the exemption every run
prints the section, so a rule that read any "Not verified" as "not a pass" could never be met
again; the two headings are different things in gofloor's output, the host's gap and the
repository's own setting (gofloor's spec, 6.4). What lost: a fail-closed rule with no exception.
17. **`crap` is cleared last, in Task 22, and a rule task whose fix raises `crap`'s count records
the count and goes on.** **The maintainer may keep or overturn this one.** Why: a handled error,
a checked type assertion and a new `case` each add a branch (the crap design, 4.2); of the root's
lint findings in files that are not test files and that the floor's build compiles, which are the
files `crap` judges (the crap design, 4.1), 71 are `errcheck`'s, 12 `forcetypeassert`'s and 5
`exhaustive`'s (Run, 2026-11-30), so thirteen is the count before those tasks and can be higher
after them. What lost: clearing each new finding in the task that made
it, which would put a test for one rule into another rule's commit; and knowing the count before
the work starts: the floor prints no list of how near a passing function is to its limit (the
crap design, section 11).
18. **The four functions of 30 branches or more are split along their own sections, under the
tests that already run them, each in a commit of its own; none is suppressed.** **The maintainer
may keep or overturn this one.** Why: from 30 branches no test clears a finding (the crap design,
4.4), so it is a split or a suppression; each of the four is a run of checks or of sections in a
fixed order with early returns, which cuts where its own blank lines are; on a copy the splits
cleared all four with no test changed, no exported name changed and no lint finding added (Run,
2026-11-30); and gofloor split its own five and suppressed none (the crap design, section 8).
What lost: four suppressions, each of which would have to say why a function of 30 to 36
branches is right as it is; leaving alone 297 added and 182 removed lines (Run, 2026-11-30, on a
copy) in the configuration's validator, its decode errors, the probe's line parser and the test
service; a proof by test for thirteen moved statements that tests were not seen to run before or
after the split (five of `serve`'s, measured with every package's tests; eight of `decodeError`'s,
measured with its own package's), for which the reading of the diff vouches alone; and a better name
than `readClassMsLagV`.
19. **The other nine functions are run by tests that need no cluster, no container engine and no
network: six by tests alone; the two programs whose `main` no test could call give their bodies
to a function `run`; and `Store` reaches the cluster's nodes through two package variables that a
test replaces. None is suppressed.** **The maintainer may keep or overturn this one.** Why: tests
that run the function are the first thing `crap` asks for; moving `main`'s body is what gofloor
did with its own (the crap design, section 8); the two variables follow the ones
`internal/cluster` already has for kind's calls; and on a copy this cleared all nine and, with
decision 18's splits, every finding of `crap`, with no function suppressed and no lint finding added
(Run, 2026-11-30). What lost: one suppression of `Store` with the reason that only a cluster runs
it, which costs one line and leaves the order of its pulls and the texts of its failures checked
only by the test behind `cluster`; leaving production code as it is, where three files now change
for the tests' sake (71 added and 44 removed lines; Run, 2026-11-30, on a copy); 994 lines of test
code to keep working, among them a stand-in for the API server that follows the client's request
paths, so that an upgrade of the client that asks for one more path fails these tests until the
stand-in answers it; the least set of tests that passes, about 130 lines shorter (counted on the
same copy), which leaves `Create` and `setUp` one `if` from their findings; and reading the flags
with `flag.ContinueOnError`, which would let a test pass a bad flag and would change what `-h` exits
with unless one more branch handles it.
20. **Task 22 clears what the check names. A function of its table that the block no longer
names is left as it is; a finding the table does not name is cleared in the task when tests
alone clear it, and stops the task for the maintainer when it needs a change outside test files
or a suppression.** **The maintainer may keep or overturn this one.** Why: every change outside
test files in Task 22 was tried on a copy before this plan gave it, and one that was not tried is
not the implementer's to design alone; the count can be higher than thirteen (decision 17). What
lost: a task that never stops; and splitting a function that the fixes before Task 22 brought
under 30 branches.

## What writing this plan found in the spec

None blocks the plan; each has the smaller choice below or the ruling that the maintainer gave.

1. **gofloor's 13.1, 13.2 and 13.3 still describe rollproof hosted in another repository.** The
amendment list below carries the new text; nothing in gofloor changes here.
2. **The design's section 13 is incubation text.** Its "During incubation" third bullet was true
of the incubation and stays; the state after graduation is a paragraph below.
3. **All fifteen `unused` findings are artifacts of which files a tag set compiles, and none is
dead code.** `e2e/commands_test.go`, `e2e/custom_test.go` and `e2e/fixtures_test.go` build only
under the `e2e` tag and call `readTransitions`, `readRecord`, `readConsole` and the methods
`record.window`, `record.transition` and `record.workload`; `e2e/harness_test.go` builds under
`e2e` or `mirror`; `e2e/config_test.go` has no build line and its field `keepsCluster` is set in
`e2e/fixtures_test.go`; `hack/action/action_cluster_test.go` builds only under the `cluster` tag
and reads `toolStopLine` (Run and Read, 2026-11-29). Task 18 suppresses the fifteen and deletes
nothing. This is a candidate for gofloor's next release: `unused` should report a declaration
only when every tag set does.
4. **`proofs/p19-proxy/main.go`'s dead `err` assignment is both `ineffassign`/`wastedassign` and
staticcheck's `SA4006`.** Task 16 clears it, so Task 19's `staticcheck` count is one lower than
the table's 10.
5. **The floor's `test` seed is computed from the code.** Five runs on one tree give the same
order; a change to the code changes the order. The order is fixed, not the outcome: a racy or
flaky test can still differ between runs, which is why Task 4 fixes the race and Task 23 runs
the check five times.
6. **gofloor's `crap` design says that its release waits for rollproof's adoption and reports
rollproof's numbers** (its section 2, ruling 6, and its section 8). The release was tagged on
2026-11-30, before the adoption (Read, 2026-11-30, gofloor's tag `v0.2.0`). Nothing in this plan
rests on the order; the numbers that design asks for are in this plan's `record.md` (Task 23).
7. **`crap` counts no statement that a test behind a discovered tag runs, because the floor
compiles those tests and does not run them** (5, rule 4; the crap design, 4.6). What this costs
rollproof: `Create`, `writeRegistryFiles`, `setNamespace` and `Store` are run against a real
cluster by the tests behind `cluster` (Read, 2026-11-30), and `crap` named all four (Run,
2026-11-30). Task 22 writes tests that run them with no cluster, 664 lines of test code (Run,
2026-11-30, on a copy), and two package variables in `internal/images` that a test replaces, beside
the tests behind the tag, which stay.

## For rollproof's design and pages (the maintainer's word)

1. **The design, section 13, "During incubation", third bullet.** No change: the bullet
stays. It was true of the incubation, and the section describes eras.
2. **The design, after "Graduation is done when ... Its plan is `docs/plans/2026-11-25-step7/`."
and before "### Build order."** A new paragraph, whole: "**After graduation.** The project left
the incubating repository on 2026-11-27 (`docs/commit-map.md`;
`docs/proofs/p34-split-audit.md`), and its workflows sit in its own repository's root workflow
folder. Two run on every pull request: `floor.yml`, which gofloor's `init` wrote, runs
`go tool floor check` on every pull request and on every push to the default branch, and its
scan of `vulnerabilities` and `compromised` every week and by hand; `rollproof-unit.yml` builds
the amd64 and the arm64 binary and checks that each is statically linked. The cluster suite, the
mirror job, the action's own test and the proofs that need a hosted runner start by hand only,
as they did. `floor.yml` is the one workflow on `ubuntu-latest`: the repository keeps it byte
for byte as `init` wrote it, and its job runs no Helm and no container engine, so the image's
versions do not reach it (section 14, point 5). The adoption is the quality floor's paragraph of
the build order."
3. **The design, section 13, build order: after step 7, before the paragraph that begins
   "Step 3 was built".** Step 3's sentence and step 7 stay as they are. A new paragraph, not
   a numbered step: the build order lists what was built into the tool, and the floor is the
   repository's:
   "**The quality floor, between step 7's two designs.** On DATE rollproof adopted gofloor 0.2.0
   as its quality floor: pinned as a tool, the module files naming the toolchain and the two
   dependencies with a published fix, the findings fixed or suppressed with a reason, the
   programs under `proofs` exempt from its check `crap` by `floor.json` with the reason, and
   `floor.yml` running on every pull request in the place of the unit tests and the four vets;
   the four build steps of `rollproof-unit.yml` stay, because the floor analyses linux/amd64 alone
   and none of its checks builds the binary for arm64 or checks that a binary is statically linked.
   The floor is not a step of the order, which is the tool's. The floor's plan is
   `docs/plans/2026-11-29-gofloor-adoption/`; the plan's rulings are
   in that README's "Decisions made in this plan", and what the adoption measured is in the
   plan's `record.md`."
4. **`docs/testing.md`, section 4.** Old, the opening clause of the sentence whose list follows
(the sentence ends "... runs the proofs that need a hosted runner."): "The workflows are in
`.github/workflows/`, and all but the unit tests start by hand only:" New: "The workflows are in
`.github/workflows/`. Two run on every pull request: `floor.yml`, which gofloor's `init` wrote,
runs `go tool floor check` on every pull request and on every push to `main`, and its scan of
`vulnerabilities` and `compromised` every Monday at 06:23 UTC and by hand; `rollproof-unit.yml`
builds the amd64 and the arm64 binary and checks that each is statically linked. The rest start
by hand only:" The list stays. Old, the last sentence: "`rollproof-unit.yml` runs the unit tests
on every pull request." New: nothing; it is gone. **Section 6.** Old: "Run the unit tests with
`go test ./...`." New: "Run the unit tests with `go test ./...`, or with the quality floor,
`go tool floor check`, which also runs them with the race detector and in a shuffled order that
is the same for the same code, and once more without the race detector to measure which
statements they run, for its check `crap`; `floor.json` exempts the programs under `proofs` from
that check, with the reason. `AGENTS.md` says what the floor asks before a commit;
`docs/plans/2026-11-29-gofloor-adoption/measurements.md` and its `record.md` hold what the
adoption measured."
5. **`README.md`.** Old, the row: "| The suite, the mirror job, the workflows, the unit tests,
the proofs and the plans | [`docs/testing.md`](docs/testing.md) |" New: "| The suite, the mirror
job, the workflows, the quality floor, the unit tests, the proofs and the plans |
[`docs/testing.md`](docs/testing.md) |" Old, in "What you need": "**Go 1.27**, to build the tool
from its source, since nothing is released (`go.mod`)." New: the same, then: "The module names
`go1.27.4` as its toolchain; the Go command takes it by itself when the machine has an older
1.27 (Run, 2026-11-29)." The maintainer may keep or drop this sentence; it is the one change
that is not about what runs on a pull request.
6. **The design, the header and the status text.** Old, the `Amended on` line: "Date:
2026-11-13. Revised on 2026-11-16. Amended and revised on 2026-11-17. Amended on 2026-11-18,
2026-11-19, 2026-11-20, 2026-11-22, 2026-11-25, 2026-11-26 and 2026-11-27." New: the same, with
"2026-11-26, 2026-11-27 and DATE." in place of "2026-11-26 and
2026-11-27." New, after the last amendment paragraph: "On DATE the
maintainer accepted gofloor 0.2.0 as the quality floor; the plan is
`docs/plans/2026-11-29-gofloor-adoption/`." Both are the maintainer's word.

## For gofloor's spec (gofloor's side writes them; nothing in gofloor changes here)

1. **gofloor's spec, 13.1.** Old, the first bullet: "A module that is not at the root of its git
repository: rollproof sits in a subfolder of another repository (sections 4.2 and 10)." New:
nothing; the bullet is gone and the two others stay. One sentence after the list: "rollproof
moved to a repository of its own on 2026-11-27; the nested form of sections 4.2 and 10 stays for
the next adopter."
2. **gofloor's spec, 13.2, the closing paragraph.** Old, whole: "Step 5 changes a file of the
repository that hosts rollproof, outside rollproof's own folder, and that repository's rules
apply to it. The Dependabot file that step 1 prints for the git root is a second file of that
kind. One of that repository's recorded decisions limits what a hosted project's workflows may
run on a pull request and on a schedule. The plan for the adoption, which is written in that
repository, proposes an amendment there for the maintainer's word, and says whether the
Dependabot file is placed while rollproof is hosted. While rollproof stays in that repository
its scheduled scan is on manual trigger (a manual run executes the scan)." New: "rollproof has a
repository of its own since 2026-11-27, so step 1 writes or skips every file at its root, with
the weekly schedule of section 10, and step 5 changes only its own workflow folder. The plan for
the adoption is rollproof's own: `docs/plans/2026-11-29-gofloor-adoption/` in its repository."
3. **gofloor's spec, 13.3, row 4.** Old: "| 4 | rollproof adopts | The amendment in the hosting
repository (13.2) |" New: "| 4 | rollproof adopts | The word for its first runs (13.2) |"

## File structure

Paths from the repository root; the plan's own files are in
`docs/plans/2026-11-29-gofloor-adoption/`.

| Path | Change | Task |
|---|---|---|
| `go.mod`, `go.sum`, `proofs/go.mod`, `proofs/go.sum` | The pin, `toolchain go1.27.4`, the two raises and the tidy | 1 |
| `AGENTS.md`, `CLAUDE.md`, `.github/workflows/floor.yml`, `.github/dependabot.yml` | New as `init` wrote them; the `/proofs` entry in its own commit | 2 |
| `floor.json` | New: the exemption of `proofs` from `crap`, with its reason, in its own commit | 2 |
| The 76 `.go` files `fix` formats | Formatting only | 3 |
| `internal/probe/pod_test.go`, `internal/watch/watcher_test.go`, `internal/watch/podlogs_test.go`, `internal/watch/events_test.go`, `internal/watch/restart_test.go`, `internal/watch/connection_test.go` | The race: the reactor before `Start`, the gate after; in `internal/watch`, every other reactor that followed a start is installed before its watcher starts | 4 |
| The files the lint block lists | 18 rules, one task per rule except Task 16's pair | 5 to 21 |
| `fixtures/service/main.go`, `internal/config/load.go`, `internal/config/validate.go`, `internal/probe/line.go` | `crap`: the four splits | 22 |
| `fixtures/standin/main.go`, `fixtures/standin/main_test.go`, `hack/fetchhelm/main.go`, `hack/fetchhelm/main_test.go`, `internal/cluster/create_test.go`, `internal/images/images.go`, `internal/run/run_test.go`; `internal/images/store_test.go` (new) | `crap`: the tests of the nine, the two moved bodies and the two variables | 22 |
| `docs/plans/2026-11-29-gofloor-adoption/record.md` | New: the record | 23, 25 |
| `.github/workflows/rollproof-unit.yml` | Three steps removed; four build steps stay | 24 |
| `docs/testing.md`, `README.md`, `docs/specs/2026-11-13-rollproof-design.md` | The sentences the adoption changes | 25 |
| `README.md`, `measurements.md`, `01` to `08` in the plan's folder | The plan itself | 0 |

## The tasks

One plan in ten files. Read this file first, then the file of the task at hand. Tasks are
numbered through all files and are done in order; Task 1 begins with Step 0, which commits this plan
when it is not yet committed; Task 1 then waits for the download word, Task 22 waits only if its
Step 11 stops, and Task 25 waits twice.

| File | Tasks | What |
|---|---|---|
| `measurements.md` | before 1 | Every number the plan rests on, with its clock |
| `01-floor-files.md` | 1 to 3 | The module files; the files `init` writes and `floor.json`; the one mechanical commit |
| `02-the-race.md` | 4 | The reactor and the gate |
| `03-mechanical-rules.md` | 5 to 16 | Twelve tasks for thirteen mechanical rules |
| `04-judgement-rules.md` | 17 to 20 | `unparam`, `unused`, `staticcheck`, `nilerr` |
| `05-errcheck.md` | 21 | The four categories and the suppressions |
| `06-crap.md` | 22 | The four splits and the tests of the nine |
| `07-green-and-record.md` | 23 | Five `PASS` lines and the record |
| `08-workflow-and-docs.md` | 24 to 25 | The pull-request workflow; the documents, the design, the two stops |

| Task | Title | Rests on | How it is verified | Waits for the maintainer |
|---|---|---|---|---|
| 1 | The pin, the toolchain, the two raises, the first check | nothing | `tidy -diff` clean; `vulnerabilities ok` both | The word to download |
| 2 | The files `init` writes, `/proofs` in Dependabot, and `floor.json` | 1 | `init`'s nine lines; the YAML parse; `check tidy` lists the one exemption | Nothing |
| 3 | The one mechanical commit from `fix` | 1, 2 | `gofmt -l` prints nothing; the diff is `.go` only | Nothing |
| 4 | The race | 3 | the race shown; 1000 clean; `test ok` | Nothing |
| 5 | `thelper` | 4 | block gone; no other count moved beyond `WORK/counts` | Nothing |
| 6 | `modernize` | 5 | block gone; tests on the literals pass | Nothing |
| 7 | `noctx` | 6 | block gone; callers updated | Nothing |
| 8 | `forcetypeassert` | 7 | block gone; every false case handled | Nothing |
| 9 | `errorlint` | 8 | block gone; `%w`, `errors.Is`, `errors.As` | Nothing |
| 10 | `predeclared` | 9 | block gone; the names read better | Nothing |
| 11 | `musttag` | 10 | block gone; JSON keys unchanged and pinned | Nothing |
| 12 | `exhaustive` | 11 | block gone; each default says what it hides | Nothing |
| 13 | `gocritic` | 12 | block gone; the `exitAfterDefer` path calls `stop` | Nothing |
| 14 | `errchkjson` | 13 | block gone; the errors checked | Nothing |
| 15 | `dupword` | 14 | block gone; the sentences read | Nothing |
| 16 | `ineffassign` and `wastedassign` | 15 | both blocks gone; `staticcheck` one lower | Nothing |
| 17 | `unparam` | 16 | block gone; callers updated | Nothing |
| 18 | `unused`: the tag-set artifacts, a candidate for gofloor's next release | 17 | every finding a tag-set artifact and none dead code, suppressed; four vets pass | Nothing |
| 19 | `staticcheck` | 18 | block gone; the escapes checked | Nothing |
| 20 | `nilerr` | 19 | block gone; the reason says why the nil is right | Nothing |
| 21 | `errcheck` | 20 | block gone; suppressions read rule by rule | Nothing |
| 22 | `crap`: every function it names split or run by tests | 21 | `crap`'s block gone; the first `Result: PASS`, exit 0 | Only if the check names a function that the task's table does not, or one a step made, and tests alone cannot clear it (Step 11) |
| 23 | Five green runs and the record | 22 | five `Result: PASS`, exit 0; `record.md` | Nothing |
| 24 | The pull-request workflow | 23 | YAML parse; the four build steps stay | Nothing |
| 25 | The documents, the design, the two stops | 24 | the sentences; the run's log names 1.27.4 | The word on each sentence; the word for the push |

### What the floor replaces

| Old step of `rollproof-unit.yml` | What replaces it |
|---|---|
| "Vet" (`go vet ./...`) | `build`'s `go vet`, run for the tag sets `none`, `cluster`, `e2e` and `mirror` |
| "Vet the code under each build tag" (the three tagged vets) | `build`'s tag sets `cluster`, `e2e` and `mirror` |
| "Unit tests" (`go test ./...`) | `test`'s first run with the race detector and the shuffled seed; its second run without the race detector and cgo where files differ |
| (nothing) | `tidy`, `compromised`, `lint`, `vulnerabilities` and `crap`, which the unit workflow did not run |

### The stops, and what each asks

| Task | The ask, in these words or plainer |
|---|---|
| 1 | "May I download gofloor v0.2.0, go1.27.4, the raised modules and the tools' modules into the Go caches, read the Go vulnerability database, download the OSV archive, and run the first check? Nothing is pushed." |
| 22 | Only if the check names a function that the task's table does not, or one a step made, and tests alone cannot clear it (Step 11): "`crap` names <the block's line>. Tests alone do not clear it; I tried <what was tried>. It needs <the change outside test files, or a suppression with its reason>. How do you rule?" |
| 25 | "Do you agree each sentence in 'For rollproof's design and pages'? The Go sentence in the README is the one you may keep or drop." |
| 25 | "May I push the branch `gofloor-adoption`, open its pull request to `main`, and push the record after the first run and any fix that run needs? The floor's first run is estimated at 7 to 11 minutes cold and 4 to 8 minutes warm; nothing is pushed before this word." |

## Interfaces between tasks

The names that one task produces and a later one uses.

- **`WORK/adoption-start`** (Task 1): one line, the UTC time of the first clock reading, for
  Task 23's "time to green".
- **`WORK/lint-baseline`** (Task 3): the two totals on the first line, then one line per rule,
  `<rule> <root> <proofs>`, the counts of the check after `fix`, then one line `crap <root>`, the
  root module's count of `crap` on that check (13 on 2026-11-30), or `crap not-run` when `test`
  failed; it is never edited after Task 3; Task 23's record starts from it.
- **`WORK/race-run`** (Task 4): the number of the run that showed the race, or `not shown in 600`.
- **`floor.yml`, `AGENTS.md`, `CLAUDE.md`, `dependabot.yml`** (Task 2): `floor.yml` is left byte
  for byte for Task 24; `AGENTS.md` holds the per-commit rule from Task 22's last commit on.
- **`floor.json`** (Task 2): the exemption of `proofs` from `crap`, with its reason (decision
  15); no later task changes it.
- **`WORK/suppressions`** (Tasks 21 and 22): one line per suppression, its rule and its reason, for
  Task 23's record. Task 22 adds five lines that begin with the word `new`, for the five dropped
  errors of the code it writes (decision 10). It plans no suppression of a finding of `crap`, and
  adds a line for one only when the maintainer ruled it after a stop (decision 20).
- **`WORK/counts`** (Tasks 5 to 22): one line per count that moved,
  `<rule> <from root> <from proofs> -> <to root> <to proofs>`; a task's own rule is
  `<rule> <from> -> 0 0`; a count of `crap` is the root module's, `crap <from> -> <to>`, and
  `crap not-run -> <n>` when the baseline could not count it; for Task 23's record.
- **`WORK/crap-start`** (Task 22): one line per finding of `crap` at Task 22's Step 1, the
  function's file, its name and its count of branches, `<file> <function> <branches>`, for the
  record's second table.
- **`record.md`** (Task 23, finished by Task 25): the form of a proof, the per-rule fixed and
  suppressed counts, the table of `crap`, the reasons, the time, what `floor.json` leaves not
  verified, and the first hosted run's duration.
- **`measurements.md`** (before Task 1): the day's numbers; every task's expected count comes
  from it.

## Alternatives considered

### Where the toolchain line is written

Common case: the module must name a Go that can reach green, and the first check must not
download a Go the machine does not have.

**A. In Task 1's commit, with the pin**

**B. After a first check at go1.27.3, in a commit of its own** (expected to lose)

**C. No `toolchain` line; the `go 1.27` line alone**

| | A. With the pin | B. After a check | C. No line |
|---|---|---|---|
| Ease of use for the common caller | One commit | Two commits, and the first check downloads go1.27.0 | One line fewer |
| Interface size | None | None | None |
| Generality | Follows the advisory's fix | Leaves a red check in the history | go1.27.0 cannot pass |
| Information hidden | Nothing | Nothing | The Go the code is checked with is the host's |
| Implementation simplicity | One line | One line, later | None |

Pick: A.

Losers: B, because the first check downloads a toolchain that cannot pass and the reader sees a
red commit that the advisory already rules out; C, because it cannot reach green.

### How the rules are ordered

Common case: 18 rules, 661 findings, and one commit per rule except the paired two.

**A. Mechanical first, judgement next, `errcheck` last**

**B. By count, largest first** (expected to lose)

**C. One commit for all 18 rules**

| | A. By kind | B. By count | C. One commit |
|---|---|---|---|
| Ease of use for the common caller | Each commit has one kind of change | Each commit mixes shapes | One large review |
| Interface size | One task per rule, one paired | One task per rule, one paired | One task |
| Generality | A later rule's signature change is handled when it comes | A large rule's change moves many counts at once | A bisect cannot find a rule |
| Information hidden | Nothing | Nothing | Which rule moved a count |
| Implementation simplicity | 17 commits | 17 commits | One commit |

Pick: A.

Losers: B, because the largest rule (`errcheck`) is the least mechanical and would come first;
C, because no count could be attributed to a rule.

### Where the record lives

Common case: the adoption measures its own cost, and the design's proofs have a form for a record.

**A. In this plan's folder, beside `measurements.md`**

**B. Under `docs/proofs/`, in the form of its README** (expected to lose)

**C. In the pull request's body**

| | A. Plan's folder | B. Under `docs/proofs/` | C. Pull request |
|---|---|---|---|
| Ease of use for the common caller | One folder holds the plan and its numbers | The proofs' index holds it | Read once, then lost in the conversation |
| Interface size | None | A design point for the adoption | None |
| Generality | The record can be finished after the push | The record is a proof, and the adoption is not one | The body is not versioned with the code |
| Information hidden | Nothing | Nothing | The record is not in the repository |
| Implementation simplicity | Two files | A new proof row and a design point | A paragraph |

Pick: A.

Losers: B, because the proofs settle open points of section 14 and the adoption is none; C,
because the record would not be versioned with the code.

### How a function of 30 branches or more is cleared

Common case: four functions of 30 to 36 branches that tests already run nearly whole.

**A. Split it along its own sections, under the tests that already run it**

**B. Suppress it with a reason** (expected to lose)

**C. Exempt its folder in `floor.json`**

| | A. Split | B. Suppress | C. Exempt the folder |
|---|---|---|---|
| Ease of use for the common caller | One commit per function, each read in its diff | One line per function | One entry per folder |
| Interface size | Thirteen unexported functions and one unexported type; no exported name | None | None |
| Generality | A function that grows again is judged again | A suppressed function grows unjudged | Every function of the folder, the ones written later included, goes unjudged |
| Information hidden | Nothing; the statements that tests were not seen to run are named for the reader of the diff | Why a function of 30 to 36 branches is right as it is | Whether tests run any function of the folder |
| Implementation simplicity | 297 lines added and 182 removed in four files (Run, 2026-11-30, on a copy) | Four lines | A few lines of settings |

Pick: A.

Losers: B, because the rule is not wrong for these functions, and gofloor split its own five and
suppressed none (the crap design, section 8); C, because a folder's exemption takes in every
function of the folder, the ones written later included.

### How `Store` is run by a test without a cluster

Common case: `Store` reaches the cluster's nodes through `c.Nodes()` and `c.Exec`, and only
`Create` gives a `Cluster` its nodes, so a test outside package `cluster` cannot run `Store` past
its first pull.

**A. Two package variables in `internal/images`, `clusterNodes` and `clusterExec`, that a test
replaces**

**B. An exported constructor in `internal/cluster` that makes a `Cluster` with given nodes**
(expected to lose)

**C. `Store` takes an interface in the place of `*cluster.Cluster`**

**D. No test; a suppression with the reason that only a cluster runs it**

| | A. Two variables | B. A constructor | C. An interface | D. A suppression |
|---|---|---|---|---|
| Ease of use for the common caller | `Store`'s caller changes nothing | `Store`'s caller changes nothing | `Store`'s caller changes only if `Store` takes the cluster and the interface both | Nothing changes |
| Interface size | Two unexported variables | One exported function that only tests call | One interface, `Store`'s signature and its two helpers', and either three methods on `Cluster` for the fields they read or a second parameter | None |
| Generality | Two variables that a test can replace are state that the package's tests share, as kind's calls in `internal/cluster` already are | Any package can make a `Cluster` that no cluster stands behind | `Store` takes any value with the two methods | The order of `Store`'s pulls and the texts of its failures stay checked only by the test behind `cluster`, which the floor compiles and does not run |
| Information hidden | Nothing: the calls stand at the two places that called `c.Nodes()` and `c.Exec` | Nothing | Which cluster `Store` reaches | Whether `Store` works, until a cluster runs it |
| Implementation simplicity | 13 lines added and 3 removed in `images.go` (Run, 2026-11-30, on a copy) | One exported function in `cluster` (not tried) | One interface, three changed signatures, and three new methods on `Cluster` or a changed caller (not tried) | One line |

Pick: A.

Losers: B, because it is exported API that only tests call; C, because `Store` and its helpers read
`c.PushRegistry`, `c.RunDir` and `c.Engine`, fields that an interface cannot carry: either
`cluster.Cluster` gains methods for a test's sake, or `Store` takes both the cluster and the
interface, which changes its caller in `cmd/rollproof`; D, because the order of `Store`'s pulls and
the texts of its failures would stay checked only by the test behind `cluster`, which the floor
compiles and does not run.

Design delta: better, because four functions of 30 branches or more become functions a reader can
hold at once and two programs' bodies become functions that a test can call, with no change of
behaviour; the rest is the same software, with the quality floor's paragraph in the build order
and a floor on every pull request in place of three steps of the unit workflow.

## Measurements

The numbers this plan rests on are in `measurements.md`: the clocks of every command measured,
the lint counts before and after `fix`, the checks' lines at go1.27.3 and go1.27.4, and the
pack's numbers beside them; its section "At `v0.2.0`" holds what was measured on 2026-11-30 with
the release this plan pins, `crap`'s findings among it. `record.md`, written by Task 23 and
finished by Task 25, holds what the adoption itself did.
