# Tasks 9 and 10: the three new pages, and the pages that receive units

Read the plan's `README.md`, the spec's sections 5 to 7, `docs/github-actions.md` and
`git show cfd7e76:README.md`. Both tasks rest on Task 8's map; Task 10 also on `WORK/run`.

**Rules for both tasks.**

- **A unit's words** are its `now`, or else its `text`. A row puts them on a page when its `page`
  is that page and its `outcome` is `moves`, `copied`, or `short` with `full` `moves`.
- **`now` changes in two cases only**, and the kind joins `changed`: an old pointer, as "above",
  names the place as it will stand (`pointer`); a link's path starts from `docs/` (`citation`).
  The report lists each `n`.
- **A new sentence** or item gets a row in `PLAN/new-sentences.jsonl`, `text` without a list's
  `-`. A heading of the plan's table that a check names gets a row of kind `connects`, reported.
- **Stop and report**, changing nothing, on a finding on a unit placed as these steps say, and on
  a check that prints no `Result:` line, `NOT VERIFIED` or exit 2.

### Task 9: the three new pages

**Files:**
- Create: `docs/first-run.md`, `docs/configuration.md`, `docs/background.md`
- Modify: `PLAN/new-sentences.jsonl`; in `PLAN/move-map.jsonl`, `now` and `changed` only

**Interfaces:**
- Consumes: the map's two files (Task 8); the checks `placed`, `fresh`, `style` and `map`.
- Produces: `docs/first-run.md`
  For a reader who makes the first run, or must know what a runner holds:
  what any run needs, the commands, the report, what stays, the times.
- Produces: `docs/configuration.md`
  For a reader who writes rollproof.yaml for a service of their own:
  substitution, images, paths, the probe's address, the version rule.
- Produces: `docs/background.md`
  For a reader who weighs the tool: two experiments, prior art, the name.

Do Steps 1 to 7 for `docs/first-run.md`, then `docs/configuration.md`, then `docs/background.md`.

- [ ] **Step 1: List the page's rows.** With the page's path:
  `grep -n -E '"page": ?"docs/first-run.md"' PLAN/move-map.jsonl`. A `heading` not in the plan's
  table for the page, or an item whose `lead` stands elsewhere, is a fault of the map.

- [ ] **Step 2: Write the title and the opening.** The `#` heading, then the opening on one line,
  each sentence a row of kind `opening`, `source` `spec, 6`:
  - `docs/first-run.md`: "This page is for a reader who makes the first run on a machine of their
    own. It is also for a reader who must know what a runner has to hold."
  - `docs/configuration.md`: "This page is for a reader who writes `rollproof.yaml` for a service
    of their own."
  - `docs/background.md`: "This page is for a reader who weighs the tool and asks why it exists."

- [ ] **Step 3: Place the units.** Write the `##` headings in order. Under each but
  `## 1. Status`, put the units that name it, by `n`:
  - A code block stands whole. A row joins the table under the unit that heads it.
  - A unit whose `text` begins with `-` starts an item, under the unit that leads into it.
  - Units from one old paragraph or item that follow each other share one line, of three sentences
    at most. A fourth starts a new paragraph or item.
  - A citation is "(design, section 11)" or a link whose path starts `specs/`.

- [ ] **Step 4: Connect.** Where a section does not read, add a sentence that connects (`source`
  `""`). It states no behaviour, number, requirement or result.

- [ ] **Step 5: Write `## 1. Status`.** Collect the sections of the tool's design that the units
  cite, each with the title of its `##` heading. Write, in this order:
  1. "This page is written from these sections of `docs/specs/2026-11-13-rollproof-design.md`:"
     and an item for each, by number, as "- section 8 ("Configuration and the action")". For one
     or two, one sentence: "This page is written from section 3 ("Background") of …".
  2. One paragraph: "It is also written from the README at commit `cfd7e76`. Where the page and the
     design differ, the design wins. "Run" marks a statement that was executed, "read" one taken
     from a source and not executed, and a date is the day of either."
  3. For `docs/configuration.md`: "Section 8 of the design has every key, its type, its default and
     the reason for it."

  Each is a row of kind `opening`. Its `source` is the sections it names, `README.md at cfd7e76`,
  or the `n` of the old unit on the design winning, on "Run", or on the configuration file.

- [ ] **Step 6: Run the checks.** With the page's path:
  ```
  bun PLAN/checks/check.ts placed docs/first-run.md
  bun PLAN/checks/check.ts fresh docs/first-run.md
  bun PLAN/checks/check.ts map
  ```
  Each ends `Result: PASS`; `map` prints no `Skipped:` line for the page. For `docs/first-run.md`,
  `bun PLAN/checks/check.ts style` prints no finding on it and no `NOT VERIFIED`; a `FAIL` on the
  old README is Task 11's. A sentence of the task's that a check names is cut or given its row.

- [ ] **Step 7: Commit the page.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`. The message reads "Add the page on the first run", "on the configuration file"
  or "on why rollproof exists". For the first:
  ```
  printf '%s\n' 'Add the page on the first run' > WORK/msg-task9-first-run
  git add docs/first-run.md PLAN/new-sentences.jsonl PLAN/move-map.jsonl
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task9-first-run
  ```
  It lists the page and the map's files that changed, and nothing else.

**Done when:** the three pages are committed, and Step 6 holds for each.

### Task 10: the pages that receive units

**Files:**
- Modify: `docs/how-it-works.md`, `docs/github-actions.md`, `docs/registries.md`, `docs/testing.md`
- Modify: `PLAN/new-sentences.jsonl`; in `PLAN/move-map.jsonl`, `now` and `changed` only
- Create, outside the repository: `WORK/two-rules`

**Interfaces:**
- Consumes: the map; `placed`, `pages` and `sections`; `WORK/run`; Task 9's pages.
- Produces: `docs/how-it-works.md`
  For a team that deploys to Kubernetes. Its units, and the new pages.
- Produces: `docs/github-actions.md`
  For a caller on GitHub Actions. It gains its units and section 9: a job
  without the action, and its run.
- Produces: `docs/registries.md`
  For a reader whose cluster pulls from a private registry. Its units.
- Produces: `docs/testing.md`
  For a reader who changes the tool. Its units, and the day of the run.
- Produces: `WORK/two-rules`
  The n of the two units that docs/registries.md, line 3, calls "the two
  rules", one a line, for Task 12.

For each page in turn (`docs/how-it-works.md`, `docs/github-actions.md`, `docs/registries.md`,
`docs/testing.md`), do Steps 1 and 2, the steps that name it, and Steps 8 and 9.

- [ ] **Step 1: List the page's rows.** As Task 9, Step 1; a `heading` is one the page has.

- [ ] **Step 2: Place the units.** As Task 9, Step 3, but no line of the page at `BASE` changes:
  - A sentence unit, or a run of them, is a paragraph of its own, after the paragraph on its key,
    step, file or term, or at the end of the section.
  - An item joins the list on its subject, after the item on the same thing, or at its end.
  - In `docs/how-it-works.md`, lines wrap at 100 columns; a citation is "(design, section 4)".

- [ ] **Step 3: `docs/how-it-works.md`: correct section 8.** The item on `README.md` becomes
  "`README.md` says what works today, and shows a first run and a job for CI." Add, after it, the
  items "`docs/first-run.md` describes the first run in full, and what any run needs." and
  "`docs/configuration.md` describes how to write `rollproof.yaml` for a service of your own."
  The first is a row of kind `corrects`, `source` `spec, 6`, that `replaces` the old item. The
  two new items are rows of kind `row`.

- [ ] **Step 4: Name the README at `cfd7e76`.** In section 1 of `docs/github-actions.md`,
  `docs/registries.md` and `docs/testing.md`, on the line, after "and from the README as it stood
  on 2026-11-27.", add "The sentences that it received on DATE come from the README at commit
  `cfd7e76`." Its row: kind `opening`, `source` `README.md at cfd7e76`.

- [ ] **Step 5: `docs/github-actions.md`: write section 9.** `cat WORK/run` gives `RUN`, the
  run's date, `COMMIT`, the image's version, the conclusion and the check's exit code: stop unless
  `success` and `0`. The workflow's `name:` gives the name. At the end of the page, add
  `## 9. A job without the action, and its run`, then:
  1. Its units.
  2. "Run RUN of the workflow "<name>" (`.github/workflows/rollproof-go-install.yml`) ran on the
     default branch on <the run's date>. It installed rollproof at commit `COMMIT`, on the runner
     image `ubuntu-24.04`, version <image version>. Its conclusion was `success`."
  3. "The check step exited with 0, so every check of `actioncheck` held. `actioncheck` prints a
     line only for a fault, so it printed nothing."
  4. "The run shows the following:", then one item for each sentence of the spec's section 5,
     "What one run shows", in its words.
  5. "The run does not show the following:", then one item for each thing of "What one run does
     not show", as "It does not show a chart from a registry."

  Each sentence and item of 2 to 5 is a row of kind `job`, `source` `run RUN, <the run's date>`.

- [ ] **Step 6: `docs/registries.md`: find the two rules.** The page does not name them. The plan
  takes them to be the units "Give credentials that can only read and expire soon." and the one
  that begins "A registry password is masked as `***`" (the plan's decision 15). `grep -n -F`
  finds each row. Its `outcome` is `stays` or `short`, else stop. Write
  `printf '%s\n' '<n>' '<n>' > WORK/two-rules`.

- [ ] **Step 7: `docs/testing.md`: give the day of the run.** In section 4, the clause on
  `rollproof-go-install.yml` ends "and it ran on <the run's date> (`docs/github-actions.md`,
  section 9)", not "and it has not run yet (<a date>)". Its sentence is one row of kind
  `job`, `source` as in Step 5: `text`, the whole sentence; `replaces`, its sentence in
  `git show cfd7e76:docs/testing.md`. It takes the place of Task 8's row that holds "has not run
  yet".

- [ ] **Step 8: Run the checks.** With the page's path:
  ```
  bun PLAN/checks/check.ts placed docs/how-it-works.md
  bun PLAN/checks/check.ts pages docs/how-it-works.md
  bun PLAN/checks/check.ts sections
  ```
  Each ends `Result: PASS`. A line of the task's that `pages` names gets its row. A `sections`
  finding means a cited heading moved: undo that change.

- [ ] **Step 9: Commit the page.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`. The message reads "Place the units of the old README in <path>". For the
  first:
  ```
  printf '%s\n' 'Place the units of the old README in docs/how-it-works.md' > WORK/msg-task10-how-it-works
  git add docs/how-it-works.md PLAN/new-sentences.jsonl PLAN/move-map.jsonl
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task10-how-it-works
  ```
  It lists the page and the map's files that changed, and nothing else.

**Done when:** the four pages are committed, Step 8 holds for each, and `WORK/two-rules` holds
two `n`.
