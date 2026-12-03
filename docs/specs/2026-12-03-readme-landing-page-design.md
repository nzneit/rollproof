# The README as a landing page: design

Date: 2026-12-03.

Status: the maintainer agreed this design section by section, in conversation with an AI session
on a Fable model, on 2026-12-03. This written form waits for the maintainer's review. Nothing is
built from it yet. A plan follows the review, under `docs/plans/2026-12-03-readme-landing-page/`.

## 1. Purpose

The maintainer watched an engineer scan the README for how to adopt rollproof in CI. The engineer
struggled to find it. This design reorganizes the README for a busy engineer, who scans a page
before reading any of it.

The work succeeds when all three hold:

- A reader who lands on the page on GitHub finds the CI path within a screen or two.
- The reader can tell what works today from what waits for the first release.
- Every claim of today's README is still in the repository.

## 2. What was found

The figures are of `README.md` at commit `cfd7e76`, counted on 2026-12-03.

- **The page is long.** It has 5,899 words. "First run" alone has 1,414. One paragraph has 469.
- **The CI content is in six places.** They are "What you need", "Before you run it", the end of
  "First run", one item of "Ways to adopt it", "On GitHub Actions" and `docs/github-actions.md`.
  The README holds no workflow. The only one is in section 3 of `docs/github-actions.md`.
- **The table of contents is hard to use.** It is one run-in line under two dense paragraphs. Its
  headings name topics, as "Ways to adopt it" does, and not tasks.
- **The citations are dense.** The page has 78 links to the design. Nearly every sentence ends
  with one.
- **Nothing is released.** The action cannot be used from another repository yet. The CI path
  that works today installs the tool with `go install` and starts it with `exec rollproof run`.
  The README describes that job in prose and says that no such workflow was run.
- **The earlier rewrite set rules.** Pull request #4 kept every sentence of the README before it.
  It held sentences to 25 words, and to 20 in the first run. Each new sentence named its source.

## 3. Decisions

The maintainer made three choices on 2026-12-03, each from the options named here.

1. **Claims are kept. Placement and citation form are free.** Every claim stays in the
   repository. A sentence may move to a page under `docs/`. The README may cite once for each
   section. Not chosen: to keep every sentence and its inline citation in the README, which leaves
   only reordering. Also not chosen: to let the README drop claims.
2. **The CI section leads with today's job, and that job is verified.** The README shows a job
   that a reader can paste. A workflow in this repository runs the same steps, so the README can
   mark the job "run". Not chosen: the same job marked "not run". Also not chosen for now: to
   lead with the action. Section 11 records that choice as the follow-up at the first release.
3. **The README becomes a landing page.** It is ordered by what a reader wants to do, and the
   detail moves to pages under `docs/`. Not chosen: to restructure one long page in place, which
   leaves the CI section several screens down. Also not chosen: a hub of about 400 words, which
   puts the CI job one click away from the landing page.

## 4. The README

The README shrinks from 5,899 words to about 1,300.

### The top of the page

About 20 lines stand before the first section:

```markdown
# rollproof

Tests whether deploying a new version of a Kubernetes workload, and rolling it
back, causes downtime. It runs in a CI job or on a Linux laptop, in a kind
cluster that it creates and removes.

> **Pre-release.** Nothing is released yet. The tool builds from source and runs
> today. The GitHub Action works from the first release. See [Status](#status).

**Contents**

- [Try it on your machine](#try-it-on-your-machine)
- [Use it in CI](#use-it-in-ci)
- [Configure it for your service](#configure-it-for-your-service)
- (one item for each section of the table below)
```

The words of the summary and of the note are the plan's to settle, from today's sentences.

### The sections

In this order:

| Section | What stays in the README | Rough size |
| --- | --- | --- |
| Try it on your machine | Four prerequisites, the six commands, the table of windows from the report, how long the run took | 35 lines |
| Use it in CI | Today's job, the rules a caller must know, the action's job labelled "from the first release" | 45 lines |
| Configure it for your service | The `rollproof.yaml` of the case the design is shaped for, and the three things to change | 25 lines |
| Other ways to use it | Six recipes of one line each: a chart's repository, a matrix of Kubernetes versions, a run with no previous release, a probe of your own, your own network, a gate before a deploy | 8 lines |
| How a run works | The diagram, the five terms as a small table, two sentences on why the tool exists | 20 lines |
| Verdicts and exit codes | A table of verdict, exit code and meaning; the four conditions of a pass; the sentence that there is no failure budget | 15 lines |
| Requirements and limits | Two short lists: what the tool needs, and where it cannot run | 15 lines |
| What a pass shows | Three sentences, and the five main limits in one line each | 10 lines |
| Security | Three rules: where the tool may run, the one secret, the evidence folder | 8 lines |
| Documentation | The table "to learn, read" | 12 lines |
| Status | What has run and where, the working name, the licence | 8 lines |

The sizes are guides. No check holds the README to them.

### Choices

- **Headings name tasks.** "Use it in CI" replaces "Ways to adopt it" and "On GitHub Actions".
  The two merge into that one section.
- **The local run comes before CI.** It is one block of commands, so the CI section still begins
  on the second screen.
- **The status note is a plain blockquote.** GitHub's `[!NOTE]` form shows as literal text on
  other renderers.
- **The contents are a list of links** under the status note. The list replaces the run-in line
  "On this page".
- **Each section ends with one line, "More and sources:"**, which links the page that holds the
  section's detail (section 7).

## 5. "Use it in CI"

### What the section holds

In this order:

1. One sentence: the reader adds a `rollproof.yaml` and one job to the repository.
2. Today's job, as below, with the date and the place of its run.
3. The rules a caller must know, as a list:
   - Start the tool with `exec`. Do not put `if: always()` on that step.
   - Put `if: always()` on the upload step. The tool uploads nothing itself.
   - Do not run the tool on a pull request's code with the base repository's secrets.
   - Use a Linux runner. Do not use a job that itself runs inside a container.
4. One line that points to "Requirements and limits" for what the runner must hold.
5. Under "From the first release", the action's job that section 3 of `docs/github-actions.md`
   shows today, labelled as not usable yet.
6. The line "More and sources:", which links `docs/github-actions.md`. That page receives the
   rest of the detail.

### Today's job

```yaml
steps:
  - uses: actions/checkout@<hash> # v7.0.1
  - run: docker build -t orders:candidate .
  - uses: actions/setup-go@<hash> # v7.1.0
    with:
      go-version: "1.27"
  - run: go install github.com/nzneit/rollproof/cmd/rollproof@<commit>
    env:
      CGO_ENABLED: "0"
      GOBIN: ${{ runner.temp }}/bin
  - id: rollproof
    run: exec "$RUNNER_TEMP/bin/rollproof" run
    env:
      PREVIOUS_VERSION: 1.4.2
  - if: always() && steps.rollproof.outputs.out != ''
    uses: actions/upload-artifact@<hash> # v7.0.2
    with:
      name: rollproof-results
      path: ${{ steps.rollproof.outputs.out }}
```

- **`GOBIN` names where the binary goes.** The run step starts the binary by its path. So the
  job does not need Go's bin folder on the runner's `PATH`, which `go install` does not add.
- **Each `<hash>` is a real pin.** It is the pin that this repository's workflows carry for that
  action on the day of the run, with its version in the comment.
- **`<commit>` is real too.** It is the commit of rollproof that the verifying run installed. It
  must be a commit that stays reachable from the default branch.
- **The names agree with the configuration.** `orders:candidate` and `PREVIOUS_VERSION` are those
  of the `rollproof.yaml` in "Configure it for your service".

A reader can therefore paste the block as it stands.

### The verifying workflow

- **File.** `.github/workflows/rollproof-go-install.yml`.
- **Trigger.** By hand only, as the action's own test starts.
- **Runner.** `ubuntu-24.04`, the runner of the action's own test.
- **Steps.** The set-up of Go, the install, the run and the upload are those of the README's
  block. The run reads `docs/examples/first-run.yaml`.
- **What it installs.** The commit of its own run, through `go install` and not from the
  checkout. So it takes the path that a caller takes.
- **Where it differs from the block.** It builds the two images of the fixture, where a caller
  builds an image of their own. It names the configuration with `-f`, names its own commit, and
  sets no `PREVIOUS_VERSION`. The README claims "run" for the other steps only, and says so.
- **What it checks.** A step after the run calls `hack/actioncheck`, as the action's own test
  does. The verdict output must be `pass`. The output `out` must not be empty. That folder must
  hold a final `result.json` with the same verdict, and the job summary must name the folder.
- **Where the run is recorded.** The README carries one dated sentence. `docs/github-actions.md`
  carries the details. `docs/testing.md`, section 4, gains a line for the workflow. No record is
  added under `docs/proofs/`, because the run settles no open point of the tool's design.

### The order of the work

GitHub starts a workflow by hand only when its file is on the default branch. So the workflow
lands first, in a pull request of its own. It is then run once. The pull request for the README
follows, and it cites that run. The README never claims a run that has not happened.

If the README's block changes while the second pull request is written, the workflow changes
with it in that pull request, and it is run again on that branch.

## 6. Where the content goes

### New pages

Each new page has the form of the pages that exist. It says at its start who it is for. Its
first section names the sections of the tool's design that it is written from, and says that the
design wins where they differ.

- **`docs/first-run.md`** is the local run in full: what a reader needs, the commands, the whole
  report with its explanation, what stays on the machine, and the times.
- **`docs/configuration.md`** is for a reader who writes `rollproof.yaml` for a service of their
  own. It is made from the README's sentences on substitution, images, paths and the version
  rule. It points to section 8 of the tool's design for every key. It is not a new reference.
- **`docs/background.md`** holds why the tool exists, the prior art, the check of the name and
  the project's records.

### The map

| README today | Its short form stays under | Its detail goes to |
| --- | --- | --- |
| The summary and "Five words" | The top of the page; the table of terms in "How a run works" | `docs/how-it-works.md`, section 1 |
| Status | "Status": the plain sentence on what has run | `docs/testing.md`, section 1, the record item by item |
| Why it exists | Two sentences in "How a run works" | `docs/background.md` |
| How one run works | The diagram | `docs/how-it-works.md`, section 2 |
| The three verdicts | The table and the four conditions | `docs/how-it-works.md`, section 4 |
| What you need, and what it cannot test yet | "Requirements and limits" | `docs/first-run.md` |
| What a pass shows, and what it does not | Three sentences and five limits | `docs/how-it-works.md`, section 6 |
| Before you run it | "Security": the three rules | `docs/registries.md` and `docs/github-actions.md` |
| First run | "Try it on your machine" | `docs/first-run.md` |
| Ways to adopt it, and the case the design is shaped for | "Use it in CI", "Configure it for your service" and "Other ways to use it" | `docs/github-actions.md` and `docs/configuration.md` |
| On GitHub Actions | The rules in "Use it in CI" | `docs/github-actions.md` |
| Where to read next | "Documentation": the table | It stays |
| Project records | One line in "Status" | `docs/background.md` |

The map gives the page for each section. The plan gives the place for each sentence.

### The move map

The plan carries a move map. It lists every sentence of the README at `cfd7e76`, each with one of
three outcomes:

- **It stays**, whole or in a shorter form that the map quotes.
- **It moves** to a named page and section.
- **The claim is already there**, on a named page and section, in a sentence that the map quotes.
  Such a sentence is not copied.

No sentence is left without a row. A sentence that moves keeps its words, unless the map says
what changed and why.

### Sentences about the README on other pages

Some pages say what the README holds. Each must still be true after the work:

- `docs/testing.md`, section 1, says that the README says what has run. The record item by item
  moves to that section, so the sentence is written again.
- `docs/how-it-works.md`, section 8, says what `README.md` describes. It is checked against the
  new page and corrected if it no longer holds.
- `docs/github-actions.md` and `docs/registries.md` each say that the README states the rules a
  caller must know before the first run. The README keeps those rules, in "Use it in CI" and in
  "Security". Each sentence is checked.
- Each page that says it is written "from the README as it stood on 2026-11-27" keeps that
  sentence. It is dated, and it stays true.

## 7. Citations and style

### How the README cites

- **The README carries no link to the design for each sentence.** Each section ends with one
  line, "More and sources:", which links the page that holds its full statements.
- **A sentence that moves keeps its citations** on the page it moves to, with each link's path
  corrected for that page's folder.
- **A dated mark stays** where the README gives a measurement, as for the time of the first run
  and for the run of the CI job.
- **"Documentation" gives the order of authority** in one line. A page wins over the README, and
  the design wins over a page.
- **The note on how to read the citations** ("Run", "Read", the dates) stays, in "Documentation",
  in one sentence.

### Style rules for the README

- A sentence has 25 words at most. The sentences of the first run keep the limit of 20 that pull
  request #4 set, in the README and in `docs/first-run.md`.
- Each instruction stands in its own sentence, with its condition first.
- A paragraph has three sentences at most. Anything longer is a list or a table.
- A code block holds what a reader runs or writes. The one exception is the excerpt of the report.
- A command that a reader runs behaves the same in bash and in fish.

## 8. Verification

A check that does not run, or that returns nothing, counts as not verified. It is reported as
such, and never as a pass.

- **Every claim is kept.** A script splits the README at `cfd7e76` into sentences. It confirms
  that each has a row in the move map. For a row that moves, it confirms that the words are on
  the named page.
- **Links and anchors resolve.** A script follows every relative link and every heading anchor in
  the README and in each page that changed.
- **The sentence and paragraph rules hold.** A script names each sentence of the README that is
  over its limit, and each paragraph of more than three sentences.
- **The local commands are those that ran.** The block of six commands stays byte for byte as it
  ran on 2026-11-28. If a command changes, the block is run again under bash and under fish.
- **The CI job ran.** The record is the hosted run of `rollproof-go-install.yml`. A comparison
  shows that the README's block and that file's steps differ only as section 5 says.
- **The answers can be found.** A cold reader, an AI agent that is given the new README and
  nothing else, gets three tasks: adopt the tool in CI today; say what exit code 2 means; say
  whether a job that runs inside a container can run the tool. It reports where it found each
  answer. The check passes when each answer was in the section that the contents name for it.
- **The page renders.** The maintainer looks at the README on the pull request's branch on
  GitHub. That look is the acceptance.
- **The quality floor holds.** `go tool floor check` passes before every commit, as `AGENTS.md`
  requires.

## 9. Delivery

- **Pull request 1** adds `rollproof-go-install.yml` and its line in `docs/testing.md`. After the
  merge, the workflow is run once by hand.
- **Pull request 2** carries the README, the three new pages, the sentences that moved and the
  record of that run.
- No commit and no pull request names an AI as an author.
- The plan names the model and the effort of each agent that works on it. Agents on an Opus or a
  Sonnet model draft, move and check. One agent on a Fable model gives the final acceptance.

## 10. Not in this work

- The tool's design, `docs/probe-contract.md`, `action.yml` and all Go code stay as they are.
- No claim is new, but for the run of the CI job and the sentences that connect one part of the
  README to the next.
- A page under `docs/` changes only by the sentences that it receives, and by the sentences of
  section 6 that are corrected.
- No release is made.

## 11. Follow-up at the first release

At the first release, "Use it in CI" changes to lead with the action. Today's job becomes a note
for a runner that builds the tool from source. The maintainer chose this on 2026-12-03, as the
step after this work.

A comment in the README's source marks the two blocks that change places. So the follow-up is a
reordering, and not a new section.
