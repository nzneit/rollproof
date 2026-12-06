# Examples for systems that consume messages: design

Date: 2026-12-06.

Status: the maintainer agreed this design section by section, in conversation with an AI session
on a Fable model, between 2026-12-04 and 2026-12-06. No other agent has reviewed this text. The
maintainer has not yet approved this written form. Section 13 lists the choices that the session
made alone when it wrote the design down.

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
2. **An example is a start.** The reader copies two folders, changes two small parts and one
   configuration, and gets a first verdict on a system of their own.
3. **Each example is tested.** Each passes in a cluster run. A variant of it with a known fault
   fails.
4. **The tool does not change.**

## 2. What was found

The findings are of the repository at commit `1f30fae`, read on 2026-12-04.

- **An adopter can copy very little.** There is one configuration that runs
  (`docs/examples/first-run.yaml`, the project's own fixture). There is one sketch in the README
  that cannot run, because it names `registry.example`. There is one custom probe, the TCP loop
  in section 2 of `docs/probe-contract.md`.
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
message shows. A *part* is one of the two functions that a team writes (section 5).

**The whole set of examples.** The pairs are chosen so that every way in and every trace appears
once. They do not describe the adopters' systems; the MQTT systems of section 3 produce messages,
for example.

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
its own. This design names them and does not design them.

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
    for m := range results { seen(m.CorrelationId) }
    return ctx.Err()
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
- **`Watch`** reads the trace until `ctx` ends, and calls `seen` with the id of each handled
  message. It may call `seen` from any goroutine, more than once for an id, and with an id that
  the core never sent. A return before `ctx` ends means that the trace can no longer be read.
- **`Main`** runs the probe until the tool stops it, and returns the exit code of the process: 0
  after a stop that the tool asked for, and 1 after a bad setting or after a `Watch` that
  returned early. It reads its settings from the environment (section 6) and writes the
  contract's lines to standard output.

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

## 6. What the core does

### Settings

The core reads two variables from the environment. A configuration sets them under
`probe.custom.env`.

| Variable | Meaning | Default |
| --- | --- | --- |
| `PROBE_DEADLINE` | How long the system may take to handle a message | none; it is required |
| `PROBE_EVERY` | The time from one send to the next | `100ms` |

The deadline has no default because it is the team's own rule. A part's own settings, such as the
address of the broker, are the part's to read.

### Sending

- **Ids.** The core makes each id: eight hexadecimal digits that it draws at random when it
  starts, a hyphen, and a sequence number. An id holds lower-case letters, digits and one hyphen.
  So it is safe in a header, a topic, a query and a log line, and a trace from an earlier run is
  never taken for a message of this run.
- **Rate.** The core sends one message every `PROBE_EVERY`. It never calls `Send` twice at once.
- **A send that takes long.** `Send` gets the deadline as its time limit. A send that is due
  while the one before it still runs is skipped. It is not sent later in a burst, because a burst
  would itself build a backlog in the system. The closing note counts the skipped sends.
- **A send that begins late** reports how late, in the contract's `lag` field. That happens when
  the probe's own process gets too little processor time, and the report then shows a starved
  runner.

### Judging

Each message gets one line of the contract. Every line carries `t`, the time when the core called
`Send`; `ms`, how long the check took; and `lag`.

| What happened | The line |
| --- | --- |
| `seen(id)` within the deadline | `{"ok":true,"t":"…","ms":184,"lag":0}` |
| `Send` returned an error | `{"ok":false,"t":"…","class":"send","ms":12,"lag":0,"detail":{"id":"…","error":"…"}}`, at once |
| The deadline passed with no `seen` | `{"ok":false,"t":"…","class":"late","ms":5000,"lag":0,"detail":{"id":"…"}}`, at that moment |

- **Late and lost share the class `late`.** At the deadline the core cannot know which of the two
  it is. It cannot wait to find out: a probe that writes no line is silent, and silence makes a
  window not verified (`docs/probe-contract.md`, section 7).
- **The closing note tells them apart.** When the core stops, it writes one line of log text. The
  line says how many messages were sent, how many were handled in time, how many were late, how
  many of the late ones were handled afterwards and how slowly, and how many never were. It also
  counts the failed sends, the skipped sends, the ids that were seen more than once, the ids that
  the core never sent, and the messages that were undecided at the stop.
- **Log text of the core** begins with `msgprobe:` and goes to standard error. It never begins
  with `{` and never holds `"ok"` before a colon, so the tool reads it as log text (contract,
  section 4).
- **An id that is unknown or seen again** changes no line.
- **The text of an error goes into `detail`, and so into the evidence folder.** A part must not
  put a secret into an error. The parts of the examples name the broker without its login in
  every error.

### Starting and stopping

- **At the start** the core writes one line of log text: the deadline, the rate, and what the
  configuration must set (below). Then it starts `Watch`, and then it sends.
- **A trace reader that is not ready** when the first messages go out costs nothing. Those misses
  fall in the install window, which the tool counts and does not judge (contract, section 7).
- **On SIGTERM** the core sends nothing more. It waits for each message in flight until the
  message is seen or its deadline passes, for 8 s at most, because the tool gives a custom probe
  10 s to stop (the tool's design, section 6). Then it writes the closing note and exits with 0.
  A message that is still undecided gets no line, because the contract has no value for "not
  known yet". The note counts it.

### Faults

Each fault ends in not verified, and none in a pass.

| Fault | What the core does | What the tool then says |
| --- | --- | --- |
| `Watch` returns before the stop, with an error or without one | It writes the note and exits with 1 at once. It writes no line for a message in flight | The window is not verified, because the probe exited |
| A setting is missing or cannot be read | It prints the fault and exits with 1 before its first line | The run is not verified |
| A part panics | The process ends | The window is not verified |

The core does not start `Watch` again. A part that can connect again does so itself, because the
part knows its client.

### What a configuration must set

- **`limits.silence` above the deadline.** When the system handles nothing at all, the core
  writes no line until the first deadline passes. So the probe can be silent for one deadline
  and one `PROBE_EVERY`.
- **`limits.settle` at least the deadline.** The contract asks this of every probe whose results
  come late (contract, section 7).

The tool keeps `limits.silence` shorter than `limits.steady` and `limits.settle` (the tool's
design, section 8), so a longer deadline raises all three.

A configuration that sets neither gives not verified when the system stalls, and never a pass
that is false.

## 7. An example's folder

### Layout

```
examples/                  a Go module of its own
  go.mod
  internal/msgprobe/       the core
  system/                  the stand-in system: one program, one chart, one Dockerfile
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
- **The quality floor applies in full.** The code under `examples/` has unit tests, and
  `floor.json` gains no exemption for it. Section 9, open point 4, is how the floor reaches a
  third module.
- **The two `broker/` folders hold the same files.** A test fails when they differ.

### What a team copies

A team copies the example's folder and the core's folder. In the copy, the team puts its own
chart in the place of the stand-in's, and changes the two parts and the configuration.

### The stand-in system

It is one small program, which the values of its chart set to behave as each example needs. A
team never copies it, so one program for all examples costs the reader nothing. Its image is
built as the fixtures' images are: a static binary in an image `FROM scratch`.

In each configuration, the previous release and the candidate are the same image. They differ in
one value, so that the deploy and the rollback each replace every pod.

### The broker

- **`setup` installs it with `helm`**, from the chart in the example's folder, into a namespace
  of its own. So an example needs no program on the runner beyond what the first run needs.
- **It is a stand-in**: one node, no stored data and a fixed login for the test. Its image is
  named with a digest.

### Example 1, `amqp-workers`

Two pods take messages from a queue. For each message, a pod publishes a result that carries the
id, and then acknowledges the message. `Send` publishes to the queue, and `Watch` reads the
results.

**The variant with the fault.** A pod acknowledges a message when it receives it. When the pod is
stopped, it goes on taking messages for a short time after it has stopped handling them. Those
messages are never handled. The run fails, and the closing note counts messages that were never
handled.

### Example 2, `amqp-leader`

- **The election.** Two pods hold an election with a Kubernetes Lease. The leader alone consumes.
- **The trace.** For each message, the leader calls another service over HTTP, with the id. The
  probe is that service. A `setup` command installs the chart `probe-service`, which puts a
  Service into the probe's namespace. The Service selects the probe's pod by its label
  (`docs/probe-contract.md`, section 9). The stand-in's chart takes the Service's address as a
  value.
- **When it is stopped, the leader gives up its lease.** The other pod takes the lease and
  consumes after a short time. The run passes.

**The variant with the fault.** The leader keeps its lease when it is stopped. Nobody consumes
until the lease runs out, which is longer than the deadline. The run fails with the class `late`.

In each variant with a fault, both releases carry the fault, so the deploy already fails.

### A configuration, as a sketch

The plan's runs give the last form of each value.

```yaml
# examples/amqp-workers/rollproof.yaml
version: 1
images:
  system: { local: rollproof-example-system:dev }
  probe:  { local: rollproof-example-amqp-workers-probe:dev }
setup:
  - [helm, upgrade, --install, rabbitmq, ./broker, --namespace, mq, --create-namespace, --wait]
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
   is read, and the deadline. This part also states the one condition on the system: the id must
   travel from the message to the trace, in a header, in a field of the payload or in a key.
3. **What each trace can show.**

   | Trace | Late | Lost |
   | --- | --- | --- |
   | A message that comes out, a row in a store, a call to another service, a log line with the id | yes, message by message | yes, message by message |
   | A count in metrics | yes | only roughly, because a counter goes with its pod |
   | The broker's own bookkeeping, such as offsets or the depth of a queue | yes | no: it does not show a message that a pod acknowledged and then dropped |

4. **The limits to set, and the report to expect**: `limits.silence`, `limits.settle`, the
   classes `late` and `send`, and the report's lines on a custom probe (`docs/probe-contract.md`,
   section 11).
5. **How to run the two examples.** The commands behave the same in bash and in fish. Each time
   on the page is measured.
6. **What a pass shows, and what it does not show.**
   - The broker is a stand-in, on one node, inside the test cluster.
   - Ten messages a second say nothing about capacity or about a backlog.
   - Nothing is said about a message that is handled twice or out of order.
   - Where the probe stands in for a service that the system calls, that service is not tested.
   - The report's own line holds: "whatever the custom probe does not check".
7. **The core's rules in words**, for a team that writes its probe in another language.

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
  rule of section 6: a pass; a late message; a message that is seen after its deadline; a failed
  send; a skipped send; `Watch` returning early, with an error and without one; the stop; a
  message that is undecided at the stop; a bad setting; an id that is unknown or seen again; and
  that `Send` is never called twice at once. Each test compares the fields of the line with the
  table in section 3 of `docs/probe-contract.md`.
- **The stand-in system and the parts**, as far as the floor asks.

### Cluster runs

They start by hand, as the suite does. They run the files under `examples/` as a reader would
run them, and not copies.

| Run | Expected |
| --- | --- |
| `amqp-workers/rollproof.yaml` | pass |
| `amqp-workers/rollproof-bad.yaml` | fail in the deploy's window, class `late`; the closing note counts messages that were never handled |
| `amqp-leader/rollproof.yaml` | pass |
| `amqp-leader/rollproof-bad.yaml` | fail in the deploy's window, class `late` |

- **Helm.** The two runs that pass go under both Helm majors, because the `setup` command and the
  charts must work with either. The two variants with a fault go under one. That is six runs.
- **A workflow of its own**, `rollproof-examples.yml`. It starts by hand only, and it names its
  runner's image. Started on a commit that has no folder `examples/`, it fails. It never passes
  with nothing run.

### Open points

A run settles each of them before code rests on it. The plan writes down what each run showed.

1. Whether a Service in the probe's namespace reaches the probe's pod.
2. How long nobody consumes when a leader gives up its lease, on the workstation and on a hosted
   runner. The deadline and the limits of the examples come from this measurement, with a margin.
3. How long RabbitMQ takes to start on a hosted runner, and how much memory it takes there.
4. How the quality floor reaches a third Go module. On 2026-12-06, `go tool floor check` judged
   the root module and `proofs` each under a heading of its own (run). No run has shown that it
   finds a third module by itself.

### Before the examples count as done

- **Each of the four configurations gives its expected verdict five times in a row** on the
  workstation. Timing is the main risk: a runner that is starved makes messages late in a variant
  that should pass. The `lag` field shows that case in the report.
- **One run of the workflow on a hosted runner**, at the maintainer's word.
- **The page's commands run as they are written**, in bash and in fish.
- **A cold reader.** An AI agent that has not seen this design gets the page, the folders, and a
  stand-in that is set differently: the queues have other names, and the id is in a field of the
  payload. The agent must reach a pass, and it may change only the two parts and the
  configuration. This is the nearest test of "a team can adopt it" that can run without a team.

### Not verified by this work

The page says each of these: a broker as a managed service, arm64, Podman, and the three examples
of the later slices.

## 10. Delivery

- **Pull request 1** comes from the branch `message-system-examples`. It carries this design, the
  plan and the workflow `rollproof-examples.yml`. GitHub starts a workflow by hand only when the
  default branch holds a file of its name (the tool's design, section 13). With the file there,
  the branch's own version can be started on the branch before pull request 2 is merged.
- **Pull request 2** carries the core, the stand-in system, the two examples, the tests, the
  page, the pointers and the record of the work.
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
  point, and nothing is built for it.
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
was written, and the maintainer has not seen them before this file.

1. **`Send` gets the deadline as its time limit**, and a send that takes longer is a failed send
   (section 6).
2. **A send that is due while another runs is skipped**, and not sent later in a burst (section
   6). Not chosen: to catch up, which would load the system with a burst that the probe made.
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
11. **The working values**: a deadline of 5 s and a silence of 8 s (section 7).
12. **The interface comments of section 5**, "What the three names mean".
