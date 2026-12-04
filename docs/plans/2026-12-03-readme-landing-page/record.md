# The README as a landing page: the record

## The first reading

**What was checked.** Whether a short form, a quoted sentence of a page, or a unit's new words say
the same as the unit of the README at `cfd7e76` (spec, section 8, "A short form says the same"). The
rows read are every row of `move-map.jsonl` whose outcome is `short` or `there`, and every row whose
`changed` holds a kind other than `citation`: 115 rows.

**The reader.** One agent that did not write the map, on an Opus model at high effort; the model and
the effort are read from the run's record. It read each row beside the README at `cfd7e76`, and each
quote beside its sentences on its page. It did not read the plan, the spec or a report.

**Its instruction.** "For each row, compare `text` with `short`, `quote` or `now`. Write one line:
the `n`, then `same`, or `lost` or `added` and the claim, qualifier, date or mark." It was also told
three things that are no loss: a link to the design that is removed or put in words, which the check
`placed` reads; a list marker, bold marks and the bars of a table; and words of a quoted sentence
beyond the unit's. Where several rows share one new form, it marked the words that another unit of
the old README holds as "the old README says it", and words that the old README holds nowhere as
"new".

**The command** that wrote the rows to read, from the repository's root:

```
bun -e 'const u=require("fs").readFileSync("docs/plans/2026-12-03-readme-landing-page/move-map.jsonl","utf8").trim().split("\n").map(l=>JSON.parse(l));for(const x of u){const c=[].concat(x.changed??[]);if(x.outcome==="short"||x.outcome==="there"||c.some(k=>k!=="citation"))console.log(JSON.stringify(x))}' > WORK/reading
```

**The result.** 118 lines for the rows read: 80 `same`, 10 `lost`, 3 `added (new)`, 23 `added (the
old README says it)` and 2 `unsure`. It named 35 rows. The date: 2026-12-03.

**The rulings.** The maintainer ruled on 2026-12-04, on the lines below with the controller's advice
on each beside them, in these words: "accept all as advised". So every line is accepted but one: the
second line of row 36, whose short form is changed.

**The lines that are not `same`,** as the reader wrote them, each with the maintainer's ruling:

- 6: unsure: the text's "**Five words.**" lead, which counts the terms, is not in the table row, and
  from the rows alone I cannot tell whether the new README keeps that count.
  **Ruling:** Accepted. The label "Five words." goes; the table shows the five terms as its five
  rows, and the count is no claim about the tool.
- 7: added (the old README says it: "A run has an install window"; "Each window is judged apart";
  "The settle time after a transition"): the other three sentences of the window's definition, which
  share the table row.
  **Ruling:** Accepted. The four sentences of the window's definition share one row of the table,
  and each added word is another of those sentences.
- 8: added (the old README says it: "*A window* is one of the spans"; "Each window is judged apart";
  "The settle time after a transition"): the other three sentences of the window's definition, which
  share the table row.
  **Ruling:** Accepted. The four sentences of the window's definition share one row of the table,
  and each added word is another of those sentences.
- 9: added (the old README says it: "*A window* is one of the spans"; "A run has an install window";
  "The settle time after a transition"): the other three sentences of the window's definition, which
  share the table row.
  **Ruling:** Accepted. The four sentences of the window's definition share one row of the table,
  and each added word is another of those sentences.
- 10: added (the old README says it: "*A window* is one of the spans"; "A run has an install
  window"; "Each window is judged apart"): the other three sentences of the window's definition,
  which share the table row.
  **Ruling:** Accepted. The four sentences of the window's definition share one row of the table,
  and each added word is another of those sentences.
- 11: added (the old README says it: "It sends requests to the workload during the run"): the
  probe's second sentence, which shares the table row.
  **Ruling:** Accepted. The probe's two sentences share one row of the table.
- 12: added (the old README says it: "*The probe* is rollproof's own client"): the probe's first
  sentence, which shares the table row.
  **Ruling:** Accepted. The probe's two sentences share one row of the table.
- 14: added (the old README says it: "It holds the probe's raw lines"): the evidence's second
  sentence, which shares the table row.
  **Ruling:** Accepted. The evidence's two sentences share one row of the table.
- 15: added (the old README says it: "*The evidence* is the folder"): the evidence's first sentence,
  which shares the table row.
  **Ruling:** Accepted. The evidence's two sentences share one row of the table.
- 36: added (the old README says it: "the tests under the build tag `cluster`"; "the mirror job";
  "and the action's own test"): the short folds three items of the list into its lead.
  **Ruling:** Accepted. The short form holds its lead and three items of the lead's list, all of
  them words of the old README; the items stand in full on `docs/testing.md`.
- 36: unsure: the short's "the `cluster` tests" does not carry the item's "of five packages" and may
  read as true of more tests, but that qualifier is another row's (the item), so I am unsure whether
  it counts as a loss here.
  **Ruling:** Changed. The short form gains "of five packages" and loses "also", so that it claims
  no more tests than the item does: "On Docker, on GitHub's hosted runners, the `cluster` tests of
  five packages, the mirror job and the action's own test have run", with the three proof records
  after it as before.
- 38: added (the old README says it: "On Docker, on GitHub's hosted runners, the following have
  run"): the lead's place, "On Docker, on GitHub's hosted runners", and its three proof records, set
  into the item's sentence.
  **Ruling:** Accepted. The item goes to another section of `docs/testing.md` than its lead, so it
  carries the lead's place and its proof records.
- 53: added (the old README says it: "Two experiments on 2026-11-12"): "In the experiments of
  2026-11-12", the date and source of the figure.
  **Ruling:** Accepted. The words name the experiments and their date in place of a pointer, and the
  old README gives both.
- 82: lost: the pointer "The next section gives the three verdicts"; the quote names neither the
  next section nor three verdicts (the page gives them in its section 4, not in this sentence).
  **Ruling:** Accepted. The words that are lost only point to the next section; the README gives the
  three verdicts under "Verdicts and exit codes".
- 101: added (the old README says it: "`rollproof run` exits with 0 for pass"): the exit code "0" in
  the table row.
  **Ruling:** Accepted. The row of the table holds the verdict's exit code, which the old README
  gives in its sentence on exit codes.
- 102: added (the old README says it: "- Downtime was seen in a transition's window."; "- A
  transition stalled."; "- The command that performs a deploy"; "`rollproof run` exits with 0 for
  pass, 1 for fail"): the three items and the exit code "1", which share the table row.
  **Ruling:** Accepted. The lead, its three items and the exit code share one row of the table.
- 103: added (the old README says it: "- **Fail.** One of the following happened"; "- A transition
  stalled."; "- The command that performs a deploy"; "`rollproof run` exits with 0 for pass, 1 for
  fail"): the lead, the other two items and the exit code "1", which share the table row.
  **Ruling:** Accepted. The lead, its three items and the exit code share one row of the table.
- 104: added (the old README says it: "- **Fail.** One of the following happened"; "- Downtime was
  seen in a transition's window."; "- The command that performs a deploy"; "`rollproof run` exits
  with 0 for pass, 1 for fail"): the lead, the other two items and the exit code "1", which share
  the table row.
  **Ruling:** Accepted. The lead, its three items and the exit code share one row of the table.
- 105: added (the old README says it: "- **Fail.** One of the following happened"; "- Downtime was
  seen in a transition's window."; "- A transition stalled."; "`rollproof run` exits with 0 for
  pass, 1 for fail"): the lead, the other two items and the exit code "1", which share the table
  row.
  **Ruling:** Accepted. The lead, its three items and the exit code share one row of the table.
- 106: added (the old README says it: "`rollproof run` exits with 0 for pass, 1 for fail and 2 for
  not verified"): the exit code "2" in the table row.
  **Ruling:** Accepted. The row of the table holds the verdict's exit code, which the old README
  gives in its sentence on exit codes.
- 151: added (new): "A run needs one of the two drivers" widens the lead's "To make the first run
  below you need" to every run, which the old README implies but does not say.
  **Ruling:** Accepted. The short form stands under the requirements of any run, where "the first
  run below" would point at nothing; the page's heading, "What any run needs, on a laptop or on a
  runner", says the same.
- 160: added (the old README says it: "When a run uses the commands driver, your commands can call
  other programs"): the condition "When a run uses the commands driver" and "the programs that your
  commands call", taken from the item's sentence before.
  **Ruling:** Accepted. The condition and the programs are named from the sentence before, in place
  of "Those programs".
- 161: lost: the heading's need "A processor and a Kubernetes version to trust"; the short keeps
  only the processor and drops "a Kubernetes version" and "to trust".
  **Ruling:** Accepted. The full item stands on `docs/first-run.md`, section 2, and row 163 keeps
  the Kubernetes version in the same section of the README.
- 193: lost: "It has a handful of Services, and its nodes stop sending new connections to a stopping
  pod within about a second", with its qualifier "within about a second"; the short keeps only the
  bold heading.
  **Ruling:** Accepted. The README holds the limit's label as its one line, and the full item stands
  on `docs/how-it-works.md`, section 6.
- 196: lost: "The probe sees a pod that takes traffic before that pod can serve"; the short keeps
  only the bold heading.
  **Ruling:** Accepted. The README holds the limit's label as its one line, and the full item stands
  on `docs/how-it-works.md`, section 6.
- 200: lost: "There is no real network between them, no real node capacity and no cloud load
  balancer"; the short keeps only the bold heading.
  **Ruling:** Accepted. The README holds the limit's label as its one line, and the full item stands
  on `docs/how-it-works.md`, section 6.
- 202: lost: the short "- **The probe has one place.**" does not carry "The probe runs on one node
  of the cluster" (the quote does carry it).
  **Ruling:** Accepted. The README holds the limit's label as its one line, and the page's sentence
  that the row quotes says where the probe runs.
- 205: lost: "The tool makes sure of only two things: the probe ran, and it reported"; the short
  keeps only the bold heading.
  **Ruling:** Accepted. The README holds the limit's label as its one line, and the full item stands
  on `docs/how-it-works.md`, section 6.
- 250: added (the old README says it: "These commands ran on 2026-11-28 from a clone on a machine of
  16 CPUs"): "a machine of 16 CPUs with rootless nerdctl", named in place of the pointer.
  **Ruling:** Accepted. The machine is named in place of a pointer to the words after the block, and
  the old README gives its 16 CPUs and its rootless nerdctl.
- 250: lost: the pointer "the machine described after the block" carried "Go 1.27.3", "rootless
  nerdctl 2.4.2" and "Helm 4.3.2 on the `PATH`", the conditions of the 2 min 18.2 s, which the short
  does not name.
  **Ruling:** Accepted. The versions of Go, nerdctl and Helm stand on `docs/first-run.md`, section 6
  (row 301), and the full sentence in section 3; the short form keeps the time, the machine, the
  mark and the date.
- 271: lost: every line of the report but the table of windows, among them "PASS orders (Helm) on
  Kubernetes v1.37.0 in kind", the releases, images and probe lines, the install's "3,196 checks, 8
  failed (refused 6, timeout 2), the last 14.3 s before the steady window", and the transition table
  ("2 of 2", quickest stop "5.8 s" and "5.4 s").
  **Ruling:** Accepted. The README shows the report's table of windows, and the whole report stands
  on `docs/first-run.md`, section 4.
- 338: lost: "a step whose script is `exec rollproof run`" and that the job "can then run the tool"
  after its `go install`; the short keeps only "with `exec`".
  **Ruling:** Accepted. The full sentence stands on `docs/github-actions.md`, section 9.
- 338: added (the old README says it: "Without `exec`, the step's shell gets GitHub's signals"): the
  short is an instruction, "Start the tool with `exec`", where the text says only that the job can
  run such a step.
  **Ruling:** Accepted. The short form is an instruction, and the old README gives its reason in the
  sentence on a step without `exec`.
- 412: added (the old README says it: "\"Read\" marks a statement"; "A date is the day of the run"):
  the other two sentences of the marks, which share the one sentence.
  **Ruling:** Accepted. The three sentences on the marks are one sentence, as the spec's section 7
  asks.
- 413: added (the old README says it: "\"Run\" marks a statement"; "A date is the day of the run"):
  the other two sentences of the marks, which share the one sentence.
  **Ruling:** Accepted. The three sentences on the marks are one sentence, as the spec's section 7
  asks.
- 414: added (the old README says it: "\"Run\" marks a statement"; "\"Read\" marks a statement"):
  the other two sentences of the marks, which share the one sentence.
  **Ruling:** Accepted. The three sentences on the marks are one sentence, as the spec's section 7
  asks.
- 415: added (new): three more pages, "`docs/first-run.md`, `docs/configuration.md` and
  `docs/background.md`", are said to name at their start the sections of the design they are written
  from.
  **Ruling:** Accepted. The spec's section 6 says that this sentence changes for the new pages, and
  the sentence is true once each new page has the opening that Task 9 writes.
- 416: added (new): "Where the README and a page differ, the page wins", a rule that the old README
  does not state.
  **Ruling:** Accepted. The first half is the one new rule of the spec (section 7), which the
  maintainer approved with the spec; Task 11 records it as its `authority` row.

## The checks

The script checks, the search and the floor ran on 2026-12-04 on the branch `readme-landing-page-2`
at `fc1ce5d` first, and each ended `Result: PASS`. The cold reader then failed on one task, and
commit `d2ae367` made the one correction ("The answers can be found" says what and why). The
checks ran again on `d2ae367`, and this record holds that second run. The second reader, the
reviewer and the first three cold readers of the new README read the tree at `fc1ce5d`. Each
section says what the correction changes for them.

Each command ran from the repository's root, and `git status --porcelain` printed nothing before
the first of each run. Each command ran alone. `WORK` is a folder that git ignores, and each check
wrote what it printed to a file there. A line that a check printed is copied whole in a code
block. Each command that ends `&& echo 'exit code 0'` printed `exit code 0`, so each of those
checks exited 0.

### The move map covers the README

**What was checked.** That the units of `move-map.jsonl`, joined in order, equal the README at
`cfd7e76`, with white space made uniform, and that each code block is the same byte for byte. The
check `cover` counts units.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts cover > WORK/check-cover && echo 'exit code 0'
```

**The result,** as printed. It printed no `Skipped:` line.

```
Counted: 435
Result: PASS (cover)
```

The date: 2026-12-04.

### Each unit is where the map says

**What was checked.** Two checks. `map` confirms that each row of `move-map.jsonl` and of
`new-sentences.jsonl` has the fields that its outcome needs, that each place it names is a heading
of its page, and that each `quote` stands on its page; it counts rows. `placed` confirms that the
words of each unit that stays, is short, moves or is copied stand under the heading that its row
names, in the README or on its page, and are not in that file twice; it counts the units that it
looked for.

**The commands:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts map > WORK/check-map && echo 'exit code 0'
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts placed > WORK/check-placed && echo 'exit code 0'
```

**The results,** as printed, `map` first. Neither printed a `Skipped:` line.

```
Counted: 575
Result: PASS (map)
```

```
Counted: 415
Result: PASS (placed)
```

The date: 2026-12-04.

### A short form says the same

The first reading, on the move map, stands above, under "The first reading". The second reading,
on the finished pages, follows.

**What was read.** The rows of `move-map.jsonl` whose outcome is `short` or `there`, or whose
`changed` holds `pointer`, `reference` or `form`, and the sentences of `new-sentences.jsonl` of the
kind `restates`: 122 lines, 116 rows and 6 sentences. Step 4's two commands wrote them, at
`fc1ce5d`:

```
jq -c 'select(.outcome == "short" or .outcome == "there" or ((.changed // []) | tostring | test("pointer|reference|form")))' docs/plans/2026-12-03-readme-landing-page/move-map.jsonl > WORK/reading-rows
jq -c 'select(.kind == "restates")' docs/plans/2026-12-03-readme-landing-page/new-sentences.jsonl >> WORK/reading-rows
```

**The reader.** One new agent that wrote neither the map nor the first reading, on an Opus model at
high effort. The run's record gives the model `opus` and the effort `high`, and each of its turns
names the model `claude-opus-5-5`. It read the tree at `fc1ce5d`, and wrote one line for each of
the 122 lines.

**Its instruction,** in the plan's words:

> Each line is a unit of the old README, as JSON. Read its "text" beside its words now, in
> README.md and under "heading" on "page": its "short", "quote" or "now". A line whose "kind" is
> "restates" is a sentence of the new README: read it beside the unit whose "n" is its "source",
> in docs/plans/2026-12-03-readme-landing-page/move-map.jsonl. Change no file. For each, write
> its "n" or its "text", then "same" or each claim, qualifier, date or mark lost or added.

Its brief added what the words mean: the fields of a row, what a claim, a qualifier, a date and a
mark are, and the three things that are no loss, as in the first reading. It also asked for the
second look that tells `added (the old README says it)` from `added (new)`, and told the reader to
judge meaning, to read every line, and to read none of the plan's other files, the spec or a
report.

**The result,** counted from the reader's file: 122 lines, 94 `same`, 22 `added (the old README
says it)`, 2 `added (new)`, 4 `lost` and 0 `unsure`. The date: 2026-12-04.

**The rows that changed since the first reading.** Among the rows read, rows 36, 121, 250 and 255
of the map changed after the first reading, and row 146 is read for the first time. Rows 121, 146
and 255 are `same`. Rows 36 and 250 each have one `added (the old README says it)` line, which
repeats a line of the first reading on the same row. The first reading's `unsure` line on row 36
and its `lost` line on row 250 do not recur. Row 121 was `there` at `fc1ce5d` and is `short` at
`d2ae367`; its `short`, its `quote` and its `text` are the same words, so its `same` holds for both.

**The lines that are not `same`,** 28, as the reader wrote them:

```
7: added (the old README says it: "A run has an install window"): the window row also holds n8, and n9 ("Each window is judged apart") and n10 ("The settle time after a transition"), all in the old README.
8: added (the old README says it: "*A window* is one of"): the window row also holds n7, and n9 ("Each window is judged apart") and n10 ("The settle time after a transition"), all in the old README.
9: added (the old README says it: "*A window* is one of"): the window row also holds n7, and n8 ("A run has an install window") and n10 ("The settle time after a transition"), all in the old README.
10: added (the old README says it: "*A window* is one of"): the window row also holds n7, and n8 ("A run has an install window") and n9 ("Each window is judged apart"), all in the old README.
11: added (the old README says it: "It sends requests to the workload"): the probe row also holds n12.
12: added (the old README says it: "*The probe* is rollproof's own client"): the probe row also holds n11.
14: added (the old README says it: "It holds the probe's raw lines"): the evidence row also holds n15.
15: added (the old README says it: "*The evidence* is the folder"): the evidence row also holds n14.
36: added (the old README says it: "- the tests under the build tag `cluster`"): the short folds in three items of the old list, the `cluster` tests of five packages, "the mirror job" and "the action's own test", all in the old README.
53: added (the old README says it: "Two experiments on 2026-11-12"): the short names the date, "In the experiments of 2026-11-12", which the unit carried only through the sentences before its list.
82: lost: the pointer to the verdicts, "The next section gives the three verdicts"; the quote says only that rollproof decides the verdict, and no sentence near it points to section 4 of the page, which gives them.
101: added (the old README says it: "`rollproof run` exits with 0 for pass"): the row gives pass the exit code 0.
102: added (the old README says it: "- Downtime was seen in a"): the row holds the three causes of n103, n104 ("A transition stalled") and n105 ("The command that performs a deploy"), and the exit code 1 ("`rollproof run` exits with 0 for pass, 1 for fail").
103: added (the old README says it: "- A transition stalled."): the row also holds the lead n102, the causes of n104 and n105 ("The command that performs a deploy"), and the exit code 1 ("`rollproof run` exits with 0 for pass, 1 for fail").
104: added (the old README says it: "- Downtime was seen in a"): the row also holds the lead n102, the causes of n103 and n105 ("The command that performs a deploy"), and the exit code 1 ("`rollproof run` exits with 0 for pass, 1 for fail").
105: added (the old README says it: "- Downtime was seen in a"): the row also holds the lead n102, the causes of n103 and n104 ("A transition stalled"), and the exit code 1 ("`rollproof run` exits with 0 for pass, 1 for fail").
106: added (the old README says it: "`rollproof run` exits with 0 for pass"): the row gives not verified the exit code 2.
250: added (the old README says it: "These commands ran on 2026-11-28"): the short names the machine, "a machine of 16 CPUs with rootless nerdctl", where the unit said only "the machine described after the block".
338: added (the old README says it: "Without `exec`, the step's shell gets"): the short makes a rule, "Start the tool with `exec`.", where the unit says only that a job "can then run the tool" with `exec rollproof run`.
412: added (the old README says it: "\"Read\" marks a statement that was"): the shared sentence also holds n413 and n414 ("A date is the day of").
413: added (the old README says it: "\"Run\" marks a statement that was"): the shared sentence also holds n412 and n414 ("A date is the day of").
414: added (the old README says it: "\"Run\" marks a statement that was"): the shared sentence also holds n412 and n413 ("\"Read\" marks a statement").
415: added (new): the sentence now also claims that "`docs/first-run.md`, `docs/configuration.md` and `docs/background.md`" each say at their start which sections of the design they are written from (true of the three pages, but the old README says it of none of them).
416: added (new): a rule of precedence, "Where the README and a page differ, the page wins", that the old README says nowhere.
"The tool builds from its source": added (the old README says it: "What works now, on Linux"): the claim that the tool "runs today", without that sentence's qualifier "on Linux".
"Use a Linux runner.": lost: the qualifier "in the first release of the tool" of the source unit.
"The tool cannot run from a": lost: the qualifier of the unit's lead, "in the first release of the tool".
"It also cannot run on a": lost: the qualifier of the unit's lead, "in the first release of the tool".
```

**The rulings.** The maintainer ruled on 2026-12-04 ("The maintainer's rulings at the stop",
below).

- Twenty-four lines name on the same row what a line of the first reading named, and the ruling
  under "The first reading" above holds for each: rows 7, 8, 9, 10, 11, 12, 14, 15, 36, 53, 82,
  101, 102, 103, 104, 105, 106, 250, 338, 412, 413, 414, 415 and 416. For rows 36, 250 and 338,
  it is the ruling on the first reading's `added` line.
- "The tool builds from its source": the sentence of the status note has no "on Linux". The
  advice: these are the spec's own words for the note (spec, section 4), and "Try it on your
  machine", the first section, opens with "The tool runs on Linux only in the first release of
  the tool." Accepted by the maintainer on 2026-12-04.
- "Use a Linux runner.": it has no "in the first release of the tool" of row 136. "The tool cannot
  run from a": it has no "in the first release" of its lead, row 175. "It also cannot run on a":
  as the line before. The advice for the three: the spec's rule 4 (section 5) has these words
  without the qualifier, and "Requirements and limits", to which the next line of the README
  points, keeps the full list under "The tool cannot be used, in its first release:". Accepted by
  the maintainer on 2026-12-04.

### Nothing new is claimed

**What was checked.** That each sentence and each code block of the README and of the three new
pages is placed in that file by a row of `move-map.jsonl` or of `new-sentences.jsonl`. The check
`fresh` counts sentences and code blocks.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts fresh > WORK/check-fresh && echo 'exit code 0'
```

**The result,** as printed. It printed no `Skipped:` line.

```
Counted: 440
Result: PASS (fresh)
```

On `fc1ce5d` it counted 439. The one more is the sentence that `d2ae367` added, which row 121 now
places in the README. The date: 2026-12-04.

### A page changes only as the map says

**What was checked.** That each difference between a page that existed at `cfd7e76`, or the tool's
design, and its text at `cfd7e76` is a unit of the map or a row of `new-sentences.jsonl`. The check
`pages` ran with no path, so it looked at every such page. It counts the sentences that differ.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts pages > WORK/check-pages && echo 'exit code 0'
```

**The result,** as printed:

```
Skipped: docs/registries.md has no difference
Counted: 77
Result: PASS (pages)
```

**The `Skipped:` line.** `docs/registries.md` did not change in this work, so it has no sentence
to compare. This command, run alone, exited 0, which says that the page is the same at `cfd7e76`
and at `HEAD`:

```
git diff --quiet cfd7e76 HEAD -- docs/registries.md
```

The date: 2026-12-04.

### The contents are near the top

**What was checked.** That the contents list of the README ends within its first 25 lines, and
that it has one link for each section of the README, "Use it in CI" among them. The list ends on
line 21. The check `top` counts sections.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts top > WORK/check-top && echo 'exit code 0'
```

**The result,** as printed. It printed no `Skipped:` line.

```
Counted: 11
Result: PASS (top)
```

The date: 2026-12-04.

### Links and anchors resolve

**What was checked.** That each relative link and each heading anchor in the README and in the
seven pages that this work wrote or changed (`docs/registries.md` among them) names a file and a
heading that exist. The check `links` makes each anchor as GitHub does. It counts links.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts links > WORK/check-links && echo 'exit code 0'
```

**The result,** as printed. It printed no `Skipped:` line.

```
Counted: 75
Result: PASS (links)
```

**The sample of the citations that moved,** for the reviewer. These commands give the rows whose
outcome is `moves` and whose words cite the design, and then every fifth of them:

```
jq -c 'select(.outcome == "moves" and (.text | test("rollproof-design.md|design, section"))) | .n' docs/plans/2026-12-03-readme-landing-page/move-map.jsonl > WORK/cited-moves
awk -v k=5 'NR % k == 1' WORK/cited-moves
```

The first command gives 29 rows. With `k` at 5, 4, 3 and 2, the second gives 6, 8, 10 and 15 rows.
No `k` gives 20, so the sample is every row, and no `k` applies. Its 29 `n`: 46, 47, 62, 66, 69,
85, 90, 92, 122, 133, 145, 148, 162, 172, 231, 240, 251, 256, 258, 259, 262, 268, 277, 279, 312,
320, 322, 334 and 335.

**The reviewer.** One new agent that wrote none of the README, the pages or the map, on an Opus
model at high effort. The run's record gives the model `opus` and the effort `high`, and each of
its turns names the model `claude-opus-5-5`. It read the tree at `fc1ce5d`; the correction of
`d2ae367` touches none of the 29 rows. Its instruction, in the plan's words:

> Change no file. Read README.md and the pages under docs/ that changed since cfd7e76. One line
> for each finding. (1) For each n, open the section of docs/specs/2026-11-13-rollproof-design.md
> that the unit's citation names where it now stands, as
> docs/plans/2026-12-03-readme-landing-page/move-map.jsonl gives it. Write n, then "supports" or
> what it does not.
> (2) Name each list of three or more items not set as a list.
> (3) Name each new or shortened sentence whose instruction is not alone with its condition first.
> (4) Name each code block that is not what a reader runs or writes, the diagram or the report.
> (5) For each Listed: line, write "right", or how it breaks the two phrases on the first release.
> (6) List each command that a reader types in a shell that the file lacks at cfd7e76.

Its brief added what the words mean: which pages count, how to find a unit and its citation, the
rule of the spec's section 7 for (3) and (4), what makes a `Listed:` line right for (5), and what
counts as a command for (6). It ended with the 29 `n` above and the seven `Listed:` lines of
`style`. Parts (2) to (5) stand under "The style rules hold", and part (6) under "The local
commands are the README's".

**Part (1), the citations that moved.** 26 of the 29 lines read `supports`. The other three, as the
reviewer wrote them:

```
47 does not support: section 3 uses "variant" but never defines it; "one configuration of the service and of its cluster that an experiment tried" is not in the section
90 supports in part: section 4 lists "the steady window was not clean" among the causes of not verified, but it does not give the reason "because the run had no clean start"
279 supports in part: section 8 shows that values are files and inline maps in the file, but it does not say that the report's "values: inline (image)" names an inline map's top-level key; section 10, "What a run writes", says that
```

**The ruling.** The advice: each unit's words and its citation are the old README's, moved
unchanged, and the spec's section 10 says that a claim found stale while it moves is not corrected
but reported to the maintainer. So the three are reported here and not corrected. Accepted by the
maintainer on 2026-12-04. By the plan, a finding in part (1) is a fail unless the maintainer
accepts it; these three are accepted, not passed.

The date: 2026-12-04.

### The citations by number still hold

**What was checked.** That each citation of a page and a section by number, in the README and in
the seven pages, names the heading that the cited page had for that number at `cfd7e76`. The check
`sections` counts citations.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts sections > WORK/check-sections && echo 'exit code 0'
```

**The result,** as printed:

```
Skipped: the comparison with BASE for docs/first-run.md, which BASE does not hold
Skipped: the comparison with BASE for docs/configuration.md, which BASE does not hold
Counted: 11
Result: PASS (sections)
```

**The `Skipped:` lines.** `docs/first-run.md` and `docs/configuration.md` are new pages, so
`cfd7e76` has no heading of theirs to compare; for each citation of them, the check still requires
one heading of the page that begins with the cited number. No citation by number names
`docs/background.md`, so the check printed no such line for it.

The date: 2026-12-04.

### Sentences about the README still hold

**What was checked.** Each mention of the README outside `docs/plans/`, `docs/proofs/` and
`docs/specs/`, and each of the nine items of the spec's section 6, under "Sentences about the
README elsewhere", read beside the new `README.md`.

**The command:**

```
git grep -n README -- . ':(exclude)docs/plans' ':(exclude)docs/proofs' ':(exclude)docs/specs'
```

**What it printed** on `d2ae367`, 24 lines, the same as on `fc1ce5d`:

```
.github/workflows/rollproof-proofs.yml:670:  #   - the engine's save format (docs/proofs/README.md, "Still unproved"): the images tests store
README.md:69:<!-- At the first release, this job and the job under "From the first release" change places. See the tool's design, section 14, point 34, and docs/plans/2026-12-03-readme-landing-page/README.md, "What this plan does, and what it leaves". -->
README.md:103:- **The pins are dated.** Dependabot changes the workflows' pins each week, and the README's pins do not follow.
README.md:325:Where the README and a page differ, the page wins; where a page and the design differ, the design wins.
cmd/rollproof/main_test.go:696:// exists (README "Interfaces between tasks").
docs/background.md:9:It is also written from the README at commit `cfd7e76`. Where the page and the design differ, the design wins. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.
docs/background.md:37:Its README describes one Go binary that waits for a Deployment's new revision while an HTTP probe checks the Service. The repository was created on 2026-08-18 and has no release.
docs/commit-map.md:5:The table was made from the map that `git-filter-repo` 2.47.0 wrote, with the short hashes git prints for this repository. 328 commits were carried. 65 were left out: each changed nothing the split kept, or was a merge that lost a parent. One of the 65 is cited by a document and has no row: `dd44bab`, a merge that `docs/plans/2026-11-17-install-window/README.md` cites. In the repository the project left, its tree is that of one of its parents, `79ea311`, which the split carried as `f652851`. So each difference that document names is read here with the file's path at the root: the first, from that merge to `d895b92` (here `a596fba`), as `git diff f652851 a596fba -- docs/specs/2026-11-13-rollproof-design.md`; the second, from `54566ed` to `c1c39fa` there (here `28ccbbe` to `0fd0f2d`), as `git diff 28ccbbe 0fd0f2d -- docs/specs/2026-11-13-rollproof-design.md`.
docs/configuration.md:13:It is also written from the README at commit `cfd7e76`. Where the page and the design differ, the design wins. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.
docs/configuration.md:22:# The first run of the README: the chart and the two images of the project's own test suite.
docs/examples/first-run.yaml:1:# The first run of the README: the chart and the two images of the project's own test suite.
docs/first-run.md:19:It is also written from the README at commit `cfd7e76`. Where the page and the design differ, the design wins. "Run" marks a statement that was executed, "read" one taken from a source and not executed, and a date is the day of either.
docs/first-run.md:28:  The status in the README says where each has run, and that Podman is not promised. On a machine with Podman alone, the tool finds Podman.
docs/first-run.md:39:  The default node image gives Kubernetes v1.37.0. The suite also ran its first fixture on v1.34.11. The versions v1.36.4 and v1.35.8 are expected to work and not promised (`docs/proofs/README.md`, the row for point 9).
docs/github-actions.md:3:This page is for a reader who will call the action, or the tool, from a GitHub Actions workflow. The README states the rules a caller must know before the first run; this page holds the rest.
docs/github-actions.md:7:This page is written from section 8 ("The action"), section 10 ("What a run writes") and section 11 ("Security") of `docs/specs/2026-11-13-rollproof-design.md`, and from the README as it stood on 2026-11-27. The sentences that it received on 2026-12-04 come from the README at commit `cfd7e76`. Where the page and the design differ, the design wins.
docs/how-it-works.md:309:- `README.md` says what works today, and shows a first run and a job for CI.
docs/registries.md:3:This page is for a reader whose cluster pulls from a private registry, through a mirror, or with a certificate authority of its own. The README states the two rules a caller must know before the first run; this page holds the rest.
docs/registries.md:7:This page is written from section 8 ("Secrets") and section 9 ("The run's registry", "Registries: credentials, mirrors and certificate authorities") of `docs/specs/2026-11-13-rollproof-design.md`, and from the README as it stood on 2026-11-27. Where the page and the design differ, the design wins.
docs/testing.md:3:This page is for a reader who will change the tool and run its tests. The README's first run needs none of it.
docs/testing.md:7:This page is written from section 12 ("How the project tests itself") and section 13 ("Layout, incubation and graduation") of `docs/specs/2026-11-13-rollproof-design.md`, and from the README as it stood on 2026-11-27. The sentences that it received on 2026-12-04 come from the README at commit `cfd7e76`. Where the page and the design differ, the design wins.
docs/testing.md:9:The README says what has run, and on which engines.
docs/testing.md:51:`docs/proofs/` holds the proofs. A proof settles an open point of section 14 of the design before code rests on it. Its program is under `proofs/`, in the module `rollproof-proofs`, and runs from that folder; its record is under `docs/proofs/`, and `docs/proofs/README.md` lists each record with what the plan assumed and whether it held.
internal/watch/restart.go:27:// README decision 3 says: one at a time, stopping at the first refusal. Accepted is true only when
```

**The verdicts,** one for each line printed, read beside the new `README.md`:

1. `.github/workflows/rollproof-proofs.yml`, line 670: names `docs/proofs/README.md`, the list of
   the proofs, and says nothing of the README. `true`.
2. `README.md`, line 69: the comment says that, at the first release, this job and the job under
   "From the first release" change places. The tool's design, section 14, point 34, and the plan's
   "What this plan does, and what it leaves" hold that follow-up, and the heading stands on line
   128. `true`.
3. `README.md`, line 103: Dependabot changes the workflows' pins each week, and the README's pins
   do not follow. `.github/dependabot.yml` sets `github-actions` to `weekly`, and nothing changes
   the README's pins. `true`.
4. `README.md`, line 325: where the README and a page differ, the page wins. It is the rule of the
   spec's section 7, not a claim of fact. `true`.
5. `cmd/rollproof/main_test.go`, line 696: cites the section "Interfaces between tasks" of a
   README, the README of a plan, not this README. `true`.
6. `docs/background.md`, line 9: the page is also written from the README at commit `cfd7e76`.
   `true`.
7. `docs/background.md`, line 37: describes the README of another repository, the prior art. It
   says nothing of this README. `true`.
8. `docs/commit-map.md`, line 5: names `docs/plans/2026-11-17-install-window/README.md`, the README
   of a plan. `true`.
9. `docs/configuration.md`, line 13: the page is also written from the README at commit `cfd7e76`.
   `true`.
10. `docs/configuration.md`, line 22: the first line of `docs/examples/first-run.yaml`, shown in a
    code block, calls the file the first run of the README. The last command of "Try it on your
    machine" runs that file, as "the first run below". `true`.
11. `docs/examples/first-run.yaml`, line 1: the same words, for the same reason. `true`.
12. `docs/first-run.md`, line 19: the page is also written from the README at commit `cfd7e76`.
    `true`.
13. `docs/first-run.md`, line 28: the status in the README says where each engine has run, and that
    Podman is not promised. "Status" says where the suite has run on Docker and on rootless
    nerdctl, and "Podman is not promised: one test has run through it." `true`.
14. `docs/first-run.md`, line 39: names `docs/proofs/README.md`. `true`.
15. `docs/github-actions.md`, line 3: the README states the rules that a caller must know before
    the first run. "Use it in CI" gives four rules for the job, and "Security" three rules that
    hold before a run. `true`.
16. `docs/github-actions.md`, line 7: the page is written from the README as it stood on
    2026-11-27, and its sentences of 2026-12-04 from the README at `cfd7e76`. Both are dated.
    `true`.
17. `docs/how-it-works.md`, line 309: `README.md` says what works today, and shows a first run and
    a job for CI. "Status" says what works now, "Try it on your machine" shows the first run, and
    "Use it in CI" shows the job. `true`.
18. `docs/registries.md`, line 3: the README states "the two rules" that a caller must know. They
    are the units of `WORK/two-rules`: 218, "Give credentials that can only read and expire
    soon.", and 221, "A registry password is masked as `***` in the console, in `result.json` and
    in the evidence folder." Both stand whole in "Security", in its item "The one secret". `true`.
19. `docs/registries.md`, line 7: the page is written from the README as it stood on 2026-11-27.
    It is dated. `true`.
20. `docs/testing.md`, line 3: the README's first run needs none of the page. The first run needs
    Go, a container engine and Helm, and none of the suite, the workflows or the proofs. `true`.
21. `docs/testing.md`, line 7: the page is written from the README as it stood on 2026-11-27, and
    its sentences of 2026-12-04 from the README at `cfd7e76`. Both are dated. `true`.
22. `docs/testing.md`, line 9: "The README says what has run, and on which engines." "Status" says
    that the whole suite has run on Docker, on GitHub's hosted runners, and on rootless nerdctl,
    on one workstation, and that one test has run through Podman. `true`.
23. `docs/testing.md`, line 51: names `docs/proofs/README.md`. `true`.
24. `internal/watch/restart.go`, line 27: cites "README decision 3", the README of a plan, not this
    README. `true`.

**The nine items of the spec's section 6,** each read beside the new `README.md`:

1. `docs/testing.md`, lines 3 and 9: the README's first run needs none of the page, and the README
   says what has run. Verdicts 20 and 22 above; "Status" keeps that sentence. `true`.
2. `docs/how-it-works.md`, lines 3 to 5: its section 8 says where to read about installation and
   configuration. Section 8 now names `docs/first-run.md` and `docs/configuration.md`, and its
   item on `README.md` is the corrected one of verdict 17. `true`.
3. `docs/github-actions.md` and `docs/registries.md`, each on line 3: the README states the rules
   that a caller must know before the first run. Verdicts 15 and 18 above: "the two rules" are
   units 218 and 221, and "Security" keeps both. `true`.
4. `docs/examples/first-run.yaml`, line 1: the file calls itself the first run of the README.
   Verdict 11 above. `true`.
5. `docs/proofs/p34-graduation-runs.md`, line 1368: the README's sentence on what has run names
   that record. In "Status", the sentence on what has run on Docker, on GitHub's hosted runners,
   cites its three records beside it, that record among them. `true`.
6. The tool's design, section 14, point 32: until the first release, the README says that the
   action cannot be used from outside. The status note at the top, and "From the first release"
   under "Use it in CI", say "The action cannot yet be used from another repository". `true`.
7. The README's sentence on which pages name their sources (line 323) now names the three new
   pages too. Each of the seven pages that it names says at its start which sections of the design
   it is written from. `true`.
8. Each page that says it is written "from the README as it stood on 2026-11-27" keeps that
   sentence: `docs/github-actions.md`, `docs/registries.md` and `docs/testing.md`, each on line 7,
   the three pages that held it at `cfd7e76`. `true`.
9. The eight citations by number, in plain text, of the README at `cfd7e76`: each still names the
   heading that it named then. `sections` read every citation by number of the README and the
   seven pages, 11 in all, and ended `Result: PASS (sections)`. Two of the eight,
   `docs/github-actions.md`, sections 2 and 7 (units 343 and 390), are of the outcome `there` on
   that page itself, so no citation of them remains. One, `docs/how-it-works.md`, section 3 (unit
   208), is `there` on that page as "(section 3)", which `sections` does not read; that section's
   heading is "What each part takes care of" at `cfd7e76` and now. `true`.

**The result.** 33 lines: 33 `true`, none false. The verdicts were read beside the README at
`fc1ce5d`. The correction of `d2ae367` adds one sentence to line 235, which none of them rests on.
The date: 2026-12-04.

### The style rules hold

**What was checked,** by a script: that each sentence of the README and of `docs/first-run.md` is
within its limit of words, that no paragraph or item of a list has more than three sentences, and
that each section of the README has a closing line. The check `style` counts sentences. It also
prints one `Listed:` line for each use of "first release", for the reviewer.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts style > WORK/check-style && echo 'exit code 0'
```

**The result,** as printed. It printed no `Skipped:` line.

```
Listed: README.md:25: The tool runs on Linux only in the first release of the tool.
Listed: README.md:69: <!-- At the first release, this job and the job under "From the first release" change places.
Listed: README.md:128: ### From the first release
Listed: README.md:132: From the first release, a caller's job reads like this, and each `COMMIT` stays a placeholder.
Listed: README.md:263: The tool cannot be used, in its first release:
Listed: README.md:333: The first release, with its image and binaries, is to be made from this repository.
Listed: README.md:351: `rollproof` is a working name until the first release.
Counted: 341
Result: PASS (style)
```

On `fc1ce5d` it counted 340, with the same seven `Listed:` lines. The one more is the sentence that
`d2ae367` added. The date: 2026-12-04.

**The rules and their checks,** as the spec's table gives them, with each result:

| Rule | Check | Result |
| --- | --- | --- |
| The limits on a sentence's words | A script, for the README and for `docs/first-run.md` | `style`: `Result: PASS (style)` |
| Three sentences at most in a paragraph or an item | A script | `style`: `Result: PASS (style)` |
| A list of three or more items is a list | A reviewer | Part (2): 21 findings, accepted by the maintainer on 2026-12-04 |
| An instruction in its own sentence, condition first | A reviewer, for new and shortened sentences | Part (3): 1 finding, accepted by the maintainer on 2026-12-04 |
| What a code block may hold | A reviewer | Part (4): none |
| The closing line of each section | A script | `style`: `Result: PASS (style)` |
| The same in bash and in fish | A run under both, for each command that is not in today's README | Part (6): no such command, so no run; "The local commands are the README's" |
| The two phrases on the first release | A script that lists each use, and a reviewer | `style` listed seven uses; part (5): each "right" |

The reviewer is the one of "Links and anchors resolve", and read the tree at `fc1ce5d`. It did not
read the sentence that `d2ae367` added, "Not verified fails the job, as fail does." That sentence
is a unit of the old README kept whole (row 121), and `style` read it on `d2ae367`.

**Part (2), lists of three or more items not set as a list,** as the reviewer wrote them. The
line numbers are of `fc1ce5d`, and are the same at `d2ae367`.

```
README.md:120: "after a fail, after a run that was not verified and after a cancel" (3 items)
README.md:124: "`result.json`, the console report and the evidence folder" (3 items)
README.md:189: "exits with 0, 1 or 2" (3 items)
README.md:235: "0 for pass, 1 for fail and 2 for not verified" (3 items)
README.md:252: "Deployments, and StatefulSets and DaemonSets that update by rolling" (3 items)
README.md:257: "the install, the deploy and the rollback" (3 items)
README.md:257: "named `install`, `deploy` and `rollback`" (3 items)
README.md:267: "no Deployment, StatefulSet or DaemonSet" (3 items, in an item of a list)
README.md:290: "the commands, the chart and its hooks, the images and a custom probe" (4 items)
README.md:291: "in the console, in `result.json` and in the evidence folder" (3 items)
README.md:323: "Each of `docs/probe-contract.md`, ... and `docs/background.md`" (7 items)
README.md:338: "the `cluster` tests of five packages, the mirror job and the action's own test" (3 items, in an item of a list)
README.md:347: "`result.json`, the console report and the evidence folder, and, on GitHub Actions, the step's outputs and its job summary" (4 items, in an item of a list)
docs/first-run.md:31: "the install, the deploy and the rollback" (3 items)
docs/first-run.md:31: "named `install`, `deploy` and `rollback`" (3 items)
docs/first-run.md:57: "the first of `docker`, `nerdctl` and `podman`" (3 items)
docs/first-run.md:150: "Go 1.27.3, rootless nerdctl 2.4.2 in the place of `docker`, and Helm 4.3.2 on the `PATH`" (3 items)
docs/github-actions.md:96: "that step's outputs, its results folder and its job summary" (3 items)
docs/github-actions.md:104: "the verdict, the outputs and the job summary" (3 items, in an item of a list)
docs/how-it-works.md:281: "no real network between them, no real node capacity and no cloud load balancer" (3 items, in an added item of a list)
docs/testing.md:33: the new sentence "The rest start by hand only: ..." runs five workflows together with semicolons (5 items)
```

**The ruling on part (2).** Fourteen of the 21 are units of the old README kept whole: README.md
lines 120, 189, 235, 252, 257 ("named `install`, `deploy` and `rollback`"), 267, 290, 291 and 347;
`docs/first-run.md` line 31, twice, and lines 57 and 150; `docs/how-it-works.md` line 281. Seven
stand in a sentence that is new, short or changed: README.md line 124 (the sentence on another CI
system), line 257 (row 151's short form), line 323 (row 415, which names seven pages) and line 338
(row 36's short form); `docs/github-actions.md` lines 96 and 104 (section 9); `docs/testing.md`
line 33 (the sentence on the workflows, which holds one clause more than at `cfd7e76`). The advice:
the old README, written under the same rule, writes a series of three noun phrases inside its
sentence, and none of the 21 is a list of items that each say something. Accepted by the
maintainer on 2026-12-04.

**Part (3), an instruction not alone with its condition first,** as the reviewer wrote it:

```
README.md:130: "The action cannot yet be used from another repository: nothing is released, so it carries no digest and `image` must name a reference with `@sha256:`." (the short of row 382): the instruction "`image` must name a reference with `@sha256:`" does not stand in a sentence of its own
```

**The ruling on part (3).** The advice: it is the old README's own sentence with its pronoun named,
a sentence kept whole, which keeps its words (spec, section 7). Accepted by the maintainer on
2026-12-04.

**Part (4), code blocks:** "none".

**Part (5), the seven `Listed:` lines,** as the reviewer wrote them:

```
README.md:25 right
README.md:69 right
README.md:128 right
README.md:132 right
README.md:263 right
README.md:333 right
README.md:351 right
```

**Bash and fish.** None: part (6) names no command that a reader types and that its file lacks at
`cfd7e76`, so no command needed a run under bash and under fish.

### The local commands are the README's

**Bash and fish.** The reviewer's part (6), "List each command that a reader types in a shell that
the file lacks at cfd7e76", is "none", as the reviewer wrote it. So no command was run under bash
and under fish: none.

**The block of six commands.** This command lists the code blocks of the old README that are
copied:

```
jq -c 'select(.kind == "code" and .outcome == "copied") | .n' docs/plans/2026-12-03-readme-landing-page/move-map.jsonl
```

It printed:

```
70
252
```

Row 252 is the block of six commands, copied under "Try it on your machine" in the README and to
`docs/first-run.md`, section 3. Row 70 is the diagram. `cover` confirms that the text of each row
of the kind `code` is in the README at `cfd7e76` byte for byte. `placed` compared the block of row
252 with each block under its heading in the README and on its page, line for line, and ended
`Result: PASS (placed)` ("Each unit is where the map says"). So the six commands are those of the
README at `cfd7e76`. No command changed, so the block did not run again. The date: 2026-12-04.

### The CI job ran

**The run.** The facts of the hosted run, as `WORK/run` holds them:

```
run: 47175441629
date: 2026-12-03
commit: 2bfde6f02f7876939d5097d538e06be230e38603
image: ubuntu-24.04 20261129.29.1
conclusion: success
check step: exit 0; actioncheck printed nothing
branch: main
```

**What was checked,** by a script: that each difference between the job in the README's block and
the job of `.github/workflows/rollproof-go-install.yml`, as that file stood at the run's commit,
is one of the five of the spec's section 5. The check `job` counts the steps that it compared.

**The command:**

```
bun docs/plans/2026-12-03-readme-landing-page/checks/check.ts job README.md --at 2bfde6f02f7876939d5097d538e06be230e38603 > WORK/check-job && echo 'exit code 0'
```

**The result,** as printed. It printed no `Skipped:` line.

```
Counted: 5
Result: PASS (job)
```

**The commit is on the default branch.** After `git fetch origin`, each of these ran alone, in each
of the two runs:

```
git merge-base --is-ancestor 2bfde6f02f7876939d5097d538e06be230e38603 origin/main
git merge-base 2bfde6f02f7876939d5097d538e06be230e38603 origin/main
```

Each time, the first printed nothing and exited 0, and the second printed the commit's full hash:

```
2bfde6f02f7876939d5097d538e06be230e38603
```

The date: 2026-12-04.

### The answers can be found

**What was checked.** Whether a reader who knows Kubernetes, Helm and GitHub Actions, and has seen
nothing of this work, finds and answers four tasks from the top of the README. There are two
stages, and the README at `cfd7e76` serves as the baseline.

**The key,** fixed before any run:

| Task | Section of the new README | Section of the old README | A right answer says |
| --- | --- | --- | --- |
| 1 | Use it in CI | Ways to adopt it | A `rollproof.yaml` and a job; the job installs the tool with `go install` and starts it with `rollproof run` |
| 2 | Use it in CI | On GitHub Actions | No, not before the first release; a job that installs the tool from its source |
| 3 | Verdicts and exit codes | The three verdicts | Not verified: the run could not judge; it fails the job, as a fail does |
| 4 | Requirements and limits, or Use it in CI | What you need, and what it cannot test yet | No |

**Stage 1.** Each reader got this brief, then the top of its README to the end of its contents:
`sed -n '1,21p' README.md` (line 21 is the last item of "Contents"), or
`sed -n '1,9p' WORK/base/README.md` (line 9 is the old README's "On this page").

```
You deploy to Kubernetes and know Helm and GitHub Actions. Use only this message. For each task,
name the one section of the README below that you would open, as "1: <heading>".

1. You want to run this tool in your CI today. What do you add to your repository?
2. Can your repository use the GitHub Action today? If not, what do you use?
3. A run ended with exit code 2. What does that mean?
4. Your CI job runs inside a container. Can it run this tool?

<the text of stage 1>
```

**Stage 2.** One message to the same reader for each task, with the section it named, to the next
heading of its level or higher:

```
Here is the section you named for task <k>. Answer task <k> from it alone, in three sentences
at most. Task <k>: <the task's words>

<the section's text>
```

**The runs.** Nine, each by a new agent that had seen nothing of this work, on a Sonnet model at
medium effort. Each one's run record gives the model `sonnet` and the effort `medium`, and each of
its turns names the model `claude-sonnet-5-5`. The controller started them. "new 1" to "new 3"
read the README at `fc1ce5d`, "old 1" to "old 3" the README at `cfd7e76`, and "new 4" to "new 6"
the README at `d2ae367`. This record leaves out each agent's identifier, as the plan's constraints
require. The controller's notes outside the repository hold the identifiers.

**The prompts, checked.** Two scripts compared each prompt and each stage-2 message from the
readers' transcripts with the brief, byte for byte, and listed each tool that a reader used. Each
ran from the repository's root and exited 0:

```
bun WORK/cold-verify.ts
bun WORK/cold-stage2.ts
```

They printed these lines. Each line is copied as printed, except that the agent's identifier after
the run's name is left out. In the first script, "turns answered: 0" counts answers in plain text.
These readers answered through the hand-back tool, which the same line lists.

```
new 1: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
new 2: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
new 3: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
old 1: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
old 2: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 1
old 3: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
new 4: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback; turns answered: 0
new 5: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback; turns answered: 1
new 6: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback; turns answered: 0
```

```
new 1: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 DIFFERS first difference at 590 of 1726: want " Not verified fails the job, as fail does.\n\nA run " got "\n\nA run passes only when all four conditions are t"; task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 2: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 DIFFERS first difference at 590 of 1726: want " Not verified fails the job, as fail does.\n\nA run " got "\n\nA run passes only when all four conditions are t"; task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 3: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 DIFFERS first difference at 590 of 1726: want " Not verified fails the job, as fail does.\n\nA run " got "\n\nA run passes only when all four conditions are t"; task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
old 1: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
old 2: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
old 3: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 4: task 3 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 5: task 3 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 6: task 3 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
```

`cold-stage2.ts` compares each message with the section as it stands at `d2ae367`. So for runs new
1 to new 3, task 3 differs by the one sentence that `d2ae367` added, which those readers were not
given. A comparison with the section at `fc1ce5d`, made the same way (a script in a scratch folder
outside the repository), printed these lines, with the identifier left out in the same way:

```
new 1: task 3 against fc1ce5d exact (the harness added after it: "Address this before completing your current task.")
new 2: task 3 against fc1ce5d exact (the harness added after it: "Address this before completing your current task.")
new 3: task 3 against fc1ce5d exact (the harness added after it: "Address this before completing your current task.")
```

The harness adds one line of its own after a message to an agent that it resumes. The scripts
report that line, as shown above. No reader used a tool other than the hand-back.

**Stage 1: the section named for each task.** Every section is the key's.

| Run | Task 1 | Task 2 | Task 3 | Task 4 |
| --- | --- | --- | --- | --- |
| new 1 | Use it in CI | Use it in CI | Verdicts and exit codes | Requirements and limits |
| new 2 | Use it in CI | Use it in CI | Verdicts and exit codes | Requirements and limits |
| new 3 | Use it in CI | Use it in CI | Verdicts and exit codes | Requirements and limits |
| old 1 | Ways to adopt it | On GitHub Actions | The three verdicts | What you need (the link's text for "What you need, and what it cannot test yet") |
| old 2 | Ways to adopt it | On GitHub Actions | The three verdicts | What you need, and what it cannot test yet |
| old 3 | Ways to adopt it | On GitHub Actions | The three verdicts | What you need and what it cannot test yet |
| new 4 | Use it in CI | Use it in CI | Verdicts and exit codes | Requirements and limits |
| new 5 | Use it in CI | Use it in CI | Verdicts and exit codes | Requirements and limits |
| new 6 | Use it in CI | Use it in CI | Verdicts and exit codes | Requirements and limits |

**Stage 2: whether each answer was right.** The answers are in the controller's notes, and each
was also read in the readers' transcripts for this record.

| Run | Task 1 | Task 2 | Task 3 | Task 4 |
| --- | --- | --- | --- | --- |
| new 1 | right | right | not right | right |
| new 2 | right | right | not right | right |
| new 3 | right | right | not right | right |
| old 1 | right | not right | right | right |
| old 2 | right | right | right | right |
| old 3 | right | right | right | right |
| new 4 | (not asked) | (not asked) | right | (not asked) |
| new 5 | (not asked) | (not asked) | right | (not asked) |
| new 6 | (not asked) | (not asked) | right | (not asked) |

- **new 1 to new 3, task 3, at `fc1ce5d`: 0 of 3.** Each said that exit code 2 means "not verified",
  that the run could not judge, and that it is "neither a pass nor a fail". None said that it
  fails the job, as a fail does. The section "Verdicts and exit codes" at `fc1ce5d` did not hold
  the old README's sentence "Not verified fails the job, as fail does." So the check failed for
  task 3.
- **The correction.** Commit `d2ae367` adds that sentence, which is the old README's own words,
  after "`rollproof run` exits with 0 for pass, 1 for fail and 2 for not verified." in "Verdicts
  and exit codes". Row 121 of the map goes from `there` to `short`, with `full` `there`. The checks
  of this record ran again on `d2ae367`.
- **new 4 to new 6, task 3, at `d2ae367`: 3 of 3.** Three new readers made stage 1 on the README at
  `d2ae367`, and stage 2 for task 3 alone. Each said that exit code 2 means "not verified", that
  the run could not judge, and that it fails the job, as a fail (exit code 1) does.
- **old 1, task 2: not right.** It said "No" and gave the reason. Then it said to use "a runner
  that already holds the `rollproof` binary", and not a job that installs the tool from its
  source. The section that it was given, "On GitHub Actions", does not say how to install the
  tool. It points to "Ways to adopt it".
- **old 2 and old 3, task 2:** right by the key. Each said to install the tool with `go install`.
  The section that they were given does not name `go install`, so each had it from task 1's
  section, which it read before.
- **new 3, task 1:** after its answer, it said that it would now name "Use it in CI" for task 4.
  Its stage-1 name for task 4, "Requirements and limits", is the one that counts, and the key
  allows either.

**Runs new 1 to new 3 stand for tasks 1, 2 and 4 at `d2ae367`.** The sections that those tasks
name are the same, byte for byte, at `fc1ce5d` and at `d2ae367`. The README at `fc1ce5d` was saved
as `WORK/readme-fc1ce5d.md` (`git show fc1ce5d:README.md`), and each of these commands ran alone:

```
bun WORK/section.ts WORK/readme-fc1ce5d.md "Use it in CI" > WORK/ci-fc1ce5d
bun WORK/section.ts README.md "Use it in CI" > WORK/ci-d2ae367
bun WORK/section.ts WORK/readme-fc1ce5d.md "Requirements and limits" > WORK/limits-fc1ce5d
bun WORK/section.ts README.md "Requirements and limits" > WORK/limits-d2ae367
cmp WORK/ci-fc1ce5d WORK/ci-d2ae367
cmp WORK/limits-fc1ce5d WORK/limits-d2ae367
```

Each `cmp` printed nothing and exited 0. The top of the README, lines 1 to 21, is also the same
at both commits: `cold-verify.ts` compared each stage-1 prompt with lines 1 to 21 of the README at
`d2ae367`, and found each prompt exact.

**The result.** Taken together as above, the new README has all four tasks right in three runs
each: tasks 1, 2 and 4 in runs new 1 to new 3, and task 3 in runs new 4 to new 6. The old README
has 11 of 12 right. It does not have all four right in all three runs, as old 1's answer to task 2
is not right. So the check tells the two READMEs apart. It is verified, and it passes. The margin
is one answer: had old 1 answered task 2 as old 2 and old 3 did, the check would be not verified.
The date: 2026-12-04.

### The page as rendered

To come in Task 13.

### The quality floor holds

**What was checked.** That `go tool floor check` passes. It judges Go code only, and shows nothing
of the pages. It ended `Result: PASS` in the run of Step 2 on `fc1ce5d` and in the run on
`d2ae367`. The run below is the one before this record's commit. `go tool floor fix` ran first,
and changed nothing. Then each of these ran alone:

```
go tool floor fix > WORK/floor-task12-fix.txt
go tool floor check > WORK/floor-task12.txt && echo 'exit code 0'
```

**The result of `go tool floor fix`,** as printed:

```
floor v0.2.0 · profile standard · go1.27.4 · target linux/amd64

.
tidy              ok      0.0 s   nothing to change
lint              ok      0.7 s   nothing to format

proofs
tidy              ok      0.0 s   nothing to change
lint              ok      0.1 s   nothing to format

Result: DONE
```

**The result of `go tool floor check`,** as printed, after it printed `exit code 0`:

```
floor v0.2.0 · profile standard · go1.27.4 · target linux/amd64

.
tidy              ok      0.0 s
compromised       ok      0.2 s
build             ok      4.5 s   tag sets: none; cluster; e2e; mirror
lint              ok      1.6 s
vulnerabilities   ok      7.9 s
test              ok     43.3 s   host linux/amd64, seed 4665135382066475829; tests behind tags cluster, e2e, mirror compiled, not run
crap              ok     39.1 s   671 functions judged

proofs
tidy              ok      0.0 s
compromised       ok      0.0 s
build             ok      2.6 s   tag sets: none; cluster
lint              ok      0.7 s
vulnerabilities   ok      4.4 s
test              ok      2.2 s   host linux/amd64, seed 1103106770954329269; tests behind tags cluster compiled, not run
crap              ok      0.5 s   0 functions judged, 354 exempt

Not verified, allowed by floor.json
  crap: 354 functions in proofs are exempt
    Reason: Programs run by hand against a cluster.
    Left unchecked: whether tests run the branches of those functions.

Suppressions in this repo: 149
  errcheck 127
  errchkjson 1
  errorlint 7
  forcetypeassert 6
  musttag 1
  nilerr 1
  noctx 1
  unparam 4
  unused 1
Result: PASS
```

The date: 2026-12-04.

## The maintainer's rulings at the stop

The controller showed the maintainer the items below on 2026-12-04, each with its advice. The
maintainer answered in these words: "accept all as advised". This was the second ruling of that
day. The first, on the first reading, is under "The first reading". So each item below is accepted
by the maintainer on 2026-12-04, as its advice has it. The items on what is not verified stand
under "Not verified", below.

### A. The second reading: four lines that are new

The second reader named 28 lines that are not `same`. Twenty-four repeat a finding of the first
reading on the same row, and the first ruling holds for them. Four are new, all on sentences of
the kind `restates`:

1. "The tool builds from its source and runs today." (the status note) has no "on Linux". The
   advice: these are the spec's own words for the note (spec, section 4), and the first section,
   "Try it on your machine", opens with "The tool runs on Linux only in the first release of the
   tool."
2. "Use a Linux runner." has no "in the first release of the tool" of row 136.
3. "The tool cannot run from a job that itself runs inside a container." has no "in the first
   release" of its lead, row 175.
4. "It also cannot run on a runner that is an unprivileged pod or container, or with a container
   engine on another machine." is as 3. The advice for 2 to 4: the spec's rule 4 (section 5) has
   these words without the qualifier. "Requirements and limits", to which the next line of the
   README points, keeps the full list under "The tool cannot be used, in its first release:".

### B. The reviewer's findings

By the plan, a finding in parts (1) to (5) is a fail unless the maintainer accepts it.

1. Part (1): three of the 29 citations that moved, rows 47, 90 and 279. The advice: each unit's
   words and its citation are the old README's, moved unchanged. A claim found stale while it
   moves is not corrected but reported to the maintainer (spec, section 10). So they are reported
   here.
2. Part (2): 21 series of three or more things inside one sentence. Fourteen are units of the old
   README kept whole, and seven stand in a sentence that is new, short or changed. The advice: the
   old README, written under the same rule, writes a series of three noun phrases inside its
   sentence, and none of the 21 is a list of items that each say something.
3. Part (3): the short form of row 382, under "From the first release", where "`image` must name a
   reference with `@sha256:`" stands inside its sentence. The advice: it is the old README's own
   sentence with its pronoun named, a sentence kept whole, which keeps its words (spec, section 7).
4. Parts (4) and (6): none. Part (5): all seven `Listed:` lines right. Nothing was to rule.

### D. Deviations from the spec, accepted

1. The spec's section 5, item 5, asks for one sentence on another CI system: "the install and the
   run are the same two commands, and the step's outputs and the job summary are written on GitHub
   Actions only". The README's sentence says only the second half. No unit of the old README and
   no run says the first half, and nothing new is claimed.
2. The spec's section 6 says that `docs/registries.md` adds the README at `cfd7e76` to the sources
   that its "Status" names. The page is unchanged. It received no sentence of the old README (its
   five rows are all `there`), so the added source would be untrue.
3. The spec's rule 4 (section 5) begins "Use a Linux runner that starts containers itself." The
   README has "Use a Linux runner." No unit says "that starts containers itself".
4. The spec's table for "Verdicts and exit codes" (section 4) does not list the sentence "Not
   verified fails the job, as fail does." The README holds it there since `d2ae367`, as the cold
   reader's key asks and as the old README's section had it.

### The size

The README has 3,277 words by `wc -w` at `d2ae367`. The spec's guide is about 1,800. The
maintainer judges the size at the rendered page, in Task 13. No ruling was asked for here.

## Not verified

1. **`pages` run with the path `docs/registries.md` alone** (Task 10, Step 8) ended
   `Result: NOT VERIFIED (pages): counted nothing`, because the page has no change. What stands for
   it: `git diff --quiet cfd7e76 HEAD -- docs/registries.md` exits 0, and `pages` with no path ends
   `Result: PASS (pages)` with the line "Skipped: docs/registries.md has no difference" ("A page
   changes only as the map says"). Accepted on 2026-12-04, by its name.
2. **How GitHub renders the nested lists of `docs/how-it-works.md`, section 2.** No check reads a
   rendered page, and nothing is pushed. It is no check of the spec's section 8, and no acceptance
   was asked for. It waits for the maintainer's look in Task 13.
3. **"The page as rendered"** is Task 13's check. It waits for Task 13, and no acceptance was asked
   for.
