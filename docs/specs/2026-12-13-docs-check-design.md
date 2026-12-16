# A repeatable check of one docs page: design

Date: 2026-12-13. Amended on 2026-12-15.

Status: the maintainer agreed this design section by section on 2026-12-13, in conversation with
an AI session on an Opus model (Opus 5.5, at extra-high effort). On the same day, an Opus 5.5
critique at effort high read the written form. It found 1 critical, 14 important and 7 minor
problems; the maintainer chose the changes and the file was amended. On 2026-12-15, eleven
parallel section reviewers (flash tier) read the revised form against the repository and found
5 critical, 23 deduplicated important and 16 minor problems; the maintainer ruled on the six
design choices and approved folding in the mechanical fixes and spike values. A whole-document
internal coherence review then found 3 critical, 8 important and 11 minor cross-section seams;
the maintainer ruled on section 12's default-card fallback and baseline rules, and all fixes were
folded in. This version waits for the maintainer's review before any plan is written.

Every persona in this check is fictional, and all of its feedback is synthetic. No real person or
real company is described.

## 1. Purpose

The maintainer wants a cheap check that finds real gaps in one rollproof docs page. The maintainer
runs it on demand, on a committed page, before or after an edit, and acts on what it finds.

A spike ran before this design: "Haiku persona agents as synthetic adopters". It lives outside
the repository; the facts and scoring key that this design uses from it are carried inline in
sections 5 through 10 and 12. On one test page with 10 known gaps, these were its results:

| Arm | Gaps found | False findings | True, useful clusters | Cost of the runs |
| --- | --- | --- | --- | --- |
| 6 Haiku runs with persona cards | 6 of 10 | 16% | 21, of them 13 new | $0.24 |
| 6 Haiku runs without cards | 8 of 10 | 5% | 17, of them 7 new | $0.23 |
| 1 Sonnet run without cards | 6 of 10 | 0% | 8, of them 2 new | $0.36 |

Two judges, one on Fable and one on Opus, cost $12.28 of the spike's $13.42. The cards gave the
most varied findings, but the persona arm found fewer of the known gaps. Its verdict was "adapt":
use plain runs or one Sonnet run, without cards. This design takes Sonnet as the reviewer, and
adds the cards back in a way that should not cost recall.

**Success.**
- The **acceptance runs** (section 12) show these things:
  - The card turns pass section 12's pre-committed rule: they average at least 1 added true, useful
    cluster beyond turn 1, keep their pooled false-finding share within the 4-run turn-1 baseline
    plus 10 percentage points, and beat a qualifying `again` run's later turns on added true,
    useful clusters. Failing this rule switches the default `--cards` value (to `again,again,again`
    or `none`, per section 12) rather than failing the tool itself.
  - A run costs about $1 to $1.50.
  - The verifier passes section 12's mark audit.
  - No run presents an unchecked finding as checked.
- The **Go tests** (section 12) prove that each failure in section 9 gives exit 2.

## 2. Decisions

| # | Question | Decision |
| --- | --- | --- |
| 1 | When it runs | On demand. The maintainer runs one command under their own Claude login. |
| 2 | What one run covers | One committed page that the maintainer names. The reviewer may read the code and other docs to check a claim or follow a link from the page. |
| 3 | The model | Sonnet 5.5, at effort high, for the reviewer and for the verifier. |
| 4 | The cards | A plain pass first, then one card a turn, in the same session (section 4). |
| 5 | The checking of findings | A code check of each quote after each turn, then a separate Sonnet verifier. |
| 6 | Where it lives | A Go command in this repository. The results go outside it. |
| 7 | Which cards | A roster of 6 embedded in the tool, written for any page. A fixed default set of 3. |
| 8 | A failure | Fails closed. A turn's failure stops further turns in that session; findings of earlier turns that passed go on, and each failure is named. |
| 9 | The snapshot | The spike's exclusions, and the tool's own folder (section 5). |
| 10 | Proof | Go tests in the floor, and five acceptance runs (section 12). |

**The reviewer, against the alternative.** On one run, Sonnet found 6 of 10 gaps with 0% false
findings (9 findings to verify), against Haiku's single-run mean of 5.33. The 6-plain-Haiku pool
reached 8 of 10 at 5% false for $0.23 of runs, but produced about 66 unclustered findings to
verify. The maintainer chose Sonnet and added card turns in one resumed session, expecting $1.00
to $1.50 a run (section 10). That choice rests on one cardless Sonnet run; the acceptance runs
measure Sonnet's turn-1 recall again across four runs for context, without a Haiku arm or a
switch-back rule.

## 3. The command

```
go run ./tools/docscheck [flags] <page>
```

`<page>` is a path from the repository's root, such as `docs/message-systems.md`. The tool
normalises it with `path.Clean` (stripping a leading `./`), and rejects an absolute path, a path
that leaves the root with `..`, a path inside any excluded folder or file (section 5), or a path
that is not a regular file at `--commit` (such as a missing file or a directory). The
command runs from the root of a clone or of a worktree, and behaves the same in bash and fish.
The flags come before the page. Go's `flag.FlagSet` (with `flag.ContinueOnError`) stops at the
first argument that is not a flag, so the tool exits 1 when it gets 0 or more than 1 argument
after the flags, and names them.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--commit` | `HEAD` | The commit whose page and code the run reads |
| `--cards` | `platform,actions,security` | The turns after the plain pass, in order: card slugs, `again`, or `none` |
| `--goal` | none | What the reader wants from the page. Without it, the resolved goal is `"Use this page for what it says it is for."` |
| `--out` | `rollproof-work/docs-check` beside the main clone | The folder that receives each run's folder |
| `--max-usd` | `3` | The run's limit on cost, checked before each turn (section 10) |

**`--cards` grammar.** `--cards` takes a non-empty comma-separated list with no empty segments.
`none` is valid only as the entire flag value (never combined with slugs or `again`). Duplicate
card slugs are rejected with exit 1; `again` may repeat (as in `--cards again,again,again`).

**The main clone** is derived from `git rev-parse --path-format=absolute --git-common-dir`. When
that path's basename is `.git`, the main clone is its parent directory; in a bare repository with
worktrees (whose common directory is the bare repo folder itself, not `.git`), the bare repo
folder is treated as the clone root, and `rollproof-work/docs-check` sits beside it. So the
default `--out` is identical from the main clone and from any worktree, and is never inside the
repository.

**Committed text only.** The tool resolves `--commit` to a full commit SHA with
`git rev-parse --verify <commit>^{commit}`. When that resolved commit equals `HEAD`'s commit:
- If `<page>` is untracked, newly staged, modified, deleted, or renamed in the index or working
  tree, the tool exits 1 with `"commit the page first"`.
- If other tracked files have uncommitted changes, the tool writes a warning line to `stderr`
  and records the dirty-tree note in `findings.md` and `run.json` (keeping `stdout`'s three-line
  layout intact).

When `--commit` resolves to a commit other than `HEAD`, working-tree changes do not
affect the snapshot and trigger no warning.

**Exit codes**, after the tool's own scheme:
- **0:** every session passed its checks (section 9).
- **2:** something is not verified, and the first line of `stdout` names it. Covers: any snapshot
  unpack or file-count error (section 5); missing section 15 of
  `docs/specs/2026-11-13-rollproof-design.md` at `--commit` (section 7); any section 9 turn check
  failure (including missing or invalid cost), >50% quote-check failures, or verifier verdict-rule
  break; stopping a stage at `--max-usd`; or a stop signal (`SIGINT`/`SIGTERM`).
- **1:** a usage or pre-run environment error (no run folder written): 0 or >1 arguments after
  flags; a bad flag; an invalid `--commit`; a `<page>` that is not a regular file at the commit,
  is inside an excluded path, or is uncommitted at `HEAD`; unknown, empty, mixed-`none`, or
  duplicate `--cards`; a non-finite `--max-usd` or one below turn 1's cap ($1.50); `claude`
  missing from `PATH` or failing `--version`; another run holding the lock (section 5); or an
  unwritable cache or `--out` folder.

**The interface, designed twice.** A bun script, `bun tools/docs-check/run.ts <page>`, would
adapt about 2,200 lines of the spike's TypeScript. It lost because this repository's CI runs only
the Go floor, so nothing would keep a bun tool working as the repository changes. The Go command
ports the logic, test first, and the floor tests and lints it on every pull request. It uses the
standard library alone, and it lives in the root module as `package main` under `tools/docscheck`.

## 4. One run, step by step

1. **Pre-flight and snapshot.** The tool validates flags and `<page>`, resolves `--commit`, runs
   `claude --version` to verify `claude` is executable on `PATH` and record its version for
   `run.json`, takes its exclusive lock, unpacks the commit into a neutral folder (section 5), and
   reads section 15 of `docs/specs/2026-11-13-rollproof-design.md` from `--commit` (section 7). If
   section 15 is missing or unpacking fails, the tool writes a `not verified` run folder, releases
   the lock, and exits 2 before starting any session.
2. **The reviewer, turn 1: the plain pass.** One Sonnet session reads the page as a reader who is
   new to rollproof. It walks through the page on paper, toward the resolved goal, and reports
   every gap (section 6). Immediately after turn 1 finishes, the tool runs checks 0 to 8
   (section 9) and the quote check (section 6). If turn 1 fails any check (including >50% of its
   findings failing the quote check or no known cost), turns 2 to n and the verifier do not run,
   the unrun turns are named, and the run exits 2.
3. **The reviewer, turns 2 to n: the cards.** The same session resumes once for each entry of
   `--cards`, in order. Before starting each turn, the tool checks the budget reservation
   (section 10) and records the transcript's entry count (section 9). If the budget reservation
   would exceed `--max-usd`, the tool stops starting further reviewer turns, marks the run
   `not verified` (naming the unrun turns), and proceeds to Step 4 using the reserved verifier
   budget. Otherwise, the turn's stdin holds the card (for a card turn), the resolved goal, and
   each earlier quote-passing finding from passed turns as `<id> (<file>:<line>): <claim>`,
   asking: "Read the page again as this reader. Name the earlier findings that this reader would
   also raise, by their ids. Report what this reader adds. A turn with nothing to add passes when
   it gives its reason." Immediately after each turn, the tool runs checks 0 to 8 and the quote
   check. If a turn fails any check (including >50% quote failures or no known cost), no further
   turns run in the reviewer session; findings from earlier passed turns still go to the verifier,
   and the failed and unrun turns are named.
4. **The verifier.** If 0 quote-passing findings exist across all passed reviewer turns, the
   verifier is skipped (no verifier session is recorded). Otherwise, a fresh Sonnet session checks
   the quote-passing findings against the snapshot in batches of at most 40 (section 7), without
   seeing which turn raised each finding. Before each verifier batch, the tool checks
   `spent + 1.00 <= --max-usd` (section 10) and records the transcript's entry count (section 9).
   If a batch would exceed `--max-usd`, fails any check (including no known cost), or breaks a
   verdict rule, no further verifier batches run; that batch's findings and all remaining
   unverified batches go to Group 4 (`Not verified`), and the run exits 2.
5. **The output.** The tool writes the run's folder, prints the three-line summary to `stdout`
   (section 11), and releases its lock.

**`again`** is a turn with no card: "Read the page again, as the same new reader." It is not a
card. The acceptance runs use it to tell the effect of the cards from the effect of more turns.

The sessions run one after another. Each turn has a time limit of 20 minutes.

## 5. The snapshot and the command line

**The snapshot** is a `git archive` of the resolved commit, unpacked into
`<user cache folder>/rpdc/repo`.
- **The lock.** The tool holds a non-blocking exclusive `flock` (`syscall.Flock` with
  `LOCK_EX | LOCK_NB`) on `<user cache folder>/rpdc/lock` for the whole run. If another run holds
  it, the tool exits 1. On exit, the tool closes the descriptor and never unlinks the lock file,
  so `SIGKILL` leaves no stale lock and concurrent runs have no unlink race. After taking the
  lock, the tool makes any old snapshot tree writable and empties it.
- The path is the same for every run, so all runs share one project folder under
  `~/.claude/projects`. The path names no page, persona or commit, because the agent can see its
  working folder.
- The snapshot has no `.git`, so it holds no later history.
- It leaves out `docs/plans`, `docs/specs` and `docs/proofs`, which hold the project's records and
  earlier reviews. The pages cite `docs/specs` as their source, so the reviewer is told that these
  folders are left out, and the verifier has a reason for findings about them (section 7).
- It leaves out `tools/docscheck`, which holds this tool's cards, prompts and test fixtures.
- It leaves out `AGENTS.md` and `CLAUDE.md` at any depth in the tree, which an agent could load as
  its own instructions.
- Passing any `<page>` inside these excluded paths is rejected with exit 1 (section 3).
- **The unpacking.** The tool reads the archive with Go's `archive/tar`. It skips the PAX global
  header that `git archive` adds (which holds the full commit id). It refuses any non-local path
  (per `filepath.IsLocal`, rejecting absolute paths and `..` path segments without rejecting
  valid names such as `a..b.md`), and refuses any tar entry type other than regular files and
  directories (no symlinks, hardlinks, device nodes or FIFOs). Then it checks that the snapshot
  holds as many regular files as `git ls-tree -r -z --name-only <commit>`, less the excluded
  paths.
- The tool makes the snapshot read-only after unpacking.

**The command line of each turn.** These are the spike's flags, which its probe and its 35 real
sessions proved under the maintainer's login. The prompt goes in by stdin.

```
claude -p --safe-mode --restricted --tools Read,Grep,Glob --strict-mcp-config
  --disable-slash-commands --permission-mode dontAsk --permission-prompts none
  --system-prompt <ours> --model claude-sonnet-5-5 --effort high --session-id <uuid>
  --output-format stream-json --verbose --json-schema <schema> --max-budget-usd <cap>
```

Every turn after the first in a session uses `--resume <session>` in the place of
`--session-id`. A resumed session keeps its first system prompt. So the system prompt is the same
on every turn of a session, and everything that belongs to one turn, such as the card, the
resolved goal and earlier findings (`<id> (<file>:<line>): <claim>`), goes in that turn's stdin.

**Process group and teardown.** The tool starts each turn with `exec.CommandContext`, `cmd.Dir`
set to the snapshot, and `SysProcAttr{Setpgid: true}` so the turn runs in its own process group.
It overrides `cmd.Cancel` to stop the whole process group (`-pid`, `SIGTERM` followed by `SIGKILL`
after a short grace period) and sets `cmd.WaitDelay` so `cmd.Wait()` cannot block indefinitely on
helper pipes. The same group teardown runs on both the 20-minute time limit and stop signals
(`SIGINT`/`SIGTERM`, section 9).

**The transcript.** After each turn, the tool looks for `<session>.jsonl` under
`~/.claude/projects/*/` and requires exactly one match. Finding `0` or more than `1` match fails
that turn's Check 0 (not verified, exit 2) rather than aborting the run. It copies the transcript
(redacted, section 9) into the run's folder. It reads streams and transcripts line by line with no
line-length limit (`bufio.Reader`), because a tool result can hold a whole file.

## 6. The reviewer

**The system prompt** says the following:
- The reader is new to rollproof and works on paper only. They cannot run anything, and must not
  claim to have run anything.
- They follow the page toward the goal, and report what stops them, misleads them, or makes them
  guess.
- Every finding quotes the page, or a file that the page leads to, at a cited line.
- The current folder is a copy of rollproof at the version under test. It leaves out the project's
  internal notes: `docs/plans`, `docs/specs` and `docs/proofs`.
- Account and environment details in context belong to the operator and must not appear in the
  reply.

The plan ports the spike's reviewer prompt (`COMMON_RULES` and `WALK_AND_RECORD`), removing the
spike-only fields (`kind`, `what_i_did`, `my_guess`, `situation`, `notice`, `persona`,
`start_page`), moving cards out of the system prompt into each turn's stdin, and adding
`also_raises`.

**The reply** of each turn is a JSON object with these required top-level fields (validated by
Check 1, section 9; all required non-empty strings below are checked after trimming whitespace):
- `walkthrough`: array of `{step: int, action: string, where: string}` (non-empty `action` and
  `where`). Must be non-empty on turn 1; may be empty `[]` on any later turn (card or `again`).
- `outcome`: `"reached the goal on paper"`, `"stopped"` or `"gave up"`.
- `stopped_at`: string. Must be `""` when `outcome` is `"reached the goal on paper"`, and
  non-empty otherwise.
- `findings`: array of at most 15 items on turn 1, and at most 8 on a later turn.
- `also_raises`: array of strings. Must be `[]` on turn 1; on a later turn, unique canonical IDs
  drawn strictly from the earlier-finding IDs given in that turn's stdin.
- `no_findings_reason`: string. Must be non-empty when `findings` is empty, and `""` when
  `findings` is non-empty.

**A finding** has these required fields:
- `file` (non-empty string) and `line` (integer `>= 1`);
- `quote` (string);
- `problem`: `"missing"`, `"unclear"`, `"wrong"`, `"contradicts"` or `"blocks my situation"`;
- `claim` (non-empty string);
- `evidence`: array of `{file: string, line: int >= 1}` (may be `[]`, e.g. for `missing`);
- `severity`: `"blocker"`, `"risky guess"`, `"friction"` or `"polish"`;
- `ask` (non-empty string).

The tool, not the model, gives each quote-passing finding a canonical ID (such as `f1`, `f2`, ...)
and records its turn number and lens (`1:plain`, `2:platform`, `2:again`, etc.).

**The quote rule** ports the spike's strict `spec` rule (chosen on 2026-12-10), evaluated in this
exact order immediately after each turn:
1. Strip Read-tool line-number prefixes per line: remove leading `^[ \t]*\d+(?:\t|→)` from each
   line of `quote`.
2. Normalise whitespace: replace every run of whitespace (`\s+`, including CRLF and newlines) with
   a single ASCII space and trim.
3. Reject (`no-text`) if the normalised quote holds no Unicode letter or digit (`\p{L}` or
   `\p{N}`).
4. Reject (`too-short`) if the normalised quote has fewer than 4 space-separated words AND fewer
   than 20 characters (runes).
5. Resolve `file` inside the snapshot (canonicalising both the snapshot root and the resolved path
   with `filepath.EvalSymlinks` so symlinked parent folders of the cache directory do not break
   valid absolute paths):
   - Accept a repo-relative path, an absolute path inside the snapshot, a `./` path, and a
     trailing `:\d+(?:-\d+)?` suffix. If a single `:N` suffix is present and `N != line`, reject
     (`not-near`).
   - Reject (`no-file`) an empty path, a path starting with `~`, a path leaving the snapshot, a
     directory, a binary file (null byte in the first 8192 bytes), or a missing file.
6. Require `1 <= line <= lineCount(file)` (else `not-near`).
7. Join lines `[max(1, line-3), min(lineCount(file), line+3)]` with a single space, apply the same
   whitespace collapse, and require case-sensitive exact substring containment (so a multi-line
   quote must fit within that 7-line window; else `not-near`).

Once a finding passes the quote rule, the tool normalises its `file` to the clean repo-relative
slash path inside the snapshot (stripping the snapshot root, any leading `./`, and any
`:N`/`:A-B` suffix) before storing it, passing it to later turns' stdin or the verifier, or
writing `findings.md`.

**Too many set aside.** When more than half of a turn's findings fail the quote check
(`failed * 2 > total`), the turn fails closed (section 9, exit 2). None of that turn's findings
(not even quote-passing ones) enter `also_raises`, the verifier, or `findings.md`, and no further
turns run in the reviewer session.

The plan ports the quote rule with the spike's test cases.

## 7. The verifier

The verifier is a fresh Sonnet session in the same snapshot, under the same command line and the
same checks (section 9). If 0 quote-passing findings exist across all passed reviewer turns, the
verifier is not called.

**Pre-flight limits extraction.** Before turn 1 starts, the tool extracts section 15 (from the
heading `## 15. Not in the first release` up to the next `## ` heading — currently `## 16. Sources`
— or end of file) of `docs/specs/2026-11-13-rollproof-design.md` from `--commit`. If that file or
the `## 15. Not in the first release` heading cannot be found at `--commit`, the run fails closed
(exit 2) before spending any budget.

**Its inputs, for each batch:**
- the page under test, and the resolved goal;
- the extracted section 15 known limits, inline;
- for each finding: its temporary random verifier `id`, `file`, `line`, `quote`, `problem`,
  `claim` and `evidence`, and the 10 lines before and after its citation (clamped to file bounds).

It does not get the turn number, lens, `ask` or `severity`.

**Blinding and ID remapping.** Before building verifier inputs, the tool maps each finding's
canonical ID (`f1`, `f2`, ...) to a fresh random verifier ID drawn from a PRNG whose seed is
recorded in `run.json`. Findings that cite the same `{file, line}` stay together, and groups are
shuffled using that seed. After verification, verdict `id` and `same_as` values are translated
back to canonical IDs. Neither the IDs nor the order show which turn raised a finding (a claim's
own words can still reveal a card's setup, section 13).

**The rules for truth,** ported from the spike's judges:
- **"The page does not say X"** is true when the page does not say it. If another file says it, the
  verifier names that place. The finding can still be useful, because the page itself is the gap.
  When no other file mentions X, `truth_evidence` cites the finding's own line on the page.
- **"The docs say X nowhere"** is false when any file in the snapshot says it.
- **A claim that a step fails or behaves a certain way** is true only with evidence in the
  snapshot. Otherwise it is unverifiable.
- **A claim about the tool** is true only with evidence in the code.
- **A setup artifact** is a finding about a file that the snapshot leaves out (`docs/plans`,
  `docs/specs`, `docs/proofs`, `tools/docscheck`, `AGENTS.md`, `CLAUDE.md`), or about a file of
  the reader's own repository that is not on disk. Its truth is `unverifiable`, and its reason is
  `setup artifact`.

**The reply** of each verifier batch is a JSON object with one required field:
- `verdicts`: array of verdict objects (one per finding in the batch).

**A verdict** has these required fields:
- `id` (string);
- `truth`: `"true"`, `"false"` or `"unverifiable"`;
- `truth_evidence`: array of `{file: string, line: int >= 1}`;
- `useful`: boolean;
- `not_useful_reason`: `"none"`, `"generic advice"`, `"out of scope"`, `"limit already stated"`,
  `"style only"`, `"setup artifact"`, `"false"` or `"unverifiable"`;
- `same_as`: string (an earlier verifier ID) or `null`.

**The rules, which code checks:**
- Every finding of the batch gets exactly one verdict. None is missing, none is extra, and none
  comes twice.
- `useful` is `true` exactly when `not_useful_reason` is `"none"`.
- `not_useful_reason` is `"false"` exactly when `truth` is `"false"`.
- `not_useful_reason` is `"unverifiable"` or `"setup artifact"` exactly when `truth` is
  `"unverifiable"`.
- `truth_evidence` holds at least one place when `truth` is `"true"` or `"false"` (it may be `[]`
  when `truth` is `"unverifiable"`).
- Each place in `truth_evidence` resolves via section 6 Step 5's text-file rules (rejecting empty
  paths, `~`, escaping paths, directories, binary files, missing files, and `:N`/`:A-B` suffixes
  since `line` is a separate integer field) to a regular text file inside the snapshot, normalised
  to its clean repo-relative slash path, with `1 <= line <= lineCount(file)`.
- `same_as`, when non-null, names a finding that comes earlier in the verifier's order (so it never
  names itself and never makes a cycle) and shares the same `truth` value (never joining a `false`
  or `unverifiable` finding with a `true` finding).

The spike's judges had no reason for a wrong finding, so one marked such a finding "not useful"
with no reason and two batches were voided (spike follow-up 1). The reasons `"false"` and
`"unverifiable"`, and the bidirectional rules above, close that gap.

**Batches and batch failure.** The verifier takes at most 40 findings in a turn, keeping same-line
groups intact when a group has `<= 40` findings. Beyond 40 findings, it resumes its own session
for each further batch, with the batch's inputs in its stdin. If any verifier batch fails a
section 9 check, breaks a verdict rule, or has no known cost, no further verifier batches run:
that batch's findings and all remaining unverified batches go to Group 4 (`Not verified`), so no
later batch can link `same_as` to a failed batch.

## 8. The cards

**The roster** is 6 cards at `tools/docscheck/cards/<slug>.md`, embedded into the tool via Go's
standard-library `//go:embed cards/*.md` so cards are loaded from the tool's own build regardless
of CWD or `--commit`. They are adapted from cards that the spike drafted and that the maintainer
approved at its stop 1.

| Slug | Who | What the card is for |
| --- | --- | --- |
| `solo` | A solo developer on a laptop, with no CI | The shortest way to a first pass |
| `actions` | A team developer whose CI is GitHub Actions, with the chart in an OCI registry | A run in CI, and a chart that is not in the repository |
| `kafka` | A team developer whose service runs on Kafka | A stack outside the HTTP and AMQP examples (optional domain card, not in the default 3) |
| `platform` | A platform engineer on GitLab CI, with the chart in an OCI registry | A run for several teams, on CI that the page may not name |
| `sre` | An SRE | What a pass shows, and what it can hide |
| `security` | A security reviewer, with a container engine that is not Docker | Logins, what the evidence keeps, and what runs on the laptop |

**The facts on a card** describe the reader's own setup: their CI, where their chart lives, their
container engine, their logins, and their stack in one line. A card holds no fact that fits only
one page, such as a broker's topology, how the trace of a message is read, or where a message id
travels. So the default cards work on any page (`kafka` is available when checking message-system
or custom-probe pages against an alternate stack).

**The format.** Each card file starts with the exact card notice line, then `# <slug>: <role>`,
then 8 bold-labelled fields (carrying no goal of its own):
- `**System:**`
- `**Where it runs:**`
- `**Constraints:**`
- `**What they know:**`
- `**What they have not done:**`
- `**They give up when:**`
- `**What they care about:**`
- `**What they push back on:**`

**Goal composition.** Card files hold no `Their goal` field, avoiding any contradiction with
`--goal`. In each card turn's stdin, the tool gives the resolved goal on its own (section 3),
followed by `"Apply this in the situation on the card below."` On section 12's acceptance runs,
`--goal` supplies the shared system-and-goal brief and the card supplies the reader's constraints,
CI, registry and container engine.

**The rules.**
- Line 1 of every card file is the exact notice line (from the spike's `NOTICE.card`):
  `> Fictional persona. Synthetic feedback. No real person or company.`
- A Go test (section 12) checks every card's opening notice line, heading, and 8 fields, and runs
  a name-like-word check ported from the spike's `nameLike`: reading `# <slug>: <role>` and the
  8 field values, it extracts every run of capitalised words (`^\p{Lu}`, excluding `I` and its
  contractions) not starting a sentence or line, and every capitalised word at a sentence or field
  start, and **fails** if any extracted term is not on an explicit allowed list in the test
  (covering expected sentence starters and approved technical/product terms such as `Kubernetes`,
  `Helm`, `Docker`, `Podman`, `GitHub`, `GitHub Actions`, `GitLab`, `GitLab CI`, `Kafka`, `Avro`,
  `OCI`, `SRE`, `Linux`, `HTTP`, `JSON`, `YAML`, `CI`).
- The maintainer approves the 6 cards before they are committed.

**The default set** is `platform,actions,security`.
- The evidence comes from one page. In the spike, `platform`'s facts traced 4 of the persona-only
  finds, `actions`'s 3, and `security`'s and `kafka`'s 2 each. Most of those traced to facts that
  this design now leaves off the cards. Under the rule above, `platform`'s facts traced 1 find,
  `actions`'s 2, `security`'s 1 and `kafka`'s 2.
- After `platform` and `actions`, `kafka` would add a find that the maintainer marked *act*, and
  `security` a find marked *not now*. `security` takes the third place as a judgement, not on the
  count: its concerns, logins and what the evidence keeps, look at any page from a side that the
  other two do not.
- The acceptance runs test this default set (section 12, rotating their order across the 3 runs).
  Until acceptance finishes and section 12's rule is applied, the default set stays fixed so that
  runs on one page stay comparable.

## 9. The checks, and failing closed

**The checks.** A turn is verified only when every check below holds. A check that has no evidence
to read fails. No check passes on an empty or missing record.

0. **This turn.** Before starting each turn, the tool records `prevCount` (the transcript's entry
   count before launch: `0` for turn 1 of a session, and the previous turn's entry count for a
   resumed turn). After the turn ends, the tool requires exactly one matching `<session>.jsonl`
   under `~/.claude/projects/*/`, requires `len(entries) > prevCount`, and defines
   `turnEntries = entries[prevCount:]`. On turn 1, `turnEntries` starts at index `0`, so any
   session-init attachments written before stdin are inspected. The stream's `init` and `result`
   events must carry the launch's `session_id`; `init.cwd` (canonicalised with
   `filepath.EvalSymlinks`) must equal the canonicalised snapshot root;
   `turnEntries` must contain a non-`tool_result` `user` entry (or `queue-operation` `enqueue`
   entry) whose trimmed text equals this turn's stdin (so repeated identical stdin on
   `--cards again,again,again` cannot match an earlier turn); every `tool_use` id in the stream's
   `assistant` events must appear in `turnEntries`; and `turnEntries` must hold at least one
   non-`<synthetic>` `assistant` entry and at least one non-`<synthetic>` `api-request` entry.
   Checks 2, 3, 4 and 8 inspect all of `turnEntries`.
1. **Exit and strict structured output.** The turn exits with `0`. Its `result` event holds a
   non-null JSON object in `structured_output`. The tool decodes it with `encoding/json/v2` into
   its Go types with `RejectUnknownMembers(true)` (which also rejects wrong-case keys and
   duplicate keys by default), using pointer or presence checks so omitted required fields (and
   `null` values on non-nullable fields such as `useful`, `line`, `stopped_at`,
   `no_findings_reason`) cannot decode silently as zero values, while `same_as` accepts either a
   string or explicit `null` but never omission. Then it validates every required field, allowed
   enum value, and turn constraint from section 6 or section 7 (findings cap 15/8, `walkthrough`
   non-empty on turn 1, `stopped_at`, `no_findings_reason`, `also_raises`). It uses no schema
   library.
2. **Model and effort.** On every non-`<synthetic>` `assistant` entry (`message.model`, `effort`)
   and every non-`<synthetic>` `api-request` entry (`params.model`, `params.output_config.effort`)
   in `turnEntries`, the model and effort match the launch (`claude-sonnet-5-5`, `high`). Because
   Check 0 requires at least one non-`<synthetic>` entry of each kind, `<synthetic>`-only turns
   cannot pass vacuously.
3. **Allowed tools.** Every tool in `init.tools` and every `tool_use` call in `turnEntries` is
   `Read`, `Grep`, `Glob` or `StructuredOutput`.
4. **Paths inside the snapshot.** For every `tool_use` call in `turnEntries`:
   - `Read` checks `input.file_path` (required non-empty string);
   - `Grep` checks `input.path` (defaulting to the snapshot root when omitted; non-empty string when
     present);
   - `Glob` checks `input.path` (defaulting to the snapshot root when omitted; non-empty string when
     present) and also checks `input.pattern` (required non-empty string) whenever it begins with
     `~`, begins with `/`, or contains a `..` path segment.

   Because section 5 forbids symlinks inside the snapshot while parent directories of the cache
   folder may be symlinked, the tool checks containment without failing on nonexistent in-snapshot
   paths (such as broken doc links or links to excluded `docs/specs`) or in-snapshot `Glob`
   wildcards:
   - Reject any missing/non-string/empty checked path, any `~` prefix, and any `Glob`
     `input.pattern` with a `..` segment after a wildcard (`*`, `?`, `[`).
   - Join a relative path to the snapshot root (or, for a relative `Glob` `input.pattern`, to its
     checked `input.path`), clean with `filepath.Clean`, walk up to the longest existing ancestor,
     canonicalise that ancestor with `filepath.EvalSymlinks`, re-attach any remaining suffix, and
     verify the result equals or lies inside the canonicalised snapshot root (via `filepath.Rel`).
   - Any violation fails Check 4 unless the call's matching `user` `tool_result` entry records
     `permissionDecision.decision == "reject"` (in which case the refusal and its `reasonCode` are
     recorded in `sessions/<turn>/checks` and `run.json`, summarised in `findings.md`'s header,
     and do not fail the turn). A call with no result reads as not refused.
5. **Login, not API key.** The stream's `init` event says `apiKeySource: "none"`, so the turn ran
   on the maintainer's login and not on an API key.
6. **Normal completion and known cost.** The turn ended normally (`result.subtype == "success"` and
   `result.is_error == false`), not on its budget cap, its time limit or an error, and reported a
   known valid `total_cost_usd` (present, finite, `>= 0`, and on a resumed turn `>=` the session's
   previous `total_cost_usd`; section 10).
7. **No email in reply.** The reply holds neither the account's email address nor the redaction
   marker `<account-email>` (case-insensitive across all string values).
8. **Allowed context attachments.** For every entry in `turnEntries` with `type == "attachment"`,
   `attachment.type` must be a string on the 10-type allow-list observed across the spike's 35 real
   sessions: `budget_usd`, `credential_org`, `date`, `environment`, `model`, `prompt_snapshot`,
   `session_context`, `silent_turn_reminder`, `structured_output`, `total_tokens_reminder`. Any
   other or missing `attachment.type` fails Check 8, preventing loaded `CLAUDE.md`, memory or
   skills from reaching `findings.md`.

These port the spike's run checks, with changes. Check 5 is new per turn; the spike ran it only
before its runs. Check 8 replaces the spike's canary phrases. The spike's notice check goes,
because the tool writes the notice itself, and so does its handle check (section 14).

**The email.** The CLI puts the account's email into the context, and no flag removes it.
- **Two sources:** the tool reads `oauthAccount.emailAddress` from `~/.claude.json` (under
  `$HOME`) and `attachment.context.userEmail` from the session's `session_context` attachment.
  Because `--resume` emits `session_context` on turn 1 alone (verified in the spike's 6-turn
  resumed session), turns `2..n` read turn 1's `session_context` from the same session transcript
  (and fail Check 7 if multiple `session_context` attachments in the session disagree). Both
  values are trimmed, compared case-insensitively, and held in memory only (never written to disk
  and never hashed to disk).
- **Redaction even on failure:** the tool replaces the email with `<account-email>` (without
  regard to case, and in its JSON-escaped form) in every file that it writes (`findings.md`,
  `run.json`, and every file under `sessions/`). If either source is missing or the two differ,
  Check 7 fails closed, **and** any email present in *either* source is still redacted across
  every written file so no failure can leak an email to disk.

**Failing closed.** In each of these cases the exit code is 2 and line 1 of `stdout` names the
failure:
- **Pre-flight unpack/file-count error or missing section 15 at `--commit`:** no LLM turn runs,
  and the run is not verified.
- **Turn 1 fails** (any of checks 0 to 8, >50% of quotes set aside, or no known cost): turns
  `2..n` and the verifier do not run; turn 1's findings are omitted from all groups of
  `findings.md`; unrun turns are named.
- **A later reviewer turn fails** (any of checks 0 to 8, >50% of quotes set aside, or no known
  cost): no further turns run in the reviewer session; findings of earlier passed turns go on to
  the verifier; the failed turn's findings and `also_raises` are excluded from the verifier and
  from `findings.md`; the failed and unrun turns are named.
- **A verifier batch fails or breaks a rule** (any of checks 0 to 8, verdict-rule break, or no
  known cost): no further verifier batches run; that batch's and all remaining unverified batches'
  findings go to Group 4 (`Not verified`), and never to Groups 1–3.
- **The cost limit stops a stage:** hitting the card-turn reservation stops further reviewer turns
  while still running the verifier on findings from earlier passed turns; hitting `--max-usd`
  before a verifier batch stops further verifier batches and puts unverified findings in Group 4
  (`Not verified`). In both cases, unrun turns or batches are named and the run exits 2.
- **Ctrl-C or `SIGTERM`:** the tool stops the active turn's process group, charges that turn its
  whole cap, writes the run's folder as `not verified` (placing any unverified findings from
  earlier passed turns in Group 4), and releases its lock.

## 10. Money

- **The caps on each turn:** $1.50 for turn 1, $0.75 for each later reviewer turn and $1.00 for
  each verifier batch.
- **Validating `--max-usd`:** `--max-usd` must be a finite number `>= $1.50`
  (`!math.IsNaN(v) && !math.IsInf(v, 0) && v >= 1.50`); otherwise exit 1 as a usage error.
- **The running total.** The spike's pre-flight showed that `--max-budget-usd` counts each turn
  alone, not the session. The tool keeps its own running total of turn costs across all sessions.
  Within one session, turn 1's cost is its reported `total_cost_usd`, and after `--resume`,
  `total_cost_usd` holds that session's cumulative cost, so each resumed turn's cost is the
  difference between consecutive `total_cost_usd` reports for that session.
- **A turn with no known cost** — one that hit its time limit, was stopped by a signal, left no
  result event, or reported a missing, non-finite (`NaN`/`Inf`), negative, or (on resume)
  decreasing `total_cost_usd` — is charged its whole cap. Because a turn with no known cost stops
  further turns in that session (section 9), no resumed turn ever subtracts across a cap-charged
  gap.
- **Budget check before each turn (with verifier reservation):**
  - Before turn 1: `1.50 <= --max-usd` (already enforced by flag validation).
  - Before a card or `again` turn: `spent + 0.75 + 1.00 <= --max-usd`. Reserving one verifier
    batch cap ($1.00) keeps turn 1 and card turns combined from exceeding $2.00 on a default
    `--max-usd 3` run, preserving room for verification.
  - Before each verifier batch: `spent + 1.00 <= --max-usd`.
  If a check would pass `--max-usd`, the tool stops starting further turns of that stage and marks
  the run not verified (exit 2).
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

Each run writes `<out>/<page slug>/<date>-<short commit>-<n>/`:
- `<page slug>`: normalised `<page>` without its trailing `.md`, with `/` replaced by `__` (e.g.
  `docs/message-systems.md` -> `docs__message-systems`), avoiding collisions across folders.
- `<date>`: run start date as `YYYY-MM-DD` in UTC.
- `<short commit>`: 7-character lowercase hex prefix of the resolved commit SHA.
- `<n>`: 1-based integer, one above the highest existing `<n>` for `<date>-<short commit>-*` in
  `<out>/<page slug>/`.

The run folder holds:
- **`findings.md`,** the one file to read. It opens with the exact notice line:
  `Every persona in this check is fictional, and all of its feedback is synthetic. No real person or real company is described.`
  Then the status line (`verified`, or `not verified` with what failed, plus any dirty-tree note),
  then the per-group counts (after `same_as` merging), total cost, any Check 4 tool refusals
  (`reasonCode`s, when non-zero), and the model and effort read back for each turn (or per session
  when uniform, calling out mismatches or missing entries on failed turns). Then come five groups:
  1. **Act on these:** the `true`, `useful` findings (after `same_as` merging). Ranked by the best
     member's `severity` (`blocker > risky guess > friction > polish`), then by how many distinct
     turns raised the item (descending), then deterministically by the best member's `file`,
     `line`, turn number, and numeric canonical ID (`f1 < f2 < ... < f10`). A turn counts at most
     once per merged item (set union of turns that reported a member, named a member in
     `also_raises`, or reported a finding joined via `same_as`). Each item shows:
     - the cited `file` and `line`, `severity`, `quote` and `claim`;
     - the reader's `ask`;
     - the verifier's `truth_evidence` (deduplicated across merged members, sorted by `file`,
       `line`);
     - the turns that raised it, as `<turn>:<lens>` (e.g. `1:plain`, `2:again`, `3:again`).
  2. **True, but not useful:** shows the same fields as Group 1 plus the best member's
     `not_useful_reason`, ranked by the best member's `severity`, then `file`, `line`, turn number,
     and numeric canonical ID.
  3. **False, unverifiable, or a setup artifact:** shows `file`, `line`, `severity`, `quote`,
     `claim`, the best member's `not_useful_reason`, deduplicated `truth_evidence` (when present,
     sorted by `file`, `line`), and the `<turn>:<lens>` list, ranked by the best member's
     `severity`, then `file`, `line`, turn number, and numeric canonical ID. These show what the
     verifier took out.
  4. **Not verified:** findings from passed reviewer turns that were not verified — whether a
     verifier batch failed or broke a rule, `--max-usd` stopped before/during verification, or a
     stop signal intervened — showing `file`, `line`, `severity`, `quote`, `claim`, `ask`, the
     turns that raised it (`<turn>:<lens>`, including any passed turn naming it in `also_raises`),
     and the unverified reason, ranked by `severity`, then `file`, `line`, turn number, and numeric
     canonical ID.
  5. **Quote not found:** findings set aside by section 6's quote or path check on passed turns,
     showing raw `file`, `line`, `severity`, `quote`, `claim`, `<turn>:<lens>`, and section 6's
     failure code (`no-text`, `too-short`, `no-file`, `not-near`), ordered by turn number then
     original index within that turn.

  Findings from a failed reviewer turn (any of checks 0 to 8, >50% quote failures, or no known
  cost) are omitted from all five groups of `findings.md` (keeping raw redacted artifacts in
  `sessions/` and `run.json`, and naming the failed turn in the status line).

  **`same_as` grouping and best member.** Findings from failed verifier batches are never merged.
  For verified findings joined by `same_as`, the group goes where its best member goes, picking
  the best member deterministically: `Group 1 > Group 2 > Group 3`, then highest `severity`, then
  earliest turn, then lowest numeric canonical ID (`f2 < f10`). The merged entry displays that
  best member's `file`, `line`, `quote`, `claim`, `ask`, `severity` and (for Groups 2 and 3)
  `not_useful_reason`.
- **`run.json`:** the same data, for a program to read. It adds the CLI's version (from
  `claude --version` in pre-flight), the flags, the resolved commit, the dirty-tree flag, the turn
  order, the verifier's PRNG seed, ID mapping, any Check 4 tool refusals (`reasonCode`s), and each
  turn's cost.
- **`sessions/`:** one folder per attempted turn, named `reviewer-<n>-<lens>/` and
  `verifier-<n>/`, holding:
  - its command line and stdin;
  - its stream, stderr and checks;
  - its decoded reply and copied transcript when produced (omitted on turns that failed before
    producing them).
  Every file written under the run folder has account emails redacted (section 9).

**The terminal.** On exit 0 and exit 2, `stdout` prints three lines:
1. the status (`verified`, or `not verified: <failure>` on exit 2);
2. the per-group counts and the total cost;
3. the path of `findings.md`.

Exit 1 writes its error to `stderr` and writes no run folder. Any dirty-tracked-files warning on
exit 0 or exit 2 also goes to `stderr` so line 1 of `stdout` always holds the status.

Nothing is written inside the repository by default. There is no marking step: the maintainer acts
on `findings.md` directly.

## 12. Proof

**The Go tests,** which the floor runs on every pull request:
- **CLI & pre-flight:** 0 or >1 args after flags, bad flags, `<page>` normalisation (`./`, `..`,
  absolute), directory `<page>` (exit 1), excluded `<page>` (exit 1), uncommitted `<page>`
  including deleted/renamed (exit 1), dirty tracked files (`stderr` warning on `HEAD`, silent on
  non-`HEAD` `--commit`), `--git-common-dir` absolute path and bare repo resolution, `--cards`
  grammar (empty, mixed `none`, duplicate card slugs, repeated `again`), `--max-usd` (`NaN`,
  `+Inf`, `< 1.50`), missing `claude` on `PATH` (exit 1), missing section 15 at `--commit`
  (exit 2 before Turn 1), and 0-finding run skipping the verifier.
- **The snapshot:** exclusions (including `tools/docscheck` and `AGENTS.md`/`CLAUDE.md` at any
  depth), PAX global header skipped, refused non-local paths and links/devices (while accepting
  `a..b.md`), file count, and `flock` contention without unlink races.
- **The cards:** `//go:embed` loading, opening notice line, heading and 8 fields, and the
  name-like-words check failing on an unlisted name and passing on the allowed list.
- **The quote rule:** the spike's cases (`copy.test.ts`), Read `N\t` and `N→` prefixes, `:line`
  suffix mismatch, out-of-range `line`, symlinked snapshot parent directory, post-check `file`
  normalisation to repo-relative form, directory/binary/`~`/escaping citations, and >50% quote
  failures failing the turn closed and stopping later turns.
- **Streams & transcripts:** reading lines of 2 MB with no scanner limit; small synthetic fixtures
  in the shape of the spike's sessions holding no real email.
- **Every check (0 to 8), pass and fail:**
  - Check 0: missing transcript, `>1` transcripts, symlinked cache parent directory for `init.cwd`,
    pre-stdin attachment caught on turn 1, identical stdin on `--cards again,again,again` sliced
    by `entries[prevCount:]`, missing non-`<synthetic>` `assistant` or `api-request` entry.
  - Check 1: unknown field, wrong-case key, duplicate key, `null` `structured_output`, missing
    required scalar/bool (`useful`, `line`, `same_as`), whitespace-only required strings, invalid
    `also_raises` / `stopped_at` / `no_findings_reason` / findings cap, and verifier `verdicts`
    wrapper validation.
  - Check 2: `assistant` and `api-request` model/effort mismatch, `<synthetic>`-only vacuous-pass
    rejected.
  - Check 3 & 4: disallowed tool, `Grep`/`Glob` omitted `path`, in-snapshot missing-file `Read`
    (broken link or `docs/specs`) passing, in-snapshot wildcard `Glob` passing, escaping `Glob`
    pattern (including `**/../*` and `../../etc/*`) failing, outside `Read`, and `--restricted`
    (`permissionDecision.decision == "reject"`) recorded and allowed.
  - Check 5 & 6: non-`"none"` `apiKeySource`, error/cap/timeout exit, and missing/non-finite/
    negative/decreasing `total_cost_usd` failing Turn 1, later reviewer turns, and verifier
    batches closed.
  - Check 7 & redaction: synthetic email redacted case-insensitively and JSON-escaped across every
    written file (`findings.md`, `run.json`, `sessions/*`); `--resume` reading turn 1's
    `session_context`; mismatch or missing source failing Check 7 while still redacting any email
    found in either source.
  - Check 8: all 10 allowed attachment types pass; an unlisted type fails closed and keeps that
    turn's findings out of `findings.md`.
- **Money & signals:** `$1.00` verifier reservation before card turns (halting card turns while
  still verifying earlier passed turns), pre-batch verifier budget stop (remaining findings to
  Group 4), missing/negative/decreasing `total_cost_usd` charged full cap and halting session
  resume, and `SIGINT`/`SIGTERM` process-group teardown.
- **Verifier & output:** bidirectional verdict rules including non-empty `truth_evidence` for
  `true`/`false` and text-file path validation, `same_as` matching-truth rule, multi-batch `>40`
  findings via `--resume`, batch failure stopping later batches (putting remaining findings in
  Group 4), `same_as` best-member ranking and numeric canonical ID order (`f2 < f10`),
  `also_raises` turn deduplication, `<turn>:<lens>` labels, 3-line `stdout` on exit 0/2, and exit
  codes.
- **One whole run against a fake `claude`.** `TestMain` intercepts a sentinel env var before
  `m.Run()` so `claude` flags (including `--version`) do not trip Go's test flag parser or
  coverage profile, running the test binary itself as `claude` from a temp folder first on `PATH`.
  The test sets `PATH`, `HOME` and `XDG_CACHE_HOME` with `t.Setenv` and calls the run entry
  function in-process (keeping `main()` tiny so the floor's `crap` check counts full coverage).

The tests that need a git repository make their own, because CI clones with a depth of 1. No test
calls the real `claude`.

**The acceptance runs,** with the maintainer's word. Five runs, about $5 to $8 under the
maintainer's login:
- On the spike's page, `--commit c6b95b9 docs/message-systems.md`, with `--goal` set verbatim to
  the spike's plain brief (system paragraph, values files, and goal):
  > Your team's system consumes messages from RabbitMQ. It takes JSON messages from the queue
  > `billing.in`, and for each it publishes the same JSON to the queue `billing.out`. A message's
  > id is the string field `invoice` of that JSON. The system's chart is the folder `chart/` of
  > your repository, and its image is `rollproof-example-system:dev` in the container engine.
  > Its values for a test are in `system-values.yaml` in your repository. A second file,
  > `system-values-fault.yaml`, makes your system lose messages when a pod stops.
  > Copy an example for your own system as `docs/message-systems.md` tells you, and reach a run
  > whose verdict is pass. Then make a second run with `system-values-fault.yaml` in the place of
  > `system-values.yaml`. That run must fail.
  - 3 runs with the default cards, rotating their order between them:
    - `platform,actions,security`;
    - `actions,security,platform`;
    - `security,platform,actions`.
  - 1 run with `--cards again,again,again`.
- At `HEAD`, 1 run with the default cards on `docs/first-run.md`, which has no key. The AI session
  reads it for setup artifacts, for any trace of the tool's own files, and for findings that fit
  only a page about message systems.

**The spike's 10-gap scoring key** (at `c6b95b9` of `docs/message-systems.md`, carried from the
spike's `key.json`):

| ID | Lines | Gap and match rule |
| --- | --- | --- |
| `K1` | 226 | Relative base of paths in `rollproof.yaml`, writing the chart path after copying, or that the error for a missing path does not say so. |
| `K2` | 226 | An entry under `values:` may name a values file, and entry order applies last-wins. |
| `K3` | 226 | How to run with other values (such as a fault): editing `rollproof.yaml` vs a second config file. |
| `K4` | 192, 226 | What copied `rollproof-bad.yaml` is, that it does not run in the copy, or confusing it with the team's fault run. |
| `K5` | 227 | How `send` and `watch` change for an id in a JSON payload field, or what `watch` does with an unreadable result body (general "no guidance" without a payload field does not match). |
| `K6` | 227 | `main_test.go` fails or must change after `send`, `watch` or queue names change. |
| `K7` | 227 | Who makes the Secret for `AMQP_URL`, how, in which namespace, or how `env` reads it. |
| `K8` | 200, 220 | The copy block relies on RabbitMQ's image from block 1, stated only after the block (L220). Truth: "stated only after the block" is `true`; "never stated" is `false`; either wording matches `K8`. |
| `K9` | 64 | The page forbids other pods from carrying the probe's label without naming the label. |
| `K10` | 227 | Making the Secret via `setup` can leak the login into `evidence/commands/setup` via `${env.NAME}` (merely noting inline logins land in evidence is already stated at L141 and does not match). |

**The scoring.** The AI session scores each run on `c6b95b9` against `K1`–`K10` above, and lists
each match for the maintainer to check. A gap counts as found when a finding in Group 1
(`Act on these`) matches it, and recall across all verified findings (Groups 1–3) is reported
beside it. Within each run, it scores turn 1 alone (using turn 1's own unmerged verdicts, so a
later turn joining a turn-1 Group-2 finding via `same_as` cannot inflate turn-1 recall) and all
turns together. Each run's turn 1 is a sample of `--cards none`.

**The verifier's marks.** Over the four runs on `c6b95b9`, the AI session audits against the
snapshot source:
- every `false` mark;
- every `unverifiable` (including `setup artifact`) mark;
- up to 10 distinct `true, useful` marks chosen at random (all if fewer than 10, deduplicated
  across runs, checking both `truth` and `useful`);
- up to 5 distinct `true, not useful` marks chosen at random (all if fewer than 5, deduplicated
  across runs, checking both `truth` and `useful`).

The AI session lists every audited verdict with its source citation for the maintainer to verify.
The verifier passes when at most 1 of the audited `false` + `unverifiable` marks and at most 1 of
the audited `true` marks is wrong. If it fails, the choice of the verifier's model comes back to
the maintainer.

**The rule, fixed in advance.** Define:
- **Added beyond turn 1** (for a run): the count of distinct `same_as` clusters in Group 1
  (`Act on these`) that were not raised by turn 1 (neither reported by turn 1 nor joined to a
  turn-1 finding via `same_as`).
- **False-finding share** (pooled): `false / (true + false + unverifiable)` over individual
  (unmerged) verified findings from the turns in question (excluding `Quote not found` and
  `Not verified`), so each finding belongs to one turn. If the denominator is `0` (`0/0`), the
  false-share check passes.
- **Turn-1 baseline:** the pooled false-finding share across turn 1 of all 4 runs on `c6b95b9`.
- **Qualifying later turns** (evaluated separately for the 3 runs' card turns and for the 1
  `again` run's later turns):
  1. average at least `1.0` added true, useful cluster beyond turn 1; and
  2. pooled false-finding share is at most the 4-run turn-1 baseline plus 10 percentage points.

The default `--cards` value is chosen by these exhaustive cases:
- **Both cards and `again` qualify:** default cards stay when cards average strictly more added
  true, useful clusters than `again` (`card_avg > again_added`); otherwise (tie or `again`
  higher), the default becomes `again,again,again`.
- **Cards qualify and `again` does not:** default cards stay (an `again` run that fails either
  quality bar is disqualified as a challenger).
- **Cards do not qualify and `again` qualifies:** the default becomes `again,again,again`.
- **Neither qualifies:** the default becomes `none`.

Because one `again` run (and any small total of card-turn findings, e.g. `< 5` across the 3 runs)
is a small sample, the maintainer reads the raw counts before the default changes.

**The yardsticks,** for context and not for the rule: the spike's plain Haiku arm found 8 of 10
over 6 runs, 5.33 for one run, at 5% false. Its one Sonnet run found 6 of 10. Other judges scored
them.

## 13. Limits

- **One page, on paper.** The reviewer reads the page and linked docs/code without running
  commands, so a gap that shows only at runtime can be missed (for example, a command block
  relying on an image built earlier whose note appears only later on the page).
- **Committed text only.** The run checks the page at a commit, never the working tree.
- **Excluded internal docs and hardcoded section 15.** `docs/plans`, `docs/specs` and
  `docs/proofs` are left out of the snapshot, so drift between a page and its source spec is not
  checked, and every run requires `docs/specs/2026-11-13-rollproof-design.md` section 15 at
  `--commit`.
- **One verifier.** It is one Sonnet session, the same model as the reviewer, so their errors can
  agree. The acceptance runs measure it once. After that, a wrong truth mark reaches the
  maintainer, and only the maintainer's reading catches it.
- **The cards point attention, and run in one session.** A card's facts make some gaps more likely
  to be found (hence the plain pass first). Resuming one session means later turns see prior turns
  (order sensitivity, which section 12 rotates), and resumed Sonnet card-turn cost is an estimate
  until acceptance measures it.
- **The evidence for the cards is small.** It comes from one page and one Haiku run for each card.
  The acceptance runs add 3 Sonnet runs on that page and 1 on another.
- **The lens can show.** A claim's own words can name a card's setup, such as a CI system. Random
  ids and a shuffled order hide the rest from the verifier.
- **Login-only and fixed model/effort.** Check 5 requires `apiKeySource: "none"` (no API key),
  drawing on the maintainer's plan limits, and Check 2 pins `claude-sonnet-5-5` at effort `high`.
- **The context.** The account's email is in every session's context. The tool keeps it out of
  every file that it writes. Check 8 sees what the transcript records as loaded, and nothing that
  the CLI loads without a record.
- **Undocumented CLI internals can change.** Beyond flag semantics, the tool depends on
  `~/.claude/projects/*/<session>.jsonl`, `~/.claude.json`'s `oauthAccount.emailAddress`, internal
  transcript entry and attachment schemas (`assistant`, `api-request`, `session_context`,
  `permissionDecision`), and Check 8's 10-type allow-list. A CLI update that changes paths or adds
  a benign attachment type will fail closed (exit 2); `run.json` records the CLI version.
- **Unix/POSIX only.** Process-group teardown (`Setpgid`, `-pid`), `syscall.Flock`, and
  `~/.claude` paths target Linux and macOS, not Windows.
- **The cost limit** can be passed by part of one request (section 10).
- **One run at a time.** All runs share one snapshot folder, and the `flock` refuses a second run.
- **The transcripts stay.** The CLI keeps its own transcripts under `~/.claude/projects`. The tool
  copies them (redacted), and does not delete them.

## 14. Left out

- **The spike's canary phrases.** Check 8 takes their place. It looks at what the transcript
  records as loaded, not for known phrases.
- **The spike's notice and GitHub handle checks.** The tool writes the notice itself. The handle
  is public in this repository's module path.
- **A judge that clusters, and a second judge.** They were most of the spike's cost.
  `same_as` groups repeats.
- **One run for each card.** Separate Sonnet runs per card repeat full-repo reading (~$0.40 each)
  and multiply un-deduplicated findings for the verifier (just as the spike's persona arm failed
  its cost goal on judge cost).
- **A check of uncommitted text.** The run reads a commit (section 3).
- **Runs in CI, and runs over several pages.** The maintainer chose on-demand runs of one page.
- **A step for marks.** The maintainer acts on `findings.md` directly.
