# rollproof

It tests, in a CI job or on a laptop, whether deploying a new version of a Kubernetes workload, and rolling it back, causes downtime. It is one command-line tool, with a thin GitHub Action around it that does little more than start the tool ([design, sections 2 and 8](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design)). It is for any team that deploys to Kubernetes. It is public, open-source work under the Apache-2.0 licence, and the licence is in `LICENSE` ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)).

**Five words.** A *transition* is a deploy, a rollback or a restart ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). *A window* is one of the spans of a run. A run has an install window, a steady window and one window for each transition, with no gap between them ([design, section 4, "Windows"](docs/specs/2026-11-13-rollproof-design.md#windows)). Each window is judged apart from the others ([design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report)). The settle time after a transition is part of its window ([design, section 4, "Windows"](docs/specs/2026-11-13-rollproof-design.md#windows)). *The probe* is rollproof's own client, not one of the workload's probes. It sends requests to the workload during the run (`docs/probe-contract.md`, section 2). *The candidate* is the release under test, the one that is deployed. *The evidence* is the folder of what a run kept as the run went. It holds the probe's raw lines, pod events and logs, and the commands with their output ([design, section 10, "What a run writes"](docs/specs/2026-11-13-rollproof-design.md#what-a-run-writes)). "How one run works" and `docs/how-it-works.md` say more.

`docs/how-it-works.md` describes one run and what each part takes care of. It also says what a pass shows, what it does not show, and how to read the report of a fail.

**On this page.** [Status](#status) · [Why it exists](#why-it-exists) · [How one run works](#how-one-run-works) · [The three verdicts](#the-three-verdicts) · [What you need](#what-you-need-and-what-it-cannot-test-yet) · [What a pass shows](#what-a-pass-shows-and-what-it-does-not) · [Before you run it](#before-you-run-it) · [First run](#first-run) · [Ways to adopt it](#ways-to-adopt-it) · [On GitHub Actions](#on-github-actions) · [Where to read next](#where-to-read-next) · [Project records](#project-records)

## Status

Nothing is released; the design is docs/specs/2026-11-13-rollproof-design.md. The first release, with its image and binaries, is to be made from this repository ([design, section 13](docs/specs/2026-11-13-rollproof-design.md#13-layout-incubation-and-graduation)). "Where to read next" below says which parts of the design to read first.

Put plainly: on Docker, on GitHub's hosted runners, the whole suite has run, under both Helm majors. The whole suite has also run on rootless nerdctl, on one workstation. The record in full:

What works now, on Linux. `rollproof run`:

- creates its own kind cluster
- deploys through Helm, with or without a previous release (a run with none tests a restart), or through the commands driver
- runs the `setup` commands
- judges with the built-in HTTP probe or with a custom probe that `docs/probe-contract.md` describes
- takes images from the engine or from an archive
- writes `result.json`, the console report and the evidence folder, and, on GitHub Actions, the step's outputs and its job summary

The whole suite has run on rootless nerdctl.

On Docker, on GitHub's hosted runners, the following have run (`docs/proofs/p24-hosted-runner.md`, `docs/proofs/p32-step6-workflows.md`, `docs/proofs/p34-graduation-runs.md`):

- the tests under the build tag `cluster` of five packages
- the whole suite under both Helm majors
- the mirror job
- and the action's own test.

Podman is not promised: one test has run through it. A release promises what the suite ran on ([design, section 12](docs/specs/2026-11-13-rollproof-design.md#12-how-the-project-tests-itself)).

## Why it exists

Two experiments on 2026-11-12 replaced the pods of a small Go HTTP service under load in a kind cluster. One ran on a workstation, and one ran in 160 jobs on GitHub-hosted runners. The design takes these results from them ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background)). In them, a variant is one configuration of the service and of its cluster that an experiment tried ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background)).

- **The gate needs two signals.** A run passed only when no request failed and `kubectl rollout status` exited 0. A variant with no node free for the extra pod failed no request. Its rollout stalled, and only the exit code showed it.
- **The client decides what is caught.** A client that opened a new connection per request saw failed requests in every run of every variant that fails requests. A client that kept connections alive passed a service with no readiness probe in 15 of 15 runs.
- **Failures continue after the rollout reports done.** For the variants that failed, about half or more of the failed requests began after `kubectl rollout status` had returned. That command does not wait for old pods to finish terminating. For some variants, the process exits as soon as it is told to stop. In those variants, requests on new connections kept timing out until the load ended. This continued for up to about 40 s after the rollout had finished.

A web search on 2026-11-13 found no reusable tool, action or workflow that tests whether a deploy or a rollback causes downtime. It found four small demonstration repositories that run the same test once for their own sample application. It also found Helm's chart-testing, whose upgrade test runs `helm test` after an upgrade and sends no traffic during it. The search has gaps that its report lists. The verdict is the absence of a finding ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background)).

The name check of 2026-11-24 found one repository for this purpose that the search had not: `ch0992/rollout-proof`. Its README describes one Go binary that waits for a Deployment's new revision while an HTTP probe checks the Service. The repository was created on 2026-08-18 and has no release. The maintainer ruled that day that it changes neither the design nor the name ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background); `docs/proofs/p14-name.md`).

## How one run works

One run is one cluster, one workload under test and one Kubernetes version. Testing several versions is your job matrix ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

```text
set up     cluster, namespaces, registry, images, charts, setup commands
install    previous release, wait until ready
probe on   : install window | steady | deploy and settle | roll back and settle |
              failures      | failures judged from here on                      |
              counted, not judged
verdict    report, evidence, exit code
```

1. **Set up.** The tool creates a kind cluster with several nodes and waits until every node is ready. It creates the probe's namespace and the workload's. It starts a registry container, puts your images into it and pulls them into the nodes. It fetches the charts that the configuration names and runs your `setup` commands.
2. **Install.** The tool installs the previous release and waits until it is ready.
3. **Start the probe.** The tool starts the probe and lets the install settle under it. Then it holds a steady window before anything changes.
4. **Deploy the candidate.** The tool waits for the transition to finish, under a timeout. It keeps the probe running for the settle time after the transition ends.
5. **Roll back.** The tool rolls back to the previous release, with the same wait and the same settle time. This step runs only when the deploy passed.
6. **Decide and report.** The next section gives the three verdicts ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

The install is not a transition. The probe starts only when the install is ready. A failed check in the install window is not judged ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). The `setup` commands are your own. They run before the install, to add to the cluster what a probe or the workload needs (`docs/probe-contract.md`, section 9).

A check is one request of the built-in probe. A failed check is judged from the steady window on. In the steady window, a failed check makes the run not verified, because the run had no clean start ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). In a transition's window, a failed check fails the run ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

With the defaults, which the first run below uses ([design, section 8, "Defaults, and the reason for each"](docs/specs/2026-11-13-rollproof-design.md#defaults-and-the-reason-for-each)):

- The steady window lasts `limits.steady`, 10 s.
- Every settle time is `limits.settle`, 15 s.
- The probe sends 200 requests a second, each with a timeout of `probe.http.timeout`, 2 s.
- A transition has `limits.timeout`, 5 minutes, in which to finish.
- No silence of the probe may last longer than `limits.silence`, 5 s.

`docs/how-it-works.md` walks through one run and says what each part takes care of. Its parts are Kubernetes, the workload, Helm or your own commands, kind and the container engine, and the probe.

## The three verdicts

- **Pass.** The four conditions below are all true ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **Fail.** One of the following happened ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)):
  - Downtime was seen in a transition's window.
  - A transition stalled.
  - The command that performs a deploy or a rollback failed.
- **Not verified.** The run could not judge. Among the causes ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)):

  - the configuration was rejected;
  - set-up broke;
  - a chart could not be fetched;
  - a `setup` command failed;
  - the previous release never became ready;
  - the install left nothing to watch;
  - a workload or the probe's target has a form the tool cannot judge;
  - the probe never started;
  - the steady window was not clean;
  - the probe gave no verdict for a window;
  - a transition replaced no pod;
  - or the run was interrupted.

  The table of reasons in [section 10 of the design](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report) is the full list.

Not verified fails the job, as fail does. It is reported apart from fail, as "could not test" ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). The reason is that nobody reads a broken test as downtime, or a skipped test as a pass.

There is no failure budget. One failed request in a transition's window keeps a run from passing ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

A run passes only when all four conditions are true ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)):

1. Every transition finished inside `limits.timeout`, and its command succeeded.
2. The probe reported no failure in the steady window or in a transition's window.
3. The probe kept to its contract and ran until the tool stopped it. It produced observations in every window, with no silence longer than `limits.silence`.
4. Every transition replaced at least one pod.

In the third condition, an observation is one line of the probe that reports one check or several. Log text is not an observation ([design, section 6](docs/specs/2026-11-13-rollproof-design.md#6-the-probe-contract)).

`rollproof run` exits with 0 for pass, 1 for fail and 2 for not verified ([design, section 8, "The command line"](docs/specs/2026-11-13-rollproof-design.md#the-command-line)).

## What you need, and what it cannot test yet

The tool runs on Linux only in the first release of the tool. Systems other than Linux are not in it ([design, section 15](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release)). It tests Deployments, and StatefulSets and DaemonSets that update by rolling. The built-in probe sends HTTP GET requests. Anything else is a custom probe, which `docs/probe-contract.md` describes ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)).

To make the first run below you need:

- **Go 1.27**, to build the tool from its source, since nothing is released (`go.mod`). The module names `go1.27.4` as its toolchain; the Go command takes it by itself when the machine has an older 1.27 (Run, 2026-11-29).
- **A container engine**, Docker or nerdctl. The design calls Docker the supported engine, and nerdctl expected to work and not promised ([design, section 9](docs/specs/2026-11-13-rollproof-design.md#9-cluster-images-and-enterprise-settings)). The status above says where each has run, and that Podman is not promised. On a machine with Podman alone, the tool finds Podman.
- **No `kind` of your own.** `kind` runs a Kubernetes cluster as containers on one machine ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose); `docs/how-it-works.md`, section 3). The tool carries kind as a library. So the `kind` program is not needed ([design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design)).
- **One of the two drivers.** A driver is what performs the install, the deploy and the rollback. The Helm driver runs `helm`. The commands driver runs three commands of yours, named `install`, `deploy` and `rollback` ([design, section 7](docs/specs/2026-11-13-rollproof-design.md#7-the-deploy-contract)).
- **Helm, for the Helm driver.** The driver starts one `helm` process per transition. The tool checks for `helm` on the `PATH` before it creates the cluster. Without `helm`, a run ends at once as not verified, with `could not test: helm is not on the PATH` (run on 2026-11-28). The suite runs under Helm 3.22.1 and under Helm 4.3.2. The project's records name no other version it has run under.
- **What your commands call.** When a run uses the commands driver, your commands can call other programs, `kubectl` for example. Those programs have to be on the runner ([design, section 7](docs/specs/2026-11-13-rollproof-design.md#7-the-deploy-contract)).
- **A processor and a Kubernetes version to trust.** The project's records name amd64 alone. The design says: "The first release is built for amd64 and arm64, and its suite runs on amd64" ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The default node image gives Kubernetes v1.37.0. The suite also ran its first fixture on v1.34.11. The versions v1.36.4 and v1.35.8 are expected to work and not promised (`docs/proofs/README.md`, the row for point 9).
- **Memory and disk.** The design does not say how much memory or disk a run needs. The suite's first fixture has the shape of the first run below. It passed on GitHub's hosted runner (`docs/proofs/p24-hosted-runner.md`, read and not run). GitHub's documentation gives that runner as 2 CPUs and 8 GB for a private repository (`docs/proofs/p24-hosted-runner.md`). On the machine of the first run, the engine held kind's node image at 953.5 MB. It held the registry image at 67.6 MB (read from the engine's list on 2026-11-28).
- **Inotify limits.** kind's documentation lists one more need ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). If the kernel's inotify limits are at their low default, pods in a cluster of several nodes fail with "too many open files". When set-up fails, the tool's message names those limits.

It cannot be used, in the first release of the tool ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)):

- on a runner that is an unprivileged pod or container, or with a container engine on another machine;
- from a job that itself runs inside a container;
- for pods that no Deployment, StatefulSet or DaemonSet manages;
- with a change that begins later than the settle time after the transition looked finished. A controller that polls a Git repository can make such a change.

[Section 15 of the design](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release) lists the rest of what is not in the first release of the tool.

## What a pass shows, and what it does not

A pass shows the following, in each transition that the report names ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)). The test cluster is the kind cluster that the tool creates. It has a real Kubernetes control plane and real kubelets. In the test cluster, the workloads that the probe reaches kept the probe free of failures while their pods were replaced. Their manifests, probes and shutdown behaviour did that. Here "the probe" is rollproof's own client, and "probes" are the workload's.

A pass is necessary. It is not sufficient. Every pass lists what the run exercised and what it did not. The main limits ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)):

- **The test cluster is small.** It has a handful of Services, and its nodes stop sending new connections to a stopping pod within about a second. A production cluster can take longer, and an ingress controller or a cloud load balancer learns of the change on a path of its own. A pod that stops sooner than its real cluster stops routing to it refuses connections there and passes here.
- **The built-in probe opens a new connection for every request.** The probe sees a pod that takes traffic before that pod can serve. The probe also sees a pod that stops while the cluster still routes to that pod. The probe does not see a connection that a client kept open. The probe does not see a request still in flight on a pod after new connections have moved away from that pod.
- **Nodes are containers on one machine.** There is no real network between them, no real node capacity and no cloud load balancer. The probe's load is too small to need the capacity that a rollout takes away.
- **The probe has one place.** The probe runs on one node of the cluster. That node has no zone. The run does not show routing that depends on where the client is.
- **A custom probe is your own.** The tool makes sure of only two things: the probe ran, and it reported. The tool vouches for nothing that the probe checks.

The figure of about a second is a reading of the cluster's settings. No run has timed it (`docs/how-it-works.md`, section 3). `docs/how-it-works.md` gives the nine lines of "not exercised" that end every pass, each with its reason. It also says what to do after a fail.

## Before you run it

- **Where the tool may run.** The change under test is what the configuration brings. Its parts are the commands, the chart and its hooks, the images and a custom probe. Run the tool only where all of it is trusted, or on a runner that is thrown away after the job ([design, section 11](docs/specs/2026-11-13-rollproof-design.md#11-security)). Do not run the tool on a pull request's code with the base repository's secrets. The configuration's commands and the chart run with the job's power, its secrets included (design, section 11).
- **The one secret.** The one secret the tool handles is a registry password ([design, section 8, "Secrets"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). Give credentials that can only read and expire soon. `username` and `password` go into a credentials file that every node mounts. Any pod that mounts that path of its node can therefore read it. A registry password is masked as `***` in the console, in `result.json` and in the evidence folder. It is masked in its plain form and in its JSON spellings (with and without HTML escaping). It is masked in its Go-quoted spelling and in the base64 of `USERNAME:PASSWORD` (padded and not). Nothing else is masked.
- **The evidence folder.** The evidence holds the chart's values and the probe's header values as they were given; only a registry password is masked. On GitHub, your job uploads it with a step of its own. `docs/github-actions.md` shows the step. Keep the uploaded folder to yourself when those values are secret.

`docs/registries.md` has the rest on registries, mirrors, certificate authorities, credentials and proxies.

## First run

The first run uses the chart and the two images of the project's test suite (`fixtures/chart`, `fixtures/service`; [design, section 12](docs/specs/2026-11-13-rollproof-design.md#12-how-the-project-tests-itself)). So every command runs from a clone as it is. The commands build the service twice, with a different version in each image. So the candidate is another image than the previous release. The run installs the previous release, deploys the candidate and rolls back.

Run the commands from the root of a clone. The commands use `docker`. The first five need `go` and the engine's command on the `PATH`. If your container engine is nerdctl, write `nerdctl build` in the place of `docker build`. The tool takes the engine that `KIND_EXPERIMENTAL_PROVIDER` names ([design, section 8, "The action"](docs/specs/2026-11-13-rollproof-design.md#the-action)). When the variable names none, the tool takes the first of `docker`, `nerdctl` and `podman` that answers. If your machine has two engines, build the images with the engine that you want the tool to use. Then put `env KIND_EXPERIMENTAL_PROVIDER=docker` or `env KIND_EXPERIMENTAL_PROVIDER=nerdctl` before the last command, with the name of that engine.

The six commands do this. The first builds the tool into `bin/rollproof`. The next two build the image `rollproof-fixture:previous`. The two after them build `rollproof-fixture:candidate`. The last runs the test with the Helm driver. For it, `helm` must be on the `PATH`. That command took 2 min 18.2 s on the machine described after the block (run on 2026-11-28). The engine also pulls kind's node image and the registry image ([design, sections 8 and 11](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

```sh
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=previous" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:previous -f fixtures/service/Dockerfile bin
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=candidate" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:candidate -f fixtures/service/Dockerfile bin
./bin/rollproof run -f docs/examples/first-run.yaml
```

git ignores `bin/`. So nothing these commands build shows in `git status`. The last command reads `docs/examples/first-run.yaml`:

```yaml
# The first run of the README: the chart and the two images of the project's own test suite.
# Every path is relative to this file (design, section 8, "Paths").
version: 1                  # required
images:                     # images that are in the container engine and not in a registry yet
  previous:  { local: rollproof-fixture:previous }
  candidate: { local: rollproof-fixture:candidate }
deploy:
  namespace: orders        # where the release goes, and what the tool watches
  helm:
    release: orders        # the tool installs previous, upgrades to candidate and rolls back
    previous:
      chart: ../../fixtures/chart
      values:              # the chart requires image.repository and image.digest
        - image:
            repository: "${images.previous.repository}"
            digest: "${images.previous.digest}"
    candidate:
      chart: ../../fixtures/chart
      values:
        - image:
            repository: "${images.candidate.repository}"
            digest: "${images.candidate.digest}"
probe:
  http:                    # the built-in probe sends HTTP GET requests, from inside the cluster
    url: http://orders.orders.svc/work?ms=20
```

In the file, `${images.NAME.digest}` and `${images.NAME.repository}` are the digest and the repository of an image under `images`. The tool stores each image in the run's registry and records its digest ([design, section 9](docs/specs/2026-11-13-rollproof-design.md#9-cluster-images-and-enterprise-settings)). `${env.NAME}` is an environment variable ([design, section 8, "Substitution"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The probe's URL gives the namespace, `orders.orders.svc`. The reason is that a probe pod runs in a namespace of its own (`docs/probe-contract.md`, section 9).

The run creates a cluster of one control-plane node and three workers ([design, sections 8 and 9](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). It removes the cluster when the run ends. It prints a report, and its last line gives the folder of the results. After the run, these things stay on the machine (run on 2026-11-28):

- the folder of the results, under the temporary directory;
- the two `rollproof-fixture` images, in the engine;
- kind's node image and the registry image, in the engine ([design, sections 8 and 9](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action));
- `bin/`, in the clone.

This is the report of the run of 2026-11-28, with the path of the clone cut to `…`:

```text
rollproof: PASS   orders (Helm) on Kubernetes v1.37.0 in kind

releases    previous   orders 0.1.0, …/fixtures/chart; values: inline (image)
            candidate  orders 0.1.0, …/fixtures/chart; values: inline (image)
images      candidate  run by deployment/orders, in pods the deploy created
            previous   run by deployment/orders, in pods the install created
                       run by deployment/orders, in pods the rollback created
probe       built-in HTTP: GET http://orders.orders.svc/work?ms=20
            200 a second (one check every 5 ms), timeout 2 s, status 200-299
install     settled after 15.0 s under the probe; failures not judged
            3,196 checks, 8 failed (refused 6, timeout 2), the last 14.3 s before the steady window
            slowest 1085 ms, behind 2 ms

window     length   checks   failed   after finish   slowest   behind   result
steady     10.0 s    2,000        0              -     23 ms     2 ms   pass
deploy     26.3 s    5,200        0              0     23 ms     2 ms   pass
rollback   26.0 s    5,139        0              0     23 ms     2 ms   pass

transition  workload            probed   pods replaced   quickest stop
deploy      deployment/orders   yes      2 of 2          5.8 s
rollback    deployment/orders   yes      2 of 2          5.4 s
```

The eight failures of the install window all came within its first second. The report shows when the last one came. The last failure came 14.3 s before the steady window. The install window had settled after 15.0 s. A cluster may need a moment before it routes to a Service that has just been created. A failed check in that window is counted and not judged ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). The report's "values: inline (image)" says where the release's values came from. Here they came from the configuration itself, for the key `image`, and from no values file ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). Three columns of the table of windows need a word ([design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report)):

- "after finish" counts the failures that fell in the settle time.
- "slowest" is the slowest check that passed.
- "behind" is the furthest that the probe ran behind its schedule.

The report goes on to list what the run exercised and what it did not. Its last line names the folder that holds `result.json` and an `evidence` folder. In the run of 2026-11-28, `result.json` held the verdict and whether the file was final. The tool writes the file a first time before the verdict exists. It writes the file again when the verdict exists (`docs/how-it-works.md`, section 5). The file also held:

- the reasons;
- each window, with its checks and its failures;
- the install;
- each transition, with the pods it replaced;
- the probe;
- the releases;
- the images;
- the settings;
- the tool's version;
- and the cluster's provider, Kubernetes version, node image and number of workers.

These commands ran on 2026-11-28 from a clone on a machine of 16 CPUs. The machine had Go 1.27.3, rootless nerdctl 2.4.2 in the place of `docker`, and Helm 4.3.2 on the `PATH`. The last command, as it stands above, gave `pass` and exited with 0, in 2 min 18.2 s. All six commands also ran under fish, with Helm 3.22.1 on the `PATH` instead of 4.3.2. So they run in bash and in fish. They took 2 min 49 s together, and gave `pass` again. On GitHub's hosted runner with 2 CPUs, the suite's first fixture also ran. It took 166.16 s under Helm 3.22.1 and 137.92 s under Helm 4.3.2 (`docs/proofs/p24-hosted-runner.md`). That fixture makes the same run from the same chart, images and probe.

The form for a machine with two engines is `env KIND_EXPERIMENTAL_PROVIDER=nerdctl ./bin/rollproof run -f docs/examples/first-run.yaml`. On the same machine, which has nerdctl alone, it gave `pass` in 2 min 17.9 s. On a machine with two engines, it was not run. The run needs kind's node image and the registry image in the engine ([design, sections 8 and 11](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The engine pulls them. `rollproof version` prints both references.

For a service of your own, do three things to the file ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). Name your chart under `deploy.helm`. List the image you built under `images`. Give the probe an address that answers when the service can serve. Do not list under `images` an image that is already in a registry. Do list an image archive file there, as `archive: PATH` ([design, section 9, "How the caller's image gets in"](docs/specs/2026-11-13-rollproof-design.md#how-the-callers-image-gets-in)). Within version 1 of the file, keys are only added. A tool rejects a key that it does not know ([design, section 8, "Version"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

For this, the tool alone is enough, and you need no clone. This command puts `rollproof` in Go's bin folder. It ran on 2026-11-28, under bash and under fish: `env CGO_ENABLED=0 go install github.com/nzneit/rollproof/cmd/rollproof@main`. `@main` builds the tip of the default branch, which is not a release. A commit hash can replace `main`, and it pins what is built.

## Ways to adopt it

These are suggestions, not a complete list. Each names the part of the tool that makes that way possible.

- **On a laptop, before you push.** If a job made a run, you can make the same run again with one command on a Linux laptop. You use the same file ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). `--keep-cluster` leaves the cluster and its registry for debugging. The next run replaces them ([design, section 9](docs/specs/2026-11-13-rollproof-design.md#9-cluster-images-and-enterprise-settings)).
- **As a job after the image build.** A repository's workflow builds its image, then runs the test with one step ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). On GitHub Actions that step is the action, once it is released. Until then, a job with Go 1.27 can install the tool with the `go install` command above. It can then run the tool with a step whose script is `exec rollproof run`. For that name to resolve, Go's bin folder has to be on the runner's `PATH`. `go install` does not add it. That step must not carry `if: always()`. The reason is under [On GitHub Actions](#on-github-actions). Inside the action, the step that starts the tool uses `exec` in the same way (`docs/github-actions.md`, section 2). The action's test ran on GitHub on 2026-11-27 (`docs/proofs/p34-graduation-runs.md`). A workflow that installs the tool with `go install` is in this repository: `.github/workflows/rollproof-go-install.yml`. It has not run yet (2026-12-03).
- **As a gate before a deploy.** `rollproof run` exits with 0, 1 or 2. Not verified fails the job as fail does. So a broken test is not read as a pass ([design, sections 4 and 8](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **In a chart's repository.** Both releases name a chart, from a registry by version or from a path. Both also name their own values ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). So a change to a chart is tested before the chart's version is published.
- **Across Kubernetes versions.** One run is one Kubernetes version. Testing several versions is your job matrix ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). `cluster.node-image` names the image of the nodes ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).
- **For a service that is broken today.** A configuration that names no previous release gets a run that installs the candidate and restarts it under the probe ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **With a probe of your own.** A custom probe is a container image that prints one JSON line per check. `docs/probe-contract.md` gives the contract.
- **Inside your own network.** An organization may fork the tool and run the fork inside its own network ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)). `registries` names mirrors and certificate authorities, and `rollproof version` prints the images to mirror ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

### The case the design is shaped for

A repository's workflow builds its image, then runs the test with one step. A developer reproduces that run on a Linux laptop with one command ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The design gives this configuration for that case:

```yaml
# rollproof.yaml
version: 1
images:
  orders: { local: orders:candidate, as: registry.example/team/orders }
deploy:
  namespace: orders
  helm:
    release: orders
    previous:  { chart: oci://registry.example/charts/orders, version: "${env.PREVIOUS_VERSION}" }
    candidate: { chart: ./chart, values: [{ image: { digest: "${images.orders.digest}" } }] }
probe:
  http: { url: http://orders.orders.svc/api/orders/latest }
```

There the previous release is a chart in an OCI registry, named by `oci://` and fetched by its version. `as:` stores the built image under the repository that the chart's manifests name (`docs/registries.md`). That chart names the image's repository itself and is given only the digest. The fixture chart of the first run requires both (`fixtures/chart/values.yaml`). The previous release's image is already in its registry, so do not list it under `images`. On the laptop, the same file runs with `env PREVIOUS_VERSION=1.4.2 rollproof run` ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). This needs Go's bin folder on the `PATH`. `go install` puts the binary there, in `GOBIN` if it is set and else in `$(go env GOPATH)/bin`. It does not change the `PATH` (`go help install`). The command reads `rollproof.yaml` in the current folder unless `-f` names another file ([design, section 8, "The config file"](docs/specs/2026-11-13-rollproof-design.md#the-config-file)).

## On GitHub Actions

- **The action.** `action.yml` is a composite action with three inputs. `config` is the configuration file, with `rollproof.yaml` as the default. `image` is the tool's image. `out` is the results folder. Its default is a new folder under the runner's temporary directory.
- **From another repository.** It cannot yet be used from another repository: nothing is released, so the action carries no digest and `image` must name a reference with `@sha256:`. An action pulls its `image` by digest. The digest is written into `action.yml` at a release. Before the first release of the tool, you must therefore name a reference that already carries one (`action.yml`). What a job can do until then is under [Ways to adopt it](#ways-to-adopt-it).
- **The calling step.** The step that calls the action must not carry `if: always()`. GitHub's runner does not cancel a running step whose condition still holds after a cancel (read in the runner's source, not run). So the tool would not learn of the cancel.
- **A runner that holds the binary.** The tool writes the step's outputs and the job summary itself, with no help from the action (`docs/github-actions.md`, section 7). So a runner that already holds the binary needs no action. A step whose script is `exec rollproof run` gives the same outputs and the same summary. The same caution about `if: always()` holds. Without `exec`, the step's shell gets GitHub's signals and the tool does not.
- **The upload step.** The action uploads nothing. Your job uploads the folder with a step of its own. That step carries `if: always()`. So it runs after a fail, after a run that was not verified and after a cancel.

`docs/github-actions.md` shows that step. It says what the two outputs mean. It says what a cancel or a time limit does to a run. And it says how the tool keeps its own output from being read as a workflow command.

## Where to read next

The design is the document the tool was built from. It is one long document, with the reason for each rule. A new reader needs three sections first:

- [Section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose), the purpose and the limits;
- [section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does), what one run does;
- [section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report), the verdict and the report.

The rest is reference, and the reasons behind those three sections.

How to read the citations: a bracketed "design, section N" is a link into the design. "Run" marks a statement that was executed. "Read" marks a statement that was taken from a source and not executed. A date is the day of the run or of the reading.

Each of `docs/probe-contract.md`, `docs/github-actions.md`, `docs/registries.md` and `docs/testing.md` says at its start which sections of the design it is written from. Where a page and the design differ, the design wins.

| To learn | Read |
| --- | --- |
| One run part by part: what Kubernetes, the workload, Helm, kind and the probe each take care of; the nine things a pass does not exercise; what to do after a fail | [`docs/how-it-works.md`](docs/how-it-works.md) |
| How to read a report: its two tables, the pods at the first failure, the quickest stop, and `result.json` | [`docs/how-it-works.md`](docs/how-it-works.md#5-what-the-report-tells-you), section 5 |
| What a probe of your own must print | [`docs/probe-contract.md`](docs/probe-contract.md) |
| The configuration file: every key, its type, its default and the reason for it | [The design, section 8](docs/specs/2026-11-13-rollproof-design.md#the-config-file), "The config file" and "Defaults, and the reason for each" |
| The action, its outputs, cancels, the job summary and workflow commands | [`docs/github-actions.md`](docs/github-actions.md) |
| Registries, credentials, mirrors and what is masked | [`docs/registries.md`](docs/registries.md) |
| What a run writes, with the reason codes: the report, `result.json`, the evidence | [The design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report) |
| The suite, the mirror job, the workflows, the quality floor, the unit tests, the proofs and the plans | [`docs/testing.md`](docs/testing.md) |
| Security: what runs with the job's power, and what leaves the runner | [The design, section 11](docs/specs/2026-11-13-rollproof-design.md#11-security) |
| Why each choice was made, and what it rules out | [The design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design) |
| Everything else | [The design](docs/specs/2026-11-13-rollproof-design.md) |

## Project records

`rollproof` is a working name until the first release. It was checked for collisions on 2026-11-24 (`docs/proofs/p14-name.md`), and the maintainer ruled that it stays.

The project began as a folder in another repository, and was split into this repository with its history on 2026-11-27 (`docs/proofs/p34-split-audit.md`). The documents under `docs/` cite commits by the hash each had in the repository before the split of 2026-11-27. `docs/commit-map.md` gives, for each commit the split carried, that hash and the hash it has here.

`docs/testing.md` says what the proofs under `docs/proofs/` and the plans under `docs/plans/` are.
