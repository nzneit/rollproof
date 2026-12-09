# rollproof

It tests, in a CI job or on a laptop, whether deploying a new version of a Kubernetes workload, and rolling it back, causes downtime. It is one command-line tool, with a thin GitHub Action around it that does little more than start the tool. It is for any team that deploys to Kubernetes.

> **Pre-release.** Nothing is released. The tool builds from its source and runs today. The action cannot yet be used from another repository.
>
> For CI today, read [Use it in CI](#use-it-in-ci).

**Contents**

- [Try it on your machine](#try-it-on-your-machine)
- [Use it in CI](#use-it-in-ci)
- [Configure it for your service](#configure-it-for-your-service)
- [Other ways to use it](#other-ways-to-use-it)
- [How a run works](#how-a-run-works)
- [Verdicts and exit codes](#verdicts-and-exit-codes)
- [Requirements and limits](#requirements-and-limits)
- [What a pass shows](#what-a-pass-shows)
- [Security](#security)
- [Documentation](#documentation)
- [Status](#status)

## Try it on your machine

The tool runs on Linux only in the first release of the tool. Systems other than Linux are not in it.

To make the first run below you need:

- **Go 1.27**, to build the tool from its source, since nothing is released (`go.mod`).
- **A container engine**, Docker or nerdctl.
- **Helm, for the Helm driver.** The driver starts one `helm` process per transition.

Run the commands from the root of a clone. The commands use `docker`.

```sh
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=previous" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:previous -f fixtures/service/Dockerfile bin
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=candidate" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:candidate -f fixtures/service/Dockerfile bin
./bin/rollproof run -f docs/examples/first-run.yaml
```

If your container engine is nerdctl, write `nerdctl build` in the place of `docker build`.

This is the table of windows of the report of the run of 2026-11-28:

```text
window     length   checks   failed   after finish   slowest   behind   result
steady     10.0 s    2,000        0              -     23 ms     2 ms   pass
deploy     26.3 s    5,200        0              0     23 ms     2 ms   pass
rollback   26.0 s    5,139        0              0     23 ms     2 ms   pass
```

Three columns of the table of windows need a word:

- "after finish" counts the failures that fell in the settle time.
- "slowest" is the slowest check that passed.
- "behind" is the furthest that the probe ran behind its schedule.

The last command took 2 min 18.2 s on a machine of 16 CPUs with rootless nerdctl (run on 2026-11-28).

More: [`docs/first-run.md`](docs/first-run.md), [`docs/configuration.md`](docs/configuration.md). Sources: [design, section 15](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release).

## Use it in CI

To use it in CI, add a `rollproof.yaml` and the job below to your repository.

<!-- At the first release, this job and the job under "From the first release" change places. See the tool's design, section 14, point 34, and docs/plans/2026-12-03-readme-landing-page/README.md, "What this plan does, and what it leaves". -->

```yaml
jobs:
  rollproof:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - run: docker build -t orders:candidate .
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.27"
      - run: go install github.com/nzneit/rollproof/cmd/rollproof@2bfde6f02f7876939d5097d538e06be230e38603
        env:
          CGO_ENABLED: "0"
          GOBIN: ${{ runner.temp }}/bin
      - id: rollproof
        run: exec "$RUNNER_TEMP/bin/rollproof" run
        env:
          PREVIOUS_VERSION: 1.4.2
      - if: always() && steps.rollproof.outputs.out != ''
        uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
        with:
          name: rollproof-results
          path: ${{ steps.rollproof.outputs.out }}
```

Notes on the job:

- **`GOBIN` names where the binary goes**, and the run step starts the binary by its path. So the job does not depend on the runner's `PATH`.
- **The checkout keeps no token in the clone.** The chart and the commands of a run could read a token that stays there. Every checkout in this repository's workflows sets the same.
- **Each pin of an action is real**, as of the run below. It is the pin that this repository's workflows carried for that action on that day, with its version in the comment.
- **The pins are dated.** Dependabot changes the workflows' pins each week, and the README's pins do not follow.
- **The commit is real too.** It is the commit of rollproof that the run below installed, a commit of the default branch.
- **The runner is named.** The job needs the Helm and the container engine of that runner image.
- **The names agree with the configuration.** `orders:candidate` and `PREVIOUS_VERSION` are those of the `rollproof.yaml` in [Configure it for your service](#configure-it-for-your-service).

On 2026-12-03, the workflow `rollproof-go-install.yml` ran four steps of this job on GitHub's hosted runner (`docs/github-actions.md`, section 9; run 47175441629):

- the set-up of Go
- the install
- the start of the tool
- the upload

The run used the project's own fixture. The step that builds the image and the `rollproof.yaml` are your own, and no run has tried them. [Configure it for your service](#configure-it-for-your-service) says how to write that file.

Four rules hold for this job:

- Start the tool with `exec`. The step that starts the tool must not carry `if: always()`.
- Your job uploads the folder with a step of its own. That step carries `if: always()`. So it runs after a fail, after a run that was not verified and after a cancel.
- Do not run the tool on a pull request's code with the base repository's secrets.
- Use a Linux runner. The tool cannot run from a job that itself runs inside a container. It also cannot run on a runner that is an unprivileged pod or container, or with a container engine on another machine.

On another CI system, the tool still writes `result.json`, the console report and the evidence folder, but no step outputs and no job summary.

For what the runner must hold, read [Requirements and limits](#requirements-and-limits).

### From the first release

The action cannot yet be used from another repository: nothing is released, so it carries no digest and `image` must name a reference with `@sha256:`.

The job below cannot be used yet. From the first release, a caller's job reads like this, and each `COMMIT` stays a placeholder.

```yaml
- run: docker build -t orders:candidate .
- id: rollproof
  uses: nzneit/rollproof@COMMIT
  env:
    PREVIOUS_VERSION: 1.4.2
- if: always() && steps.rollproof.outputs.out != ''
  uses: actions/upload-artifact@COMMIT
  with:
    name: rollproof-results
    path: ${{ steps.rollproof.outputs.out }}
```

More: [`docs/first-run.md`](docs/first-run.md), [`docs/github-actions.md`](docs/github-actions.md). Sources: [design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose).

## Configure it for your service

A repository's workflow builds its image, then runs the test with one step. A developer reproduces that run on a Linux laptop with one command. The design gives this configuration for that case:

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

There the previous release is a chart in an OCI registry, named by `oci://` and fetched by its version. `as:` stores the built image under the repository that the chart's manifests name (`docs/registries.md`).

That chart names the image's repository itself and is given only the digest. The fixture chart of the first run requires both (`fixtures/chart/values.yaml`). The previous release's image is already in its registry, so do not list it under `images`.

For a service of your own, do three things to the file.

- Name your chart under `deploy.helm`.
- List the image you built under `images`.
- Give the probe an address that answers when the service can serve.

On the laptop, the same file runs with `env PREVIOUS_VERSION=1.4.2 rollproof run`. This needs Go's bin folder on the `PATH`.

`go install` puts the binary there, in `GOBIN` if it is set and else in `$(go env GOPATH)/bin`. It does not change the `PATH` (`go help install`). The command reads `rollproof.yaml` in the current folder unless `-f` names another file.

More: [`docs/configuration.md`](docs/configuration.md). Sources: [design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action).

## Other ways to use it

These are suggestions, not a complete list. Each names the part of the tool that makes that way possible.

- **On a laptop, before you push.** You can make a job's run again with one command on a Linux laptop. You use the same file. `--keep-cluster` leaves the cluster and its registry for debugging.
- **As a gate before a deploy.** `rollproof run` exits with 0, 1 or 2. Not verified fails the job as fail does. So a broken test is not read as a pass.
- **In a chart's repository.** Both releases name a chart, from a registry by version or from a path. Both also name their own values. So a change to a chart is tested before the chart's version is published.
- **Across Kubernetes versions.** One run is one Kubernetes version. Testing several versions is your job matrix. `cluster.node-image` names the image of the nodes.
- **For a service that is broken today.** With no previous release, a run installs the candidate and restarts it under the probe.
- **With a probe of your own.** A custom probe is a container image that prints one JSON line per check. For a system that consumes messages, [`docs/message-systems.md`](docs/message-systems.md) has a core and two examples to start from.
- **Inside your own network.** An organization may fork the tool and run the fork inside its own network. `registries` names mirrors and certificate authorities, and `rollproof version` prints the images to mirror.

More: [`docs/configuration.md`](docs/configuration.md), [`docs/first-run.md`](docs/first-run.md). Sources: [design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action); [design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does); [design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose).

## How a run works

The diagram shows one run, from the set-up to the verdict.

```text
set up     cluster, namespaces, registry, images, charts, setup commands
install    previous release, wait until ready
probe on   : install window | steady | deploy and settle | roll back and settle |
              failures      | failures judged from here on                      |
              counted, not judged
verdict    report, evidence, exit code
```

| Term | Meaning |
| --- | --- |
| A transition | A deploy, a rollback or a restart. |
| A window | One of the spans of a run. A run has an install window, a steady window and one window for each transition, with no gap between them. Each window is judged apart from the others. The settle time after a transition is part of its window. |
| The probe | rollproof's own client, not one of the workload's probes. It sends requests to the workload during the run (`docs/probe-contract.md`, section 2). |
| The candidate | The release under test, the one that is deployed. |
| The evidence | The folder of what a run kept as the run went. It holds the probe's raw lines, pod events and logs, and the commands with their output. |

Why the tool exists:

In the experiments of 2026-11-12, for the variants that failed, about half or more of the failed requests began after `kubectl rollout status` had returned.

A web search on 2026-11-13 found no reusable tool, action or workflow that tests whether a deploy or a rollback causes downtime.

More: [`docs/background.md`](docs/background.md), [`docs/how-it-works.md`](docs/how-it-works.md). Sources: [design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design); [design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action); [design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does); [design, section 4, "Windows"](docs/specs/2026-11-13-rollproof-design.md#windows); [design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report); [design, section 10, "What a run writes"](docs/specs/2026-11-13-rollproof-design.md#what-a-run-writes).

## Verdicts and exit codes

| Verdict | Exit code | Meaning |
| --- | --- | --- |
| Pass | 0 | The four conditions below are all true. |
| Fail | 1 | One of the following happened: downtime was seen in a transition's window, a transition stalled, or the command that performs a deploy or a rollback failed. |
| Not verified | 2 | The run could not judge. |

`rollproof run` exits with 0 for pass, 1 for fail and 2 for not verified. Not verified fails the job, as fail does.

A run passes only when all four conditions are true:

1. Every transition finished inside `limits.timeout`, and its command succeeded.
2. The probe reported no failure in the steady window or in a transition's window.
3. The probe kept to its contract and ran until the tool stopped it. It produced observations in every window, with no silence longer than `limits.silence`.
4. Every transition replaced at least one pod.

There is no failure budget. One failed request in a transition's window keeps a run from passing ([design, section 8](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action)).

For how to read a report, read [`docs/how-it-works.md`, section 5](docs/how-it-works.md#5-what-the-report-tells-you). For what to do after a fail, read [section 7 of that page](docs/how-it-works.md#7-what-to-do-after-a-fail).

More: [`docs/how-it-works.md`](docs/how-it-works.md). Sources: [design, section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does); [design, section 8, "The command line"](docs/specs/2026-11-13-rollproof-design.md#the-command-line).

## Requirements and limits

The tool tests Deployments, and StatefulSets and DaemonSets that update by rolling. The built-in probe sends HTTP GET requests. Anything else is a custom probe, which `docs/probe-contract.md` describes.

The page [`docs/message-systems.md`](docs/message-systems.md) shows a custom probe for a system that consumes messages.

What a run needs, in short:

- The tool carries kind as a library. So the `kind` program is not needed.
- A run needs one of the two drivers, which perform the install, the deploy and the rollback. The Helm driver runs `helm`. The commands driver runs three commands of yours, named `install`, `deploy` and `rollback`.
- When a run uses the commands driver, the programs that your commands call have to be on the runner.
- For the processor, the project's records name amd64 alone. The default node image gives Kubernetes v1.37.0.
- The design does not say how much memory or disk a run needs.
- If the kernel's inotify limits are at their low default, pods in a cluster of several nodes fail with "too many open files".

The tool cannot be used, in its first release:

- on a runner that is an unprivileged pod or container, or with a container engine on another machine;
- from a job that itself runs inside a container;
- for pods that no Deployment, StatefulSet or DaemonSet manages;
- with a change that begins later than the settle time after the transition looked finished. A controller that polls a Git repository can make such a change.

[Section 15 of the design](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release) lists the rest of what is not in the first release of the tool.

More: [`docs/first-run.md`](docs/first-run.md). Sources: [design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose).

## What a pass shows

A pass shows the following, in each transition that the report names. In the test cluster, the workloads that the probe reaches kept the probe free of failures while their pods were replaced.

A pass is necessary. It is not sufficient. The main limits:

- **The test cluster is small.**
- **The built-in probe opens a new connection for every request.**
- **Nodes are containers on one machine.**
- **The probe has one place.**
- **A custom probe is your own.**

More: [`docs/how-it-works.md`](docs/how-it-works.md). Sources: [design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose).

## Security

Three rules hold before you run the tool:

- **Where the tool may run.** The change under test is what the configuration brings. Its parts are the commands, the chart and its hooks, the images and a custom probe. Run the tool only where all of it is trusted, or on a runner that is thrown away after the job.
- **The one secret.** The one secret the tool handles is a registry password. Give credentials that can only read and expire soon. A registry password is masked as `***` in the console, in `result.json` and in the evidence folder.
- **The evidence folder.** The evidence holds the chart's values and the probe's header values as they were given; only a registry password is masked. On GitHub, your job uploads it with a step of its own. Keep the uploaded folder to yourself when those values are secret.

More: [`docs/github-actions.md`](docs/github-actions.md), [`docs/registries.md`](docs/registries.md). Sources: [design, section 11](docs/specs/2026-11-13-rollproof-design.md#11-security); [design, section 8, "Secrets"](docs/specs/2026-11-13-rollproof-design.md#8-configuration-and-the-action).

## Documentation

| To learn | Read |
| --- | --- |
| What any run needs, the commands, the whole report, and the times and the machines | [`docs/first-run.md`](docs/first-run.md) |
| How to write `rollproof.yaml` for a service of your own | [`docs/configuration.md`](docs/configuration.md) |
| One run part by part: what Kubernetes, the workload, Helm, kind and the probe each take care of; the nine things a pass does not exercise; what to do after a fail | [`docs/how-it-works.md`](docs/how-it-works.md) |
| How to read a report: its two tables, the pods at the first failure, the quickest stop, and `result.json` | [`docs/how-it-works.md`](docs/how-it-works.md#5-what-the-report-tells-you), section 5 |
| What a probe of your own must print | [`docs/probe-contract.md`](docs/probe-contract.md) |
| How to probe a system that consumes messages, with two examples | [`docs/message-systems.md`](docs/message-systems.md) |
| The configuration file: every key, its type, its default and the reason for it | [The design, section 8](docs/specs/2026-11-13-rollproof-design.md#the-config-file), "The config file" and "Defaults, and the reason for each" |
| The action, its outputs, cancels, the job summary and workflow commands | [`docs/github-actions.md`](docs/github-actions.md) |
| Registries, credentials, mirrors and what is masked | [`docs/registries.md`](docs/registries.md) |
| What a run writes, with the reason codes: the report, `result.json`, the evidence | [The design, section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report) |
| The suite, the mirror job, the workflows, the quality floor, the unit tests, the proofs and the plans | [`docs/testing.md`](docs/testing.md) |
| Security: what runs with the job's power, and what leaves the runner | [The design, section 11](docs/specs/2026-11-13-rollproof-design.md#11-security) |
| Why each choice was made, and what it rules out | [The design, section 2](docs/specs/2026-11-13-rollproof-design.md#2-decisions-that-shaped-the-design) |
| Why the tool exists, the prior art and the check of the name | [`docs/background.md`](docs/background.md) |
| Everything else | [The design](docs/specs/2026-11-13-rollproof-design.md) |

The design is the document the tool was built from. It is one long document, with the reason for each rule. A new reader needs three sections first:

- [Section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose), the purpose and the limits;
- [section 4](docs/specs/2026-11-13-rollproof-design.md#4-what-one-run-does), what one run does;
- [section 10](docs/specs/2026-11-13-rollproof-design.md#10-verdict-and-report), the verdict and the report.

The rest is reference, and the reasons behind those three sections.

Each of `docs/probe-contract.md`, `docs/github-actions.md`, `docs/registries.md`, `docs/testing.md`, `docs/first-run.md`, `docs/configuration.md` and `docs/background.md` says at its start which sections of the design it is written from.

Where the README and a page differ, the page wins; where a page and the design differ, the design wins.

How to read the citations: a bracketed "design, section N" is a link into the design. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.

The project began as a folder in another repository, and was split into this repository with its history on 2026-11-27 (`docs/proofs/p34-split-audit.md`). The documents under `docs/` cite commits by the hash each had in the repository before the split of 2026-11-27. `docs/commit-map.md` gives, for each commit the split carried, that hash and the hash it has here.

## Status

Nothing is released; the design is docs/specs/2026-11-13-rollproof-design.md. The first release, with its image and binaries, is to be made from this repository. "Documentation" says which parts of the design to read first.

Put plainly: on Docker, on GitHub's hosted runners, the whole suite has run, under both Helm majors. The whole suite has also run on rootless nerdctl, on one workstation. The record in full:

- The whole suite has run on rootless nerdctl.
- On Docker, on GitHub's hosted runners, the `cluster` tests of five packages, the mirror job and the action's own test have run (`docs/proofs/p24-hosted-runner.md`, `docs/proofs/p32-step6-workflows.md`, `docs/proofs/p34-graduation-runs.md`).

What works now, on Linux. `rollproof run`:

- creates its own kind cluster
- deploys through Helm, with or without a previous release (a run with none tests a restart), or through the commands driver
- runs the `setup` commands
- judges with the built-in HTTP probe or with a custom probe that `docs/probe-contract.md` describes
- takes images from the engine or from an archive
- writes `result.json`, the console report and the evidence folder, and, on GitHub Actions, the step's outputs and its job summary

Podman is not promised: one test has run through it. A release promises what the suite ran on.

`rollproof` is a working name until the first release.

rollproof is public, open-source work under the Apache-2.0 licence, and the licence is in `LICENSE`.

More: [`docs/testing.md`](docs/testing.md), [`docs/background.md`](docs/background.md). Sources: [design, section 1](docs/specs/2026-11-13-rollproof-design.md#1-purpose); [design, section 13](docs/specs/2026-11-13-rollproof-design.md#13-layout-incubation-and-graduation); [design, section 12](docs/specs/2026-11-13-rollproof-design.md#12-how-the-project-tests-itself).
