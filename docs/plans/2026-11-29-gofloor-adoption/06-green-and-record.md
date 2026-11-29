# Task 22: the floor green, five times, and the record

Read gofloor's spec, section 13.2 (the bar and what is measured), section 5 (rules 11 to 13) and
section 4.4; `docs/proofs/README.md` (the form of a record); `measurements.md`; and
`WORK/adoption-start`, `WORK/lint-baseline`, `WORK/race-run`, `WORK/counts` and
`WORK/suppressions`, before this task.

This task rests on Task 21. A race or a failure here is a finding to fix, not a run to repeat.

### Task 22: five `Result: PASS` lines in a row, then the record

**Files:**
- Create: `docs/plans/2026-11-29-gofloor-adoption/record.md`
- Create, outside the repository: `WORK/passes`, `WORK/pass-start`, `WORK/pass-end`
- Modify: nothing else

**Interfaces:**
- Consumes: Task 21's green tree; `WORK/adoption-start` (Task 1); `WORK/lint-baseline` (Task 3);
  `WORK/race-run` (Task 4); `WORK/counts` (Tasks 5 to 21); `WORK/suppressions` (Task 21).
- Produces: `WORK/passes` (the five runs) and `record.md`, which Task 24 finishes with the first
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
`vulnerabilities` and `compromised` line reads `ok`, and no line reads `gap`: read the
`Not verified on this host` lines, and any named gap is a finding: record it and do not count the
run. A race, a `FAIL` or an exit 2 is a finding: fix it, say what it was, and start the five again
at one. Do not count a run that did not end `PASS`.

- [ ] **Step 2: Record the five runs**

Write to `WORK/passes`, one line per run: the run's number, the start, the end, the root module's
seed, the `proofs` seed, and the `Result:` line. **Check:** `wc -l WORK/passes` prints 5; every
line holds `Result: PASS`; for each module, its five seeds are equal.

- [ ] **Step 3: Compute the time to green**

Take the first `PASS` line's end field and subtract `WORK/adoption-start`:

```
python3 -c 'import sys; from datetime import datetime; a=datetime.fromisoformat(open(sys.argv[1]).read().strip()); b=datetime.fromisoformat(sys.argv[2]); print(b-a)' WORK/adoption-start END
```

Substitute the first `PASS` line's end field for `END`; both times are UTC. **Check:** one positive
duration is printed; write it in the record, beside the spec's bar, "about a day" (gofloor's spec,
13.2). The record says: "The spec's bar is agent time; this is the elapsed time from Task 1's first
clock reading to the first `PASS`, taken after the stop for the download word, and an upper bound
on the agent time."

- [ ] **Step 4: Write `record.md`**

In `docs/plans/2026-11-29-gofloor-adoption/record.md`, in the form of `docs/proofs/README.md` as
far as it fits:

- `# The quality floor's adoption`
- `## Question`: whether gofloor 0.1.0's `standard` profile reaches `PASS` on rollproof, and what
  the fixes and suppressions cost.
- `## Machine and versions`: Linux, with the CPU count read on the day (`nproc`); Go 1.27.4;
  gofloor v0.1.0; golangci-lint 2.15.0 and govulncheck 1.10.0, as gofloor's ledger names them;
  the date.
- `## Method`: the commands of Tasks 1 to 21, in order, and the five runs of Step 1.
- `## Result`: the five `Result: PASS` lines, the seeds, the lint counts before and after, the run
  of 200 in which the race showed, or `not shown in 600`, from `WORK/race-run`, the time from Step
  3, and the named gaps, if any (none expected).
- `## Decision`: the floor is adopted; the profile stays `standard`; any rule whose findings are
  mostly suppressed is named as a candidate for removal in gofloor's next release (13.2 says
  "before 0.1 ships"; 0.1.0 is the version adopted, so the candidate is for the next release, and
  the record says so), the maintainer's decision; and the finding that every `unused` finding was
  an artifact of which files a tag set compiles is repeated here as a candidate for gofloor's next
  release (the README's "What writing this plan found", item 3).
- End with `Plan assumed: "The standard profile can reach PASS on rollproof in about a day."` and
  `Holds: yes` or `Holds: no`, with the time that decides it.

Then a table `| Rule | Fixed | Suppressed |` for the 18 rules with findings. `Fixed` is the rule's
root and `proofs` counts in `WORK/lint-baseline` (or its latest line in `WORK/counts` when another
task moved it) added together, less its `Suppressed`; `Suppressed` is the number of
`WORK/suppressions` lines that name the rule. Each row's `Fixed` and `Suppressed` add up to that
rule's total; the `Fixed` column and the `Suppressed` column add to 661 together, the sum of the
two totals, 567 and 94, which the record states in a sentence; a rule whose count differs from
`measurements.md` has a sentence saying why. Then a list of the suppressions' reasons, verbatim.

**Check:** read the record against `docs/proofs/README.md`: every heading is there, the five
`PASS` lines are there, each row's `Fixed` and `Suppressed` add up to the rule's total, the two
columns add to 661, a rule whose count differs from `measurements.md` has a sentence saying why,
every suppression in `WORK/suppressions` appears with its reason, and the named gaps, if any, are
there.

- [ ] **Step 5: Commit the record**

```
printf '%s\n' "Record the floor's five green runs" > WORK/msg-task22
git add docs/plans/2026-11-29-gofloor-adoption/record.md
git diff --cached --name-only
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F WORK/msg-task22
```

**Check:** the `git diff --cached --name-only` line lists only the record;
`git log -1 --format=%s` prints the sentence; `git show --stat HEAD` names only the record.

**Done when:** five runs in a row end `Result: PASS` with exit 0, `record.md` holds the form, the
counts and the time, and the commit is made.
