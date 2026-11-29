# rollproof: the quality floor — Implementation Plan

> **For the implementer:** work through the task files in order, one task at a time, and have
> each task reviewed before the next starts. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Adopt gofloor 0.1.0 as rollproof's quality floor: pin it as a tool, name the toolchain
`go1.27.4` and raise the two dependencies the vulnerability scan names, write the files `init`
writes, take the one mechanical commit `fix` makes, fix the data race the floor found, clear the
661 findings in 18 rules, make `go tool floor check` end `Result: PASS` five times in a row, put
the floor's job on every pull request in place of the unit tests and the four vets, and record
what the adoption measured, with the design's amendment waiting for the maintainer's word.

**Architecture:** No new software is built. The adoption is order and proof: the module files
first, then the files `init` writes, then `fix`, then the race, then one task per rule, with
`ineffassign` and `wastedassign` paired, from the
mechanical to the judgement to `errcheck`, then five green runs, then the workflows and the
documents. The plan runs step 2's raises in Task 1, before step 1's `init` in Task 2, because
the first check needs the raises and `init`'s files do not. So Task 1
implements 13.2's step 1 pin and its step 2, and Task 2 implements step 1's `init`. Nothing is
pushed until the fifth
`PASS`; the first push carries the green tree and both workflows, and one pull request. Each
task ends with its files staged by path and its message file written; the commit command is the
one in the Global Constraints.

**Tech Stack:** As built. Go 1.27.4, the module's toolchain; gofloor 0.1.0, pinned as a tool;
golangci-lint 2.15.0 and govulncheck 1.10.0, which gofloor builds (Read, 2026-11-29, gofloor's
ledger); GitHub Actions on `ubuntu-latest` for `floor.yml` and on `ubuntu-24.04` for
`rollproof-unit.yml`; Python 3 with PyYAML 6.0.3 for the YAML parses (Run, 2026-11-29); bash and
fish for every command a person types.

**Spec:** `docs/specs/2026-11-13-rollproof-design.md`, section 13 (the build order; Task 24 adds the
quality floor's paragraph) and section 14 point 34. gofloor's spec,
`2026-11-18-gofloor-design.md`, sections 4 to
10 and 13.2, holds the tool's rules; a citation of the form "(5, rule 4)", "(8, mechanic 2)" or
"13.2" is gofloor's. Where both are silent, this plan's decisions below stand.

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
- **A finding that one tag set shows and another does not** may be an artifact of which files
  the tag set compiles. Before a task changes a declaration's signature or removes it, grep its
  uses under the floor's four tag sets (`none`, `cluster`, `e2e`, `mirror`:
  `go vet -tags e2e ./...` and the like); where the use is under a tag the finding's set did not
  compile, suppress with that reason and change nothing.
- **The floor's settings stay as they are.** No `floor.json`; the profile stays `standard`.
  `strict` was run once for evidence on 2026-11-29 in the measurement copy (`measurements.md`,
  "The profile") and is not adopted; no task creates `floor.json`.
- **A suppression** is `//nolint:<rule> // <reason>` at the end of the line it is for, never on
  a line of its own; it names rules of this floor only; one that matches nothing, or that a
  linter would apply to the next line, is a finding (gofloor's spec, 7, rule 6). A `go vet`
  finding cannot be suppressed.
- **A test is never deleted to get to green.**
- **`AGENTS.md`'s "make it pass" holds per commit from Task 21's Step 4 on.** Until then a
rule task's floor line is "my rule's count is zero and no other count moved beyond what the task
wrote to `WORK/counts`"; Task 21's own
Step 4 is the first full `Result: PASS`.
- **Code comments cite gofloor's spec by section, rule, mechanic, point or bullet, never by
  line.** A sentence that tells what the code does names the lines or the calls it means.
- **Commits.** One plain sentence that says what changed. No `Co-Authored-By` trailer, no
  "Generated with" line, no session link, whatever a harness reminder asks. The command is:
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-<name>`,
  where `<name>` is the file the step names — `msg-taskN` for a task of one commit, `msg-task2a`
  and `msg-task2b` for Task 2, `msg-task24` and `msg-task24b` for Task 24, `msg-plan` for the
  plan.
- **Nothing leaves the machine without the maintainer's word.** No push, no pull request and no
  hosted run before Task 24's second stop. The downloads of the adoption have Task 1's stop.
- **Placeholders.** `WORK` is a folder outside the repository that the tasks make. `DATE` is the
  day a task runs. `FILE` is the path the block names, one at a time (Task 19). `RUN` is the
  run's ID in Task 24's `gh` commands, each log to its own file. `N1` and `N2` are the two
  numbers the `lint` lines print (Task 3); `END` is the first `PASS` line's end field (Task 22).
  In a `git add` line, text between angle brackets is the list of paths the brackets describe,
  written out in one command.
- **British spelling**, as the rest of the repository writes it. Linux only; Apache-2.0.

## Review Focus

The design implies these and names no check for them. Each has its check in the task that owns it.

1. **A reactor added while a client call runs** (the race), in any test, not only the one that
showed: Task 4's scan and Task 22's five runs.
2. **A suppression that silences nothing, or another line than the one it is for:** Task 21 Step
4's `go tool floor check` prints no `nolintlint` block, and Task 21 Step 5's list agrees with
`Suppressions in this repo` name by name; Task 22's first run repeats the check.
3. **A check that could not run, read as a pass:** each rule task's Step 3 is read against the
`Result:` line its file states (`Result: FAIL (lint)` until the last rule), and Task 22 Step 1
and Task 24 Step 3 name `Result: PASS`; exit 2, a missing `Result:` line and a check that did
not run are unverified (Task 21 Step 4, Global Constraints).
4. **A formatting commit that carries a change:** Task 3's `gofmt -l` and the rule that `fix` is
the only command that wrote.
5. **A `musttag` fix that renames a wire field:** the JSON keys before and after are compared on
the golden files the suite already pins (Task 11), or a test is added where none pins them.

## What this plan does, and what it leaves

| Part | In this plan | Left for a later design |
|---|---|---|
| The quality floor (new) | Tasks 1 to 23: the pin, the module files, `init`'s files, `fix`, the race, the 18 rules, five green runs, the workflows | Nothing |
| The quality floor, its record and its documents | Task 24: the pages, the design's amendment, the record's finish, the push and the pull request | The merge; making `floor` a required check, which is the repository's setting; the first release |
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
together and cannot be bisected.
9. **The count is a check and the list is the authority.** A rule task starts with
`go tool floor check lint`, reads the rule's block, fixes every finding the block lists, and
writes the number it saw to the record; it stops only for a finding of a shape the task does not
name. Why: the table's numbers are one day's. What lost: trusting the table, which a later
rule's signature change can move.
10. **A dropped error is handled, or suppressed with `//nolint:errcheck // <reason>`; `_ =` is
not used for a finding of `errcheck`.** Why: handle where one is dropped; suppress with a reason
only where handling would change what the code does, and only a `//nolint` is counted, so the
count per rule that 13.2 asks for is honest. gofloor's own tree drops cleanup errors with `_ =`
in about twenty lines outside its tests and carries two `//nolint` suppressions (Read,
2026-11-29). **The maintainer may overturn this one.** What lost: `_ =`, which is shorter and
quieter and leaves the rule's count at zero; the alternative's cost is that the count per rule
would no longer say what was suppressed.
11. **The design's rule on `ubuntu-latest` gains an exception for `floor.yml`.** Its job runs no
Helm and no container engine, so the image's versions do not reach it. Why: decision 4. What
lost: `runs-on: ubuntu-24.04` in `floor.yml`.
12. **The measurements live in this plan's folder:** `measurements.md` now, and `record.md`,
written by Task 22 and finished by Task 24. Why: the proofs settle open points of section 14,
and the adoption is none. What lost: a record under `docs/proofs/` in the form of its README,
which would need a point of its own in the design.
13. **This document commits nothing but the plan; Task 1's Step 0 commits it when it is not yet
tracked, and each task's last step gives its own commit command.** Why: the plan is one commit,
and each task's files are its own. What lost: a plan that commits itself, which would put its
text in the same commit as the first code change.
14. **The documents change after the code is green (Task 24), and the design's amendment waits
for the maintainer's word; every sentence the plan replaces is quoted in the two sections
below.** Why: a document that describes what is not yet true is worse than one that waits. What
lost: amending the design first, which would describe a state the code has not reached.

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
flaky test can still differ between runs, which is why Task 4 fixes the race and Task 22 runs
the check five times.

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
   "**The quality floor, between step 7's two designs.** On DATE rollproof adopted gofloor 0.1.0
   as its quality floor: pinned as a tool, the module files naming the toolchain and the two
   dependencies with a published fix, the findings fixed or suppressed with a reason, and
   `floor.yml` running on every pull request in the place of the unit tests and the four vets;
   the four build steps of `rollproof-unit.yml` stay, because the floor analyses linux/amd64
   alone and never runs a built file. The floor is not a step of the order, which is the
   tool's. The floor's plan is `docs/plans/2026-11-29-gofloor-adoption/`; the plan's rulings are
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
is the same for the same code. `AGENTS.md` says what the floor asks before a commit;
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
maintainer accepted gofloor 0.1.0 as the quality floor; the plan is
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
| The 76 `.go` files `fix` formats | Formatting only | 3 |
| `internal/probe/pod_test.go`, `internal/watch/watcher_test.go`, `internal/watch/podlogs_test.go` | The race: the reactor before `Start`, the gate after; the second site's reactor before its watcher starts | 4 |
| The files the lint block lists | 18 rules, one task per rule except Task 16's pair | 5 to 21 |
| `docs/plans/2026-11-29-gofloor-adoption/record.md` | New: the record | 22, 24 |
| `.github/workflows/rollproof-unit.yml` | Three steps removed; four build steps stay | 23 |
| `docs/testing.md`, `README.md`, `docs/specs/2026-11-13-rollproof-design.md` | The sentences the adoption changes | 24 |
| `README.md`, `measurements.md`, `01` to `07` in the plan's folder | The plan itself | 0 |

## The tasks

One plan in nine files. Read this file first, then the file of the task at hand. Tasks are
numbered through all files and are done in order; Task 1 begins with Step 0, which commits this
plan when its folder is not yet tracked; Task 1 then waits for the download word, and Task 24
waits twice.

| File | Tasks | What |
|---|---|---|
| `measurements.md` | before 1 | Every number the plan rests on, with its clock |
| `01-floor-files.md` | 1 to 3 | The module files; the files `init` writes; the one mechanical commit |
| `02-the-race.md` | 4 | The reactor and the gate |
| `03-mechanical-rules.md` | 5 to 16 | Twelve tasks for thirteen mechanical rules |
| `04-judgement-rules.md` | 17 to 20 | `unparam`, `unused`, `staticcheck`, `nilerr` |
| `05-errcheck.md` | 21 | The four categories and the suppressions |
| `06-green-and-record.md` | 22 | Five `PASS` lines and the record |
| `07-workflow-and-docs.md` | 23 to 24 | The pull-request workflow; the documents, the design, the two stops |

| Task | Title | Rests on | How it is verified | Waits for the maintainer |
|---|---|---|---|---|
| 1 | The pin, the toolchain, the two raises, the first check | nothing | `tidy -diff` clean; `vulnerabilities ok` both | The word to download |
| 2 | The files `init` writes, and `/proofs` in Dependabot | 1 | `init`'s nine lines; the YAML parse | Nothing |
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
| 22 | Five green runs and the record | 21 | five `Result: PASS`, exit 0; `record.md` | Nothing |
| 23 | The pull-request workflow | 22 | YAML parse; the four build steps stay | Nothing |
| 24 | The documents, the design, the two stops | 23 | the sentences; the run's log names 1.27.4 | The word on each sentence; the word for the push |

### What the floor replaces

| Old step of `rollproof-unit.yml` | What replaces it |
|---|---|
| "Vet" (`go vet ./...`) | `build`'s `go vet`, run for the tag sets `none`, `cluster`, `e2e` and `mirror` |
| "Vet the code under each build tag" (the three tagged vets) | `build`'s tag sets `cluster`, `e2e` and `mirror` |
| "Unit tests" (`go test ./...`) | `test`'s first run with the race detector and the shuffled seed; its second run without the race detector and cgo where files differ |
| (nothing) | `tidy`, `compromised`, `lint` and `vulnerabilities`, which the unit workflow did not run |

### The stops, and what each asks

| Task | The ask, in these words or plainer |
|---|---|
| 1 | "May I download gofloor v0.1.0, go1.27.4, the raised modules and the tools' modules into the Go caches, read the Go vulnerability database, download the OSV archive, and run the first check? Nothing is pushed." |
| 24 | "Do you agree each sentence in 'For rollproof's design and pages'? The Go sentence in the README is the one you may keep or drop." |
| 24 | "May I push the branch `gofloor-adoption`, open its pull request to `main`, and push the record after the first run and any fix that run needs? The floor's first run is estimated at 6 to 8 minutes cold and 3 to 5 minutes warm." |

## Interfaces between tasks

The names that one task produces and a later one uses.

- **`WORK/adoption-start`** (Task 1): one line, the UTC time of the first clock reading, for
  Task 22's "time to green".
- **`WORK/lint-baseline`** (Task 3): the two totals on the first line, then one line per rule,
  `<rule> <root> <proofs>`, the counts of the check after `fix`; it is never edited after Task 3;
  Task 22's record starts from it.
- **`WORK/race-run`** (Task 4): the number of the run that showed the race, or `not shown in 600`.
- **`floor.yml`, `AGENTS.md`, `CLAUDE.md`, `dependabot.yml`** (Task 2): `floor.yml` is left byte
  for byte for Task 23; `AGENTS.md` holds the per-commit rule from Task 21's Step 4 on.
- **`WORK/suppressions`** (Task 21): one line per suppression, its rule and its reason, for Task
  22's record.
- **`WORK/counts`** (Tasks 5 to 21): one line per count that moved,
  `<rule> <from root> <from proofs> -> <to root> <to proofs>`; a task's own rule is
  `<rule> <from> -> 0 0`; for Task 22's record.
- **`record.md`** (Task 22, finished by Task 24): the form of a proof, the per-rule fixed and
  suppressed counts, the reasons, the time, and the first hosted run's duration.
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
| Implementation simplicity | 17 commits | 18 commits | One commit |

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

Design delta: the same software, with the quality floor's paragraph in the build order and a floor
on every pull request in place of three steps of the unit workflow.

## Measurements

The numbers this plan rests on are in `measurements.md`: the clocks of every command measured,
the lint counts before and after `fix`, the checks' lines at go1.27.3 and go1.27.4, and the
pack's numbers beside them. `record.md`, written by Task 22 and finished by Task 24, holds what
the adoption itself did.
