# rollproof

It tests, in a CI job or on a laptop, whether deploying a new version of a Kubernetes workload, and rolling it back, causes downtime. It is one command-line tool with a thin GitHub Action around it ([design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design)). It is for any team that deploys to Kubernetes. It is public, open-source work under the Apache-2.0 licence, and the licence is in `LICENSE` ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)).

**Five words.** A *transition* is a deploy, a rollback or a restart ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). *A window* is one of the spans into which a run is divided, each judged apart: the steady window, and one for each transition ([design, section 4, "Windows"](docs/specs/2026-11-13-rollproof-design.md#windows)). *The probe* is rollproof's own client, not one of the workload's probes: it sends requests to the workload during the run (`docs/probe-contract.md`, section 2). *The candidate* is the release under test, the one that is deployed. *The evidence* is the folder of what a run kept as it went: the probe's raw lines, pod events and logs, and the commands with their output ([design, section 10, "What a run writes"](docs/specs/2026-11-13-rollproof-design.md#what-a-run-writes)). "How one run works" and `docs/how-it-works.md` say more.

`docs/how-it-works.md` describes one run, what each part takes care of, what a pass shows and what it does not show, and how to read the report of a fail.

**On this page.** [Status](#status) · [Why it exists](#why-it-exists) · [How one run works](#how-one-run-works) · [The three verdicts](#the-three-verdicts) · [What you need](#what-you-need-and-what-it-cannot-test-yet) · [What a pass shows](#what-a-pass-shows-and-what-it-does-not) · [Before you run it](#before-you-run-it) · [First run](#first-run) · [Ways to adopt it](#ways-to-adopt-it) · [On GitHub Actions](#on-github-actions) · [Where to read next](#where-to-read-next) · [Project records](#project-records)

## Status

Nothing is released; the design is docs/specs/2026-11-13-rollproof-design.md. The first release, with its image and binaries, is to be made from this repository ([design, section 13](docs/specs/2026-11-13-rollproof-design.md#13-layout-incubation-and-graduation)). "Where to read next" below says which parts of the design to read first.

Put plainly: on Docker, on GitHub's hosted runners, the whole suite has run, under both Helm majors. And on rootless nerdctl, on one workstation, the whole suite has run. The record in full:

What works now, on Linux: `rollproof run` creates its own kind cluster; deploys through Helm, with or without a previous release (a run with none tests a restart), or through the commands driver; runs the `setup` commands; judges with the built-in HTTP probe or with a custom probe that `docs/probe-contract.md` describes; takes images from the engine or from an archive; and writes `result.json`, the console report and the evidence folder, and, on GitHub Actions, the step's outputs and its job summary. The whole suite has run on rootless nerdctl. On Docker, on GitHub's hosted runners, the tests under the build tag `cluster` of five packages, the whole suite under both Helm majors, the mirror job and the action's own test have run (`docs/proofs/p24-hosted-runner.md`, `docs/proofs/p32-step6-workflows.md`, `docs/proofs/p34-graduation-runs.md`). Podman is not promised: one test has run through it.

## Why it exists

Two experiments on 2026-11-12 replaced the pods of a small Go HTTP service under load in a kind cluster, once on a workstation and once in 160 jobs on GitHub-hosted runners. The design takes these results from them ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background)). In them, a variant is one configuration of the service and of its cluster that an experiment tried ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background)).

- **The gate needs two signals.** A run passed only when no request failed and `kubectl rollout status` exited 0. A variant with no node free for the extra pod failed no request; its rollout stalled, and only the exit code showed it.
- **The client decides what is caught.** A client that opened a new connection per request saw failed requests in every run of every variant that fails requests. A client that kept connections alive passed a service with no readiness probe in 15 of 15 runs.
- **Failures continue after the rollout reports done.** For the variants that failed, about half or more of the failed requests began after `kubectl rollout status` had returned. That command does not wait for old pods to finish terminating. For the variants whose process exits as soon as it is told to stop, requests on new connections kept timing out until the load ended, up to about 40 s after the rollout had finished.

A web search on 2026-11-13 found no reusable tool, action or workflow that does this. It found four small demonstration repositories that run the same loop once for their own sample application, and Helm's chart-testing, whose upgrade test runs `helm test` after an upgrade and sends no traffic during it. The search has gaps that its report lists; the verdict is the absence of a finding ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background)).

The name check of 2026-11-24 found one repository for this purpose that the search had not: `ch0992/rollout-proof`, whose README describes one Go binary that waits for a Deployment's new revision while an HTTP probe checks the Service. It was created on 2026-08-18 and has no release. The maintainer ruled that day that it changes neither the design nor the name ([design, section 3](docs/specs/2026-11-13-rollproof-design.md#3-background); `docs/proofs/p14-name.md`).

## How one run works

One run is one cluster, one workload under test and one Kubernetes version. Testing several versions is the caller's job matrix ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

```text
set up     cluster, namespaces, registry, images, charts, setup commands
install    previous release, wait until ready
probe on   : install window | steady | deploy and settle | roll back and settle |
              failures      | failures judged from here on                      |
              counted, not judged
verdict    report, evidence, exit code
```

1. **Set up.** Create a kind cluster with several nodes, wait until every node is ready, and create the probe's namespace and the workload's. Start a registry container, put the caller's images into it and pull them into the nodes. Fetch the charts that the configuration names, and run the caller's `setup` commands.
2. **Install** the previous release and wait until it is ready.
3. **Start the probe**, let the install settle under it, and hold a steady window before anything changes.
4. **Deploy the candidate.** Wait for the transition to finish, under a timeout, and keep the probe running for the settle time after it.
5. **Roll back** to the previous release, with the same wait and the same settle time. This step runs only when the deploy passed.
6. **Decide and report.** The next section gives the three verdicts ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

The install is not a transition: the probe starts only when the install is ready, and a failed check in the install window is not judged ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). The `setup` commands are the caller's own, run before the install, to add to the cluster what a probe or the workload needs (`docs/probe-contract.md`, section 9).

A check is one request of the built-in probe. A failed check is judged from the steady window on: in the steady window it makes the run not verified, because the test had no clean start, and in a transition's window it fails the run ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

With the defaults, which the first run below uses, the steady window lasts `limits.steady`, 10 s; every settle time is `limits.settle`, 15 s; the probe sends 200 requests a second, each with a timeout of `probe.http.timeout`, 2 s; a transition has `limits.timeout`, 5 minutes, in which to finish; and no silence of the probe may last longer than `limits.silence`, 5 s ([design, section 8, "Defaults, and the reason for each"](docs/specs/2026-11-13-rollproof-design.md#defaults-and-the-reason-for-each)).

`docs/how-it-works.md` walks through one run and says what each part takes care of: Kubernetes, the workload, Helm or your own commands, kind and the container engine, and the probe.

## The three verdicts

- **Pass.** The four conditions below all hold ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **Fail.** Downtime was seen in a transition's window, a transition stalled, or the command that performs a deploy or a rollback failed ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **Not verified.** The run could not judge. Among the causes: the configuration was rejected, set-up broke, a chart could not be fetched, a `setup` command failed, the previous release never became ready, the install left nothing to watch, a workload or the probe's target has a form the tool cannot judge, the probe never started, the steady window was not clean, the probe gave no verdict for a window, a transition replaced no pod, or the run was interrupted. The table of reasons in [section 10 of the design](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report) is the full list.

Not verified fails the job, as fail does. It is reported apart from fail, as "could not test", so that nobody reads a broken test as downtime or a skipped test as a pass ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).

There is no failure budget: one failed request in a transition's window keeps a run from passing ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

A run passes only when all four hold ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)):

1. Every transition finished inside `limits.timeout`, and its command succeeded.
2. The probe reported no failure in the steady window or in a transition's window.
3. The probe kept to its contract and ran until the tool stopped it, and it produced observations in every window, with no silence longer than `limits.silence`.
4. Every transition replaced at least one pod.

`rollproof run` exits with 0 for pass, 1 for fail and 2 for not verified ([design, section 8, "The command line"](docs/specs/2026-11-13-rollproof-design.md#the-command-line)).

## What you need, and what it cannot test yet

The tool runs on Linux only in the first release: systems other than Linux are not in it ([design, section 15](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release)). It tests Deployments, and StatefulSets and DaemonSets that update by rolling. The built-in probe sends HTTP GET requests; anything else is a custom probe, which `docs/probe-contract.md` describes ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)).

To make the first run below you need:

- **Go 1.27**, to build the tool from its source, since nothing is released (`go.mod`).
- **A container engine**, Docker or nerdctl; the status above says where each has run, and that Podman is not promised. On a machine with Podman alone the tool picks Podman up the same way.
- **No `kind` of your own.** `kind` runs a Kubernetes cluster as containers on one machine ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose); `docs/how-it-works.md`, section 3), and the tool carries kind as a library, so the `kind` program is not needed ([design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design)).
- **One of the two drivers.** A driver is what performs the install, the deploy and the rollback. The Helm driver runs `helm`. The commands driver runs three commands of the caller's, named `install`, `deploy` and `rollback` ([design, section 7](docs/specs/2026-11-13-rollproof-design.md#7-the-deploy-contract)).
- **Helm, for the Helm driver.** The driver starts one `helm` process per transition, and the tool checks for `helm` on the `PATH` before it creates the cluster: without it, a run ends at once as not verified, with `could not test: helm is not on the PATH` (run on 2026-11-28). The suite runs it under Helm 3.22.1 and under Helm 4.3.2, and the project's records name no other version it has run under.
- **Whatever the commands driver's commands call**, when a run uses that driver: `kubectl`, for example.
- **A processor and a Kubernetes version to trust.** The project's records name amd64 alone; of the first release the design says, "The first release is built for amd64 and arm64, and its suite runs on amd64" ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The default node image gives Kubernetes v1.37.0; the suite also ran its first fixture on v1.34.11, and v1.36.4 and v1.35.8 are expected to work and not promised (`docs/proofs/README.md`, the row for point 9).
- **Memory and disk.** The design states no requirement for either. The suite's first fixture, which has the shape of the first run below, passed on GitHub's hosted runner, which GitHub documents as 2 CPUs and 8 GB for a private repository (`docs/proofs/p24-hosted-runner.md`, read and not run). On the machine of the first run the engine held kind's node image at 953.5 MB and the registry image at 67.6 MB (read from the engine's list on 2026-11-28).
- **Inotify limits.** kind documents one more need: with the kernel's inotify limits at a low default, pods in a cluster of several nodes fail with "too many open files", and the text for a failed set-up names those limits ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

It cannot be used, in the first release ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)):

- on a runner that is an unprivileged pod or container, or with a container engine on another machine;
- from a job that itself runs inside a container;
- for pods that no Deployment, StatefulSet or DaemonSet manages;
- with a deployer that begins its change later than the settle time after the transition looked finished, such as a controller that polls a Git repository.

[Section 15 of the design](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release) lists the rest of what is not in the first release.

## What a pass shows, and what it does not

A pass shows that, in a real Kubernetes control plane with real kubelets, the manifests, probes and shutdown behaviour of the workloads that the probe reaches kept the probe free of failures while their pods were replaced, in each transition that the report names ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)). In that sentence, "the probe" is rollproof's own client, and "probes" are the workload's.

A pass is necessary, not sufficient. Every pass lists what the run exercised and what it did not. The main limits ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)):

- **The test cluster is small.** It has a handful of Services, and its nodes stop sending new connections to a stopping pod within about a second. A production cluster can take longer, and an ingress controller or a cloud load balancer learns of the change on a path of its own. A pod that stops sooner than its real cluster stops routing to it refuses connections there and passes here.
- **The built-in probe opens a new connection for every request.** It sees a pod that takes traffic before it can serve, and a pod that stops while it is still routed to. It does not see a connection that a client kept open, or a request still in flight on a pod after new connections have moved away from it.
- **Nodes are containers on one machine.** There is no real network between them, no real node capacity and no cloud load balancer. The probe's load is too small to need the capacity that a rollout takes away.
- **The probe has one place.** It runs on one node of the cluster, which has no zone. Routing that depends on where a client is does not show.
- **A custom probe is the caller's.** The tool vouches that it ran and reported, and for nothing that it checks.

The figure of about a second is a reading of the cluster's settings; no run has timed it (`docs/how-it-works.md`, section 3). `docs/how-it-works.md` gives the nine lines of "not exercised" that end every pass, each with its reason, and says what to do after a fail.

## Before you run it

- **Where it may run.** The tool belongs only where everything the change brings is trusted, or on a runner that is thrown away after the job ([design, section 11](docs/specs/2026-11-13-rollproof-design.md#11-security)). The configuration's commands and the chart run with the job's power, its secrets included (design, section 11): do not run the tool on a pull request's code with the base repository's secrets.
- **The one secret.** The one secret the tool handles is a registry password ([design, section 8, "Secrets"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). `username` and `password` go into a credentials file that every node mounts; any pod that mounts that path of its node can therefore read it, so give credentials that can only read and expire soon. A registry password is masked as `***` in the console, in `result.json` and in the evidence folder, in its plain form, its JSON spellings (with and without HTML escaping), its Go-quoted spelling, and the base64 of `USERNAME:PASSWORD` (padded and not); nothing else is masked.
- **The evidence folder holds what you gave.** The evidence holds the chart's values and the probe's header values as they were given; only a registry password is masked. On GitHub, a step of the caller's uploads it; `docs/github-actions.md` shows the step. Keep the uploaded folder to yourself when those values are secret.

`docs/registries.md` has the rest on registries, mirrors, certificate authorities, credentials and proxies.

## First run

The first run uses the chart and the two images of the project's own test suite (`fixtures/chart`, `fixtures/service`; [design, section 12](docs/specs/2026-11-13-rollproof-design.md#12-how-the-project-tests-itself)), so that every command runs from a clone as it is. The service is built twice, with a different version in each image, so that the candidate is another image than the previous release. The run installs the previous release, deploys the candidate and rolls back.

From the root of a clone, with `docker` as the command of your container engine; with nerdctl, write `nerdctl build` in the place of `docker build`. The tool takes the engine that `KIND_EXPERIMENTAL_PROVIDER` names, or else the first of `docker`, `nerdctl` and `podman` that answers ([design, section 8, "The action"](docs/specs/2026-11-13-rollproof-design.md#the-action)). So on a machine with two engines, build the images with the one you want, and put `env KIND_EXPERIMENTAL_PROVIDER=docker` or `env KIND_EXPERIMENTAL_PROVIDER=nerdctl` before the last command, as that engine is:

```sh
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=previous" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:previous -f fixtures/service/Dockerfile bin
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=candidate" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:candidate -f fixtures/service/Dockerfile bin
./bin/rollproof run -f docs/examples/first-run.yaml
```

`bin/` is ignored by git, so nothing these commands build shows in `git status`. The last command reads `docs/examples/first-run.yaml`:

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

In it, `${images.NAME.digest}` and `${images.NAME.repository}` stand for the digest and the repository of an image under `images`, as the tool stored it in the run's registry, and `${env.NAME}` for an environment variable ([design, section 8, "Substitution"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The probe's URL names the namespace, `orders.orders.svc`, because a probe pod runs in a namespace of its own (`docs/probe-contract.md`, section 9).

For a service of your own the tool alone is enough, and it can be had without a clone: `env CGO_ENABLED=0 go install github.com/nzneit/rollproof/cmd/rollproof@main` puts `rollproof` in Go's bin folder (run on 2026-11-28, under bash and under fish). `@main` builds the tip of the default branch, which is not a release; a commit hash can stand in the place of `main`, and pins what is built.

The run creates a cluster of one control-plane node and three workers ([design, sections 8 and 9](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)), and removes the cluster at its end. It prints a report and ends with the folder of the results, which stays under the temporary directory, with the two `rollproof-fixture` images in the engine and `bin/` in the clone (run on 2026-11-28). This is the report of the run of 2026-11-28, with the path of the clone cut to `…`:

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

The eight failures of the install window all came within its first second, as the report shows: the last came 14.3 s before the steady window, in an install window that settled after 15.0 s. A cluster may need a moment before it routes to a Service that has just been created, and a failed check in that window is counted and not judged ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)). The report's "values: inline (image)" says where the release's values came from: here from the configuration itself, for the key `image`, and from no values file ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). In the table of windows, "after finish" counts the failures that fell in the settle time, "slowest" is the slowest check that passed, and "behind" the furthest that the probe ran behind its schedule ([design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report)).

The report goes on to list what the run exercised and what it did not, and its last line names the folder that holds `result.json` and an `evidence` folder. In the run of 2026-11-28, `result.json` held the verdict and whether the file was final. The tool writes the file a first time before the verdict exists, and writes it again when the verdict exists (`docs/how-it-works.md`, section 5). The file also held the reasons; each window with its checks and its failures; the install; each transition with the pods it replaced; the probe; the releases; the images; the settings; the tool's version; and the cluster's provider, Kubernetes version, node image and number of workers.

These commands ran on 2026-11-28 from a clone on a machine of 16 CPUs, with Go 1.27.3, rootless nerdctl 2.4.2 in the place of `docker`, and Helm 4.3.2 on the `PATH`. The last command, as it stands above, gave `pass` and exited with 0, in 2 min 18.2 s. All six commands also ran under fish, with Helm 3.22.1 on the `PATH` instead of 4.3.2, so that they hold in bash and in fish: 2 min 49 s together, and `pass` again. On GitHub's hosted runner with 2 CPUs, the suite's first fixture, which makes the same run from the same chart, images and probe, took 166.16 s under Helm 3.22.1 and 137.92 s under Helm 4.3.2 (`docs/proofs/p24-hosted-runner.md`).

`env KIND_EXPERIMENTAL_PROVIDER=nerdctl ./bin/rollproof run -f docs/examples/first-run.yaml`, the form for a machine with two engines, gave `pass` in 2 min 17.9 s on the same machine, which has nerdctl alone; on a machine with two engines it was not run. The run needs kind's node image and the registry image in the engine, and the engine pulls them ([design, sections 8 and 11](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)): `rollproof version` prints both references.

For a service of your own, name your chart under `deploy.helm`, list the image you built under `images`, and point the probe at an address that answers when the service can serve ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). An image that is already in a registry is not listed under `images`; an image archive file is, as `archive: PATH` ([design, section 9, "How the caller's image gets in"](docs/specs/2026-11-13-rollproof-design.md#how-the-callers-image-gets-in)). Within version 1 of the file, keys are only added, and a tool rejects a key it does not know ([design, section 8, "Version"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

## Ways to adopt it

These are suggestions, not a complete list. Each names the part of the tool that makes it possible.

- **On a laptop, before you push.** A run that a job has made can be made again with one command on a Linux laptop, from the same file ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). `--keep-cluster` leaves the cluster and its registry for debugging, and the next run replaces them ([design, section 9](docs/specs/2026-11-13-rollproof-design.md#9-cluster-images-and-enterprise-settings)).
- **As a job after the image build.** A repository's workflow builds its image, then runs the test with one step ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). On GitHub Actions that step is the action, once it is released. Until then a job with Go 1.27 can install the tool with the `go install` command above and run it with a step whose script is `exec rollproof run`; for that name to resolve, Go's bin folder has to be on the runner's `PATH`, which `go install` does not add. Inside the action, the step that starts the tool uses `exec` in the same way (`docs/github-actions.md`, section 2), and the action's test ran on GitHub on 2026-11-27 (`docs/proofs/p34-graduation-runs.md`). But no workflow that installs the tool with `go install` is in this repository, and none was run for this page.
- **As a gate before a deploy.** `rollproof run` exits with 0, 1 or 2, and not verified fails the job as fail does, so a broken test is not read as a pass ([design, sections 4 and 8](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **In a chart's repository.** Both releases name a chart, from a registry by version or from a path, and their own values ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)), so a change to a chart is tested before the chart's version is published.
- **Across Kubernetes versions.** One run is one Kubernetes version, and testing several is the caller's job matrix ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)); `cluster.node-image` names the image of the nodes ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).
- **For a service that is broken today.** A configuration that names no previous release gets a run that installs the candidate and restarts it under the probe ([design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does)).
- **With a probe of your own.** A custom probe is a container image that prints one JSON line per check; `docs/probe-contract.md` gives the contract.
- **Inside your own network.** An organization may fork the tool and run the fork inside its own network ([design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)). `registries` names mirrors and certificate authorities, and `rollproof version` prints the images to mirror ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

### The case the design is shaped for

A repository's workflow builds its image, then runs the test with one step; a developer reproduces that run on a Linux laptop with one command ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)). The design gives this configuration for that case:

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

There the previous release is a chart in an OCI registry, named by `oci://` and fetched by its version, and `as:` stores the built image under the repository that the chart's manifests name (`docs/registries.md`). That chart names the image's repository itself and is given only the digest; the fixture chart of the first run requires both (`fixtures/chart/values.yaml`). The previous release's image is already in its registry, so it is not listed under `images`. On the laptop, the same file runs with `env PREVIOUS_VERSION=1.4.2 rollproof run` ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)), once Go's bin folder is on the `PATH`: `go install` puts the binary there, in `GOBIN` if it is set and else in `$(go env GOPATH)/bin`, and does not change the `PATH` (`go help install`). With `rollproof` found that way, the command reads `rollproof.yaml` in the current folder unless `-f` names another file ([design, section 8, "The config file"](docs/specs/2026-11-13-rollproof-design.md#the-config-file)).

## On GitHub Actions

- **The action.** `action.yml` is a composite action with three inputs: `config`, the configuration file (default `rollproof.yaml`); `image`, the tool's image; and `out`, the results folder (default: a new folder under the runner's temporary directory).
- **From another repository.** It cannot yet be used from another repository: nothing is released, so the action carries no digest and `image` must name a reference with `@sha256:`. An action pulls its `image` by digest, and the digest is written into `action.yml` at a release; before the first release a caller must therefore name a reference that already carries one (`action.yml`). What a job can do until then is under [Ways to adopt it](#ways-to-adopt-it).
- **The calling step.** The step that calls the action must not carry `if: always()`: GitHub's runner does not cancel a running step whose condition still holds after a cancel, so the tool would not learn of it (read in the runner's source, not run).
- **A runner that holds the binary.** The tool writes the step's outputs and the job summary itself, with no help from the action (`docs/github-actions.md`, section 7). So a runner that already holds the binary needs no action: a step whose script is `exec rollproof run` gives the same outputs and the same summary, and the same caution about `if: always()` holds. Without `exec`, the step's shell gets GitHub's signals and the tool does not.
- **The upload step.** The action uploads nothing. A caller's job uploads the folder with a step of its own, which carries `if: always()` so that it runs after a fail, after a run that was not verified and after a cancel.

`docs/github-actions.md` shows that step, says what the two outputs mean, what a cancel or a time limit does to a run, and how the tool keeps its own output from being read as a workflow command.

## Where to read next

The design is the document the tool was built from, one long document with the reason for each rule. A new reader needs its [section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose), the purpose and the limits, its [section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does), what one run does, and its [section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report), the verdict and the report, first; the rest is reference and the reasons behind it.

How to read the citations: a bracketed "design, section N" is a link into the design. "Run" marks a statement that was executed, and "read" one that was taken from a source and not executed; a date is the day of the run or of the reading.

`docs/probe-contract.md`, `docs/github-actions.md`, `docs/registries.md` and `docs/testing.md` each say at its start which sections of the design it is written from: where a page and the design differ, the design wins.

| To learn | Read |
| --- | --- |
| One run part by part: what Kubernetes, the workload, Helm, kind and the probe each take care of; the nine things a pass does not exercise; what to do after a fail | [`docs/how-it-works.md`](docs/how-it-works.md) |
| How to read a report: its two tables, the pods at the first failure, the quickest stop, and `result.json` | [`docs/how-it-works.md`](docs/how-it-works.md#5-what-the-report-tells-you), section 5 |
| What a probe of your own must print | [`docs/probe-contract.md`](docs/probe-contract.md) |
| The configuration file: every key, its type, its default and the reason for it | [The design, section 8](docs/specs/2026-11-13-rollproof-design.md#the-config-file), "The config file" and "Defaults, and the reason for each" |
| The action, its outputs, cancels, the job summary and workflow commands | [`docs/github-actions.md`](docs/github-actions.md) |
| Registries, credentials, mirrors and what is masked | [`docs/registries.md`](docs/registries.md) |
| What a run writes, with the reason codes: the report, `result.json`, the evidence | [The design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report) |
| The suite, the mirror job, the workflows, the unit tests, the proofs and the plans | [`docs/testing.md`](docs/testing.md) |
| Security: what runs with the job's power, and what leaves the runner | [The design, section 11](docs/specs/2026-11-13-rollproof-design.md#11-security) |
| Why each choice was made, and what it rules out | [The design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design) |
| Everything else | [The design](docs/specs/2026-11-13-rollproof-design.md) |

## Project records

`rollproof` is a working name until the first release. It was checked for collisions on 2026-11-24 (`docs/proofs/p14-name.md`), and the maintainer ruled that it stays.

The project began as a folder in another repository, and was split out into this repository with its history on 2026-11-27 (`docs/proofs/p34-split-audit.md`). The documents under `docs/` cite commits by the hash they had in the repository the project left before the split of 2026-11-27; `docs/commit-map.md` gives, for each commit the split carried, that hash and the one it has here.

`docs/testing.md` says what the proofs under `docs/proofs/` and the plans under `docs/plans/` are.
