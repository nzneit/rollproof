# rollproof: examples for systems that consume messages — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give a team whose system consumes messages a tested start: a shared core for a custom
probe, two examples on RabbitMQ that each pass in a cluster run and fail with a known fault, and
one page that leads from a kind of system to an example. The tool does not change.

**Architecture:** A Go module of its own under `examples/` holds the core
(`internal/msgprobe`), one sample system and two examples. A team writes two functions, `Send`
and `Watch`, and calls `msgprobe.Main`; the core owns the contract's rules on lines, time, silence
and stopping. Cluster runs in the root module's `e2e` package, under a build tag of their own,
run the files under `examples/` as a reader runs them. Pull request 1 carries the design, this
plan and the workflow; pull request 2 carries everything else and its record.

**Tech Stack:** Go 1.27.4; `testing/synctest` for the core's clock; `github.com/rabbitmq/amqp091-go`
v1.17.0 (the newest version that the module proxy listed on 2026-12-09) and `k8s.io/client-go`
v0.37.3 in the examples' module only; RabbitMQ 4 from Docker Hub by digest; Helm 3.22.1 and 4.3.2
from `go run ./hack/fetchhelm`; kind through the tool; GitHub Actions on `ubuntu-24.04`; `bun` 1.3
for one test of the workflow's scripts; `gh` to read a run.

**Spec:** `docs/specs/2026-12-06-message-system-examples-design.md`. A citation of the form
"(spec, 6)" names a section of it. "The tool's design" is
`docs/specs/2026-11-13-rollproof-design.md`. "The contract" is `docs/probe-contract.md`.

## Global Constraints

Every task's requirements include these.

- **The tool does not change** (spec, 1 and 11). No file under `cmd/`, `internal/`, `fixtures/` or
  `hack/` changes, nor `action.yml`, `action.sh`, `Dockerfile`, the root `go.mod` or `go.sum`.
  When an example shows a need for a change to the tool, the task writes the need into
  `PLAN/record.md` under "Needs of the tool" and builds nothing for it.
- **Only these paths change:** `examples/`; in `e2e/`, the files `harness_test.go` (eight helpers
  move out, unchanged), `tools_test.go`, `examples_test.go`, `examples_helpers_test.go` and
  `doc.go`; `.github/workflows/rollproof-examples.yml`; `.github/dependabot.yml`;
  `docs/message-systems.md`; `README.md`, by three lines; `docs/probe-contract.md`, by one line;
  `docs/testing.md`; the tool's design, in sections 12 and 13; the spec's status; this plan's
  folder. A task that needs another path stops and reports it.
- **The quality floor applies in full** (spec, 7). `floor.json` does not change, and no
  `floor.json` is put under `examples/`. Before every commit, run `go tool floor fix` and then
  `go tool floor check`, which must end `Result: PASS` (`AGENTS.md`). Exit code 2, or no
  `Result:` line, is reported and not worked around.
- **The core has no dependency outside the standard library**, its tests included, so that a copy
  of its folder needs nothing (spec, 5 and 7).
- **The limit on the deadline is 8 s**, and the tool gives a custom probe 10 s to stop (spec, 6).
- **The working values** (spec, 7): a deadline of 5 s, `PROBE_EVERY` of `100ms`, `limits.silence`
  of 8 s, a lease of 15 s, a renew deadline of 10 s and a retry period of 0.5 s. Tasks 13 and 14
  fix the last form of the deadline and the limits by the rule of decision 11.
- **No line that the core or a part writes holds `"ok"` before a colon, unless it is a line of
  the contract**, and no line of log text begins with `{` (spec, 6; contract, section 4).
- **A part puts no secret into an error.** The parts of the examples name the broker without its
  login in every error (spec, 6).
- **Nothing of an organization is named** in a committed file (spec, 3). The publication rule of
  the tool's design holds (section 14, point 34, verbatim): "Nothing published may name the
  incubating repository, quote its decision log or cite its research files. Generic mentions of
  the host repository and of its rule files by name may stay."
- **No local path and no identifier of a session or an agent** appears in a committed file. `WORK`
  is a folder outside the repository that the tasks make; give it no absolute path.
- **The style rules of the README** hold for every sentence of `docs/message-systems.md` and of
  the three new lines of the README (section 7 of
  `docs/specs/2026-12-03-readme-landing-page-design.md`): 25 words at most in a sentence; an
  instruction in its own sentence, with its condition first; a list of three or more items is a
  list; three sentences at most in a paragraph or an item; a code block holds what a reader runs
  or writes; "not in the first release" for a limit of the tool.
- **Commands behave the same in bash and in fish:** no unquoted glob, no `VAR=value command`
  (write `env VAR=value command`), no `$(...)`. The `run:` blocks of a workflow, and a shell
  script that a pod runs, are bash or sh and may use their forms.
- **On this workstation the engine is nerdctl.** Put `env KIND_EXPERIMENTAL_PROVIDER=nerdctl
  CGO_ENABLED=0` before every `go test` that starts a cluster and before every `rollproof run`,
  and write `nerdctl` where a command of this plan says `ENGINE`. On a machine with Docker,
  `ENGINE` is `docker`.
- **Verification fails closed** (spec, 9). A check that dies, returns nothing or is skipped is
  not verified, and never a pass. A cluster run that leaves no `result.json` or no closing note
  fails its test. A task reports what it did not verify by name, and `PLAN/record.md` lists it.
- **Git.** Every git command runs on its own: never inside a compound command, a pipe or a
  redirection. Stage the paths that a task names, never `git add -A` or `git add .`. No branch is
  deleted and no history is rewritten.
- **Commits.** One plain sentence that says what changed. No `Co-Authored-By` trailer, no
  "Generated with" line and no session link, whatever a harness reminder asks (spec, 10). The
  command is
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-<name>`.
- **Nothing leaves the machine without the maintainer's word.** No push, no pull request and no
  hosted run. No series of runs is started on GitHub (spec, 10). The stops are in Tasks 1 and 14.
  A `git fetch`, a pull of an image and a `gh` command that only reads need none.
- **Models** (spec, 10). A task's worker and its reviewer run on an Opus or a Sonnet model. One
  agent on a Fable model runs in this plan: the final acceptance of Task 14. Every report of a run
  names the model and the effort of each agent, each read from the run's record and not assumed.
- **Placeholders.** `PLAN` is `docs/plans/2026-12-09-message-system-examples`. `DATE` is the day
  a task runs. In a command, text between angle brackets is a placeholder that the worker
  replaces.
- **British spelling**, as the rest of the repository writes it. Linux only; Apache-2.0.

## Review Focus

The spec implies these and names no test for them. Each has its test in the task that owns the
code. The most likely is first.

1. **A part's error text that looks like an observation.** A client library puts JSON, a quote
   or a line end into an error. The core prints such a text in its own log text. A reader expects
   the run to stay judged by the contract's lines alone: the core's log line holds no `"ok"`
   before a colon, begins with no `{` and is one line (Task 4).
2. **A deadline written without a unit.** A reader writes `value: "5"`. The reader expects a text
   that names the variable and shows the form `5s`, and no probe that runs with a wrong deadline
   (Task 3).
3. **The broker goes away during a run, or is not there at the start.** A reader expects a probe
   that ends with a reason, and not one that hangs: `Watch` returns an error when its queue
   closes, `Send` returns an error for each message, and both name the broker without its login
   (Tasks 7 and 10).
4. **`seen` called from several goroutines at once.** A trace that is a server calls it so by
   nature. A reader expects each message judged once and no data race (Task 4, under the floor's
   race detector).
5. **A request to the probe's server that is not the system's call.** A scanner sends `GET /`, or
   a call comes with no id. A reader expects an answer of the class 4xx, no `seen("")` and no
   line of output (Task 10).

## What this plan does, and what it leaves

| Part of the spec | In this plan | Left for a later design |
| --- | --- | --- |
| The core (5, 6) | Tasks 3 and 4 | Interface B; a deadline above 8 s |
| The sample system, the charts and the two examples (7) | Tasks 2 and 5 to 10 | Examples 3, 4 and 5 |
| The page and the pointers (8) | Tasks 11 and 12 | Nothing |
| Verification (9) | Tasks 1 to 4, 7, 8, 10, 13 and 14 | A real team's trial (spec, 12) |
| Delivery (10) | Tasks 1 and 14 | The merge of each pull request, which is the maintainer's |

**Done when:** pull request 2 is open; each of the four configurations gave its expected verdict
five times in a row on the workstation; the workflow ran once on a hosted runner; the cold reader
reached a pass and then a fail; the agent on a Fable model accepted; and `PLAN/record.md` names
everything that is not verified.

## Decisions made in this plan

The spec left these to the plan. The maintainer may strike any of them.

1. **The plan is a folder under `docs/plans/`**, in eight files, as the plans before it.
2. **The examples' module is named `rollproof-examples`**, as the proofs' module is named
   `rollproof-proofs`. A name with a host would make the core's path one that `go get` can fetch,
   and the spec wants the core copied and not imported.
3. **The core is two units in one package.** A ledger judges: it holds every message, starts each
   deadline and writes every line. A loop sends and stops. The tests of both run in a
   `testing/synctest` bubble, so the core has no clock of its own to pass in.
4. **Rules of the core that the spec left open.** The first message goes out when sending begins.
   A skipped send uses no sequence number. A `Send` that has not returned at its deadline gets the
   error text `Send had not returned when the deadline passed`. `seen_again` counts ids, and
   `unknown` counts calls. A `seen` with an empty id counts as unknown.
5. **The sample system has a readiness check**, `GET /readyz` on port 8080, which answers 200 when
   the broker's connection is open. A rollout then replaces a pod only when the new one can
   consume. It never needs the service that a probe stands in for (spec, 8).
6. **The defaults of the sample system's chart are example 1's**, so a configuration of example 1
   sets the image and the revision alone, as the spec's sketch does.
7. **The names** of "Interfaces between tasks": the queues, the namespaces, the image tags, the
   Service, the header and the lease.
8. **The cluster runs prepare on first use and have no `TestMain`** ("Alternatives considered").
   Eight helpers of the suite's harness move, unchanged, into `e2e/tools_test.go`, which a third
   tag also builds.
9. **Open points 1 and 4 are settled first, by one run with a stock busybox as the probe**
   (Task 2), before any Go code rests on either.
10. **Open point 3's numbers come from every cluster run.** The harness asks the cluster for the
    broker's time to become ready and for its memory, and logs both. A run that could not measure
    says so, and the record then lists the number as not verified.
11. **The rule for the last form of the deadline** (open point 2). `S` is the largest
    `slowest_in_time_ms` of example 2's runs that pass, on the workstation and on the hosted
    runner. The deadline stays 5 s while `S` is below 2,500. Otherwise it is twice `S`, rounded
    up to a whole second, and `limits.silence` is the deadline plus 3 s. `limits.steady` and
    `limits.settle` are each set 2 s above `limits.silence` when its default is not above it.
    Above 8 s the task stops and reports.
12. **RabbitMQ's image** is the newest release of RabbitMQ 4 in its `-alpine` form that Docker Hub
    lists on the day Task 7 runs, named by the digest of the tag's index. The harness holds the
    reference in a constant, and a test holds the page to it.
13. **The workflow is one job that counts its runs.** `go test -run` with a pattern that matches
    nothing exits 0, so a step counts six lines of a passed run and fails on any other number.
    A test with planted faults runs the workflow's two scripts (Task 1).
14. **Pull request 2 comes from a new branch, `message-system-examples-2`**, made from the default
    branch when pull request 1 is merged. When the maintainer says to go on before the merge, the
    branch starts at the tip of `message-system-examples`, and Task 14 merges the default branch
    in.
15. **The record is `PLAN/record.md`**, in the form of a proof's record: what was checked, the
    command, the result, the date.
16. **The effort of each agent is proposed in "The tasks"**, and the maintainer may change any.
17. **The cold reader works on example 1.** Its sample system is set with the queues `billing.in`
    and `billing.out` and the id in the payload's field `invoice`. It runs on a Sonnet model.
18. **Each example's probe holds its own `send` and its own `brokerError`**, about 25 lines that
    are the same in both. An example's folder and the core's folder are all that a team copies
    (spec, 7), so no third folder is shared.
19. **The login is `guest` and `guest`**, as the spec's sketch has it. Task 7 shows whether the
    official image lets it in from another pod, and names the one change to make when it does
    not.
20. **When a Service does not reach a pod that stops** (open point 1), the Service gets
    `publishNotReadyAddresses: true` and the run is made again. When that does not reach it
    either, Task 2 stops and reports, because example 2's trace then needs another design.

## What writing this plan found in the spec

- **"Never passes with nothing run"** (spec, 9) needs more than a step that looks for the folder.
  Decision 13 adds the count.
- **`lag`** (spec, 6) is above 0 only when the probe's own process is starved, which a test of
  the loop cannot make. The ledger takes the time a send was due, and its test gives one that is
  past.
- **"The closing note counts the ids that were seen more than once"** (spec, 11) fixes the unit
  of `seen_again`. The spec gives no unit for `unknown`. Decision 4 gives it one that needs no
  memory for each unknown id.
- **A core's log line that carries a part's error** can break the rule on `"ok"` (spec, 6).
  Review Focus 1 has the test.
- **The Service's reach while the probe stops** matters for one thing: a message in flight at the
  stop in example 2. Task 2 shows it with calls every 0.2 s, where an example's own run would show
  it only in the runs that happen to have a message in flight.
- **The spec's sketch sets `limits.silence` to 8 s** and leaves `limits.steady` at its default of
  10 s. The tool keeps silence shorter than both `limits.steady` and `limits.settle`, so a
  deadline of 7 s or more raises all three. Decision 11 carries it.
- **Whether the official image lets `guest` in from another pod** is part of open point 3. The
  plan does not answer it from memory.
- **The spec's status** says that the maintainer has not yet approved the written form. Task 1
  replaces that sentence at the maintainer's word, with its date.

## File structure

Paths from the repository root.

| Path | Responsibility | Task |
| --- | --- | --- |
| `PLAN/README.md`, `PLAN/01` to `07` | The plan itself | 1 |
| `PLAN/checks/workflow.test.ts` | Runs the workflow's two scripts against planted faults | 1 |
| `.github/workflows/rollproof-examples.yml` | The six cluster runs, started by hand | 1 |
| `PLAN/open-points/service-and-note.yaml` | The run of open points 1 and 4 | 2 |
| `examples/amqp-leader/probe-service/` | A chart: the Service that leads to the probe's pod | 2 |
| `PLAN/record.md` | What each run showed, and what is not verified | 2, 3, 7, 8, 10, 13, 14 |
| `examples/go.mod` | The examples' module | 3 |
| `examples/internal/msgprobe/doc.go`, `settings.go`, `ledger.go` | The package's comment; the two settings and the ids; the judging, the lines, the closing note | 3 |
| `examples/internal/msgprobe/msgprobe.go`, `run.go` | `Send`, `Watch`, `Main`; the loop, the stop, the faults | 4 |
| `examples/system/main.go`, `settings.go`, `consume.go`, `trace.go`, `Dockerfile` | The sample system as several pods that consume | 5 |
| `examples/system/chart/` | The sample system's chart | 6, 9 |
| `examples/amqp-workers/broker/`, `examples/amqp-leader/broker/`, `examples/doc.go`, `examples/layout_test.go` | The broker's chart, twice; what the module holds; the test that holds the two charts to each other | 6 |
| `examples/amqp-workers/probe/`, `rollproof.yaml`, `rollproof-bad.yaml` | Example 1 | 7 |
| `e2e/tools_test.go`, `e2e/harness_test.go` | The helpers that the suite, the mirror job and the examples' runs share, moved out of the suite's harness | 8 |
| `e2e/examples_helpers_test.go` | What the runs read: the closing note, the deadline, the broker's start, a results folder; no tag | 8, 11 |
| `e2e/examples_test.go`, `e2e/doc.go` | The six runs, under the tag `examples` | 8, 10 |
| `examples/system/leader.go` | The election, and the order of the leader's stop | 9 |
| `examples/amqp-leader/probe/`, `rollproof.yaml`, `rollproof-bad.yaml` | Example 2 | 10 |
| `docs/message-systems.md` | The page | 11 |
| `README.md`, `docs/probe-contract.md`, `docs/testing.md`, the tool's design, `.github/dependabot.yml` | The pointers | 12 |
| The spec's status | That the work is built, with the record's place | 1, 14 |

## The tasks

One plan in eight files. Read this file first, then the file of the task at hand. Tasks are
numbered through all files and are done in order.

| File | Tasks | What |
| --- | --- | --- |
| `01-the-workflow.md` | 1 | The workflow, its test, and pull request 1 |
| `02-open-points.md` | 2 | The Service that leads to the probe; open points 1 and 4 |
| `03-the-core.md` | 3 and 4 | The settings and the ledger; the loop and `Main` |
| `04-the-sample-system.md` | 5 and 6 | The consumer; the two charts |
| `05-the-runs-and-example-1.md` | 7 and 8 | Example 1; the harness and its three cluster runs |
| `06-example-2.md` | 9 and 10 | The election; example 2 |
| `07-the-page-and-delivery.md` | 11 to 14 | The page; the pointers; the verification; the acceptance and pull request 2 |

The proposed worker is on an Opus model at high effort for Tasks 3 to 10 and 13, and on a Sonnet
model at high effort for Tasks 1, 2, 11 and 12. Each task's reviewer is on an Opus model at high
effort. Task 13's cold reader is on a Sonnet model at high effort. Task 14's acceptance is on a
Fable model at high effort.

| Task | Title | Rests on | How it is verified | Waits for the maintainer |
| --- | --- | --- | --- | --- |
| 1 | The workflow, and pull request 1 | Nothing | `bun test PLAN/checks` passes; each planted fault was seen to fail first | The spec's approval, the push and the merge |
| 2 | The probe's Service; open points 1 and 4 | 1, on a new branch | One run: calls arrive after the stop was asked, and the last line is in `probe.log` | Only when the Service does not reach the pod |
| 3 | The settings and the ledger | 2 | `go -C examples test ./internal/msgprobe/`; the floor names a third module | No |
| 4 | The loop and `Main` | 3 | The same command; every rule of the spec's section 6 has its test | No |
| 5 | The sample system as consumers | 4 | `go -C examples test ./system/`; the image builds | No |
| 6 | The two charts | 5 | `helm template` under both majors; `TestTheTwoBrokerChartsAreTheSame` | No |
| 7 | Example 1 | 6 | `go -C examples test ./amqp-workers/probe/`; one run by hand passes, and its variant fails | Only when the login is refused twice |
| 8 | The harness, and example 1's three cluster runs | 7 | `go test ./e2e/`; `go vet` under each tag; three cluster runs give their expected verdicts | No |
| 9 | The election | 8 | `go -C examples test ./system/` | No |
| 10 | Example 2 | 9 | `go -C examples test ./amqp-leader/probe/`; three cluster runs give their expected verdicts | No |
| 11 | The page | 10 | The reviewer's reading; `TestThePageNamesTheBrokersImage` | No |
| 12 | The pointers | 11 | Each line is read back by `grep`; the floor passes | No |
| 13 | The verification and its record | 12 | Twenty runs, which fix the deadline; the page's commands in bash and in fish; the cold reader | Only when the rule gives a deadline above 8 s |
| 14 | The hosted run, the acceptance and pull request 2 | 13 | The run's conclusion; the acceptance of the agent on a Fable model | The run, the push and the merge |

## Interfaces between tasks

The names that one task produces and a later one uses. A task's file repeats its own entries in
its Interfaces block, with these words.

### Names

| What | Value |
| --- | --- |
| The module | `rollproof-examples`, in `examples/` |
| The core's import path | `rollproof-examples/internal/msgprobe` |
| The images | `rollproof-example-system:dev`, `rollproof-example-amqp-workers-probe:dev`, `rollproof-example-amqp-leader-probe:dev`, `rollproof-example-rabbitmq:dev` |
| The namespaces | `mq` for the broker, `orders` for the sample system, `rollproof-probe` for the probe |
| The broker | The Helm release `rabbitmq`; the Service `rabbitmq` in `mq`, port 5672; the URL `amqp://guest:guest@rabbitmq.mq:5672/` |
| The queues | `orders.new` for the test messages, `orders.done` for the results of example 1; both are durable (`record.md`, "Open point 3") |
| A test message | Published to the default exchange with the queue's name as its key; `CorrelationId` is the id; the body is `{"order":"ID"}`; the content type is `application/json` |
| The call of example 2 | `POST http://orders-downstream.rollproof-probe/handled` with the header `X-Message-Id: ID`; the probe answers 204 |
| The probe's Service | The Helm release `probe-service`; the Service `orders-downstream` in `rollproof-probe`, port 80 to the pod's port 8080 |
| The lease | `orders`, in the namespace `orders` |
| The cluster of a run of the harness | `rollproof-examples`, from `--name examples` |

### The sample system's settings (Tasks 5, 6 and 9)

The program reads its environment. The chart sets each variable from the value beside it.

| Variable | Chart value | Meaning | Default of the chart |
| --- | --- | --- | --- |
| `AMQP_URL` | `amqpUrl` | The broker. Required | The broker's URL above |
| `QUEUE` | `queue` | The queue that it consumes. Required | `orders.new` |
| `ID_FROM` | `idFrom` | Where a message carries its id: `correlation-id`, or `field:NAME` for the string field `NAME` of a JSON body | `correlation-id` |
| `TRACE` | `trace` | Where a handled message shows: `publish` or `call` | `publish` |
| `RESULT_QUEUE` | `resultQueue` | With `publish`: the queue of the results | `orders.done` |
| `CALL_URL` | `callUrl` | With `call`: the address that it calls | `""` |
| `FAULT` | `fault` | `""`, `ack-on-receipt` (not with `LEADER`) or `keep-lease` (only with `LEADER`) | `""` |
| `FAULT_TAKE` | `faultTake` | With `ack-on-receipt`: how long a stopped pod goes on taking messages | `2s` |
| `LEADER` | `leader` | `true`: the pod consumes only while it holds the lease | `false` |
| `LEASE_NAME` | The release's name | The lease | |
| `POD_NAME`, `POD_NAMESPACE` | The downward API | The pod's identity in the election, and the lease's namespace | |
| `LEASE_DURATION`, `RENEW_DEADLINE`, `RETRY_PERIOD` | `lease.duration`, `lease.renewDeadline`, `lease.retryPeriod` | The election's timings | `15s`, `10s`, `500ms` |
| none | `image.repository`, `image.digest` | The image. Required | |
| none | `revision` | An annotation of the pod's template, so that another value replaces every pod | `""` |
| none | `replicas` | | `2` |

The result carries the id as the message did. With `correlation-id`, the result's
`CorrelationId` or the call's header `X-Message-Id` holds it. With `field:NAME`, the result's
body, or the call's body, is the message's body.

### The closing note (Tasks 3, 4 and 8)

One line of log text: `msgprobe: done`, then these twelve fields as `key=value`, in this order.

| Field | What it counts |
| --- | --- |
| `sent` | Ids for which `Send` was called |
| `in_time` | Ids that were seen within the deadline |
| `late` | Ids that got a line of the class `late` |
| `late_then_handled` | Of those, the ids that were seen afterwards |
| `never_handled` | `late` minus `late_then_handled` |
| `send_failed` | Ids that got a line of the class `send` |
| `skipped` | Sends that were due while a `Send` still ran |
| `seen_again` | Ids that were seen more than once |
| `unknown` | Calls of `seen` with an id that the core never sent |
| `undecided` | Ids with no line when the core ended |
| `slowest_in_time_ms` | The longest time of an id that was seen in time, 0 with none |
| `slowest_late_ms` | The longest time to a first `seen` of an id that was late, 0 with none |

`sent` is always `in_time` + `late` + `send_failed` + `undecided`.

### The cluster runs (Tasks 1, 8, 10, 13 and 14)

The command, from the repository's root:
`go test -tags examples -p 1 -count=1 ./e2e/ -run '^TestExample' -v -timeout 60m`.

| Test | Configuration | Helm | Expected |
| --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-3` and `/helm-4` | `examples/amqp-workers/rollproof.yaml` | both | pass; `slowest_in_time_ms` below half the deadline |
| `TestExampleAMQPWorkersBad/helm-4` | `examples/amqp-workers/rollproof-bad.yaml` | 4 | fail in the deploy's window, class `late`; `never_handled` above 0 |
| `TestExampleAMQPLeader/helm-3` and `/helm-4` | `examples/amqp-leader/rollproof.yaml` | both | pass; `slowest_in_time_ms` below half the deadline |
| `TestExampleAMQPLeaderBad/helm-4` | `examples/amqp-leader/rollproof-bad.yaml` | 4 | fail in the deploy's window, class `late` |

The workflow counts the lines `    --- PASS: TestExample<Name>/helm-<3 or 4> ` of this command's
output, and wants six.

### Files that pass between tasks

- **`PLAN/record.md`** (Task 2, added to by Tasks 3, 7, 8, 10, 13 and 14). Its headings: "Open point 1", "Open
  point 2", "Open point 3", "Open point 4", "The floor and the third module", "The cluster runs",
  "The page's commands", "The cold reader", "The hosted run", "Needs of the tool", "Not
  verified", "The agents".
- **`WORK/`**: commit messages as `msg-<name>`, and the output of each run that the record cites.

---

## Alternatives considered

### `examples/internal/msgprobe`

This section is the spec's section 5, unchanged.

Common case: a probe author who knows the client of their own broker wants numbered test messages sent at a steady rate and each one judged, without learning the contract's rules on time, silence and stopping.

**A. Two functions**

- `type Send func(ctx context.Context, id string) error`
- `type Watch func(ctx context.Context, seen func(id string)) error`
- `func Main(send Send, watch Watch) int`

**B. Two programs joined by pipes**

- `msgprobe --deadline 5s --send 'COMMAND' --watch 'COMMAND'`
- The send program reads one id on each line of its standard input and sends a message for it.
- The watch program prints the id of each handled message, one on a line.

**C. A ledger that the caller drives** (expected to lose)

- `func NewLedger(out io.Writer, deadline time.Duration) *Ledger`
- `func (l *Ledger) Sent(id string)`
- `func (l *Ledger) Seen(id string)`
- `func (l *Ledger) Close(ctx context.Context) error`

```
// A. AMQP in, and a message that comes out.
send := func(ctx context.Context, id string) error {
    return ch.PublishWithContext(ctx, "orders", "new", false, false,
        amqp.Publishing{CorrelationId: id, Body: order(id)})
}
watch := func(ctx context.Context, seen func(string)) error {
    for {
        select {
        case <-ctx.Done():
            return nil
        case m, open := <-results:
            if !open {
                return errors.New("the queue of results closed")
            }
            seen(m.CorrelationId)
        }
    }
}
os.Exit(msgprobe.Main(send, watch))

// A. Another trace: the probe is the service that the system calls.
watch := func(ctx context.Context, seen func(string)) error {
    return serve(ctx, ":8080", func(r *http.Request) { seen(r.Header.Get("X-Order-Id")) })
}

# B. MQTT with the broker's stock clients, in the configuration's probe.custom.args.
- --deadline=5s
- --send=sh -c 'while read id; do mosquitto_pub -h broker.mq -t in -m "$id"; done'
- --watch=mosquitto_sub -h broker.mq -t out

# B. A team that writes Java.
- --deadline=5s
- --send=java -cp parts.jar Send
- --watch=java -cp parts.jar Watch

// C. The caller owns the loop, the rate and the stop.
led := msgprobe.NewLedger(os.Stdout, 5*time.Second)
for range tick { id := next(); publish(id); led.Sent(id) }

// C. Elsewhere, where the caller reads the trace.
for m := range results { led.Seen(m.CorrelationId) }
```

| | A. Two functions | B. Two programs | C. Ledger |
| --- | --- | --- | --- |
| Ease of use for the common caller | About 40 lines of Go around the team's client | Any language, or two shell lines where a stock client exists; the team builds an image that holds the core and both programs | The caller writes the loop, the rate and the stop |
| Interface size | Two function types and one call | Two flags and two line formats | Four calls, with an order |
| Generality | Covers the five examples, the gRPC stream included | Covers the five; a trace that is a server must be a program | Anything |
| Information hidden | The contract's rules on time, silence and stopping | The same, and the language | The format of a line only |
| Implementation simplicity | One package in one process | It starts two child processes and supervises them | The simplest |
| Efficiency | In one process | One write to a pipe for each message, which is enough at tens a second | In one process |

Third design: not needed; A leaves the caller two functions and one call.

Pick: A.

Losers: B, because it makes a command line and two line formats a public contract before a release exists, it adds two child processes to supervise, and both examples of the first slice need a program for each part either way.

Losers: C, because it leaves to the caller the very parts that the core exists to hide.

### `examples/system`

Common case: an example's configuration says, in the values of one chart, how the sample system behaves in that example.

**A. One program, set by its environment**

- `QUEUE`, `TRACE`, `LEADER`, `FAULT`, and the rest of "The sample system's settings"
- one chart, whose values set them

```
# Example 2, in rollproof.yaml.
values:
  - leader: true
    trace: call
    callUrl: http://orders-downstream.rollproof-probe/handled

# Its variant with the fault: one more line.
    fault: keep-lease
```

**B. One program for each example** (expected to lose)

- `examples/system/workers` and `examples/system/leader`, each with a chart
- a fault is a second image, built with a flag

```
chart: ../system/leader/chart

images:
  system-bad: { local: rollproof-example-leader:keeps-lease }
```

**C. One program that reads a file of rules**

- `system --rules /etc/system/rules.yaml`, from a ConfigMap of the chart

```
values:
  - rules: |
      consume: { queue: orders.new, leader: true }
      trace: { call: http://orders-downstream.rollproof-probe/handled }
```

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | A value for each difference | A chart and an image to choose | A second file format inside the first |
| Interface size | Twelve variables, of which an example sets four at most | Two programs, two charts, four images | One flag and one format |
| Generality | The cold reader's system is three other values | A third system is a third program | The same as A |
| Information hidden | The client's calls and the election | The same, twice | The same |
| Implementation simplicity | One loop with two traces | The loop twice | A parser more than A |
| Efficiency | The same | The same | The same |

Third design: not needed; A leaves the caller one value for each difference.

Pick: A.

Losers: B, because it writes the consume loop twice and makes a fault a second image, where the spec has one image for both releases. C, because twelve settings do not need a format of their own.

### `examples/amqp-workers/probe` and `examples/amqp-leader/probe`

Common case: a team opens one file, puts calls to its own client into the bodies of two functions, and builds the image.

**A. One `main.go` with two named functions**

- `func send(ch publisher, queue, url string) msgprobe.Send`
- `func watch(results <-chan amqp.Delivery, url string) msgprobe.Watch`
- `main` dials, declares the queues and calls `msgprobe.Main`

```
os.Exit(msgprobe.Main(send(ch, "orders.new", url), watch(results, url)))
```

**B. A type with a lifecycle** (expected to lose)

- `type Parts interface { Open(ctx context.Context) error; Send(ctx context.Context, id string) error; Watch(ctx context.Context, seen func(string)) error; Close() error }`
- `func MainOf(p Parts) int` in the core

```
os.Exit(msgprobe.MainOf(&amqpParts{url: os.Getenv("AMQP_URL")}))
```

**C. Two closures inside `main`, as the spec's sketch**

- no named function

```
send := func(ctx context.Context, id string) error { return ch.PublishWithContext(...) }
os.Exit(msgprobe.Main(send, watch))
```

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | Two bodies to change, in one file | Four methods to write, and their order to learn | Two bodies to change |
| Interface size | Two functions | Four methods and a second call of the core | None |
| Generality | Each function takes what it uses, so a fake stands in for the client | The same | A closure over a live channel has no stand-in |
| Information hidden | Nothing: the file is the team's to read | When the core opens and closes the client | Nothing |
| Implementation simplicity | About 60 lines | About 90, and a change to the core | About 40 |
| Efficiency | The same | The same | The same |

Third design: not needed; A leaves the caller two bodies.

Pick: A.

Losers: B, because it adds a second way to call the core for two functions. C, because its parts cannot be tested without a broker, and the floor then judges a `main` of many branches that no test runs.

### `e2e/examples_test.go`

Common case: the maintainer makes the six cluster runs with one command, on the workstation or in the workflow.

**A. A tag of its own, and preparation on first use**

- `//go:build examples`
- `func prepareExamples(t *testing.T)`, which `runExample` calls and which works once
- `func runExample(t *testing.T, config, helm string) exampleResult`

```
go test -tags examples -p 1 -count=1 ./e2e/ -run '^TestExample' -v -timeout 60m
```

**B. Rows of the suite** (expected to lose)

- `//go:build e2e`; the suite's `TestMain` builds the examples' images too

```
go test -tags e2e -p 1 ./e2e/ -run '^TestExample' -v -timeout 60m
```

**C. A tag and a `TestMain` of its own**

- `//go:build examples && !e2e && !mirror`

```
go test -tags examples -p 1 ./e2e/ -v -timeout 60m
```

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | One command | One command | One command |
| Interface size | One tag | No new tag | One tag, and a rule on which tags go together |
| Generality | Builds with either other tag beside it | The same | With a second tag, its tests are left out without a word |
| Information hidden | What must be built, and when | The same | The same |
| Implementation simplicity | A `sync.Once` | Three more builds and a pull in every run of the suite | A second `TestMain` and the tag rule |
| Efficiency | Builds only when an example's test runs | Every run of the suite pays | Builds once |

Third design: not needed; A leaves the caller one command.

Pick: A.

Losers: B, because the spec asks for a tag of its own and the suite's two and a half hours gain nothing from the builds. C, because a run with two tags passes with nothing run, which the spec forbids.

### `.github/workflows/rollproof-examples.yml`

Common case: the maintainer starts the workflow on a branch and reads one conclusion.

**A. No input, one job, six runs and a count**

- `on: workflow_dispatch`

```
gh workflow run rollproof-examples.yml --ref message-system-examples-2
```

**B. An input that names one example** (expected to lose)

- `on: workflow_dispatch`, `inputs.example`

```
gh workflow run rollproof-examples.yml --ref message-system-examples-2 -f example=amqp-leader
```

**C. A matrix, one job for each run**

- `strategy.matrix` of six cells

```
gh workflow run rollproof-examples.yml --ref message-system-examples-2
```

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | Nothing to name; one conclusion | An example to name; a pass of one reads as a pass of all | Six conclusions to read |
| Interface size | No input | One input | No input |
| Generality | The six runs of the spec | Any one of them, which no task needs | The same six |
| Information hidden | Which runs there are, and how many | Nothing | The same as A |
| Implementation simplicity | One job and a count | A job, an input and a count that depends on it | Six jobs that each build the images |
| Efficiency | About 30 minutes of one runner | Less for one example | Six runners at once, and six builds |

Third design: not needed; A leaves the caller nothing to name.

Pick: A.

Losers: B, because the spec's record wants all six and an input lets a run that made two stand for them. C, because six jobs build the images six times, and a cell that is cancelled leaves five green ones to be misread.

Design delta: neutral, because the one change to code that exists moves eight helpers of the suite's harness, unchanged, into a file that a third tag also builds.
