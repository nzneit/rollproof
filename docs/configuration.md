# The configuration file

This page is for a reader who writes `rollproof.yaml` for a service of their own.

## 1. Status

This page is written from these sections of `docs/specs/2026-11-13-rollproof-design.md`:

- section 4 ("What one run does")
- section 8 ("Configuration and the action")
- section 9 ("Cluster, images and enterprise settings")

It is also written from the README at commit `cfd7e76`. Where the page and the design differ, the design wins. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.

Section 8 of the design has every key, its type, its default and the reason for it.

## 2. The first run's file

The last command of the first run reads `docs/examples/first-run.yaml`:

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

The probe's URL gives the namespace, `orders.orders.svc`. The reason is that a probe pod runs in a namespace of its own (`docs/probe-contract.md`, section 9).

## 3. Substitution

In the file, `${images.NAME.digest}` and `${images.NAME.repository}` are the digest and the repository of an image under `images`. The tool stores each image in the run's registry and records its digest (design, section 9). `${env.NAME}` is an environment variable (design, section 8, "Substitution").

## 4. Images

This section says which images to list under `images`, and what `as:` does.

Do not list under `images` an image that is already in a registry. Do list an image archive file there, as `archive: PATH` (design, section 9, "How the caller's image gets in").

`as:` stores the built image under the repository that the chart's manifests name (`docs/registries.md`).

## 5. The file for a service of your own

For a service of your own, do three things to the file (design, section 8).

- Name your chart under `deploy.helm`.
- List the image you built under `images`.
- Give the probe an address that answers when the service can serve.

For this, the tool alone is enough, and you need no clone. This command puts `rollproof` in Go's bin folder. It ran on 2026-11-28, under bash and under fish: `env CGO_ENABLED=0 go install github.com/nzneit/rollproof/cmd/rollproof@main`.

`@main` builds the tip of the default branch, which is not a release. A commit hash can replace `main`, and it pins what is built.

Two ways to use such a file are these:

- **On a laptop, before you push.** If a job made a run, you can make the same run again with one command on a Linux laptop.
- **For a service that is broken today.** A configuration that names no previous release gets a run that installs the candidate and restarts it under the probe (design, section 4).

## 6. Where the file is read from, and its version

This section is on where `rollproof run` reads the file from, and on the file's version.

The command reads `rollproof.yaml` in the current folder unless `-f` names another file (design, section 8, "The config file").

Within version 1 of the file, keys are only added. A tool rejects a key that it does not know (design, section 8, "Version").
