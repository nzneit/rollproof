# Tasks 7 and 8: the units; the outcome of each

Read the plan's `README.md`, the spec's sections 3, 4, 6 and 7, and the README at `BASE` whole
(`git show cfd7e76:README.md`). Task 8 also reads the four pages that receive units. Task 7 rests
on Task 5. Task 8 rests on Task 7 and stops once for the maintainer.

### Task 7: The units

**Files:**
- Create: `PLAN/checks/split.ts`, `PLAN/move-map.jsonl`
- Test: `PLAN/checks/split.test.ts`
- Create, outside the repository: `WORK/units`

**Interfaces:**
- Consumes: `Unit`, `loadMap` and `cover` (Task 5); `blocks(text)` and `sentences(block)` of
  `PLAN/checks/markdown.ts` (Task 5).
- Produces: `module docs/plans/2026-12-03-readme-landing-page/checks/split.ts`
  The command bun PLAN/checks/split.ts. It reads README.md at BASE with
  git show and prints its units in order, one Unit a line as JSON: n,
  section, kind, text, and lead for an item that a unit above leads into.
  It gives no outcome. When git fails, it prints nothing and exits 2.
- Produces: `split(readme: string): Unit[]`
  The units of one README, in order, with n from 1. Every line that is
  not blank is in exactly one unit. It reads no file.
- Produces: `PLAN/move-map.jsonl`
  The units of the README at BASE, checked by cover and read once by
  hand. Task 8 fills the other fields of each row.
- Produces: `WORK/units`
  Two lines: the count of the last run of cover, and the number of
  corrections made by hand.

- [ ] **Step 1: Write the tests that fail.** Create `PLAN/checks/split.test.ts`, with `bun:test`.
  1. *Each kind.* `split` of this sample of twelve lines returns these ten units, by `toEqual`:
  ````
  ## Status
  Nothing is released. The design is the source. What works now:

  - creates its own kind cluster
  - **Pass.** All four hold. The list is below.

  ```sh
  go build ./...
  ```
  | Window | Result |
  | --- | --- |
  | steady | pass |
  ````
  ```
  {"n":1,"section":"Status","kind":"heading","text":"## Status"}
  {"n":2,"section":"Status","kind":"sentence","text":"Nothing is released."}
  {"n":3,"section":"Status","kind":"sentence","text":"The design is the source."}
  {"n":4,"section":"Status","kind":"sentence","text":"What works now:"}
  {"n":5,"section":"Status","kind":"item","text":"- creates its own kind cluster","lead":4}
  {"n":6,"section":"Status","kind":"item","text":"- **Pass.** All four hold.","lead":4}
  {"n":7,"section":"Status","kind":"item","text":"The list is below."}
  {"n":8,"section":"Status","kind":"code","text":"```sh\ngo build ./...\n```"}
  {"n":9,"section":"Status","kind":"row","text":"| Window | Result |\n| --- | --- |"}
  {"n":10,"section":"Status","kind":"row","text":"| steady | pass |"}
  ```
  2. *Cover.* `cover(split(sample), sample)` has no finding, and `counted` is 10.
  3. *A lead inside an item.* This sample gives four units of `kind` `item` and `section` `""`.
     The first two have no `lead`. The last two have `lead` 2.
  ```
  - **Not verified.** The run could not judge. Among the causes:

    - the configuration was rejected;
    - or the run was interrupted.
  ```

- [ ] **Step 2: See them fail.** `bun test PLAN/checks/split.test.ts` names `./split.ts` in an
  error, and no test passes.

- [ ] **Step 3: Write `split`.** Create `PLAN/checks/split.ts`, with `split` and the module, each
  with its interface comment from the Interfaces block. The rules, in this order:
  - A code block, fences included, as `blocks` finds it, is one `code`. Its lines are joined by
    `\n`, unchanged.
  - A line that begins with `#` is one `heading`.
  - The first two lines of a table are one `row`, joined by `\n`. Each later line is one `row`.
  - A line that begins with `-`, or with a number and `.`, starts an item. `sentences` cuts it,
    and each piece is one `item`. The marker stays on the first.
  - Any other run of lines is a paragraph. Each piece that `sentences` gives is one `sentence`.
  - A piece that is only a bold label, as `**Pass.**`, joins the next. Leading spaces are dropped
    from every `text` but a code block's.
  - `section` is the words of the nearest `##` or `###` heading above the unit, or of the unit
    itself. Above the first `##`, `# rollproof` included, it is `""`.
  - The first unit of an item gets `lead` when its first letter after the marker is small, or it
    does not end in `.`, `?`, `!` or `:`. `lead` is the `n` of the nearest unit above with none.
    It also gets `lead` when the unit just above its list ends in `:`; `lead` is then that unit,
    and a nested list does not pass it to the next item one level up.
  - The command reads `git show cfd7e76:README.md` with `Bun.spawnSync`, only when
    `import.meta.main` is true.

- [ ] **Step 4: See them pass.** `bun test PLAN/checks/split.test.ts` shows `3 pass` and `0 fail`.
  Then `bun test PLAN/checks` shows `0 fail`.

- [ ] **Step 5: Make the map.** Write the count from `cover`'s `Counted:` line into `WORK/units`:
  ```
  bun PLAN/checks/split.ts > PLAN/move-map.jsonl
  bun PLAN/checks/check.ts cover
  printf '%s\n' '<count>' > WORK/units
  ```
  `cover` ends `Result: PASS (cover)`, and the count is near 500. On a `FAIL`, correct `split.ts`
  and add a test for the case. Do not edit the map to pass.

- [ ] **Step 6: Read the map, and correct it by hand.** Read every row against the README at
  `BASE`. A unit is one sentence, from its start to its final mark. A full stop inside a version,
  a number, a file name, a link or backticks ends nothing.
  - *One sentence in two rows:* join the second's `text` to the first, delete the second, and
    point any `lead` of the second at the first.
  - *Two sentences in one row:* cut it in two. The second row takes the old `n` plus 0.5.

  Each join or cut is one correction. Then renumber, check and count:
  ```
  bun -e 'const fs=require("fs");const f="docs/plans/2026-12-03-readme-landing-page/move-map.jsonl";const u=fs.readFileSync(f,"utf8").trim().split("\n").map(l=>JSON.parse(l));const m=new Map(u.map((x,i)=>[x.n,i+1]));for(const x of u){x.n=m.get(x.n);if(x.lead!==undefined)x.lead=m.get(x.lead)}fs.writeFileSync(f,u.map(x=>JSON.stringify(x)).join("\n")+"\n")'
  bun PLAN/checks/check.ts cover
  printf '%s\n' '<count>' '<corrections>' > WORK/units
  ```
  Each `lead` still names the right unit, and `cover` still ends `Result: PASS (cover)`.

- [ ] **Step 7: Commit.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`.
  ```
  printf '%s\n' 'Split the README at cfd7e76 into the units of the move map' > WORK/msg-task7
  git add PLAN/checks/split.ts PLAN/checks/split.test.ts PLAN/move-map.jsonl
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task7
  ```
  `git diff --cached --name-only` lists those three paths and nothing else.

**Done when:** the tests pass, and `cover` ends `Result: PASS (cover)` on the corrected map.

### Task 8: The outcome of each unit

**Files:**
- Modify: `PLAN/move-map.jsonl`
- Create: `PLAN/new-sentences.jsonl`, `PLAN/record.md`
- Create, outside the repository: `WORK/outcomes`, `WORK/reading`, `WORK/stale`

**Interfaces:**
- Consumes: Task 7's map; `NewSentence` and `loadNew` (Task 5); the checks `map` and `cover`.
- Produces: `PLAN/move-map.jsonl`
  Every unit with its outcome and each field that its outcome needs.
  Tasks 9 to 11 build from it. They change only now and changed, and
  Task 11 writes instead for the two rows on the workflow.
- Produces: `PLAN/new-sentences.jsonl`
  The sentences that pull request 1 wrote. Tasks 9 to 11 add theirs.
- Produces: `PLAN/record.md`
  Begins with the first reading and the maintainer's rulings. Task 12
  finishes it.
- Produces: `WORK/outcomes`
  The rows of each outcome and of each kind of change, one count a line.

- [ ] **Step 1: Go section by section.** Take the map in the order of the old README, one
  `section` at a time. The guide is the spec's map (spec, 6). A place is a path and a heading's
  words, as `4. The report`. A unit that stays, is short or is copied names in `in` the heading
  of the new README that it will stand under: one of the eleven of Task 11's file, or `rollproof`
  for the top (spec, 4). The guide's pages, by section:
  - Status: `docs/testing.md`, 2 and 4. Why it exists: `docs/background.md`, 2 and 3.
  - How one run works, The three verdicts, What a pass shows: `docs/how-it-works.md`, 2, 4, 6.
  - What you need: `docs/first-run.md`, 2. First run: the same page, 3 to 6, and
    `docs/configuration.md`, 2 to 6, for the file.
  - Before you run it: `docs/registries.md`, 4 and 6; `docs/github-actions.md`, 5 and 8.
  - Ways to adopt it and its case: `docs/github-actions.md`, 9; `docs/configuration.md`, 5 and 6.
  - On GitHub Actions: `docs/github-actions.md`, 2 to 7. Project records: `docs/background.md`, 4.

- [ ] **Step 2: Give each unit its outcome.** Ask these in order. The first that fits decides.
  1. *A heading:* `retired`, `why` `heading`, and `instead` the new heading that takes its matter,
     or `""`. `# rollproof` and `## Status` stay.
  2. *A unit that only points:* "On this page"; line 7, on `docs/how-it-works.md`; a sentence
     whose one claim is what another section or page holds, when a closing line or a row of
     "Documentation" links that page. `retired`, `why` `points`, `instead` `""`.
  3. *The sentences of line 283 that begin "But no workflow" and "None was run":* `retired`,
     `why` `false`, `instead` "the dated sentence of Use it in CI". Task 11 writes that sentence.
  4. *A code block:* `copied` for the six commands (`docs/first-run.md`, `3. The commands`) and
     the diagram (`docs/how-it-works.md`, `2. One run, step by step`). `short` for the report:
     its table of windows stays, and the whole `moves` to `docs/first-run.md`, `4. The report`.
     `stays` for the `rollproof.yaml` of the design's case. `moves` for the first run's file, to
     `docs/configuration.md`, `2. The first run's file`.
  5. *A unit that the spec's section 4 keeps whole:* `stays`. If its design link goes to the
     closing line, `now` drops it, with `changed` `citation`.
  6. *A unit that the README keeps in fewer words:* `short`, with the short form. It keeps the
     qualifiers that change the claim, and the marks. The full unit `moves`, or is `there` when
     rule 7 holds.
  7. *A unit whose claim a page makes already:* `there`, with the `quote`, only when that one
     sentence carries every claim, qualifier, date and mark of the unit. Else the unit `moves`.
  8. *Every other unit:* `moves`, to the page of the guide, under the heading of "The headings of
     the pages" whose subject is the unit's.

  Where the spec fixes a place, it decides:
  - The five terms stay as rows of a table in "How a run works", with `changed` `form`.
  - "Status" keeps all but the four items of what has run on Docker. "The whole suite under both
    Helm majors" moves to `2. The suite`, and the other three to `4. The workflows`.
  - The masking forms are `there`, in `docs/registries.md`, `6. What is masked`.
  - Of line 352, the working name stays in "Status", and the check of the name moves to
    `docs/background.md`, `4. The name`.
  - The three sentences of line 354, on the split and the commit map, stay in "Documentation".
  - The four places where the tool cannot be used stay whole.

- [ ] **Step 3: Fill `cite`, `now` and `changed`.** `cite` is `beside` when the unit keeps a
  citation next to it, in the README or on a page; `closing` when the closing line of its README
  section names its source; `none` when it never had one. For a unit at the top of the page, the
  closing line is that of "How a run works". A unit in the README whose claim no linked page
  states keeps its citation `beside`, as the sentence on the failure budget does. A citation that
  is no link to the design, as a proof, a page or a run, stays beside the unit.

  Write `now` only when the words change, with each kind of change in `changed`:
  - `pointer` for "above", "below", "this page" or "the next section": name the place instead;
  - `reference` for a sentence that names the page it now stands on, or a section of the old
    README: write a section's number, or the new section's name;
  - `form` for a unit set as a row or an item. An item that moves without its lead takes the
    lead's words, as "On Docker, on GitHub's hosted runners, the mirror job has run";
  - `citation` for a design link that is removed, or set in the page's form, as
    "(design, section 8, "Paths")".

  The marks "run", "read" and "not run", and each date, stay in every form. Each `short` and
  `now` keeps the style rules. A stale claim keeps its words; write its `n` into `WORK/stale`.

- [ ] **Step 4: Start `PLAN/new-sentences.jsonl`.** Each sentence that these changed is one line,
  in the file's words: `git diff cfd7e76 -- docs/testing.md` and
  `git diff cfd7e76 -- docs/specs/2026-11-13-rollproof-design.md`. In `docs/testing.md`, the
  sentence of section 4 that gained the clause on the workflow is one row: `kind` `job`, `source`
  `.github/workflows/rollproof-go-install.yml`, `text` the whole sentence as it stands, and
  `replaces` the whole sentence at `BASE`. The sentence added to the tool's design is a row of
  `kind` `amends` and `source` "spec, 10". The sentence of dates is another, whose `replaces` is
  that sentence at `BASE`.

- [ ] **Step 5: Verify, and count.** Run each:
  ```
  bun PLAN/checks/check.ts map
  bun PLAN/checks/check.ts cover
  bun -e 'const u=require("fs").readFileSync("docs/plans/2026-12-03-readme-landing-page/move-map.jsonl","utf8").trim().split("\n").map(l=>JSON.parse(l));const c={};const add=k=>{c[k]=(c[k]||0)+1};for(const x of u){add(x.outcome);for(const k of [].concat(x.changed??[]))add("changed "+k)}for(const k of Object.keys(c).sort())console.log(k+" "+c[k])' > WORK/outcomes
  ```
  `map` ends `Result: PASS (map)`, with a `Skipped:` line for each of the three new pages. `cover`
  ends `Result: PASS (cover)`. The outcomes add up to the first line of `WORK/units`.

- [ ] **Step 6: The first reading.** Write the rows to read, and count them:
  ```
  bun -e 'const u=require("fs").readFileSync("docs/plans/2026-12-03-readme-landing-page/move-map.jsonl","utf8").trim().split("\n").map(l=>JSON.parse(l));for(const x of u){const c=[].concat(x.changed??[]);if(x.outcome==="short"||x.outcome==="there"||c.some(k=>k!=="citation"))console.log(JSON.stringify(x))}' > WORK/reading
  wc -l WORK/reading
  ```
  Start one agent that did not write the map, on an Opus model at high effort. Give it
  `WORK/reading`, the README at `BASE`, the four pages, and these words: "For each row, compare
  `text` with `short`, `quote` or `now`. Write one line: the `n`, then `same`, or `lost` or `added`
  and the claim, qualifier, date or mark." Begin `PLAN/record.md` with `## The first reading`:
  the date, the model and effort from the run's record, the rows read and named, the lines.

- [ ] **Step 7: Stop for the maintainer.** Ask: "The first reading names these rows. How do you
  rule on each?" Show each named line. Write each ruling after its line in `PLAN/record.md`, and
  change each row as ruled. Then `map` and `cover` each end `Result: PASS` again.

  **State while it waits:** the three files are in the working tree. Nothing is committed.

- [ ] **Step 8: Commit.** `go tool floor fix`, then `go tool floor check`, which ends
  `Result: PASS`.
  ```
  printf '%s\n' 'Give every unit of the old README its outcome, and record the first reading' > WORK/msg-task8
  git add PLAN/move-map.jsonl PLAN/new-sentences.jsonl PLAN/record.md
  git diff --cached --name-only
  git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task8
  ```
  `git diff --cached --name-only` lists those three paths and nothing else.

**Done when:** `map` and `cover` end `PASS`, and the maintainer has ruled on every named row.
