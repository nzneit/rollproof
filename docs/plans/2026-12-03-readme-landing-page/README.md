# rollproof: the README as a landing page — Implementation Plan

> **For the implementer:** work through the task files in order, one task at a time, and have
> each task reviewed before the next starts. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reorganize `README.md` into a landing page of about 1,800 words, ordered by what a
reader wants to do. Its CI section leads with a job whose set-up, install, start and upload a
workflow in this repository has run. Every claim of the README at `cfd7e76` is kept, in the README
or on a page under `docs/`.

**Architecture:** The tool does not change. The work is order and proof. A check is written
before the thing that it checks. The workflow lands first, in pull request 1, and is run once on
the default branch. Then the move map decides the place of every unit of the old README before a
page is written. The pages and the README are built from the map, and one program checks them
against it. Pull request 2 carries the result and its record.

**Tech Stack:** Markdown. GitHub Actions on `ubuntu-24.04`. TypeScript run with `bun` 1.3, with no
package file and no dependency: `bun` parses YAML and runs the tests itself (Run, 2026-12-03,
`bun` 1.3.14). Go 1.27.4 for `go tool floor` and `go run ./hack/actioncheck` only. `git`, and `gh`
to read a run. `jq`, to pick rows of the map.

**Spec:** `docs/specs/2026-12-03-readme-landing-page-design.md`. A citation of the form
"(spec, 5)" names a section of it. "The tool's design" is
`docs/specs/2026-11-13-rollproof-design.md`.

## Global Constraints

Every task's requirements include these.

- **The publication rule** (the tool's design, section 14, point 34, verbatim): "Nothing
  published may name the incubating repository, quote its decision log or cite its research
  files. Generic mentions of the host repository and of its rule files by name may stay."
- **No local path and no identifier of a session or an agent** appears in a committed file.
  `WORK` is a folder outside the repository that the tasks make; give it no absolute path.
- **Only these paths change** (spec, 10): `README.md`; `.github/workflows/rollproof-go-install.yml`;
  `docs/first-run.md`, `docs/configuration.md` and `docs/background.md`; `docs/how-it-works.md`,
  `docs/github-actions.md`, `docs/registries.md` and `docs/testing.md`; the first comment of
  `hack/actioncheck/main.go`; the tool's design, by two sentences and their dates; this plan's
  folder; the spec's status. A task that needs another path stops and reports it.
- **A claim that is found stale is not corrected.** The task reports it (spec, 10).
- **Not in this work** (spec, 10): a release; a workflow that runs the checks; keeping the
  README's pins in step with Dependabot; a badge, a picture, an index of the pages, or a file for
  contributors or for security.
- **The style rules** (spec, 7) hold for every sentence that a task writes in the README or on a
  page: 25 words at most, and 20 for a sentence that comes from "First run"; an instruction in its
  own sentence, with its condition first; a list of three or more items is a list; three
  sentences at most in a paragraph or an item of a list; "from the first release" for what is to
  come, and "not in the first release" for a limit. A sentence that is kept whole keeps its words.
- **`BASE` is `cfd7e76`**, the commit whose `README.md` the map is made from.
- **Commands behave the same in bash and in fish:** no unquoted glob, no `VAR=value command`
  (write `env VAR=value command`), no `$(...)`. The `run:` blocks of a workflow are bash and may
  use bash's forms.
- **Git.** Every git command runs on its own: never inside a compound command, a pipe or a
  redirection. Stage the paths that a task names, never `git add -A` or `git add .`. No branch is
  deleted and no history is rewritten.
- **Tests first** for the check program: the test that fails, then the code, then the test that
  passes. Every check has a test in which a planted fault makes it fail (spec, 8).
- **Verification fails closed.** A check's last line begins `Result:`. `Result: PASS` with exit 0
  is the only pass. `Result: FAIL` is exit 1. `Result: NOT VERIFIED` is exit 2, and so is a check
  that counted nothing. A run that prints no `Result:` line did not finish, and is not verified.
  A task reports its checks that are not verified by name. Such a check holds back pull request
  2, unless the maintainer accepts it by its name.
- **The quality floor.** Before every commit, run `go tool floor fix` and then
  `go tool floor check`, which must end `Result: PASS` (`AGENTS.md`). It judges Go code only. It
  shows nothing of a page.
- **Commits.** One plain sentence that says what changed. No `Co-Authored-By` trailer, no
  "Generated with" line and no session link, whatever a harness reminder asks. The command is
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-<name>`,
  where `<name>` is the file that the step names.
- **Nothing leaves the machine without the maintainer's word.** No push, no pull request and no
  hosted run. The stops are in Tasks 4, 8, 12 and 13. A `git fetch` and a `gh` command that only
  reads need none.
- **Models.** A task's worker and its reviewer run on an Opus or a Sonnet model. One agent on a
  Fable model runs in this plan: the final acceptance of Task 13. A report of a run names the
  model and the effort of each agent, each read from the run's record.
- **Placeholders.** `PLAN` is `docs/plans/2026-12-03-readme-landing-page`. `DATE` is the day a
  task runs. `RUN` is the number of the hosted run, and `COMMIT` is the commit that it installed.
  In a command, text between angle brackets is a placeholder that the worker replaces.
- **British spelling**, as the rest of the repository writes it. Linux only; Apache-2.0.

## Review Focus

The spec implies these and names no check for them. Each has its test in the task that owns it.

1. **A check that looks at nothing, read as a pass.** A wrong path or an empty map gives a count
   of zero. Every check's first test gives it an empty input and expects `NOT VERIFIED` and exit
   2 (Tasks 1, 5 and 6).
2. **The README's block drifting from the workflow after the run.** Dependabot may change the
   workflow's pins on the default branch between the run and pull request 2. `job --at COMMIT`
   reads the workflow as it stood at the run's commit (Tasks 1 and 12).
3. **A unit on the right page under the wrong heading, or there twice.** `placed` looks under the
   heading that the map names, and a second copy on the same page is a finding (Task 5).
4. **An anchor that resolves only because a heading repeats.** `links` makes each anchor as
   GitHub does, with the number that a second heading of the same words gets (Task 6).
5. **A short form that widens or reverses a claim, with every script at `PASS`.** No script reads
   meaning. An agent that did not write the map reads each short form beside its full unit,
   once on the map and once on the finished pages (Tasks 8 and 12).

## What this plan does, and what it leaves

| Part of the spec | In this plan | Left for a later design |
| --- | --- | --- |
| The verifying workflow (5) | Tasks 1 to 4: the check, the workflow, the sentences it changes, pull request 1 and one run | A second run; what becomes of the workflow at the first release |
| Where the content goes (6) | Tasks 7 to 10: the move map, the three new pages, the pages that receive units | Nothing |
| The README (4, 5, 7) | Task 11 | Nothing |
| Verification and delivery (8, 9) | Tasks 5, 6, 12 and 13: the checks, the record, the acceptance, pull request 2 | The merge of each pull request, which is the maintainer's |
| The follow-up at the first release (11) | Task 11 records it in the README's source and in the tool's design | The follow-up itself: "Use it in CI" leads with the action, after a dated run of the action from another repository at the release's pin. The list of what changes then is the spec's section 11. |

**Done when:** pull request 2 is open; every check of Task 12 is `PASS` or is accepted by its
name; the agent on a Fable model has accepted; and the maintainer has looked at the page.

## Decisions made in this plan

The spec left these to the plan. The maintainer may strike any of them.

1. **Pull request 1 carries the check program and its first check, `job`.** The spec puts the
   scripts in pull request 2. The workflow is what `job` tests, and a difference that is found
   after the run costs a second pull request and a second run.
2. **Every line of the old README that is not blank belongs to one unit, a heading included.** So
   `cover` joins the units and compares them with the file, and needs no parser. A list item of
   several sentences is several units. A list item that is no sentence by itself names the unit
   that leads into it. The two lines that head a table are one unit.
3. **The move map is two files of JSON Lines** ("Alternatives considered").
4. **One program holds every check** ("Alternatives considered").
5. **`job` reads the workflow at the run's commit** when it is given `--at` (Review Focus, 2).
6. **The map is whole before a page is written.** Task 8 decides every unit and its words. Tasks
   9 to 11 build from it and add no decision of their own.
7. **The reading for meaning happens twice**, on the map (Task 8) and on the finished pages
   (Task 12), each time by an agent that did not write the map.
8. **The cold readers run on a Sonnet model**, and the answer key is in Task 12's file now.
9. **The follow-up is one new item at the end of point 34** of the tool's design.
10. **The workflow's line in `docs/testing.md` is written twice.** Pull request 1 says that the
    workflow has not run. Pull request 2 replaces that with the place of the record.
11. **`PLAN/record.md` begins in Task 8**, with the first reading, and Task 12 finishes it.
12. **A row names its place in the new README** in the field `in`, so that Task 11 decides
    nothing and `placed` can look under a heading there too.
13. **The sentences of the status note are rows of the kind `restates`.** The spec lets the top of
    the page say again what a section below it says. Each such sentence names the unit that it
    says again, and the reading for meaning covers it.
14. **The effort of each agent is proposed in the task that starts it**, and the maintainer may
    change any: high for a worker, a reviewer and a reader on an Opus model, medium for a cold
    reader on a Sonnet model, high for the acceptance on a Fable model.
15. **"The two rules" of `docs/registries.md`, line 3, are taken to be** the rule on credentials
    ("give credentials that can only read and expire soon") and the rule on what is masked. The
    page does not name them. Sections 4 and 6 of that page say both again.
16. **The status note is two paragraphs of one quotation.** It has four sentences, and a
    paragraph has three at most (spec, 7). `blocks` reads a line that holds only `>` as blank.
17. **The dated statement of "Use it in CI" sets its four steps as a list**, as a list of three
    or more items is a list (spec, 7). The spec asks for one sentence (spec, 5), and the limit of
    25 words does not allow it.
18. **The top of the page has no closing line.** The sources of its units stand in the closing
    line of "How a run works", whose page of detail names no sources of its own.

## What writing this plan found in the spec

- **The unit** (spec, 6). The spec names a list item with its lead-in line as one unit. A list
  item of twelve sentences sends its sentences to different places, so the plan divides it
  (decision 2).
- **What each pull request carries** (spec, 9). Decision 1 moves one script to pull request 1.
- **A citation removed is a change of words** (spec, 6 and 7). A sentence that stays loses its
  link to the design. The map records that as a change of the kind `citation`, and a script
  confirms that nothing else changed.
- **A sentence set as a row of a table** (spec, 4: the five terms). The map records it as a
  change of the kind `form`, and the reading for meaning covers it.
- **`actioncheck` prints nothing when it finds no fault.** The record of the run (spec, 9) gives
  its exit code and says so.
- **Not shown by the run** (spec, 5): `setup-go` in a repository that has no `go.sum`. The
  README's dated sentence does not claim it.
- **Where the CI section's pointer leads** (spec, 5 and 6). Section 5 points the reader to
  "Requirements and limits". Section 6 says that the pointer leads to `docs/first-run.md`. The
  plan takes both: the CI section points to "Requirements and limits", and that section's closing
  line links `docs/first-run.md`, section 2.
- **The spec's status** says that nothing is built and that the text waits for a review. Task 12
  replaces those sentences, and does not only add one.

## File structure

Paths from the repository root.

| Path | Change | Task |
| --- | --- | --- |
| `PLAN/README.md`, `PLAN/01` to `06` | The plan itself | 1, Step 0 |
| `PLAN/checks/check.ts`, `result.ts`, `markdown.ts`, `job.ts` and their tests | New: the program, its result line, the reading of fences, the first check | 1 |
| `.github/workflows/rollproof-go-install.yml` | New | 2 |
| `docs/testing.md`, `README.md` (one sentence), `hack/actioncheck/main.go` (its first comment), the tool's design (one sentence and its date) | The sentences that the workflow changes | 3 |
| `PLAN/checks/movemap.ts`, `cover.ts`, `placed.ts`, `fresh.ts`, `pages.ts` and their tests | New: the map's checks | 5 |
| `PLAN/checks/top.ts`, `links.ts`, `sections.ts`, `style.ts` and their tests | New: the page's checks | 6 |
| `PLAN/checks/split.ts`, `PLAN/move-map.jsonl` | New: the units of the old README | 7 |
| `PLAN/move-map.jsonl`, `PLAN/new-sentences.jsonl`, `PLAN/record.md` | The outcome of every unit; the first reading | 8 |
| `docs/first-run.md`, `docs/configuration.md`, `docs/background.md` | New | 9 |
| `docs/how-it-works.md`, `docs/github-actions.md`, `docs/registries.md`, `docs/testing.md` | The units that each receives, the corrections of the spec's section 6, the record of the run | 10 |
| `README.md`; the tool's design (one item of point 34 and its date) | The landing page; the follow-up | 11 |
| `PLAN/record.md`; the spec's status | The record of every check | 12, 13 |

## The tasks

One plan in seven files. Read this file first, then the file of the task at hand. Tasks are
numbered through all files and are done in order.

| File | Tasks | What |
| --- | --- | --- |
| `01-the-workflow.md` | 1 to 4 | The check program and `job`; the workflow; the sentences it changes; pull request 1 and the run |
| `02-the-checks.md` | 5 and 6 | The map's checks; the page's checks |
| `03-the-move-map.md` | 7 and 8 | The units; the outcome of each |
| `04-the-pages.md` | 9 and 10 | The three new pages; the pages that receive units |
| `05-the-readme.md` | 11 | The README, and the follow-up in the tool's design |
| `06-verification-and-delivery.md` | 12 and 13 | Every check and its record; the acceptance and pull request 2 |

| Task | Title | Rests on | How it is verified | Waits for the maintainer |
| --- | --- | --- | --- | --- |
| 1 | The check program and `job` | Nothing | `bun test PLAN/checks` passes; each test of a planted fault was seen to fail first | No |
| 2 | The workflow | 1 | `check.ts job PLAN/01-the-workflow.md` ends `Result: PASS` | No |
| 3 | The sentences that the workflow changes | 2 | Each sentence is read back by `grep`; the floor passes | No |
| 4 | Pull request 1 and the run | 3 | The hosted run's conclusion is `success`; `WORK/run` holds its facts | The push, the merge and the run |
| 5 | The map's checks | 4, on a new branch | `bun test PLAN/checks` | No |
| 6 | The page's checks | 5 | `bun test PLAN/checks` | No |
| 7 | The units | 5 | `check.ts cover` ends `Result: PASS` | No |
| 8 | The outcome of each unit | 7 | `check.ts map` ends `Result: PASS`; the first reading is recorded | Each row that the reading names |
| 9 | The three new pages | 8 | `placed`, `fresh` and `style` hold for the three pages | No |
| 10 | The pages that receive units | 8 | `placed` and `pages` hold for the four pages | No |
| 11 | The README | 9 and 10 | Every check ends `Result: PASS` | No |
| 12 | Every check and its record | 11 | `PLAN/record.md` holds each check's result, the second reading and the cold readers | Each check that is not verified |
| 13 | The acceptance and pull request 2 | 12 | The acceptance of the agent on a Fable model; the maintainer's look | The look, the push and the merge |

## Interfaces between tasks

The names that one task produces and a later one uses. A task's file repeats its own entries in
its Interfaces block, with these words. The helpers that only the check program's own files use
are in the Interfaces blocks of Tasks 1, 5, 6 and 7.

### The check program (Tasks 1, 5 and 6)

- Produces: `module docs/plans/2026-12-03-readme-landing-page/checks/check.ts`
  The one command for this plan's checks. One run is one check, named by
  the first argument. It prints its findings, what it counted, and a last
  line that begins "Result:". It exits 0 for a pass, 1 for a fail and 2
  when the check is not verified.
- Produces: `type Finding = { where: string; what: string }`
  One fault that a check found. where is its place: a file and a line, as
  README.md:12; a row of the map, as map:41; or a step, as workflow step 3.
  what is one sentence.
- Produces: `type Checked = { counted: number; findings: Finding[] }`
  What one check saw. counted is the number of things that it looked at,
  in the check's own unit. A check that looked at nothing has counted 0.
- Produces: `report(check: string, checked: Checked): 0 | 1 | 2`
  Prints each finding as "where: what", then "Counted: n", then the Result
  line: PASS for no finding, FAIL for any, NOT VERIFIED when counted is 0.
  Returns the exit code of that line. It never throws.
- Produces: `type Read = (path: string) => string`
  The text of a file of the repository, by its path from the root. It
  throws when the file is not there, and the program then prints
  NOT VERIFIED with the path.

The command is `bun PLAN/checks/check.ts <check>`, from the repository root. The checks, each a
function of its own file that returns `Checked`:

| Check | Signature | What a finding is | What it counts |
| --- | --- | --- | --- |
| `job` | `job(markdown: string, workflow: string): Checked` | A difference between the job in the Markdown's block and the workflow's job that is not one of the five of the spec's section 5; a workflow with no check step | Steps compared |
| `map` | `wellFormed(units: Unit[], news: NewSentence[], read: Read): Checked` | A row with a field missing for its outcome, a place that is not a heading of its page, or a `quote` that is not on its page | Rows |
| `cover` | `cover(units: Unit[], base: string): Checked` | The first place where the units, joined in order, differ from the README at `BASE` | Units |
| `placed` | `placed(units: Unit[], read: Read, only?: string): Checked` | A unit whose words are not under the heading that its row names, in the README or on its page, or are in that file twice | Units looked for |
| `fresh` | `fresh(units: Unit[], news: NewSentence[], read: Read): Checked` | A sentence or a code block of the README or of a new page that no row of either file of the map places in that file | Sentences and code blocks |
| `pages` | `pages(units: Unit[], news: NewSentence[], base: Read, read: Read): Checked` | A difference between a page and its text at `BASE` that neither file of the map holds | Sentences that differ |
| `top` | `top(readme: string): Checked` | A contents list that ends after line 25, or lacks a link for a section | Sections |
| `links` | `links(files: string[], read: Read): Checked` | A relative link or an anchor that names no file or no heading | Links |
| `sections` | `sections(files: string[], base: Read, read: Read): Checked` | A citation of a page and a section by number whose heading is not the one of `BASE` | Citations |
| `style` | `style(units: Unit[], read: Read): Checked` | A sentence over its limit, a paragraph or an item of more than three sentences, a section of the README with no closing line | Sentences |

`job` takes the Markdown file as its second argument, and `--at <commit>` to read the workflow as
that commit has it. `placed`, `fresh` and `pages` take one path at will, and then look at the rows
of that file alone. The other checks take no argument. `style` also prints one line that begins
`Listed:` for each use of "first release", for a reviewer to read. A check that leaves a part
out prints one line that begins `Skipped:` and says what.

### The move map (Tasks 7 and 8)

`PLAN/move-map.jsonl` has one `Unit` a line, in the order of the README at `BASE`.
`PLAN/new-sentences.jsonl` has one `NewSentence` a line.

| Field of `Unit` | What it is |
| --- | --- |
| `n` | The unit's place in the order, from 1 |
| `section` | The heading of the old README that the unit stands under, and `""` above the first |
| `kind` | `heading`, `sentence`, `item`, `row` or `code` |
| `text` | The unit's words in the old README, with its marker: the `-` of an item, the bars of a row, the fences of a code block |
| `lead` | For an item that is no sentence by itself, or whose list a line that ends in a colon leads into: the `n` of the unit that leads into it |
| `outcome` | `stays`, `short`, `moves`, `copied`, `there` or `retired` (spec, 6) |
| `in` | For `stays`, `short` and `copied`: the words of the heading of the new README that the unit stands under, and `rollproof` for the top of the page |
| `page`, `heading` | The named place: a path, and the words of a heading on it. For `short`, the place of the full unit |
| `full` | For `short`: `moves` or `there` |
| `short` | For `short`: the short form, as it stands in the README |
| `now` | The unit's words as they stand now, when they are not `text` |
| `changed` | With `now`: one or more of `citation`, `pointer`, `reference` and `form` |
| `quote` | For `there`: the sentence on the page that carries the claim |
| `cite` | Where the unit's citation is now: `beside` it, in the `closing` line, or `none` |
| `why`, `instead` | For `retired`: `points`, `false` or `heading`; and what stands in its place, or `""` |

| Field of `NewSentence` | What it is |
| --- | --- |
| `file` | The path of the file that holds it |
| `text` | Its words, or the whole of a code block |
| `kind` | `job`, `authority`, `opening`, `row`, `connects`, `corrects`, `amends` or `restates` (spec, 10). `row` is a row or an item that names a new page. `amends` is a sentence of the amendment to the tool's design. `restates` is a sentence at the top of the README that says again what a unit below it says |
| `source` | What it rests on: a record of a run, a section of the tool's design, the `n` of a unit, or `""` for `connects`. For `restates`, the `n` of the unit that it says again |
| `replaces` | The sentence at `BASE` that it stands in the place of, when there is one. A `corrects` always has it |

### The headings of the pages (Tasks 8 to 10)

A row of the map names a place by these words. A new section of a page that exists goes at its
end, so that no number that another document cites changes.

| Page | Headings |
| --- | --- |
| `docs/first-run.md` (new) | `# The first run`; `## 1. Status`; `## 2. What any run needs, on a laptop or on a runner`; `## 3. The commands`; `## 4. The report`; `## 5. What stays on the machine`; `## 6. The times and the machines` |
| `docs/configuration.md` (new) | `# The configuration file`; `## 1. Status`; `## 2. The first run's file`; `## 3. Substitution`; `## 4. Images`; `## 5. The file for a service of your own`; `## 6. Where the file is read from, and its version` |
| `docs/background.md` (new) | `# Why rollproof exists`; `## 1. Status`; `## 2. What two experiments measured`; `## 3. Prior art`; `## 4. The name` |
| `docs/github-actions.md` | Its eight sections as they are, and a new `## 9. A job without the action, and its run` |
| `docs/how-it-works.md`, `docs/registries.md`, `docs/testing.md` | Their sections as they are; no new section |

### Files that pass between tasks

- **The job's block** (Task 1): the yaml block of `PLAN/01-the-workflow.md`, the job of the spec's
  section 5 with the three real pins and `<commit>`. Task 2's workflow is checked against it, and
  Task 11 copies it into the README with `COMMIT`.
- **`WORK/run`** (Task 4): the facts of the run that the README cites, one a line: its number,
  its date, its commit, the version of the runner's image, its conclusion, and the exit code of
  the check step. Tasks 10 and 11 write from it.
- **`PLAN/move-map.jsonl`** (Task 7, finished by Task 8): Tasks 9 to 11 build from it. They change
  only `now` and `changed`, when a pointer or the form of a citation must change on the page, and
  Task 11 writes `instead` for the two rows on the workflow.
- **`PLAN/new-sentences.jsonl`** (Task 8, added to by Tasks 9 to 11): every sentence that a task
  writes and that is no unit.
- **`PLAN/record.md`** (Task 8, finished by Task 12): the form of a proof's record: what was
  checked, the command, the result line, the date.

## Alternatives considered

### `docs/plans/2026-12-03-readme-landing-page/checks/check.ts`

Common case: a worker runs one check from the repository root and reads its last line.

**A. One program, a check for each first argument**

- `bun PLAN/checks/check.ts <check>`
- `report(check: string, checked: Checked): 0 | 1 | 2`

```
bun PLAN/checks/check.ts cover

bun PLAN/checks/check.ts job README.md --at COMMIT
```

**B. One script for each check** (expected to lose)

- `bun PLAN/checks/cover.ts`, `bun PLAN/checks/placed.ts`, and eight more
- each prints in its own form

```
bun PLAN/checks/cover.ts PLAN/move-map.jsonl README.md

bun PLAN/checks/job.ts README.md .github/workflows/rollproof-go-install.yml
```

**C. The checks as tests**

- `bun test PLAN/checks/verify.test.ts`

```
bun test PLAN/checks/verify.test.ts -t cover
```

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | One command, one last line to read | Ten commands, ten sets of arguments | One command; the result is the test runner's summary |
| Interface size | One command and ten names | Ten commands | One command and ten names |
| Generality | One result line serves every check | Each script repeats the result line | No place for "counted nothing" or for exit 2 |
| Information hidden | Where each file is, and how the base text is read | Nothing: the caller names every file | Where each file is |
| Implementation simplicity | One entry, one function for each check | Ten entries | Least code |
| Efficiency | A run is one check | A run is one check | A run starts the test runner |

Third design: not needed; A leaves the caller no extra work.

Pick: A.

Losers: B, because the caller must know every path and each script repeats the result line. C,
because a test runner has two results and the rule of the spec's section 8 needs three.

### `docs/plans/2026-12-03-readme-landing-page/move-map.jsonl`

Common case: a worker records, for one unit of the old README, its outcome and its place, and a
script reads every unit in order.

**A. JSON Lines, one unit a line**

- `type Unit`, with the fields of "Interfaces between tasks"
- `loadMap(path: string): Unit[]`

```
{"n":41,"section":"Status","kind":"sentence","text":"Nothing is released; ...","outcome":"short","short":"Nothing is released.","full":"moves","page":"docs/background.md","heading":"1. Status","cite":"none"}
```

**B. A Markdown table, one unit a row** (expected to lose)

- a row of ten cells
- `loadMap(path: string): Unit[]`, which must undo the escaping of a cell

```
| 41 | Status | sentence | Nothing is released; ... | short | ... |
```

**C. One file of JSON for each section of the old README**

- `loadMap(folder: string): Unit[]`

```
PLAN/map/status.json
```

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | One line to write, any text allowed | A unit with a bar, a backtick or two lines breaks the row | One line to write; thirteen files to keep in order |
| Interface size | One type, one file | One type, one file, the rules of escaping | One type, thirteen files |
| Generality | A code block is one string | A code block cannot be a cell | A code block is one string |
| Information hidden | The reader knows no Markdown | The reader knows a table's escaping | The order of the files |
| Implementation simplicity | One `JSON.parse` a line | A parser of tables | One `JSON.parse` a file, and the order |
| Efficiency | A change to a unit is one line of a diff | One line of a diff | One line of a diff |

Third design: not needed; A leaves the caller no extra work.

Pick: A.

Losers: B, because the old README has rows of tables and blocks of code among its units, and
neither fits a cell. C, because the order of the units is the order of one file, and thirteen
files have to carry it some other way.

### `.github/workflows/rollproof-go-install.yml`

Common case: the maintainer starts the workflow on the default branch and reads one conclusion.

**A. Started by hand, with no input**

- `on: workflow_dispatch`

```
gh workflow run rollproof-go-install.yml --ref main
```

**B. Started by hand, with the commit to install as an input** (expected to lose)

- `on: workflow_dispatch`, `inputs.commit`

```
gh workflow run rollproof-go-install.yml --ref main -f commit=<commit>
```

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | Nothing to name | A commit to find and to type |
| Interface size | No input | One input |
| Generality | Installs the commit of its own run | Installs any commit, which no task needs |
| Information hidden | Which commit is installed | Nothing |
| Implementation simplicity | One expression | One expression and a default |
| Efficiency | The same | The same |

Third design: not needed; A leaves the caller no extra work.

Pick: A.

Losers: B, because the plan runs the workflow on the default branch only, where the commit of the
run is the commit to cite, and an input lets a run install a commit that the record does not name.

Design delta: neutral, because the one change to code that exists is the first comment of
`hack/actioncheck/main.go`.
