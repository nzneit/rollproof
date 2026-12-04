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

The script checks and the floor ran on 2026-12-04 on the branch `readme-landing-page-2` at
`fc1ce5d` first, and each ended `Result: PASS`. The search printed 24 lines; it prints no
`Result:` line. The cold reader then failed on one task, and commit `d2ae367` made the one
correction ("The answers can be found" says what and why). The checks ran again on `d2ae367`.

A review of the whole branch followed. Commits `c41ec4b` and `c56954e` corrected what it found
("The review of the whole branch", below, says what and why). The checks then ran a third time,
on `c56954e`, and this record holds that third run. The second reader, the reviewer and the first
three cold readers of the new README read the tree at `fc1ce5d`. The third reader read the tree at
`c41ec4b`. Each section says what the corrections change for them.

Each command ran from the repository's root, and `git status --porcelain` printed nothing before
the first of each run. Each command ran alone. `WORK` is a folder that git ignores, and each check
wrote what it printed to a file there. A line that a check printed is copied whole in a code
block. Each command that ends `&& echo 'exit code 0'` printed `exit code 0`, so each of those
checks exited 0.

**The tests of the check program** ran on `c56954e` too. They test the checks, and show nothing
of the pages. The command, which exited 0:

```
bun test docs/plans/2026-12-03-readme-landing-page/checks > WORK/tests-c56954e 2>&1
```

Its last lines, as printed:

```
 202 pass
 0 fail
 359 expect() calls
Ran 202 tests across 13 files. [80.00ms]
```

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
Counted: 577
Result: PASS (map)
```

```
Counted: 416
Result: PASS (placed)
```

On `d2ae367`, `map` counted 575: 435 rows of the map and 140 of `new-sentences.jsonl`. The two
more are the two rows that `c41ec4b` added to `new-sentences.jsonl`. The date: 2026-12-04.

### A short form says the same

The first reading, on the move map, stands above, under "The first reading". The second reading,
on the finished pages, follows. The third reading, of the rows that changed after the second,
comes after it. No reading reads a row whose outcome is `retired`, or a new sentence of a kind
other than `restates`: "Where the readings stop (I3)", below, says who read them.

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
`d2ae367`. No reader in the second reading read it as a short form: the reader's `same` was given
for it as `there`. Its `short` is its `text` word for word. The third reading, below, read it as
it stands, as a short form: `same`.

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

**The third reading.** Seven rows changed after the second reading: row 121 at `d2ae367`, and rows
71, 73, 74, 76, 78 and 181 at `c41ec4b` ("The review of the whole branch", below). One new agent
read those seven rows on the tree at `c41ec4b`, on an Opus model at high
effort; the controller read the model and the effort from the run's record. It wrote none of the
pages or the map. Its brief was the second reading's, word for word, but for its title, the name
of the file that it writes and the seven lines that it reads (`WORK/third-reading-brief.md`).
The date: 2026-12-04.

**Its nine lines,** as the reader wrote them:

```
71: lost: the quote drops "with several nodes", but the same page says it under "3. What each part takes care of" / "kind and the container engine" ("one control-plane node and `cluster.workers` worker nodes, three by default").
73: lost: the quote drops that the tool "starts a registry container", and no other sentence of docs/how-it-works.md says who starts it (the diagram under "2. One run, step by step" names only "registry" as part of set up).
73: lost: the quote drops that the nodes "pull" the images from the registry ("pulls them into the nodes" became "into the nodes"), and no other sentence of the page says how the images reach the nodes.
74: lost: the quote drops "that the configuration names" for the charts, and no other sentence of the page says that the charts fetched are the ones the configuration names.
74: lost: the quote drops "your" for the `setup` commands, but the same page says it two paragraphs on, under "2. One run, step by step" ("The `setup` commands are your own.").
76: lost: the quote drops "lets the install settle under it", but the next sentence of the same item, under "2. One run, step by step", says it ("The install settles under the probe").
78: lost: the quote drops the step's name "Deploy the candidate" and leans on "It", but the sentence before it in the same item, under "2. One run, step by step", says it ("**Deploy.** rollproof deploys the candidate.").
121: same
181: same
```

**What followed.**

- Rows 121 and 181: `same`. So a reader has now read row 121 as it stands, as a short form.
- Rows 73 and 74 named three things that would have stood on no page: that the tool starts a
  registry container, that the nodes pull the images from it, and that the charts are those that
  the configuration names. So `c56954e` moved both rows to `docs/how-it-works.md`, as one
  paragraph after the six steps of section 2. The same reader then read the two rows again as
  they stand at `c56954e`, and wrote:

  ```
  73: same
  74: same
  ```

- Rows 71, 76 and 78: each quote lacks words that a neighbouring sentence of the page says. They
  went to the maintainer ("The maintainer's third ruling", below).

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
Counted: 442
Result: PASS (fresh)
```

On `fc1ce5d` it counted 439, and on `d2ae367` 440: the one more is the sentence that `d2ae367`
added, which row 121 places in the README. The two more since are the two sentences that `c41ec4b`
added to the README: row 181's sentence, and the "Sources:" of the closing line of "Use it in
CI". The date: 2026-12-04.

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
Counted: 75
Result: PASS (pages)
```

On `d2ae367` it counted 77. `c41ec4b` took five sentences from `docs/how-it-works.md` and added one
to `docs/github-actions.md`, and `pages` counted 73 on it. `c56954e` added two sentences to
`docs/how-it-works.md`.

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
Counted: 78
Result: PASS (links)
```

On `d2ae367` it counted 75. The three more are the links that `c41ec4b` added: row 181's link to
section 15 of the design, the "Sources:" link of "Use it in CI", and the link from
`docs/github-actions.md`, section 9, to "Use it in CI".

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

On `c56954e` the two commands ran again, and gave the same 29 rows and the same counts for each
`k`. Rows 71, 76 and 78 went from `moves` to `there` at `c41ec4b`, and rows 73 and 74 went to
`there` and back to `moves`. None of the five cites the design, so the selection did not change.

**The reviewer.** One new agent that wrote none of the README, the pages or the map, on an Opus
model at high effort. The run's record gives the model `opus` and the effort `high`, and each of
its turns names the model `claude-opus-5-5`. It read the tree at `fc1ce5d`; the corrections of
`d2ae367`, `c41ec4b` and `c56954e` touch none of the 29 rows. Its instruction, in the plan's words:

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

**What it printed** on `c56954e`, 25 lines (`WORK/readme-mentions-3`):

```
.github/workflows/rollproof-proofs.yml:670:  #   - the engine's save format (docs/proofs/README.md, "Still unproved"): the images tests store
README.md:69:<!-- At the first release, this job and the job under "From the first release" change places. See the tool's design, section 14, point 34, and docs/plans/2026-12-03-readme-landing-page/README.md, "What this plan does, and what it leaves". -->
README.md:103:- **The pins are dated.** Dependabot changes the workflows' pins each week, and the README's pins do not follow.
README.md:327:Where the README and a page differ, the page wins; where a page and the design differ, the design wins.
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
docs/github-actions.md:94:The README shows a job of this kind in full, under [Use it in CI](../README.md#use-it-in-ci).
docs/how-it-works.md:304:- `README.md` says what works today, and shows a first run and a job for CI.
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
4. `README.md`, line 327: where the README and a page differ, the page wins. It is the rule of the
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
17. `docs/github-actions.md`, line 94: the README shows a job of this kind in full, under "Use it
    in CI". The kind is section 9's: a job without the action, after the image build, that installs
    the tool with `go install` and runs it with `exec`. The README's job builds the image, sets up
    Go 1.27, installs the tool with `go install` at a commit, starts it with `exec` and uploads the
    folder: a whole `jobs:` block. It starts the binary by its path under `GOBIN`, where the page's
    step names `rollproof` on the `PATH`; the line says "of this kind", and the page's own run
    paragraph names `GOBIN`. The anchor resolves (`links`). `true`.
18. `docs/how-it-works.md`, line 304: `README.md` says what works today, and shows a first run and
    a job for CI. "Status" says what works now, "Try it on your machine" shows the first run, and
    "Use it in CI" shows the job. `true`.
19. `docs/registries.md`, line 3: the README states "the two rules" that a caller must know. They
    are the units of `WORK/two-rules`: 218, "Give credentials that can only read and expire
    soon.", and 221, "A registry password is masked as `***` in the console, in `result.json` and
    in the evidence folder." Both stand whole in "Security", in its item "The one secret". `true`.
20. `docs/registries.md`, line 7: the page is written from the README as it stood on 2026-11-27.
    It is dated. `true`.
21. `docs/testing.md`, line 3: the README's first run needs none of the page. The first run needs
    Go, a container engine and Helm, and none of the suite, the workflows or the proofs. `true`.
22. `docs/testing.md`, line 7: the page is written from the README as it stood on 2026-11-27, and
    its sentences of 2026-12-04 from the README at `cfd7e76`. Both are dated. `true`.
23. `docs/testing.md`, line 9: "The README says what has run, and on which engines." "Status" says
    that the whole suite has run on Docker, on GitHub's hosted runners, and on rootless nerdctl,
    on one workstation, and that one test has run through Podman. `true`.
24. `docs/testing.md`, line 51: names `docs/proofs/README.md`. `true`.
25. `internal/watch/restart.go`, line 27: cites "README decision 3", the README of a plan, not this
    README. `true`.

**The nine items of the spec's section 6,** each read beside the new `README.md`:

1. `docs/testing.md`, lines 3 and 9: the README's first run needs none of the page, and the README
   says what has run. Verdicts 21 and 23 above; "Status" keeps that sentence. `true`.
2. `docs/how-it-works.md`, lines 3 to 5: its section 8 says where to read about installation and
   configuration. Section 8 now names `docs/first-run.md` and `docs/configuration.md`, and its
   item on `README.md` is the corrected one of verdict 18. `true`.
3. `docs/github-actions.md` and `docs/registries.md`, each on line 3: the README states the rules
   that a caller must know before the first run. Verdicts 15 and 19 above: "the two rules" are
   units 218 and 221, and "Security" keeps both. `true`.
4. `docs/examples/first-run.yaml`, line 1: the file calls itself the first run of the README.
   Verdict 11 above. `true`.
5. `docs/proofs/p34-graduation-runs.md`, line 1368: the README's sentence on what has run names
   that record. In "Status", the sentence on what has run on Docker, on GitHub's hosted runners,
   cites its three records beside it, that record among them. `true`.
6. The tool's design, section 14, point 32: until the first release, the README says that the
   action cannot be used from outside. The status note at the top, and "From the first release"
   under "Use it in CI", say "The action cannot yet be used from another repository". `true`.
7. The README's sentence on which pages name their sources (line 325) now names the three new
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

**The output against the last one.** The earlier runs printed 24 lines, the same on `fc1ce5d`
and on `d2ae367` (`WORK/readme-mentions` and `WORK/readme-mentions-2`). On `c56954e` it prints one
line more, and two lines stand at new numbers:

- `docs/github-actions.md`, line 94, is new: `c41ec4b` added it. Verdict 17 judges it.
- `README.md`, line 325, is now line 327: `c41ec4b` added row 181's paragraph to "Requirements and
  limits", above it. Its words are the same. Verdict 4.
- `docs/how-it-works.md`, line 309, is now line 304: `c41ec4b` took eight lines out of section 2,
  and `c56954e` put three in. Its words are the same. Verdict 18.

**The result.** 34 lines: 34 `true`, none false. The verdicts but 17 were read beside the README
at `fc1ce5d`. Verdict 17, the two lines whose numbers moved and the line number of item 7 were read
beside the README at `c56954e`. The corrections of `d2ae367` and `c41ec4b` add three sentences to
the README (lines 235 and 270, and the closing line of "Use it in CI"), and none of the other
verdicts rests on them. The date: 2026-12-04.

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
Listed: README.md:270: [Section 15 of the design](docs/specs/2026-11-13-rollproof-design.md#15-not-in-the-first-release) lists the rest of what is not in the first release of the tool.
Listed: README.md:335: The first release, with its image and binaries, is to be made from this repository.
Listed: README.md:353: `rollproof` is a working name until the first release.
Counted: 343
Result: PASS (style)
```

On `fc1ce5d` it counted 340 and on `d2ae367` 341, each time with seven `Listed:` lines. The one
more on `d2ae367` is the sentence that `d2ae367` added. The two more since are in the README, the
one file of the two that `style` reads that `c41ec4b` changed: row 181's sentence, and the
"Sources:" of the closing line of "Use it in CI". Row 181's sentence is the eighth `Listed:` line,
README.md:270. The two `Listed:` lines after it stand two lines lower: line 333 is now 335, and
line 351 is now 353, with the same words. The date: 2026-12-04.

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
| The two phrases on the first release | A script that lists each use, and a reviewer | `style` listed eight uses; part (5): each of the seven that the reviewer was given "right"; the eighth (README.md:270) "right", by the reviewer of this record's update |

The reviewer is the one of "Links and anchors resolve", and read the tree at `fc1ce5d`. It did not
read the sentence that `d2ae367` added, "Not verified fails the job, as fail does." That sentence
is a unit of the old README kept whole (row 121). Nor did it read the two sentences that `c41ec4b`
added to the README: row 181's sentence, a unit of the old README kept whole, and the "Sources:"
of "Use it in CI". `style` read all three on `c56954e`.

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

Lines 333 and 351 are lines 335 and 353 of the README at `c56954e`, with the same words.

**The eighth `Listed:` line,** README.md:270, is row 181's sentence, which `c41ec4b` put back.
The reviewer above was given the seven lines of `fc1ce5d`, and did not see it. The reviewer of
this record's update (a Sonnet model at high effort, 2026-12-04; "The review of this record's
update", below) judged it by the same words of part (5). Its verdict: "right". Its reason: the
spec's section 7 has "Not in the first release" mark a limit of the tool, and the sentence names
a limit in that phrase, as a unit of the old README kept whole, after the list "The tool cannot
be used, in its first release:".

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

It printed, on `c56954e` as before:

```
70
252
```

Row 252 is the block of six commands, copied under "Try it on your machine" in the README and to
`docs/first-run.md`, section 3. Row 70 is the diagram. `cover` confirms that the text of each row
of the kind `code` is in the README at `cfd7e76` byte for byte. `placed` compared the block of row
252 with each block under its heading in the README and on its page, line for line, and ended
`Result: PASS (placed)` ("Each unit is where the map says"). So the six commands are those of the
README at `cfd7e76`. No command changed, and `c41ec4b` and `c56954e` change no code block, so the
block did not run again. The date: 2026-12-04.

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
of the three runs:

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
read the README at `fc1ce5d`, and "old 1" to "old 3" the README at `cfd7e76`. "new 4" to "new 6"
made stage 1 and task 3 on the README at `d2ae367`. After `c41ec4b`, the same three agents were
given tasks 1, 2 and 4, each with its section as it stands at `c41ec4b`. This record leaves out
each agent's identifier, as the plan's constraints require. The identifiers are in the
controller's notes, which git ignores, beside the work.

**The prompts, checked.** Two scripts compare each prompt and each stage-2 message from the
readers' transcripts with the brief and with the README's text as it stands when the script runs,
byte for byte, and list each tool that a reader used. For this record, each ran again on
`c56954e`, from the repository's root, and exited 0:

```
bun WORK/cold-verify.ts > WORK/cold-verify-c56954e.out
bun WORK/cold-stage2.ts > WORK/cold-stage2-c56954e.out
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
new 4: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
new 5: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 1
new 6: model sonnet, effort medium; prompt is the brief and the stage-1 text exactly; tools: SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback, SubagentHandback; turns answered: 0
```

```
new 1: task 1 DIFFERS first difference at 4497 of 4580: want " Sources: [design, section 1](docs/specs/2026-11-1" got "\n\nAddress this before completing your current task"; task 2 DIFFERS first difference at 4491 of 4574: want " Sources: [design, section 1](docs/specs/2026-11-1" got "\n\nAddress this before completing your current task"; task 3 DIFFERS first difference at 590 of 1726: want " Not verified fails the job, as fail does.\n\nA run " got "\n\nA run passes only when all four conditions are t"; task 4 DIFFERS first difference at 1546 of 1839: want "[Section 15 of the design](docs/specs/2026-11-13-r" got "More: [`docs/first-run.md`](docs/first-run.md). So"; tools other than the hand-back: none
new 2: task 1 DIFFERS first difference at 4497 of 4580: want " Sources: [design, section 1](docs/specs/2026-11-1" got "\n\nAddress this before completing your current task"; task 2 DIFFERS first difference at 4491 of 4574: want " Sources: [design, section 1](docs/specs/2026-11-1" got "\n\nAddress this before completing your current task"; task 3 DIFFERS first difference at 590 of 1726: want " Not verified fails the job, as fail does.\n\nA run " got "\n\nA run passes only when all four conditions are t"; task 4 DIFFERS first difference at 1546 of 1839: want "[Section 15 of the design](docs/specs/2026-11-13-r" got "More: [`docs/first-run.md`](docs/first-run.md). So"; tools other than the hand-back: none
new 3: task 1 DIFFERS first difference at 4497 of 4580: want " Sources: [design, section 1](docs/specs/2026-11-1" got "\n\nAddress this before completing your current task"; task 2 DIFFERS first difference at 4491 of 4574: want " Sources: [design, section 1](docs/specs/2026-11-1" got "\n\nAddress this before completing your current task"; task 3 DIFFERS first difference at 590 of 1726: want " Not verified fails the job, as fail does.\n\nA run " got "\n\nA run passes only when all four conditions are t"; task 4 DIFFERS first difference at 1546 of 1839: want "[Section 15 of the design](docs/specs/2026-11-13-r" got "More: [`docs/first-run.md`](docs/first-run.md). So"; tools other than the hand-back: none
old 1: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
old 2: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
old 3: task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 3 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 4: task 3 exact (the harness added after it: "Address this before completing your current task."); task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 5: task 3 exact (the harness added after it: "Address this before completing your current task."); task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
new 6: task 3 exact (the harness added after it: "Address this before completing your current task."); task 1 exact (the harness added after it: "Address this before completing your current task."); task 2 exact (the harness added after it: "Address this before completing your current task."); task 4 exact (the harness added after it: "Address this before completing your current task."); tools other than the hand-back: none
```

`cold-verify.ts` compares each stage-1 prompt with lines 1 to 21 of the README as it stands, or
lines 1 to 9 of the README at `cfd7e76`: each of the nine is exact. `cold-stage2.ts` compares each
message with the section as it stands at `c56954e`. Runs new 4 to new 6 are exact for all four
tasks, with the one closing line that the harness adds. Runs new 1 to new 3 differ for all four,
as they were given the sections as at `fc1ce5d`: task 3 by the sentence that `d2ae367` added;
tasks 1 and 2 by the "Sources:" that `c41ec4b` added to "Use it in CI"; task 4 by row 181's
sentence, which `c41ec4b` added to "Requirements and limits".

**The earlier runs of the scripts.** On `d2ae367`, when runs new 4 to new 6 had been given task 3
alone, `cold-verify.ts` printed the same nine lines, but runs new 4 to new 6 then listed two
hand-backs each. `cold-stage2.ts` printed these lines (`WORK/cold-stage2.noid`):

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

For runs new 1 to new 3, task 3 differed there by the one sentence that `d2ae367` added, which
those readers were not given. A comparison with the section at `fc1ce5d`, made the same way,
printed these lines, with the identifier left out in the same way. The script that made it was not
kept; its output is `WORK/cold-stage2-fc1ce5d.noid`.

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
| new 4 | right | right | right | right |
| new 5 | right | right | right | right |
| new 6 | right | right | right | right |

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
- **new 4 to new 6, tasks 1, 2 and 4, at `c41ec4b`: 3 of 3 for each.** After `c41ec4b`, the same
  three agents were given tasks 1 and 2 with "Use it in CI", and task 4 with "Requirements and
  limits", each as it stands at `c41ec4b`. For task 1, each said to add a `rollproof.yaml` and the
  job, which installs the tool with `go install` and runs `rollproof run`. For task 2, each said
  "No", as nothing is released, and to use the job of "Use it in CI", which installs the tool with
  `go install`. For task 4, each said "No": the tool cannot be used from a job that itself runs
  inside a container. Each of the three had read "Verdicts and exit codes" before, for task 3.
  The controller read the nine answers for it: none says anything of a verdict or of an exit
  code, and each rests on the section that it was given.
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

**The text that runs new 4 to new 6 were given is the README's text at `c56954e`.** The README at
`d2ae367` and at `c41ec4b` was saved under `WORK`, and each of these commands ran alone:

```
git show d2ae367:README.md > WORK/readme-d2ae367.md
git show c41ec4b:README.md > WORK/readme-c41ec4b.md
sed -n '1,21p' WORK/readme-d2ae367.md > WORK/top-d2ae367
sed -n '1,21p' README.md > WORK/top-c56954e
bun WORK/section.ts WORK/readme-d2ae367.md "Verdicts and exit codes" > WORK/verdicts-d2ae367
bun WORK/section.ts README.md "Verdicts and exit codes" > WORK/verdicts-c56954e
bun WORK/section.ts WORK/readme-c41ec4b.md "Use it in CI" > WORK/ci-c41ec4b
bun WORK/section.ts README.md "Use it in CI" > WORK/ci-c56954e
bun WORK/section.ts WORK/readme-c41ec4b.md "Requirements and limits" > WORK/limits-c41ec4b
bun WORK/section.ts README.md "Requirements and limits" > WORK/limits-c56954e
cmp WORK/top-d2ae367 WORK/top-c56954e
cmp WORK/verdicts-d2ae367 WORK/verdicts-c56954e
cmp WORK/ci-c41ec4b WORK/ci-c56954e
cmp WORK/limits-c41ec4b WORK/limits-c56954e
git diff --quiet c41ec4b HEAD -- README.md
```

Each command exited 0, and each `cmp` printed nothing. So lines 1 to 21 and "Verdicts and exit
codes" are at `c56954e` as at `d2ae367`, and "Use it in CI" and "Requirements and limits" as at
`c41ec4b`. The last command shows that `c56954e` did not change the README.

**The result.** Three whole runs, new 4, new 5 and new 6, each name the key's section for all four
tasks and answer all four right, on the text that the README holds at `c56954e`. No run is put
together from two. The old README has 11 of 12 right. It does not have all four right in all three
runs, as old 1's answer to task 2 is not right. So the check tells the two READMEs apart. It is
verified, and it passes. The margin is one answer: had old 1 answered task 2 as old 2 and old 3
did, the check would be not verified. Runs new 1 to new 3 stand as the record of the fail on task
3 before the correction. The earlier result put together tasks 1, 2 and 4 of runs new 1 to new 3
with task 3 of runs new 4 to new 6. It is kept below as history, and the result no longer rests on
it. The date: 2026-12-04.

**History: how the result was first put together.** In the record at `a4232ba`, runs new 1 to new
3 stood for tasks 1, 2 and 4 at `d2ae367`, as the sections that those tasks name are the same,
byte for byte, at `fc1ce5d` and at `d2ae367`. The README at `fc1ce5d` was saved as
`WORK/readme-fc1ce5d.md` (`git show fc1ce5d:README.md`), and each of these commands ran alone,
when `README.md` was the README at `d2ae367`:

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

### The page as rendered

To come in Task 13.

### The quality floor holds

**What was checked.** That `go tool floor check` passes. It judges Go code only, and shows nothing
of the pages. It ended `Result: PASS` in the run of Step 2 on `fc1ce5d`, in the run on `d2ae367`,
and in the run on `c56954e` (`WORK/check-floor`). The run below is the one before commit
`a63fa18`, which changed this record alone. The floor ran again before the commit that mends the
record after its review, and ended `Result: PASS` (`WORK/floor-record-mend.txt`). It ran once
more before the commit that records the final acceptance, and ended `Result: PASS`
(`WORK/floor-task13.txt`). In the run
below, `go tool floor fix` ran first, and changed nothing. Then each of these ran alone:

```
go tool floor fix > WORK/floor-record-update-fix.txt
go tool floor check > WORK/floor-record-update.txt && echo 'exit code 0'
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
build             ok      4.6 s   tag sets: none; cluster; e2e; mirror
lint              ok      1.5 s
vulnerabilities   ok      8.8 s
test              ok     42.5 s   host linux/amd64, seed 4665135382066475829; tests behind tags cluster, e2e, mirror compiled, not run
crap              ok     39.2 s   671 functions judged

proofs
tidy              ok      0.0 s
compromised       ok      0.0 s
build             ok      2.6 s   tag sets: none; cluster
lint              ok      0.7 s
vulnerabilities   ok      3.9 s
test              ok      2.3 s   host linux/amd64, seed 1103106770954329269; tests behind tags cluster compiled, not run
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
5. D5, the plan's rule for a sentence that only points, which is wider than the spec's, was
   accepted in the third ruling and not in this one ("The maintainer's third ruling", below).

### The size

The README has 3,300 words by `wc -w` at `c56954e`. At `d2ae367` it had 3,277; the 23 more are
the two sentences that `c41ec4b` added. The spec's guide is about 1,800. The maintainer judges the
size at the rendered page, in Task 13. No ruling was asked for here.

## The review of the whole branch

**The review.** One reviewer, on an Opus model at high effort, read the range
`origin/main..a4232ba` (base `2bfde6f`) on 2026-12-04. Its verdict: ready to merge, with fixes. It
found no Critical issue. What it ran and found, from its report:

- The ten checks, the tests and the floor passed in its hands on `a4232ba`. The tests gave 202
  pass and 0 fail. The floor ran in a clone of the branch at `a4232ba`.
- The record's eleven printed results, the ten checks and the floor, equalled its own runs, the
  seven `Listed:` lines of `style` among them.
- The README's job is the one that ran. It matches the workflow at `2bfde6f` but for the five
  allowed differences, and `gh run view 47175441629` confirms the run's branch, commit and
  conclusion.
- It planted five faults in a clone, and each gave `FAIL` or `NOT VERIFIED`. A new claim in the
  README made `fresh` FAIL. A sentence removed from `docs/first-run.md` made `placed` FAIL. A
  missing map made `cover`, `placed` and `fresh` NOT VERIFIED. An empty map made `cover` and
  `placed` NOT VERIFIED. A missing page made `placed` and `fresh` NOT VERIFIED.

**Its findings, and what was done.** Three Important findings:

- **I1.** `docs/how-it-works.md`, section 2, said three steps twice. Under steps 1, 3 and 4 stood
  nested numbered items with the words of rows 71, 73, 74, 76 and 78. Done: `c41ec4b`, then
  `c56954e` (below).
- **I2.** Row 181, "Section 15 of the design lists the rest of what is not in the first release
  of the tool.", was `retired` as a sentence that only points, by the plan's rule (Task 8, Step 2,
  rule 2), which is wider than the spec's. So the four limits of "Requirements and limits" read as
  the whole list. Done: `c41ec4b` puts the sentence back in that section, and row 181 `stays`. The
  wider rule went to the maintainer as D5 ("The maintainer's third ruling", below).
- **I3.** No reading and no script check judges two kinds of row. Done: "Where the readings stop
  (I3)", below.

Two smaller findings were mended:

- **M3.** Section 9 of `docs/github-actions.md` never named the README's job. Done: `c41ec4b`
  adds one line that names it.
- **M4b.** "Use it in CI" named no source, though its fourth rule rests on the design's section 1.
  Done: `c41ec4b` adds "Sources: design, section 1" to its closing line.

The review's other minor findings (M1, M2, M4a and M5 to M7) and its advice on the size are not
changed by `c41ec4b` or `c56954e`.

**The corrections.**

- **`c41ec4b`**, by an implementer on an Opus model at high effort: "Keep the sentence on section
  15 in the README, and say each step of a run once in docs/how-it-works.md". It changed four
  things:
  1. In `docs/how-it-works.md`, section 2, the three nested items left the page, with the blank
     line before each. Rows 71, 73, 74, 76 and 78 became `there`, each with a `quote` of a
     sentence of the six steps.
  2. In the README, row 181's sentence stands as a paragraph after the list of the four places in
     "Requirements and limits", before the closing line. Row 181 `stays`.
  3. The closing line of "Use it in CI" gained "Sources: [design, section
     1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)."
  4. Section 9 of `docs/github-actions.md` gained one paragraph: "The README shows a job of this
     kind in full, under [Use it in CI](../README.md#use-it-in-ci)."

  The two new lines of 3 and 4 have two new rows in `new-sentences.jsonl`, both of the kind
  `connects`.
- **`c56954e`**, by the controller: "Keep on docs/how-it-works.md that the tool starts the registry
  and fetches the charts that the configuration names". The first fix for I1 made rows 73 and 74
  `there`. The third reading ("A short form says the same", above) showed that this would drop
  three things from every page: that the tool starts a registry container, that the nodes pull
  the images from it, and that the charts are those that the configuration names. `c56954e` put
  them back as one paragraph after the six steps of section 2. Row 73 `moves`, with the `now` "In
  the set-up, the tool starts a registry container, puts your images into it and pulls them into
  the nodes." and `changed` `form` and `pointer`. Row 74 `moves` in its own words.

**The six steps of section 2 are the page's lines at `cfd7e76`.** These commands cut the lines
from the one that begins "1. **Set up.**" to the one that begins "6. **Verdict.**", from the page
at `cfd7e76` and at `c56954e`, and compared them:

```
git show cfd7e76:docs/how-it-works.md > WORK/how-it-works-cfd7e76.md
awk '/^1\. \*\*Set up\.\*\*/{p=1} p{print} /^6\. \*\*Verdict\.\*\*/{exit}' WORK/how-it-works-cfd7e76.md > WORK/steps-cfd7e76
awk '/^1\. \*\*Set up\.\*\*/{p=1} p{print} /^6\. \*\*Verdict\.\*\*/{exit}' docs/how-it-works.md > WORK/steps-c56954e
cmp WORK/steps-cfd7e76 WORK/steps-c56954e
```

Each exited 0. Each cut holds 11 lines, and `cmp` printed nothing: the six steps are byte for byte
the lines of the page at `cfd7e76`. The date: 2026-12-04.

**The re-review of `c41ec4b`.** One reviewer, on a Sonnet model at high effort. All four fixes
addressed, and no new breakage. It ran the ten checks, and not the tests or the floor. The
implementer's report gives both on `c41ec4b`: 202 pass and 0 fail, and `Result: PASS`.

### Where the readings stop (I3)

No reading and no script check judges a row whose outcome is `retired`, or a new sentence of a
kind other than `restates`. The commands that chose the rows of the two readings, under "The
first reading" and "A short form says the same", leave both kinds out. The reviewer of the whole branch showed in a clone that two planted faults of those kinds passed
every check: a claim made `retired` (`points`, with an empty `instead`) with its sentence taken
out, and a new claim given a row of the kind `connects` with no source.

Who read them:

- The reviewer of the whole branch read all 34 rows that were `retired` at `a4232ba`, and 129 of
  the 140 new rows: all 47 of the kind `connects`, 45 `job`, 6 `restates` and 31 `opening`. The
  other 11 are of the kinds `amends` (4), `authority` (1), `corrects` (1) and `row` (5).
- The reviewers of Tasks 8 to 11 read each task's rows as they were written.

These commands count them as they now stand, at `c56954e`:

```
jq -r '.outcome' docs/plans/2026-12-03-readme-landing-page/move-map.jsonl | sort | uniq -c
jq -r '.kind' docs/plans/2026-12-03-readme-landing-page/new-sentences.jsonl | sort | uniq -c
```

They printed:

```
     23 copied
    160 moves
     33 retired
     25 short
    133 stays
     61 there
```

```
      4 amends
      1 authority
     49 connects
      1 corrects
     45 job
     31 opening
      6 restates
      5 row
```

So 33 rows are `retired`, one fewer than at `a4232ba`: row 181 is no longer `retired`, but
`stays`. There are 142 new rows, two more than at `a4232ba`. `c41ec4b` added both, of the kind
`connects`: "The README shows a job of this kind in full, under [Use it in
CI](../README.md#use-it-in-ci)." on `docs/github-actions.md`, and "Sources: [design, section
1](docs/specs/2026-11-13-rollproof-design.md#1-purpose)." in "Use it in CI". The re-review of
`c41ec4b` read both, as fixes 3 and 4. The date: 2026-12-04.

### The review of this record's update

Commit `a63fa18` brought this record up to `c56954e`. One reviewer, on a Sonnet model at high
effort, read that commit against its sources on 2026-12-04: the files that the checks wrote, the
report of the review of the whole branch, the two commits, the third reading, the cold readers'
answers and the maintainer's words. It found no Critical and no Important issue, and six minor
ones, of wording or of a caveat left out. The commit after `a63fa18` mends them.

It ran the ten script checks itself, each alone. Each printed its `Result:` line and exited 0,
and each line that a check printed equals the line in this record. It gave the verdict on the
eighth `Listed:` line of `style` ("The style rules hold"). What it did not verify is under "Not
verified", item 6.

## The maintainer's third ruling

After the review of the whole branch and its corrections, the controller showed the maintainer
two items to rule on and one question, each with its advice, on 2026-12-04. The maintainer
answered in these words: "Accept both and push + open PR if accepted". This was the third ruling
of that day.

### 1. Rows 71, 76 and 78 are `there`

Each of the three units is recorded as "the page already says it", with one sentence of
`docs/how-it-works.md`, section 2, as its `quote`. The third reader named what each quote lacks,
and where the same page says it:

- Row 71: the quote has no "with several nodes". The page says it under "kind and the container
  engine": "one control-plane node and `cluster.workers` worker nodes, three by default".
- Row 76: the quote has no "lets the install settle under it". The next sentence of the same step
  says it: "The install settles under the probe".
- Row 78: the quote has no name of the step, "Deploy the candidate". The sentence before it in the
  same step says it: "**Deploy.** rollproof deploys the candidate."

The advice: the page says each thing, in a neighbouring sentence, and a page that readers use
must not say three steps twice. Accepted by the maintainer on 2026-12-04.

### 2. D5: the plan's rule for a sentence that only points is wider than the spec's

The spec's section 6 retires a sentence that only points to a place in the old page. The plan
(Task 8, rule 2) also retires a sentence that only points to another page or to the design.
Fourteen rows rested on the wider rule. For thirteen, the reviewer of the whole branch found that
what they point at is still linked from "Documentation" or from a closing line. The fourteenth is
row 181 ("Section 15 of the design lists the rest of what is not in the first release of the
tool."): it also tells the reader that the list above it is not whole, so it stays in the README
since `c41ec4b`.

The advice: the rule as applied, with row 181 put back. Accepted by the maintainer on 2026-12-04.

### 3. The push and pull request 2

The question: "If it says "accept", may I push the branch and open pull request 2?" The
maintainer's words above give that leave, on the condition that the final acceptance says
"accept". The controller's plan after a refusal, which is not in the maintainer's words: it
corrects what the refusal names, and comes back to the maintainer before any push.

## Not verified

1. **`pages` run with the path `docs/registries.md` alone** (Task 10, Step 8) ended
   `Result: NOT VERIFIED (pages): counted nothing`, because the page has no change. What stands for
   it: `git diff --quiet cfd7e76 HEAD -- docs/registries.md` exits 0, and `pages` with no path ends
   `Result: PASS (pages)` with the line "Skipped: docs/registries.md has no difference" ("A page
   changes only as the map says"). Accepted by its name by the maintainer on 2026-12-04.
2. **How GitHub renders the README and the pages.** No check reads a rendered page, and nothing is
   pushed. It falls to the maintainer's look in Task 13. At the second ruling this item named the
   nested lists of `docs/how-it-works.md`, section 2, and the maintainer was told so; it is no
   check of the spec's section 8. Those nested items left the page at `c41ec4b`. The wider item
   above was not shown to the maintainer for acceptance.
3. **"The page as rendered"** is Task 13's, and stays "To come in Task 13."
4. **What the reviewer of the record (Task 12) did not read.** It sampled 3 of the 33 verdicts on
   sentences about the README, and did not review "The first reading" again.
5. **What the reviewer of the whole branch did not read.** By its report:
   - Eight files of the check program, which it ran and did not read: `job.ts`, `links.ts`,
     `sections.ts`, `style.ts`, `top.ts`, `pages.ts`, `split.ts` and `markdown.ts`. It took their
     results from running them.
   - The 58 `there` rows and the 25 `short` rows of `a4232ba`, beyond the rows of "On GitHub
     Actions" (377 to 395). The two readings read them.
   - The plan's files 01, 02, 04, 05 and 06, in full.
   - The cold reader's transcripts, and the files under `WORK`.
6. **What the reviewer of this record's update did not verify.** By its report:
   - It did not run the floor, the tests, `cold-verify.ts` or `cold-stage2.ts`. It compared the
     files that they wrote with this record, and did not read the cold readers' transcripts.
   - Of the 34 verdicts on sentences about the README, it judged one again, the seventeenth. It
     compared the 25 lines that the search printed with its own run.
   - It found the sentence "The reviewers of Tasks 8 to 11 read each task's rows as they were
     written" supported for Tasks 8, 9 and 11, and only in passing for Task 10.
   - It found no report of the re-review of `c41ec4b`: that result rests on the controller's
     notes.
   - It did not read again the parts of this record that `a63fa18` did not change.

Item 2 as it now reads, and items 4 to 6, were not shown to the maintainer for acceptance.

## The final acceptance

One agent gave the final acceptance, on a Fable model at high effort. The controller read the
model and the effort from the run's record, and the agent names its model as `claude-fable-5-2`.
It is the only agent of this plan that ran on a Fable model. Its brief was the plan's, exact,
after three sentences that say where the repository is, that it switches no branch and starts no
other agent, and that its last message is its answer. It read the branch at `59d1e47`.
`git fetch origin` ran before it, and `git status --porcelain` printed nothing before it and
after it. The date: 2026-12-04.

**Its answer: "accept".** The whole answer, as written (`WORK/acceptance-1`). One path in its
last line is written here with this record's name for the folder, `WORK`:

```
accept

The branch `readme-landing-page-2` at `59d1e47` meets the spec, apart from the deviations the maintainer has already ruled on and four open points below, none of which I judge to be an unmet requirement. I changed no file, and `git status --porcelain` printed nothing at the end.

I ran on the model `claude-fable-5-2`. I cannot see my effort level from inside the run, so read it from the run's record.

## What I ran myself, at `59d1e47`

- **The ten script checks:** each ended `Result: PASS` and exited 0, with the counts the record gives (`cover` 435, `map` 577, `placed` 416, `fresh` 442, `pages` 75, `top` 11, `links` 78, `sections` 11, `style` 343, `job --at 2bfde6f…` 5).
- **The tests of the check program:** 202 pass, 0 fail.
- **The floor:** `go tool floor check` ended `Result: PASS`, exit 0.
- **Planted faults:** in a scratch clone, ten planted faults each gave `Result: FAIL` from the check meant to catch it (`fresh`, `job`, `placed` three times, `links`, `top`, `style` twice, `pages`).
- **The hosted run:** `gh run view 47175441629` gives `main`, commit `2bfde6f…`, `success`, 2026-12-03, runner image `ubuntu-24.04` version 20261129.29.1, and every step `success`. `git merge-base --is-ancestor` exits 0; that commit is `origin/main` and the branch's base.
- **The six commands:** the block is byte for byte the same in the README at `cfd7e76`, the new README and `docs/first-run.md`.
- **The notes under the job:** every checkout in the workflows at `2bfde6f` sets `persist-credentials: false`, the three pins are the ones the workflows carried, and Dependabot is weekly.
- **Commits and paths:** none of the 32 commit messages carries an AI mark, no added line holds a local path or a session identifier, and only paths the spec's section 10 allows have changed.
- **Rows read for meaning:** all 33 `retired` rows, all 61 `there` rows, all 25 `short` rows, every row changed by `pointer`, `reference` or `form`, and every new sentence not of the kind `job` or `opening`. I found no claim lost or added beyond what the maintainer ruled on.
- **Citations sent to a closing line:** each of the 28 `stays` rows has its design section in the closing line of its section.

I did not reopen the deviations the maintainer accepted: D1 to D5, the rulings on the three readings, and the reviewer's parts (1) to (3).

## Open points for the maintainer

1. **The size has no ruling.** `README.md` has 3,300 words by `wc -w` (3,000 outside code blocks and link targets), where the spec's section 4 says "about 1,800". The spec calls the section sizes guides and no check holds them, and "Use it in CI" begins on line 65, about where the spec expects. "Use it in CI" itself is 83 lines against a guide of 60. `record.md:1353` leaves the size to the look.
2. **The amendment to the tool's design is longer than allowed.** The spec's sections 10 and 12 allow two sentences in all, one of them in point 34. `docs/specs/2026-11-13-rollproof-design.md:3772-3776` adds a bold label and two sentences there. The second only points to the spec's section 11 and claims nothing. The record lists no ruling on it; either accept it by name or cut it to one sentence.
3. **"The page renders" is not verified.** `record.md:1216-1218` says "To come in Task 13". The spec makes this the maintainer's look on the pushed branch, so it holds back the merge, not the push.
4. **The cold reader passes by one answer.** New runs 4 to 6 are 12 of 12 on the final text; the old README is 11 of 12, and only old 1's answer to task 2 separates them. I read that answer in the controller's notes and agree it is not right by the key. Had it been marked right, the check would be not verified.

Items 2 and 4 to 6 of the record's "Not verified" list were not shown to the maintainer. My own runs cover the scripts, the tests and the floor for those items.

## Not verified by me

- How GitHub renders any page.
- The cold readers' transcripts and the two scripts that compare their prompts byte for byte. I read only the controller's notes of the answers.
- The readers' own output files for the three readings. I read the rows, not their files.
- The 45 `job` rows and 31 `opening` rows one by one against their sources. I read them as text in the README and the three new pages.
- The runs of 2026-11-28; no command changed, so none was run again.

One thing outside the brief: I read `WORK/cold-readers.md` to check the one answer in point 4.
```

**What follows from its four open points:**

1. **The size.** It goes to the maintainer's look, as "The size" above says.
2. **The amendment to the tool's design.** The spec's section 10 allows one sentence in point 34
   of that design. The plan's Task 11, Step 12, gave the item its words: a label in bold and two
   sentences, of which the second only points to the spec's section 11. No ruling of the
   maintainer covers it. It is a deviation from the spec that is not yet accepted, and it is
   shown to the maintainer with the pull request.
3. **The page as rendered.** It is Task 13's look, on the pushed branch.
4. **The cold reader's margin.** "The answers can be found" says the same: the margin is one
   answer.

The maintainer gave leave on 2026-12-04 to push the branch and to open pull request 2 if the
acceptance said "accept" ("The maintainer's third ruling", item 3). It said "accept".
