# The quality floor's adoption

## Question

Does gofloor 0.2.0's `standard` profile reach `PASS` on rollproof, and what do the fixes, the
suppressions and the exemption of the programs under `proofs` from the check `crap` cost?

## Machine and versions

- Linux on amd64, with 16 CPUs (`nproc`, read on 2026-12-01).
- Go 1.27.4, the `toolchain` line of both modules (`go version` in the root module printed
  `go version go1.27.4 linux/amd64`).
- gofloor v0.2.0, pinned as a tool in the root module; the header of each of the five runs read
  `floor v0.2.0 · profile standard · go1.27.4 · target linux/amd64`.
- golangci-lint 2.15.0 and govulncheck 1.10.0, which gofloor builds, as gofloor's ledger at
  `v0.2.0` names them.
- The date: 2026-12-01, for Tasks 1 to 23. Every time in this record is UTC.
- The unit job's Go: 1.27.4, as its log names it: its line of `go version` reads
  `go1.27.4 linux/amd64`, and the line `Successfully set up Go version` repeats the workflow's
  `1.27`.

## Method

The plan's Tasks 1 to 22 ran in order on the branch `gofloor-adoption`, each reviewed before the
next began, from Task 1's first clock reading at 2026-12-01T06:56:12Z. The commands are written as
a person types them in the repository's root; `WORK` is a folder outside the repository. Every
task ended with `git diff --cached --name-only` and a commit of the paths it names: one commit
each, but three for Task 2 and nine for Task 22.

1. Task 1, after the stop for the word to download:
   `date -u +%Y-%m-%dT%H:%M:%SZ > WORK/adoption-start`;
   `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.2.0`; `go get toolchain@go1.27.4`;
   `go get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2`; the same two in
   `proofs`, `go -C proofs get toolchain@go1.27.4` and
   `go -C proofs get golang.org/x/net@v0.60.0 github.com/klauspost/compress@v1.20.2`;
   `go mod tidy` and `go -C proofs mod tidy`; `go mod tidy -diff` and `go -C proofs mod tidy -diff`;
   `go tool floor check vulnerabilities`.
2. Task 2: `go tool floor init`; the second `gomod` entry, for `/proofs`, in
   `.github/dependabot.yml`, parsed with
   `python3 -c 'import yaml,sys; yaml.safe_load(open(sys.argv[1]))' .github/dependabot.yml`;
   `floor.json`, the exemption of `proofs` from `crap` with its reason; `go tool floor check tidy`.
3. Task 3: `go tool floor fix`; `git status --porcelain` and `git diff --stat`; `gofmt -l .` and
   `gofmt -l proofs`; `go tool floor check`, whose counts are `WORK/lint-baseline`.
4. Task 4:
   `env CGO_ENABLED=1 go test -race -count=200 -run 'TestPodEvidenceWhenThePodCannotBeRead$' ./internal/probe`,
   which showed the race; the reactor installed before `Start` and turned on after it; the same
   command with `-count=1000`; `go tool floor check test`; the scan,
   `grep -rn 'PrependReactor' --include='*_test.go' internal e2e`; and in `internal/watch` every
   other reactor that followed a start installed before its watcher starts.
5. Tasks 5 to 21, one rule each, `ineffassign` and `wastedassign` together in Task 16, in this
   order: `thelper`, `modernize`, `noctx`, `forcetypeassert`, `errorlint`, `predeclared`,
   `musttag`, `exhaustive`, `gocritic`, `errchkjson`, `dupword`, `ineffassign` and
   `wastedassign`, `unparam`, `unused`, `staticcheck`, `nilerr`, `errcheck`. Each began with
   `go tool floor check lint` and read its rule's block; fixed each finding, or suppressed it with
   `//nolint:<rule> // <reason>` where its file allows; ran the tests of the packages it changed
   and, where a change reached code behind a build tag, `go vet` under that tag
   (`go vet -tags e2e ./...` and its like); and ended with `go tool floor check`: the rule's
   block gone, and every other count as `WORK/counts` holds it. Task 11 ran the tests that pin
   the JSON keys before and after the tags; Task 19 wrote the Unicode escapes with a Python
   script; Task 21 ran `go tool floor fix` once more, to format its own edits, and listed the
   suppressions with `grep -rn '//nolint:' --include='*.go' .` into `WORK/suppressions`.
6. Task 22: `go tool floor check crap`, whose block is `WORK/crap-start`; four splits, one commit
   each; then the tests of five packages, with `main` moved to a function `run` in two programs
   and two variables in `internal/images`, one commit each. Each new test was run with
   `go test -race -count=1` and seen to fail once by a changed expected value, in the form
   `go test -race -count=1 -run '^TestLoads$' ./fixtures/standin`. `go tool floor check` ran
   before each of the nine commits, and once more after the last, in Step 12. The check before
   the ninth commit was the first `Result: PASS`; Step 12's run was the first on the committed
   tree.

Then Task 23, on the tree of Task 22's last commit, `ed8a5e6`, with nothing changed: the whole
check five times in a row, each between two clock readings,

```
date -u +%Y-%m-%dT%H:%M:%SZ > WORK/pass-start
go tool floor check
date -u +%Y-%m-%dT%H:%M:%SZ > WORK/pass-end
```

each run's line written to `WORK/passes` before the next run began; and the time to green, from
the end of the first run:

```
python3 -I -c 'import sys; from datetime import datetime; a=datetime.fromisoformat(open(sys.argv[1]).read().strip()); b=datetime.fromisoformat(sys.argv[2]); print(b-a)' WORK/adoption-start 2026-12-01T12:30:17Z
```

## Result

### The five runs

Each of the five runs exited 0 and ended `Result: PASS`. `WORK/passes` holds one line per run:
its number, its start, its end, the root module's seed, the `proofs` seed and its `Result:` line.

```
1 2026-12-01T12:28:28Z 2026-12-01T12:30:17Z 1538640323671420977 2693583486896919129 Result: PASS
2 2026-12-01T12:30:17Z 2026-12-01T12:32:04Z 1538640323671420977 2693583486896919129 Result: PASS
3 2026-12-01T12:32:04Z 2026-12-01T12:33:54Z 1538640323671420977 2693583486896919129 Result: PASS
4 2026-12-01T12:33:54Z 2026-12-01T12:35:42Z 1538640323671420977 2693583486896919129 Result: PASS
5 2026-12-01T12:35:42Z 2026-12-01T12:37:30Z 1538640323671420977 2693583486896919129 Result: PASS
```

In each run all seven checks read `ok` in both modules, the root's `crap` line with
`671 functions judged` and the `crap` line of `proofs` with `0 functions judged, 354 exempt`; no
line read `gap`, and no run printed the section `Not verified on this host`; the section
`Not verified, allowed by floor.json` held its one entry,
`crap: 354 functions in proofs are exempt`; and `Suppressions in this repo` read 163,
`errcheck 127` among them. Each module's seed
was the same in all five runs, and the same as at Task 22's Step 12, the first `PASS` on the
committed tree, so the code did not change from that run to the last of the five. The runs took
107 to 110 seconds.

After the five runs, one commit changed comments, two reasons of suppressions, three tags, one
test's guard and one message, and the check of that tree read `Result: PASS`, exit 0, with the
seeds 7743843671071285487 for the root module and 8876318535983577793 for `proofs`.

Named gaps: none.

Not verified by `crap`: the 354 functions under `proofs`, which `floor.json` exempts with the
reason "Programs run by hand against a cluster."

Not run by the floor: the tests behind the build tags `cluster`, `e2e` and `mirror`. Each run's
`test` line says they were compiled and not run (gofloor's spec, 5, rule 4), and no task of the
adoption ran them. Apart from p10, whose proof is a test the floor runs, the programs under `proofs`
have no tests, and the test of `internal/lab` builds only under the `cluster` tag, so the adoption's
changes to ten of their files (`internal/lab/lab.go` and the programs p01, p01b, p02, p02b, p05,
p08, p11, p12 and p19) are compiled, vetted and linted only.

### The counts

- lint: 567 findings in the root module and 94 in `proofs` at Task 3's baseline, the check after
  `fix`, which formatted 68 files of the root module and 8 of `proofs`; none in each of the five
  runs (`lint ok` in both modules).
- `crap`, in the root module: 13 findings at the baseline (`WORK/lint-baseline`; Task 3's whole
  check printed `13 findings; 655 functions judged`), 14 at Task 22's Step 1 (`WORK/crap-start`;
  that step's check printed `14 findings; 656 functions judged`), and none in the five runs
  (`crap ok`, `671 functions judged`).
- The race showed in the first run of 200 (`WORK/race-run`, Task 4's Step 1). After the fix, 1000
  iterations of the test ran with no race.
- The time to green: 5:34:05, from Task 1's first clock reading, 2026-12-01T06:56:12Z, to the end
  of the first of the five runs, 2026-12-01T12:30:17Z, beside the bar of gofloor's spec, 13.2,
  "about a day". The spec's bar is agent time; this is the elapsed time from Task 1's first clock
  reading to the end of the first of the five runs, which follow the first `PASS` of Task 22's
  Step 12, taken after the stop for the download word, and an upper bound on the agent time. The
  writing of the plan, on 2026-11-29 and 2026-11-30, which measured the findings and tried Task
  22's changes on a copy, is not in this time. Step 12's run was the first `PASS` on the committed
  tree; Task 22's check before its ninth commit was the first `Result: PASS`.

### The findings, rule by rule

The 18 rules with findings at Task 3's baseline. A rule's total is its root and `proofs` counts in
`WORK/lint-baseline` added together, plus the findings that `WORK/counts` shows another task's fix
added to it, and it shows none, so each total is the rule's count in `measurements.md`, "The lint
counts", column "After, all". Both columns count findings: `Suppressed` is the number of the
rule's findings that the suppressions in the list below cover, and `Fixed` is the rule's total
less its `Suppressed`.

| Rule | Fixed | Suppressed |
|---|---|---|
| `errcheck` | 67 | 122 |
| `modernize` | 114 | 0 |
| `noctx` | 68 | 1 |
| `thelper` | 123 | 0 |
| `forcetypeassert` | 34 | 7 |
| `errorlint` | 20 | 7 |
| `predeclared` | 19 | 0 |
| `unparam` | 11 | 5 |
| `musttag` | 11 | 1 |
| `staticcheck` | 10 | 0 |
| `exhaustive` | 9 | 0 |
| `unused` | 0 | 15 |
| `gocritic` | 5 | 0 |
| `errchkjson` | 3 | 1 |
| `dupword` | 3 | 0 |
| `ineffassign` | 2 | 0 |
| `wastedassign` | 2 | 0 |
| `nilerr` | 0 | 1 |
| All 18 | 501 | 160 |

Two suppressions each cover two findings on one line (`internal/watch/watcher.go`,
`e2e/config_test.go`), so the 158 suppressions of Tasks 7 to 21 cover the 160 suppressed findings,
and those 158 with the five of Task 22's new code below, the lines of `WORK/suppressions` that
begin with `new`, are the 163 on `Suppressions in this repo`.

The `Fixed` column adds to 501 and the `Suppressed` column to 160: together 661, the 567 and 94
of the baseline, with no finding added. No rule's count differs from `measurements.md`. One
finding was cleared by another rule's task: Task 16's fix of the dead assignment in
`proofs/p19-proxy/main.go`, for `ineffassign` and `wastedassign`, also cleared one `SA4006` of
`staticcheck` (this plan's `README.md`, "What writing this plan found in the spec", item 4). It
counts as fixed in `staticcheck`'s row, whose total stays 10; Task 19 met the other 9. No other
count moved from one rule to another.

### `crap`

One row per line of `WORK/crap-start`, the block of Task 22's Step 1, with the branches each
function had then and what cleared it in Task 22's commits. All fourteen were cleared, and none
is suppressed: `Suppressions in this repo` names no `crap`.

| Function | Branches at the start | Cleared by |
|---|---|---|
| `serve`, `fixtures/service/main.go` | 30 | split |
| `loads`, `fixtures/standin/main.go` | 5 | tests |
| `main`, `fixtures/standin/main.go` | 10 | `main` moved, and tests |
| `main`, `hack/fetchhelm/main.go` | 6 | `main` moved, and tests |
| `printChecksums`, `hack/fetchhelm/main.go` | 7 | tests |
| `hashURL`, `hack/fetchhelm/main.go` | 5 | tests |
| `Create`, `internal/cluster/cluster.go` | 27 | tests |
| `writeRegistryFiles`, `internal/cluster/cluster.go` | 10 | tests |
| `setNamespace`, `internal/cluster/cluster.go` | 5 | tests |
| `decodeError`, `internal/config/load.go` | 31 | split |
| `validate`, `internal/config/validate.go` | 36 | split |
| `Store`, `internal/images/images.go` | 9 | two variables, and tests |
| `ParseLine`, `internal/probe/line.go` | 33 | split |
| `setUp`, `internal/run/run.go` | 25 | tests |

Two lines differ from the thirteen of `measurements.md`, "At `v0.2.0`". `hashURL` is a fourteenth
finding: Task 7 gave its request a context, and the handled error of `NewRequestWithContext` is
its fifth branch; Task 22's Step 7 tests run it through `printChecksums`. `Create` has 27
branches, not 26: Task 14 made `Credentials` return the error of `json.MarshalIndent`, and
`Create` checks it.

### The suppressions' reasons

Every suppression of `WORK/suppressions` that suppresses a finding of the 661, by rule, then file,
with its reason verbatim, some of its text in code spans so that Markdown keeps `<nil>`; a number
in brackets is the count of suppressions that share the rule, the file and the reason. These 158
suppressions cover the 160 findings of the table's `Suppressed` column.

- `errcheck`, `cmd/rollproof/main.go` (11): the process's own output; a failed write has no reader to tell
- `errcheck`, `cmd/rollproof/main_test.go` (9): the helper child's own output; a failed write has no reader to tell
- `errcheck`, `cmd/rollproof/workflowcommands.go` (3): the process's own output; a failed write has no reader to tell
- `errcheck`, `cmd/rollproof/workflowcommands_test.go` (2): a test's fake command writes to the test's buffer; a failed write has no reader to tell
- `errcheck`, `e2e/harness_test.go` (5): a clean-up before the exit that reports the failure; a remove error changes no result
- `errcheck`, `e2e/harness_test.go`: the archives' temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `e2e/harness_test.go`: the image's temporary folder, removed once the image is built; a remove error changes no result
- `errcheck`, `fixtures/probe/main.go`: the body has been read; a close error changes no result
- `errcheck`, `fixtures/probe/main.go` (3): the process's own output; a failed write has no reader to tell
- `errcheck`, `fixtures/probe/main_test.go`: a test's fake server; a failed write has no reader to tell
- `errcheck`, `fixtures/service/main.go` (4): the answer to the client; a failed write means the client has gone, and there is no one else to tell
- `errcheck`, `fixtures/service/main_test.go`: the body has been read; a close error changes no result
- `errcheck`, `fixtures/service/main_test.go`: the dial alone is the check; a close error changes no result
- `errcheck`, `fixtures/standin/main.go`: any answer will do, and its body is not read; a close error changes no result
- `errcheck`, `fixtures/standin/main.go` (3): the process's own output; a failed write has no reader to tell
- `errcheck`, `fixtures/standin/main_test.go`: a test's fake registry; a failed write has no reader to tell
- `errcheck`, `hack/actioncheck/main.go` (2): the process's own output; a failed write has no reader to tell
- `errcheck`, `hack/fetchhelm/main.go`: a temporary file, removed at the end and already gone after the rename; a remove error changes no result
- `errcheck`, `hack/fetchhelm/main.go`: closes the file on the early returns, which fail already; the close of the written file is checked below
- `errcheck`, `hack/fetchhelm/main.go`: the archive is only read; a close error changes no result
- `errcheck`, `hack/fetchhelm/main.go` (4): the body is only read; a close error changes no result
- `errcheck`, `hack/fetchhelm/main.go`: the downloaded archive is a temporary file, removed at the end; a remove error changes no result
- `errcheck`, `hack/fetchhelm/main.go`: the error returned below is the one that counts; a remove error changes no result
- `errcheck`, `hack/fetchhelm/main.go`: the gzip stream is only read; a close error changes no result
- `errcheck`, `hack/fetchhelm/main_test.go` (2): a test's fake server; a failed write has no reader to tell
- `errcheck`, `internal/cluster/registry.go`: only the status is read; a close error changes no result
- `errcheck`, `internal/cluster/registry.go`: the listener only found a free port; a close error changes no result
- `errcheck`, `internal/cluster/runner.go`: the ELF file is only read; a close error changes no result
- `errcheck`, `internal/images/local.go`: a file left behind stays in the run's folder, which Delete removes
- `errcheck`, `internal/images/own.go`: the binary is only read; a close error changes no result
- `errcheck`, `internal/probe/follow.go`: raw warns of its own failed write, as internal/run's probe.log does; the probe has no warning of its own
- `errcheck`, `internal/probe/follow.go`: the close only ends a read that waits; a close error changes no result
- `errcheck`, `internal/probe/follow.go`: the reading of the stream has ended; a close error changes no result
- `errcheck`, `internal/probe/http.go`: the body has been read; a close error changes no result
- `errcheck`, `internal/probe/http.go`: the probe process's own output; a failed write has no reader to tell
- `errcheck`, `internal/probe/pod.go`: halt keeps its Facts and error, and Stop gives them back; Start returns the start's own error
- `errcheck`, `internal/probe/pod.go` (4): the evidence writer warns of its own failed close, as internal/run's does; the probe has no warning of its own
- `errcheck`, `internal/probe/pod.go` (5): the evidence writer warns of its own failed write, as internal/run's does; the probe has no warning of its own
- `errcheck`, `internal/probe/pod.go`: the log has been read; a close error changes no result
- `errcheck`, `internal/probe/pod_test.go`: a test that fails leaves no probe running; a test that expects Stop to fail checks that error itself
- `errcheck`, `internal/probe/pod_test.go`: ends the fake log's stream in a goroutine that can outlive the test; a pipe's writer closes with no error
- `errcheck`, `internal/probe/pod_test.go` (4): the fake log's writer, in a goroutine that can outlive the test; a failed write has no reader to tell
- `errcheck`, `internal/report/evidence.go` (3): the root is only a handle that names are opened through; a close error changes no result
- `errcheck`, `internal/report/result.go`: the error returned below is the one that counts; a remove error changes no result
- `errcheck`, `internal/run/run.go` (2): the process's own output; a failed write has no reader to tell
- `errcheck`, `internal/watch/podlogs.go`: Options.Evidence says its writers' errors are ignored, and internal/run's evidence writer warns of its own failed close
- `errcheck`, `internal/watch/podlogs.go` (2): the stream is only read; a close error changes no result
- `errcheck`, `proofs/internal/lab/lab.go`: only the status is read; a close error changes no result
- `errcheck`, `proofs/internal/lab/lab.go`: the listener only found a free port; a close error changes no result
- `errcheck`, `proofs/p01-registry-order/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p01b-mirror/main.go` (2): a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p01b-mirror/main.go`: only the status is read; a close error changes no result
- `errcheck`, `proofs/p01b-mirror/main.go`: the listener only found a free port; a close error changes no result
- `errcheck`, `proofs/p02-mirror-credentials/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p02-mirror-credentials/main.go`: only the status is read; a close error changes no result
- `errcheck`, `proofs/p02-mirror-credentials/main.go`: the listener only found a free port; a close error changes no result
- `errcheck`, `proofs/p02b-mirror-forms/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p02b-mirror-forms/main.go`: only the status and a header are read; a close error changes no result
- `errcheck`, `proofs/p02b-mirror-forms/main.go` (2): only the status is read; a close error changes no result
- `errcheck`, `proofs/p02b-mirror-forms/main.go`: the body has been read; a close error changes no result
- `errcheck`, `proofs/p02b-mirror-forms/main.go`: the listener only found a free port; a close error changes no result
- `errcheck`, `proofs/p02b-mirror-forms/main.go`: the next crictl inspecti judges whether the image is gone; this call's error changes nothing
- `errcheck`, `proofs/p05-helm-cli/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p08-kind-library/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p11-log-rotation/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `errcheck`, `proofs/p11-log-rotation/main.go`: the log stream is only read; a close error changes no result
- `errcheck`, `proofs/p12-keys/main.go`: every return below calls down and reports its error; this deferred call is for a panic
- `errcheck`, `proofs/p12-keys/main.go`: the file is only read; a close error changes no result
- `errcheck`, `proofs/p19-proxy/main.go`: a temporary folder, removed at the end; a remove error changes no result
- `noctx`, `internal/deploy/command.go`: Run stops the process group itself when ctx ends: SIGTERM, then SIGKILL after killAfter
- `forcetypeassert`, `internal/report/mask.go`: masked returns a value of v's own type for a struct of this package
- `forcetypeassert`, `internal/watch/watcher.go` (2): Start's informers hold only the typed objects that connections() lists, each a runtime.Object
- `forcetypeassert`, `internal/watch/watcher.go` (3): every type that connections() lists is a metav1.Object
- `errorlint`, `cmd/rollproof/main_test.go`: the test checks that the error comes back unchanged, not wrapped; errors.Is would accept a wrap
- `errorlint`, `proofs/p02-mirror-credentials/main.go`: err can be nil on this path, and `%w` would print `%!w(<nil>)` where `%v` prints `<nil>`
- `errorlint`, `proofs/p02b-mirror-forms/main.go` (3): err can be nil on this path, and `%w` would print `%!w(<nil>)` where `%v` prints `<nil>`
- `errorlint`, `proofs/p11-log-rotation/main.go`: getErr can be nil on this path, and `%w` would print `%!w(<nil>)` where `%v` prints `<nil>`
- `errorlint`, `proofs/p19-proxy/main.go`: err can be nil on this path, and `%w` would print `%!w(<nil>)` where `%v` prints `<nil>`
- `unparam`, `cmd/rollproof/main_test.go`: the test binary runs it as a test, which fixes its signature
- `unparam`, `e2e/config_test.go`: harness_test.go passes other values of r and interval; it builds only under the e2e or mirror tag
- `unparam`, `e2e/config_test.go`: the action type fixes its signature: fixtures_test.go makes it a fixture's action; it builds only under the e2e tag
- `unparam`, `e2e/harness_test.go`: fixtures_test.go reads the result; it builds only under the e2e tag
- `musttag`, `internal/config/substitute_test.go`: the test encodes the configuration only to search its text for a form left behind; no key is read
- `unused`, `e2e/config_test.go`: set by fixtures_test.go and read by harness_test.go, which build only under the e2e or mirror tag
- `unused`, `e2e/harness_test.go` (13): used by the e2e tests, which build only under the e2e tag
- `unused`, `hack/action/action_test.go`: read by action_cluster_test.go, which builds only under the cluster tag
- `errchkjson`, `internal/probe/http.go`: Ms and Lag are millis of a Duration or maxima of those, always finite; Marshal fails on this struct only for NaN or an infinity
- `nilerr`, `internal/run/run.go`: the run goes on without this evidence file; the type's comment says a file that cannot be opened is a warning

Task 22's new code drops these five errors, each with its reason. They suppress no finding of the
661, so the table above does not hold them; `Suppressions in this repo` is the table's
`Suppressed` column and these lines together (decision 10).

- `errcheck`, `fixtures/standin/main.go`: with ExitOnError, Parse returns no error
- `errcheck`, `fixtures/standin/main.go`: a close error changes no result
- `errcheck`, `hack/fetchhelm/main.go`: with ExitOnError, Parse returns no error
- `errcheck`, `hack/fetchhelm/main_test.go`: a test's fake server; a failed write has no reader to tell
- `errcheck`, `internal/cluster/create_test.go`: the listener that httptest made is never used; a close error changes no assertion

Here the table's `Suppressed` column stands for its 158 suppressions, which cover its 160 findings:
158 and these 5 are the 163 that each of the five runs printed on `Suppressions in this repo`.

The first hosted run: 2026-12-01T17:17:37Z to 2026-12-01T17:26:51Z, 0:09:14.

## Decision

The floor is adopted: on the tree of Task 22's last commit, `go tool floor check` ended
`Result: PASS`, exit 0, five times in a row. The profile stays `standard`; `strict` was run once
for evidence on 2026-11-29 and is not adopted (`measurements.md`, "The profile"). The exemption of
`proofs` from `crap` stands, with its reason, "Programs run by hand against a cluster.", and the
354 functions under `proofs` stay not verified by `crap` (decision 15).

Three rules had most of their findings suppressed: `unused`, all 15; `nilerr`, its one; and
`errcheck`, 122 of 189. gofloor's spec, 13.2, makes a rule that mostly earned suppressions a
candidate for removal "before 0.1 ships"; 0.1 has shipped and 0.2.0 is the version adopted, so
each of the three is a candidate for removal in gofloor's next release, and the decision is the
maintainer's. Of `errcheck`'s 122, 48 drop a write whose failure has no reader to tell, 36 a close
and 20 a remove whose error changes no result, 11 a write or a close whose writer warns of its own
failure (the `internal/watch/podlogs.go` reason has the same shape), and 7 have reasons of their
own. By decision 10 each is a `//nolint`, and none is written `_ =`, which `errcheck` does not
report, so that the count per rule is honest.

The finding that every `unused` finding was an artifact of which files a tag set compiles, and
none was dead code (this plan's `README.md`, "What writing this plan found in the spec", item 3),
is repeated here as a candidate for gofloor's next release: `unused` should report a declaration
only when every tag set does. It bears on `unused`'s naming above as a candidate for removal: with
that change to gofloor, `unused` would have had no finding to suppress here.

While the plan ran, it found four more candidates for gofloor's next release, each the
maintainer's decision:

- `thelper` treats as a helper a callback that takes `*testing.T` first and that a table case or a
  helper runs as a subtest's body, so about 48 such callbacks, 32 of them given to
  `underEachHelm`, now report a failure at the shared call line, not at the assertion's.
- `fix`, which runs gofumpt with no local prefix, puts the `proofs` module's own import
  `rollproof-proofs/internal/lab` in the standard library's group, because its first path element
  has no dot.
- `nolintlint` reports a trailing `//nolint` as also covering the next line when that line is one
  "where code or a comment starts in the column where this line's comment begins", in the floor's
  words, so 11 suppressions needed an empty line after them.
- A `//nolint` holds in every tag set, and the 15 `unused` and 3 of the 4 `unparam` suppressions
  answer findings that come only from the tag sets that do not compile a caller: if a
  declaration's last tagged caller goes, no tag set reports it, and `nolintlint` does not either.

Task 22 found no candidate.

The time to green, 5:34:05, is under the spec's bar of about a day, so the assumption below holds.
The findings, the time to a passing check, and the suppressions and the exemption that the
adoption needed, which the Result and the Decision hold, are the numbers that gofloor's `crap`
design asks its release to report (its section 2, ruling 6).

Plan assumed: "The standard profile can reach PASS on rollproof in about a day."
Holds: yes
