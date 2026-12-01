# Task 23: the floor green, five times, and the record

Read gofloor's spec, section 13.2 (the bar and what is measured), section 5 (rules 11 to 13) and
section 4.4; `docs/proofs/README.md` (the form of a record); `measurements.md`; and
`WORK/adoption-start`, `WORK/lint-baseline`, `WORK/race-run`, `WORK/counts`, `WORK/suppressions`
and `WORK/crap-start`, before this task.

This task rests on Task 22. A race or a failure here is a finding to fix, not a run to repeat.

### Task 23: five `Result: PASS` lines in a row, then the record

**Files:**
- Create: `docs/plans/2026-11-29-gofloor-adoption/record.md`
- Create, outside the repository: `WORK/passes`, `WORK/pass-start`, `WORK/pass-end`
- Modify: nothing else

**Interfaces:**
- Consumes: Task 22's green tree; `WORK/adoption-start` (Task 1); `WORK/lint-baseline` (Task 3);
  `WORK/race-run` (Task 4); `WORK/counts` (Tasks 5 to 22); `WORK/suppressions` (Tasks 21 and 22);
  `WORK/crap-start` (Task 22).
- Produces: `WORK/passes` (the five runs) and `record.md`, which Task 25 finishes with the first
  hosted run's duration.

- [ ] **Step 1: Run the check five times**

Before and after each run, read the clock and keep it:

```
date -u +%Y-%m-%dT%H:%M:%SZ > WORK/pass-start
go tool floor check
date -u +%Y-%m-%dT%H:%M:%SZ > WORK/pass-end
```

Run it five times in a row. After each run, copy its two times into its own line of `WORK/passes`
(Step 2) before the next run overwrites them. **Check:** each run's `Result:` line reads
`Result: PASS` and exits 0;
each prints one seed for the root module and one for `proofs`, and each module's seed is the same
in all five runs; a differing seed means the code changed and the run does not count. Each `test`,
`vulnerabilities`, `compromised` and `crap` line reads `ok`, and no line reads `gap`: read the
`Not verified on this host` lines, and any named gap is a finding: record it and do not count the
run. Read the section `Not verified, allowed by floor.json` in each run: it holds one entry,
`crap: <n> functions in proofs are exempt`, and its count is the same in all five runs; a second
entry, or an entry for another folder, is a finding: stop and report it. A race, a `FAIL` or an
exit 2 is a finding: fix it, say what it was, and start the five again at one. Do not count a run
that did not end `PASS`.

- [ ] **Step 2: Record the five runs**

Write to `WORK/passes`, one line per run: the run's number, the start, the end, the root module's
seed, the `proofs` seed, and the `Result:` line. **Check:** `wc -l WORK/passes` prints 5; every
line holds `Result: PASS`; for each module, its five seeds are equal.

- [ ] **Step 3: Compute the time to green**

Take the end field of the first line of `WORK/passes` and subtract `WORK/adoption-start`:

```
python3 -c 'import sys; from datetime import datetime; a=datetime.fromisoformat(open(sys.argv[1]).read().strip()); b=datetime.fromisoformat(sys.argv[2]); print(b-a)' WORK/adoption-start END
```

Substitute that end field for `END`; both times are UTC. **Check:** one positive duration is
printed; write it in the record, beside the spec's bar, "about a day" (gofloor's spec, 13.2). The
record says: "The spec's bar is agent time; this is the elapsed time from Task 1's first clock
reading to the end of the first of the five runs, which follow the first `PASS` of Task 22's Step
12, taken after the stop for the download word, and an upper bound on the agent time."

- [ ] **Step 4: Write `record.md`**

In `docs/plans/2026-11-29-gofloor-adoption/record.md`, in the form of `docs/proofs/README.md` as
far as it fits:

- `# The quality floor's adoption`
- `## Question`: whether gofloor 0.2.0's `standard` profile reaches `PASS` on rollproof, and what
  the fixes, the suppressions and the exemption cost.
- `## Machine and versions`: Linux, with the CPU count read on the day (`nproc`); Go 1.27.4;
  gofloor v0.2.0; golangci-lint 2.15.0 and govulncheck 1.10.0, as gofloor's ledger names them;
  the date.
- `## Method`: the commands of Tasks 1 to 22, in order, and the five runs of Step 1.
- `## Result`: the five `Result: PASS` lines, the seeds, the lint counts before and after, `crap`'s
  count at the baseline (from `WORK/lint-baseline`) and at Task 22's Step 1 (from
  `WORK/crap-start`), the run of 200 in which the race showed, or `not shown in 600`, from
  `WORK/race-run`, the time from Step 3, the named gaps, if any (none expected), and the line
  "Not verified by `crap`: the <n> functions under `proofs`, which `floor.json` exempts with the
  reason "<the reason>"", with the number the five runs printed.
- `## Decision`: the floor is adopted; the profile stays `standard`; the exemption of `proofs`
  stands with its reason; any rule whose findings are
  mostly suppressed is named as a candidate for removal in gofloor's next release (13.2 says
  "before 0.1 ships"; 0.1 has shipped and 0.2.0 is the version adopted, so the candidate is for
  the next release, and the record says so), the maintainer's decision; the finding that every
  `unused` finding was an artifact of which files a tag set compiles is repeated here as a
  candidate for gofloor's next release (the README's "What writing this plan found", item 3); and
  the candidates for gofloor's next release that Task 22 found, if any. Its last sentence says
  that the findings, the time to a passing check, and the suppressions and the exemption that the
  adoption needed, which the Result and the Decision hold, are the numbers that gofloor's `crap`
  design asks its release to report (its section 2, ruling 6).
- End with `Plan assumed: "The standard profile can reach PASS on rollproof in about a day."` and
  `Holds: yes` or `Holds: no`, with the time that decides it.

Then a table `| Rule | Fixed | Suppressed |` for the 18 rules with findings. A rule's total is its
root and `proofs` counts in `WORK/lint-baseline` added together, plus the findings that
`WORK/counts` shows another task's fix added to it. `Suppressed` is the number of
`WORK/suppressions` lines that name the rule and do not begin with `new`, and `Fixed` is the rule's
total less its `Suppressed`. A finding that another task's fix cleared, as Task 16's clears one
`SA4006` of `staticcheck`, counts as fixed in its own rule's row. Each row's `Fixed` and
`Suppressed` add up to that rule's total; the `Fixed` column and the `Suppressed` column add
together to 661, the sum of the two totals, 567 and 94, plus the findings added, and the record
states both numbers in a sentence; a rule whose count differs from `measurements.md` has a sentence
saying why.

After it, a second table, `| Function | Branches at the start | Cleared by |`, for `crap`: one
row per line of `WORK/crap-start`, where `Cleared by` is `split`, `tests`,
`main moved, and tests` or `two variables, and tests`, as Task 22's commits did it. A row reads
`suppressed` only where the maintainer ruled a suppression after a stop of Task 22 (decision 20),
and its reason is then in the list of reasons. Then a list of the suppressions' reasons, verbatim.
Then the lines of `WORK/suppressions` that begin with `new`, under the sentence "Task 22's new code
drops these five errors, each with its reason. They suppress no finding of the 661, so the table
above does not hold them; `Suppressions in this repo` is the table's `Suppressed` column and these
lines together (decision 10)."

**Check:** read the record against `docs/proofs/README.md`: every heading is there, the five `PASS`
lines are there, each row's `Fixed` and `Suppressed` add up to the rule's total, the two columns add
to 661 plus the findings added, a rule whose count differs from `measurements.md` has a sentence
saying why, the `crap` table has one row per line of `WORK/crap-start`, every suppression in
`WORK/suppressions` appears with its reason, the ones that begin with `new` under their own
sentence, the `Suppressed` column and those lines add up to the number on
`Suppressions in this repo`, the line on what `floor.json` leaves not verified is there, and the
named gaps, if any, are there.

- [ ] **Step 5: Commit the record**

```
printf '%s\n' "Record the floor's five green runs" > WORK/msg-task23
git add docs/plans/2026-11-29-gofloor-adoption/record.md
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task23
```

**Check:** the `git diff --cached --name-only` line lists only the record;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names only the record.

**Done when:** five runs in a row end `Result: PASS` with exit 0, `record.md` holds the form, the
counts and the time, and the commit is made.
