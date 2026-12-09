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

To come in Task 13.

## Open point 3

To come in Task 7.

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

To come in Task 8.

## The page's commands

To come in Task 13.

## The cold reader

To come in Task 13.

## The hosted run

To come in Task 14.

## Needs of the tool

- **A deadline above 8 s needs a tool whose time for a probe to stop can be set.** The tool gives
  a custom probe 10 s to stop, and the core refuses a deadline above 8 s (spec, 11).

## Not verified

- The Service's reach was shown by one run, with a busybox probe and a caller that connects every
  0.2 s. It is not verified under another load or with another probe (2026-12-09).
- The chart `probe-service` under Helm 3 in a cluster: Task 2 rendered it with `helm template`
  under both majors and installed it under Helm 4 alone. Task 10's cluster runs under Helm 3
  install it (2026-12-09).

Task 13 completes this list.

## The agents

To come in Task 14.
