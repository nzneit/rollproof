# The first run

This page is for a reader who makes the first run on a machine of their own. It is also for a reader who must know what a runner has to hold.

## 1. Status

This page is written from these sections of `docs/specs/2026-11-13-rollproof-design.md`:

- section 1 ("Purpose")
- section 2 ("Decisions that shaped the design")
- section 4 ("What one run does")
- section 7 ("The deploy contract")
- section 8 ("Configuration and the action")
- section 9 ("Cluster, images and enterprise settings")
- section 10 ("Verdict and report")
- section 11 ("Security")
- section 12 ("How the project tests itself")

It is also written from the README at commit `cfd7e76`. Where the page and the design differ, the design wins. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.

## 2. What any run needs, on a laptop or on a runner

To make the first run below you need:

- **Go 1.27**, to build the tool from its source, since nothing is released (`go.mod`). The module names `go1.27.4` as its toolchain; the Go command takes it by itself when the machine has an older 1.27 (Run, 2026-11-29).
- **A container engine**, Docker or nerdctl. The design calls Docker the supported engine, and nerdctl expected to work and not promised (design, section 9).

  The status in the README says where each has run, and that Podman is not promised. On a machine with Podman alone, the tool finds Podman.

- **No `kind` of your own.** `kind` runs a Kubernetes cluster as containers on one machine (design, section 1; `docs/how-it-works.md`, section 3). The tool carries kind as a library. So the `kind` program is not needed (design, section 2).
- **One of the two drivers.** A driver is what performs the install, the deploy and the rollback. The Helm driver runs `helm`. The commands driver runs three commands of yours, named `install`, `deploy` and `rollback` (design, section 7).
- **Helm, for the Helm driver.** The driver starts one `helm` process per transition. The tool checks for `helm` on the `PATH` before it creates the cluster. Without `helm`, a run ends at once as not verified, with `could not test: helm is not on the PATH` (run on 2026-11-28).

  The suite runs under Helm 3.22.1 and under Helm 4.3.2. The project's records name no other version it has run under.

- **What your commands call.** When a run uses the commands driver, your commands can call other programs, `kubectl` for example. Those programs have to be on the runner (design, section 7).
- **A processor and a Kubernetes version to trust.** The project's records name amd64 alone. The design says: "The first release is built for amd64 and arm64, and its suite runs on amd64" (design, section 8).

  The default node image gives Kubernetes v1.37.0. The suite also ran its first fixture on v1.34.11. The versions v1.36.4 and v1.35.8 are expected to work and not promised (`docs/proofs/README.md`, the row for point 9).

- **Memory and disk.** The design does not say how much memory or disk a run needs. The suite's first fixture has the shape of the first run below. It passed on GitHub's hosted runner (`docs/proofs/p24-hosted-runner.md`, read and not run).

  GitHub's documentation gives that runner as 2 CPUs and 8 GB for a private repository (`docs/proofs/p24-hosted-runner.md`). On the machine of the first run, the engine held kind's node image at 953.5 MB. It held the registry image at 67.6 MB (read from the engine's list on 2026-11-28).

- **Inotify limits.** kind's documentation lists one more need (design, section 8). If the kernel's inotify limits are at their low default, pods in a cluster of several nodes fail with "too many open files". When set-up fails, the tool's message names those limits.

The run needs kind's node image and the registry image in the engine (design, sections 8 and 11). The engine pulls them. `rollproof version` prints both references.

## 3. The commands

The first run uses the chart and the two images of the project's test suite (`fixtures/chart`, `fixtures/service`; design, section 12). So every command runs from a clone as it is.

The commands build the service twice, with a different version in each image. So the candidate is another image than the previous release. The run installs the previous release, deploys the candidate and rolls back.

Run the commands from the root of a clone. The commands use `docker`. The first five need `go` and the engine's command on the `PATH`.

If your container engine is nerdctl, write `nerdctl build` in the place of `docker build`. The tool takes the engine that `KIND_EXPERIMENTAL_PROVIDER` names (design, section 8, "The action"). When the variable names none, the tool takes the first of `docker`, `nerdctl` and `podman` that answers.

If your machine has two engines, build the images with the engine that you want the tool to use. Then put `env KIND_EXPERIMENTAL_PROVIDER=docker` or `env KIND_EXPERIMENTAL_PROVIDER=nerdctl` before the last command, with the name of that engine.

The six commands do this. The first builds the tool into `bin/rollproof`. The next two build the image `rollproof-fixture:previous`.

The two after them build `rollproof-fixture:candidate`. The last runs the test with the Helm driver. For it, `helm` must be on the `PATH`.

That command took 2 min 18.2 s on the machine described in section 6 (run on 2026-11-28). The engine also pulls kind's node image and the registry image (design, sections 8 and 11).

```sh
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/rollproof ./cmd/rollproof
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=previous" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:previous -f fixtures/service/Dockerfile bin
env CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=candidate" -o bin/svc ./fixtures/service
docker build -t rollproof-fixture:candidate -f fixtures/service/Dockerfile bin
./bin/rollproof run -f docs/examples/first-run.yaml
```

git ignores `bin/`. So nothing these commands build shows in `git status`.

## 4. The report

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

The eight failures of the install window all came within its first second. The report shows when the last one came. The last failure came 14.3 s before the steady window.

The install window had settled after 15.0 s. A cluster may need a moment before it routes to a Service that has just been created. A failed check in that window is counted and not judged (design, section 4).

The report's "values: inline (image)" says where the release's values came from. Here they came from the configuration itself, for the key `image`, and from no values file (design, section 8).

Three columns of the table of windows need a word (design, section 10):

- "after finish" counts the failures that fell in the settle time.
- "slowest" is the slowest check that passed.
- "behind" is the furthest that the probe ran behind its schedule.

The report goes on to list what the run exercised and what it did not. Its last line names the folder that holds `result.json` and an `evidence` folder.

In the run of 2026-11-28, `result.json` held the verdict and whether the file was final. The tool writes the file a first time before the verdict exists. It writes the file again when the verdict exists (`docs/how-it-works.md`, section 5).

The file also held:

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

## 5. What stays on the machine

The run creates a cluster of one control-plane node and three workers (design, sections 8 and 9). It removes the cluster when the run ends. It prints a report, and its last line gives the folder of the results.

After the run, these things stay on the machine (run on 2026-11-28):

- the folder of the results, under the temporary directory;
- the two `rollproof-fixture` images, in the engine;
- kind's node image and the registry image, in the engine (design, sections 8 and 9);
- `bin/`, in the clone.

`--keep-cluster` leaves the cluster and its registry for debugging. The next run replaces them (design, section 9).

## 6. The times and the machines

The six commands of section 3 ran on 2026-11-28 from a clone on a machine of 16 CPUs. The machine had Go 1.27.3, rootless nerdctl 2.4.2 in the place of `docker`, and Helm 4.3.2 on the `PATH`. The last command, as it stands above, gave `pass` and exited with 0, in 2 min 18.2 s.

All six commands also ran under fish, with Helm 3.22.1 on the `PATH` instead of 4.3.2. So they run in bash and in fish. They took 2 min 49 s together, and gave `pass` again.

On GitHub's hosted runner with 2 CPUs, the suite's first fixture also ran. It took 166.16 s under Helm 3.22.1 and 137.92 s under Helm 4.3.2 (`docs/proofs/p24-hosted-runner.md`). That fixture makes the same run from the same chart, images and probe.

The form for a machine with two engines is `env KIND_EXPERIMENTAL_PROVIDER=nerdctl ./bin/rollproof run -f docs/examples/first-run.yaml`. On the same machine, which has nerdctl alone, it gave `pass` in 2 min 17.9 s. On a machine with two engines, it was not run.
