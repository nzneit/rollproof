# A repeatable check of one docs page: design

Date: 2026-12-13.

Status: the maintainer agreed this design section by section on 2026-12-13, in conversation with
an AI session on an Opus model (Opus 5.5, at extra-high effort). No review has read the written
form yet. It waits for the maintainer's review before any plan is written.

Every persona in this design is fictional, and all of the feedback that the check gives is
synthetic. No real person or real company is described.

## 1. Purpose

The maintainer wants a cheap check that finds real gaps in one rollproof docs page. The maintainer
runs it on demand, before or after an edit to a page, and acts on what it finds.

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

**Success.** On the spike's test page, a run with the default cards finds at least as many known
gaps as a run without cards (section 12). Each run costs a few dollars at most. A run never
presents an unchecked finding as checked.

## 2. Decisions

| # | Question | Decision |
| --- | --- | --- |
| 1 | When it runs | On demand. The maintainer runs one command under their own Claude login. |
| 2 | What one run covers | One page that the maintainer names. The reviewer may read the code and other docs to check a claim. |
| 3 | The model | Sonnet 5.5, at effort high, for the reviewer and for the verifier. |
| 4 | The cards | A plain pass first, then one card a turn, in the same session (section 4). |
| 5 | The checking of findings | A code check of each quote, then a separate Sonnet verifier. |
| 6 | Where it lives | A Go command in this repository. The results go outside it. |
| 7 | Which cards | A roster of 6 in the repository. A fixed default of 3. |
| 8 | A failure | Fails closed. The turns that pass are kept, and each failure is named. |
| 9 | Proof | Go tests in the floor, and one acceptance run on the spike's test page. |

## 3. The command

```
go run ./tools/docscheck [flags] <page>
```

`<page>` is a path from the repository's root, such as `docs/message-systems.md`. The command
runs from the root of a clone, and behaves the same in bash and fish.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--commit` | `HEAD` | The commit whose page and code the run reads |
| `--cards` | `platform,actions,security` | The cards for turns 2 onward: a list of slugs, or `none` |
| `--goal` | none | What the reader wants from the page. Without it, the reader takes the purpose that the page states. |
| `--out` | `../rollproof-work/docs-check`, from the root | The folder that receives each run's folder |
| `--max-usd` | `3` | The run's hard limit on cost |

**Exit codes**, after the tool's own scheme:
- **0:** every session passed its checks (section 9);
- **2:** something is not verified, and the first line of the output names it;
- **1:** a usage error, such as a page that does not exist at the commit, an unknown card or a
  bad flag.

**The interface, designed twice.** A bun script, `bun tools/docs-check/run.ts <page>`, would
adapt about 2,200 lines of the spike's TypeScript. It lost because this repository's CI runs only
the Go floor, so nothing would keep a bun tool working as the repository changes. The Go command
ports the logic, test first, and the floor tests and lints it on every pull request. It uses the
standard library alone, and it lives in the root module as `package main` under `tools/docscheck`.

## 4. One run, step by step

1. **The snapshot.** The tool unpacks the page and the code at the commit into a neutral folder
   (section 5).
2. **The reviewer, turn 1: the plain pass.** One Sonnet session reads the page as a reader who is
   new to rollproof. It follows the page on paper, toward the goal, and reports every gap
   (section 6).
3. **The reviewer, turns 2 to n: the cards.** The same session resumes once for each card:
   "Read the page again as this reader. Report only what your earlier findings do not cover."
   Resuming reuses the reading that the session has cached, so a card turn costs less than a new
   run.
4. **The quote check.** Code checks that each finding's quote is at its cited line (section 6). A
   finding whose quote is not there is set aside. It never reaches the verifier.
5. **The verifier.** A fresh Sonnet session checks each finding against the snapshot (section 7).
   It does not see which pass or card raised a finding.
6. **The output.** The tool writes the run's folder and prints a short summary (section 11).

The sessions run one after another. Each turn has a time limit of 20 minutes.

## 5. The snapshot and the command line

**The snapshot** is a `git archive` of the commit, unpacked into
`<user cache folder>/rpdc/repo`. The tool empties that folder before each run. The path is the
same for every run, so all runs share one project folder under `~/.claude/projects`.
- The snapshot has no `.git`, so it holds no later history.
- It leaves out `docs/plans`, `docs/specs` and `docs/proofs`, which hold the project's records and
  earlier reviews.
- It also leaves out `AGENTS.md` and `CLAUDE.md`, which an agent could load as its own
  instructions.
- The tool makes it read-only after unpacking.
- The path names no page, persona or commit, because the agent can see its working folder.

**The command line of each turn.** These are the spike's flags, which its probe and its 20 real
sessions proved under the maintainer's login. The prompt goes in by stdin.

```
claude -p --safe-mode --restricted --tools Read,Grep,Glob --strict-mcp-config
  --disable-slash-commands --permission-mode dontAsk --permission-prompts none
  --system-prompt <ours> --model claude-sonnet-5-5 --effort high --session-id <uuid>
  --output-format stream-json --verbose --json-schema <schema> --max-budget-usd <cap>
```

Every turn after the first in a session uses `--resume <session>` in the place of
`--session-id`. After each turn, the tool copies the session's transcript from
`~/.claude/projects/<slug>/` into the run's folder.

## 6. The reviewer

**The system prompt** says the following:
- The reader is new to rollproof and works on paper only. They cannot run anything, and must not
  claim to have run anything.
- They follow the page toward the goal, and report what stops them, misleads them, or makes them
  guess.
- Every finding quotes the page, or a file that the page leads to, at a cited line.

The plan ports the spike's reviewer prompt and fixes its text.

**A finding** has these fields:
- `kind`: `docs`, `tool` or `both`;
- `file` and `line`;
- `quote`;
- `problem`: `missing`, `unclear`, `wrong`, `contradicts` or `blocks my situation`;
- `claim`;
- `evidence`: a list of `{file, line}`;
- `severity`: `blocker`, `risky guess`, `friction` or `polish`;
- `ask`.

The tool, not the model, gives each finding its id and its lens: `plain`, or the card's slug.

**The quote rule** is the spike's strict one, which the maintainer chose for the spike on
2026-12-10:
- The quote passes when it occurs in the cited file, within 3 lines before or after the cited
  line. It may cross lines.
- Whitespace is normalised, and the Read tool's line-number prefix is removed.
- A quote fails when it holds no letter or digit.
- A quote also fails when it holds fewer than 4 words and fewer than 20 characters.

The plan ports the rule with its tests.

## 7. The verifier

The verifier is a fresh Sonnet session in the same snapshot, under the same command line. It
gets each finding's `id`, `file`, `line`, `quote`, `problem`, `claim` and `evidence`. It does not
get the lens, the `ask` or the `severity`.

**A verdict** has these fields:
- `id`;
- `truth`: `true`, `false` or `unverifiable`;
- `truth_evidence`: a list of `{file, line}`, holding at least one place for `true` or `false`;
- `useful`: a boolean;
- `not_useful_reason`: `none`, `generic advice`, `out of scope`, `limit already stated`,
  `style only`, `false` or `unverifiable`;
- `same_as`: the id of an earlier finding that makes the same point, or null.

**The rules, which code checks:**
- `useful` is true exactly when `not_useful_reason` is `none`;
- a false finding is not useful, with the reason `false`;
- an unverifiable finding is not useful, with the reason `unverifiable`.

The spike's judges had no reason for a wrong finding. So one of them marked such a finding "not
useful" with no reason, and two of its batches were voided (spike follow-up 1). The reasons
`false` and `unverifiable` close that gap.

**Batches.** The verifier takes at most 40 findings in a turn. Beyond that, it resumes its own
session for each further batch.

## 8. The cards

**The roster** is 6 cards in `tools/docscheck/cards/`, one Markdown file each. They are adapted
from cards that the spike drafted and that the maintainer approved at its stop 1.

| Slug | Who | Facts that the spike's finds traced to |
| --- | --- | --- |
| `solo` | A solo developer | |
| `actions` | A team developer whose CI is GitHub Actions | CI, an OCI chart, example 2's copy |
| `kafka` | A team developer on Kafka | another broker, CI |
| `platform` | A platform engineer on GitLab CI, with an OCI chart, a leader, and the id in a header | 4 of the spike's persona-only finds |
| `sre` | An SRE | what a pass hides |
| `security` | A security reviewer | the engine on a laptop (nerdctl), the id in a header |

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
what it says it is for, in your situation", so that a card works on any page.

**The rules.**
- Each card begins with the notice line.
- A test lists the name-like words of each card against an allowed list, so that no real person
  or company can slip in.
- The maintainer approves the 6 cards before they are committed.

**The default** is `platform,actions,security`.
- In the spike, `platform`'s facts traced 4 of the persona-only finds, and `actions`'s traced 3.
- `security` and `kafka` traced 2 each. `security` takes the third place because its concerns,
  logins and what the evidence keeps, look at a page from a side that the other two do not.
- The default stays fixed, so that runs on one page stay comparable.

## 9. The checks, and failing closed

**The checks.** A session's turn is verified only when all seven hold. They are the spike's run
checks, which held through its 20 real sessions. Its cap test failed them on purpose.
1. The turn exits with 0. Its result event holds `structured_output`, which is valid under the
   turn's schema. The tool checks this by decoding the reply strictly into its Go types, which
   refuse unknown fields, and then checking each field's allowed values. It uses no schema
   library.
2. On every model entry of the transcript, the model and effort match the launch
   (`claude-sonnet-5-5`, `high`). The CLI's own `<synthetic>` entries are skipped.
3. Every tool call is Read, Grep, Glob or StructuredOutput.
4. No tool call outside the snapshot succeeds. A call that `--restricted` refuses is recorded and
   reported, and does not fail the turn.
5. The stream's init event says `apiKeySource: none`, so the turn ran on the maintainer's login
   and not on an API key.
6. The turn ended normally, not on its budget cap, its time limit or an error.
7. The reply holds no email address of the account.

**The email.** The CLI puts the account's email into the context, and no flag removes it. The
tool reads the email at run time from Claude's own configuration, and holds it in memory only. It
replaces the email in every file that it writes. It never writes the email itself, and it stores
no hash of it either. If the tool cannot read the email, check 7 cannot run, and the run is not
verified.

**Failing closed.**
- **Turn 1 fails:** nothing goes to the verifier, and the run is not verified.
- **A card turn fails:** the findings of the turns that passed go on. The output names the card
  as not verified.
- **A verifier batch fails:** its findings are shown as "not verified", and never as true.
- **The cost limit stops the run:** the turns that did not run are named.

In each of these cases the exit code is 2.

## 10. Money

- **The caps on each turn:** $1.50 for turn 1, $0.75 for each card turn and $1.00 for each
  verifier batch.
- **The run's limit.** The spike's pre-flight showed that `--max-budget-usd` counts each turn
  alone, not the session. So the tool keeps its own running total of the session totals that the
  CLI reports. After `--resume`, `total_cost_usd` holds the whole session's cost, so a turn's cost
  is the difference between two totals.
- **Before each turn,** the tool checks that the spent total plus that turn's cap stays within
  `--max-usd`. If it would pass it, the tool stops.

The expected cost of a run with 3 cards is $0.90 to $1.40:
- about $0.40 for the plain pass;
- $0.10 to $0.20 for each card turn;
- $0.30 to $0.50 for the verifier.

The dollars are the CLI's estimates at API prices. Under the maintainer's login, they draw on the
limits of the maintainer's plan.

## 11. The output

Each run writes `<out>/<page slug>/<date>-<short commit>-<n>/`, holding:
- **`findings.md`,** the one file to read. It opens with the notice and the status line: verified,
  or not verified with what failed. Then it gives the counts, the cost, and the model and effort
  read back for each session. Then come four groups:
  1. **Act on these:** the true, useful findings. They are ranked by severity, then by how many
     passes raised them, and each repeat joins its first finding. Each shows:
     - the cited line, the quote and the claim;
     - the reader's ask;
     - the verifier's evidence;
     - the passes that raised it.
  2. **True, but not useful,** with the reason.
  3. **False, or unverifiable,** with the verifier's evidence. These show what the verifier took
     out.
  4. **Quote not found:** the findings set aside before verification.
- **`run.json`:** the same data, for a program to read. It adds the CLI's version, the flags and
  the commit.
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
- the snapshot, with what it leaves out;
- the quote rule, with the spike's cases;
- reading streams and transcripts. The fixtures are real spike sessions, with the email replaced.
- each of the seven checks, with a case that must fail and a case that must pass;
- the cost limit;
- the verdict rules;
- the ranking, and the exit codes;
- one whole run against a fake `claude` that a test puts first on the `PATH`.

No test calls the real `claude`.

**One acceptance run,** with the maintainer's word. It costs about $3 to $5 under the
maintainer's login.
- The tool runs twice, both times with `--commit c6b95b9 docs/message-systems.md`: once with
  `--cards none`, and once with the default.
- The AI session scores both against the spike's key of 10 gaps, and lists each match for the
  maintainer to check. It also checks 10 of the verifier's truth marks against the source.
- **The yardsticks:** the spike's plain Haiku arm found 8 of 10 at 5% false, and its Sonnet run
  found 6 of 10.
- **The result settles the default.** If the default cards find fewer of the known gaps than
  `--cards none`, the default becomes `none`.

## 13. Limits

- **One page, on paper.** A gap that shows only when a command runs can be missed. The spike's
  page states one such gap only after its block.
- **One verifier.** It is one Sonnet session. A wrong truth mark reaches the maintainer, and only
  the maintainer's reading catches it.
- **The cards point attention.** A card's facts make some gaps more likely to be found. That is
  their purpose, and the reason for the plain pass first.
- **The context.** The account's email is in every session's context. The tool keeps it out of
  every file that it writes.
- **The CLI can change.** A new version may change a flag's effect. Checks 2 to 5 catch the
  changes that matter here, and `run.json` records the version.
- **The transcripts stay.** The CLI keeps its own transcripts under `~/.claude/projects`. The tool
  copies them, and does not delete them.

## 14. Left out

- **The spike's canary phrases.** They proved the isolation once. The snapshot and check 4 keep
  it.
- **The spike's GitHub handle check.** The handle is public in this repository's module path.
- **A judge that clusters, and a second judge.** They were most of the spike's cost.
  `same_as` groups repeats.
- **One run for each card.** A fan-out multiplies the cost: the persona arm's cost failed the
  spike's G4.
- **Runs in CI, and runs over several pages.** The maintainer chose on-demand runs of one page.
- **A step for marks.** The maintainer acts on `findings.md` directly.
