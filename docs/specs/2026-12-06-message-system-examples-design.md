# Examples for systems that consume messages: design

Date: 2026-12-06. Revised on 2026-12-06, after a review.

Status: the maintainer agreed this design section by section, in conversation with an AI session
on a Fable model, between 2026-12-04 and 2026-12-06. A review followed on 2026-12-06: one AI agent
on an Opus model, at extra-high effort, read the whole text against the probe contract, the tool's
design and the repository. The session checked the findings that change the design against their
sources. This text carries the corrections. Section 13 lists the choices that the session made
alone. Section 14 lists what the review changed, what was not taken, and the maintainer's ruling
on the one question that it left. The maintainer approved this written form on 2026-12-09.
On 2026-12-09, after the merge of the first slice, the maintainer ruled that section 9's margin is
read over the judged windows (the text now says so). The maintainer also ruled that section 10's
count of Fable agents stands at one, because it counts the agents that the plan starts and not the
session's controller.
The first slice is built, on 2026-12-09, and its record is
`docs/plans/2026-12-09-message-system-examples/record.md`.
The plan is `docs/plans/2026-12-09-message-system-examples/`.

## 1. Purpose

The maintainer asked how rollproof can be made easier to adopt for teams and repositories that
differ in how they are built and in what matters to their business. The maintainer suspected that
more examples of probes would help, close to real systems in an enterprise cloud and on
constrained clusters at the edge.

**The reader.** An engineer on a team whose system consumes messages from a broker, or holds a
stream to another service. This reader knows the client library of that system. This reader does
not know rollproof's probe contract.

The work succeeds when all four hold:

1. **The reader finds the case.** One page leads from a kind of system to an example.
2. **An example is a start.** The reader copies two folders into a repository of their own. There
   the reader gives the copy a Go module, puts the team's chart in the place of the sample
   system's, changes the two parts and the configuration, and builds the probe's image. Then the
   reader gets a first verdict on a system of their own.
3. **Each example is tested.** Each passes in a cluster run. A variant of it with a known fault
   fails.
4. **The tool does not change.**

## 2. What was found

The findings are of the repository at commit `1f30fae`, read on 2026-12-04.

- **An adopter can copy very little.** There is one configuration that runs
  (`docs/examples/first-run.yaml`, the project's own fixture). There is one sketch in the README
  that cannot run, because it names `registry.example`. A page shows one custom probe, the TCP
  loop in section 2 of `docs/probe-contract.md`. The suite has a second, a fixture that checks an
  HTTP address (`fixtures/probe/main.go`).
- **The suite tests more than the pages show.** It covers the commands driver, a StatefulSet, a
  DaemonSet, a chart that denies traffic by default, a restricted probe namespace, and a mirror
  with a private certificate authority (`e2e/`). None of these is a file that a reader can copy.
- **The built-in probe sends HTTP GET requests.** Anything else is a custom probe (the tool's
  design, section 1, "Who can use it"). No page shows a custom probe for a system that consumes
  messages.
- **The tool's design already allows such a probe.**
  - `setup` commands run before the install, with `KUBECONFIG` set to the test cluster's file.
    The design names "a database, a broker" among the things they are for, and says that such a
    dependency belongs in a namespace of its own (the tool's design, section 7).
  - A line of a probe may carry `t`, the time its check began. The contract says that `t` "is for
    a result that is known late, such as a consumer's" (`docs/probe-contract.md`, section 6).
- **An example can match only part of an environment.** Every run happens in a kind cluster on
  one Linux machine. An existing cluster and other cluster tools are not in the first release
  (the tool's design, section 15). So an example can match a workload's shape, its protocol, its
  path for traffic and its registries. It cannot match the cluster itself.
- **Two limits bear on the edge.** The suite has run on amd64 alone (the tool's design, section
  8). A Service whose traffic policy is local to the node cannot be probed, because probe pods
  run on the control-plane node (`docs/probe-contract.md`, section 9).

## 3. Decisions

The maintainer made these choices between 2026-12-04 and 2026-12-06.

1. **This work is the examples, and the page that leads to them.** "Easier to adopt" has four
   parts: examples; gaps in what the tool can do, such as an existing cluster or a runner without
   privileges; the first release; and a way for a reader to find the case. This work is the
   first and the fourth. Not chosen for this work: the second and the third. Each is a design of
   its own.
2. **The adopters are five kinds of system.** They are real systems, written here in general
   words, so that nothing of an organization is named in a public repository:
   - a system that consumes and produces messages over AMQP 0-9-1, on RabbitMQ;
   - a system that consumes and produces MQTT messages, on one of several brokers;
   - a system that consumes Kafka messages whose values are Avro;
   - a system that consumes a stream of Protobuf messages from another service;
   - a system in which one pod, the leader, consumes alone. A rolling update that handles the
     change of leader badly causes downtime.

   Not chosen: a public reader with no system in view. Also not chosen: to name the systems.
3. **A run fails on a message that is late or lost.** A test message is late when the system has
   not handled it within a deadline. It is lost when the system never handles it. Not chosen: a
   rule on a message that is handled twice, or out of order. A message that the broker delivers a
   second time is normal after a consumer was stopped, so such a rule would fail systems that are
   built correctly.
4. **Where a handled message shows is different from system to system.** A system that also
   produces shows it in the message that comes out. Of the systems that only consume, the
   maintainer knows some that write to a store, some that call another service, and some that
   show it only in metrics or log lines.
5. **A shared core with two replaceable parts, and a few examples.** Section 5 gives the
   interface. Not chosen: five examples that each stand alone, because each would repeat the part
   that is hard to get right, and a team whose pair of broker and trace is not shown would
   rewrite half a probe. Also not chosen: one probe that the project ships and that a team only
   configures. It would be a second product, with every client of a broker or a store as a
   dependency of the project, and it would guess at needs before one team has tried.
6. **The core's interface is two functions** (section 5).
7. **The work is built in slices** (section 4).
8. **Each example of the first slice has a variant with a known fault** (section 7).
9. **After this work, a real team tries an example on a system of its own** (section 12).

**Two readings that the maintainer did not correct.** The session stated both, and the
maintainer went on without a change.

- "A stream of Protobuf messages" is read as a gRPC stream that two services hold between them,
  with no broker. The downtime is a stream that breaks and is not taken up again in time. No
  example of the first slice rests on this reading.
- "A leader pod" is read as several replicas that hold an election, of which one consumes.
  Section 7 builds this reading with a Kubernetes Lease, and the maintainer agreed to that
  section.

## 4. Scope and slices

**Words.** The *way in* is how a test message reaches the system. The *trace* is where a handled
message shows. A *part* is one of the two functions that a team writes (section 5). The *sample
system* is the small program under `examples/system` that an example tests. It is not
`fixtures/standin`, which is the suite's stand-in registry.

**The whole set of examples.** The pairs are chosen so that every way in and every trace appears
at least once. They do not describe the adopters' systems; the MQTT systems of section 3 produce
messages, for example.

| # | Way in | Trace | Who consumes |
| --- | --- | --- | --- |
| 1 | AMQP 0-9-1 on RabbitMQ | a message that comes out | several pods |
| 2 | AMQP 0-9-1 on RabbitMQ | a call to another service | one leader |
| 3 | MQTT | log lines | several pods |
| 4 | Kafka with Avro | a row in a store | a consumer group |
| 5 | a gRPC stream | the stream itself | the two services |

**The first slice** is the core, the page, and examples 1 and 2. The two examples share one
broker. They differ in the trace and in who consumes. This design describes the first slice in
full.

**Later slices** are examples 3, 4 and 5, one at a time, each with a short design and a plan of
its own. This design names them and does not design them. Rows 3 to 5 are reasoned and not run.
Row 5 assumes that the system answers on the stream. For row 3, a trace in log lines can lose the
last lines of a pod that is removed.

## 5. The core's interface

The core is the code that every probe for a message system shares. A team writes the two parts
and calls the core. This is the one interface that a team writes against.

The core is Go code in the folder `examples/internal/msgprobe`. `msgprobe` is a working name.

### `examples/internal/msgprobe`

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

### What the three names mean

- **`Send`** puts one test message that carries `id` into the system under test. The core calls
  it from one goroutine and never twice at once. Its `ctx` ends at the message's deadline. An
  error means that the message was not sent.
- **`Watch`** reads the trace and calls `seen` with the id of each handled message, until `ctx`
  ends. It may call `seen` from any goroutine, more than once for an id, and with an id that the
  core never sent. The core ends `ctx` only when its wait at the stop is over (section 6). A
  return before the tool asked the probe to stop means that the trace can no longer be read.
- **`Main`** runs the probe until the tool stops it, and returns the exit code of the process: 0
  after a stop that the tool asked for, and 1 after a bad setting or after a `Watch` that
  returned before the stop. It reads its settings from the environment (section 6) and writes
  the contract's lines to standard output.

### What follows from A

- **The core is copied, and not imported.** It is under an `internal` folder of the examples' own
  Go module, so no code outside that module can import it. The tool's design rejected a Go
  library as an interface to the tool, because it "makes a Go API a public contract" (section 8
  of that design). A team copies the folder into its own repository, and the copy is the team's.
- **B stays possible.** It can be added later as one more caller of A: a `main` that turns two
  commands into a `Send` and a `Watch`. A does not change for it.
- **The cost.** A team writes its two parts in Go. The maintainer agreed to A with that cost
  named. One fact would speak for B: a team whose schemas and serializers are only convenient in
  its own language, which matters most for Avro and Protobuf.
- **What may push on A in a later slice.** The review named two things, and neither changes a
  signature today. A trace that is looked up id by id, such as a row in a store, needs the ids
  that are still open. A trace reader that is slow to start may want to say when it is ready.

## 6. What the core does

### Settings

The core reads two variables from the environment. A configuration sets them under
`probe.custom.env`.

| Variable | Meaning | Default |
| --- | --- | --- |
| `PROBE_DEADLINE` | How long the system may take to handle a message; 8 s at most | none; it is required |
| `PROBE_EVERY` | The time from one send to the next | `100ms` |

The deadline has no default because it is the team's own rule. A part's own settings, such as the
address of the broker, are the part's to read.

**The limit of 8 s.** The tool gives a custom probe 10 s to stop (the tool's design, section 6),
and the contract asks a probe to write the line of every check that is still in flight
(`docs/probe-contract.md`, section 7). With a longer deadline, a message that is sent near the end
of the last window could get no line, and a loss there would never be judged. So the core refuses
a longer deadline, with a text that names the 10 s. The review proposed this limit, and the
maintainer ruled for it on 2026-12-06 (section 14).

### Sending

- **Ids.** The core makes each id: eight hexadecimal digits that it draws at random when it
  starts, a hyphen, and a sequence number of eight digits, with zeros in front. An id holds
  lower-case letters, digits and one hyphen. So it is safe in a header, a topic, a query and a
  log line, and the ids of a run sort in the order they were sent. A trace from an earlier run is
  practically never taken for a message of this run.
- **Rate.** The core sends one message every `PROBE_EVERY`.
- **One send at a time.** The core does not call `Send` again until the last call has returned.
  A send that is due in the meantime is skipped. It is not sent later in a burst, because a burst
  would itself build a backlog in the system. The closing note counts the skipped sends.
- **Before the call.** The core records the id and the time, and then it calls `Send`. So a
  `seen` that comes while `Send` still runs counts.
- **A send that begins late** reports how late, in the contract's `lag` field. That happens when
  the probe's own process gets too little processor time, and the report then shows a starved
  runner.

### Judging

Each message gets one line of the contract. Every line carries `t`, the time when the core called
`Send`; `ms`, how long the check took; and `lag`.

| What happened | The line |
| --- | --- |
| `seen(id)` within the deadline | `{"ok":true,"t":"…","ms":184,"lag":0}` |
| `Send` returned an error, with no `seen` before it | `{"ok":false,"t":"…","class":"send","ms":12,"lag":0,"detail":{"id":"…","error":"…"}}`, at once |
| The deadline passed with no `seen`, and `Send` had returned | `{"ok":false,"t":"…","class":"late","ms":5000,"lag":0,"detail":{"id":"…"}}`, at that moment |
| The deadline passed with no `seen`, and `Send` had not returned | A line of the class `send`, at that moment |

- **The first decision for an id stands.** Whatever comes later for that id changes no line.
- **Late and lost share the class `late`.** At the deadline the core cannot know which of the two
  it is. It cannot wait to find out: a probe that writes no line is silent, and silence makes a
  window not verified (`docs/probe-contract.md`, section 7).
- **The closing note tells them apart.** When the core stops, it writes one line of log text, as
  `msgprobe: done` and then fields of the form `key=value`. The fields are `sent`, `in_time`,
  `late`, `late_then_handled`, `never_handled`, `send_failed`, `skipped`, `seen_again`,
  `unknown`, `undecided`, `slowest_in_time_ms` and `slowest_late_ms`. A test can read each.
- **Log text of the core** begins with `msgprobe:` and goes to standard error. It never begins
  with `{` and never holds `"ok"` before a colon, so the tool reads it as log text (contract,
  section 4).
- **A part's own output.** The tool reads a pod's two output streams as one. So no line that a
  part writes may be a JSON object with a top-level `ok`, and none may hold `"ok"` before a
  colon. Such a line would count as a check or as a fault of the probe.
- **An id that is unknown or seen again** changes no line.
- **The text of an error goes into `detail`, and so into the evidence folder.** A part must not
  put a secret into an error. The parts of the examples name the broker without its login in
  every error.

### Starting and stopping

- **At the start** the core writes one line of log text: the deadline, the rate, and what the
  configuration must set (below). Then it starts `Watch`, and then it sends.
- **A trace reader that is not ready** when the first messages go out costs nothing, as long as
  it is ready before the steady window begins. Those misses fall in the install window, which the
  tool counts and does not judge (contract, section 7). A reader that is still not ready then
  makes the steady window fail its check, and the run is not verified.
- **On SIGTERM** the core sends nothing more. `Watch` goes on reading. The core waits for each
  message in flight until the message is seen or its deadline passes. With the limit on the
  deadline, that wait is 8 s at most. Then the core ends the `ctx` of `Watch`, writes the closing
  note and exits with 0. It waits neither for `Watch` to return nor for a `Send` that still runs.
- **Why `Watch` reads through the wait.** A failed check that is written while the probe stops
  counts in the last window, by its `t` (contract, sections 5 and 6). If the core stopped reading
  the trace at SIGTERM, each message in flight would become `late`, and a correct system would
  fail its rollback.
- **A message that is undecided when the core exits** gets no line, because the contract has no
  value for "not known yet". The note counts it. This happens only when `Watch` returns during
  the wait. A message whose `Send` still runs is decided at its deadline, as the table says.

### Faults

No fault ends in a pass.

| Fault | What the core does | What the tool then says |
| --- | --- | --- |
| `Watch` returns before the tool asked the probe to stop, with an error or without one | It writes the note and exits with 1 at once. It writes no line for a message in flight | The window is not verified, because the probe exited |
| `Watch` returns during the wait at the stop | It ends the wait, writes the note and exits with 0 | Nothing more: the contract judges an exit only before the stop (contract, section 7) |
| A setting is missing, cannot be read or is above its limit | It prints the fault and exits with 1 before its first line | The run is not verified |
| A part panics | The process ends | The window is not verified |
| `Send` never returns | One line of the class `send` at the deadline, and then no line at all, because no send follows | The window fails, and the probe is silent from then on |

The core does not start `Watch` again. A part that can connect again does so itself, because the
part knows its client.

### What a configuration must set

- **`limits.silence` above the deadline plus `PROBE_EVERY`.** When the system handles nothing at
  all, the core writes no line until the first deadline passes.
- **`limits.settle` at least the deadline.** The contract asks this of every probe whose results
  come late (contract, section 7).

The tool keeps `limits.silence` shorter than `limits.steady` and `limits.settle` (the tool's
design, section 8), so a longer deadline raises all three.

A configuration that sets neither never gives a pass that is false. When the system stalls, the
window fails or is not verified. In one window, fail outranks not verified (the tool's design,
section 10, "Rules of the verdict").

## 7. An example's folder

### Layout

```
examples/                  a Go module of its own
  go.mod
  internal/msgprobe/       the core
  system/                  the sample system: one program, one chart, one Dockerfile
  amqp-workers/            example 1
    rollproof.yaml
    rollproof-bad.yaml     the variant with the fault
    broker/                a small chart for RabbitMQ
    probe/                 the two parts, and a Dockerfile
  amqp-leader/             example 2
    rollproof.yaml         the leader gives up its lease when it is stopped
    rollproof-bad.yaml     the leader keeps its lease
    broker/                the same chart
    probe-service/         a small chart: the Service that leads to the probe's pod
    probe/                 the two parts, and a Dockerfile
```

- **A module of its own**, as `proofs/` is. The client of a broker never becomes a dependency of
  the tool. An organization that mirrors the tool's dependencies mirrors nothing more.
- **`docs/examples/first-run.yaml` stays where it is.** The README, a workflow and a check name
  that path.
- **The quality floor applies in full.** The code under `examples/` has unit tests. `floor.json`
  gains no exemption for it, and no `floor.json` is put under `examples/`. The floor finds every
  module below the root by itself: gofloor v0.2.0's `Load` says so (`internal/repo/load.go`,
  read on 2026-12-06), and on that day `go tool floor check` judged the root module and `proofs`
  each under a heading of its own (run). The first check with `examples/go.mod` in place shows it
  for a third module.
- **The two `broker/` folders hold the same files.** A test fails when they differ.

### What a team copies

A team copies the example's folder and the core's folder into a repository of its own. There the
team does five things:

1. It gives the copy a Go module, with the client of its broker as a dependency.
2. It changes the import path of the core in the probe's `main`.
3. It puts its own chart in the place of the sample system's.
4. It changes the two parts and the configuration.
5. It builds the probe's image.

The page gives the exact commands for the copy (section 8).

### The sample system

It is one small program, which the values of its chart set to behave as each example needs. A
team never copies it, so one program for all examples costs the reader nothing. Its image is
built as the fixtures' images are: a static binary in an image `FROM scratch`.

In each configuration, the previous release and the candidate are the same image. They differ in
one value, so that the deploy and the rollback each replace every pod.

### The broker

- **`setup` installs it with `helm`**, from the chart in the example's folder, into a namespace
  of its own. So an example needs no program on the runner beyond what the first run needs. Helm
  3 and Helm 4 both take a bare `--wait` (`docs/proofs/p05-helm-cli.md`).
- **It is a small broker for the test**: one node, no stored data and a fixed login.
- **Its image goes through `images`.** The reader pulls the official `rabbitmq` image of Docker
  Hub once into the container engine, at a digest that the page names. The configuration lists it
  under `images`, and the chart gets the reference from the run's registry. So no run pulls the
  image from a public registry again. The suite keeps busybox as an image archive for the same
  reason (`e2e/harness_test.go`). Section 4 of `docs/configuration.md` tells a reader not to list
  an image that is already in a registry. That rule is for a team's own registry, which the
  nodes can reach in every run.

### Example 1, `amqp-workers`

Two pods take messages from a queue. For each message, a pod publishes a result that carries the
id, and then acknowledges the message. `Send` publishes to the queue, and `Watch` reads the
results.

**The variant with the fault.** A pod acknowledges a message when it receives it. When the pod is
stopped, it goes on taking messages for 2 s at least after it has stopped handling them. Those
messages are never handled. The run fails, and the closing note counts messages that were never
handled.

### Example 2, `amqp-leader`

- **The election.** Two pods hold an election with a Kubernetes Lease. The leader alone consumes.
- **The election's timings are set in the chart.** The working values are a lease of 15 s, a
  renew deadline of 10 s and a retry period of 0.5 s. A pod that waits for the lease tries again
  after one to 2.2 retry periods (`k8s.io/client-go` v0.37.3, `tools/leaderelection`,
  `JitterFactor`; read on 2026-12-06). So a lease that was given up is taken after about 1.1 s at
  most, and then the new leader starts to consume.
- **When it is stopped, the leader does three things in this order.** It stops consuming. It
  puts back the messages that it has not handled. It gives up the lease. The run passes.
- **The trace.** For each message, the leader calls another service over HTTP, with the id. The
  probe is that service. A `setup` command installs the chart `probe-service`, which puts a
  Service into the probe's namespace. The Service selects the probe's pod by its label
  (`docs/probe-contract.md`, section 9). The sample system's chart takes the Service's address as
  a value.
- **The Service names its target port as a number of 1024 or above.** The probe's pod declares no
  port and has no readiness probe (`internal/probe/pod.go`), and its program does not run as
  root.

**The variant with the fault.** The leader keeps its lease when it is stopped. Nobody consumes
until the lease runs out. That takes 14.5 s at least with the working values, which is almost
three deadlines. The run fails with the class `late`.

In each variant with a fault, both releases carry the fault, so the deploy already fails.

### A configuration, as a sketch

The plan's runs give the last form of each value.

```yaml
# examples/amqp-workers/rollproof.yaml
version: 1
images:
  system: { local: rollproof-example-system:dev }
  probe:  { local: rollproof-example-amqp-workers-probe:dev }
  broker: { local: rollproof-example-rabbitmq:dev }
setup:
  - [helm, upgrade, --install, rabbitmq, ./broker, --namespace, mq, --create-namespace,
     --set, "image=${images.broker.ref}", --wait]
deploy:
  namespace: orders
  helm:
    release: orders
    previous:
      chart: ../system/chart
      values:
        - image: { repository: "${images.system.repository}", digest: "${images.system.digest}" }
          revision: previous
    candidate:
      chart: ../system/chart
      values:
        - image: { repository: "${images.system.repository}", digest: "${images.system.digest}" }
          revision: candidate
probe:
  custom:
    image: "${images.probe.ref}"
    env:
      - { name: PROBE_DEADLINE, value: 5s }
      - { name: AMQP_URL, value: "amqp://guest:guest@rabbitmq.mq:5672/" }
limits:
  silence: 8s
```

The deadline of 5 s and the silence of 8 s are working values. Section 9, open point 2, is the
measurement that fixes them.

## 8. The page and the pointers

### The page

The new page is `docs/message-systems.md`. It is for the reader of section 1. Its parts, in this
order:

1. **Find your case.** A table from a kind of system to the folder of an example. It lists only
   the examples that are built. One line names the three that are planned.
2. **The pattern.** The three things that a team decides: how a message goes in, where its trace
   is read, and the deadline. This part also states two conditions on the system:
   - The id must travel from the message to the trace, in a header, in a field of the payload or
     in a key.
   - Where the probe takes the place of a service that the system calls, the system must become
     ready without that service. The probe starts only when the install is ready (contract,
     section 7). The way out is a values file for the test. No other pod may carry the probe's
     label, because the Service would select it too.
3. **What each trace can show.**

   | Trace | Late | Lost |
   | --- | --- | --- |
   | A message that comes out, a row in a store, a call to another service, a log line with the id | yes, message by message | yes, message by message |
   | A count in metrics | yes | only roughly, because a counter goes with its pod |
   | The broker's own bookkeeping, such as offsets or the depth of a queue | yes | no: it does not show a message that a pod acknowledged and then dropped |

4. **The limits to set, and the report to expect**: `limits.silence`, `limits.settle`, the limit
   on the deadline, the classes `late` and `send`, and the report's lines on a custom probe
   (`docs/probe-contract.md`, section 11).
5. **How to run the two examples, and how to copy one.** The commands behave the same in bash and
   in fish. A build names the module, as `go -C examples build` does, because `examples/` is not
   part of the root module. The page gives the commands for the five steps of the copy (section
   7). Each time on the page is measured.
6. **What a pass shows, and what it does not show.**
   - The broker is a small one, on one node, inside the test cluster.
   - Ten messages a second say nothing about capacity or about a backlog.
   - Nothing is said about a message that is handled twice or out of order.
   - Where the probe takes the place of a service that the system calls, that service is not
     tested.
   - The report's own line holds: "whatever the custom probe does not check".
7. **The core's rules in words**, for a team that writes its probe in another language. They
   include the rule on a part's own output (section 6).

The page has the form of the other pages. A status section names its sources. A claim carries
"run" or "read" with a date. A statement about a trace that no example uses yet is marked as
reasoned and not run.

A sentence of the page follows the style rules of the README (section 7 of
`docs/specs/2026-12-03-readme-landing-page-design.md`).

### The pointers

- **`README.md`**: one line in each of three places. These are the item on a probe of your own in
  "Other ways to use it", the sentence on custom probes in "Requirements and limits", and the
  table in "Documentation".
- **`docs/probe-contract.md`**: one line in section 2.
- **`docs/testing.md`**: how the examples are tested (section 9), and the new workflow in its
  list.
- **The tool's design**: the folder `examples/` in the layout of section 13, and one paragraph in
  section 12 on how the examples are tested. Section 6 of that design, the contract, does not
  change.
- **`.github/dependabot.yml`**: an entry for the Go module under `examples/`.

### The checks of the landing page

No workflow runs the checks under `docs/plans/2026-12-03-readme-landing-page/checks/`. They are
the record of that work at its commit. This work does not extend that plan's map, and the three
new lines of the README are not rows of it.

## 9. Verification

A check that dies, returns nothing or is skipped is not verified. It is never a pass. The record
of the work lists what is not verified, by name.

### Unit tests

They run on every pull request.

- **The core.** A test controls the clock and both parts. There is one test at least for each
  rule of section 6:
  - a pass, and a late message;
  - a message that is seen after its deadline;
  - a failed send, a skipped send, and a `Send` that has not returned at the deadline;
  - a `seen` that comes before `Send` returns, and that the first decision for an id stands;
  - `Watch` returning before the stop, with an error and without one;
  - the stop: a message in flight at SIGTERM that is seen during the wait passes;
  - `Watch` returning during the wait, and a message that is undecided when the core exits;
  - a setting that is missing, and a deadline above its limit;
  - an id that is unknown or seen again;
  - that `Send` is never called twice at once;
  - the fields of the closing note.

  Each test compares the fields of a line with the table in section 3 of
  `docs/probe-contract.md`.
- **The sample system and the parts**, as far as the floor asks.

### Cluster runs

They start by hand, as the suite does. They run the files under `examples/` as a reader would
run them, and not copies.

| Run | Expected |
| --- | --- |
| `amqp-workers/rollproof.yaml` | pass |
| `amqp-workers/rollproof-bad.yaml` | fail in the deploy's window, class `late`; `never_handled` is above 0 |
| `amqp-leader/rollproof.yaml` | pass |
| `amqp-leader/rollproof-bad.yaml` | fail in the deploy's window, class `late` |

- **The harness.** The tests are in the root module's `e2e` package, under a build tag of their
  own. They build the images with `go -C examples build` and the container engine, and they put
  each Helm major on the `PATH` as the suite does (`hack/fetchhelm`). They read the verdict, the
  windows and `failed_by_class` from `result.json`, and the closing note from `probe.log` in the
  evidence folder.
- **A run that leaves no `result.json`, or no closing note, fails its test.** No test is skipped
  for it.
- **Every run that should pass also asserts a margin over the judged windows.** The margin is the
  largest `ms` of the lines with `"ok":true` in `evidence/probe.log` whose `t` is at or after the
  steady window's start in `evidence/windows.json`. It is below half the deadline. Section 6
  gives the reason: a miss before that window costs nothing. The closing note's
  `slowest_in_time_ms` also counts the install window, so the harness logs it beside the figure
  and does not assert it.
- **Helm.** The two runs that pass go under both Helm majors, because the `setup` command and the
  charts must work with either. The two variants with a fault go under the newer one. That is six
  runs.
- **A workflow of its own**, `rollproof-examples.yml`. It starts by hand only, and it names its
  runner's image. Started on a commit that has no folder `examples/`, it fails. It never passes
  with nothing run.

### Open points

A run settles each of them before code rests on it. The plan writes down what each run showed.

1. Whether a Service in the probe's namespace reaches the probe's pod, also while the pod stops.
2. How long nobody consumes when a leader gives up its lease, on the workstation and on a hosted
   runner. The deadline and the limits of the examples are the bound from the library's source
   plus the slowest case that was measured, with a margin.
3. How long RabbitMQ takes to start on a hosted runner, how much memory it takes there, and
   whether the fixed login works from another pod.
4. Whether the closing note is in `probe.log`. The core writes it after the tool asked the probe
   to stop.

### Before the examples count as done

- **Each of the four configurations gives its expected verdict five times in a row** on the
  workstation, under the newer Helm major. The count alone shows little: a configuration that
  fails 45 runs of 100 still gives five passes in a row once in twenty tries. The margin above is
  the stronger evidence. Timing is the main risk, and `lag` shows only a starved probe, not a
  starved system or broker.
- **One run of the workflow on a hosted runner**, at the maintainer's word.
- **The page's commands run as they are written**, in bash and in fish.
- **A cold reader.** An AI agent that has not seen this design gets the page, the folders, and a
  sample system that is set differently: the queues have other names, and the id is in a field of
  the payload. The sample system, with its chart, plays the team's system. The agent copies the
  example's folder and the core's folder into an empty repository outside this one, as the page
  says. Beyond the steps of that copy, it may change only the two parts and the configuration.
  It must reach a pass. Then it must reach a fail when the sample system is set to its fault. The second run guards against a probe that passes because it reads its own
  messages. This is the nearest test of "a team can adopt it" that can run without a team.

### Not verified by this work

The page says each of these: a broker as a managed service, arm64, Podman, and the three examples
of the later slices.

## 10. Delivery

- **Pull request 1** comes from the branch `message-system-examples`. It carries this design, the
  plan and the workflow `rollproof-examples.yml`. GitHub starts a workflow by hand only when the
  default branch holds a file of its name (the tool's design, section 13). With the file there,
  the branch's own version can be started on the branch before pull request 2 is merged.
- **Pull request 2** carries the core, the sample system, the two examples, the tests, the page,
  the pointers and the record of the work.
- **The hosted run** is started at the maintainer's word, on the branch of pull request 2. No
  series of runs is started on GitHub without the maintainer's word.
- **Before a commit**, `go tool floor fix` and then `go tool floor check` run, and the check
  passes (`AGENTS.md`).
- **No commit and no pull request carries a mark of an AI**: no `Co-Authored-By` line that names
  one, no "Generated with" line and no session line.
- **The plan names the model and the effort of each agent** that works on it, and each is read
  from the run's record. Agents on an Opus or a Sonnet model build, check and read. One agent on
  a Fable model gives the final acceptance.
- **The maintainer merges.**

## 11. Not in this work

- A change to the tool. When an example shows a need for one, the need is written down as an open
  point, and nothing is built for it. The first such need is known: a deadline above 8 s needs a
  tool whose time for a probe to stop can be set.
- A probe that the project ships and that a team only configures.
- Interface B of section 5, two programs joined by pipes.
- A rule on a message that is handled twice or out of order. The closing note counts the ids that
  were seen more than once, and that count judges nothing.
- A trace in a store, in log lines or in metrics. The page says what each can show, and marks it
  as reasoned.
- Examples 3, 4 and 5.
- A broker as a managed service of a cloud, and a broker at the far end of a poor link.
- The first release, an existing cluster, and a runner without privileges.

## 12. After this work

- **A real team tries an example on a system of its own.** The maintainer agreed to this on
  2026-12-06. It is the true measure of this work. What the team stops at decides the next slice.
- **The later slices**: MQTT with log lines; Kafka with Avro and a row in a store; a gRPC stream.
  Each gets a short design and a plan.
- **Interface B**, when teams ask for parts in their own language.
- **The other two parts of "easier to adopt"**: the gaps in what the tool can do, and the first
  release.

## 13. Choices that the session made

The maintainer agreed to sections 4 to 9 in conversation. These choices were made when the text
was written, and the maintainer had not seen them before this file. The review changed items 2
and 11.

1. **`Send` gets the deadline as its time limit**, and a send that has not returned by then is a
   failed send (section 6).
2. **One send at a time, and a send that is due in the meantime is skipped**, and not sent later
   in a burst (section 6). Not chosen: to catch up, which would load the system with a burst that
   the probe made.
3. **Every line carries `t`, `ms` and `lag`.** A failed line carries the id in `detail`, and a
   failed send also the error's text. A part must not put a secret into an error (section 6).
4. **The form of an id** (section 6).
5. **The core's log text goes to standard error and begins with `msgprobe:`** (section 6).
6. **The exit codes of `Main`**: 0 and 1 (section 5).
7. **The previous release and the candidate are one image and differ in one value.** In a variant
   with a fault, both releases carry the fault (section 7).
8. **The Service that leads to the probe is a chart**, so that an example needs `helm` and no
   `kubectl` (section 7).
9. **The two `broker/` folders hold the same files, and a test holds them to it** (section 7).
10. **Two pull requests, the first with the workflow**, and a workflow that fails when the
    examples are not there (sections 9 and 10).
11. **The working values**: a deadline of 5 s, a silence of 8 s, and the election's three timings
    (section 7).
12. **The interface comments of section 5**, "What the three names mean".

## 14. What the review left

**The review.** One AI agent on an Opus model, at extra-high effort, both read from the run's
record, on 2026-12-06. Its verdict was "sound with changes". It named no critical finding. It
found no path to a pass that is false in the first slice, and no false statement that matters. It
ran nothing: no cluster, no floor and no Helm. Its report is not in the repository.

**What the session checked itself**, each against its source, before a change was made:

- the retry of a pod that waits for a lease, and how long a lease stays valid
  (`k8s.io/client-go` v0.37.3, `tools/leaderelection/leaderelection.go`);
- that fail outranks not verified in one window (the tool's design, section 10);
- that gofloor finds every module, and reads a `floor.json` in each
  (`internal/repo/load.go` of v0.2.0);
- that the probe's pod declares no port and no readiness probe (`internal/probe/pod.go`);
- that the suite loads busybox through an archive (`e2e/harness_test.go`);
- that `result.json` holds `failed_by_class` (`internal/report/result.go`), and that the evidence
  folder holds `probe.log` (`internal/run/run.go`);
- Helm's `--wait` under both majors (`docs/proofs/p05-helm-cli.md`).

**What changed, by the review's finding:**

| Finding | Change | Section |
| --- | --- | --- |
| `Watch`'s `ctx` at the stop was not defined, and a plan that ended it at SIGTERM would fail a correct system's rollback | `Watch` reads through the wait; the core does not wait for it afterwards; the sample `Watch` obeys its `ctx` | 5, 6, 9 |
| A `Send` that has not returned by its deadline had no rule | One send at a time; the id is recorded before the call; the first decision stands; a fourth row in the table | 6, 9 |
| The deadline of 5 s was about 0.5 s above the slowest change of leader at a retry period of 2 s | The chart sets the three timings; a retry period of 0.5 s; the order of the leader's stop | 7 |
| Nothing limited the deadline | A limit of 8 s; see the question below | 6, 11 |
| "An example is a start" left out four steps, and the cold reader did not test them | The criterion and section 7 list the steps; the cold reader copies into an empty repository and must also reach a fail | 1, 7, 8, 9 |
| A system whose readiness needs the service that the probe replaces never becomes ready | The page states the condition and the way out | 8 |
| Five runs in a row show little | A margin in every run that should pass; the count's worth is stated | 6, 9 |
| Nothing said what program drives the cluster runs | The harness is named; the closing note has fixed fields | 6, 9 |
| The floor's reach was an open point that reading closes | It is stated in section 7; no `floor.json` under `examples/` | 7, 9 |
| Smaller points | The broker's image through `images`; 2 s in example 1's fault; ids that sort; a part's own output; the Service's port; `go -C examples build`; wording | 2, 4, 6, 7, 8 |

**Not taken.** The review proposed one shared folder for the broker's chart, in the place of two
copies and a test. The two copies stay: `./broker` goes on working after a team copies an
example's folder, which is one path fewer to mend. The maintainer agreed to that layout in
conversation.

**Carried from the review as not verified.** The reviewer wrote three things from memory and read
no source for them: how a Service treats a pod that is stopping, how the AMQP client treats a
`ctx` during a write that blocks, and Docker Hub's limits on pulls. Open point 1 covers the first
with a run. The rule "one send at a time" does not depend on the second.

**The maintainer's ruling: the limit of 8 s on the deadline.** In conversation the maintainer
had agreed to this rule: a message that is undecided at the stop gets no line, and the note
counts it. The review showed what that costs with a deadline above 8 s: the messages of the last
seconds of a run are never judged. The session put two ways to the maintainer and advised the
first:

1. **Refuse a deadline above 8 s.** A team whose rule is longer cannot use the core until the
   tool's time for a probe to stop can be set.
2. **Allow any deadline, as agreed in conversation**, and state the gap on the page.

The maintainer ruled for the first on 2026-12-06. Sections 6 and 11 carry it.

**Other changes to what the maintainer agreed to in conversation**, for the review of this file:
the cold reader's task; the margin beside the five runs; the broker's image through `images`; and
the word "sample system" for "stand-in system".
