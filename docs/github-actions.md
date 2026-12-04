# rollproof on GitHub Actions

This page is for a reader who will call the action, or the tool, from a GitHub Actions workflow. The README states the rules a caller must know before the first run; this page holds the rest.

## 1. Status

This page is written from section 8 ("The action"), section 10 ("What a run writes") and section 11 ("Security") of `docs/specs/2026-11-13-rollproof-design.md`, and from the README as it stood on 2026-11-27. The sentences that it received on 2026-12-04 come from the README at commit `cfd7e76`. Where the page and the design differ, the design wins.

The action's inputs and outputs, with their defaults, are `action.yml` at the root of this repository; sections 2 and 4 below say what each is for.

## 2. The action

`action.yml` is a composite action with three inputs: `config`, the configuration file (default `rollproof.yaml`); `image`, the tool's image; and `out`, the results folder (default: a new folder under the runner's temporary directory).

It checks that the runner is Linux, finds the container engine by the tool's own rule, pulls the tool's image by its digest, takes the binary out of it, and starts it with `exec`, in the workspace, so that a relative `config` or `out` is read from there.

`env:` on the action's step, or on the job or the workflow, reaches the tool; the action has no input for variables.

## 3. Using it from another repository

It cannot yet be used from another repository: nothing is released, so the action carries no digest and `image` must name a reference with `@sha256:`.

The digest is written into `action.yml` at a release. Before the first release of the tool, you must therefore name a reference that already carries one (`action.yml`).

Its own test builds the tool's image from `Dockerfile` and uses the action from this folder.

The action's test ran on GitHub on 2026-11-27 (`docs/proofs/p34-graduation-runs.md`).

Once it is released, a caller's job reads:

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

## 4. Outputs

Two outputs. `verdict` is `pass`, `fail` or `not-verified`, the verdict that decides the tool's exit code: 0, 1 or 2.

After a signal, as after a cancel, `verdict` is the verdict of the final `result.json`, and the tool ends by the signal instead, which a shell reports as status 130 for SIGINT and 143 for SIGTERM.

The tool writes `verdict` as `not-verified` as soon as it has its results folder, and again when the verdict exists, so a run that was killed in between leaves `not-verified`.

An empty `verdict` means that the action stopped before the tool started (for example, the runner is not Linux, it has no container engine, or the image could not be pulled) or that the tool could not open its results folder, or that the step's outputs file could not be written, which a warning on the console says: read it as not verified.

`out` is the folder that holds `result.json` and the evidence.

## 5. The results and the evidence

The action uploads nothing. The step above uploads the folder, with `if: always()` so that it runs after a fail, after a run that was not verified and after a cancel. The evidence holds the chart's values and the probe's header values as they were given; only a registry password is masked. Keep the uploaded folder to yourself when those values are secret.

## 6. Cancels and time limits

The step that calls the action must not carry `if: always()`: GitHub's runner does not cancel a running step whose condition still holds after a cancel, so the tool would not learn of it (read in the runner's source, not run).

A cancel, the job's time limit and a `timeout-minutes` on the step reach the tool as SIGINT; it then writes its final `result.json`, its outputs and its job summary and prints its report before anything else, because GitHub's SIGTERM ends it 7.5 s later, and leaves the cluster for the next run to remove.

## 7. A step without the action, the job summary and workflow commands

The tool writes the outputs and the job summary itself, when `GITHUB_ACTIONS` is `true`, each to the file that `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY` names.

So a runner that already holds the binary needs no action: a step whose script is `exec rollproof run` gives the same outputs and the same summary, and the same caution about `if: always()` holds.

Without `exec`, the step's shell gets GitHub's signals and the tool does not.

The job summary holds the console's report as Markdown, with every text from the cluster, the commands and the configuration inside code.

GitHub's runner reads a line that a step prints as a workflow command when it begins with `::` after its leading white space, or holds `##[` anywhere, so on GitHub Actions the tool's first line on standard output and on standard error is `::stop-commands::` and a token, and its last line on standard output, when it ends by itself, is `::`, the token and `::` again: no line in between, a pod's message included, is read as a command, and a script that ran the tool can use commands afterwards.

Two things are left open, because the runner reads the two streams apart: a line that the tool writes on standard error just before it ends may reach the runner after that last line, and is then read for commands, and after a run that ends at once, as a usage error does, the runner may read no command for the rest of the step.

The action's script stops commands the same way, with a token of its own, and never resumes them, so its step reads none and neither thing arises there.

## 8. Secrets

The configuration's commands and the chart run with the job's power, its secrets included (design, section 11): do not run the tool on a pull request's code with the base repository's secrets.

[Section 11 of the design](specs/2026-11-13-rollproof-design.md#11-security) ("Security") says what leaves the runner through the tool, and what the security review of 2026-11-25 found; its record is `docs/proofs/p13-security-review.md`.

## 9. A job without the action, and its run

- **As a job after the image build.** A repository's workflow builds its image, then runs the test with one step (design, section 8). On GitHub Actions that step is the action, once it is released. Until then, a job with Go 1.27 can install the tool with the `go install` command of `docs/configuration.md`, section 5.

  It can then run the tool with a step whose script is `exec rollproof run`. For that name to resolve, Go's bin folder has to be on the runner's `PATH`. `go install` does not add it.

The README shows a job of this kind in full, under [Use it in CI](../README.md#use-it-in-ci).

Run 47175441629 of the workflow "rollproof go install" (`.github/workflows/rollproof-go-install.yml`) ran on the default branch on 2026-12-03. It installed rollproof at commit `2bfde6f02f7876939d5097d538e06be230e38603`, on the runner image `ubuntu-24.04`, version 20261129.29.1. Its conclusion was `success`.

The workflow installs the tool with `go install` at the commit of its own run, with `GOBIN`. Its run step starts the tool with `exec` on the first run's file. A check step then runs `hack/actioncheck` on that step's outputs, its results folder and its job summary.

The check step exited with 0, so every check of `actioncheck` held. `actioncheck` prints a line only for a fault, so it printed nothing.

The run shows the following:

- `setup-go` gives Go 1.27.
- `go install` at a commit, with `GOBIN`, puts the binary where the run step starts it.
- A plain step with `exec` gives the verdict, the outputs and the job summary on that runner, with its own Helm and container engine.
- The condition on the upload step holds.

The run does not show the following:

- It does not show a chart from a registry.
- It does not show an image under `as:`.
- It does not show a variable from the environment.
- It does not show the file's default name.
- It does not show any step of a caller's own.
