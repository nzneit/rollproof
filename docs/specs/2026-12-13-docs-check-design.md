# A repeatable check of one docs page: design

Date: 2026-12-13.

Status: the maintainer agreed this design section by section on 2026-12-13, in conversation with
an AI session on an Opus model (Opus 5.5, at extra-high effort). On the same day, an Opus 5.5
critique at effort high read the written form. It found 1 critical, 14 important and 7 minor
problems. The maintainer chose the changes, and this version holds them. It waits for the
maintainer's review before any plan is written.

Every persona in this design is fictional, and all of the feedback that the check gives is
synthetic. No real person or real company is described.

## 1. Purpose

The maintainer wants a cheap check that finds real gaps in one rollproof docs page. The maintainer
runs it on demand, on a committed page, before or after an edit, and acts on what it finds.

A spike ran before this design: "Haiku persona agents as synthetic adopters". It lives outside
the repository. On one test page with 10 known gaps, these were its results:

| Arm | Gaps found | False findings | True, useful clusters | Cost of the runs |
| --- | --- | --- | --- | --- |
| 6 Haiku runs with persona cards | 6 of 10 | 16% | 21, of them 13 new | $0.24 |
| 6 Haiku runs without cards | 8 of 10 | 5% | 17, of them 7 new | $0.23 |
| 1 Sonnet run without cards | 6 of 10 | 0% | 8, of them 2 new | $0.36 |

Two judges, one on Fable and one on Opus, cost $12.28 of the spike's $13.42. The cards gave the
most varied findings, but the persona arm found fewer of the known gaps. Its verdict was "adapt":
use plain runs or one Sonnet run, without cards. This design takes Sonnet as the reviewer, and
adds the cards back in a way that should not cost recall.

**Success.** The acceptance runs (section 12) show these things:
- The card turns add true, useful findings beyond the plain pass of the same run, and more than
  turns without a card add. A rule that section 12 fixes in advance decides whether the default
  cards stay.
- A run costs about $1 to $1.50.
- No run presents an unchecked finding as checked. Each failure in section 9 gives exit 2.

## 2. Decisions

| # | Question | Decision |
| --- | --- | --- |
| 1 | When it runs | On demand. The maintainer runs one command under their own Claude login. |
| 2 | What one run covers | One committed page that the maintainer names. The reviewer may read the code and other docs to check a claim. |
| 3 | The model | Sonnet 5.5, at effort high, for the reviewer and for the verifier. |
| 4 | The cards | A plain pass first, then one card a turn, in the same session (section 4). |
| 5 | The checking of findings | A code check of each quote, then a separate Sonnet verifier. |
| 6 | Where it lives | A Go command in this repository. The results go outside it. |
| 7 | Which cards | A roster of 6 in the repository, written for any page. A fixed default of 3. |
| 8 | A failure | Fails closed. The turns that pass are kept, and each failure is named. |
| 9 | The snapshot | The spike's exclusions, and the tool's own folder (section 5). |
| 10 | Proof | Go tests in the floor, and five acceptance runs (section 12). |

**The reviewer, against the alternative.** The spike's best arm was the pool of 6 plain Haiku
runs: 8 of 10 gaps at 5% false, for $0.23 of runs. Its real cost is in checking: the pool gave
about 66 findings to verify, and the Sonnet run gave 9. One Sonnet run found 6 of 10, above the
Haiku mean of 5.33 for one run, with no false findings. The maintainer chose Sonnet. This rests on
one Sonnet run, and the acceptance runs measure it again.

## 3. The command

```
go run ./tools/docscheck [flags] <page>
```

`<page>` is a path from the repository's root, such as `docs/message-systems.md`. The command
runs from the root of a clone or of a worktree, and behaves the same in bash and fish. The flags
come before the page. Go's flag parser stops at the first argument that is not a flag, so the tool
exits 1 when it gets more than one argument after the flags, and names them.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--commit` | `HEAD` | The commit whose page and code the run reads |
| `--cards` | `platform,actions,security` | The turns after the plain pass, in order: card slugs, `again`, or `none` |
| `--goal` | none | What the reader wants from the page. Without it, the reader takes the purpose that the page states. |
| `--out` | `rollproof-work/docs-check` beside the main clone | The folder that receives each run's folder |
| `--max-usd` | `3` | The run's limit on cost, checked before each turn (section 10) |

**The main clone** is the folder that holds the repository's `.git` folder: the parent of
`git rev-parse --git-common-dir`. So the default `--out` is the same from a worktree, and is never
inside the repository.

**Committed text only.** The run reads the page and the code from the commit. When `--commit` is
`HEAD` and the page has uncommitted changes, the tool exits 1 with "commit the page first". When
other tracked files have uncommitted changes, the first line of the output says so.

**Exit codes**, after the tool's own scheme:
- **0:** every session passed its checks (section 9);
- **2:** something is not verified, and the first line of the output names it;
- **1:** a usage error, such as a page that does not exist at the commit, an unknown card, a bad
  flag, an uncommitted page, `--max-usd` below the first turn's cap, or a second run while
  another holds the lock (section 5).

**The interface, designed twice.** A bun script, `bun tools/docs-check/run.ts <page>`, would
adapt about 2,200 lines of the spike's TypeScript. It lost because this repository's CI runs only
the Go floor, so nothing would keep a bun tool working as the repository changes. The Go command
ports the logic, test first, and the floor tests and lints it on every pull request. It uses the
standard library alone, and it lives in the root module as `package main` under `tools/docscheck`.

## 4. One run, step by step

1. **The snapshot.** The tool takes its lock, and unpacks the page and the code at the commit into
   a neutral folder (section 5).
2. **The reviewer, turn 1: the plain pass.** One Sonnet session reads the page as a reader who is
   new to rollproof. It walks through the page on paper, toward the goal, and reports every gap
   (section 6).
3. **The reviewer, turns 2 to n: the cards.** The same session resumes once for each card, in the
   order of `--cards`. The turn's input holds the card and the goal, and asks: "Read the page
   again as this reader. Name the earlier findings that this reader would also raise, by their
   ids. Report what this reader adds. A turn with nothing to add passes when it gives its reason."
   Resuming reuses the reading that the session has cached, so a card turn costs less than a new
   run.
4. **The quote check.** Code checks that each finding's quote is at its cited line (section 6). A
   finding whose quote is not there is set aside. It never reaches the verifier.
5. **The verifier.** A fresh Sonnet session checks each finding against the snapshot (section 7).
   It does not see which turn raised a finding.
6. **The output.** The tool writes the run's folder, prints a short summary (section 11), and
   releases its lock.

**`again`** is a turn with no card: "Read the page again, as the same new reader." It is not a
card. The acceptance runs use it to tell the effect of the cards from the effect of more turns.

The sessions run one after another. Each turn has a time limit of 20 minutes.

## 5. The snapshot and the command line

**The snapshot** is a `git archive` of the commit, unpacked into
`<user cache folder>/rpdc/repo`.
- **The lock.** The tool holds an exclusive lock on `<user cache folder>/rpdc/lock` for the whole
  run. When another run holds it, the tool exits 1. Then it empties the folder. It makes the old
  tree writable first, because the last run left it read-only.
- The path is the same for every run, so all runs share one project folder under
  `~/.claude/projects`. The path names no page, persona or commit, because the agent can see its
  working folder.
- The snapshot has no `.git`, so it holds no later history.
- It leaves out `docs/plans`, `docs/specs` and `docs/proofs`, which hold the project's records and
  earlier reviews. The pages cite `docs/specs` as their source, so the reviewer is told that these
  folders are left out, and the verifier has a reason for findings about them (section 7).
- It leaves out `tools/docscheck`, which holds this tool's cards, prompts and test fixtures.
- It leaves out `AGENTS.md` and `CLAUDE.md`, which an agent could load as its own instructions.
- **The unpacking.** The tool reads the archive with Go's `archive/tar`. It skips the global header
  that `git archive` adds, which holds the full commit id. It refuses an absolute name, a name with
  `..`, and a link. Then it checks that the snapshot holds as many files as the commit, less the
  files left out.
- The tool makes the snapshot read-only after unpacking.

**The command line of each turn.** These are the spike's flags, which its probe and its 20 real
sessions proved under the maintainer's login. The prompt goes in by stdin.

```
claude -p --safe-mode --restricted --tools Read,Grep,Glob --strict-mcp-config
  --disable-slash-commands --permission-mode dontAsk --permission-prompts none
  --system-prompt <ours> --model claude-sonnet-5-5 --effort high --session-id <uuid>
  --output-format stream-json --verbose --json-schema <schema> --max-budget-usd <cap>
```

Every turn after the first in a session uses `--resume <session>` in the place of
`--session-id`. A resumed session keeps its first system prompt. So the system prompt is the same
on every turn of a session, and everything that belongs to one turn, such as the card and the
goal, goes in that turn's stdin.

The tool starts each turn with `exec.CommandContext`, in a process group of its own. On the time
limit it stops the whole group, because the CLI starts helpers.

**The transcript.** After each turn, the tool finds the session's transcript as `<session>.jsonl`
under `~/.claude/projects/*/`, and requires exactly one. It copies the transcript into the run's
folder. It reads streams and transcripts line by line with no limit on a line's length, because a
tool result can hold a whole file.

## 6. The reviewer

**The system prompt** says the following:
- The reader is new to rollproof and works on paper only. They cannot run anything, and must not
  claim to have run anything.
- They follow the page toward the goal, and report what stops them, misleads them, or makes them
  guess.
- Every finding quotes the page, or a file that the page leads to, at a cited line.
- The current folder is a copy of rollproof at the version under test. It leaves out the project's
  internal notes: `docs/plans`, `docs/specs` and `docs/proofs`.

The plan ports the spike's reviewer prompt and fixes its text.

**The reply** of each turn has these fields:
- `walkthrough`: the steps that the reader takes on paper, each with its action and where it is.
  Turn 1 must give it. A card turn may give an empty list.
- `outcome`: `reached the goal on paper`, `stopped` or `gave up`, and `stopped_at`;
- `findings`: at most 15 on turn 1, and at most 8 on a later turn;
- `also_raises`: on a later turn, the ids of earlier findings that this reader would also raise.
  The tool gives the earlier ids in the turn's stdin. On turn 1, the list is empty.
- `no_findings_reason`: required when `findings` is empty.

**A finding** has these fields:
- `file` and `line`;
- `quote`;
- `problem`: `missing`, `unclear`, `wrong`, `contradicts` or `blocks my situation`;
- `claim`;
- `evidence`: a list of `{file, line}`;
- `severity`: `blocker`, `risky guess`, `friction` or `polish`;
- `ask`.

The tool, not the model, gives each finding its id and its lens: `plain`, `again`, or the card's
slug.

**The quote rule** is the spike's strict one, which the maintainer chose for the spike on
2026-12-10:
- The quote passes when it occurs in the cited file, within 3 lines before or after the cited
  line. It may cross lines.
- Whitespace is normalised, and the Read tool's line-number prefix is removed.
- A quote fails when it holds no letter or digit.
- A quote also fails when it holds fewer than 4 words and fewer than 20 characters.

**The cited file** must be inside the snapshot. The tool accepts a path from the snapshot's root,
an absolute path inside the snapshot, a `./` path, and a `:line` suffix. A path that starts with
`~`, or that leaves the snapshot, fails the quote check.

**Too many set aside.** When more than half of a turn's findings fail the quote check, the turn is
not verified. That points to a fault in the tool or in the turn, not to a page with no gaps.

The plan ports the rule with its tests.

## 7. The verifier

The verifier is a fresh Sonnet session in the same snapshot, under the same command line and the
same checks.

**Its inputs, for each batch:**
- the page under test, and the goal;
- the known limits: section 15, "Not in the first release", of
  `docs/specs/2026-11-13-rollproof-design.md`, read from the commit and given inline. If the tool
  cannot find that section at the commit, the run is not verified.
- for each finding: its `id`, `file`, `line`, `quote`, `problem`, `claim` and `evidence`, and the
  10 lines before and after its citation.

It does not get the lens, the `ask` or the `severity`.

**The order.** Each finding gets a random id. Findings that cite the same lines come together, in a
random order. The seed goes in `run.json`. So neither the ids nor the order show which turn raised
a finding. A claim's own words can still show a card's setup (section 13).

**The rules for truth,** ported from the spike's judges:
- **"The page does not say X"** is true when the page does not say it. If another file says it, the
  verifier names that place. The finding can still be useful, because the page itself is the gap.
- **"The docs say X nowhere"** is false when any file in the snapshot says it.
- **A claim that a step fails or behaves a certain way** is true only with evidence in the
  snapshot. Otherwise it is unverifiable.
- **A claim about the tool** is true only with evidence in the code.
- **A setup artifact** is a finding about a file that the snapshot leaves out, or about a file of
  the reader's own that is not on disk. Its truth is `unverifiable`, and its reason is
  `setup artifact`.

**A verdict** has these fields:
- `id`;
- `truth`: `true`, `false` or `unverifiable`;
- `truth_evidence`: a list of `{file, line}`, holding at least one place for `true` or `false`;
- `useful`: a boolean;
- `not_useful_reason`: `none`, `generic advice`, `out of scope`, `limit already stated`,
  `style only`, `setup artifact`, `false` or `unverifiable`;
- `same_as`: the id of a finding earlier in the verifier's order that makes the same point, or
  null.

**The rules, which code checks:**
- Every finding of the batch gets exactly one verdict. None is missing, none is extra, and none
  comes twice.
- `useful` is true exactly when `not_useful_reason` is `none`.
- The reason is `false` exactly when `truth` is `false`.
- The reason is `unverifiable` or `setup artifact` exactly when `truth` is `unverifiable`.
- Each place in `truth_evidence` names a file in the snapshot and a line inside it.
- `same_as` names a finding that comes earlier in the verifier's order, so it never names itself
  and never makes a cycle.

A batch whose verdicts break a rule is not verified, and its findings are shown as "not verified".

The spike's judges had no reason for a wrong finding. So one of them marked such a finding "not
useful" with no reason, and two of its batches were voided (spike follow-up 1). The reasons
`false` and `unverifiable`, and the rules in both directions, close that gap.

**Batches.** The verifier takes at most 40 findings in a turn. Beyond that, it resumes its own
session for each further batch, with the batch's inputs in its stdin.

## 8. The cards

**The roster** is 6 cards in `tools/docscheck/cards/`, one Markdown file each. They are adapted
from cards that the spike drafted and that the maintainer approved at its stop 1.

| Slug | Who | What the card is for |
| --- | --- | --- |
| `solo` | A solo developer on a laptop, with no CI | The shortest way to a first pass |
| `actions` | A team developer whose CI is GitHub Actions, with the chart in an OCI registry | A run in CI, and a chart that is not in the repository |
| `kafka` | A team developer whose service runs on Kafka | A stack that no example uses |
| `platform` | A platform engineer on GitLab CI, with the chart in an OCI registry | A run for several teams, on CI that the page may not name |
| `sre` | An SRE | What a pass shows, and what it can hide |
| `security` | A security reviewer, with a container engine that is not Docker | Logins, what the evidence keeps, and what runs on the laptop |

**The facts on a card** describe the reader's own setup: their CI, where their chart lives, their
container engine, their logins, and their stack in one line. A card holds no fact that fits only
one page, such as a broker's topology, how the trace of a message is read, or where a message id
travels. So a card works on any page.

**The format.** Each card keeps the spike's fields:
- the system;
- where it runs;
- the constraints;
- what they know;
- what they have not done;
- when they give up;
- what they care about;
- what they push back on.

The goal changes. In the spike it was "reach a pass with the copy". Here it is "use this page for
what it says it is for, in your situation".

**The rules.**
- Each card begins with the notice line.
- A test lists the name-like words of each card against an allowed list, so that no real person
  or company can slip in.
- The maintainer approves the 6 cards before they are committed.

**The default** is `platform,actions,security`.
- The evidence comes from one page. In the spike, `platform`'s facts traced 4 of the persona-only
  finds, `actions`'s 3, and `security`'s and `kafka`'s 2 each. Most of those traced to facts that
  this design now leaves off the cards. Under the rule above, `platform`'s facts traced 1 find,
  `actions`'s 2, `security`'s 1 and `kafka`'s 2.
- After `platform` and `actions`, `kafka` would add a find that the maintainer marked *act*, and
  `security` a find marked *not now*. `security` takes the third place as a judgement, not on the
  count: its concerns, logins and what the evidence keeps, look at any page from a side that the
  other two do not.
- The acceptance runs test the default (section 12). Between them, it stays fixed, so that runs on
  one page stay comparable.

## 9. The checks, and failing closed

**The checks.** A turn is verified only when every check below holds. A check that has no evidence
to read fails. No check passes on an empty or missing record.

0. **This turn.** The stream's init and result events carry the turn's session id. The transcript
   holds this turn's stdin in a user entry, so a card turn's card reached the session. The init's
   `cwd` is the snapshot. Every tool-use id in the stream is also in the transcript. The turn's
   entries hold at least one assistant entry and one API request entry. The turn's entries are
   those from the one that holds its stdin to the end of the transcript, and checks 2 to 4 and 8
   read only those.
1. The turn exits with 0. Its result event holds `structured_output`. The tool decodes it with
   `encoding/json/v2` into its Go types, refusing unknown fields, keys in the wrong case and
   duplicate keys. Then it checks that each required field is there, and each field's allowed
   values. It uses no schema library.
2. On every model entry of the turn, the model and effort match the launch
   (`claude-sonnet-5-5`, `high`). The CLI's own `<synthetic>` entries are skipped.
3. Every tool call is Read, Grep, Glob or StructuredOutput, and so is every tool in the init.
4. No tool call outside the snapshot succeeds. A call that `--restricted` refuses is recorded and
   reported, and does not fail the turn.
5. The stream's init event says `apiKeySource: none`, so the turn ran on the maintainer's login
   and not on an API key.
6. The turn ended normally, not on its budget cap, its time limit or an error.
7. The reply holds no email address of the account.
8. **The context.** Every attachment entry of the turn is of a type on an allowed list, taken from
   the spike's real sessions. Any other type fails the check. So if a later CLI starts to load the
   maintainer's CLAUDE.md, memory or skills into a session, the check fails, rather than letting
   that text reach `findings.md`.

These port the spike's run checks, with changes. Check 5 is new; the spike ran it only before its
runs. Check 8 replaces the spike's canary phrases. The spike's notice check goes, because the tool
writes the notice itself, and so does its handle check (section 14).

**The email.** The CLI puts the account's email into the context, and no flag removes it. The
tool takes the email from the turn's `session_context` attachment, which is what the CLI put in.
It also reads the email from Claude's own configuration, and requires the two to match. It holds
the email in memory only. It replaces the email in every file that it writes, without regard to
case, and also in its JSON-escaped form. It never writes the email itself, and it stores no hash
of it either. If either source is missing, or they differ, check 7 cannot run, and the turn is not
verified.

**Failing closed.** In each of these cases the exit code is 2:
- **Turn 1 fails:** nothing goes to the verifier, and the run is not verified.
- **A card turn fails:** the findings of the turns that passed go on. The output names the card
  as not verified.
- **More than half of a turn's quotes are set aside:** the turn fails (section 6).
- **A verifier batch fails, or breaks a rule:** its findings are shown as "not verified", and never
  as true.
- **The cost limit stops the run:** the turns that did not run are named.
- **Ctrl-C or a stop signal:** the tool stops the turn's process group, charges the turn its whole
  cap, writes the run's folder as not verified, and releases its lock.

## 10. Money

- **The caps on each turn:** $1.50 for turn 1, $0.75 for each later turn and $1.00 for each
  verifier batch.
- **The running total.** The spike's pre-flight showed that `--max-budget-usd` counts each turn
  alone, not the session. So the tool keeps its own running total of the session totals that the
  CLI reports. After `--resume`, `total_cost_usd` holds the whole session's cost, so a turn's cost
  is the difference between two totals.
- **A turn with no known cost,** one that hit its time limit, was stopped, or left no result event,
  is charged its whole cap.
- **Before each turn,** the tool checks that the spent total plus that turn's cap stays within
  `--max-usd`. If it would pass it, the tool stops. A `--max-usd` below turn 1's cap is a usage
  error.
- **The limit can be passed by part of one request.** The CLI checks a turn's cap after each
  request, not during it. In the spike's cap test, a cap of $0.0005 ended at $0.00085.

The expected cost of a run with 3 cards is $1.00 to $1.50:
- about $0.40 for the plain pass;
- $0.10 to $0.20 for each card turn;
- $0.30 to $0.50 for the verifier.

The card turns' figure is an estimate. The spike never resumed a Sonnet reviewer, and each card
turn reads the whole session again from the cache. The acceptance runs record each turn's cost.

The dollars are the CLI's estimates at API prices. Under the maintainer's login, they draw on the
limits of the maintainer's plan.

## 11. The output

Each run writes `<out>/<page slug>/<date>-<short commit>-<n>/`, holding:
- **`findings.md`,** the one file to read. It opens with the notice and the status line: verified,
  or not verified with what failed. Then it gives the counts, the cost, and the model and effort
  read back for each session. Then come five groups:
  1. **Act on these:** the true, useful findings. They are ranked by severity, then by how many
     turns raised them. A turn raises a finding when it reports it, when it names it in
     `also_raises`, or when it reports a finding that the verifier joins to it with `same_as`. Each
     shows:
     - the cited line, the quote and the claim;
     - the reader's ask;
     - the verifier's evidence;
     - the turns that raised it.
  2. **True, but not useful,** with the reason.
  3. **False, unverifiable, or a setup artifact,** with the verifier's evidence, ranked by
     severity. These show what the verifier took out.
  4. **Not verified:** the findings of a verifier batch that failed.
  5. **Quote not found:** the findings set aside before verification.

  A group of findings that `same_as` joins goes where its best member goes.
- **`run.json`:** the same data, for a program to read. It adds the CLI's version, the flags, the
  commit, the order of the turns, the verifier's seed and each turn's cost.
- **`sessions/`:** for each turn:
  - its command line and stdin;
  - its stream and stderr;
  - its reply, its checks, and its copy of the transcript.

**The terminal** shows three lines: the status, the counts and the cost, and the path of
`findings.md`.

Nothing is written inside the repository. There is no marking step: the maintainer acts on the
list directly.

## 12. Proof

**The Go tests,** which the floor runs on every pull request:
- the snapshot: what it leaves out, the tar's global header, a refused name or link, the file
  count, and the lock;
- the quote rule, with the spike's cases, and the cited file: an absolute path inside the
  snapshot, a `./` path, a `:line` suffix, a `~` path, a path with `..` that leaves the snapshot,
  and a file that exists only outside it;
- reading streams and transcripts, with a line of 2 MB. The fixtures are small and synthetic, in
  the shape of the spike's sessions, and hold no email.
- each check, with a case that must fail and a case that must pass. Check 0 also fails on a
  missing transcript, on another session's transcript, and on an old transcript that does not
  hold the turn's stdin.
- strict decoding: an unknown field, a key in the wrong case, a duplicate key and a missing field;
- the cost limit, a turn with no known cost, and a stop signal;
- the verdict rules, in both directions, and the batch checks;
- the ranking, the groups, and the exit codes, with an argument after the page;
- one whole run against a fake `claude`. The test binary runs itself as `claude`, from a folder
  that the test puts first on the `PATH`. The test sets `PATH`, `HOME` and the cache folder with
  `t.Setenv`, and calls the run's function in the test process, so the floor's coverage counts it.

The tests that need a git repository make their own, because CI clones with a depth of 1. No test
calls the real `claude`.

**The acceptance runs,** with the maintainer's word. Five runs, about $5 to $8 under the
maintainer's login:
- On the spike's page, with `--commit c6b95b9 docs/message-systems.md`, and with `--goal` set to
  the goal and the system paragraph of the spike's plain brief:
  - 3 runs with the default cards. The order of the cards turns between them:
    - `platform,actions,security`;
    - `actions,security,platform`;
    - `security,platform,actions`.
  - 1 run with `--cards again,again,again`.
- At `HEAD`, 1 run with the default cards on `docs/first-run.md`, which has no key. The AI session
  reads it for setup artifacts, for any trace of the tool's own files, and for findings that fit
  only a page about message systems.

**The scoring.** The AI session scores each run on the spike's page against the spike's key of 10
gaps, and lists each match for the maintainer to check. A gap counts as found when a finding in
"Act on these" matches it, and the recall of all findings is given beside it. Within each run, it
scores turn 1 alone and all the turns together. Each run's turn 1 is a sample of `--cards none`.

**The verifier's marks.** Over the four runs on the spike's page, the AI session checks every
`false` mark, and 10 `true`, useful marks chosen at random, against the source. The verifier passes
when at most 1 of the `false` marks and at most 1 of the 10 `true` marks is wrong. If it fails,
the choice of the verifier's model comes back to the maintainer.

**The rule, fixed in advance.** The default cards stay when, over the 3 runs with cards:
- the card turns add, on average, at least 1 true, useful finding to a run, beyond its turn 1;
- the card turns' share of false findings is at most turn 1's share plus 10 points;
- the card turns add more true, useful findings, on average, than the `again` run's later turns.

If the cards fail the first or second test, the default becomes `none`. If they pass those two but
fail the third, and the `again` turns passed the first two, the default becomes
`again,again,again`. One `again` run is a small sample, and the maintainer reads the counts
before the default changes.

**The yardsticks,** for context and not for the rule: the spike's plain Haiku arm found 8 of 10
over 6 runs, 5.33 for one run, at 5% false. Its one Sonnet run found 6 of 10. Other judges scored
them.

## 13. Limits

- **One page, on paper.** A gap that shows only when a command runs can be missed. The spike's
  page states one such gap only after its block.
- **Committed text only.** The run checks the page at a commit, never the working tree.
- **One verifier.** It is one Sonnet session, the same model as the reviewer, so their errors can
  agree. The acceptance runs measure it once. After that, a wrong truth mark reaches the
  maintainer, and only the maintainer's reading catches it.
- **The cards point attention.** A card's facts make some gaps more likely to be found. That is
  their purpose, and the reason for the plain pass first.
- **The evidence for the cards is small.** It comes from one page and one Haiku run for each card.
  The acceptance runs add 3 Sonnet runs on that page and 1 on another.
- **The lens can show.** A claim's own words can name a card's setup, such as a CI system. Random
  ids and a shuffled order hide the rest from the verifier.
- **The context.** The account's email is in every session's context. The tool keeps it out of
  every file that it writes. Check 8 sees what the transcript records as loaded, and nothing that
  the CLI loads without a record.
- **The CLI can change.** A new version may change a flag's effect. Checks 0 to 8 catch the changes
  that the stream and the transcript show, and `run.json` records the version.
- **The cost limit** can be passed by part of one request (section 10).
- **One run at a time.** All runs share one snapshot folder, and the lock refuses a second run.
- **The transcripts stay.** The CLI keeps its own transcripts under `~/.claude/projects`. The tool
  copies them, and does not delete them.

## 14. Left out

- **The spike's canary phrases.** Check 8 takes their place. It looks at what the transcript
  records as loaded, not for known phrases.
- **The spike's notice and GitHub handle checks.** The tool writes the notice itself. The handle
  is public in this repository's module path.
- **A judge that clusters, and a second judge.** They were most of the spike's cost.
  `same_as` groups repeats.
- **One run for each card.** The runs themselves cost little: the spike's 6 Haiku runs cost $0.24,
  against $0.36 for its one Sonnet run. The cost of more runs is in checking more findings. The
  persona arm failed the spike's cost goal, G4, on its share of the judges' cost.
- **A check of uncommitted text.** The run reads a commit (section 3).
- **Runs in CI, and runs over several pages.** The maintainer chose on-demand runs of one page.
- **A step for marks.** The maintainer acts on `findings.md` directly.
