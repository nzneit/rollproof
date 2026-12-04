# How rollproof works

This page is for a team that deploys to Kubernetes. It describes what rollproof does, what a pass
shows, and what a pass does not show. It is not a guide to installation or configuration. Section 8
says where to read about them.

## 1. What the tool does

rollproof tests whether deploying a new version of a Kubernetes workload, and rolling it back,
causes downtime. It runs in a CI job or on a laptop. It creates a throwaway kind cluster, which
this page calls the test cluster. It installs the previous release there, and it starts a probe
that sends requests to the workload. It deploys the candidate, and then it rolls back. The run
fails if the probe sees a failure or a transition stalls. A transition is a deploy, a rollback or
a restart. The install is not a transition: the probe starts only when the install is ready.

A pass shows something exact. The test cluster has a real Kubernetes control plane and real
kubelets. In it, the workloads that the probe reaches kept the probe free of failures while their
pods were replaced. Their manifests, probes and shutdown behaviour did that, in each transition
that the report names. A pass is necessary, and it is not sufficient. Section 6 lists its limits.

Here "the probe" is rollproof's own client, and "probes" are the workload's.

## 2. One run, step by step

One run is one cluster, one workload under test and one Kubernetes version. A watched workload is
one Deployment, StatefulSet or DaemonSet of the workload under test. The transitions follow from
what the configuration names. With a previous release and a candidate, the run has a deploy and
then a rollback. With a candidate alone, the run has a restart only.

Testing several versions is your job matrix (design, section 4).

1. **Set up.** rollproof creates a kind cluster and waits until every node is ready. It creates
   the probe's namespace and the workload's. It puts the images of the configuration into a
   registry container and into the nodes. It fetches the charts and runs the `setup` commands.

   1. **Set up.** The tool creates a kind cluster with several nodes and waits until every node is
      ready. It starts a registry container, puts your images into it and pulls them into the nodes.
      It fetches the charts that the configuration names and runs your `setup` commands.
2. **Install.** rollproof installs the previous release and waits until it is ready.
3. **Probe.** rollproof starts the probe. The install settles under the probe, and then the steady
   window runs before anything changes.

   3. **Start the probe.** The tool starts the probe and lets the install settle under it.
4. **Deploy.** rollproof deploys the candidate. It waits for the transition to finish, under
   `limits.timeout`. It keeps the probe running for `limits.settle` after the transition.

   4. **Deploy the candidate.** The tool waits for the transition to finish, under a timeout.
5. **Roll back.** rollproof rolls back to the previous release, with the same wait and the same
   settle time. This runs only when the deploy passes.
6. **Verdict.** rollproof stops the probe, decides the verdict and writes the report.

The `setup` commands are your own. They run before the install, to add to the cluster what a probe
or the workload needs (`docs/probe-contract.md`, section 9).

The windows of one run:

```
set up     cluster, namespaces, registry, images, charts, setup commands
install    previous release, wait until ready
probe on   : install window | steady | deploy and settle | roll back and settle |
              failures      | failures judged from here on                      |
              counted, not judged
verdict    report, evidence, exit code
```

The windows divide the time from the probe's first observation to the end of the last window. The
install window runs until the install has settled under the probe. This takes `limits.settle` at
the least, 15 s by default. The steady window begins there and lasts `limits.steady`, 10 s by
default. A transition's window runs from the moment rollproof starts the transition. It ends
`limits.settle` after the transition has finished, or at `limits.timeout` when the transition
stalls. `limits.timeout` is 5 minutes by default. The settle time is part of the window, because
failures can begin after a rollout reports that it is complete.

With the defaults, which the first run of `docs/first-run.md` uses (design, section 8, "Defaults,
and the reason for each"):

- Every settle time is `limits.settle`, 15 s.
- The probe sends 200 requests a second, each with a timeout of `probe.http.timeout`, 2 s.
- A transition has `limits.timeout`, 5 minutes, in which to finish.
- No silence of the probe may last longer than `limits.silence`, 5 s.

## 3. What each part takes care of

rollproof does not drain the old pods. Kubernetes replaces the pods, and the workload drains its
own process. In a restart, rollproof changes the pod template annotation that `kubectl rollout
restart` changes. In a deploy and a rollback, Helm or your commands make the change. rollproof
watches the pods while the built-in probe sends requests to the workload. It also measures how
long the old pods take to stop. That replacement is the example in each part below.

### Kubernetes

Kubernetes replaces the pods. The controller of the workload starts the new pods and deletes the
old pods. When an old pod starts to stop, the nodes stop sending new connections to it. In the test
cluster, this takes about a second. A reading of the cluster's settings gives that figure. No run
has timed it. When the controller deletes an old pod, its process receives SIGTERM. A process that
ignores SIGTERM is gone only after the grace period of the pod.

### The workload

The workload does the drain. A pod that exits on SIGTERM fails the run. A pod that reports ready
only when it can serve, serves on after SIGTERM and then drains. The run passes when both releases
do so. Your manifest sets the grace period and the readiness probe. rollproof changes neither.

### Helm or your own commands

With Helm, rollproof runs `helm upgrade --install` for the install, `helm upgrade` for the deploy
and `helm rollback` for the rollback. It gives each command `--timeout` with the value of
`limits.timeout`, and the flags that name the test cluster. It gives the deploy `--reset-values`.
Helm then renders the candidate from its own chart and its own `values` alone. rollproof gives Helm
no `--wait` and no flag that rolls a failed upgrade back. Helm therefore returns before the rollout
is complete. With the commands driver, you name your own commands: `install`, `deploy` and
`rollback`. rollproof starts each command on the runner, directly and with no shell. With
`install` only, the run is a restart.

### kind and the container engine

kind is part of the rollproof binary, as a Go library. It creates the nodes of the test cluster:
one control-plane node and `cluster.workers` worker nodes, three by default. The container engine
runs the nodes as containers on one machine. The old pods and the new pods both run on these
nodes, and the Service reaches each of them there.

rollproof sets one kernel value in each node: how long the kernel keeps an attempt to connect that
had no answer. Linux keeps it for 120 s, and rollproof sets it to 5 s. Without it, a few attempts
of the built-in probe's start stay in the node. A later request from the same source port then
times out, up to 120 s later. That would keep a run from passing, though the release did nothing
wrong. With 5 s, the attempts are gone inside the install window, at the default `limits.settle`.
The test cluster therefore differs from a node with the kernel's default. rollproof does not show
a failure that the default causes.

### The probe

The built-in probe sends HTTP GET requests to its target, 200 each second by default. It runs as a
pod on the control-plane node. It opens a new connection for every request. It sees a new pod
that gets traffic before it can serve. It also sees an old pod that stops while the cluster still
routes to it. It does not see a connection that a client keeps open. It does not see a request in
flight on a pod after the new connections have left it. An old pod that serves for 5 s after SIGTERM
and then ends without a drain passes. This is a known miss of the built-in probe.

A failure is a response outside the expected status range, 200 to 299 by default. A failure is
also a connection error, a body that ends early, or no complete answer within `probe.http.timeout`.
The default timeout is 2 s.

A custom probe is your own program. It also runs as a pod, and it writes one JSON line for each
check. rollproof makes sure only that the probe ran and that it reported.

### rollproof

A transition has finished only when three things are true. Its command has exited, or, for a
restart, the change of rollproof has ended. Every watched workload reports its rollout complete.
Every deleted pod of a watched workload is gone. `kubectl rollout status` does not wait for the
last one. rollproof then keeps the window open for `limits.settle`. The settle time has to be
quiet. A pod created or deleted in it puts the transition back in progress. A change of the spec
of a watched workload does the same. The settle time then starts again.

rollproof fails the run when the probe reported a failure in a transition's window. It does the
same for the rollback, which runs only when the deploy passes. The report names the pods that were
stopping or starting at the first failure. It gives the quickest stop of each watched workload.

## 4. When a run passes, fails, or is not verified

The exit code is 0, 1 or 2 for pass, fail or not verified. When a signal ends the run, rollproof
ends by that signal instead. A run passes only when all four hold. Every transition finishes
inside `limits.timeout`, and its command succeeds. The probe reports no failure in the steady
window or in a transition's window. The probe keeps to its contract and runs until rollproof stops
it. It produces observations in every window, with no silence longer than `limits.silence` (5 s by
default). Every transition replaces at least one pod.

In the third condition, an observation is one line of the probe that reports one check or several.
Log text is not an observation (design, section 6).

A run fails in three cases. The probe reports a failure in a transition's window
(`probe-failures`). A transition does not finish inside `limits.timeout` (`transition-stalled`).
When a pod cannot be scheduled, rollproof lists `pod-unschedulable` beside it. The command of a
deploy or a rollback exits with a non-zero code, or cannot start (`command-failed`).

A run is not verified when it cannot judge. Among the causes are these:

- a rejected configuration, a broken set-up, or a chart that rollproof could not fetch;
- a failed `setup` command, or a previous release that never becomes ready;
- an install that leaves nothing to watch, or a workload or a probe target of a form that rollproof
  cannot judge;
- a probe that never starts or is silent for too long;
- the probe gave no verdict for a window;
- a steady window that is not clean, a transition that replaces no pod, or an interrupted run.

Each cause has a code in the report, as `steady-not-clean` and `probe-silent` do. Not verified fails
the job, as fail does. The report keeps it apart, so that nobody reads a broken test as downtime or
a skipped test as a pass.

Not verified is reported apart from fail, as "could not test" (design, section 4).

rollproof judges the windows in order: the install window, the steady window and each transition's
window. The first window that fails or is not verified decides the verdict and ends the run.

A check is one request of the built-in probe. A failed check is judged from the steady window on. In
the steady window, a failed check makes the run not verified, because the run had no clean start
(design, section 4).

A failed check in the install window is not judged (design, section 4).

## 5. What the report tells you

A run writes the console report, `result.json` and the evidence folder. On GitHub Actions, it also
writes the outputs of the step and its job summary. The first line of the console gives the
verdict, a name, the driver and the Kubernetes version. The console prints every configuration
value that differs from its default, with the default beside it. A weakened test therefore shows.

**The windows.** The first table has a row for every window but the install window. Its columns
give the length, the checks, the failures and the failures after the finish. Other columns give
the slowest check that passed, how far the probe ran behind its schedule, and the result. The
result is pass, FAIL, NOT VERIFIED, not run or not judged. "After finish" counts the failures that
fell in the settle time. The install has its own lines before the table. The first of them ends
with "failures not judged", or with NOT VERIFIED when the install window decided the verdict. The
report keeps the install window apart, so that nobody adds its failures to those of the other
windows.

**The pods at the first failure.** On probe failures, the lines under the failure count describe
the first failure. They name the watched pods that were stopping then: deleted and not gone. They
name the pods that were starting then: created and not ready. They name the release of each pod.
They say what was happening, and they name no cause:

```
deploy: 243 checks failed (refused 198, timeout 45), first at 10:00:07.31   [probe-failures]
  stopping then   orders-6d5f9c-x2k4q (previous release), told to stop 0.3 s before
  starting then   none
```

**The quickest stop.** The second table has a row for every watched workload of every transition
that ran. It says whether the built-in probe reaches the workload, how many pods were replaced,
and the quickest stop. For one pod, rollproof notes when it first saw the deletion and when the
pod was gone. The quickest stop is the shortest of these times for the workload. Only pods that
are ready when rollproof first sees their deletion count. It is an upper bound. That pod served
for at most this long after it was told to stop. The time includes the kubelet's clean-up. A small
figure is a warning for a larger cluster. A large figure proves nothing.

**`result.json`.** It holds the same facts for a program. rollproof writes a first file. It says
`not-verified` and that the run did not finish. rollproof replaces it when the verdict exists. Treat
a missing file, or one that is not final, as not verified.

## 6. What a pass does not show

Every pass ends with the list "not exercised". Its nine lines are these, each with its reason.

- **The delay before a larger cluster stops routing to a stopping pod.** The test cluster applies
  the change within about a second. No run has timed that figure (section 3). A production cluster
  can take longer. An ingress controller or a cloud load balancer learns of the change on a path
  of its own. A pod that stops sooner than its real cluster stops routing to it refuses
  connections there and passes here.
- **Connections held open, and requests in flight on a pod after new connections left it.** The
  built-in probe opens a new connection for every request.
- **The path through an ingress, a load balancer or a mesh.** The built-in probe enters at the
  Service. Those components learn of a pod change on a path of their own. The test cluster has no
  cloud load balancer.
- **Routing that depends on where the client is.** The probe runs on one node, which has no zone.
- **Capacity while pods are down, and autoscaling.** The probe's load needs no capacity, and an
  autoscaler has no metrics here. The nodes are containers on one machine, with no real network
  between them and no real node capacity.
- **Storage that attaches to one node at a time.** A volume here is a folder on a node, and a new
  pod shares it.
- **Latency below the timeout.** A request that answers inside `probe.http.timeout` is a pass. The
  slowest one is reported.
- **Data migrations.** rollproof runs none and checks none.
- **A node drain.** A drain evicts pods under a disruption budget, and a rolling update is not
  limited by one. A node drain is another transition.

With a custom probe, the second, the third and the seventh lines leave the list. One line stands
in their place: "whatever the custom probe does not check".

A chart may need values of its own for the test. The pass then covers the manifests with those
values. A run with a deploy and no rollback does not exercise the candidate's shutdown, nor the
installed release's start-up. The report says which watched workloads the built-in probe reaches.
The run does not test a rollout that the probe does not reach.

Every pass lists what the run exercised and what it did not. The main limits (design, section 1):

- **The test cluster is small.** It has a handful of Services, and its nodes stop sending new
  connections to a stopping pod within about a second. A production cluster can take longer, and an
  ingress controller or a cloud load balancer learns of the change on a path of its own.
- **The built-in probe opens a new connection for every request.** The probe sees a pod that takes
  traffic before that pod can serve.
- **Nodes are containers on one machine.** There is no real network between them, no real node
  capacity and no cloud load balancer. The probe's load is too small to need the capacity that a
  rollout takes away.
- **A custom probe is your own.** The tool makes sure of only two things: the probe ran, and it
  reported. The tool vouches for nothing that the probe checks.

## 7. What to do after a fail

Read the reason and its code, then the lines under the failure count. rollproof does not guess
the cause. The evidence folder holds the timeline and the logs of the pods.

Find the release that the stopping pods belong to. In a deploy, the old pods belong to the
previous release. In a rollback, they belong to the candidate. A candidate that stops badly
passes its own deploy. The rollback catches it. After a failed deploy, rollproof does not run the
rollback. Run rollproof again after a correction. If the previous release stops badly today, name
no previous release. That run restarts the candidate only.

If no pod event explains a failure, run once with `limits.steady: 5m`. A failure in that steady
window is the baseline of the workload or the runner, and not the rollout. The column "behind"
shows how far the probe ran behind its schedule. A large value there shows a starved runner.

On a stall, read the lines that name each workload that is not complete and each pod that is not
ready. If a pod cannot be scheduled, read `cluster.workers`. A rolling update that adds a pod
before it removes one needs room for the extra pod. Three workers give room to two replicas that
must not share a node. A workload with three such replicas needs four workers.

## 8. Where to read more

- `README.md` says what works today, and shows a first run and a job for CI.
- `docs/first-run.md` describes the first run in full, and what any run needs.
- `docs/configuration.md` describes how to write `rollproof.yaml` for a service of your own.
- `docs/specs/2026-11-13-rollproof-design.md` is the design. Section 8 describes the
  configuration. Section 10 gives the rules of the verdict and the table of reasons.
- `docs/probe-contract.md` describes how to write a custom probe.
