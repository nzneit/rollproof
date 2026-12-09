# How rollproof is tested

This page is for a reader who will change the tool and run its tests. The README's first run needs none of it.

## 1. Status

This page is written from section 12 ("How the project tests itself") and section 13 ("Layout, incubation and graduation") of `docs/specs/2026-11-13-rollproof-design.md`, and from the README as it stood on 2026-11-27. The sentences that it received on 2026-12-04 come from the README at commit `cfd7e76`. Section 8 is written from section 9 of `docs/specs/2026-12-06-message-system-examples-design.md` and from `docs/plans/2026-12-09-message-system-examples/record.md`. Where the page and either design differ, that design wins.

The README says what has run, and on which engines.

## 2. The suite

A row is a fixture of the design's section 12, and a step is one of its build order (section 13); the tests' comments name both.

Every fixture of the design's section 12 gives its expected verdict under Helm 3.22.1 and Helm 4.3.2, and the first fixture also on `kindest/node:v1.34.11`, in one run of the suite on 2026-11-19 and 2026-11-20.

On Docker, on GitHub's hosted runners, the whole suite under both Helm majors has run (`docs/proofs/p24-hosted-runner.md`, `docs/proofs/p32-step6-workflows.md`, `docs/proofs/p34-graduation-runs.md`).

To run the suite: `go run ./hack/fetchhelm` fetches under `.tools/` the Helm binaries and, for linux/amd64 only, kubectl 1.37.0, which the suite needs; the suite's first run pulls busybox 1.37.0 by its digest into `.tools/`; `go test -tags e2e -p 1 ./e2e/ -timeout 360m` runs every row under both Helm majors, in about two and a half hours on a workstation.

The variable `ROLLPROOF_E2E_HELM` set to `3` or `4` runs one major, as in `env ROLLPROOF_E2E_HELM=4 go test -tags e2e -p 1 ./e2e/ -timeout 180m`; not set, it runs both.

The fourteenth row's control runs under Helm 3 either way.

On nerdctl, put `env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0` before the command.

## 3. The mirror job

The mirror job, `go test -tags mirror -p 1 ./e2e/ -run TestMirror -v -timeout 60m` (with `env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0` before it on nerdctl), runs the first fixture through a mirror that needs a login, sits under a path and serves TLS from a private authority, with the nodes' route to public registries cut, and then a run whose candidate the mirror lacks.

## 4. The workflows

The workflows are in `.github/workflows/`. Two run on every pull request: `floor.yml`, which gofloor's `init` wrote, runs `go tool floor check` on every pull request and on every push to `main`, and its scan of `vulnerabilities` and `compromised` every Monday at 06:23 UTC and by hand; `rollproof-unit.yml` builds the amd64 and the arm64 binary and checks that each is statically linked. The rest start by hand only: `rollproof-e2e.yml` runs the tests under the build tag `cluster`, and then the suite under Helm 3 on `ubuntu-24.04` and under Helm 4 on `ubuntu-26.04`, side by side, in about 1 hour 30 minutes to 1 hour 50 minutes; `rollproof-mirror.yml` runs the mirror job; `rollproof-action.yml` runs the action's own test: a pass, a fail, and a run cut short by a time limit; `rollproof-go-install.yml` installs the tool with `go install` at the commit of its own run, starts it with a plain step on the first run's file and checks that step's outputs, and it ran on 2026-12-03 (`docs/github-actions.md`, section 9); `rollproof-proofs.yml` runs the proofs that need a hosted runner; `rollproof-examples.yml` runs the six cluster runs of the examples (section 8) on `ubuntu-24.04` with Docker, counts the runs that passed, and fails when another number than six passed or when the commit has no `examples/go.mod` or no `e2e/examples_test.go`.

On Docker, on GitHub's hosted runners, the following have run (`docs/proofs/p24-hosted-runner.md`, `docs/proofs/p32-step6-workflows.md`, `docs/proofs/p34-graduation-runs.md`):

- the tests under the build tag `cluster` of five packages
- the mirror job
- and the action's own test.

## 5. The configuration's keys

Every key of version 1 is built: `registries` and `as` in `images` came with step 5.

## 6. The unit tests

Run the unit tests with `go test ./...`, or with the quality floor, `go tool floor check`, which also runs them with the race detector and in a shuffled order that is the same for the same code, and once more without the race detector to measure which statements they run, for its check `crap`; `floor.json` exempts the programs under `proofs` from that check, with the reason. `AGENTS.md` says what the floor asks before a commit; `docs/plans/2026-11-29-gofloor-adoption/measurements.md` and its `record.md` hold what the adoption measured.

## 7. The proofs and the plans

`docs/proofs/` holds the proofs. A proof settles an open point of section 14 of the design before code rests on it. Its program is under `proofs/`, in the module `rollproof-proofs`, and runs from that folder; its record is under `docs/proofs/`, and `docs/proofs/README.md` lists each record with what the plan assumed and whether it held.

`docs/plans/` holds the implementation plans, each in a folder or a file named for a date. The design's ["Build order"](specs/2026-11-13-rollproof-design.md#build-order) (section 13) says which steps each plan built.

## 8. The examples

The examples under `examples/` are tested in two ways: by unit tests that run with the quality floor, and by six cluster runs that start by hand.

`examples/` is a Go module of its own, `rollproof-examples`. The quality floor finds it as its third module, after `.` and `proofs`, and `go tool floor check` runs its unit tests and its check `crap` with the rest (run, 2026-12-09, `docs/plans/2026-12-09-message-system-examples/record.md`). `floor.json` does not name it. To run its tests alone: `go -C examples test ./...`.

The six cluster runs are in the package `e2e`, under the build tag `examples`, three for each example:

- `TestExampleAMQPWorkers/helm-3` and `/helm-4`, which pass
- `TestExampleAMQPWorkersBad/helm-4`, whose run must give a fail
- `TestExampleAMQPLeader/helm-3` and `/helm-4`, which pass
- `TestExampleAMQPLeaderBad/helm-4`, whose run must give a fail

The runs that pass assert that the slowest message seen in time in the windows that the tool judges is below half the deadline. That figure is the largest `ms` of the lines with `"ok":true` in `evidence/probe.log` whose `t` is at or after the steady window's start in `evidence/windows.json`. The closing note's `slowest_in_time_ms` also counts the install window, whose misses cost nothing, so it is logged beside the figure and not asserted. The runs with a fault assert that the deploy's window fails with the class `late`, and example 1's also that `never_handled` is above 0.

To run them: `go run ./hack/fetchhelm` fetches Helm and kubectl, and then `go test -tags examples -p 1 -count=1 ./e2e/ -run '^TestExample' -v -timeout 60m` runs all six (with `env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0` before it on nerdctl). The first run builds the images and pulls RabbitMQ's image by its digest, so it takes longer.

A run fails its test when `readExample` in `e2e/examples_helpers_test.go` finds no `result.json`, no final verdict in it, no `evidence/probe.log`, no closing note in that log, no `evidence/windows.json`, no start of the steady window, or no line with `"ok":true` from that start on. No test is skipped for it, so a run that left nothing is never a pass.

The record of the examples' runs is `docs/plans/2026-12-09-message-system-examples/record.md`. It lists what is not verified.
