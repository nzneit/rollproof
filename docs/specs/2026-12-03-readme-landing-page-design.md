# The README as a landing page: design

Date: 2026-12-03. Revised on 2026-12-03, after a review.

Status: the maintainer agreed this design section by section, in conversation with an AI session
on a Fable model, on 2026-12-03. A review followed the same day: eleven AI agents on an Opus
model, at high effort, each with one section of the text. The session checked their most serious
findings against the repository. This text carries the corrections. Where the text gave no lead,
the session took the smaller choice, and section 12 lists those choices. The maintainer answered
the two questions that the review left, the same day (section 12). This written form waits for
the maintainer's review. Nothing is built from it yet. A plan follows the review, under
`docs/plans/2026-12-03-readme-landing-page/`.

## 1. Purpose

The maintainer watched an engineer scan the README for how to adopt rollproof in CI. The engineer
struggled to find it. This design reorganizes the README for that reader.

**The reader.** An engineer who deploys to Kubernetes and knows Helm and GitHub Actions. This
reader does not know rollproof, and scans a page before reading any of it.

The work succeeds when all four hold:

1. **The CI section is one step from the top.** The contents list stands in the first 25 lines of
   the README, and one of its links leads to the CI section. The aim is that the reader sees the
   CI job within a screen or two. Section 8 says how that is measured.
2. **The CI section holds a job to copy.** It is a GitHub Actions job, and the page says which of
   its steps have run.
3. **The reader can tell what works today** from what waits for the first release.
4. **Every claim of today's README is kept.** Section 3, decision 1, says what "kept" means.

## 2. What was found

The figures are of `README.md` at commit `cfd7e76`, counted on 2026-12-03. Words are counted by
`wc -w`, code blocks included.

- **The page is long.** It has 5,899 words. "First run" alone has 1,414. The longest paragraph
  has 156 words and 11 sentences. One list of nine items has 469 words. Two list items have 100
  words or more, and the longer has 150.
- **Its rules leave it dense.** The page keeps its limits on sentences. Its paragraphs became
  list items, and the items are as long as paragraphs.
- **The CI path is hard to find.** The word "CI" stands once on the page, in the summary. No
  heading names it. The path begins after 4,522 of the 5,899 words, inside the list item of 150
  words. That item points back to "the `go install` command above".
- **The CI content is in at least six places.** The chief ones are "What you need", "Before you
  run it", the end of "First run", two items of "Ways to adopt it", "The case the design is shaped
  for", "On GitHub Actions" and `docs/github-actions.md`.
- **No page shows today's job.** The README holds no workflow. The only job of a caller on a
  page for readers is in section 3 of `docs/github-actions.md`. It is for the action.
- **The table of contents is hard to use.** It is one run-in line under two dense paragraphs and
  a short one. Its headings name topics, as "Ways to adopt it" does, and not tasks.
- **The citations are dense.** The page has 78 links to the design. About one sentence in four
  carries a citation.
- **Nothing is released.** The action cannot be used from another repository yet. The CI path
  that is open today installs the tool with `go install` and starts it with `exec rollproof run`.
  No run has tried it as a workflow. The README says so.
- **The earlier rewrite set rules.** Pull request #4 kept every sentence of the README before it,
  and moved detail into three pages under `docs/`. It held sentences to 25 words, and to 20 in the
  first run. A list of three or more items is a list. Each instruction stands in its own
  sentence, with its condition first. Each new sentence named its source.

## 3. Decisions

The maintainer made three choices on 2026-12-03, each from the options named here.

1. **Claims are kept. Placement and citation form are free.**
   - A claim is kept when `README.md`, or a page directly under `docs/` that "Documentation"
     links, states it with its qualifiers, its date and its source. The history of the
     repository does not keep a claim. Nor do the tool's design, the proofs or the plans.
   - A sentence may move to such a page.
   - The README may say a claim in a shorter form only when the full statement is on a named
     page. The short form must not say more than the full one, and not less in a way that
     misleads.
   - Two kinds of sentence are retired and not kept: a sentence that this work makes false, and
     a sentence that only points to a place in the old page.
   - The README needs no citation for each sentence. Section 7 gives the form.
   - Not chosen: to keep every sentence and its inline citation in the README, which leaves only
     reordering. Also not chosen: to let the README drop claims.
2. **The CI section leads with today's job, and that job is verified.** The README shows a job
   that a reader can copy. A workflow in this repository runs the job's set-up, install and
   upload steps as written, and its run step with the differences that section 5 names. The
   README marks those steps "run" and names the differences. Not chosen: the same job marked
   "not run". Also not chosen for now: to lead with the action. Section 11 records that choice as
   the follow-up at the first release.
3. **The README becomes a landing page.** The sections for a task come first, and the sections
   for reference follow. The detail moves to pages under `docs/`. Not chosen: to restructure one
   long page in place, which leaves the CI section several screens down. Also not chosen: a hub
   of about 400 words, which puts the CI job one click away from the landing page.

**Where the work departs from pull request #4.** Decision 1 allows each of these:

- The masking forms leave the README. They are in section 6 of `docs/registries.md` already.
- The security rules stand after the first run and the CI section. The CI section carries the
  rule on pull requests itself.
- A new sentence names its source in the move map, and not on the page beside it (section 6).

## 4. The README

The README shrinks from 5,899 words to about 1,800.

### The top of the page

About 20 lines stand before the first section:

```markdown
# rollproof

Tests whether deploying a new version of a Kubernetes workload, and rolling it
back, causes downtime. It runs in a CI job or on a Linux laptop, in a kind
cluster that it creates and removes.

> **Pre-release.** Nothing is released yet. The tool builds from source and runs
> today. Another repository cannot use the GitHub Action until the first release.
> For CI today, see [Use it in CI](#use-it-in-ci).

**Contents**

- [Try it on your machine](#try-it-on-your-machine)
- [Use it in CI](#use-it-in-ci)
- [Configure it for your service](#configure-it-for-your-service)
- (one item for each section of the table below)
```

The words of the summary and of the note are the plan's to settle, from today's sentences. The
top states nothing that a section below it does not state.

### The sections

In this order:

| Section | What stays in the README | Rough size |
| --- | --- | --- |
| Try it on your machine | The four prerequisites (Linux, Go 1.27, Docker or nerdctl, Helm) and a clone; the six commands; the line for nerdctl; the table of windows from the report, with a note on three of its columns; how long the run took | 40 lines |
| Use it in CI | Section 5 gives its parts | 60 lines |
| Configure it for your service | The `rollproof.yaml` of the case the design is shaped for; what to change in it; the command that runs the same file on a laptop | 30 lines |
| Other ways to use it | Seven recipes of one line each: the same run on a laptop, with `--keep-cluster`; a chart's repository; a matrix of Kubernetes versions; a run with no previous release; a probe of your own; your own network; a gate before a deploy | 9 lines |
| How a run works | The diagram; the five terms and their meanings, as a small table; two sentences on why the tool exists | 22 lines |
| Verdicts and exit codes | A table of verdict, exit code and meaning; the four conditions of a pass; the sentence that there is no failure budget; links to how to read a report and to what to do after a fail | 16 lines |
| Requirements and limits | What the tool needs, with both drivers named; the four places where it cannot be used, whole | 22 lines |
| What a pass shows | Three sentences, and the five main limits in one line each | 10 lines |
| Security | Three rules: where the tool may run, the one secret, the evidence folder | 8 lines |
| Documentation | The table "to learn, read", with the new pages; the order of authority; the note on the marks; the sentences on the commit map | 22 lines |
| Status | That nothing is released; the plain sentence on what has run, with its records; the list "What works now"; the sentence on Podman; the working name; the licence | 18 lines |

The sizes are guides. No check holds the README to them.

### Choices

- **The headings of the first four sections name tasks.** "Use it in CI" replaces "Ways to adopt
  it" and "On GitHub Actions". The two merge into that one section.
- **The local run comes before CI.** The contents list puts the CI section one click from the
  top. The maintainer kept this order after the review, on 2026-12-03 (section 12).
- **The status note is a plain blockquote.** GitHub's `[!NOTE]` form may show as literal text on
  another renderer. No renderer was tried.
- **The contents are a list of links** under the status note. The list replaces the run-in line
  "On this page".
- **Each section but "Documentation" ends with one closing line** (section 7).

## 5. "Use it in CI"

### What the section holds

In this order:

1. One sentence: the reader adds a `rollproof.yaml` and one job to the repository.
2. Today's job, as below.
3. One dated sentence on what ran. It names the steps that ran: the set-up of Go, the install,
   the start of the tool and the upload. It says that the run used the project's own fixture. It
   says that the step that builds the image and the `rollproof.yaml` are the reader's own, and
   that no run has tried them. It links "Configure it for your service".
4. The rules a caller must know, as a list:
   - Start the tool with `exec`. Do not put `if: always()` on that step.
   - Put `if: always()` on the upload step. The tool uploads nothing itself.
   - Do not run the tool on a pull request's code with the base repository's secrets.
   - Use a Linux runner that starts containers itself. The tool cannot run in a job that itself
     runs inside a container, on a runner that is an unprivileged pod or container, or with a
     container engine on another machine.
5. One sentence for another CI system: the install and the run are the same two commands, and
   the step's outputs and the job summary are written on GitHub Actions only.
6. One line that points to "Requirements and limits" for what the runner must hold.
7. Under "From the first release", the action's job that section 3 of `docs/github-actions.md`
   shows today. It is labelled as not usable yet, and its placeholders stay placeholders.
8. The closing line (section 7).

### Today's job

```yaml
jobs:
  rollproof:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@<hash> # v7.0.1
        with:
          persist-credentials: false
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

- **`GOBIN` names where the binary goes**, and the run step starts the binary by its path. So
  the job does not depend on the runner's `PATH`.
- **The checkout keeps no token in the clone.** The chart and the commands of a run could read a
  token that stays there. Every checkout in this repository's workflows sets the same.
- **Each `<hash>` is a real pin**, as of the run. It is the pin that this repository's workflows
  carried for that action on the day of the run, with its version in the comment. Dependabot
  changes the workflows' pins each week. The README's pins are dated and do not follow.
- **`<commit>` is real too.** It is the commit of rollproof that the verifying run installed. It
  is a commit of the default branch.
- **The runner is named.** The job needs the Helm and the container engine of that runner image.
- **The names agree with the configuration.** `orders:candidate` and `PREVIOUS_VERSION` are those
  of the `rollproof.yaml` in "Configure it for your service".

A reader can copy the block. Two things in it are the reader's own: the step that builds the
image, and the `rollproof.yaml` that the run reads. That file's registry names are examples.

### The verifying workflow

- **File.** `.github/workflows/rollproof-go-install.yml`.
- **Trigger.** By hand only, as the action's own test starts.
- **Where it runs.** On the default branch only. A run on another branch is no record.
- **Steps.** The checkout, the set-up of Go, the install, the run and the upload have the keys
  and the values of the README's block. The workflow sets no default shell and no variable for
  the whole job, so that each of those steps runs as a caller's would.
- **Where it differs from the block.** The list is complete, and section 8 checks it:
  1. The job has a name, its permissions and a time limit.
  2. It builds the two images of the fixture, each with a build of the service and a build of
     the image, where a caller builds one image of their own.
  3. The install names the commit of its own run, and not from the checkout. So it takes the
     path that a caller takes.
  4. The run names `docs/examples/first-run.yaml` with `-f`, and sets no `PREVIOUS_VERSION`.
  5. A check step follows the run.
- **What it checks.** The check step first tests that the output `out` is not empty and names a
  folder under the runner's temporary directory. It then runs `hack/actioncheck` with the
  verdict wanted as `pass`, the step's own `out` as the folder wanted, and the runner's folder of
  step files. So it confirms a final `result.json` with the verdict `pass`, and a job summary that
  names the folder. The comparison of `out` with the folder wanted shows nothing here, because
  the job names no folder. GitHub does not promise the folder of step files. `actioncheck`
  reports a folder that is not there as a fault, and never as a pass.
- **What one run shows.** `setup-go` gives Go 1.27. `go install` at a commit, with `GOBIN`, puts
  the binary where the run step starts it. A plain step with `exec` gives the verdict, the
  outputs and the job summary on that runner, with its own Helm and container engine. The
  condition on the upload step holds.
- **What one run does not show.** A chart from a registry, an image under `as:`, a variable from
  the environment, the file's default name, or any step of a caller's own.
- **Where the run is recorded.** Section 9 gives the record.

### The order of the work

GitHub starts a workflow by hand only when its file is on the default branch. So the workflow
lands first, in a pull request of its own. The maintainer then starts it once on the default
branch, or tells the session to. The pull request for the README follows, and it cites that run.
The README never claims a run that has not happened.

- **If the run fails**, a correction goes the same way: a pull request, its checks, the merge and
  a new run on the default branch. The README cites a run that passed, and no other.
- **If the README's block changes later**, the workflow changes first, in a pull request of its
  own, and is run again on the default branch.
- **`<commit>` is the commit of the run that the README cites.** It is on the default branch, so
  it stays reachable however a later pull request is merged.

## 6. Where the content goes

### New pages

- **`docs/first-run.md`** is the local run in full. Its sections: what any run needs, on a laptop
  or on a runner; the commands; the whole report with its explanation; what stays on the machine;
  the times and the machines. The CI section's pointer for what a runner must hold leads to the
  first of them.
- **`docs/configuration.md`** is for a reader who writes `rollproof.yaml` for a service of their
  own. It holds the README's sentences on substitution, on the kinds of image and `as:`, on
  paths, on the probe's address, on the version rule, on where the file is read from, and on the
  three things to change in the first run's file. It points to section 8 of the tool's design
  for every key. It is not a new reference.
- **`docs/background.md`** is for a reader who weighs the tool. It holds why the tool exists, the
  prior art and the check of the name.

Each new page has the form of the three pages that pull request #4 made: `docs/github-actions.md`,
`docs/registries.md` and `docs/testing.md`. It says at its start who it is for. Its first
section, "Status", names the sections of the tool's design and the README at `cfd7e76` as its
sources, says that the design wins where they differ, and gives the key to the marks in one
sentence. Its sections are numbered, and a paragraph is one line.

### Pages that receive sentences

- A sentence joins the section of the page that its subject belongs to. A new section goes at the
  end of a page. So no section number that another document cites changes.
- `docs/github-actions.md`, `docs/registries.md` and `docs/testing.md` each add the README at
  `cfd7e76` to the sources that their "Status" names.
- `docs/how-it-works.md` names no sources and has no "Status". It is not given one. A sentence
  that moves there keeps its citation beside it. Section 7 says how the README names the source
  of a claim that this page states without one.

### The map

| README today | Its short form stays under | Its detail goes to |
| --- | --- | --- |
| The summary | The top of the page | (none) |
| "Five words" | "How a run works": the five meanings stay, as rows of a table | (none) |
| The line on `docs/how-it-works.md` under them | Retired: it only points | (none) |
| Status | "Status": all but the four items below | `docs/testing.md`, sections 2 and 4: the four items of what has run on Docker, each beside its test or its workflow |
| Why it exists | Two sentences in "How a run works" | `docs/background.md` |
| How one run works | The diagram | `docs/how-it-works.md`, section 2 |
| The three verdicts | The table, the four conditions, the sentence on the failure budget | `docs/how-it-works.md`, section 4 |
| What you need, and what it cannot test yet | "Requirements and limits": the needs in short, the four limits whole | `docs/first-run.md`, "what any run needs" |
| What a pass shows, and what it does not | Three sentences and five limits | `docs/how-it-works.md`, section 6 |
| Before you run it | "Security": the three rules | `docs/registries.md` and `docs/github-actions.md` |
| First run | "Try it on your machine" | `docs/first-run.md`; `docs/configuration.md` for the sentences on the file |
| Ways to adopt it, and the case the design is shaped for | "Use it in CI", "Configure it for your service" and "Other ways to use it" | `docs/github-actions.md` and `docs/configuration.md` |
| On GitHub Actions | The rules in "Use it in CI" | `docs/github-actions.md` |
| Where to read next | "Documentation": it stays, changed for the new pages | (none) |
| Project records | The working name in "Status"; the sentences on the commit map in "Documentation" | `docs/background.md`: the check of the name |

The map gives the page for each section. The plan gives the place for each unit.

### The move map

The plan carries a move map. It lists every unit of the README at `cfd7e76`, in the order of the
page. A unit is a sentence, a list item with the line that leads into it, a row of a table, or a
whole code block.

Each unit has one of these outcomes:

- **It stays**, whole.
- **It stays in a shorter form**, which the map quotes. The full unit then moves to a named
  place, or is already at one.
- **It moves** to a named page and section.
- **It is copied**: it stays whole, and it is also on a named page. The six commands are a case.
- **The claim is already there**, on a named page and section, in a sentence that the map quotes.
  This holds only when that sentence carries every claim, qualifier, date and mark of the unit.
  If it does not, the unit moves.
- **It is retired**, with the reason: it only points to a place in the old page, or this work
  makes it false. The map gives what stands in its place. The two sentences that say no workflow
  installs the tool with `go install`, and that none was run, are a case.

For each unit the map also says where its citation lands, and what changed in it: a pointer such
as "above" or "below", a reference to the page it lands on, or the form of a citation. A unit
that moves keeps its other words.

The map has a second list: every sentence of the new README and of the new pages that is not a
unit of the old README, each with its source (section 10).

### Sentences about the README elsewhere

Each of these must still be true after the work. Section 8 checks them.

- `docs/testing.md`, line 3, says that the README's first run needs none of that page. Line 9
  says that the README says what has run. "Status" keeps that sentence.
- `docs/how-it-works.md` says at its start that its section 8 says where to read about
  installation and configuration. That section gains `docs/first-run.md` and
  `docs/configuration.md`, and its sentence on `README.md` is corrected if it no longer holds.
- `docs/github-actions.md` and `docs/registries.md` each say that the README states the rules a
  caller must know before the first run. `docs/registries.md` says "the two rules". The plan
  names those two and shows that "Security" keeps both.
- `docs/examples/first-run.yaml`, line 1, calls itself the first run of the README.
- `docs/proofs/p34-graduation-runs.md` says that the README's sentence on what has run names that
  record. So "Status" keeps the citations of the three records beside that sentence.
- The tool's design, section 14, point 32, says that until the first release the README says the
  action cannot be used from outside. The status note and "Use it in CI" say it.
- The README's own sentence on which pages name their sources changes for the new pages.
- Each page that says it is written "from the README as it stood on 2026-11-27" keeps that
  sentence. It is dated.
- Eight citations in the README name a page and a section by number, in plain text. Each must
  still name the heading that it named at `cfd7e76`.

## 7. Citations and style

### How the README cites

- **The README carries no link to the design for each sentence.**
- **Each section but "Documentation" ends with one closing line.** It has two parts. "More:"
  links each page that holds the section's detail. "Sources:" links each section of the tool's
  design that the section's claims rest on, where the linked pages do not name that source
  beside the claim. `docs/how-it-works.md` is such a page.
- **A sentence that is on no other page keeps its citation beside it.** The sentence on the
  failure budget is a case, and so is the sentence on the run of the CI job.
- **Every mark travels with its sentence**: "run", "read", "not run", and each date. That holds
  in the README and on the page that a sentence moves to.
- **A citation takes the form that the page it lands on uses.** A link in it takes the path from
  `docs/`. The move map records each such change.
- **"Documentation" gives the order of authority** in one line: a page wins over the README, and
  the design wins over a page. The first half is a new rule. No document states it today. The
  pages keep their own statements on the design as they are.
- **The note on how to read the marks** stays, in "Documentation", in one sentence.

### Style rules for the README

The rules follow pull request #4, whose basis was ASD-STE100.

- A sentence has 25 words at most. A sentence that comes from "First run" keeps that section's
  limit of 20, in the README and in `docs/first-run.md`. The words of a link's text count. A
  cell of a table is not a sentence.
- Each instruction stands in its own sentence, with its condition first. This rule is for a
  sentence that is new or shortened. A sentence that is kept whole keeps its words.
- A list of three or more items is a list.
- A paragraph has three sentences at most, and so has an item of a list. Anything longer is
  divided, or becomes a table.
- A code block holds what a reader runs or writes. The two exceptions are the diagram of a run
  and the excerpt of the report.
- A command that a reader types in a shell behaves the same in bash and in fish.
- "From the first release" marks what is to come. "Not in the first release" marks a limit of
  the tool. Each is said in those words.

## 8. Verification

A check that does not run, or that returns nothing, counts as not verified. It is reported as
such, and never as a pass. A check that is not verified holds back pull request 2, unless the
maintainer accepts it by its name.

The scripts are TypeScript, run with `bun`, and are in the plan's folder. Each prints what it
counted, and a count of zero is not verified. Each is shown to fail on a fault that is planted
for it. The plan's folder holds a record of each run, as the plan for the quality floor does.

### The checks

- **The move map covers the README.** A script joins the map's units in order. The result must
  equal the prose of the README at `cfd7e76`, with white space made uniform. A code block is
  compared byte for byte.
- **Each unit is where the map says.** For a unit that moves or is copied, a script confirms its
  words on the named page. For a short form and for "already there", it confirms that both
  quoted sentences are where the map says.
- **A short form says the same.** An agent that did not write the map reads each short form and
  each "already there" beside the full unit. It records, for each, whether any claim, qualifier,
  date or mark is lost or added. The maintainer rules on each one that it names.
- **Nothing new is claimed.** A script takes each sentence of the new README and of the new pages
  that is not in the map's first list. Each must be in the second list, with a source.
- **A page changes only as the map says.** A script compares each page that exists today with its
  text at `cfd7e76`. Each difference must be a unit of the map, or a correction that section 6
  names. The tool's design may differ by the amendment of section 10 alone.
- **The contents are near the top.** A script confirms that the contents list ends within the
  first 25 lines of the README, and that it has one link for each section, "Use it in CI" among
  them.
- **Links and anchors resolve.** A script follows every relative link and every heading anchor
  in the README and in each page that changed. It makes an anchor as GitHub does: lower case,
  punctuation removed, a hyphen for each space, a number added to a heading that repeats, and no
  heading taken from inside a code block. A reviewer reads the target of each citation that
  moved, in a sample that the plan sizes.
- **The citations by number still hold.** A script confirms that each citation of a page and a
  section by number names the heading that it named at `cfd7e76`.
- **Sentences about the README still hold.** A search finds every mention of the README outside
  `docs/plans/`, `docs/proofs/` and `docs/specs/`, and the ones that section 6 lists inside them.
  Each gets a recorded verdict.
- **The style rules hold.** The table below says how each is checked.
- **The local commands are the README's.** The block of six commands is identical to the block in
  `README.md` at `cfd7e76`. Pull request #4 says that block ran on 2026-11-28 with nerdctl in the
  place of docker. If a command changes, the block is run again under bash and under fish, and the
  record names the engine and the version of Helm.
- **The CI job ran.** Section 9 gives the record. A script compares the README's block with the
  steps of the workflow file. Each difference must be one of the five that section 5 lists. After
  pull request 2 is ready, `git merge-base --is-ancestor` confirms that `<commit>` is on the
  default branch.
- **The answers can be found.** Section "The cold reader" below.
- **The page renders.** The maintainer looks at the README on the pull request's branch on
  GitHub, and records the size of the window. The record says on which screen "Use it in CI" and
  its job begin, from the top of the repository's page and from the top of the README, for the
  old README and for the new. That look is the acceptance.
- **The quality floor holds.** `go tool floor check` passes before every commit, as `AGENTS.md`
  requires. It judges Go code only, and shows nothing of the pages.

### The style rules and their checks

| Rule | Check |
| --- | --- |
| The limits on a sentence's words | A script, for the README and for `docs/first-run.md` |
| Three sentences at most in a paragraph or an item | A script |
| A list of three or more items is a list | A reviewer |
| An instruction in its own sentence, condition first | A reviewer, for new and shortened sentences |
| What a code block may hold | A reviewer |
| The closing line of each section | A script |
| The same in bash and in fish | A run under both, for each command that is not in today's README |
| The two phrases on the first release | A script that lists each use, and a reviewer |

### The cold reader

The check must be able to fail. So it has an answer key, a baseline and two stages.

- **The tasks.** Adopt the tool in CI today. Say whether a repository can use the action today,
  and what to use if not. Say what exit code 2 means. Say whether a job that runs inside a
  container can run the tool.
- **The key.** Before any run, the plan fixes the section that holds each answer, and the right
  answer.
- **Stage 1.** An AI agent gets the top of the README, to the end of its contents, and nothing
  else. For each task it names the one section that it would open.
- **Stage 2.** It gets that section alone, and answers. The answer is marked against the key.
- **The baseline.** The same two stages run on the README at `cfd7e76`, with its line "On this
  page" as the contents.
- **The count.** Each README gets three runs, by agents that have seen nothing of this work. The
  record names the model and the effort of each.
- **The result.** The check passes when the new README has every task right in all three runs. If
  the old README does as well, the check does not tell the two apart, and it is reported as not
  verified.

## 9. Delivery

- **Pull request 1** comes from the branch `readme-landing-page`. It carries this design, the
  plan, `rollproof-go-install.yml`, the workflow's line in section 4 of `docs/testing.md`, and a
  correction of one sentence of today's README. That sentence says that no workflow installs the
  tool with `go install`. The line and the correction say what the workflow does, and that it has
  not run yet. It also carries the first sentence of the amendment to the tool's design, on the
  workflow (section 10).
- **The run.** After the merge, the maintainer starts the workflow once on the default branch, or
  tells the session to. Section 5 says what follows a run that fails.
- **Pull request 2** comes from a branch that starts at the default branch after that run. It
  carries the README, the three new pages, the units that moved, the sentences on other pages
  that section 6 corrects, the move map, the scripts and their records, and the record of the
  run. It carries the comment that section 11 names, and the second sentence of the amendment to
  the tool's design, on the follow-up.
- **The record of the run** is in `docs/github-actions.md`: the run's number, its date, its
  commit, the version of the runner's image, its conclusion and what `actioncheck` printed. The
  logs of a hosted run do not last. The README carries one dated sentence that names the record.
- **Before pull request 2 is merged**, the checks of section 8 are done, the agent on a Fable
  model has given its acceptance, and the maintainer has looked at the page. If either refuses,
  the pull request is revised. The maintainer merges.
- **To undo the work**, pull request 2 is reverted first. To revert pull request 1 alone would
  leave the README with a claim of a run and no workflow.
- No commit and no pull request carries a mark of an AI: no `Co-Authored-By` line that names one,
  no "Generated with" line and no session line.
- The plan names the model and the effort of each agent that works on it, and each is read from
  the run's record. Agents on an Opus or a Sonnet model draft, move and check. One agent on a
  Fable model gives the final acceptance.

## 10. Not in this work

**Only these change:**

- `README.md`.
- `.github/workflows/rollproof-go-install.yml`, which is new.
- The three new pages of section 6.
- `docs/how-it-works.md`, `docs/github-actions.md`, `docs/registries.md` and `docs/testing.md`,
  each by the units that it receives, by the corrections that section 6 names, and by the record
  of the run and the workflow's line that section 9 names.
- The plan's folder, which is new, and this design's own status.
- The first comment of `hack/actioncheck/main.go`, which says that the program checks the
  action's own test. It gains the second workflow that calls it.
- The tool's design, by one amendment of two sentences. The maintainer allowed it on 2026-12-03
  (section 12). The first sentence names the new workflow in section 13, where that design lists
  the workflows and says which start by hand. The second records the follow-up of section 11 in
  section 14, point 34, which holds the rulings for the first release. The amendment adds its
  date to the design's first lines, as each amendment has.

**Everything else stays as it is.** That includes the rest of the tool's design,
`docs/probe-contract.md`, `action.yml`, `action.sh`, the six workflows that exist, the fixtures,
`docs/examples/`, `go.mod` and `floor.json`. No Go code is added, and none changes but that one
comment.

**No claim is new, but for these:**

- The CI job, the notes under it, and its run.
- The order of authority (section 7).
- The start of each new page: who it is for, and what it is written from.
- The rows of "Documentation" for the new pages.
- A sentence that connects. It states no behaviour, number, requirement or result of the tool,
  of the action or of a run.

The move map lists each of them, with its source (section 6).

**Also not in this work:**

- No release is made.
- The scripts of section 8 do not become a workflow.
- The README's pins are not kept in step with Dependabot's changes.
- A claim that is found stale while it moves is not corrected. It is reported to the maintainer.
- No badge, picture, index of the pages, or file for contributors or for security is added.

## 11. Follow-up at the first release

At the first release, "Use it in CI" changes to lead with the action. The maintainer chose this
on 2026-12-03, as the step after this work.

**What must be true first.** Decision 2 leads only with a job that has run. So the change waits
for a dated run of the action from another repository, at the release's pin and with no `image`
input, that gives `pass`. The action's own test uses the action from its folder, with an image
that the job builds. It does not show this.

**What changes then.** It is more than a change of order:

- The status note and "Status" stop saying that nothing is released, and that the name is a
  working name.
- "Use it in CI" leads with the action's job. That job gets real pins and a checkout. The job in
  `docs/github-actions.md` has neither today.
- The rule on `exec` moves to the note, because it is for a step without the action. The action
  starts the tool itself.
- Today's job becomes a note. It may name the release's binaries in the place of a build from
  source.
- "Requirements and limits" gets another reason for Go 1.27. Today the reason is that nothing is
  released.
- The README quotes the bound on false failures. The tool's design says that the first release
  carries a statement of it.
- `docs/github-actions.md` stops saying, in two places, that the action cannot be used yet.
- The verifying workflow, its line in `docs/testing.md`, the README's dated sentence and the
  pinned commit each need a ruling: kept and pointed at the release, or removed.
- If the name changes at the release, the module's path and every page change with it.

**Where the follow-up is recorded.** The first release has a design of its own to come. So the
follow-up stands in three places. The tool's design records it in section 14, point 34, where
the release's designer reads the rulings for the first release (section 10). The plan's README
lists it under "Left for a later design", as the earlier plans do. A comment in the README's
source marks the two blocks that change places, and names both.

## 12. What the review left

### Choices that the session made

The review found places where the text gave no lead. The session took the smaller choice in
each. The maintainer may strike any of them.

1. The check step uses `hack/actioncheck` as it is, and the program's first comment is corrected
   (sections 5 and 10).
2. The workflow runs on the default branch only. A change to it goes through a pull request of
   its own (section 5).
3. Pull request 1 carries this design and the plan, and corrects one sentence of today's README
   (section 9).
4. The scripts are TypeScript, run with `bun`, and stay in the plan's folder (section 8).
5. "Status" keeps the list "What works now" and the sentence on what has run with its records.
   Only the four items of what has run on Docker move (section 6).
6. The five terms stay in the README, as a table (section 6).
7. The sentences on the commit map go to "Documentation", and `docs/background.md` has one
   reader (section 6).
8. A new page takes the form of the three pages of pull request #4, with a paragraph on one line
   (section 6).
9. `docs/how-it-works.md` gets no "Status" and no sources of its own. The README's closing line
   names the design where that page is the detail (sections 6 and 7).
10. A cell of a table is not held to the limit on a sentence (section 7).
11. The cold reader works in two stages, from the contents to one section, with a baseline
    (section 8).
12. What becomes of the verifying workflow at the release is left to the release's design
    (section 11).
13. The rule to read an empty `verdict` as not verified stays on `docs/github-actions.md`, and is
    not added to the README's list.
14. "Use it in CI" has one sentence for a CI system other than GitHub Actions, from what today's
    README says of a job with Go 1.27 (section 5).
15. The status note says that another repository cannot use the action yet, in the place of "the
    GitHub Action works from the first release". It points to "Use it in CI" (section 4).
16. The job in the README names its runner, and its checkout keeps no token (section 5).

### The maintainer's rulings after the review

The review left two questions. The maintainer answered both on 2026-12-03.

1. **The local run stays before the CI section.** The first belief was that the CI section would
   still begin on the second screen. Nobody measured that. On the repository's page, a list of 20
   files stands above the README. Then come about 20 lines of top and about 40 of "Try it on your
   machine". So the CI section may begin on the third screen. The maintainer kept the order with
   that known. The contents list reaches the CI section in one click, and the look of section 8
   records where it begins.
2. **The tool's design gains two sentences.** One names the new workflow where that design lists
   the workflows. The other records the follow-up of section 11 under point 34. Section 10 gives
   the amendment, and section 9 says which pull request carries each sentence.
