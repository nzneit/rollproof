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

**The values as they now stand**, in each of the four configurations:

| Value | Setting |
| --- | --- |
| The deadline, `PROBE_DEADLINE` | 5 s |
| `limits.silence` | 8 s, set in the configuration |
| `limits.steady` | 10 s, the tool's default |
| `limits.settle` | 15 s, the tool's default |

**Date.** 2026-12-09.

The hosted runner's number comes in Task 14.

## Open point 3

Task 7 checked RabbitMQ's image and whether the fixed login works from another pod. The broker's
time to start and its memory on a hosted runner come in Tasks 8 and 14.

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
margin. In every run that passed, `slowest_in_time_ms` was below half the deadline of 5 s, which
is 2,500: the largest was 933, in example 2.

**The broker.** Every run measured the broker, and none logged `broker: not measured`. Its pod
became ready 12 s to 23 s after it was created, and its memory was 117760000 to 164651008 bytes.
In the six runs before these the pod became ready in 2 s or 3 s. Why it took longer here was not
looked into.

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

**Example 2's run in bash.** Its verdict was `pass`, with three windows that pass, but its closing
note was `sent=663 in_time=660 late=3 late_then_handled=3 never_handled=0 ... slowest_in_time_ms=4970
slowest_late_ms=5269`. Its first call to the probe's Service, at the probe's start, was refused,
and the leader put the message back (`system: put back message ...-00000001: ... connect:
connection refused`). No message was handled again until 5.3 s later. The three late lines, and
the in-time messages of 4970 ms, are stamped before the steady window began, so they judge
nothing. The same refused first call is in the logs of six of the ten runs of example 2 among the
twenty, where the next call 0.1 s later passed. Why the calls stalled for 5 s in this run was not
looked into. The report said so in its lines on the install: `201 checks, 3 failed (late 3), the
last 19.8 s before the steady window`. The harness reads `slowest_in_time_ms` from the closing note of the whole run, so it
would have failed this run on its margin, though every window passed.

**Date.** 2026-12-09.

## The cold reader

To come in Task 13.

## The hosted run

To come in Task 14.

## Needs of the tool

- **A deadline above 8 s needs a tool whose time for a probe to stop can be set.** The tool gives
  a custom probe 10 s to stop, and the core refuses a deadline above 8 s (spec, 11).
- **The tool should keep the log of a custom probe that exits within a second of its start.**
  That log holds the probe's own line on why it failed. In example 1's first run (2026-12-09) the
  probe exited with code 1 before its first observation. The tool reported `probe-exited` and
  `internal-error` ("the probe's log could not be followed without a gap"), and
  `WORK/workers-run1/evidence/probe.log` was 0 bytes. This was seen once.

## Not verified

- The Service's reach was shown by one run, with a busybox probe and a caller that connects every
  0.2 s. It is not verified under another load or with another probe (2026-12-09).
- The chart `probe-service` under Helm 3 in a cluster: Task 2 rendered it with `helm template`
  under both majors and installed it under Helm 4 alone. Task 10's cluster runs under Helm 3
  install it (2026-12-09).
- The probe's own failure line in a cluster. In example 1's first run the probe exited within a
  second, and the tool could not follow its log: `probe.log` was 0 bytes, with the reason
  `internal-error`. The line `probe: ...` that the probe writes before `Main` was not seen. A unit
  test sees only the error of `connect` that the line carries (2026-12-09).
- The probe's declares, channel and consumer after a successful dial: no unit test runs them, and
  only the cluster runs of example 1 do (2026-12-09).
- Example 1 under Helm 3: Task 7 ran it under Helm 4 alone. Task 8's runs cover Helm 3
  (2026-12-09).
- RabbitMQ's time to start and its memory: Task 7 did not measure them (2026-12-09).
- Example 1's verdicts were each seen once, on the workstation (2026-12-09).
- The broker's start and memory on a hosted runner: Task 8 measured them on the workstation alone.
  The harness's line `broker: not measured: ...` was not seen, because every run measured
  (2026-12-09).
- The harness's own failure paths: no run had an engine, a Helm binary, a build or an image that
  failed in `prepareExamples`, nor a results folder without `result.json` or a closing note, nor
  a run past its 15-minute limit, nor an exit code that does not fit its verdict. Unit tests cover
  only the reading of a results folder (2026-12-09).
- Example 1's three cluster runs under the harness were each seen once (2026-12-09).
- Why `TestExampleAMQPWorkers/helm-4` took 203.49 s, against 121.98 s for the Helm 3 run before
  it, which also held the preparation. The cause was not looked into (2026-12-09).
- Example 2's verdicts were each seen once by hand and once under the harness, on the
  workstation (2026-12-09).
- The sample system's Role, ServiceAccount and RoleBinding were not read from the cluster. The
  runs show them only through the election: the pods ran as the service account `orders`, read,
  made and renewed the lease, and logged no `forbidden` (2026-12-09).
- Which pod held the lease is read from each pod's own log, by the line `Successfully acquired
  lease`. The Lease object's `holderIdentity` was not read, so that it is the pod's name from
  `POD_NAME` is not seen directly (2026-12-09).
- The times of the lease's hand-over come from the pods' log lines, one reading each, and are not
  measured by the tool (2026-12-09).
- That one pod at a time led is inferred from each pod's own lines `Successfully acquired lease`
  and `system: stopped`, in their order. The Lease object was not read (2026-12-09).
- Every hand-over time is measured from a line `system: stopped`. That the leader had given up
  the lease when it wrote that line rests on Task 9's code, not on the runs' evidence
  (2026-12-09).
- The service account `orders` is shown only in the previous release's render,
  `evidence/pods/deploy-before.json`. The candidate's pods were not read for it (2026-12-09).
- Example 2's probe under a request that is not the system's call: no run sent one, so its
  answer of the class 4xx was seen only in unit tests. That such a request writes no line of
  output is checked by no test (2026-12-09).
- The paths of the probe's `watch` after it listens: a `Serve` that fails before the stop, and a
  shutdown that passes its limit of 1 s. No test and no run went through them (2026-12-09).
- That the probe's server writes no log is shown by the three cluster runs, whose `probe.log`
  holds no line of it, and by no unit test (2026-12-09).
- Example 2's probe's channel and declare after a successful dial: no unit test runs them, and
  only example 2's runs do (2026-12-09).
- Why `TestExampleAMQPLeader/helm-4` took 152.66 s, against 123.69 s for the Helm 3 run before
  it. The cause was not looked into (2026-12-09).

Task 13 completes this list.

## The agents

To come in Task 14.
