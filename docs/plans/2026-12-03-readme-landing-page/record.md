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
