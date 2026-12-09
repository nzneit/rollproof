# Record of the work: examples for systems that consume messages

What each run showed, and what is not verified. `WORK` is a folder outside the repository that
the tasks make. A file name under it is written `WORK/...`, and `<work>` stands for its path.

## Open point 1

**What was checked.** Whether a Service in the probe's namespace reaches the probe's pod, also
while the pod stops.

**Command**, from the repository's root:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/path:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f PLAN/open-points/service-and-note.yaml --name op1 --out <work>/op1
```

**Versions.** Engine nerdctl 2.4.2, with kind through `KIND_EXPERIMENTAL_PROVIDER=nerdctl`. Helm
4.3.2 ran the setup command; the chart's render was also checked under Helm 3.22.1. Kubernetes
v1.37.0, from the first line of the report (`rollproof: PASS   orders (Helm) on Kubernetes
v1.37.0 in kind`). busybox 1.37.0 was the probe and the caller.

**What the run showed.** The verdict was `rollproof: PASS` and the exit code was 0. A caller in
the namespace `caller` connected to `orders-downstream.rollproof-probe` every 0.2 s. In
`WORK/op1/evidence/probe.log` the stop was asked at `S` = 1796801460 (`stop asked at 1796801460`).

| Count | Value |
| --- | --- |
| Lines `call at N`, in all | 419 |
| Of these, with `N` below `S` | 383 |
| Of these, with `N` equal to `S` | 5 |
| Of these, with `N` above `S` | 31 |
| Distinct values of `N` above `S` | 7 (`S` + 1 to `S` + 7) |

**What the table says.** 100 calls or more in all, and 10 or more above `S` in 5 distinct
seconds or more: open point 1 holds. The Service reaches the pod, also while it stops. The
Service needs no `publishNotReadyAddresses`.

**Date.** 2026-12-09.

## Open point 2

### A first reading, from example 2's cluster runs

**What was checked.** The `slowest_in_time_ms` of example 2's runs that pass, which decision 11
calls `S`.

**Command.** The three runs of example 2 under "The cluster runs".

**What the runs showed.** These are a first reading on the workstation, not the rule's number.

| Run | `slowest_in_time_ms` |
| --- | --- |
| `TestExampleAMQPLeader/helm-3` | 229 |
| `TestExampleAMQPLeader/helm-4` | 440 |

The larger is 440, below 2,500. The run by hand under "The cluster runs" gave 178. In each run
the slowest message was in the rollback's window, where the lease passes to a new pod.

**Date.** 2026-12-09.

### The workstation's number, from twenty runs

**What was checked.** `S` on the workstation, by decision 11: the largest `slowest_in_time_ms` of
example 2's five runs that pass among the twenty runs under "The cluster runs".

**Command.** The twenty runs under "The cluster runs", whose output is `WORK/twenty`.

**What the runs showed.** The ten runs that pass, in the order they ran:

| Run | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 |
| --- | --- | --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-4` | 56 | 20 | 52 | 30 | 32 |
| `TestExampleAMQPLeader/helm-4` | 667 | 539 | 446 | 933 | 380 |

`S` is 933, the largest of example 2's five. It is below 2,500, so by decision 11 the deadline
stays 5 s and no value changes. The bound from the library's source is 1.1 s for a lease that was
given up: a retry period of 0.5 s times 2.2 (`k8s.io/client-go` v0.37.3,
`tools/leaderelection/leaderelection.go`).

**How `S` is read.** Decision 11's `S`, and the margin of spec section 9 that a run that passes
asserts, are read as "of the judged windows": the largest `ms` of the lines with `"ok":true` in
`evidence/probe.log` whose `t` is at or after the steady window's start in `evidence/windows.json`.
This departed from the letter of spec section 9 as it then stood, which named the closing note's
`slowest_in_time_ms`, and the controller ruled it after the whole-branch review. The reason is spec
section 6: misses before the windows cost nothing. The ten runs above give the same numbers under
both readings, so `S` stays 933.

The maintainer had not ruled on this reading of spec section 9 when the hosted run started. The
word for the hosted run, on 2026-12-09, answered a question that named it. The question read:
"The margin check reads over the judged windows (ruling R42), not the whole run as spec §9
literally says". The answer was "Push and run". Whether the spec's text changes to match was left
to the maintainer, and pull request 2's body (#34) asked it. On 2026-12-09, after the merge of #34
and #40, the maintainer ruled that the text of spec section 9 changes to match this reading. The
harness already asserts it, and `docs/testing.md` states it. A margin over the whole closing note
would fail a run for a miss before the steady window, and spec section 6 says that such a miss
costs nothing. The spec's text now says so.

**The values as they now stand**, in each of the four configurations:

| Value | Setting |
| --- | --- |
| The deadline, `PROBE_DEADLINE` | 5 s |
| `limits.silence` | 8 s, set in the configuration |
| `limits.steady` | 10 s, the tool's default |
| `limits.settle` | 15 s, the tool's default |

**Date.** 2026-12-09.

### The hosted runner's number

**What was checked.** `S` on a hosted runner, and decision 11's rule with both numbers.

**Command.** The hosted run, under "The hosted run". Its log is `WORK/hosted-log`.

**What the runs showed.** The two runs of example 2 that passed gave the same figure in the closing
note and in the judged windows:

| Run | `slowest_in_time_ms`, closing note and judged windows |
| --- | --- |
| `TestExampleAMQPLeader/helm-3` | 423 |
| `TestExampleAMQPLeader/helm-4` | 478 |

The run of the variant, `TestExampleAMQPLeaderBad/helm-4`, gave 4922 in both. It does not count:
decision 11 takes the runs that pass, and a variant's run passes its test by failing the tool's
check.

**The rule once more.** `S` is the largest figure of example 2's runs that pass, on the workstation
and on the hosted runner: 933 from the workstation's twenty runs, and 478 at most from the hosted
runner. `S` stays 933, below 2,500, so by decision 11 the deadline stays 5 s, `limits.silence`
stays 8 s, and no value changes. Task 13's Steps 1 and 2 are not done again, and no second hosted
run is asked for. The values in the table above stand.

**Date.** 2026-12-09.

## Open point 3

Task 7 checked RabbitMQ's image and whether the fixed login works from another pod. The broker's
time to start and its memory were measured on the workstation in Tasks 8, 10 and 13, and on a
hosted runner in Task 14.

### RabbitMQ's image

**What was checked.** The newest release of RabbitMQ 4 in its `-alpine` form, by the digest of
the tag's index (decision 12).

**Commands:**

```
nerdctl pull --platform linux/amd64 docker.io/library/rabbitmq:4-alpine
nerdctl image inspect --format "{{index .RepoDigests 0}}" docker.io/library/rabbitmq:4-alpine
nerdctl run --rm docker.io/library/rabbitmq:4-alpine rabbitmqctl version
nerdctl tag docker.io/library/rabbitmq:4-alpine rollproof-example-rabbitmq:dev
```

**What they showed.**

- The reference is
  `docker.io/library/rabbitmq@sha256:c71e1fed771e837b535e8dc6f54f09b6048190b71e85003d02afc07e6542f0df`.
  The second command printed the short name `rabbitmq@sha256:c71e1fed…`; the record writes it in
  full.
- The digest is the tag's index, not the amd64 manifest. The pull named it with the media type
  `application/vnd.oci.image.index.v1+json`. `nerdctl image inspect --mode=native` gave the same
  media type and digest. The index lists eight platforms, and its amd64 manifest has another
  digest, `sha256:8d62b547dafcbae167c87cac2016e03eff132c6a8a4da891adb76120489dbd07`.
- The version is 4.4.1. The third command printed `4.4.1`, and the image's variable
  `RABBITMQ_VERSION` is `4.4.1`.

**Date.** 2026-12-09.

### The first run, and durable queues

**Command**, from the repository's root:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-workers/rollproof.yaml --out <work>/workers
```

`<work>/helm-only` holds one link, `helm`, to Helm 4.3.2 in `.tools/helm-4`. The run's evidence
was then moved to `WORK/workers-run1/`, because the run that passes, below, wrote to
`<work>/workers`.

**What the run showed.** The verdict was `not-verified` and the exit code was 2. The reasons were
`probe-exited` ("the probe exited before its first observation, with exit code 1") and
`internal-error` ("the probe's log could not be followed without a gap"). The setup passed. Each
pod of the sample system connected, and then the broker refused its first declare:

```
system: open a channel on the broker at rabbitmq.mq:5672: declare the queue orders.new: Exception (541) Reason: "INTERNAL_ERROR - Feature `transient_nonexcl_queues` is deprecated.\nBy default, this feature is not permitted anymore.\n..."
```

**What was changed.** RabbitMQ 4.4.1 refuses a queue that is neither durable nor exclusive, and an
exclusive queue cannot be shared by the pods. So the sample system and the probe now declare
`orders.new` and `orders.done` durable, with the other flags as before. The spec fixes no
durability; the plan's names said "neither is durable", and now say "both are durable". The
commit is "Declare the example queues durable, because RabbitMQ 4.4 refuses a queue that is
neither durable nor exclusive". The messages are not marked persistent.

**Date.** 2026-12-09.

### The login

**What was checked.** Whether the login `guest` works from another pod.

**What the runs showed.** It does. In the first run each pod of the sample system logged
`connected to the broker at rabbitmq.mq:5672` before the declare. In the two runs below, the
probe and the pods ran in other namespaces than the broker. The image allows it in
`/etc/rabbitmq/conf.d/10-defaults.conf`, which holds `loopback_users.guest = false`. That was read
with `nerdctl run --rm --entrypoint sh docker.io/library/rabbitmq:4-alpine -c '...'`, by `ls` of
`/etc/rabbitmq/conf.d/` and `cat` of each file. So the broker's charts need no ConfigMap.

**Date.** 2026-12-09.

### The run that passes, and its variant

**Commands**, from the repository's root, after the queues were made durable and the images
`rollproof-example-system:dev` and `rollproof-example-amqp-workers-probe:dev` were built again:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-workers/rollproof.yaml --out <work>/workers
tail -n 1 <work>/workers/evidence/probe.log
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-workers/rollproof-bad.yaml --out <work>/workers-bad
jq -c "[.verdict, (.windows[] | [.name, .result, .failed_by_class])]" <work>/workers-bad/result.json
tail -n 1 <work>/workers-bad/evidence/probe.log
```

**What the runs showed.**

| Run | Verdict | Exit code | Windows |
| --- | --- | --- | --- |
| `rollproof.yaml` | `rollproof: PASS` | 0 | steady 100 checks, deploy 176, rollback 180; none failed |
| `rollproof-bad.yaml` | `rollproof: FAIL` | 1 | steady pass; deploy fail, `late` 10; rollback not run |

The `jq` line of the variant was
`["fail",["steady","pass",{}],["deploy","fail",{"late":10}],["rollback","not-run",{}]]`.

The closing notes, the last line of each `probe.log`, after the tool's timestamp:

```
msgprobe: done sent=612 in_time=612 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=4 slowest_late_ms=0
msgprobe: done sent=440 in_time=430 late=10 late_then_handled=0 never_handled=10 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=2 slowest_late_ms=0
```

The run that passes has `send_failed=0`, `undecided=0` and `seen_again=0`. The variant has
`never_handled=10`: the messages that the stopped pods took and never handled.

**Date.** 2026-12-09.

### The broker's start and memory, on the workstation

**What was checked.** How long RabbitMQ's pod took from its creation to its Ready condition, and
how much memory its container's cgroup held. The harness asks the cluster once, when the steady
window has begun: `.tools/kubectl get pods --namespace mq --output json`, and
`.tools/kubectl exec deploy/rabbitmq --namespace mq -- cat /sys/fs/cgroup/memory.current`. The
pod's times are whole seconds. `memory.current` counts the page cache and the kernel's memory
too. So the figure is an upper bound of RabbitMQ's own use, at one moment, and not a peak.

**Command.** The three runs under "The cluster runs".

**What the runs showed.** These are the workstation's numbers, not a hosted runner's. Each run
measured; none logged `broker: not measured`.

| Run | The harness's `broker:` line |
| --- | --- |
| `TestExampleAMQPWorkers/helm-3` | `broker: ready 2s after its pod was created; 134832128 bytes of memory` |
| `TestExampleAMQPWorkers/helm-4` | `broker: ready 3s after its pod was created; 136941568 bytes of memory` |
| `TestExampleAMQPWorkersBad/helm-4` | `broker: ready 3s after its pod was created; 156557312 bytes of memory` |

**Date.** 2026-12-09.

### The broker's start and memory in example 2's runs, on the workstation

**What was checked.** The same two numbers, measured in the same way: the pod's times in whole
seconds, and the container cgroup's `memory.current`, which also counts the page cache and the
kernel's memory.

**Command.** The three runs of example 2 under "The cluster runs".

**What the runs showed.** These are the workstation's numbers, not a hosted runner's. Each run
measured; none logged `broker: not measured`.

| Run | The harness's `broker:` line |
| --- | --- |
| `TestExampleAMQPLeader/helm-3` | `broker: ready 2s after its pod was created; 137789440 bytes of memory` |
| `TestExampleAMQPLeader/helm-4` | `broker: ready 2s after its pod was created; 135032832 bytes of memory` |
| `TestExampleAMQPLeaderBad/helm-4` | `broker: ready 3s after its pod was created; 126484480 bytes of memory` |

**Date.** 2026-12-09.

### The broker's start and memory on a hosted runner

**What was checked.** The same two numbers, measured in the same way, in the six runs of the hosted
run: the pod's times in whole seconds, and the container cgroup's `memory.current`, which also
counts the page cache and the kernel's memory.

**Command.** The hosted run, under "The hosted run". Its log is `WORK/hosted-log`.

**What the runs showed.** Each run measured; none logged `broker: not measured`.

| Run | The harness's `broker:` line |
| --- | --- |
| `TestExampleAMQPWorkers/helm-3` | `broker: ready 4s after its pod was created; 102367232 bytes of memory` |
| `TestExampleAMQPWorkers/helm-4` | `broker: ready 4s after its pod was created; 100003840 bytes of memory` |
| `TestExampleAMQPWorkersBad/helm-4` | `broker: ready 3s after its pod was created; 104542208 bytes of memory` |
| `TestExampleAMQPLeader/helm-3` | `broker: ready 4s after its pod was created; 100061184 bytes of memory` |
| `TestExampleAMQPLeader/helm-4` | `broker: ready 4s after its pod was created; 100024320 bytes of memory` |
| `TestExampleAMQPLeaderBad/helm-4` | `broker: ready 4s after its pod was created; 102486016 bytes of memory` |

The broker was ready 3 s to 4 s after its pod was created, and held 100003840 to 104542208 bytes
(about 95 to 100 MiB). The runner had 4 CPUs and 15.61 GiB of memory.

**Date.** 2026-12-09.

## Open point 4

**What was checked.** Whether a line that the probe writes 7 s after the tool asked it to stop
is in `evidence/probe.log`.

**Command, engine and versions.** The same run as under "Open point 1": the same command, nerdctl
2.4.2, Helm 4.3.2, Kubernetes v1.37.0.

**What the run showed.** `grep -c "msgprobe: done sent=0"` gave 1. The line is the last line of
`WORK/op1/evidence/probe.log`, stamped 07:31:07.12; the line `stop asked at 1796801460` is stamped
07:31:00.06, so the last line came 7.06 s after the stop. Counts: 419 lines `call at`, 31 of
them above `S` = 1796801460.

**What the table says.** The line is there: open point 4 holds. The tool's evidence keeps a line
that a probe writes 7 s after it was asked to stop.

**Date.** 2026-12-09.

**With the core.** In both runs of example 1 under "Open point 3", the core's own closing note,
written at the stop, is the last line of `evidence/probe.log` (2026-12-09).

## The floor and the third module

**What was checked.** Whether the floor finds the examples' module, `examples/`, as a third
module and passes it.

**Command**, from the repository's root: `go tool floor fix`, then `go tool floor check`.

**What the run showed.** The check ended `Result: PASS` and printed three headings: `.`,
`examples` and `proofs`. Under `examples`, the lines of `test` and of `crap`:

```
test              ok      1.1 s   host linux/amd64, seed 2954216764607733152
crap              ok      0.1 s   14 functions judged
```

**Date.** 2026-12-09.

**The floor at `ef4c480`**, the commit before the final acceptance, from
`WORK/floor-after-task-14-part1.txt`: `go tool floor check` ended `Result: PASS`, with exit 0. Under
`examples`, `test` was `ok` and `crap` was `ok` with 74 functions judged. Date: 2026-12-09.

## The cluster runs

### Example 1's three runs

**What was checked.** That example 1 passes under Helm 3 and Helm 4 with `slowest_in_time_ms`
below half the deadline, and that its variant with the fault fails under Helm 4 in the deploy's
window, with the class `late` and `never_handled` above 0.

**Command**, from the repository's root:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 -count=1 ./e2e/ -run "^TestExampleAMQPWorkers" -v -timeout 40m
```

Its output is `WORK/runs-workers`.

**Engine and versions.** nerdctl 2.4.2, with kind through the tool. Helm 3.22.1 and 4.3.2 from
`.tools/`. Kubernetes v1.37.0, from the first line of each report. RabbitMQ 4.4.1 by the
harness's `rabbitmqRef`.

**What the runs showed.** `--- PASS` for all three, and `ok` for the package after 441.4 s. The
times are go test's, and each holds the cluster's creation and removal. The first holds the
preparation of the tool and the images too. The second run took longer than the first all the
same. Its windows were about as long: steady 10.0 s, deploy 17.5 s and rollback 17.0 s, against
10.0 s, 17.6 s and 18.0 s. Why it took longer was not looked into.

| Run | Time | Verdict | Windows |
| --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-3` | 121.98 s | `rollproof: PASS` | steady 100 checks, deploy 175, rollback 181; none failed |
| `TestExampleAMQPWorkers/helm-4` | 203.49 s | `rollproof: PASS` | steady 99 checks, deploy 176, rollback 170; none failed |
| `TestExampleAMQPWorkersBad/helm-4` | 115.93 s | `rollproof: FAIL` | steady 100 checks, none failed; deploy 195, 11 failed, `late` 11; rollback not run |

The closing notes, in the same order, as the harness logged them:

```
msgprobe: done sent=610 in_time=610 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=2 slowest_late_ms=0
msgprobe: done sent=599 in_time=599 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=9 slowest_late_ms=0
msgprobe: done sent=447 in_time=436 late=11 late_then_handled=0 never_handled=11 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=13 slowest_late_ms=0
```

The largest `slowest_in_time_ms` of a run that passes is 9, far below half the deadline of 5 s.
After the runs, `nerdctl ps -a` listed no container.

**Date.** 2026-12-09.

### Example 2 by hand

**What was checked.** That example 2 passes once under Helm 4, and that its variant with the
fault fails in the deploy's window with the class `late`, before the harness runs them.

**Commands**, from the repository's root, after `bin/system` and `rollproof-example-system:dev`
were built again from the tip that holds the election:

```
env CGO_ENABLED=0 go -C examples build -trimpath -ldflags "-s -w" -o ../bin/probe ./amqp-leader/probe
nerdctl build -t rollproof-example-amqp-leader-probe:dev -f examples/amqp-leader/probe/Dockerfile bin
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-leader/rollproof.yaml --out <work>/leader
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 PATH=<work>/helm-only:/usr/local/bin:/usr/bin:/bin ./bin/rollproof run -f examples/amqp-leader/rollproof-bad.yaml --out <work>/leader-bad
tail -n 1 <work>/leader/evidence/probe.log
jq -c "[.verdict, (.windows[] | [.name, .result, .failed_by_class])]" <work>/leader-bad/result.json
```

**What the runs showed.**

| Run | Verdict | Exit code | Windows |
| --- | --- | --- | --- |
| `rollproof.yaml` | `rollproof: PASS` | 0 | steady 100 checks, deploy 184, rollback 180; none failed |
| `rollproof-bad.yaml` | `rollproof: FAIL` | 1 | steady pass; deploy fail, `late` 100; rollback not run |

The `jq` line of the variant was
`["fail",["steady","pass",{}],["deploy","fail",{"late":100}],["rollback","not-run",{}]]`. The
closing notes, after the tool's timestamp:

```
msgprobe: done sent=620 in_time=620 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=178 slowest_late_ms=0
msgprobe: done sent=441 in_time=341 late=100 late_then_handled=100 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=4996 slowest_late_ms=14992
```

In the variant every late message was handled at last: `slowest_late_ms` is about the lease of
15 s.

**Date.** 2026-12-09.

### Example 2's three runs

**What was checked.** That example 2 passes under Helm 3 and Helm 4 with `slowest_in_time_ms`
below half the deadline, and that its variant with the fault fails under Helm 4 in the deploy's
window, with the class `late`.

**Command**, from the repository's root:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 -count=1 ./e2e/ -run "^TestExampleAMQPLeader" -v -timeout 40m
```

Its output is `WORK/runs-leader`.

**Engine and versions.** nerdctl 2.4.2, with kind through the tool. Helm 3.22.1 and 4.3.2 from
`.tools/`. Kubernetes v1.37.0, from the first line of each report. RabbitMQ 4.4.1 by the
harness's `rabbitmqRef`.

**What the runs showed.** `--- PASS` for all three, and `ok` for the package after 399.7 s. The
times are go test's, and each holds the cluster's creation and removal; the first holds the
preparation too.

| Run | Time | Verdict | Windows |
| --- | --- | --- | --- |
| `TestExampleAMQPLeader/helm-3` | 123.69 s | `rollproof: PASS` | steady 100 checks, deploy 183, rollback 190; none failed |
| `TestExampleAMQPLeader/helm-4` | 152.66 s | `rollproof: PASS` | steady 100 checks, deploy 177, rollback 180; none failed |
| `TestExampleAMQPLeaderBad/helm-4` | 123.30 s | `rollproof: FAIL` | steady 100 checks, none failed; deploy 179, 101 failed, `late` 101; rollback not run |

The closing notes, in the same order, as the harness logged them:

```
msgprobe: done sent=628 in_time=628 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=229 slowest_late_ms=0
msgprobe: done sent=612 in_time=612 late=0 late_then_handled=0 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=440 slowest_late_ms=0
msgprobe: done sent=451 in_time=350 late=101 late_then_handled=101 never_handled=0 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=4993 slowest_late_ms=15089
```

The largest `slowest_in_time_ms` of a run that passes is 440, below half the deadline of 5 s.
Each `probe.log` holds the contract's lines and the core's two lines `msgprobe: start` and
`msgprobe: done`, and no line of the probe's server. After the runs, `nerdctl ps -a` listed no
container.

**Date.** 2026-12-09.

### The election in example 2's runs

**What was checked.** What the system pods' logs, under `evidence/pods/<pod>/system.log` of each
results folder, show of the election. The logs hold client-go's lines `Attempting to acquire
leader lease...` and `Successfully acquired lease`, with `lock="orders/orders"`, and the system's
line `system: stopped`. The system writes `system: stopped` after it has given up the lease,
except with `keep-lease`.

**What the runs showed.**

- In every run one pod at a time logged `Successfully acquired lease`; the other pods logged only
  that they tried. No log holds `forbidden`.
- The second pod of each run's first install logged `Error initially creating lease lock` with
  `already exists`: the API server took its create of the lease and refused it only because the
  first pod had made the lease.
- The time from the leader's `system: stopped` to the next `Successfully acquired lease`:

| Run | Deploy | Rollback |
| --- | --- | --- |
| By hand, `rollproof.yaml` | 0.06 s | 0.20 s |
| `TestExampleAMQPLeader/helm-3` | 0.16 s | 0.31 s |
| `TestExampleAMQPLeader/helm-4` | 0.35 s | 0.47 s, then 0.13 s |
| By hand, `rollproof-bad.yaml` | 15.09 s | not run |
| `TestExampleAMQPLeaderBad/helm-4` | 15.16 s | not run |

In the rollback of `TestExampleAMQPLeader/helm-4` the lease went first to the candidate's other
pod, which was stopped 0.5 s later, and then to a pod of the previous release. That run's
slowest message, 440 ms, falls in this window. With `keep-lease` the lease was taken only when it
ran out, about 15 s after the stop.

**Date.** 2026-12-09.

### The twenty runs

**What was checked.** That each of the four configurations gives its expected verdict five times
in a row under Helm 4 (spec, 9).

**Command**, from the repository's root:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 -count=5 ./e2e/ -run '^TestExample/^helm-4$' -v -timeout 150m
grep -c -E "^ +--- PASS: TestExample[A-Za-z0-9]+/helm-4 " WORK/twenty
grep -c -E "^ +--- FAIL" WORK/twenty
```

Its output is `WORK/twenty`. Each round runs the four configurations in turn, and the next round
reuses each results folder. So each run's folder was copied to `WORK/twenty-results/` as soon as
the run was reported.

**Engine and versions.** nerdctl 2.4.2, with kind through the tool. Helm 4.3.2 from `.tools/`.
Kubernetes v1.37.0, from the first line of each report. RabbitMQ 4.4.1 by the harness's
`rabbitmqRef`.

**What the runs showed.** The first `grep` printed 20, and the second printed 0. The package
ended `ok` after 3300.2 s. Each run's `result.json` gave its expected verdict: `pass` with three
windows that pass for the two configurations that pass; `fail` for the two variants, with the
deploy's window failed by `late` alone and the rollback not run.

| Run | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 |
| --- | --- | --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-4` | 190.62 s | 170.85 s | 167.65 s | 168.24 s | 161.66 s |
| `TestExampleAMQPWorkersBad/helm-4` | 164.95 s | 158.26 s | 164.37 s | 156.40 s | 152.98 s |
| `TestExampleAMQPLeader/helm-4` | 183.09 s | 174.60 s | 175.04 s | 171.38 s | 173.49 s |
| `TestExampleAMQPLeaderBad/helm-4` | 159.15 s | 154.79 s | 149.95 s | 153.77 s | 148.96 s |

The times are go test's, and each holds the cluster's creation and removal. The first holds the
preparation too.

The closing notes' numbers that judge, from the harness's lines:

| Run | Round 1 | Round 2 | Round 3 | Round 4 | Round 5 |
| --- | --- | --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-4`, `slowest_in_time_ms` | 56 | 20 | 52 | 30 | 32 |
| `TestExampleAMQPWorkersBad/helm-4`, `never_handled` | 10 | 12 | 12 | 12 | 11 |
| `TestExampleAMQPLeader/helm-4`, `slowest_in_time_ms` | 667 | 539 | 446 | 933 | 380 |
| `TestExampleAMQPLeaderBad/helm-4`, `late` | 100 | 98 | 102 | 104 | 95 |

In each run of example 1's variant, `late` equals `never_handled`. In each run of example 2's
variant, `late_then_handled` equals `late`, and `slowest_late_ms` is 14400 to 15314, about the
lease of 15 s. Each run that passes has `send_failed=0`, `skipped=0`, `seen_again=0`,
`unknown=0` and `undecided=0`. One run of example 1's variant, in round 4, has `skipped=1`.

**What the count is worth.** The count shows little: a configuration that fails 45 runs of 100
still gives five passes in a row once in twenty tries (spec, 9). The stronger evidence is the
margin. In each of the ten of these twenty runs that passed, `slowest_in_time_ms` was below half
the deadline of 5 s, which is 2,500: the largest was 933, in example 2. The judged windows give
the same ten numbers ("How `S` is read", under "Open point 2"). One run that passed on this day
had a closing note above that margin: the page's run of example 2 in bash, under "The page's
commands", has `slowest_in_time_ms=4970`, from a stall before its steady window. Its judged
windows give 768, and that is the margin that the harness now asserts.

**The broker.** Every run measured the broker, and none logged `broker: not measured`. Its pod
became ready 12 s to 23 s after it was created, and its memory was 117760000 to 164651008 bytes.
In the six runs before these the pod became ready in 2 s or 3 s. Why it took longer here was not
looked into.

After the runs, `nerdctl ps -a` listed no container.

**Date.** 2026-12-09.

### The six runs of the changed harness

**What was checked.** That the harness, once it asserts the margin over the judged windows, gives
each of the six runs its expected verdict. These are the first cluster runs of the changed harness.

**Command**, from the repository's root, at the commit before this record's:

```
env KIND_EXPERIMENTAL_PROVIDER=nerdctl CGO_ENABLED=0 go test -tags examples -p 1 ./e2e/ -run '^TestExample' -v -timeout 120m
grep -c -E "^ +--- PASS: TestExample[A-Za-z0-9]+/helm-[34] " WORK/r7-six
grep -c -E "^ +--- FAIL" WORK/r7-six
```

Its output is `WORK/r7-six`, and the results folders were copied to `WORK/r7-six-results/`.

**Engine and versions.** nerdctl 2.4.2, with kind through the tool. Helm 3.22.1 and 4.3.2 from
`.tools/`. Kubernetes v1.37.0. RabbitMQ 4.4.1 by the harness's `rabbitmqRef`.

**What the runs showed.** The first `grep` printed 6, and the second printed 0. The package ended
`ok` after 1046.9 s. Each run's `result.json` gave its expected verdict: `pass` with three windows
that pass for the four runs that pass; `fail` for the two variants, with the deploy's window
failed by `late` alone (11 in example 1, 105 in example 2) and the rollback not run. The harness
logged both figures of the margin for each run:

| Run | Time | Closing note's `slowest_in_time_ms` | Judged windows | Broker ready |
| --- | --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-3` | 195.79 s | 45 | 45 | 21 s |
| `TestExampleAMQPWorkers/helm-4` | 174.33 s | 48 | 48 | 21 s |
| `TestExampleAMQPWorkersBad/helm-4` | 164.51 s | 55 | 15 | 23 s |
| `TestExampleAMQPLeader/helm-3` | 175.39 s | 304 | 304 | 15 s |
| `TestExampleAMQPLeader/helm-4` | 181.38 s | 256 | 256 | 22 s |
| `TestExampleAMQPLeaderBad/helm-4` | 155.46 s | 4955 | 4955 | 16 s |

The four runs that pass have the same figure under both readings, each far below 2,500. Example
2's two, 304 and 256, are below `S`, which stays 933. Example 1's variant shows `never_handled=11`,
and example 2's `late_then_handled` equal to `late`, 105, with `slowest_late_ms=15422`. The
broker's memory was 126988288 to 155979776 bytes.

After the runs, `nerdctl ps -a` listed no container.

**Date.** 2026-12-09.

## The page's commands

**What was checked.** That every line of the three blocks of the page's section 6 runs as it is
written, and does the same in bash and in fish (spec, 9).

**How the lines ran.** Each line ran once as `bash -c '<line>'` and once as `fish -c '<line>'`,
with `nerdctl` in the place of `docker` and `env KIND_EXPERIMENTAL_PROVIDER=nerdctl
CGO_ENABLED=0` before each `rollproof run`. `<work>/helm-only`, which holds Helm 4.3.2, was first
on the `PATH`. The six runs of the tool ran one at a time.

- **The first two blocks** ran from the root of `<clone>`, a clean clone of the branch
  `message-system-examples-2` at `702a64a`, made by `git clone --branch
  message-system-examples-2`. Bash ran the first block and then the second; fish then did the
  same in the same clone.
- **The copy block** ran in two new empty repositories outside this one, made by `git init`: one
  for bash and one for fish. `<clone>/bin`, which the first block built, was also on the `PATH`.
  In each shell the first six lines ran, and the sixth failed:

  ```
  amqp-workers/probe/main.go:13:2: package rollproof-examples/internal/msgprobe is not in std (...)
  FAIL	example.com/team/rollout-test/amqp-workers/probe [setup failed]
  ok  	example.com/team/rollout-test/internal/msgprobe	1.067s
  ```

  Then the page's steps were done by hand, as the page says. Step 2 changed the import in
  `main.go` to `example.com/team/rollout-test/internal/msgprobe`, and the sixth line then passed.
  Step 4 changed nothing, because the sample system stood for the team's system. Step 3 set both
  `chart:` lines to `<clone>/examples/system/chart`, with the example's own values. Step 5 set
  `images.probe.local` to `rollout-test-probe:dev`. Then the seventh to ninth lines ran.

**What the lines showed.** Every line exited 0 in both shells, but for the sixth line of the copy
block before step 2, which exited 1 in both. Each line printed the same in both shells, but for
times, counts of checks, the order of two lines of `nerdctl` and the names of results folders.
Each run of the tool printed `rollproof: PASS` and exited 0.

| Block | Shell | Time of the block | Time of `rollproof run` | Closing note's `slowest_in_time_ms` | Results folder |
| --- | --- | --- | --- | --- | --- |
| Example 1 | bash | 176.6 s | 169.2 s | 108 | `WORK/page-bash-block1-results` |
| Example 2 | bash | 191.5 s | 190.8 s | 4970 | `WORK/page-bash-block2-results` |
| Example 1 | fish | 170.4 s | 166.9 s | 10 | `WORK/page-fish-block1-results` |
| Example 2 | fish | 170.2 s | 169.7 s | 420 | `WORK/page-fish-block2-results` |
| The copy | bash | 172.9 s | 162.5 s | 64 | `WORK/page-bash-block3-results` |
| The copy | fish | 171.2 s | 168.9 s | 15 | `WORK/page-fish-block3-results` |

Each line's output and time is in `WORK/page-<shell>-block<n>`. A block's time is the sum of its
lines' times. For the copy it holds each line once, with the sixth line's run that passed, and not
the first run of the sixth line or the edits by hand. The page gives bash's three times. The
engine already held RabbitMQ's image and kind's node image from the twenty runs, and Go's build
cache was warm.

**Which times the page gives.** Step 3 says "Measure the two `rollproof run` commands of the
examples and the whole third block". The page gives the time of each whole block in bash instead,
because its three sentences say "The eight commands took", "The three commands took" and "The nine
commands of the block took". So `TIME-1` is 176.6 s and `TIME-2` is 191.5 s, where the `rollproof
run` commands alone took 169.2 s and 190.8 s in bash, and 166.9 s and 169.7 s in fish. The driver
timed each line, so each `rollproof run` was measured on its own. `TIME-2`, 3 min 11.5 s, comes from
the bash run with the stall of 5.3 s below; fish ran the same block in 170.2 s. The stall explains
at most 5.3 s of the 21.3 s between the two, the bash `rollproof run` of 190.8 s is above all five
`TestExampleAMQPLeader/helm-4` runs of the twenty (171.38 s to 183.09 s), and the rest was not
looked into.

**Example 2's run in bash.** Its verdict was `pass`, with three windows that pass, but its closing
note was `sent=663 in_time=660 late=3 late_then_handled=3 never_handled=0 ... slowest_in_time_ms=4970
slowest_late_ms=5269`. Its first call to the probe's Service, at the probe's start, was refused,
and the leader put the message back (`system: put back message ...-00000001: ... connect:
connection refused`). No message was handled again until 5.3 s later. The three late lines, and
the in-time messages of 4970 ms, are stamped before the steady window began, so they judge
nothing. The report said so in its lines on the install: `201 checks, 3 failed (late 3), the last
19.8 s before the steady window`. The same refused first call is in the logs of six of the ten
runs of example 2 among the twenty, where the next call 0.1 s later passed. Why the calls stalled
for 5 s in this run was not looked into. The harness then read `slowest_in_time_ms` from the
closing note of the whole run, so it would have failed this run on its margin, though every window
passed. It now reads the margin over the judged windows, which gives 768 for this run. The copy in
bash is the one other run here whose two readings differ: 64 in its note, from a message 0.2 s
before its steady window, and 59 in its judged windows.

**Date.** 2026-12-09.

### What the page's statements rest on

**The workstation** (finding 2a). The page's section 1 says "16 CPUs, rootless nerdctl 2.4.2, Go
1.27.4". Each was read after the runs, on the same machine, on 2026-12-09:

| Command | The line that shows it |
| --- | --- |
| `nproc` | `16` |
| `go version` | `go version go1.27.4 linux/amd64` |
| `nerdctl info` | `rootless`, in the list of security options; `Server Version: v2.4.2` |
| `nerdctl --version` | `nerdctl version 2.4.2` |

Each figure is the page's. The page's section 1 now marks the sentence "run, 2026-12-09".

**The choice of engine** (finding 2b). The page's section 6 says that the tool takes the engine
that `KIND_EXPERIMENTAL_PROVIDER` names, and otherwise the first of `docker`, `nerdctl` and
`podman` that answers. Both statements are read from `docs/first-run.md`, line 57, and from the
tool's design, section 8, "The action" (lines 1560 to 1564). Each was checked on 2026-12-09. No run
let the tool choose: see "What the acceptance named" under "Not verified". The page marks both
sentences "read, 2026-12-09".

**The three "read" statements of step 4** (finding 2c). Each source was opened on 2026-12-09:

- **`evidence/probe-pod.json` holds the pod as the cluster gives it.** `internal/probe/pod.go`,
  line 79 (the field's comment) and lines 671 to 695 (`writeEvidence` reads the pod and writes it).
- **The line in `evidence/commands/setup` has each `${env.NAME}` filled, and a command gets the
  tool's environment.** `internal/config/load.go`, line 416 (`Load` fills every `${env.NAME}`);
  `internal/deploy/command.go`, line 422 (the command's line is written to its evidence file);
  `cmd/rollproof/wire.go`, lines 197 to 204 (`Environ: os.Environ()`). The tool's design,
  section 7, lines 962 to 971, takes eleven `HELM_` variables out of that environment.
- **Every `${` is a form of the tool.** `internal/config/substitute.go`, line 80: any other `${`
  is rejected with the error "a ${…} form that this tool does not know".

**Two statements marked "run"** (finding 5), each held by a line from `WORK`:

- **`msgprobe: start` names both bounds.** `WORK/page-fish-block1-results`, in `probe.log`:
  `msgprobe: start deadline=5s every=100ms; the configuration must set limits.silence above 5.1s
  and limits.settle to 5s or more`.
- **The report's last line names the results folder.** The last two lines of
  `WORK/task7-run-workers.txt` are `results: <path>` and `exit=0`, where `<path>` is the run's
  results folder.

## The cold reader

**What was checked.** Whether an agent that has seen neither the spec nor this plan can copy
example 1 into an empty repository by the page alone, reach a pass, and then reach a fail with the
sample system set to its fault (spec, 9).

**The brief.** Task 13's Step 4, in `PLAN/07-the-page-and-delivery.md`, lines 224 to 239, given
word for word, with `<clone>` and `<work>` replaced by their paths and nothing else changed. Four
lines of setting came before it, outside the brief and not part of it:

- its working folder was `WORK/team`, the brief's "this repository";
- it was to start no other agent;
- any commit that it made was to carry no mark of an AI;
- it was to write its report to `WORK/reader-<n>-report.md`, and answer with that path and one
  line for each run.

They hold rules of the run, and nothing of the page, the spec or the plan.

**The repository.** `WORK/team`, made with `git init`, holds `chart/`, a copy of
`examples/system/chart`, and two values files: `system-values.yaml` with `queue: billing.in`,
`resultQueue: billing.out` and `idFrom: field:invoice`, and `system-values-fault.yaml` with those
three lines and `fault: ack-on-receipt`. They are its one commit, `cff6d44`. `<clone>` is a clean
clone of this branch, with `bin/rollproof` built from it. The images `rollproof-example-system:dev`
and `rollproof-example-rabbitmq:dev` were in nerdctl, and `<work>/helm-only` held Helm 4.3.2.

**The checks**, made by the worker after each reader, and not taken from its report:

```
diff -r <clone>/examples/internal/msgprobe WORK/team/rollout-test/internal/msgprobe
git -C WORK/team status --short
jq -r .verdict <first results folder>/result.json
jq -c "[.verdict, (.windows[] | [.name, .result, .failed_by_class])]" <second results folder>/result.json
tail -n 1 <second results folder>/evidence/probe.log
```

### Reader 1

**The agent.** The run's record gives: `Cold reader: follow the message-systems page |
model=sonnet | effort=high | answers: 26 claude-sonnet-5-5`. The clone was at `c6b95b9`.

**What it did.** It reached both verdicts. Beside the files that Step 4 allows, it added
`rollout-test/amqp-workers/rollproof-fault.yaml`, a copy of `rollproof.yaml` that names
`system-values-fault.yaml`, and made its second run with it. The page did not say how to run with
other values. Before its first run, one run was rejected for a chart path, and ran no cluster.

**The five results.**

| Check | Result |
| --- | --- |
| `diff -r` of the core | nothing |
| `git status --short` | `?? bin/` and `?? rollout-test/`; beside the copy, `probe/main.go`, its test, `rollproof.yaml` and the module's two files differ from the example's, and `rollproof-fault.yaml` was added |
| The first verdict | `pass` |
| The second `jq` line | `["fail",["steady","pass",{}],["deploy","fail",{"late":11}],["rollback","not-run",{}]]` |
| The second closing note | `msgprobe: done sent=461 in_time=450 late=11 late_then_handled=0 never_handled=11 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=35 slowest_late_ms=0` |

The first run's closing note had `sent=615 in_time=615 late=0`. The second has `late` in the
deploy's window and `never_handled` above 0, so the probe does not pass by reading its own
messages.

**What the page left it to guess**, from its report:

1. What a `chart:` path is relative to. It first wrote `../../../chart`, and the tool answered
   `deploy.helm.previous.version: required for a chart that is not a path [config-rejected]`,
   which does not say that the path leads nowhere.
2. That an entry under `values:` may be the path of a values file, and that the order counts.
3. How `send` and `watch` change when the id is a field of a JSON body, and what `watch` does
   with a result body that it cannot read.
4. That step 2 is one line: it used `sed`. It called the tool by its path.
5. The engine: it used nerdctl, as the page says for that engine.
6. How to run the copy with a second values file: it made a second configuration file.
7. What the copied `rollproof-bad.yaml` is to the team.
8. That the closing note's `sent` follows from ten messages a second.

**Its evidence** is in `WORK/reader-1/`: the three results folders (the pass, the fail and the
rejected run), and its untracked files of `WORK/team` under `WORK/reader-1/team/`. Then
`WORK/team` was put back to `cff6d44` with `git clean -fdx`, and the image
`rollout-test-probe:dev` was removed.

### The page's mend

By Step 4, a reader that changed another file means a mend of the page, in a commit of its own,
and a new reader on the same brief. The commit is `83f7bc5`. In section 6 it says that a path is
relative to the configuration file's folder, with the tool's answer for a chart path that leads
nowhere. It says that an entry under `values:` may be a values file, and that a later entry wins.
It says how to make a run with other values by changing that entry, and what `rollproof-bad.yaml`
is to the team. It says how `send` and `watch` change for an id in a JSON field. The clone was
then brought to `83f7bc5`.

### Reader 2

**The agent.** The run's record gives: `Cold reader 2: follow the message-systems page |
model=sonnet | effort=high | answers: 23 claude-sonnet-5-5`. The clone was at `83f7bc5`.

**What it did.** It stayed inside Step 4's files and reached both verdicts. For its second run it
changed the values file's path in `rollproof.yaml`, as the page says, so the file ends with
`system-values-fault.yaml`.

**The five results.**

| Check | Result |
| --- | --- |
| `diff -r` of the core | nothing |
| `git status --short` | `?? bin/` and `?? rollout-test/`; beside the copy, only `probe/main.go`, its test, `rollproof.yaml` and the module's two files differ from the example's; `bin/probe` is the output of the page's build line |
| The first verdict | `pass` |
| The second `jq` line | `["fail",["steady","pass",{}],["deploy","fail",{"late":11}],["rollback","not-run",{}]]` |
| The second closing note | `msgprobe: done sent=445 in_time=434 late=11 late_then_handled=0 never_handled=11 send_failed=0 skipped=0 seen_again=0 unknown=0 undecided=0 slowest_in_time_ms=14 slowest_late_ms=0` |

The first run's closing note had `sent=603 in_time=603 late=0`.

**What the page left it to guess**, from its report:

1. Who makes the Secret for `AMQP_URL`, and in which namespace. It kept the inline `guest` login
   of the test broker; a real login would have stopped it.
2. That the tool must be on the `PATH`: it called `<clone>/bin/rollproof` by its path, and used
   nerdctl for `docker`.
3. That the copy block needs the images of the first block, which the page says only after the
   block. They were already in the engine.
4. That the copied `broker/` folder comes along; `setup`'s `./broker` relies on it, and it worked.
5. That step 2 comes before the sixth line, while that line also shows the failure; it ran the
   line once before step 2 to see the failure.
6. How to choose a deadline for its system: it kept the example's 5 s and 8 s.
7. That a values file's path is relative like any other path; the page says so of paths in
   general. The report's `system-values.yaml` confirmed it.
8. The code for an id in a JSON field: the page gives a list and no code, so it wrote its own
   helper and test. `gofmt` moved the import line.
9. Whether to run `go mod tidy`: `go test` passed after `go get` without it.

None of these is a trigger for a mend under Step 4. Guesses 1, 3 and 7 would stop a team, and go
to the whole-branch review to weigh.

**Its evidence** is in `WORK/reader-2/`: the two results folders. `WORK/team` stays as reader 2
left it.

**Date.** 2026-12-09.

## The hosted run

**What was checked.** That the workflow `rollproof-examples.yml` runs on a hosted runner, under
Docker, from the branch's tip, and that each of its six cluster runs gives its expected verdict.

**Command.** The workflow, started by hand for the branch `message-system-examples-2` at the
maintainer's word of 2026-12-09, after the branch was pushed. Three files hold the figures below,
and the table names the file of each:

- `WORK/hosted-log` is the run's log, read with `gh run view --log` and not changed.
- `WORK/hosted-watch.txt` is the output of `gh run watch`, with the job's time and the run's id.
- `WORK/hosted-run.json` is the output of `gh run view 48335448690 --json`, saved by the controller
  after the run. It holds the number, the times, the conclusion and the commit.

**The run.**

| What | Value | File |
| --- | --- | --- |
| Run | number 1, id 48335448690 | `hosted-run.json` (`number`, `databaseId`); the id is also in `hosted-watch.txt` |
| Commit | `7020a30d366f6d5da0b8a354ed3d3807c5ddb0f5`, the branch's tip at the time | `hosted-run.json` (`headSha`); also in `hosted-log` |
| Date | 2026-12-09, from 15:22:23Z to 15:37:34Z | `hosted-run.json` (`createdAt`, `updatedAt`) |
| Conclusion | `success` | `hosted-run.json` (`conclusion`) |
| Job `examples` | 15 min 5 s | `hosted-watch.txt` (`examples in 15m5s`) |
| `go test` | `ok` after 855.077 s | `hosted-log` |
| The step "Six runs passed" | printed `runs that passed: 6` | `hosted-log` |
| The runner | image `ubuntu-24.04`, version `20261129.29.1`, runner version `2.338.2`, Ubuntu 24.04.5 LTS, kernel `7.0.0-1020-azure`, 4 CPUs, 15.61 GiB | `hosted-log` |
| The engine | Docker 28.0.4 (client and server), storage driver `overlay2`, containerd v2.4.2, runc 1.5.3, cgroup version 2, `KIND_EXPERIMENTAL_PROVIDER: docker` | `hosted-log` |
| Kubernetes | v1.37.0 | `hosted-log` |

The run's times were read again on 2026-12-09: `startedAt` is also 15:22:23Z in `hosted-run.json`.
The six runs' own figures below come from `hosted-log`.

The commits since that run change files under `docs/` alone (`git diff --stat 7020a30..HEAD`, 2026-12-09).
The step "The engine", which runs `docker version` and `docker info` (`fb069c4`), ran and printed
the engine's version and its store.

**The six runs.** The log has the six lines of a passed run:

| Run | Time | Closing note | Closing note's `slowest_in_time_ms` and the judged windows' |
| --- | --- | --- | --- |
| `TestExampleAMQPWorkers/helm-3` | 260.99 s | `sent=613 in_time=613 late=0 seen_again=0` | 6 and 6 |
| `TestExampleAMQPWorkers/helm-4` | 123.16 s | `sent=610 in_time=610 late=0 seen_again=0` | 4 and 4 |
| `TestExampleAMQPWorkersBad/helm-4` | 106.39 s | `sent=455 in_time=444 late=11 never_handled=11` | 3 and 3 |
| `TestExampleAMQPLeader/helm-3` | 130.48 s | `sent=619 in_time=619 late=0 seen_again=0` | 423 and 423 |
| `TestExampleAMQPLeader/helm-4` | 128.75 s | `sent=617 in_time=617 late=0 seen_again=1` | 478 and 478 |
| `TestExampleAMQPLeaderBad/helm-4` | 105.29 s | `sent=440 in_time=340 late=100 late_then_handled=100 never_handled=0` | 4922 and 4922 |

The four configurations that pass gave a pass, with `slowest_in_time_ms` below half the deadline.
Each variant gave the tool's `FAIL`, with the deploy's window failed by `late` alone (11 checks in
example 1, 100 in example 2) and the rollback not run. Each closing note has `send_failed=0`,
`skipped=0`, `unknown=0` and `undecided=0`. The `broker:` lines are under "Open point 3", and the
margins under "Open point 2".

**Docker (ruling R31).** The harness ran under Docker 28.0.4 the engine commands that the page's
`docker` lines show: `pull --platform linux/amd64` of RabbitMQ's image, `tag`, and the `build` of
the system's image and of each example's probe. They have the same arguments as the page's lines,
but a temporary folder is their build context, where the page's lines name `bin`. The log does not
print them, because the harness prints an engine command only when it fails. All six runs passed,
so none failed.

The run settles part of Docker. The page's list of what was not verified names the rest, and so
does "What the page names" below: the page's commands typed as written under Docker, the copy
block's `docker build` of a team's own image, and any other Docker: another version, another image
store such as the containerd store, or a machine other than the hosted runner, such as Docker
Desktop.

**Date.** 2026-12-09.

## The final acceptance

**What was checked.** Whether the record shows each of the four criteria of the spec's section 1
and each of the four items of its section 9, which claims of `docs/message-systems.md` have no run
or source behind them, and whether the list "Not verified" is complete.

**The brief.** `PLAN/07-the-page-and-delivery.md`, Task 14, Step 5 (lines 317 to 328). The agent
had that brief word for word.

**Its setting.** The controller put three lines beside the brief and outside it (ruling R46), as it
did for the cold readers. They are not part of the brief:

- the agent works in the repository's worktree, which the brief's relative paths and
  `git diff main...HEAD` need;
- it starts no other agent and changes no file but its verdict file;
- it writes its verdict to a file outside the commit, and answers with the file's place, its
  verdict and one line for each finding. The lines say nothing of the spec, the plan or the record.

**The agent.** One agent, the only one on a Fable model in the plan, resumed for its second
reading. The run's record gives it as: "Final acceptance of the examples plan | model=fable |
effort=high | answers: 94 claude-fable-5-2". It ran nothing that starts a cluster. Its
`git diff main...HEAD` also held pull request 1, because local `main` is behind `origin/main`
(ruling R45).

### First reading: send back (2026-12-09, at `ef4c480`)

All eight items were shown. The agent sent the work back for text alone, with no change of code and
no cluster run. Its findings, with its own numbers:

- **1. The list "Not verified" lacked five names.** (a) Five in a row for the code as it stands:
  the twenty runs named no commit, and `917ae4a` and `0380bb5` came after them. (b) The run line as
  the page writes it: every run set `KIND_EXPERIMENTAL_PROVIDER`. (c) A copy of example 2. (d) The
  table "Find your case". (e) The page as it stands, before a cold reader.
- **2. Claims of the page without a source in the record.** (a) Section 1's "16 CPUs, rootless
  nerdctl 2.4.2, Go 1.27.4". (b) Section 6's choice of engine, and its paragraph on two engines.
  (c) Three statements of step 4 marked "read", with no source named.
- **3. The margin's reading is the maintainer's to rule.** The harness asserts the margin over the
  judged windows, where spec section 9 names the closing note. The agent found the reading sound,
  and asked for one sentence that the maintainer has not ruled, and the same question in pull
  request 2's body.
- **4. Criterion 4 had no line in the record.** It asked for `git diff --name-only
  origin/main...HEAD`, with no path of the tool.
- **5. Two statements marked "run" whose run the record did not quote:** the line `msgprobe: start`,
  and the report's last line that names the results folder. (No mend needed before acceptance.)
- **6. The record showed the floor once, at Task 3.** At `ef4c480` it gave `Result: PASS`.
  (No mend needed.)
- **7. "The branch's tip" in the hosted run's table** was true only when the run began. (No mend
  needed.)
- **8. For the maintainer, already in the record:** the controller's first 87 answers came from a
  Fable model, where spec section 10 has one agent on a Fable model. The 5.3 s stall of example 2's
  run in bash, and `seen_again=1` in the hosted run, have no cause found.

Its verdict on the list: not complete, for the five names of finding 1.

### The mend

One commit, `d641636`, changed `docs/message-systems.md` by two lines and this record. It put the
five names into "Not verified" (under "What the acceptance named"), added "What the page's
statements rest on" (findings 2a, 2b, 2c and 5), the maintainer's word on the margin (finding 3),
"The tool did not change" (finding 4), the floor at `ef4c480` (finding 6) and "the branch's tip at
the time" (finding 7). The page now marks section 1's machine "run" and the two engine sentences
"read".

### Second reading: accept (2026-12-09, at `d641636`)

The same agent read the commit's diff and checked each statement of the mend against its source.
Findings 1 to 7 are mended. For finding 3 it read the question and the answer in the session's
transcript. The question held the sentence that the record quotes. The answer was "Push and run
(Recommended)", and the option "Revert R42 first, then push" was offered and not taken. So the
maintainer chose the hosted run with the other reading before them.

Its open items at that reading were two: the floor at `d641636`, because its file had no `Result:`
line when the agent looked, and the question in pull request 2's body, because the body did not
exist. Both are under "Not verified" below. It gave two new findings, which do not need a mend
before acceptance. Their numbers restart in its second reading:

- **8 (second reading). The record's new parts cite "finding 2a", "2b", "2c" and "5".** Those
  findings were not in the repository. They are written above with the agent's numbers, so that each
  citation has its place.
- **9. A line range.** The record named lines 1562 to 1564 of the tool's design for the sentence
  on finding the engine. The sentence runs from line 1560 to line 1564. This was checked and mended
  in this record, under "What the page's statements rest on".

Its verdict on the list "Not verified": complete, as far as it could find, once the floor and the
question are added.

## Needs of the tool

- **A deadline above 8 s needs a tool whose time for a probe to stop can be set.** The tool gives
  a custom probe 10 s to stop, and the core refuses a deadline above 8 s (spec, 11).
- **The tool should keep the log of a custom probe that exits within a second of its start.**
  That log holds the probe's own line on why it failed. In example 1's first run (2026-12-09) the
  probe exited with code 1 before its first observation. The tool reported `probe-exited` and
  `internal-error` ("the probe's log could not be followed without a gap"), and
  `WORK/workers-run1/evidence/probe.log` was 0 bytes. This was seen once.

### The tool did not change

**What was checked.** Spec criterion 4 and the plan's first constraint: that no file of the tool
changed.

**Command**, from the repository's root, after `git fetch origin`:
`git diff --name-only origin/main...HEAD`.

**What it showed.** It printed 66 paths. None is under `cmd/`, `internal/`, `fixtures/`, `hack/` or
`proofs/`, and none is `action.yml`, `action.sh`, the root `Dockerfile`, the root `go.mod`, the root
`go.sum` or `floor.json`. The paths are under `examples/`, `e2e/`, `docs/` and `.github/`, and
`README.md`. The two `go.` files that it names are `examples/go.mod` and `examples/go.sum`.
Date: 2026-12-09.

## Not verified

Each item names what was not verified and why. Where a later run closed an item that an earlier
task listed, the item says what closed it. Dates are 2026-12-09.

### What the page names

- **A broker as a managed service.** Every run used RabbitMQ 4.4.1 in a pod of the test cluster.
- **arm64.** Every run was on linux/amd64, and the first block pulls RabbitMQ's image for
  `linux/amd64` alone.
- **Docker, beyond the hosted run.** Every run on the workstation used nerdctl 2.4.2. One hosted
  run, on 2026-12-09, ran the harness's pull, tag and three builds under Docker 28.0.4 ("The
  hosted run"). Not verified: the page's commands typed as written under Docker; the copy block's
  `docker build` of a team's own probe image; and any other Docker: another version, another image
  store such as the containerd store, or a machine other than the hosted runner, such as Docker
  Desktop.
- **Podman.** No run used it.
- **The three planned examples**, MQTT, Kafka and gRPC. None is built.

### The hosted run

- **One run.** The hosted numbers are one reading each: two runs of example 2 that passed for `S`,
  and six readings of the broker. Another run, another day or another runner image may differ.
- **Only the log and two small files were read.** They are `WORK/hosted-log`,
  `WORK/hosted-watch.txt` and `WORK/hosted-run.json`. A run that passes uploads no results folder
  (the workflow uploads them on failure alone). So no `result.json`, `windows.json`, `probe.log` or
  pod log of the hosted run was read; each fact above is a line of one of the three files.
- **The cause of `seen_again=1`** in `TestExampleAMQPLeader/helm-4` was not looked into ("The
  sample system").
- **The workflow's failure paths on GitHub.** The step "Six runs passed" and the step that looks
  for the folders did not fail in the run. Their planted faults ran under `bun test` in Task 1, not
  on GitHub.

### What the acceptance named

- **Five in a row, for the code as it stands.** The twenty runs ran on `702a64a`. After them,
  `917ae4a` changed how the harness reads the margin, and `0380bb5` changed `brokerError` in both
  probes: the login becomes `***`, where it was removed. Since then each configuration ran once on
  the workstation under Helm 4 (`WORK/r7-six`) and once on the hosted runner. No new twenty was run:
  the changed line is on an error path that no run that passes takes.
- **The run line as the page writes it.** Every `rollproof run` had `KIND_EXPERIMENTAL_PROVIDER`
  set: by `env` on the workstation, and by the job on the hosted runner. So no run let the tool
  choose its engine. `CGO_ENABLED=0` also stood before each run, and the page does not ask a reader
  for it.
- **A copy of example 2.** No one copied `amqp-leader` with its `probe-service`. The page gives the
  commands of a copy for example 1 alone, as spec section 8 allows.
- **The table "Find your case".** No reader went from the table to a folder. The cold reader's
  brief named example 1.
- **The page as it stands, before a cold reader.** Reader 2 read the page at `83f7bc5`. `d68ec20`,
  `6d34095` and `ef4c480` changed step 4 of section 6 and section 7 since. No reader read them.

### After the acceptance

- **Closed: the floor at `d641636`.** The acceptance saw `WORK/floor-after-acceptance-mend.txt`
  with no `Result:` line while the check still ran. The controller's run gave `Result: PASS`, exit
  0, in that file (2026-12-09).
- **Pull request 2 was opened as #34 and merged on 2026-12-09 as `7701e75`.** The merge carries
  the commits up to `bf101e4`. Its body is `WORK/pr2-body`, and it asks the maintainer two
  questions. The first is whether the text of spec section 9 changes to match the margin's
  reading. The second is whether the count of Fable agents stands: the controller's first 87
  answers came from Fable, beside the one acceptance agent (spec section 10). This record had
  no answer to either when #34 merged.
- **The maintainer answered both on 2026-12-09, after #34 and #40 were merged.** The text of spec
  section 9 changes to match the margin over the judged windows, and the spec's text now says so.
  The count of Fable agents stands at one, the final acceptance. Spec section 10 counts the agents
  that the plan starts, and the session's controller is not one of them. Its model was the
  session's, and the record names its first 87 answers as Fable's.

### What the review wrote from memory (spec, 14)

- **How a Service treats a pod that is stopping.** Open point 1 showed it with one run: the
  Service reached the probe's pod for 7 s after the stop was asked. It is not verified under
  another load or with another probe.
- **How the AMQP client treats a `ctx` during a write that blocks.** This work showed nothing of
  it. No run had a broker that stopped reading, and the rule "one send at a time" does not depend
  on it.
- **Docker Hub's limits on pulls.** This work showed nothing of them. The workstation pulled
  RabbitMQ's image once and then took it from the engine's store. The hosted run pulled it once,
  without a login, and was not limited; that is all it showed.

### The broker's measurement

- **No run logged `broker: not measured`.** Every one of the 38 runs under the harness measured
  the broker: three of Task 8, three of Task 10, the twenty, the six of the changed harness and
  the six of the hosted run. So the harness's path for a failed measurement never ran.
- **Why the broker became ready in 12 s to 23 s in the twenty runs**, against 2 s to 3 s in the
  six runs before them. The hosted runner's six runs gave 3 s to 4 s. The cause was not looked
  into.

### Checks that died or were skipped

- **A `floor` check of pull request #33 was skipped.** It was the `push` run of the branch's
  commit, whose job `floor.yml` runs only on the default branch (`gh run view`: event `push`,
  conclusion `skipped`). The `pull_request` run of the same commit passed in 9 min 24 s
  (`WORK/pr1-checks.txt`).
- **Example 1's first run, by hand, was `not-verified`, with exit code 2.** Its reasons were
  `probe-exited` and `internal-error`. The run after the durable queues of `ed2cd28` superseded it;
  "The first run, and durable queues" under "Open point 3" has the details.
- **One attempt of the first cold reader, before its first run, was `config-rejected`.** Its chart
  path led nowhere, and the attempt started no cluster ("The cold reader").
- **No other check of the plan died.** The cluster runs of Tasks 2, 7, 8 and 10, the twenty, the
  six runs of the page's commands, the cold readers' checks and each floor check gave a result.
- **The floor compiles the tests under the tag `examples` and does not run them.** They ran by
  hand: the six runs of Tasks 8 and 10, and the twenty.
- **The page's commands under Helm 3.** Step 3 ran them with Helm 4.3.2 alone on the `PATH`.
- **The copy with a login from a Secret.** Both cold readers kept the inline `guest` login, so the
  page's advice on a Secret for `AMQP_URL` was not run. The page's step 4 says who makes the Secret
  and in which namespace, read from the contract's section 9 and the tool's source. Since
  `6d34095` it has a `setup` command read the login through `[sh, -c, '… "$NAME"']`. No run made
  a Secret that way, read it with `valueFrom`, or looked in `evidence/commands/setup` to see that
  the line holds `$NAME` and no login.
- **Fish's own configuration.** `fish -c` read the user's `config.fish`; what it does was not
  read, beyond `go`, `nerdctl` and `helm` being found and each line doing the same.

### The runs and their margin

- **The margin is read over the judged windows, which departed from the letter of spec section 9
  as it then stood.** The harness reads it from `evidence/probe.log` and `evidence/windows.json`
  ("How `S` is read", under "Open point 2"). The page's run of example 2 in bash has
  `slowest_in_time_ms=4970` in its note, from a stall before its steady window, and 768 in its
  judged windows. The harness as it was before would have failed that run, though its windows
  passed. The maintainer gave the word for the hosted run on 2026-12-09 to a question that named
  this reading. The question read: "The margin check reads over the judged windows (ruling R42),
  not the whole run as spec §9 literally says". The answer was "Push and run". Whether the spec's
  text changes to match was left to the maintainer, and pull request 2's body (#34) asked it. On
  2026-12-09, after #34 and #40 were merged, the maintainer ruled that it does. The spec's section
  9 now states the margin over the judged windows, as `docs/testing.md` does.
- **Why the calls of that run stalled for 5.3 s** after the first call was refused. The cause was
  not looked into. The refused first call is in six of example 2's ten runs among the twenty, and
  passed at the next call. The whole-branch review proposed a test of the cause: example 2's probe
  could listen before `msgprobe.Main`, and hand the listener to `watch`. This branch does not make
  it.
- **The harness's own failure paths.** No run had an engine, a Helm binary, a build or an image
  that failed in `prepareExamples`. None left a results folder without `result.json`, a closing
  note or `evidence/windows.json`, ran past its limit of 15 minutes, or had an exit code that does
  not fit its verdict. Unit tests cover only the reading of a results folder, the judged margin's
  paths that fail closed among it.
- **The runs under Helm 3** were each seen twice: the configurations that pass, in Tasks 8 and 10
  and in the six runs of the changed harness. The twenty runs were under Helm 4.3.2 alone, as the
  spec asks.
- **The page's times come from a warm machine.** The engine held every image it pulls, and Go's
  build cache was warm. A first run on another machine was not timed.
- **Why `TestExampleAMQPWorkers/helm-4` took 203.49 s in Task 8, and
  `TestExampleAMQPLeader/helm-4` 152.66 s in Task 10.** The twenty runs under Helm 4.3.2 took
  161.66 s to 190.62 s, so the cause was not pursued.

### The core

- **Rules seen only through a stand-in.** The id `…02` of the test of a skipped send is checked
  only through the stand-in's `Send`. The counts of the closing note in `TestMainStopsOnSIGTERM`
  are not asserted.
- **An early SIGTERM against the handler of `TestMainStopsOnSIGTERM`** (`0380bb5`). The test takes
  SIGTERM on a channel of its own, so that a signal sent before `Main` asks for it cannot end the
  test's process. No test forced a signal before `Main`'s own handler to see that it does not.
  That rests on the comment and on the language's rule (reasoned).
- **Races of the stop.** A stop in the microseconds after the loop's check that does not block,
  and `stop` and `watchDone` ready at the same time, which gives code 0 or 1. No test makes either.
- **When the deadline starts.** No test pins that the deadline's instant is read after the id is
  opened.
- **The core in a real pod.** Closed by the cluster runs of Tasks 8 and 10, and by the twenty.

### The sample system

- **Closed by Task 7's run that passes:** the durable declare, `Qos`, `Consume`, `Cancel`,
  `putBack`, the exit with 0 after SIGTERM, and `/readyz`. Four pods logged `system: stopped`
  after Kubernetes stopped their container.
- **`NotifyClose`.** The broker never went away in a run.
- **Whether `putBack` had a message to put back.** The log does not say.
- **Three paths that no test runs:** the log of `settle` after a failed `Ack` or `Nack`,
  `takeAndDrop` with a channel that closes early, and the `Close` error after a clean stop.
- **A trace in flight at SIGTERM, shown and then put back.** Every run that passed on the
  workstation had `seen_again=0`, so no run there showed the case. The hosted run of
  `TestExampleAMQPLeader/helm-4` passed with `seen_again=1`. Its cause was not looked into: the
  log holds the closing note and no pod's log, and no results folder was kept.

### The charts

- **Closed by the runs:** both charts installed under Helm 4.3.2 and under Helm 3.22.1, the broker
  under the official image, and `guest` from other pods. The chart `probe-service` installed under
  Helm 3.22.1 in Task 10's run.

### Example 1

- **The probe's own failure line in a cluster.** In example 1's first run the probe exited within
  a second, and the tool could not follow its log: `probe.log` was 0 bytes, with the reason
  `internal-error`. The line `probe: ...` that the probe writes before `Main` was not seen. A unit
  test sees only the error of `connect` that the line carries.
- **The probe's declares, channel and consumer after a successful dial.** No unit test runs them;
  only the cluster runs do.

### Example 2

- **The Role, the ServiceAccount and the RoleBinding were not read from the cluster.** The runs
  show them only through the election: the pods ran as the service account `orders`, read, made
  and renewed the lease, and logged no `forbidden`.
- **The Lease's `holderIdentity` was not read.** Which pod held the lease is read from each pod's
  own line `Successfully acquired lease`.
- **One leader at a time is inferred** from each pod's own lines `Successfully acquired lease`
  and `system: stopped`, in their order.
- **The times of the lease's hand-over** come from the pods' log lines, one reading each. That the
  leader had given up the lease when it wrote `system: stopped` rests on Task 9's code.
- **The service account `orders`** is shown only in the previous release's render,
  `evidence/pods/deploy-before.json`.
- **The order of a lost lease.** client-go gives up the lease before the leader's work ends, so a
  waiting pod can start while that work still runs. No run lost a lease.
- **A request that is not the system's call.** No run sent one, so the answer of the class 4xx
  was seen only in unit tests. That such a request writes no line of output is checked by no test.
- **The paths of the probe's `watch` after it listens:** a `Serve` that fails before the stop, and
  a shutdown past its limit of 1 s. No test and no run went through them.
- **That the probe's server writes no log** is shown by the runs' `probe.log`, and by no unit
  test.
- **Example 2's probe's channel and declare after a successful dial.** No unit test runs them;
  only example 2's runs do.

## The agents

Each agent that worked on the plan, from the run's record. The record gives each agent's model
and effort, and the model that wrote its answers. The worker of Task 13 is one agent, resumed for
the record's last parts after each cold reader. The worker of Task 14 is one agent, resumed for its
later parts. The acceptance is the only agent on a Fable model in the plan.

The controller is not in the run's record, which lists the agents it started. It is the session's
main agent, and it started every agent in the table below. Its answers came from
`claude-fable-5-2` for its first 87, on 2026-12-09 from 07:13 to 07:36 UTC, and from
`claude-opus-5-5` for every answer since 07:38 UTC. The controller counted these from the
session's transcript. Its effort is not recorded.

| Task | The agent's work, as the record names it | Model | Effort | Model of its answers |
| --- | --- | --- | --- | --- |
| 1 | Implement Task 1: the workflow | sonnet | high | `claude-sonnet-5-5` |
| 1 | Review Task 1 (spec + quality) | opus | high | `claude-opus-5-5` |
| 2 | Implement Task 2: probe's Service | sonnet | high | `claude-sonnet-5-5` |
| 2 | Review Task 2 (spec + quality) | opus | high | `claude-opus-5-5` |
| 2 | Re-review Task 2 fix round 1 | opus | high | `claude-opus-5-5` |
| 3 | Implement Task 3: settings and ledger | opus | high | `claude-opus-5-5` |
| 3 | Review Task 3 (spec + quality) | opus | high | `claude-opus-5-5` |
| 4 | Implement Task 4: loop and Main | opus | high | `claude-opus-5-5` |
| 4 | Review Task 4: loop and Main | opus | high | `claude-opus-5-5` |
| 4 | Re-review Task 4 fix round 1 | opus | high | `claude-opus-5-5` |
| 5 | Implement Task 5: sample system | opus | high | `claude-opus-5-5` |
| 5 | Review Task 5: sample system | opus | high | `claude-opus-5-5` |
| 6 | Implement Task 6: two charts | opus | high | `claude-opus-5-5` |
| 6 | Review Task 6: two charts | opus | high | `claude-opus-5-5` |
| 6 | Re-review Task 6 fix round 1 | opus | high | `claude-opus-5-5` |
| 7 | Implement Task 7: example 1 | opus | high | `claude-opus-5-5` |
| 7 | Review Task 7: example 1 | opus | high | `claude-opus-5-5` |
| 8 | Implement Task 8: cluster runs harness | opus | high | `claude-opus-5-5` |
| 8 | Review Task 8: cluster runs harness | opus | high | `claude-opus-5-5` |
| 8 | Re-review Task 8 fix round 1 | opus | high | `claude-opus-5-5` |
| 9 | Implement Task 9: the election | opus | high | `claude-opus-5-5` |
| 9 | Review Task 9: the election | opus | high | `claude-opus-5-5` |
| 9 | Re-review Task 9 fix round 1 | opus | high | `claude-opus-5-5` |
| 10 | Implement Task 10: example 2 | opus | high | `claude-opus-5-5` |
| 10 | Review Task 10: example 2 | opus | high | `claude-opus-5-5` |
| 10 | Re-review Task 10 fix round 1 | opus | high | `claude-opus-5-5` |
| 11 | Implement Task 11: the page | sonnet | high | `claude-sonnet-5-5` |
| 11 | Review Task 11: the page | opus | high | `claude-opus-5-5` |
| 11 | Re-review Task 11 fix round 1 | opus | high | `claude-opus-5-5` |
| 11 | Re-review Task 11 fix round 2 | opus | high | `claude-opus-5-5` |
| 12 | Implement Task 12: the pointers | sonnet | high | `claude-sonnet-5-5` |
| 12 | Review Task 12: the pointers | opus | high | `claude-opus-5-5` |
| 13 | Implement Task 13 Part A: the runs | opus | high | `claude-opus-5-5` |
| 13 | Cold reader: follow the message-systems page | sonnet | high | `claude-sonnet-5-5` |
| 13 | Cold reader 2: follow the message-systems page | sonnet | high | `claude-sonnet-5-5` |
| 13 | Review Task 13: the verification | opus | high | `claude-opus-5-5` |
| 13 | Re-review Task 13 fix round 1 | opus | high | `claude-opus-5-5` |
| Whole branch | R7: whole-branch review | opus | xhigh | `claude-opus-5-5` |
| Whole branch | R7 fix: whole-branch review fixes | opus | high | `claude-opus-5-5` |
| Whole branch | Re-review the whole-branch fixes | opus | high | `claude-opus-5-5` |
| 14 | Task 14 Part 1: record the hosted run | sonnet | high | `claude-sonnet-5-5` |
| 14 | Final acceptance of the examples plan | fable | high | `claude-fable-5-2` |
| 14 | Review Task 14: hosted run and acceptance | opus | high | `claude-opus-5-5` |

Since the last table, the controller did Task 14's Step 1 itself (ruling R44): it fetched the
default branch, saw that it was not an ancestor of the branch, and merged it as `7020a30`, a
one-file merge of the spec's status line, with the floor at `Result: PASS`. It then pushed the
branch and started the hosted run, both at the maintainer's word of 2026-12-09. The number of its
answers since the last table was not counted.

The controller's own first 87 answers came from a Fable model, as the paragraph above says. So
the Fable model wrote answers in the plan twice: the controller's first 87, and the acceptance. Spec
section 10 has one agent on a Fable model. The controller is not an agent that it started. The
maintainer ruled on 2026-12-09, after #34 and #40 were merged, that the count stands at one: spec
section 10 counts the agents that the plan starts, and the controller is not one of them.

The fix round's re-reviewer and the controller's finish come after the commit that writes this
table. The controller's final report names them, not this table.
