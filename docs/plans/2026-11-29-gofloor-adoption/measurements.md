# What the adoption measured

Every number here was measured or read on 2026-11-29 with gofloor `v0.1.0`, but for the section
"At `v0.2.0`", the last bullet of "The race", the last block of "The plan's own commands, tried" and
the sentences of its first block that name a later day, and the estimate's basis in "The hosted runs
and the estimate", which hold what was measured on 2026-11-30 and 2026-12-01 with gofloor `v0.2.0`
and what it shows did not change. `Run` means a command was executed in a copy of `f4fdd61`; `Read`
means a document was read. The first day's copy held two modules,
`github.com/nzneit/rollproof` and `rollproof-proofs`, both `go 1.27`, with no `toolchain` line.
The copy's clock is EST. Each command's output, with its start and end, was kept beside the
measurements and is not published; a number whose output was not kept says so.

## The clocks of the commands

Every row is `Run` on 2026-11-29. The command is written as a person runs it from the module root;
`go -C proofs` is written out where the command ran in the second module.

| Command | Start | End | Elapsed | Exit | What it showed |
|---|---|---|---|---|---|
| `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0` | 03:16:35 | 03:16:36 | 1.5 s | 0 | `go: added github.com/nzneit/gofloor v0.1.0` |
| `env GOPROXY=off go tool floor check` | 03:16:50 | 03:16:50 | 0.5 s | 2 | header names go1.27.0; every check of both modules is `error ... toolchain go1.27.0 could not be had` |
| `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0` (second copy) | 03:17:03 | 03:17:03 | 0.2 s | 0 | the module was already in the cache |
| `go get toolchain@go1.27.3` | 03:17:06 | 03:17:07 | 0.2 s | 0 | `go: added toolchain go1.27.3` |
| `go -C proofs get toolchain@go1.27.3` | 03:17:09 | 03:17:10 | 0.2 s | 0 | `go: added toolchain go1.27.3` |
| `go tool floor check` | 03:17:26 | 03:19:44 | 137.8 s | 1 | lint 635 root and 102 `proofs`; vulnerabilities 7 past grace each; `test` ok |
| `go tool floor fix` | 03:20:32 | 03:20:33 | 0.9 s | 0 | `formatted 68 files` root and `8 files` `proofs`; `Result: DONE` |
| `go tool floor check` | 03:20:48 | 03:22:43 | 115.2 s | 1 | lint 567 root and 94 `proofs`; vulnerabilities 7 past grace each; `test` FAIL with the race |
| `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0` (third copy) | 03:20:52 | 03:20:52 | 0.3 s | 0 | the module was already in the cache |
| `go tool floor init` | 03:20:55 | 03:20:55 | 0.0 s | 0 | wrote four files; skipped `.gitattributes`; `Result: DONE` |
| `go tool floor init` (second run) | 03:21:05 | 03:21:05 | 0.1 s | 0 | skipped all five files; `Result: DONE` |
| `env GOTOOLCHAIN=go1.27.3 CGO_ENABLED=1 go test -race -shuffle=5158258713289533606 ./internal/probe` | 03:24:59 | 03:25:35 | 36.0 s | 0 | `ok ... 34.914s`; no race |
| `env GOTOOLCHAIN=go1.27.3 CGO_ENABLED=1 go test -race -count=200 -run 'TestPodEvidenceWhenThePodCannotBeRead$' ./internal/probe` | 03:26:14 | 03:26:46 | 32.2 s | 1 | the race once in 200; the package failed after 31.3 s |
| `go get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2` | 03:27:20 | 03:27:21 | 1.0 s | 0 | six upgrades: compress 1.19.2 to 1.20.2, x/net 0.57.0 to 0.60.0, x/sync 0.22.0 to 0.23.0, x/sys 0.47.0 to 0.48.0, x/term 0.45.0 to 0.46.0, x/text 0.40.0 to 0.42.0 |
| `go -C proofs get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2` | 03:27:24 | 03:27:25 | 0.2 s | 0 | the same six upgrades |
| `go get toolchain@go1.27.4` | 03:27:31 | 03:27:31 | 0.2 s | 0 | `go: upgraded toolchain go1.27.3 => go1.27.4` |
| `go -C proofs get toolchain@go1.27.4` | 03:27:36 | 03:27:36 | 0.2 s | 0 | `go: upgraded toolchain go1.27.3 => go1.27.4` |
| `go mod tidy -diff` | 03:27:50 | 03:27:50 | 0.2 s | 1 | go.sum keeps the old versions and lacks `golang.org/x/mod v0.41.0/go.mod` |
| `go -C proofs mod tidy -diff` | 03:27:50 | 03:27:50 | 0.2 s | 1 | the same diff in `proofs` |
| `go mod tidy` | 03:28:02 | 03:28:02 | 0.0 s | 0 | nothing printed |
| `go -C proofs mod tidy` | 03:28:02 | 03:28:02 | 0.0 s | 0 | nothing printed |
| `go mod tidy -diff` | 03:28:07 | 03:28:07 | 0.0 s | 0 | nothing printed |
| `go -C proofs mod tidy -diff` | 03:28:07 | 03:28:07 | 0.0 s | 0 | nothing printed |
| `go tool floor check` | 03:28:12 | 03:30:34 | 141.6 s | 1 | header `floor v0.1.0 · profile standard · go1.27.4`; lint 567 and 94; vulnerabilities ok both; test ok both; `Result: FAIL (lint)` |
| `go tool floor check` with `floor.json {"profile": "strict"}` | 03:30:49 | 03:31:58 | 69.2 s | 1 | vulnerabilities 2 past grace each: `GO-2026-6860` and `GO-2026-6866` in `golang.org/x/net v0.60.0`, fix `v0.62.0`; `Result: FAIL (lint, vulnerabilities)` |

The 141.6 s run had a cold build cache and built govulncheck under go1.27.4; the 69.2 s run was
warm.
The 137.8 s run was the cold one at go1.27.3: both tools were built and the OSV archive was fetched;
the 115.2 s run followed it.

`Run`, 2026-11-29: `go tool floor check vulnerabilities` at go1.27.4 after steps 1 to 3 took 29.5 s
and ended with `build ok` in both modules, `vulnerabilities ok` in both and `Result: PASS`, exit 0.
`go tool floor check lint` took 12.7 s, printed 567 findings in the root and 94 in `proofs` with
every rule block of both modules, and ended `Result: FAIL (lint)`, exit 1.

## The lint counts

`Run`, 2026-11-29, on the copy: the check before `fix`, then `go tool floor fix`, then the check
after. The rule rows are the 18 rules with findings after `fix`, and `gofumpt`, which `fix`
removed.

| Rule | Before, root | Before, `proofs` | Before, all | After, root | After, `proofs` | After, all |
|---|---|---|---|---|---|---|
| errcheck | 164 | 25 | 189 | 164 | 25 | 189 |
| gofumpt | 68 | 8 | 76 | 0 | 0 | 0 |
| modernize | 93 | 21 | 114 | 93 | 21 | 114 |
| noctx | 62 | 7 | 69 | 62 | 7 | 69 |
| thelper | 119 | 4 | 123 | 119 | 4 | 123 |
| forcetypeassert | 34 | 7 | 41 | 34 | 7 | 41 |
| errorlint | 10 | 17 | 27 | 10 | 17 | 27 |
| predeclared | 19 | 0 | 19 | 19 | 0 | 19 |
| unparam | 16 | 0 | 16 | 16 | 0 | 16 |
| musttag | 4 | 8 | 12 | 4 | 8 | 12 |
| staticcheck | 8 | 2 | 10 | 8 | 2 | 10 |
| exhaustive | 9 | 0 | 9 | 9 | 0 | 9 |
| unused | 15 | 0 | 15 | 15 | 0 | 15 |
| gocritic | 4 | 1 | 5 | 4 | 1 | 5 |
| errchkjson | 4 | 0 | 4 | 4 | 0 | 4 |
| dupword | 3 | 0 | 3 | 3 | 0 | 3 |
| ineffassign | 1 | 1 | 2 | 1 | 1 | 2 |
| wastedassign | 1 | 1 | 2 | 1 | 1 | 2 |
| nilerr | 1 | 0 | 1 | 1 | 0 | 1 |
| **Total** | **635** | **102** | **737** | **567** | **94** | **661** |

The before counts carried 68 fixable findings in the root and 8 in `proofs`, all `gofumpt`. `fix`
formatted 68 files of the root and 8 of `proofs`; no other rule's count moved.

### The pack's numbers

`Read`, 2026-11-29, from gofloor's evidence pack for 0.1.0. It measured `ed08ae8` with
`toolchain go1.27.3`.

| | Root | `proofs` | All |
|---|---|---|---|
| Findings before `fix` | 666 | 102 | 768 |
| Findings after `fix` | 567 | 94 | 661 |
| `gofumpt` before `fix` | 99 | 8 | 107 |
| `gofumpt` after `fix` | 0 | 0 | 0 |

The pack says `fix` formatted 99 files of the root and 8 of `proofs`. This tree is 31 `gofumpt`
findings lower before `fix` than the pack's tree (68 against 99 in the root); after `fix` the two
agree at 661, because `gofumpt` is the only rule `fix` touches.

## The checks' lines

`Run`, 2026-11-29. The first table is the check before `fix` at go1.27.3; the second is the same
check after `fix`; the third is the check at go1.27.4 after the pin, the toolchain line and the
raises.

| Check | Root | `proofs` | Result |
|---|---|---|---|
| tidy | ok 0.0 s | ok 0.0 s | ok |
| compromised | ok 1.0 s | ok 0.0 s | ok |
| build | ok 9.2 s; tag sets none, cluster, e2e, mirror | ok 3.9 s; tag sets none, cluster | ok |
| lint | FAIL 21.8 s; 635 findings, 68 fixable | FAIL 6.9 s; 102 findings, 8 fixable | FAIL |
| vulnerabilities | FAIL 35.8 s; 7 past grace | FAIL 10.5 s; 7 past grace | FAIL |
| test | ok 45.9 s; seed 2550990539759839973 | ok 2.5 s; seed 5223506661339684085 | ok |

The run's `Result:` line: `Result: FAIL (lint, vulnerabilities)`.

| Check | Root | `proofs` | Result |
|---|---|---|---|
| tidy | ok 0.0 s | ok 0.0 s | ok |
| compromised | ok 0.2 s | ok 0.0 s | ok |
| build | ok 7.5 s | ok 3.5 s | ok |
| lint | FAIL 10.4 s; 567 findings | FAIL 1.9 s; 94 findings | FAIL |
| vulnerabilities | FAIL 33.4 s; 7 past grace | FAIL 10.2 s; 7 past grace | FAIL |
| test | FAIL 45.3 s; seed 5158258713289533606; 1 test failed | ok 2.5 s; seed 4394813465425209201 | FAIL |

The run's `Result:` line: `Result: FAIL (lint, vulnerabilities, test)`.

| Check | Root | `proofs` | Result |
|---|---|---|---|
| tidy | ok 0.0 s | ok 0.0 s | ok |
| compromised | ok 0.2 s | ok 0.0 s | ok |
| build | ok 29.6 s | ok 3.7 s | ok |
| lint | FAIL 20.6 s; 567 findings | FAIL 6.7 s; 94 findings | FAIL |
| vulnerabilities | ok 9.7 s | ok 4.3 s | ok |
| test | ok 63.3 s; seed 2240460181197407910 | ok 2.7 s; seed 9218399055147627287 | ok |

The run's `Result:` line: `Result: FAIL (lint)`.

The seven findings past grace at go1.27.3 were `GO-2026-6603`, `6610`, `6611`, `6612` and `6617`
in `golang.org/x/net v0.57.0` (fix `v0.60.0`), `GO-2026-6865` in
`github.com/klauspost/compress v1.19.2` (fix `v1.20.2`), and `GO-2026-6859` in the standard library
at go1.27.3 (past grace since 2026-11-25; fix `go get toolchain@go1.27.4`). In `strict`, the two
remaining findings are past grace since 2026-10-27 and are in `golang.org/x/net v0.60.0`, which
`standard` does not count because no code calls the vulnerable part.

## The race

`Run`, 2026-11-29.

- The single test alone, `-count=200`: 200 iterations in 31.3 s of test time (32.2 s for the
  command); the race showed once; exit 1. Its seed was the `test` line's `5158258713289533606`;
  the `-count=200` command itself ran without `-shuffle`.
- The output's own reproduce line alone: `ok ... 34.914s` (36.0 s for the command); exit 0.
- `Run`, 2026-11-29: at go1.27.4, under load, three runs of 200; the race in all three (exit 1
  each; 33.7 s, 36.7 s, 34.0 s; four `DATA RACE` reports in each).
- `Run`, 2026-11-29: the fix as Task 4 describes it (reactor before `Start`, an `atomic.Bool`
  turned on after): 1000 iterations clean, exit 0, 158.1 s; then `go test -race ./internal/probe`
  prints `ok`, exit 0, 36.0 s.
- The two passing runs this section counts are the checks' own `test ok` lines: the check before
  `fix`, and the check at go1.27.4.
- The race: a write at `k8s.io/client-go/testing.(*Fake).PrependReactor()` by the test, and a
  previous read at `(*Fake).Invokes()` by the goroutine `(*Pod).Start` starts; `watch` calls
  `readExit`, which calls `p.pods().Get`.
- `Read`, client-go v0.37.2 `testing/fake.go`: `AddReactor` and `PrependReactor` append to
  `ReactionChain` with no lock; `Invokes` reads `ReactionChain` under `c.Lock`.
- A scan of the test files (`Run`, 2026-11-29, output kept) found one site where a
  `PrependReactor` follows a `pod.Start` with no `Stop` between: the test above. `internal/probe`
  holds 21 `PrependReactor` calls in all.
- `Run`, 2026-11-30 and 2026-12-01, with gofloor `v0.2.0`, on a copy of the tree after Task
  4's Step 6: the full scan (`PrependReactor` in the test files of `internal` and `e2e`, which
  hold no `AddReactor`) lists 33 lines, 21 in `internal/probe`, 1 in `internal/cluster`, 11 in
  `internal/watch` and none in `e2e`. Seven of the eleven followed a helper's start with no
  `Stop` between, and no race was seen at them. With Task 4's Step 7 applied (43 lines added
  and 37 removed in four test files): `go vet ./...` exit 0 with no tag and under `cluster`,
  `e2e` and `mirror`; `go test -race -count=1 ./internal/watch` `ok` in 39.5 s; each of the
  seven tests 50 times with the race detector, no failure and no race, and each seen to fail
  once by a changed expected value; the five other tests that use `startSteered` 20 times
  each, no failure; `go tool floor check lint` 567 and 94, every rule's count unchanged; and
  every one of the 33 lines then stands before any start on its client. `Read`, the same
  days: after `Start` returns, a watcher calls the client only when a test calls `Transition`,
  `Restart` or `WriteEvents` or ends a watch, so no call was in flight at the seven, and the
  race detector cannot show the old order.

## The plan's own commands, tried

`Run`, 2026-11-29, from the plan's words alone:

- The race fix as Task 4 describes it: `go vet` exit 0; the test once `ok`; 1000 iterations clean
  (157.1 s); `go tool floor check test` gives `compromised ok`, `build ok` and `test ok` in both
  modules and `Result: PASS`. The root module's seed changed with the code and `proofs`' did not.
- `thelper` on one file, `cmd/rollproof/workflowcommands_test.go` (four findings): the rule's count
  fell by exactly four, no other count moved, and `go test ./cmd/rollproof` printed `ok`.
- The four kept steps of `rollproof-unit.yml` run on this machine: the amd64 and the arm64 binaries
  build and are statically linked (`file-5.48`); the arm64 binary was built and never run.
- Every command the plan gave a person to type on 2026-11-29 (71) parses in fish 4.9.3, and the
  harmless ones run there, the single-quoted `$` of the race loop included. The plan's commands were
  parsed again with `fish -n` on 2026-11-30 and 2026-12-01 (Run): all parse but the six kinds that
  carry a placeholder in angle brackets, and those parse once the placeholder is filled.
- Three of the code changes the plan prescribes, each applied on a copy and read through the floor
  (`Run`, 2026-11-29):
  - Task 13's block for `exitAfterDefer`, with no `defer` and `stop` called on both paths: the
    root's `gocritic` block fell from 4 to 3; `go test -race ./fixtures/service` printed `ok`;
    `go vet` exited 0. That block tested `stop` for nil. With gofloor `v0.2.0` it gives `crap` a
    fourteenth finding,
    `main has 5 branches; tests run 0 of its 13 statements and must run at least 1`. The block that
    Task 13 gives now, with `stop := func() {}`, keeps the thirteen; with either block `gocritic`
    falls from 4 to 3 in the root, and no other rule's count moves (`Run`, 2026-12-01, each on a
    copy of the tree after `fix`: the whole check, 120.6 s and 119.6 s).
  - Task 16's block for the proxy proof, both writes checked with `c.fail`: the `proofs` blocks of
    `ineffassign` and `wastedassign` are gone and its `staticcheck` block holds 1;
    `go -C proofs vet ./...` exited 0. (`go vet ./proofs/...` from the root is not a pattern of the
    root module: it exits 1 at once.)
  - Task 4's split of `startWatcherWith` into `watcherClient`, `newWatcherClient` and
    `startWatcherOn`, with `serveLogs` before the start in `watchLogs`: `go vet ./internal/watch`
    exited 0; `go test -race ./internal/watch` printed `ok` in 40.6 s with no race report; no
    lint count moved (566 in the root and 91 in `proofs`, after the three blocks above).

`Run`, 2026-11-30, on a copy, with gofloor `v0.2.0`: Task 22's shapes, each on a copy of the tree
after Task 1's steps and `fix`, with `floor.json` (section "At `v0.2.0`"):

- The four splits as Steps 2 to 5 give them, with no test changed: `go test -race -count=1` of
  `./fixtures/service`, `./internal/config` and `./internal/probe` printed `ok`; `go vet ./...`
  and its three tagged forms exited 0; lint stayed at 567 and 94 with every rule's count
  unchanged, after a first comment in `internal/config/load.go` that put `tag` after the word
  "tag" added one `dupword` finding and was reworded. `go tool floor check crap` gave
  `9 findings; 668 functions judged`: 13 to 9, the four gone and their 13 new functions judged.
- The tests of the nine as Steps 6 to 10 give them, with the two moved bodies and the two
  variables: `go test -race -count=1` of the five packages printed `ok`, and each new test passed
  20 times with `-race`; `go vet ./...` and its three tagged forms exited 0; the first draft of the
  tests added seven lint findings (`gofumpt` 1, `modernize` 6), and the forms of Task 22 removed
  them; `go.mod` and `go.sum` did not change. Without the two margin tests `Create` ran 52 of its
  61 statements and `setUp` 54 of its 65; with them, 55 and 62. These counts come from a
  measuring run made by hand, since the floor prints none for a function it passes.
- The three checks that confirm them, as the section "At `v0.2.0`" gives their clocks: the four
  splits, `crap` 13 to 9; the nine, `crap` 13 to 4, lint unchanged at 567 and 94; both,
  `crap ok` with `670 functions judged`, lint unchanged.
- The size of those changes, counted between the copies (Run, 2026-12-01): the four splits, 297
  lines added and 182 removed in four files; the nine, 71 added and 44 removed in the three files
  that are not test files, 13 and 3 of them in `internal/images/images.go`, and 994 lines of test
  code in five files, 664 of them in `internal/cluster/create_test.go` and the new
  `internal/images/store_test.go`. The two tests kept for margin, with the helper one of them
  brought, are about 130 of those lines.
- From the plan's words alone, on a fresh copy of `f4fdd61` (22:57 to 23:30): Tasks 1 to 4 as
  written, where every expected line held (the pin, the toolchain line and the raises;
  `check vulnerabilities` with `Result: PASS`; `init`'s nine lines; `floor.json` and its one entry;
  `fix`, 68 and 8 files; the baseline, 567 and 94, `crap` with 13 findings of 655 functions judged,
  `Result: FAIL (lint, crap)`; the race in the first run of 200; 1000 iterations clean in 155.9 s;
  `check test` with `Result: PASS`); then Task 22's Steps 2, 3, 6 and 9 and, of its Step 8, the
  helpers and the first two tests. `crap`'s count read 12 after Step 2 and 11 after Step 3, each in
  a whole check, and 5 at the end, the eight findings of those steps gone; every branch count those
  steps state was counted the same; lint stayed at 567 and 94, rule by rule; and six of the new
  tests were each seen to fail once by a changed expected value.
- Not run: the same on a tree with the fixes of Tasks 4 to 21 in it, which is the tree Task 22
  meets; any test behind `cluster`, `e2e` or `mirror`; any host but linux/amd64.

## At `v0.2.0`

`Run`, 2026-11-30, with gofloor `v0.2.0`, in copies of `f4fdd61`; the clock is EST. The first
copy took Task 1's Steps 3 to 7 and `fix` (Step 8's `go mod tidy -diff` was not run there), then
the whole check with no `floor.json`, then with `floor.json` holding decision 15's setting on one
line. A second, fresh copy took the pin, the two toolchain lines and `init`. The third and the
fourth hold the first copy's changes up to `fix`: the third, with no `floor.json`, ran
`check vulnerabilities`; the fourth, with `floor.json` in the six lines of Task 2's Step 7, ran
`check tidy`, `check lint` and `check test`. The last four rows are copies of the first, after its
whole check with `floor.json`, on which Task 22's shapes were tried: in the third of them the five
dropped errors of decision 10 are assigned to `_`, and in the fourth they are suppressed, as Task 22
writes them.

| Command | Start | End | Elapsed | Exit | What it showed |
|---|---|---|---|---|---|
| `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.2.0` | 20:33:17 | 20:33:29 | 12.3 s | 0 | downloaded the module; `go: added github.com/nzneit/gofloor v0.2.0` |
| `go get toolchain@go1.27.4` | 20:33:50 | 20:33:50 | 0.3 s | 0 | `go: added toolchain go1.27.4` |
| `go -C proofs get toolchain@go1.27.4` | 20:33:50 | 20:33:50 | 0.2 s | 0 | `go: added toolchain go1.27.4` |
| `go get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2` | 20:33:50 | 20:33:51 | 0.4 s | 0 | the six upgrades of 2026-11-29 |
| `go -C proofs get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2` | 20:33:51 | 20:33:51 | 0.2 s | 0 | the same six upgrades |
| `go mod tidy` | 20:33:51 | 20:33:51 | 0.1 s | 0 | nothing printed |
| `go -C proofs mod tidy` | 20:33:51 | 20:33:51 | 0.0 s | 0 | nothing printed |
| `go tool floor fix` | 20:34:10 | 20:34:12 | 1.4 s | 0 | `formatted 68 files` root and `8 files` `proofs`; `Result: DONE` |
| `go tool floor check`, no `floor.json` | 20:34:17 | 20:36:42 | 145.4 s | 1 | lint 567 and 94; vulnerabilities ok both; test ok both; `crap` FAIL in both, 13 findings in the root and 125 in `proofs`; `Result: FAIL (lint, crap)` |
| `go tool floor check crap`, with `floor.json` | 20:40:33 | 20:42:07 | 94.1 s | 1 | root `crap FAIL`, `13 findings; 655 functions judged`; `proofs` `crap ok`, `0 functions judged, 354 exempt`; the section below; `Result: FAIL (crap)` |
| `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.2.0` (second copy) | 20:42:32 | 20:42:33 | 0.7 s | 0 | `go: added github.com/nzneit/gofloor v0.2.0`, with no download |
| `go get toolchain@go1.27.4` (second copy) | 20:42:33 | 20:42:33 | 0.2 s | 0 | `go: added toolchain go1.27.4` |
| `go -C proofs get toolchain@go1.27.4` (second copy) | 20:42:33 | 20:42:33 | 0.3 s | 0 | `go: added toolchain go1.27.4` |
| `go tool floor init` (second copy) | 20:42:33 | 20:42:33 | 0.1 s | 0 | the nine lines of Task 2's Step 1; `AGENTS.md` with six bullets |
| `go tool floor check`, with `floor.json` | 21:34:12 | 21:36:04 | 111.8 s | 1 | lint 567 and 94; vulnerabilities ok both; test ok both; root `crap FAIL`, `13 findings; 655 functions judged`; `proofs` `crap ok`, `0 functions judged, 354 exempt`; the section below; `Result: FAIL (lint, crap)` |
| `go tool floor check vulnerabilities` (third copy) | 21:37:35 | 21:38:02 | 26.7 s | 0 | `build ok` and `vulnerabilities ok` in both; `Result: PASS` |
| `go tool floor check tidy` (fourth copy) | 21:38:02 | 21:38:02 | 0.3 s | 0 | `tidy ok` in both; the section below; `Result: PASS` |
| `go tool floor check lint` (fourth copy) | 21:38:02 | 21:38:20 | 17.6 s | 1 | 567 and 94; the section below; `Result: FAIL (lint)` |
| `go tool floor check test` (fourth copy) | 21:38:20 | 21:39:16 | 56.4 s | 0 | `compromised`, `build` and `test` ok in both; the section below; `Result: PASS` |
| `go tool floor check crap`, Task 22's four splits | 21:58:40 | 22:00:15 | 95.3 s | 1 | root `crap FAIL`, `9 findings; 668 functions judged`; `Result: FAIL (crap)` |
| `go tool floor check`, Task 22's tests of the nine | 22:18:56 | 22:20:45 | 109.1 s | 1 | lint 567 and 94; root `crap FAIL`, `4 findings; 657 functions judged`; `Result: FAIL (lint, crap)` |
| `go tool floor check`, both, the five dropped errors assigned to `_` | 22:21:15 | 22:23:22 | 126.6 s | 1 | lint 567 and 94; root `crap ok`, `670 functions judged`; `Result: FAIL (lint)` |
| `go tool floor check`, both, the five dropped errors suppressed, as Task 22 writes them | 23:37:03 | 23:39:23 | 140.1 s | 1 | lint 567 and 94, every rule's count unchanged; `Suppressions in this repo: 5`, `errcheck 5`; root `crap ok`, `670 functions judged`; `Result: FAIL (lint)` |

What did not change from `v0.1.0`:

- The pin: `go.mod` gains the same three lines, `github.com/nzneit/gofloor v0.2.0 // indirect`
  and, at the end, an empty line and `tool github.com/nzneit/gofloor/cmd/floor`; `go.sum` gains
  two lines; `proofs/go.mod` does not name gofloor.
- `fix` formatted 68 files of the root and 8 of `proofs`.
- lint: 567 findings in the root and 94 in `proofs`, each rule's count the one in "The lint
  counts", after `fix`, with `floor.json` and without it.
- `vulnerabilities ok` in both modules at go1.27.4.
- `init` printed the same nine lines and wrote the same four files, `.gitattributes` skipped, but
  for one bullet of `AGENTS.md`: a sixth, "`crap` names a function with too many branches for the
  share of it that tests run. Add tests that run those branches and check their results, or split
  the function. From 30 branches, split it."

Not run: `strict` with `v0.2.0`. The two profiles differ in the two vulnerability dials alone
(gofloor's spec, 6.1), the release pins the same govulncheck 1.10.0 (gofloor's ledger), and `crap`'s
limit is 30 in both profiles (the crap design, 4.4), so the run of 2026-11-29 is the plan's evidence
for `strict`.

`crap`'s block for the root module, as the whole check printed it, the same with `floor.json` and
without it:

```
crap · .
  crap (13): a function has many branches and tests run too few of its statements, or it has 30 branches or more
    Why: branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change.
    Fix: add tests that run more of the function's statements, or split it; from 30 branches only a split clears it
    fixtures/service/main.go:63:6  serve has 30 branches; from 30 branches no test clears it: split it
    fixtures/standin/main.go:235:6  loads has 5 branches; tests run 0 of its 7 statements and must run at least 1
    fixtures/standin/main.go:266:6  main has 10 branches; tests run 0 of its 37 statements and must run at least 16
    hack/fetchhelm/main.go:49:6  main has 6 branches; tests run 0 of its 16 statements and must run at least 3
    hack/fetchhelm/main.go:266:6  printChecksums has 7 branches; tests run 0 of its 21 statements and must run at least 5
    internal/cluster/cluster.go:172:6  Create has 26 branches; tests run 35 of its 61 statements and must run at least 50
    internal/cluster/cluster.go:358:6  writeRegistryFiles has 10 branches; tests run 5 of its 17 statements and must run at least 8
    internal/cluster/cluster.go:497:6  setNamespace has 5 branches; tests run 0 of its 12 statements and must run at least 1
    internal/config/load.go:316:17  decodeError has 31 branches; from 30 branches no test clears it: split it
    internal/config/validate.go:109:6  validate has 36 branches; from 30 branches no test clears it: split it
    internal/images/images.go:39:6  Store has 9 branches; tests run 0 of its 27 statements and must run at least 10
    internal/probe/line.go:56:6  ParseLine has 33 branches; from 30 branches no test clears it: split it
    internal/run/run.go:296:20  setUp has 25 branches; tests run 52 of its 65 statements and must run at least 53
```

`crap` without the exemption and with it, in the whole check:

| `floor.json` | Root | `proofs` | Result |
|---|---|---|---|
| None | FAIL 43.5 s; 13 findings; 655 functions judged | FAIL 0.8 s; 125 findings; 354 functions judged | `Result: FAIL (lint, crap)` |
| Decision 15's | FAIL 39.4 s; 13 findings; 655 functions judged | ok 0.6 s; 0 functions judged, 354 exempt | `Result: FAIL (lint, crap)` |

With `floor.json`, every run of `check` printed this section, whatever the checks named:

```
Not verified, allowed by floor.json
  crap: 354 functions in proofs are exempt
    Reason: Programs run by hand against a cluster.
    Left unchecked: whether tests run the branches of those functions.
```

`crap`'s own time, in the whole check with no `floor.json`: 43.5 s in the root beside `test`'s
46.4 s, and 0.8 s in `proofs` beside `test`'s 2.5 s. The whole check's 145.4 s and 111.8 s are
not compared with the 141.6 s of 2026-11-29 as the cost of `crap`, because the build cache was
warmer on 2026-11-30 than in that day's cold run.

## The hosted runs and the estimate

- `Run`, 2026-11-29 (output kept):
  `gh run list -R nzneit/rollproof --workflow rollproof-unit.yml --limit 6` gave three latest
  pull-request runs of 4 min 49 s, 4 min 54 s and
  4 min 07 s, all `success`.
- `Read`, 2026-11-29, `actions/setup-go` at `d8cbb8045d7f43706b9177cceb36c1f91a6644d5`
  (v7.1.0, the commit `floor.yml` pins): with `go-version-file: go.mod` the action installs the
  version of the `toolchain` directive when there is one, else of the `go` directive; it exports
  `GOTOOLCHAIN=local` to the job, which gofloor replaces for its own commands. `cache` is `true`
  by default and, with no `cache-dependency-path`, the key is a hash of the root `go.sum` over
  `GOMODCACHE` and `GOCACHE`; the cache is saved only when the job succeeds.
- `Read`, 2026-11-29: gofloor's evidence pack says the `floor` job on gofloor's own tree took
  4 min 20 s cold, the checks' user time on rollproof was about 290 s, and the two tools build in
  8.9 s and 3.5 s on 16 cores.
- **Not run, an estimate:** the first `floor` job on a GitHub-hosted 4-CPU Linux runner is 7 to
  11 minutes cold and 4 to 8 minutes once the cache is saved. Its basis: the estimate of
  2026-11-29 for six checks, 6 to 8 minutes cold and 3 to 5 warm, and `crap`'s second run of the
  tests, which took about as long as `test` on this machine of 16 CPUs (`nproc`, Run, 2026-11-30;
  the clocks are in the section "At `v0.2.0`") and is estimated at 1 to 3 minutes on four. The first
  run downloads the go1.27.4
  distribution, both modules' modules, the tools' modules (59 MB and 5 MB), the Go vulnerability
  database that govulncheck reads (section 12, use 2), and the OSV archive (13 MB); none of those
  downloads was timed on a runner.

## The profile

`Run`, 2026-11-29: with `floor.json` holding `{"profile": "strict"}`, `vulnerabilities` failed
with 2 past grace in each module and `Result: FAIL (lint, vulnerabilities)`. The two findings are
`GO-2026-6860` and `GO-2026-6866` in `golang.org/x/net v0.60.0`, the root's at `go.mod:78` and
`proofs`' at `proofs/go.mod:76`, fix `v0.62.0`: `strict` counts any vulnerable module the build
requires, and no code calls the vulnerable part. The plan keeps `standard`.
