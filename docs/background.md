# Why rollproof exists

This page is for a reader who weighs the tool and asks why it exists.

## 1. Status

This page is written from section 3 ("Background") of `docs/specs/2026-11-13-rollproof-design.md`.

It is also written from the README at commit `cfd7e76`. Where the page and the design differ, the design wins. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.

## 2. What two experiments measured

Two experiments on 2026-11-12 replaced the pods of a small Go HTTP service under load in a kind cluster. One ran on a workstation, and one ran in 160 jobs on GitHub-hosted runners. The design takes these results from them (design, section 3).

In them, a variant is one configuration of the service and of its cluster that an experiment tried (design, section 3).

These are the results:

- **The gate needs two signals.** A run passed only when no request failed and `kubectl rollout status` exited 0. A variant with no node free for the extra pod failed no request. Its rollout stalled, and only the exit code showed it.
- **The client decides what is caught.** A client that opened a new connection per request saw failed requests in every run of every variant that fails requests. A client that kept connections alive passed a service with no readiness probe in 15 of 15 runs.
- **Failures continue after the rollout reports done.** For the variants that failed, about half or more of the failed requests began after `kubectl rollout status` had returned. That command does not wait for old pods to finish terminating.

  For some variants, the process exits as soon as it is told to stop. In those variants, requests on new connections kept timing out until the load ended. This continued for up to about 40 s after the rollout had finished.

## 3. Prior art

A web search on 2026-11-13 found no reusable tool, action or workflow that tests whether a deploy or a rollback causes downtime. It found four small demonstration repositories that run the same test once for their own sample application. It also found Helm's chart-testing, whose upgrade test runs `helm test` after an upgrade and sends no traffic during it.

The search has gaps that its report lists. The verdict is the absence of a finding (design, section 3).

## 4. The name

`rollproof` is a working name until the first release. It was checked for collisions on 2026-11-24 (`docs/proofs/p14-name.md`), and the maintainer ruled that it stays.

The name check of 2026-11-24 found one repository for this purpose that the search had not: `ch0992/rollout-proof`. Its README describes one Go binary that waits for a Deployment's new revision while an HTTP probe checks the Service. The repository was created on 2026-08-18 and has no release.

The maintainer ruled that day that it changes neither the design nor the name (design, section 3; `docs/proofs/p14-name.md`).
