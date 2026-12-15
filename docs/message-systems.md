# Probes for systems that consume messages

This page is for an engineer whose system consumes messages and who has not read the probe contract. It leads from a kind of system to an example. It gives the commands that run an example and the commands that copy one.

## 1. Status

This page is written from sections 6 to 10 of `docs/specs/2026-12-06-message-system-examples-design.md` and from the examples under `examples/`. Where the page and the contract (`docs/probe-contract.md`) differ, the contract wins.

"Run" marks a statement that was executed, "read" one taken from a source and not executed, and "reasoned" one that no example uses yet. A date is the day of either.

These statements are run, on one workstation, on 2026-12-09. The engine was nerdctl 2.4.2 in the place of `docker`, and Kubernetes was v1.37.0:

- Example 1 passed under Helm 3.22.1 and under Helm 4.3.2.
- Example 2 passed under Helm 3.22.1 and under Helm 4.3.2.
- Each variant with a fault, `rollproof-bad.yaml`, failed under Helm 4.3.2.
- Each of these six runs gave its expected verdict once. Then each of the four configurations gave its expected verdict five times in a row under Helm 4.3.2, in twenty runs (run, 2026-12-09).

The commands of section 6 were run as written, each line once in bash and once in fish (run, 2026-12-09). Each line did the same in both shells.

Each block ends with a run of the tool. The three blocks, each run once in each shell, made six runs, and all six gave `rollproof: PASS`.

`nerdctl` stood in the place of `docker`, and `env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0` went before each `rollproof run`. The first two blocks ran from the root of a clean clone. The copy block ran in a new empty repository, with steps 2 to 5 done by hand.

In the copy, the sample system stood for your system. Step 3 named its chart in the clone with the example's own values, and step 4 changed nothing.

The machine had 16 CPUs, rootless nerdctl 2.4.2, Go 1.27.4, and Helm 4.3.2 on the `PATH` (run, 2026-12-09). Its engine already held RabbitMQ's image and kind's node image, and Go's build cache was warm. So the times in section 6 hold no pull of an image and no cold build.

## 2. Find your case

Find the row that matches how your system takes messages and where its work shows.

| Your system | Where its trace is read | Folder |
| --- | --- | --- |
| Several pods take messages from a queue, and each pod publishes a result for each message | A message that comes out | `examples/amqp-workers/` |
| Of several pods, the one that holds a lease consumes, and it calls another service for each message | A call to another service | `examples/amqp-leader/` |

The trace decides the row. The number of pods, and whether one of them holds a lease, belong to your system and not to the probe.

So a system with one pod that publishes a result for each message takes the first row (reasoned, 2026-12-13). A system without a lease that calls a service takes the second (reasoned, 2026-12-13).

Three more examples are planned, and none is built. They are MQTT with log lines, Kafka with Avro and a row in a store, and a gRPC stream. A system outside the table can start from either example, because the core takes any client that you write two functions around (reasoned).

## 3. The pattern

A probe of this kind sends numbered test messages into your system at a steady rate. It judges each message by its trace, which is what the system does once it has handled the message. A shared core, `examples/internal/msgprobe`, does the sending, the timing and the contract's lines (read, 2026-12-09).

Your team decides three things:

- **How a message goes in.** You write `Send`, which puts one test message that carries an id into the system.
- **Where its trace is read.** You write `Watch`, which reads the trace and calls `seen` with the id of each handled message.
- **The deadline.** It is how long the system may take to handle a message. It is the setting `PROBE_DEADLINE`, it is your own rule, and it has no default.

You write the two functions and call the core:

```go
type Send func(ctx context.Context, id string) error
type Watch func(ctx context.Context, seen func(id string)) error
func Main(send Send, watch Watch) int
```

The core calls `Send` from one goroutine and never twice at once. `Send` returns an error when the message was not sent, and its `ctx` ends at the message's deadline.

`Watch` may call `seen` from any goroutine, more than once for an id, and with an id that the core never sent. A return of `Watch` before the tool asked the probe to stop means that the trace can no longer be read.

`Main` runs the probe until the tool stops it, and returns the exit code of the process. The code is 0 after a stop that the tool asked for. It is 1 after a bad setting, or after a `Watch` that returned before the stop.

Your system must meet two conditions:

- **The id must travel from the message to the trace**, in a header, in a field of the payload or in a key. The core matches a trace to a message by its id alone. A trace without the id judges nothing.
- **A service that the probe replaces.** Where the probe takes the place of a service that your system calls, the system must become ready without that service. The tool starts the probe only when the install is ready (contract, section 7), so the way out is a values file for the test. No other pod may carry the probe's label, `app.kubernetes.io/name: rollproof-probe`, because the Service would select it too (contract, section 9).

Example 2 is the case of the second condition. The sample system there becomes ready without the service that it calls (read, 2026-12-09).

## 4. What each trace can show

A trace can show a message that came late, and a message that was lost. A row that no example uses is marked "reasoned".

| Trace | Used by | Late | Lost |
| --- | --- | --- | --- |
| A message that comes out | Example 1 (run, 2026-12-09) | Yes, message by message | Yes, message by message |
| A call to another service | Example 2 (run, 2026-12-09) | Yes, message by message | Yes, message by message |
| A row in a store | Reasoned | Yes, message by message | Yes, message by message |
| A log line with the id | Reasoned | Yes, message by message | Yes, message by message |
| A count in metrics | Reasoned | Yes | Only roughly, because a counter goes with its pod |
| The broker's own bookkeeping, such as offsets or the depth of a queue | Reasoned | Yes | No: it does not show a message that a pod acknowledged and then dropped |

The first four rows judge each message. When your system offers one of them, take it in the place of the last two (reasoned).

## 5. The limits to set, and the report to expect

Set two limits in the `limits:` block of the configuration:

- **`limits.silence`, above the deadline plus `PROBE_EVERY`.** When the system handles nothing at all, the core writes no line until the first deadline passes. With a deadline of 5 s and the default `PROBE_EVERY` of `100ms`, that is above 5.1 s, and the examples set 8 s.
- **`limits.settle`, at least the deadline.** The contract asks this of every probe whose results come late (contract, section 7). Its default of 15 s is above a deadline of 5 s, and the examples keep that default (read, 2026-12-09).

The tool refuses a configuration whose `limits.silence` is not shorter than `limits.steady` and `limits.settle`, and raises none of them (read, 2026-12-13). `limits.steady` is 10 s by default (`docs/how-it-works.md`, section 2).

Raise `limits.silence` yourself as the first item above says. When `limits.silence` would reach `limits.steady` or `limits.settle`, raise that limit too (contract, section 7).

A configuration that sets neither `limits.silence` nor `limits.settle` never gives a false pass. When the system stalls, the window fails or is not verified (read, 2026-12-09). At its start the core writes one line, `msgprobe: start`, that names both bounds for the deadline that you set (run, 2026-12-09).

**The limit on the deadline is 8 s.** The tool gives a custom probe 10 s to stop (contract, section 7). The contract asks the probe to write the line of every check still in flight.

With a longer deadline, a message sent near the end of the last window could get no line, and its loss would never be judged.

The core refuses a longer deadline, with a text that names the 10 s. A time to stop that can be set is not in the first release.

**The classes of a failed line:**

- **`late`.** The deadline passed with no `seen`, and `Send` had returned. The system was slow or it lost the message, and at the deadline the core cannot know which. The closing note tells them apart.
- **`send`.** `Send` returned an error, or the deadline passed while `Send` had not returned. The line's `detail` holds the id and the error's text.

A part must put no secret into an error, because its text goes into `detail` and so into the evidence folder. The examples name the broker without its login in every error.

**The closing note.** When the core stops, it writes one line of log text, `msgprobe: done`, and then twelve fields as `key=value`, in this order. The line is in `evidence/probe.log`, in the folder that the report's last line names (run, 2026-12-09).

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

`sent` is always `in_time` plus `late` plus `send_failed` plus `undecided`. To tell a slow system from one that loses messages, read `late_then_handled` and `never_handled`.

These closing notes come from the project's cluster runs (run, 2026-12-09):

| Run | `sent` | `in_time` | `late` | `late_then_handled` | `never_handled` | `slowest_in_time_ms` | `slowest_late_ms` |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Example 1, `rollproof.yaml`, Helm 3 | 610 | 610 | 0 | 0 | 0 | 2 | 0 |
| Example 1, `rollproof-bad.yaml` | 447 | 436 | 11 | 0 | 11 | 13 | 0 |
| Example 2, `rollproof.yaml`, Helm 3 | 628 | 628 | 0 | 0 | 0 | 229 | 0 |
| Example 2, `rollproof-bad.yaml` | 451 | 350 | 101 | 101 | 0 | 4993 | 15089 |

**What the report says of a custom probe** (contract, section 11):

- Its lines say "a custom probe judged this run; the tool does not know what it checks".
- The column "probed" of the second table reads "not known", because the tool cannot say which workloads the probe reaches.
- On a pass, one line in the list of what the run did not exercise reads "whatever the custom probe does not check".

The report names the probe's image reference as resolved, which carries a digest, and the names of its `env` entries, and no values. It shows `command` and `args` as counts. The evidence folder may hold the values, those of the `env` entries among them (contract, section 11).

The tool vouches that the probe ran and reported, and for nothing that it checks.

## 6. Run an example, and copy one

The commands run from the root of a clone, and they need `go` 1.27 or later, `helm` and a container engine on the `PATH`. Both `go.mod` and `examples/go.mod` ask for Go 1.27 (read, 2026-12-13).

The `setup` command of each configuration runs `helm`. A build names the module, as `go -C examples build` does, because `examples/` is not part of the root module.

The commands use `docker`. If your container engine is nerdctl, write `nerdctl` in the place of `docker` in each command that begins with it.

The tool takes the engine that `KIND_EXPERIMENTAL_PROVIDER` names (read, 2026-12-09). When the variable names none, the tool takes the first of `docker`, `nerdctl` and `podman` that answers (read, 2026-12-09).

If your machine has two engines, build and pull the images with the engine that you want the tool to use. Then put `env KIND_EXPERIMENTAL_PROVIDER=docker` or `env KIND_EXPERIMENTAL_PROVIDER=nerdctl` before the last command, with the name of that engine.

### Run example 1

```sh
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/system ./system
docker build -t rollproof-example-system:dev -f examples/system/Dockerfile bin
env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-workers/probe
docker build -t rollproof-example-amqp-workers-probe:dev -f examples/amqp-workers/probe/Dockerfile bin
docker pull --platform linux/amd64 docker.io/library/rabbitmq@sha256:c71e1fed771e837b535e8dc6f54f09b6048190b71e85003d02afc07e6542f0df
docker tag docker.io/library/rabbitmq@sha256:c71e1fed771e837b535e8dc6f54f09b6048190b71e85003d02afc07e6542f0df rollproof-example-rabbitmq:dev
./bin/rollproof run -f examples/amqp-workers/rollproof.yaml
```

The eight commands do this:

- The first builds the tool into `bin/rollproof`.
- The second and third build the sample system and its image.
- The fourth and fifth build example 1's probe and its image.
- The sixth and seventh pull RabbitMQ's image by its digest, and give it the tag that the configuration names.
- The last runs the test with the Helm driver.

The eight commands took 2 min 56.6 s together, in bash on the machine of section 1 (run, 2026-12-09). On a pass the run prints `rollproof: PASS` and exits with 0 (run, 2026-12-09). The report's last line names the folder that holds `result.json` and the folder `evidence`.

### Run example 2

Run the first block first. Example 2 needs the tool, the sample system's image and RabbitMQ's image, which that block builds and pulls. The second block builds example 2's probe and runs the test:

```sh
env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-leader/probe
docker build -t rollproof-example-amqp-leader-probe:dev -f examples/amqp-leader/probe/Dockerfile bin
./bin/rollproof run -f examples/amqp-leader/rollproof.yaml
```

The three commands took 3 min 11.5 s together, in bash on the machine of section 1 (run, 2026-12-09).

### The variant with a fault

In either folder, `rollproof-bad.yaml` gives a fail. To see it, put it in the place of `rollproof.yaml` in the last command.

The report says `rollproof: FAIL`, and the run exits with 1. The deploy window fails with checks of the class `late`, and the rollback does not run (run, 2026-12-09).

In example 1 the closing note shows `never_handled` above 0. In example 2 it shows `late_then_handled` equal to `late`. The lease runs out after about 15 s, and the system then handles the messages (run, 2026-12-09).

### Copy example 1

`<clone>` is the path of a clone of rollproof. Run the first block first: the copy needs RabbitMQ's image, which that block pulls and tags.

The last line expects `rollproof` on the `PATH`; `<clone>/bin/rollproof` is the one that the first block built. Where it is not on the `PATH`, write `<clone>/bin/rollproof` in the place of `rollproof` in that line (reasoned, 2026-12-13).

The block runs from the root of your own repository. Each of the five steps after it names the lines that do it, or what you edit by hand.

Before the sixth line, do steps 2 and 4, so that the sixth line tests the parts that you changed. The sixth line then passes. Before the last line, do steps 3 and 5.

```sh
mkdir -p rollout-test/internal
cp -R <clone>/examples/amqp-workers rollout-test/amqp-workers
cp -R <clone>/examples/internal/msgprobe rollout-test/internal/msgprobe
go -C rollout-test mod init example.com/team/rollout-test
go -C rollout-test get github.com/rabbitmq/amqp091-go@v1.17.0
go -C rollout-test test ./...
env CGO_ENABLED=0 go -C rollout-test build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-workers/probe
docker build -t rollout-test-probe:dev -f rollout-test/amqp-workers/probe/Dockerfile bin
rollproof run -f rollout-test/amqp-workers/rollproof.yaml
```

The version `v1.17.0` is the one in `examples/go.mod` (read, 2026-12-09). The core imports the standard library alone, so a copy of its folder needs nothing more.

The configuration lists RabbitMQ's image under the tag `rollproof-example-rabbitmq:dev`, which the first block put into your engine. The nine commands of the block took 2 min 52.9 s together, in bash on the machine of section 1 (run, 2026-12-09).

The five steps:

1. **The module.** The fourth and fifth lines make a Go module for the copy and add the client of the broker. Use your own module name, and the client of your own broker.
2. **The import path.** In `rollout-test/amqp-workers/probe/main.go`, change `rollproof-examples/internal/msgprobe` to your module's name followed by `/internal/msgprobe`. The block's module name gives `example.com/team/rollout-test/internal/msgprobe`.
3. **The chart.** In `rollproof.yaml`, both `chart:` lines name your chart, in the place of `../system/chart`. Your values go under `values:`, and `images.system` names your image. The paragraphs after this list say how to write a path and a values file.
4. **The two parts and the configuration.** Change `send`, `watch`, the queue names and `main_test.go`; the paragraphs below say what else in `main.go` changes. In `rollproof.yaml`, set `PROBE_DEADLINE` (at most 8 s, section 5; the examples set 5 s; read, 2026-12-13) and the limits. The login in `AMQP_URL` follows these rules:
   - **The example's own login,** `guest` and `guest`, is the default of the test broker's image. It needs no Secret, and may stay inline.
   - **To keep a real login out of the results folder,** put it in a Secret. An inline value lands in `evidence/probe-pod.json`, which holds the probe's pod as the cluster gives it (read, 2026-12-09).
   - **A `setup` command makes the Secret** in the namespace `rollproof-probe`, where the probe's pod runs. The tool makes that namespace before the `setup` commands run (contract, section 9).
   - **To keep the login out of `evidence/commands/setup`,** let a shell read it from the runner's environment, as in `[sh, -c, '… "$NAME"']`. The tool writes each command's line there with every `${env.NAME}` filled, and passes its own environment to each command (read, 2026-12-09).
   - **The tool reads every `${` in the file as a form of its own** (read, 2026-12-09). So in that line, write `$NAME` and not `${NAME}`. The line in the evidence then holds only `$NAME` (reasoned, 2026-12-09).
   - **The `env` entry of `AMQP_URL`** then takes its value from that Secret with `valueFrom` and `secretKeyRef` (contract, section 2).
5. **The image.** The seventh and eighth lines build the probe and its image. In `rollproof.yaml`, `images.probe.local` becomes `rollout-test-probe:dev`. The last line runs the test.

A path in `rollproof.yaml` is relative to the folder that holds that file (read, 2026-12-09). So for a chart in the folder `chart` at your repository's root, write `../../chart`.

When a chart's path leads nowhere, the tool answers with a text such as `deploy.helm.previous.version: required for a chart that is not a path`. A chart that is not a path, such as `oci://…`, needs `version:` in that release, as `previous` has in the README (read, 2026-12-15).

An entry under `values:` is an inline map or the path of a values file. Helm applies the entries in their order, and a later entry wins over an earlier one, key by key (read, 2026-12-09). So put the path of your values file first, relative to the same folder, such as `../../values.yaml`, then the inline entry for `image` and `revision`.

The inline entry passes the sample chart's own names: `image.repository`, `image.digest` and `revision` (read, 2026-12-13). Use the names that your chart takes.

Both releases in the example run the image that `images.system` names, so the candidate replaces pods only when its values change the pod template. In the sample chart, `revision` does that: it goes into an annotation of the pod (read, 2026-12-13).

When both releases run the same image, give your chart such a value. A transition that replaces no pod makes the run not verified (`docs/how-it-works.md`, section 4).

To make a run with other values, such as those of a fault, change the path under `values:` in both releases of `rollproof.yaml`. Then run the last line again. You need no second configuration file.

The copy keeps the example's test broker. Its `setup` line installs RabbitMQ from the copied folder `broker`, in the namespace `mq`, and `images.broker` names its image (read, 2026-12-13). So your values point your system at that broker, `rabbitmq.mq:5672`, as `AMQP_URL` does.

For another broker, change the `setup` line and `images.broker` so that they install yours in the test cluster (reasoned, 2026-12-13).

The copy also holds `rollproof-bad.yaml`, which is example 1's own run with a fault. It names the sample system's chart and example 1's probe, so it does not run in your repository. The five steps neither run it nor change it.

`connect` in `main.go` declares both queues as durable, not exclusive and not deleted when unused, with no arguments. It also consumes the results, and the broker acknowledges each one itself (read, 2026-12-13). Where your system declares a queue with other flags or with arguments, the broker refuses the second declare, so change `connect` to match (read, 2026-12-13).

With a broker other than RabbitMQ, more of `main.go` changes than `send` and `watch`. `connect`, `login`, `brokerError`, the interface `publisher` and the read of `AMQP_URL` in `main` are RabbitMQ's too (read, 2026-12-13). Keep the call of `msgprobe.Main`.

When your system carries the id in a field of a JSON body, and not in `CorrelationId`, the two parts change like this:

- **`send`** puts the id into that field of the body that it publishes. `CorrelationId` is then not needed.
- **`watch`** reads that field from the body of each result, and calls `seen` with its value.
- **A result that `watch` cannot read**, whose body is not JSON or has no string in that field, goes to `seen` with an empty id. The closing note counts it as `unknown`, and its message gets a line of the class `late`. `watch` does not return for it, because a return means that the trace can no longer be read.

When your system carries the id in a header other than `CorrelationId`, `send` sets that header on each message (reasoned, 2026-12-13). `watch` then reads the id from the place where your system's result carries it (reasoned, 2026-12-13).

### Copy example 2

Example 2 copies the same way, from `examples/amqp-leader` in the place of `examples/amqp-workers` (reasoned, 2026-12-13). Its probe takes the place of the service that your system calls, so three more things change:

- **The call.** `handled` in `main.go` takes `POST /handled` with header `X-Message-Id`, answers 204, and answers 400 when the header is missing (read, 2026-12-15). Change the method, path, header and answer to match your system's call. Where your system sends the id in a JSON body, change `handled` to read that field (reasoned, 2026-12-13).
- **The Service.** A second `setup` line installs the folder `probe-service` in the namespace `rollproof-probe`, and its `values.yaml` names the Service `orders-downstream` (read, 2026-12-13). Name it as you like, and use the same name in the address below.
- **The address of the call.** In `rollproof.yaml`, the sample system's value `callUrl` names the Service: `http://orders-downstream.rollproof-probe/handled` (read, 2026-12-13). Point your system's own value for that address at the Service in the same way.

Its `watch` listens on port 8080 and serves `handled` (read, 2026-12-15). For HTTP calls routed to that port, `watch` needs no change (reasoned, 2026-12-15). Its `connect` declares only the queue of the test messages, and consumes nothing (read, 2026-12-13).

### Run a copy in CI

The README's job installs the tool with `go install` into the folder that `GOBIN` names (read, 2026-12-13). It then starts the binary by its path (read, 2026-12-13).

A job that runs a copy needs the tool, the images in `rollproof.yaml`, `go`, `helm` and a container engine (reasoned, 2026-12-13). The action in `docs/github-actions.md` cannot yet be used from another repository (its section 3).

## 7. What a pass shows, and what it does not show

A pass shows that each test message was handled within the deadline, in the three windows of the run. It does not show the following:

- The broker is a small one, on one node, inside the test cluster.
- Ten messages a second say nothing about capacity or about a backlog.
- A send that falls due while the last `Send` still runs is skipped (section 8). It gets no line and judges nothing, so a pass can rest on fewer messages than ten a second. The closing note's `skipped` counts them.
- Nothing is said about a message that is handled twice or out of order. The closing note counts the ids that were seen more than once, and that count judges nothing.
- Where the probe takes the place of a service that the system calls, that service is not tested.
- The report's own line holds: "whatever the custom probe does not check".

This work did not verify these:

- A broker as a managed service.
- arm64. The first block pulls the image for `linux/amd64` alone.
- Docker. One hosted run on 2026-12-09, with Docker 28.0.4 and the overlay2 store, ran the pull, the tag and the three builds of the examples' images. No one typed the page's commands under Docker, ran the copy's own build, or ran another Docker.
- Podman.
- The three examples that are planned.

## 8. The core's rules in words

A team that writes its probe in another language keeps these rules. They are read from section 6 of the spec and from the core's code (read, 2026-12-09). The core reads two settings: `PROBE_DEADLINE`, which is required and is 8 s at most, and `PROBE_EVERY`, which is `100ms` when it is not set.

- **The id.** The core draws eight hexadecimal digits at random when it starts. Each id is those digits, a hyphen and a sequence number of eight digits with zeros in front. An id holds lower-case letters, digits and one hyphen, so it is safe in a header, a topic, a query and a log line.
- **The order of ids.** The ids of a run sort in the order they were sent, because the sequence number has zeros in front.
- **The rate.** The core sends one message every `PROBE_EVERY`, and the first when sending begins. It records the id and the time before it calls `Send`, so a `seen` that comes while `Send` still runs counts.
- **One send at a time.** The core does not call `Send` again until the last call has returned. A send that is due in the meantime is skipped, and it uses no sequence number. It is not sent later in a burst, which would build a backlog, and the closing note counts it.
- **The four rows of judging.** Each message gets one line of the contract. Every line carries `t`, the time when the core called `Send`, then `ms`, how long the check took, and `lag`, how late the send began.

  | What happened | The line |
  | --- | --- |
  | `seen(id)` within the deadline | `{"ok":true,"t":"…","ms":184,"lag":0}` |
  | `Send` returned an error, with no `seen` before it | `{"ok":false,"t":"…","class":"send","ms":12,"lag":0,"detail":{"id":"…","error":"…"}}`, at once |
  | The deadline passed with no `seen`, and `Send` had returned | `{"ok":false,"t":"…","class":"late","ms":5000,"lag":0,"detail":{"id":"…"}}`, at that moment |
  | The deadline passed with no `seen`, and `Send` had not returned | A line of the class `send`, at that moment |

- **The first decision stands.** Whatever comes later for an id changes no line. An id that is unknown, or seen again, changes no line either, and the closing note counts both.
- **The stop and its wait.** On SIGTERM the core sends nothing more, and `Watch` goes on reading. The core waits for each message in flight until it is seen or its deadline passes, which is 8 s at most. Then it ends the reading, writes the closing note and exits with 0.
- **Why the trace is read through the wait.** A failed check that is written while the probe stops counts in the last window, by its `t` (contract, sections 5 and 6). If the reading stopped at SIGTERM, each message in flight would become `late`. A correct system would then fail its rollback.
- **A message undecided at the exit** gets no line, because the contract has no value for "not known yet". The closing note counts it. The core waits neither for `Watch` to return nor for a `Send` that still runs.
- **A part's own output.** The tool reads a pod's two output streams as one. So no line that a part writes may be a JSON object with a top-level `ok`, and none may hold `"ok"` before a colon. Such a line would count as a check or as a fault of the probe (contract, section 4).
- **The core's own log text** begins with `msgprobe:` and goes to standard error. It never begins with `{`, so the tool reads it as log text.
