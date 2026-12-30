# Repeatable Docs-Page Check (`tools/docscheck`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `tools/docscheck`, a Go standard-library CLI that checks one committed rollproof docs page with a Sonnet plain pass, resumed card turns, a code quote check, a blinded Sonnet verifier, fail-closed checks 0–8, and redacted output outside the repository, then prove it via Go floor tests and five acceptance runs.

**Architecture:** One `package main` under `tools/docscheck/` split into focused files by responsibility (`cli`, `snapshot`, `quote`, `cards`, `schemas`, `prompts`, `redact`, `record`, `checks`, `launch`, `report`, `runner`, `main`) with six embedded persona cards under `tools/docscheck/cards/*.md`. Every function stays well under 30 branches so `go tool floor check`'s `crap` gate passes without exemptions; integration tests run the test binary itself as a fake `claude` via `TestMain`.

**Tech Stack:** Go 1.27 standard library only (`encoding/json/v2`, `encoding/json/jsontext`, `archive/tar`, `embed`, `flag`, `syscall.Flock`, `os/exec`, `bufio.Reader`, `math/rand/v2`, `crypto/rand`), `git` CLI, `claude` CLI (runtime + acceptance only; never invoked in Go tests).

**Spec:** [2026-12-13-docs-check-design.md](../specs/2026-12-13-docs-check-design.md) (commit `6364502`). Citations of the form `(spec §N)` refer to sections of that document.

## Global Constraints

Every task's requirements implicitly include these verbatim constraints from the spec and `AGENTS.md`:

- **Go standard library only** under `tools/docscheck` (`package main` in the root module `github.com/nzneit/rollproof`); no new `go.mod` dependencies, no schema library (spec §3, §9).
- **Quality floor before every commit** (`AGENTS.md`): run `go tool floor fix` first, then `go tool floor check` and confirm `Result: PASS`. Never edit `floor.json`, never delete a test, never weaken the floor. Keep every function well under 30 branches (`crap` rule) and keep `main()` tiny.
  - *Branch note:* `docs-check` currently branches from `ae8ebd8` (`go1.27.4` / `x/net v0.63.0`, whose 5 grace-period vulnerability warnings turn into failures on `2026-12-22`). Merge or rebase `main` (which already carries PR #42's `go1.27.5` / `x/net v0.64.0`) before `2026-12-22` with the maintainer's approval.
- **Unix/POSIX target:** Linux and macOS (`syscall.Flock`, `SysProcAttr{Setpgid: true}`, `-pid` signals, `~/.claude` paths; spec §13). Commands must work identically in `bash` and `fish`.
- **Fixed model, effort, and CLI flags** (spec §5, §9): `claude-sonnet-5-5`, effort `high`, tools `Read,Grep,Glob` (plus `StructuredOutput`), `apiKeySource: "none"`, 20-minute per-turn timeout.
- **Exact notice strings** (spec §8, §11):
  - Card line 1: `> Fictional persona. Synthetic feedback. No real person or company.`
  - `findings.md` line 1: `Every persona in this check is fictional, and all of its feedback is synthetic. No real person or real company is described.`
- **Exact cost caps and defaults** (spec §3, §10): turn 1 `$1.50`, later reviewer turn `$0.75`, verifier batch `$1.00`; `--max-usd` default `3`, minimum `1.50`; reserve `$1.00` before every card/`again` turn (`spent + 0.75 + 1.00 <= --max-usd`); default `--cards` is `platform,actions,security`; default `--goal` is `"Use this page for what it says it is for."`.
- **Privacy and redaction** (spec §9, §11): never write or hash the account email to disk; redact every account email found in `~/.claude.json` (`oauthAccount.emailAddress`) or `session_context` (`attachment.context.userEmail`) case-insensitively and in JSON-escaped form to `<account-email>` across every file written under the run folder, even when Check 7 fails. Never put any real email in tests or fixtures.
- **Fail closed** (spec §3, §9): exit `0` (`verified`), exit `2` (`not verified: <failure>`, 3-line `stdout`), exit `1` (usage/pre-run environment error on `stderr`, no run folder written).
- **Commits and approvals:** British spelling in docs (`normalised`, `behaviour`, `judgement`, `folder`). No AI attribution (`Co-Authored-By`, "Generated with", session links). Commit via `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit ...`. Nothing leaves the machine (no push, PR, or paid/login Claude acceptance runs) without the maintainer's word. Maintainer approves the 6 cards in Task 4 before committing them (spec §8) and approves spending before Task 11's acceptance runs (spec §12).

## Review Focus

Five input classes implied by the spec that most commonly cause real defects — each pinned by an explicit test in its owning task below:

1. **Account email containing regex metacharacters (e.g. `dev+claude@example.invalid`) or JSON-escaped characters (`\u0040`, `\u002b`, `\\u0040`) in streams/transcripts:** must be redacted literally (case-insensitively and across single- and double-escaped JSON variants for every rune) to `<account-email>` with zero leaks (pinned in Task 6).
2. **Multi-hop `same_as` chains across verifier batches (`batch2:f45 -> batch1:f12 -> batch1:f3`) and out-of-`batchOrder` replies:** batch 2 referencing a valid batch-1 verifier ID must pass validation as "earlier in verifier order", out-of-order batch arrays must validate cleanly in two passes, and clustering must collapse the full transitive chain into one cluster while rejecting cycles/forward refs (pinned in Tasks 5 and 9).
3. **Oversized same-line finding group (`>40` findings citing the same `{file, line}`):** batching keeps same-line groups intact when `<= 40`, and splits a `>40` group cleanly across batches of at most 40 without looping or emitting an oversized batch (pinned in Task 9).
4. **CRLF line endings, missing trailing newline, and multibyte UTF-8 runes in quotes:** `too-short` counts Unicode runes (`utf8.RuneCountInString < 20`), not UTF-8 bytes; CRLF `\r` must not break `lineCount(file)` or exact 7-line substring matching (pinned in Task 3).
5. **Non-monotonic existing run numbers (`2026-12-15-abcdef0-2` and `-10` already in `<out>/<page slug>/`):** next run folder `<n>` parses integers numerically (`11`, never lexicographic `"2" + 1 = 3` or overwriting `-10`) (pinned in Task 9).

---

## File Structure

| File | Responsibility |
| --- | --- |
| `tools/docscheck/main.go` | Tiny `main()` and `SIGINT`/`SIGTERM` context setup |
| `tools/docscheck/cli.go` | Flag parsing, `<page>`/`--cards`/`--max-usd` validation, git & `claude --version` pre-flight |
| `tools/docscheck/snapshot.go` | `flock`, path exclusions, `git archive` + `archive/tar` safe unpack, file count, read-only chmod, §15 extraction |
| `tools/docscheck/quote.go` | Text/binary file loading, 7-step `spec` quote rule, repo-relative normalisation, `truth_evidence` path check, ±10 excerpts |
| `tools/docscheck/cards.go` + `cards/*.md` | `//go:embed cards/*.md`, roster lookup, notice/heading/8-field parser, capitalised-name check |
| `tools/docscheck/schemas.go` | `encoding/json/v2` strict reply/verdict decoders (`RejectUnknownMembers`, `nullableString`), `--json-schema` strings, §6/§7 semantic validators |
| `tools/docscheck/prompts.go` | Reviewer system prompt, Turn 1 / Turn `2..n` (`card` & `again`) stdin builders, verifier system prompt & batch stdin builder |
| `tools/docscheck/redact.go` | `~/.claude.json` & `session_context` email readers, two-source comparison, case-insensitive + JSON-escaped redactor |
| `tools/docscheck/record.go` | Unlimited-line (`bufio.Reader`) JSONL parser, transcript locator, `entries[prevCount:]` slicing, raw-`jsontext.Value` stream & transcript extractors |
| `tools/docscheck/checks.go` | Checks 0–8 (incl. Check 4 ancestor containment & Check 6 valid cost) and fixed-point nanodollar budget tracker with `$1.00` verifier reservation |
| `tools/docscheck/launch.go` | Fixed `claude` argv builder, `Setpgid` process-group launch/teardown, 20m timeout, line-redacted artifact writer |
| `tools/docscheck/report.go` | Verifier blinding/batching/remapping, `same_as` clustering & best-member ranking, 5-group `findings.md`, `run.json`, 3-line `stdout` |
| `tools/docscheck/runner.go` | End-to-end orchestrator (§4), fail-closed transitions, exit codes `0`/`1`/`2` |

Each `*.go` file (except `main.go`) has a matching `*_test.go` file in `tools/docscheck/`.

---

### Task 1: CLI Parsing, Validation, and Git/Binary Pre-flight

**Files:**
- Create: `tools/docscheck/cli.go`
- Create: `tools/docscheck/cli_test.go`

**Interfaces:**
- Consumes: none (first task)
- Produces:
  - `const DefaultGoal = "Use this page for what it says it is for."`
  - `const DefaultMaxUSD = 3.0`
  - `const MinMaxUSD = 1.50`
  - `var DefaultCards = []string{"platform", "actions", "security"}`
  - `var KnownCards = []string{"solo", "actions", "kafka", "platform", "sre", "security"}`
  - `type Options struct { Page, Commit, ResolvedCommit, Goal, OutDir, RepoRoot, CLIVersion string; Cards []string; MaxUSD float64; DirtyTracked bool; DirtyWarning string }` (`RepoRoot` is the canonical `git rev-parse --show-toplevel` path)
  - `type UsageError struct { Msg string }` (implements `error`, signals exit 1 with no run folder)
  - `func ParseArgs(args []string, knownCards []string) (Options, error)`
  - `func ResolvePreflight(ctx context.Context, opts Options, repoDir string) (Options, error)`
  - `func IsExcludedPath(rel string) bool`

- [ ] **Step 1: Write failing tests in `tools/docscheck/cli_test.go`**

Pin these test functions and assertions (all temp git repos pass `-c user.name=test -c user.email=test@example.invalid` on commits for clean CI, and canonicalise expected temp paths via `filepath.EvalSymlinks` for macOS `/var` -> `/private/var`):
- `TestParseArgs`:
  - `0` positional args, `2` positional args, unknown flag `--nope`, `-h`/`--help` (`flag.ErrHelp` converted to `*UsageError`), flag after `<page>` (`docs/a.md --cards none`) -> `*UsageError`.
  - `<page>` normalisation: `./docs/first-run.md` -> `docs/first-run.md`; `""`, `.`, `..`, `/abs/path.md`, `../outside.md`, `docs/a/../../outside.md`, `docs/plans/x.md`, `docs/specs/x.md`, `docs/proofs/x.md`, `tools/docscheck/cli.go`, `AGENTS.md`, `sub/CLAUDE.md` -> `*UsageError`.
  - `--cards` grammar: default `platform,actions,security`; `none` -> empty slice `[]string{}`; `again,again,again` -> 3 `again` entries; `platform,again,actions` passes; `""`, `",platform"`, `"platform,"`, `"platform,,actions"`, `"none,platform"`, `"none,none"`, `"platform,platform"`, `"unknown"` -> `*UsageError`.
  - `--max-usd`: default `3.0`; `1.50` passes; `1.49`, `NaN`, `+Inf`, `-Inf`, `-1`, `abc` -> `*UsageError`.
  - `--commit`: default `"HEAD"`; `""` and `-`-prefixed (`"--all"`, `"-foo"`) -> `*UsageError`.
  - `--out`: omitted -> `""`; explicit `--out ""` -> `*UsageError`; explicit non-empty string kept.
  - `--goal`: omitted -> `DefaultGoal`; explicit non-empty string kept verbatim; explicit empty/whitespace `--goal ""` -> `*UsageError`.
- `TestIsExcludedPath`: true for `docs/plans`, `docs/plans/a.md`, `docs/specs/x`, `docs/proofs/x`, `tools/docscheck`, `tools/docscheck/a.go`, `AGENTS.md`, `CLAUDE.md`, `nested/dir/AGENTS.md`, `a/b/CLAUDE.md`, `AGENTS.md/x.md`; false for `docs/first-run.md`, `docs/message-systems.md`, `docs/a..b.md`, `docs/plans-other/x.md`, `MY_AGENTS.md`.
- `TestResolvePreflight`: builds a temp git repo + linked worktree + bare repo + bare worktree, plus a temp `PATH` with a stub `claude` printing `2.1.341 (Claude Code)`:
  - Valid `<page>` at `HEAD` -> resolves full 40-char SHA, sets `RepoRoot` to canonical toplevel, `CLIVersion == "2.1.341 (Claude Code)"`, default `--out` resolves to `<parent-of-main-clone>/rollproof-work/docs-check` identically from main clone and linked worktree, and `<parent-of-bare-repo>/rollproof-work/docs-check` from bare repo's worktree; explicit writable `--out` overrides default (resolving relative explicit `--out` against `repoDir`).
  - Missing `<page>`, directory `<page>` (`docs`), or symlink `<page>` (`120000`) at `--commit` -> `*UsageError`.
  - Invalid `--commit` (`not-a-ref`) -> `*UsageError`.
  - Uncommitted `<page>` at `HEAD` — untracked (including inside a new untracked subdirectory `docs/newdir/p.md`), newly staged, modified, deleted, or staged-renamed (checked for both old and new paths) -> `*UsageError` containing `"commit the page first"`.
  - Other tracked file modified at `HEAD` -> succeeds with `DirtyTracked == true` and non-empty `DirtyWarning`; untracked *other* file at `HEAD` -> `DirtyTracked == false`; dirty working tree (including modified `<page>`) with `--commit <non-HEAD>` -> succeeds with `DirtyTracked == false`, `DirtyWarning == ""`.
  - `claude` missing from `PATH`, exiting non-zero, or printing empty/whitespace stdout -> `*UsageError`.
  - Unwritable `--out` parent, existing read-only (`0o555`) `--out` directory (skip `0o555` check only when `os.Geteuid() == 0`), and `--out <regular-file>/child` (`ENOTDIR`) -> `*UsageError`, leaving no new directory or temp file behind on disk.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./tools/docscheck -run 'Test(ParseArgs|IsExcludedPath|ResolvePreflight)'`
Expected: FAIL (package/symbols do not exist).

- [ ] **Step 3: Implement `tools/docscheck/cli.go`**

Split into small `<15`-branch helpers (`parseCards`, `normalisePage`, `resolveCommitSHA`, `inspectGitStatus`, `verifyRegularFileAtCommit`, `resolveOutDir`, `probeWritable`, `readClaudeVersion`):
- Use `flag.NewFlagSet("docscheck", flag.ContinueOnError)` with `fs.SetOutput(io.Discard)` so Go's `flag` package never exits 2; convert any `fs.Parse` error (including `flag.ErrHelp`) to `*UsageError`. Use `fs.Visit` to reject explicit `--out ""` and explicit empty/whitespace `--goal`. Reject empty or `-`-prefixed `--commit`.
- Clean `<page>` with `path.Clean`, reject `""`, `.`, `..`, leading `/`, leading `../`, or `IsExcludedPath`.
- `IsExcludedPath(rel)`: clean slash path, check exact or slash-prefixed match (`rel == p || strings.HasPrefix(rel, p+"/")`) for `docs/plans`, `docs/specs`, `docs/proofs`, `tools/docscheck`, and check **every** `/`-separated path segment for `"AGENTS.md"` or `"CLAUDE.md"`.
- In `ResolvePreflight` (ordered so no disk mutation happens before exit-1 checks succeed):
  1. Resolve `opts.RepoRoot` via `git -C repoDir rev-parse --show-toplevel` (canonicalised with `filepath.EvalSymlinks`).
  2. Resolve `opts.ResolvedCommit` via `git -C repoRoot rev-parse --verify --end-of-options <commit>^{commit}` and `headSHA` via `HEAD^{commit}`.
  3. **When `ResolvedCommit == headSHA`**, run `git -C repoRoot status --porcelain=v1 -z -uall` **before** `git ls-tree` (so untracked and newly staged `<page>` report `"commit the page first"` rather than missing-at-commit). Parse two-path `R`/`C` entries (`XY NEW\0OLD\0`); if `<page>` matches any entry path (new or old), return `&UsageError{Msg: "commit the page first"}`; if any other tracked file has changes (status != `"??"`), set `DirtyTracked = true` and `DirtyWarning`.
  4. Verify `<page>` is a regular file at `ResolvedCommit` via `git --literal-pathspecs -C repoRoot ls-tree --full-tree -z <sha> -- <page>`: require exactly 1 NUL-terminated entry whose path equals `<page>` verbatim, type `blob`, mode `100644` or `100755` (rejecting trees `040000`, symlinks `120000`, submodules `160000`).
  5. Run `claude --version` with a bounded sub-context timeout (e.g. `10s`); require exit `0` and non-empty trimmed stdout into `opts.CLIVersion` (else `*UsageError`).
  6. Compute `opts.OutDir`: if omitted, derive from `git -C repoRoot rev-parse --path-format=absolute --git-common-dir` (parent of `.git`, or bare repo folder itself when basename != `.git`, placing `rollproof-work/docs-check` in its parent); if explicit, resolve relative paths against `repoDir` and clean. Verify writability via `probeWritable` without creating `OutDir` or leaving files behind on exit 1 (if `OutDir` exists, verify it is a dir and create+remove a temp probe file inside it; otherwise walk up to its nearest existing ancestor, verify it is a dir, and probe write permission there).

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/cli.go tools/docscheck/cli_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck CLI parsing, validation, and git pre-flight"
```

---

### Task 2: Snapshot Locking, Safe Unpacking, and Section 15 Extraction

**Files:**
- Create: `tools/docscheck/snapshot.go`
- Create: `tools/docscheck/snapshot_test.go`

**Interfaces:**
- Consumes: `IsExcludedPath(rel string) bool`, `UsageError` (Task 1)
- Produces:
  - `type Lock struct { ... }` with `func (l *Lock) Release() error` (nil-safe and idempotent; closes fd without unlinking)
  - `func AcquireLock(cacheDir string) (*Lock, error)` (returns `*UsageError` when `cacheDir == ""`, cache dir is unwritable, or another run holds the lock)
  - `func UnpackSnapshot(ctx context.Context, repoRoot, commitSHA, cacheDir string) (snapRoot string, err error)` (returns canonicalised `<cacheDir>/rpdc/repo` path via `filepath.EvalSymlinks`; any unpack/file-count error is a non-`UsageError` -> exit 2)
  - `func ExtractSection15(ctx context.Context, repoRoot, commitSHA string) (string, error)` (extracts from `## 15. Not in the first release` inclusive up to next `## ` heading or EOF from `docs/specs/2026-11-13-rollproof-design.md` at `commitSHA`; missing file or heading returns error -> exit 2)
  - `func extractTarSafe(r io.Reader, dest string) (int, error)` (internal helper tested directly for tar safety)

- [ ] **Step 1: Write failing tests in `tools/docscheck/snapshot_test.go`**

Pin these tests:
- `TestAcquireLock`:
  - Acquires `flock` at `<cacheDir>/rpdc/lock`; second `AcquireLock` on same `cacheDir` returns `*UsageError`; after `Release()` (and repeated `Release()`), lock file still exists on disk and subsequent `AcquireLock` succeeds.
  - Empty `cacheDir` or unwritable `cacheDir` (e.g. `<cacheDir>/rpdc` is a regular file) returns `*UsageError`.
  - Subprocess holding lock blocks `AcquireLock`; after `SIGKILL` of subprocess, `AcquireLock` succeeds immediately without stale lock cleanup.
- `TestUnpackSnapshot`: in a temp git repo containing `README.md`, `docs/a..b.md`, `docs/plans/p.md`, `docs/specs/2026-11-13-rollproof-design.md`, `docs/proofs/x.md`, `tools/docscheck/x.go`, `AGENTS.md`, `nested/CLAUDE.md`, plus a filename with spaces (registering `t.Cleanup` to restore write bits on the read-only snapshot so `t.TempDir()` cleanup succeeds on Linux/macOS):
  - Unpacks through a symlinked `cacheDir` parent into `<cacheDir>/rpdc/repo`, returning `filepath.EvalSymlinks`-canonicalised `snapRoot`.
  - `.git`, `AGENTS.md`, `nested/CLAUDE.md`, and the excluded directories themselves (`docs/plans`, `docs/specs`, `docs/proofs`, `tools/docscheck`) do not exist at all in `snapRoot`; `docs/a..b.md` is present; regular-file count matches `git ls-tree --full-tree -r -z --name-only <sha>` minus excluded paths; files and dirs are read-only (mode `& 0o222 == 0`).
  - Calling `UnpackSnapshot` a second time makes the previous read-only tree writable, empties it, and unpacks cleanly.
  - A commit containing a symlink (`120000`) or invalid SHA fails with a non-`UsageError` error and cleans up partial `dest`.
- `TestExtractTarSafe`: builds synthetic tar streams in memory:
  - Skips `tar.TypeXGlobalHeader` and `tar.TypeXHeader` cleanly; accepts `a..b.md` and an out-of-order `TypeReg` without preceding `TypeDir`.
  - Rejects `"/"`, `"."`, `"/etc/passwd"`, `"../escape"`, `"a/../b"`, `"docs/plans/../secret"`, trailing `/` on `TypeReg`, duplicate entry, truncated tar stream, `tar.TypeSymlink` (including inside `docs/plans/`), `tar.TypeLink`, `tar.TypeFifo`, `tar.TypeChar`, `tar.TypeBlock`.
- `TestExtractSection15`:
  - Extracts from `## 15. Not in the first release` (heading included) up to `## 16. Sources` (excluded), preserving `### ` subheadings and `\r\n`-normalised lines; also handles `## 15. Not in the first release` running to EOF with no following `## `.
  - Fails when `docs/specs/2026-11-13-rollproof-design.md` is missing at commit or lacks `## 15. Not in the first release`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./tools/docscheck -run 'Test(AcquireLock|UnpackSnapshot|ExtractTarSafe|ExtractSection15)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/snapshot.go`**

Split into `<12`-branch helpers (`prepareSnapshotDir`, `runGitArchive`, `countCommittedFiles`, `chmodReadOnly`, `writeTarFile`):
- `AcquireLock`: reject empty `cacheDir` with `*UsageError`; wrap `os.MkdirAll`, `os.OpenFile` (`O_CREATE|O_RDWR`, `0o600`), and `syscall.Flock(fd, LOCK_EX|LOCK_NB)` errors in `*UsageError` (calling `f.Close()` on any `Flock` error). `Release()` closes `f` once without unlinking.
- `prepareSnapshotDir`: check `os.Lstat(dest)` first (rejecting a symlinked `repo`); if `dest` exists, walk pre-order chmodding dirs `|0o700` (before reading children) and files `|0o200`, then `os.RemoveAll(dest)` and `os.MkdirAll(dest, 0o755)`. On any subsequent unpack failure, clean `dest` before returning.
- `runGitArchive` / `extractTarSafe`: stream `git -C repoRoot archive --format=tar <commitSHA>` into `extractTarSafe`. In `extractTarSafe`:
  1. Skip `tar.TypeXGlobalHeader` and `tar.TypeXHeader`.
  2. Validate entry type **before** `IsExcludedPath`: allow only `tar.TypeDir` and `tar.TypeReg` (rejecting links, FIFOs, devices even under excluded paths).
  3. On raw `hdr.Name`, strip a single trailing `/` only when `hdr.Typeflag == tar.TypeDir` (reject trailing `/` on `TypeReg`); require `filepath.IsLocal(name)`, `name != "."`, and `!slices.Contains(strings.Split(name, "/"), "..")` **before** any `path.Clean`.
  4. Skip entries where `IsExcludedPath(name)` is true.
  5. Create dirs with `0o755` and regular files with `O_CREATE|O_WRONLY|O_EXCL` and mode `0o644` (or `0o755` if executable bit set, ensuring owner read+write during unpack).
  6. Always call `cmd.Wait()` after `extractTarSafe`, preserving `extractTarSafe`'s error over a downstream `SIGPIPE` while failing if `cmd.Wait()` errors after `io.EOF`.
- `countCommittedFiles`: run `git -C repoRoot ls-tree --full-tree -r -z --name-only <commitSHA>`, split on `\x00` ignoring empty trailing segment, count entries with `!IsExcludedPath(p)`, compare to extracted count.
- `chmodReadOnly`: walk `dest` bottom-up stripping write bits (`mode &^ 0o222`). Finish `UnpackSnapshot` by returning `filepath.EvalSymlinks(dest)`.
- `ExtractSection15`: run `git -C repoRoot show <commitSHA>:docs/specs/2026-11-13-rollproof-design.md`, normalise `\r\n` -> `\n`, locate exact line `## 15. Not in the first release`, capture through line before next `## ` heading (or EOF).

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/snapshot.go tools/docscheck/snapshot_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck snapshot locking, safe tar unpack, and section 15 extraction"
```

---

### Task 3: Strict Quote Rule, Path Normalisation, and Verifier Excerpts

**Files:**
- Create: `tools/docscheck/quote.go`
- Create: `tools/docscheck/quote_test.go`

**Interfaces:**
- Consumes: none (operates on any snapshot root directory)
- Produces:
  - `type QuoteVerdict string` with constants `QuoteFound = "found"`, `QuoteNoText = "no-text"`, `QuoteTooShort = "too-short"`, `QuoteNoFile = "no-file"`, `QuoteNotNear = "not-near"`
  - `type SnapshotFiles struct { ... }`
  - `func OpenSnapshotFiles(snapRoot string) (*SnapshotFiles, error)` (canonicalises `snapRoot` via `filepath.EvalSymlinks`, loads all non-binary regular files keyed by `filepath.ToSlash(rel)`)
  - `func (s *SnapshotFiles) CheckQuote(file string, line int, quote string) (verdict QuoteVerdict, normFile string)` (returns `normFile == ""` whenever `verdict != QuoteFound`)
  - `func (s *SnapshotFiles) ValidateEvidencePath(file string, line int) (normFile string, err error)` (for verifier `truth_evidence`: rejects empty, `~`, escaping, directories, binary, missing, `:N`/`:A-B` suffixes, and out-of-range `line`; returns clean repo-relative slash path)
  - `func (s *SnapshotFiles) Excerpt(normFile string, line, radius int) string` (lines `[max(1, line-radius), min(n, line+radius)]` formatted as `<N>\t<text>`)
  - `func (s *SnapshotFiles) LineCount(normFile string) (int, bool)`

- [ ] **Step 1: Write failing tests in `tools/docscheck/quote_test.go`**

Port all `spec`-mode cases from the spike's `copy.test.ts` plus every spec §6 and Review Focus #4 requirement:
- `TestCheckQuote_WindowAndExactness`:
  - Quote at line `192` passes at `line = 189` and `line = 195` (±3), fails `not-near` at `188` and `196` (with `normFile == ""`).
  - Case-sensitive and markdown-preserving: stripping backticks or uppercasing returns `not-near`.
  - Multi-line quote spanning adjacent lines inside the 7-line window passes after Unicode whitespace collapse (including NBSP `\u00a0`).
- `TestCheckQuote_PrefixesAndPaths`:
  - Strips both Read prefixes `192\t...` and `   192→...` per line (without stripping `"12 foo"` that lacks `\t`/`→`).
  - Accepts repo-relative `docs/p.md`, `./docs/p.md`, absolute `<snap>/docs/p.md`, symlinked parent dir `<symlink-to-parent>/repo/docs/p.md`, `./docs/p.md:192`, `docs/p.md:190-195` — returning `normFile == "docs/p.md"` in every passing case.
  - Single `:N` suffix mismatch (`docs/p.md:190` with `line = 192`) -> `not-near`; huge `:N` integer overflow (`docs/p.md:99999999999999999999999`) -> `not-near`.
  - Out-of-range `line` (`0`, `lineCount + 1`) -> `not-near`.
  - Rejects `no-file`: `""`, `":12"`, `"."`, `~/docs/p.md`, `../outside.md`, `/etc/hosts`, directory `docs`, missing file, binary file with NUL at byte 8191 (whereas NUL at byte 8192 — the 8193rd byte — is accepted as text). Non-UTF8 text file (no NUL in first 8192 bytes) loads without error.
  - Precedence: `"| --- |"` and `"short"` on a nonexistent file return `no-text`/`too-short` (Steps 3–4 before Step 5); valid quote on `missing.md:190` with `line = 192` returns `no-file` (not `not-near`).
  - 0-byte empty file: `LineCount` returns `(0, true)`, `CheckQuote` at `line = 1` returns `not-near`, `ValidateEvidencePath(..., 1)` errors, `Excerpt(..., 1, 10)` returns `""`.
- `TestCheckQuote_TextAndLengthAndReviewFocus4`:
  - `"| --- |"` -> `no-text`.
  - `"a fail"` -> `too-short`; 3 words / 17 runes -> `too-short`; 3 words / 28 runes -> `found`; 4 words / 7 runes (`"a b c d"`) -> `found`.
  - **Review Focus #4:** 3-word quote with multibyte UTF-8 runes whose byte length is `>= 20` but rune count is `< 20` (e.g. `"ééé ééé ééééé"` — 13 runes, 24 bytes) -> `too-short`; file with `\r\n` (CRLF) line endings and no trailing newline has exact `LineCount` and matches multi-line quotes cleanly.
- `TestValidateEvidencePath`: accepts repo-relative, `./docs/p.md`, and `<snap>/docs/p.md` (normalising all to `"docs/p.md"`); rejects `:12`, `:10-12`, `~`, escaping, binary, directory, missing, `line = 0`, `line > lineCount`.
- `TestExcerpt`: returns ±10 lines clamped at start (`line = 1`), end (`line = lineCount`), short files (`<21` lines), CRLF lines stripped of `\r`, and `""` for missing `normFile`. Also test `OpenSnapshotFiles` failing on missing/non-dir `snapRoot`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./tools/docscheck -run 'Test(CheckQuote|ValidateEvidencePath|Excerpt)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/quote.go`**

Decompose into small helpers (`readSnapshotTextFile`, `splitLines`, `resolveTextFile`, `stripReadPrefixes`, `collapseWhitespace`, `hasLetterOrDigit`, each `<12` branches). Follow spec §6 Steps 1–7 in exact order:
1. Strip leading `^[ \t]*[0-9]+(?:\t|→)` per line of `quote` (hand-written per-line scanner or compiled regexp).
2. Collapse all Unicode whitespace runs via `strings.Join(strings.Fields(s), " ")` (NOT RE2 `\s+`, which is ASCII-only).
3. `no-text` if no rune matches `unicode.IsLetter(r) || unicode.IsNumber(r)`.
4. `too-short` if `len(strings.Fields(norm)) < 4 && utf8.RuneCountInString(norm) < 20`.
5. Trim `file`, reject empty / `~` prefix; strip optional trailing `:\d+(?:-\d+)?` (capturing single `:N` and flagging overflow as mismatch); resolve via shared `resolveTextFile` (join relative to canonicalised `snapRoot`, `filepath.EvalSymlinks`, `filepath.Rel(snapRoot, resolved)`, lookup in text-file map — rejecting missing/dir/binary/outside/`.`); then if single `:N` was present and `N != line` (or overflowed), return `QuoteNotNear, ""`.
6. Check `1 <= line && line <= len(lines)` (else `QuoteNotNear, ""`).
7. Join `lines[max(0, line-4) : min(len(lines), line+3)]` with `" "`, pass through `collapseWhitespace`, check `strings.Contains(window, norm)`.
- `OpenSnapshotFiles`: read files via `os.ReadFile` (no `bufio.Scanner` 64 KB limit), skip binary files (`bytes.IndexByte(data[:min(len(data), 8192)], 0) >= 0`), split `\n` stripping trailing `\r` per line and removing one trailing `""` element so `""` yields 0 lines and `"\n"` yields 1 line.

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/quote.go tools/docscheck/quote_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck quote rule, path normalisation, and excerpt builder"
```

---

### Task 4: Embedded Persona Cards and Name-Like Check (Maintainer Approval Stop)

**Files:**
- Create: `tools/docscheck/cards/solo.md`
- Create: `tools/docscheck/cards/actions.md`
- Create: `tools/docscheck/cards/kafka.md`
- Create: `tools/docscheck/cards/platform.md`
- Create: `tools/docscheck/cards/sre.md`
- Create: `tools/docscheck/cards/security.md`
- Create: `tools/docscheck/cards.go`
- Create: `tools/docscheck/cards_test.go`

**Interfaces:**
- Consumes: `KnownCards` (Task 1)
- Produces:
  - `const CardNoticeLine = "> Fictional persona. Synthetic feedback. No real person or company."`
  - `var CardFieldOrder = []string{"System", "Where it runs", "Constraints", "What they know", "What they have not done", "They give up when", "What they care about", "What they push back on"}`
  - `type Card struct { Slug, Role, Raw string; Fields map[string]string }` (`Raw` is the complete embedded `.md` file text including `CardNoticeLine`, consumed verbatim by Task 5's `ReviewerCardStdin`)
  - `func LoadCard(slug string) (Card, error)` (validates `slug` against `KnownCards` before reading `embeddedCards`)
  - `func ParseCard(slug, content string) (Card, error)`
  - `func FindDisallowedCapitalised(text string, allowed map[string]struct{}) []string`

- [ ] **Step 1: Draft the 6 page-agnostic card files under `tools/docscheck/cards/<slug>.md`**

Adapt from the spike's approved cards (`P1-1` -> `solo`, `P1-2`/`P2-2` -> `actions` and `kafka`, `P1-3` -> `platform`, `P1-4` -> `sre`, `P1-5` -> `security`) following spec §8 verbatim:
- Line 1: `> Fictional persona. Synthetic feedback. No real person or company.`
- Heading: `# <slug>: <role>` (`solo: solo developer`, `actions: team developer`, `kafka: team developer`, `platform: platform engineer`, `sre: SRE`, `security: security reviewer`).
- Exactly the 8 bold-labelled fields in `CardFieldOrder` — **no** `**Their goal:**` field.
- Describe only the reader's setup (CI, chart location, container engine, logins, one-line stack); omit page-specific broker topologies, message traces, and id-travel details (`kafka` describes a Kafka service as an optional non-default card).
- No real person or company names, no rollproof doc/code references.

- [ ] **Step 2: Write failing tests in `tools/docscheck/cards_test.go`**

Pin these tests:
- `TestLoadAllEmbeddedCards`: loads all 6 slugs in `KnownCards` via `LoadCard`, verifies `fs.ReadDir(embeddedCards, "cards")` contains *only* those 6 `.md` files, verifies exact `CardNoticeLine`, `# <slug>: <role>`, all 8 fields in `CardFieldOrder` non-empty, `Card.Raw` starts with `CardNoticeLine`, and `LoadCard("unknown")` / `LoadCard("solo.md")` / `LoadCard("../cards.go")` return error.
- `TestParseCard_RejectsMalformed`: rejects leading blank line before notice, wrong notice line, wrong slug in heading, empty `<role>` (`# solo: `), missing field, out-of-order fields, duplicate field, empty/whitespace-only field value, `**Their goal:**`, and any other unknown bold-labelled field.
- `TestFindDisallowedCapitalised`:
  - Runs over `# <slug>: <role>` (role text) and the 8 field *values* (NOT `Card.Raw`, so notice and field labels are excluded).
  - Rules tested explicitly:
    - Strips leading/trailing punctuation and markdown (`(OCI)`, `"Bob"`, `` `Acme` ``, `Docker.`, `GitHub Actions,`) while tracking `.`/`!`/`?` sentence endings.
    - Excludes exact `I` and `I'm`/`I've`/`I'll`/`I'd` (not `In`/`It`/`Ivan`).
    - Strips possessive `'s`/`’s` (`GitHub's`, `Alice's`) and splits hyphen/slash compounds (`Acme-Corp`, `GitHub-hosted`, `non-Bob`, `CI/CD`) so unlisted names inside compounds are caught without false positives on `GitHub-hosted`.
    - Greedily matches multi-word `allowed` phrases (`GitHub Actions`, `GitLab CI`) both at sentence start (`"GitHub Actions runs..."`) and mid-sentence (`"uses GitHub Actions YAML"`), breaking spans across sentence-ending `.`/`!`/`?` (so `"GitHub. Actions"` does not match `"GitHub Actions"`), and rejecting any uncovered capitalised word or run (`"Acme Corp"`, `"Alice Bob"`, sentence-start `"Bob"`, non-ASCII `\p{Lu}` `"Élodie"`).
  - Passes on all 6 embedded cards against an explicit `allowed` map in the test covering expected sentence starters and approved technical/product terms (`Kubernetes`, `Helm`, `Docker`, `Podman`, `GitHub`, `GitHub Actions`, `GitLab`, `GitLab CI`, `Kafka`, `Avro`, `OCI`, `SRE`, `Linux`, `HTTP`, `JSON`, `YAML`, `CI`, etc.).

- [ ] **Step 3: Run test to verify it fails**

Run: `go test -v ./tools/docscheck -run 'Test(LoadAllEmbeddedCards|ParseCard|FindDisallowedCapitalised)'`
Expected: FAIL.

- [ ] **Step 4: Implement `tools/docscheck/cards.go`**

Embed via `//go:embed cards/*.md` into `var embeddedCards embed.FS`. Decompose into `<15`-branch helpers for `crap`:
- `ParseCard`: split `parseCardHeader` (line 1 == `CardNoticeLine`, `# <slug>: <role>` with non-empty trimmed role) and `parseCardFields` (iterating bold-labelled paragraphs/lines in exact `CardFieldOrder`, rejecting missing, out-of-order, duplicate, empty-value, or unknown labels).
- `FindDisallowedCapitalised`: split `tokeniseCardWords` (whitespace split + punctuation/backtick trim + compound `-`/`/` split + possessive `'s`/`’s` strip + sentence-start tracking), `isCapitalisedCandidate` (`unicode.IsUpper` first rune, excluding exact `I`/`I'm`/`I've`/`I'll`/`I'd`), and `matchAllowedSpans` (greedily consuming longest multi-word `allowed` span across consecutive capitalised tokens within the same sentence — never spanning across `.`/`!`/`?` — from sentence start and mid-sentence, collecting any uncovered tokens/runs).

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test -race -v ./tools/docscheck`
Expected: PASS.

- [ ] **Step 6: STOP GATE — Maintainer approval of the 6 cards (spec §8)**

Present all 6 drafted cards (`tools/docscheck/cards/*.md`) and the `allowed`-term list to the maintainer for approval. Do NOT commit the card files until the maintainer approves their text. Apply any maintainer edits (confirming any resulting `allowed`-list changes too) and re-run `go test -race -v ./tools/docscheck`.

- [ ] **Step 7: Floor check and commit**

Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

```bash
git add tools/docscheck/cards.go tools/docscheck/cards_test.go tools/docscheck/cards/
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add embedded docscheck persona cards and card validation tests"
```

---

### Task 5: Strict JSON Schemas, Prompts, and Bidirectional Verdict Validation

**Files:**
- Create: `tools/docscheck/schemas.go`
- Create: `tools/docscheck/schemas_test.go`
- Create: `tools/docscheck/prompts.go`
- Create: `tools/docscheck/prompts_test.go`

**Interfaces:**
- Consumes: `Card` (Task 4), `*SnapshotFiles` (Task 3)
- Produces:
  - `type FileLine struct { File string `json:"file"`; Line int `json:"line"` }`
  - `type WalkthroughStep struct { Step int `json:"step"`; Action string `json:"action"`; Where string `json:"where"` }`
  - `type Finding struct { File string `json:"file"`; Line int `json:"line"`; Quote string `json:"quote"`; Problem string `json:"problem"`; Claim string `json:"claim"`; Evidence []FileLine `json:"evidence"`; Severity string `json:"severity"`; Ask string `json:"ask"` }`
  - `type ReviewerReply struct { Walkthrough []WalkthroughStep `json:"walkthrough"`; Outcome string `json:"outcome"`; StoppedAt string `json:"stopped_at"`; Findings []Finding `json:"findings"`; AlsoRaises []string `json:"also_raises"`; NoFindingsReason string `json:"no_findings_reason"` }`
  - `type Verdict struct { ID string `json:"id"`; Truth string `json:"truth"`; TruthEvidence []FileLine `json:"truth_evidence"`; Useful bool `json:"useful"`; NotUsefulReason string `json:"not_useful_reason"`; SameAs *string `json:"same_as"` }`
  - `type VerifierReply struct { Verdicts []Verdict `json:"verdicts"` }`
  - `type PriorFindingSummary struct { ID string `json:"id"`; File string `json:"file"`; Line int `json:"line"`; Claim string `json:"claim"` }`
  - `type VerifierInputItem struct { ID string `json:"id"`; File string `json:"file"`; Line int `json:"line"`; Quote string `json:"quote"`; Problem string `json:"problem"`; Claim string `json:"claim"`; Evidence []FileLine `json:"evidence"`; Excerpt string `json:"excerpt"` }`
  - `func ReviewerJSONSchema(maxFindings int) string`
  - `func VerifierJSONSchema() string`
  - `func DecodeReviewerReply(raw []byte, turn int, allowedAlsoRaises map[string]struct{}) (ReviewerReply, error)`
  - `func DecodeVerifierReply(raw []byte, batchOrder []string, priorVerdicts map[string]Verdict, files *SnapshotFiles) (VerifierReply, error)` (`batchOrder` and `priorVerdicts` are keyed by blinded verifier IDs from this batch and earlier passed batches, before remapping back to canonical IDs)
  - `func ReviewerSystemPrompt() string`
  - `func ReviewerTurn1Stdin(page, resolvedGoal string) string`
  - `func ReviewerCardStdin(card Card, resolvedGoal string, prior []PriorFindingSummary) string`
  - `func ReviewerAgainStdin(resolvedGoal string, prior []PriorFindingSummary) string`
  - `func VerifierSystemPrompt() string`
  - `func VerifierBatchStdin(page, resolvedGoal, section15 string, items []VerifierInputItem) string`

- [ ] **Step 1: Write failing tests in `tools/docscheck/schemas_test.go` and `tools/docscheck/prompts_test.go`**

Pin in `schemas_test.go`:
- `TestDecodeReviewerReply_StrictJSON`:
  - Rejects `null` root, unknown field, wrong-case key (`"Outcome"`), duplicate key, missing required scalar (`line`, `stopped_at`, `no_findings_reason`, `walkthrough[i].step`), `null` on non-nullable scalar, `null` or omitted on any slice (`walkthrough` even on Turn 2+, `findings`, `also_raises`, `evidence`), `[null]` array elements, whitespace-only `stopped_at`/`no_findings_reason`/`file`/`claim`/`ask`/`action`/`where`/`evidence[i].file`, and `evidence[i].line < 1`.
  - Accepts `quote: ""` and `quote: "   "` (handled by quote rule `no-text`, not Check 1), while rejecting `quote: null` or omitted `quote`.
- `TestDecodeReviewerReply_TurnConstraints`:
  - Turn 1: `walkthrough` empty -> fail; `also_raises` non-empty -> fail; 15 findings -> pass; 16 findings -> fail.
  - Turn 2+: `walkthrough` empty `[]` -> pass; 8 findings -> pass; 9 findings -> fail; duplicate ID in `also_raises` -> fail; ID not in `allowedAlsoRaises` -> fail.
  - `outcome == "reached the goal on paper"` requires `stopped_at == ""`; `"stopped"`/`"gave up"` require non-empty trimmed `stopped_at`.
  - Empty `findings` requires non-empty trimmed `no_findings_reason`; non-empty `findings` requires `no_findings_reason == ""`.
  - Enum checks on `outcome`, `problem` (`missing|unclear|wrong|contradicts|blocks my situation`), `severity` (`blocker|risky guess|friction|polish`), `line >= 1`.
- `TestDecodeVerifierReply_StrictAndBidirectional`:
  - Requires outer `{"verdicts": [...]}` object; rejects unknown/duplicate/wrong-case keys, `verdicts: null`/omitted, `[null]` verdict elements, omitted `same_as` (accepting explicit `"same_as": null` and `"same_as": "<earlier-id>"`), omitted `useful`, `truth_evidence: null`/omitted (even when `truth == "unverifiable"`), missing/extra/duplicate verdict ID for `batchOrder`, and `files == nil`.
  - Bidirectional truth/usefulness matrix:
    - `useful == true` iff `not_useful_reason == "none"`.
    - `truth == "true"` + `useful == false` passes with `"generic advice"`, `"out of scope"`, `"limit already stated"`, `"style only"`, fails with `"none"`, `"false"`, `"unverifiable"`, `"setup artifact"`.
    - `truth == "false"` iff `not_useful_reason == "false"`.
    - `truth == "unverifiable"` iff `not_useful_reason` is `"unverifiable"` or `"setup artifact"`.
    - `truth_evidence` non-empty for `true`/`false`; for `unverifiable`, `[]` passes, valid non-empty entry passes, invalid entry fails; every entry validated via `files.ValidateEvidencePath` and normalised to repo-relative slash path.
  - **Review Focus #2 (including out-of-`batchOrder` array):** `same_as` pointing to an earlier ID in `batchOrder` (even when `verdicts` arrives in reverse array order, e.g. `v-2` before `v-1` for `batchOrder = ["v-1", "v-2"]`) OR an ID in `priorVerdicts` with matching `truth` passes; self-reference, forward reference in `batchOrder`, unknown ID, or differing `truth` fails.
- `TestJSONSchemasValidJSON`: `ReviewerJSONSchema(15)`, `ReviewerJSONSchema(8)`, and `VerifierJSONSchema()` parse as valid JSON objects with `additionalProperties: false`, `required` arrays on root and all nested object definitions (`walkthrough`, `findings`, `evidence`, `verdict`, `truth_evidence`), enums, `line` `minimum: 1`, `verdicts` wrapper, and `same_as` type `["string", "null"]`.

Pin in `prompts_test.go`:
- `TestReviewerPrompts`:
  - `ReviewerSystemPrompt()` includes paper-only rule, quote-at-cited-line rule, excluded folders (`docs/plans`, `docs/specs`, `docs/proofs`), operator context/email rule, and Turn 1 vs Turn 2+ rules (`walkthrough` non-empty on Turn 1 / optional on Turn 2+, 15 vs 8 findings cap, `also_raises`); contains NONE of the 7 spike-only fields (`kind`, `what_i_did`, `my_guess`, `situation`, `notice`, `persona`, `start_page`).
  - `ReviewerTurn1Stdin` includes `<page>` and resolved goal.
  - `ReviewerCardStdin` includes resolved goal, `"Apply this in the situation on the card below."`, `card.Raw` verbatim, and formatted `<id> (<file>:<line>): <claim>` lines (plus clean `(none)` handling when `len(prior) == 0`).
  - `ReviewerAgainStdin` includes `"Read the page again, as the same new reader."`, resolved goal, and `<id> (<file>:<line>): <claim>` lines (and handles `len(prior) == 0`).
- `TestVerifierPrompts`:
  - `VerifierSystemPrompt()` includes all five rules for truth (including `truth_evidence` on own line when no other file mentions X, and setup artifact list naming `docs/plans`, `docs/specs`, `docs/proofs`, `tools/docscheck`, `AGENTS.md`, `CLAUDE.md`, reader's own repo) and `verdicts` / `same_as` rules.
  - `VerifierBatchStdin` includes page, resolved goal, inline section 15 text, and finding JSON with lowercase keys `id`, `file`, `line`, `quote`, `problem`, `claim`, `evidence`, `excerpt` (handling non-UTF8 text safely) — and NEVER includes `ask`, `severity`, turn number, or lens.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./tools/docscheck -run 'Test(Decode|JSONSchemas|ReviewerPrompts|VerifierPrompts)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/schemas.go` and `tools/docscheck/prompts.go`**

- In `schemas.go`:
  - Use `encoding/json/v2` with `json.RejectUnknownMembers(true)` into raw pointer-field DTO structs (`*string`, `*int`, `*bool`, and slice fields checked for `== nil` — in Go 1.27 `encoding/json/v2`, JSON `[]` decodes as non-nil empty slice while `null` and omission both leave the slice `nil`; use pointer elements `[]*rawFinding`, `[]*rawVerdict`, `[]*string` for `also_raises`, etc. so `[null]` array elements fail cleanly instead of decoding as zero values).
  - Define `type nullableString struct { present bool; value *string }` implementing `UnmarshalJSONFrom(dec *jsontext.Decoder) error` so omitted `"same_as"` leaves `present == false` (rejected) while `"same_as": null` sets `present = true, value = nil` (accepted).
  - In `DecodeVerifierReply`: guard `files == nil`, then run **two passes**: Pass 1 verifies batch coverage (`len`, membership in `batchOrder`, no duplicates), per-verdict bidirectional rules, and `truth_evidence` validation/normalisation while recording `batchPos[id]` and `byID[id]`; Pass 2 validates every non-nil `same_as` against `priorVerdicts` (earlier batches) or `byID[target]` with `batchPos[target] < batchPos[v.ID]` and matching `truth`.
  - Split into `<15`-branch helpers (`validateWalkthrough`, `validateFinding`, `validateReviewerTurnRules`, `validateVerdict`, `validateSameAs`).
- In `prompts.go`:
  - Port `COMMON_RULES` + `WALK_AND_RECORD` rules per spec §§6–8 without spike-only fields; marshal `VerifierInputItem` slice via `encoding/json/v2` with `jsontext.AllowInvalidUTF8(true)` (or `strings.ToValidUTF8` on excerpts) so non-UTF8 text files from Task 3 never break marshaling.

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/schemas.go tools/docscheck/schemas_test.go tools/docscheck/prompts.go tools/docscheck/prompts_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add strict json/v2 schemas, verdict validators, and prompt builders"
```

---

### Task 6: Account Email Handling, Redaction, and Unlimited-Line Record Parsing

**Files:**
- Create: `tools/docscheck/redact.go`
- Create: `tools/docscheck/redact_test.go`
- Create: `tools/docscheck/record.go`
- Create: `tools/docscheck/record_test.go`

**Interfaces:**
- Consumes: none
- Produces:
  - `const RedactedEmail = "<account-email>"`
  - `type EmailSources struct { ConfigEmail, SessionEmail string; AllObserved []string; Match bool; Detail string }`
  - `func ReadConfigEmail(homeDir string) (string, error)` (reads `<homeDir>/.claude.json` -> `oauthAccount.emailAddress`, trimmed and lowercased)
  - `func ExtractSessionEmail(allEntries []map[string]any) (email string, observed []string, err error)` (reads `type == "attachment"`, `attachment.type == "session_context"`, `attachment.context.userEmail` across the session, trimmed and compared case-insensitively; always returns every non-empty observed email in `observed` even when multiple entries disagree)
  - `func CompareEmailSources(configEmail string, configErr error, sessionEmail string, sessionObserved []string, sessionErr error) EmailSources`
  - `type Redactor struct { ... }`
  - `func NewRedactor(emails ...string) *Redactor` (trims, deduplicates, and sorts longest-first non-empty emails from *any* source)
  - `func (r *Redactor) Text(s string) string` (nil-safe; replaces every email case-insensitively and across single- and double-escaped `\uXXXX` JSON variants with `RedactedEmail`)
  - `type InitEvent struct { SessionID, CWD, Model, APIKeySource string; Tools []string }`
  - `type ResultEvent struct { SessionID, Subtype string; IsError bool; HasCost bool; TotalCostUSD float64; StructuredOutput jsontext.Value }`
  - `type ModelEffort struct { Source, Model, Effort string }` (`Source` is exact `"assistant"` — reading `message.model` and top-level `effort` — or `"api-request"` — reading `params.model` and `params.output_config.effort`)
  - `type ToolCall struct { ID, Name string; Input map[string]any; Refused bool; ReasonCode string }`
  - `type TurnRecord struct { PrevCount int; Init *InitEvent; Result *ResultEvent; StreamToolUseIDs []string; AllEntries, TurnEntries []map[string]any; ModelEfforts []ModelEffort; ToolCalls []ToolCall; Attachments []string; HasEmptyAttachmentType bool }`
  - `func FindTranscript(homeDir, sessionID string) (string, error)` (rejects empty or glob-metacharacter `sessionID`; globs `<homeDir>/.claude/projects/*/<sessionID>.jsonl`, requires exact match count == 1)
  - `func CountJSONLLines(path string) (int, error)` (shares exact non-empty-line `bufio.Reader` iteration with `ParseJSONLFile`; returns `0` if file does not exist yet)
  - `func ParseJSONLFile(path string) ([]map[string]any, error)` (uses `bufio.Reader`, no line-length cap, decoding with `jsontext.AllowDuplicateNames(true)` and `jsontext.AllowInvalidUTF8(true)`; returns valid prefix entries alongside any malformed-line error so `ExtractSessionEmail` still runs)
  - `func BuildTurnRecord(stream []byte, transcriptPath string, prevCount int) (TurnRecord, error)` (parses `stream` even when `transcriptPath == ""`, preserves raw `jsontext.Value` on `Result.StructuredOutput` including duplicate keys for Check 1, rejects `>1` `init` or `>1` `result` events, and always populates readable `AllEntries` even on `stream` error, truncated transcript tail, or `len(AllEntries) <= prevCount`)
  - `func TurnHasStdin(turnEntries []map[string]any, stdin string) bool`

- [ ] **Step 1: Write failing tests in `tools/docscheck/redact_test.go` and `tools/docscheck/record_test.go`**

Pin in `redact_test.go` (using synthetic emails only, e.g. `tester@example.invalid` and `dev+claude@example.invalid`):
- `TestReadConfigEmail`: reads trimmed lowercase `oauthAccount.emailAddress` from temp `HOME/.claude.json`; errors on missing file, invalid JSON, or missing/empty field.
- `TestExtractSessionEmail`: extracts `attachment.context.userEmail` from turn 1's `session_context` even when resumed turns `2..n` have none; passes when two entries agree case-insensitively (`Tester@...` vs `tester@...`); fails when missing or when two `session_context` attachments disagree while still returning **both** emails in `observed`.
- `TestCompareEmailSources`: passes only when both present and case-insensitively equal; returns `Match: false` on missing config, missing session, or mismatch while populating `AllObserved` with every email present in either source.
- `TestRedactor_CaseAndJSONEscapes_ReviewFocus1`:
  - Nil `*Redactor` returns input unchanged; mixed-case `TESTER@Example.Invalid` -> `<account-email>`.
  - **Review Focus #1:** Redacts regex-special email `dev+claude@example.invalid` literally AND redacts single- and double-escaped `\uXXXX` variants on *any* rune (`dev\u002bclaude\u0040example.invalid`, `dev\u002Bclaude\u0040example.invalid`, `d\u0065v\\u002bclaude\\u0040example.invalid`) as well as all emails when `ConfigEmail != SessionEmail` or two `session_context` entries disagree.

Pin in `record_test.go`:
- `TestParseJSONLFile_2MBLineAndCount`: parses a 2 MB JSONL line via `bufio.Reader` without error; `CountJSONLLines` returns `0` on missing file and matches `len(ParseJSONLFile)` with blank lines and missing trailing `\n`; malformed tail line returns valid prefix entries alongside an error.
- `TestFindTranscript`: 0 matches -> error; 2 matches across sibling project dirs -> error; empty or wildcard `sessionID` (`*`, `?`, `[`) -> error; 1 match -> exact path.
- `TestBuildTurnRecord_SlicingAndExtraction`:
  - Slices `TurnEntries = AllEntries[prevCount:]` cleanly (`prevCount == 0` captures pre-stdin attachments on Turn 1; `prevCount > 0` isolates resumed turns with identical stdin; `len(AllEntries) <= prevCount` leaves `TurnEntries == nil` while still keeping `AllEntries`).
  - Extracts `init` (`session_id`, `cwd`, `tools`, `apiKeySource`), `result` (`session_id`, `subtype`, `is_error`, `total_cost_usd` distinguishing absent/`null`/string -> `HasCost == false` vs `0` -> `HasCost == true`, raw `StructuredOutput` distinguishing absent vs `[]byte("null")` vs preserving duplicate keys verbatim for Check 1), stream `tool_use` IDs.
  - Rejects `>1` `init` or `>1` `result` events while still populating `AllEntries`.
  - Malformed `stream` bytes or truncated transcript tail still populates `AllEntries` alongside returning an error.
  - Skips `model == "<synthetic>"` for both `assistant` and `api-request`; appends non-`<synthetic>` entries missing `model` or `effort` with `""`.
  - Matches `user` `tool_result` entry-level `permissionDecision` (`decision == "reject"` and `reasonCode`) onto its `tool_use` call; call with no `tool_result` reads as `Refused: false`; `tool_result` referencing an earlier-turn/unknown `tool_use_id` is safely ignored.
  - Extracts `attachment.type` strings and flags missing/non-string `attachment.type` or missing/non-object `attachment` (`HasEmptyAttachmentType = true`).
  - `TurnHasStdin` matches trimmed text on non-`tool_result` `user` entries (string or text-block array) and `queue-operation` `enqueue` entries; rejects empty `stdin` and ignores any `user` entry containing a `tool_result` block even if it also has a matching `text` block.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./tools/docscheck -run 'Test(ReadConfigEmail|ExtractSessionEmail|CompareEmailSources|Redactor|ParseJSONLFile|FindTranscript|BuildTurnRecord)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/redact.go` and `tools/docscheck/record.go`**

- In `redact.go`: trim, deduplicate, and sort observed emails longest-first so a shorter prefix email cannot partially replace a longer one; compile per-email regexes where each rune matches either `regexp.QuoteMeta(string(r))` (under `(?i)`) OR `\\{1,2}[uU]<4-hex>` (for lower and upper rune forms), covering raw text, single-escaped JSON, and nested double-escaped JSON strings uniformly.
- In `record.go`:
  - Share one `forEachNonEmptyLine(r io.Reader, fn func(line []byte) error) error` helper built on `bufio.NewReader` + `ReadBytes('\n')` between `CountJSONLLines`, `ParseJSONLFile`, and stream parsing so line counts and entries never drift on blank lines or missing trailing `\n`.
  - Decode `stream` lines into `map[string]jsontext.Value` passing **`jsontext.AllowDuplicateNames(true)` and `jsontext.AllowInvalidUTF8(true)`** (required in Go 1.27 `encoding/json/v2`, which otherwise rejects duplicate keys recursively inside `jsontext.Value` sub-objects before Check 1 can inspect `StructuredOutput`, and rejects invalid UTF-8 snippets from non-UTF-8 snapshot files). Check `total_cost_usd` token kind is strictly JSON number before decoding into `float64`. When `transcriptPath == ""`, still parse `stream` cleanly so stream `Result` cost remains available while Check 0 fails on missing transcript.
  - Extract `ModelEfforts` with exact `Source` values `"assistant"` (`message.model`, top-level `effort`) and `"api-request"` (`params.model`, `params.output_config.effort`), skipping only `model == "<synthetic>"`.
  - Split `BuildTurnRecord` into `<15`-branch helpers (`parseStreamBytes`, `decodeInitEvent`, `decodeResultEvent`, `extractModelEfforts`, `extractToolCalls`, `extractAttachments`) for `crap`.

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/redact.go tools/docscheck/redact_test.go tools/docscheck/record.go tools/docscheck/record_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck email redaction and unlimited-line record parsing"
```

---

### Task 7: Turn Verification Checks (0–8) and Budget Tracker

**Files:**
- Create: `tools/docscheck/checks.go`
- Create: `tools/docscheck/checks_test.go`

**Interfaces:**
- Consumes: `TurnRecord`, `TurnHasStdin`, `EmailSources`, `RedactedEmail` (Task 6) (Task 5's decoders are passed in by Task 10 via `TurnExpect.ValidateOutput`)
- Produces:
  - `const ExpectedModel = "claude-sonnet-5-5"`
  - `const ExpectedEffort = "high"`
  - `const Turn1CapUSD = 1.50`
  - `const LaterTurnCapUSD = 0.75`
  - `const VerifierCapUSD = 1.00`
  - `type CheckResult struct { Check string `json:"check"`; Pass bool `json:"pass"`; Detail string `json:"detail,omitempty"` }`
  - `type RefusedCall struct { Turn string `json:"turn"`; Tool string `json:"tool"`; ReasonCode string `json:"reason_code"` }`
  - `type TurnExpect struct { SessionID, SnapRoot, Stdin, TurnLabel string; CapUSD float64; ExitCode int; TimedOut, Signalled bool; IsResume bool; PrevSessionCost float64; ValidateOutput func(raw []byte) error }`
  - `type TurnVerification struct { Passed bool; KnownCost bool; TurnCostUSD float64; SessionTotalUSD float64; Checks []CheckResult; Refused []RefusedCall; ReadBackModels, ReadBackEfforts []string }` (`TurnCostUSD` is authoritative: delta via shared `toNano` when `KnownCost`, else `exp.CapUSD`; `ReadBackModels`/`ReadBackEfforts` preserve missing values on non-`<synthetic>` entries as `"(missing)"` so partial missing entries never appear uniform in Task 9)
  - `func VerifyTurn(rec TurnRecord, recErr error, exp TurnExpect, email EmailSources) TurnVerification`
  - `func CheckPathContained(snapRoot, baseDir, rawPath string, isGlobPattern bool) error`
  - `type Budget struct { ... }` (internally tracks fixed-point nanodollars `int64(math.Round(v * 1e9))` so decimal sums never suffer IEEE-754 drift)
  - `func NewBudget(maxUSD float64) *Budget`
  - `func (b *Budget) CanStartCardTurn() bool` (`spent + 0.75 + 1.00 <= maxUSD`)
  - `func (b *Budget) CanStartVerifierBatch() bool` (`spent + 1.00 <= maxUSD`)
  - `func (b *Budget) Charge(sessionID string, capUSD float64, knownCost bool, sessionTotalUSD float64) (turnCost float64)`
  - `func (b *Budget) Spent() float64`
  - `func (b *Budget) SessionTotal(sessionID string) float64`

- [ ] **Step 1: Write failing tests in `tools/docscheck/checks_test.go`**

Pin pass + fail tests for every check 0–8 and budget rule (spec §§9–10, §12):
- `TestVerifyTurn_NoVacuousPass`: on missing/empty record (`recErr != nil`, empty `TurnEntries`, `Init == nil`, `Result == nil`), **none** of Checks 0–8 report `Pass: true`.
- `TestVerifyTurn_Check0`: missing/ambiguous transcript (`recErr != nil`), `len(AllEntries) <= PrevCount`, `Init == nil`, `Result == nil`, wrong `session_id` in `init` or `result`, `init.cwd` mismatch vs symlinked cache parent (both `init.cwd` and `exp.SnapRoot` canonicalised via `EvalSymlinks`), missing stdin in `TurnEntries`, stream `tool_use` ID missing from `TurnEntries`, missing non-`<synthetic>` `assistant` or `api-request`.
- `TestVerifyTurn_Check1`: non-zero exit, missing/null `structured_output`, non-object JSON (`[]`, `"str"`, `123`), `ValidateOutput` returning error.
- `TestVerifyTurn_Check2`: `assistant` mismatch, `api-request` mismatch, empty `model`/`effort` (preserved as `"(missing)"` in `ReadBackModels`/`ReadBackEfforts`), `<synthetic>`-only entries rejected inside Check 2 itself.
- `TestVerifyTurn_Check3`: `Init == nil` or empty `Init.Tools` -> fail; disallowed tool in `init.tools` (`Bash`) or `tool_use` (`Write`) -> fail; `Read`/`Grep`/`Glob`/`StructuredOutput` -> pass.
- `TestVerifyTurn_Check4`:
  - `Read` missing/non-string/empty `file_path`, `~/x`, `/etc/passwd`, `../escape`, dangling external symlink (`EvalSymlinks` error), outside call with `Refused == false` (no `tool_result`) -> fail.
  - `Read` nonexistent file *inside* snapshot (`docs/specs/x.md`, `docs/broken-link.md`) and `docs/a..b.md` -> **pass**.
  - `Grep`/`Glob` omitted `path` (defaults to snapshot root) -> pass; *present* empty (`""`) or non-string `path` -> fail; outside `path` -> fail.
  - `Glob` missing/empty/non-string `pattern` -> fail; in-snapshot wildcard (`<snap>/docs/*.md`, `docs/../internal/*.go`, `path: "docs/sub"` + `pattern: "../*.md"`) -> **pass**; escaping `Glob` pattern (`path: "docs"` + `pattern: "../../etc/*"`, `/etc/*.conf`, `~/foo/*`, `**/../*`) -> fail.
  - Outside call with `Refused: true` (`permissionDecision.decision == "reject"`, `ReasonCode: "restricted"`) -> **pass**, recorded in `Refused` with `Turn: exp.TurnLabel`.
- `TestVerifyTurn_Check5And6`:
  - `Init == nil` or `apiKeySource != "none"` -> Check 5 fails.
  - `subtype != "success"`, `is_error == true`, timeout/signal -> Check 6 fails.
  - `TimedOut == true`, `Signalled == true`, `rec.Result == nil`, or missing/`NaN`/`+Inf`/negative/(on resume) decreasing `total_cost_usd` -> Check 6 fails, `KnownCost == false`, and `TurnCostUSD == exp.CapUSD` (even if a timed-out/signalled process flushed a partial `result`).
- `TestVerifyTurn_Check7`: email mismatch/missing -> fails; `rec.Result == nil` or invalid `StructuredOutput` -> fails; reply containing raw email, JSON-escaped email (`dev\u0040example.invalid` decoded via JSON string walk), or `<account-email>` (case-insensitive) at any string depth -> fails.
- `TestVerifyTurn_Check8`: all 10 allowed attachment types (`budget_usd`, `credential_org`, `date`, `environment`, `model`, `prompt_snapshot`, `session_context`, `silent_turn_reminder`, `structured_output`, `total_tokens_reminder`) pass; unlisted type (`claude_md`, `memory`) or `HasEmptyAttachmentType` fails.
- `TestBudget`:
  - `NewBudget(3.0)`: after Turn 1 costs `$0.50`, `CanStartCardTurn()` is true (`2.25 <= 3.00`); after spent reaches `$1.30`, `CanStartCardTurn()` is false (`3.05 > 3.00`) while `CanStartVerifierBatch()` is still true (`2.30 <= 3.00`).
  - Non-dyadic exact boundaries (fixed-point nanodollar precision): `0.40 + 0.20 + 0.65 == 1.25` -> `CanStartCardTurn()` is **true** at `maxUSD = 3.00` (`1.25+0.75+1.00 = 3.00`); `0.10 + 0.20 == 0.30` -> `CanStartCardTurn()` is **true** at `maxUSD = 2.05`.
  - Resumed session delta: turn 1 `$0.40`, turn 2 cumulative `$0.55` -> turn 2 charged `$0.15`, `Spent() == 0.55`.
  - Unknown cost: `knownCost == false` charges full `capUSD` (`1.50` / `0.75` / `1.00`).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./tools/docscheck -run 'Test(VerifyTurn|Budget)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/checks.go`**

Keep every check and helper `<15` branches (`check0ThisTurn` .. `check8Attachments`, `checkToolCallPath`, `checkGlobCall`, `hasWildcardThenDotDot`, `resolveLongestAncestor`, `replyContainsEmail`):
- Fail closed on empty/missing records: Checks 0, 2, 3, 4, 8 require `recErr == nil && len(rec.TurnEntries) > 0`; Check 2 requires `>= 1` non-`<synthetic>` `assistant` and `api-request`; Check 3 requires `rec.Init != nil && len(rec.Init.Tools) > 0`; Check 5 requires `rec.Init != nil`; Check 1 verifies `jsontext.Value.Kind() == '{'`; Check 7 requires valid JSON `rec.Result.StructuredOutput` and walks decoded strings (catching `\uXXXX`-escaped emails) checking all emails in `email.AllObserved` plus `RedactedEmail`.
- Check 0 runs `filepath.EvalSymlinks` on both `rec.Init.CWD` and `exp.SnapRoot`.
- `CheckPathContained`: reject empty/`~` prefix; if `isGlobPattern`, reject any `..` path segment occurring after any `*`, `?`, or `[`; join relative path to `baseDir`, call `filepath.Clean`, walk up parents until `os.Lstat` succeeds, canonicalise that longest existing ancestor via `filepath.EvalSymlinks` (failing on any `EvalSymlinks` error such as dangling external symlink), re-join remaining suffix, and require `filepath.Rel(canonSnapRoot, full)` to be `"."` or `filepath.IsLocal`.
- `Budget` and Check 6: share `toNano(v) = int64(math.Round(v * 1e9))` across both `VerifyTurn` (non-decreasing `total_cost_usd >= exp.PrevSessionCost` check and `TurnCostUSD` delta) and `Budget`, keeping all comparisons/sums/deltas in `int64` and converting back to `float64(nano) / 1e9` on return.

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/checks.go tools/docscheck/checks_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck checks 0 to 8 and per-stage budget tracker"
```

---

### Task 8: Process Launch, Process-Group Teardown, and Turn Artifact Writer

**Files:**
- Create: `tools/docscheck/launch.go`
- Create: `tools/docscheck/launch_test.go`

**Interfaces:**
- Consumes: `ExpectedModel`, `ExpectedEffort`, `CheckResult` (Task 7); `*Redactor` (Task 6) (`FindTranscript` is called by Task 10 `runner.go`, keeping `launch.go` free of `HOME` lookups)
- Produces:
  - `const DefaultTurnTimeout = 20 * time.Minute`
  - `type TurnSpec struct { SnapRoot, SessionID, SystemPrompt, Stdin, JSONSchema string; CapUSD float64; Resume bool; Timeout time.Duration }`
  - `type LaunchResult struct { Argv []string; ExitCode int; TimedOut, Signalled bool; Stdout, Stderr []byte }`
  - `func BuildClaudeArgv(spec TurnSpec) []string`
  - `func RunTurn(ctx context.Context, spec TurnSpec) (LaunchResult, error)` (returns `err == nil` once the child process starts — including non-zero exit, timeout, and signal — capturing `Stdout`/`Stderr` in memory so `SessionEmail` can be extracted before any turn file hits disk)
  - `func WriteTurnArtifacts(dir string, argv []string, stdin string, stdout, stderr []byte, checks []CheckResult, replyRaw []byte, transcriptSrc string, redact *Redactor) error`
  - `func RedactDirFiles(dir string, redact *Redactor) error` (re-redacts text/JSON/JSONL files under `dir` line-by-line if a later session reveals an additional mismatched email)

- [ ] **Step 1: Write failing tests in `tools/docscheck/launch_test.go`**

Pin these tests (using a small stub executable on `PATH` — never real `claude`):
- `TestBuildClaudeArgv`: verifies exact flag order and values from spec §5 (`-p`, `--safe-mode`, `--restricted`, `--tools`, `Read,Grep,Glob`, `--strict-mcp-config`, `--disable-slash-commands`, `--permission-mode`, `dontAsk`, `--permission-prompts`, `none`, `--system-prompt`, `--model`, `claude-sonnet-5-5`, `--effort`, `high`, `--session-id` vs `--resume`, `--output-format`, `stream-json`, `--verbose`, `--json-schema`, `--max-budget-usd` formatted via `strconv.FormatFloat(spec.CapUSD, 'f', 2, 64)` -> `"1.50"`, `"0.75"`, `"1.00"`).
- `TestRunTurn_CapturesOutputAndExitCode`: captures stdout/stderr (including >32 KB output and a 2 MB single line), delivers `spec.Stdin`, sets `cmd.Dir = SnapRoot`, returns `err == nil` with `ExitCode == 0` on success and `ExitCode == 2` on non-zero exit.
- `TestRunTurn_TimeoutAndCancelKillProcessGroup`:
  - Stub spawns a grandchild ignoring `SIGTERM` and holding stdout open, writes its `PGID=<pgid>\n` to a readiness file before sleeping; test waits for readiness, then exercises both short turn timeout (`TimedOut == true`, `Signalled == false`) and parent context cancel (`Signalled == true`, `TimedOut == false`).
  - Verifies `RunTurn` returns promptly (within `WaitDelay`), and polls `syscall.Kill(-pgid, 0)` with bounded retry (`500ms`) until `ESRCH` (avoiding zombie-reap flakes under `-race`).
- `TestRunTurn_WaitDelayWithOrphanedGrandchild`: stub spawns a bounded-sleep grandchild holding stdout open (killed in `t.Cleanup` so no stray process survives `go test`) and immediately exits `0`; verifies `RunTurn` does **not** hang and completes cleanly once `WaitDelay` fires.
- `TestWriteTurnArtifactsAndRedactDir`:
  - Writes `launch.json` (argv + stdin), `stream.jsonl`, `stderr.txt`, `checks.json`, optional `reply.json`, and optional `transcript.jsonl` copy (including a 2 MB transcript line and an email straddling a 32 KB offset); omits `reply.json` and `transcript.jsonl` cleanly when empty/absent.
  - Verifies `<account-email>` is written literally (never HTML-escaped `\u003caccount-email\u003e`), zero raw synthetic email appears in any file, and `RedactDirFiles` redacts a second newly observed email across pre-existing files in `dir`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./tools/docscheck -run 'Test(BuildClaudeArgv|RunTurn|WriteTurnArtifacts)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/launch.go`**

Split into `<15`-branch helpers (`cancelProcessGroup`, `classifyExit`, `writeRedactedLines`, `copyRedactedFile`):
- In `RunTurn`:
  - Derive turn context via `context.WithTimeout(ctx, timeout)` (default `DefaultTurnTimeout`).
  - Set `cmd.Dir = spec.SnapRoot`, `cmd.Stdin = strings.NewReader(spec.Stdin)`, `cmd.Stdout = &stdoutBuf`, `cmd.Stderr = &stderrBuf` (passing `io.Writer` buffers directly — NOT `StdoutPipe()` + `wg.Wait()` — so Go's `os/exec` enforces `cmd.WaitDelay = 3 * time.Second` cleanly), and `cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}`.
  - Override `cmd.Cancel`: guard `cmd.Process != nil && cmd.Process.Pid > 0` (preventing `kill(-0, ...)` from signalling the parent/test runner); send `syscall.SIGTERM` to `-pid` (mapping `syscall.ESRCH` to `os.ErrProcessDone`), poll `syscall.Kill(-pid, 0)` briefly up to `200ms` (never calling `cmd.Process.Wait()` inside `Cancel`), then send `syscall.SIGKILL` to `-pid` (mapping `syscall.ESRCH` to `nil`).
  - Only return non-nil `err` if `cmd.Start()` itself fails; otherwise populate `ExitCode`, `Signalled` (`ctx.Err() != nil`), `TimedOut` (`!Signalled && turnCtx.Err() != nil`), `Stdout`, `Stderr`, and return `err == nil`.
- In `WriteTurnArtifacts`: `os.MkdirAll(dir, 0o755)`; marshal `launch.json` and `checks.json` with `encoding/json/v2` using `jsontext.AllowInvalidUTF8(true)` (which handles non-UTF-8 snapshot snippets in stdin and does not HTML-escape `<`/`>`) + `redact.Text`; write `stream.jsonl`, `stderr.txt`, and `reply.json` line-by-line redacted; stream-copy `transcriptSrc` via `bufio.Reader` (`ReadString('\n')`) + `redact.Text` so 2 MB+ lines never hit scanner limits or load whole transcripts unnecessarily.

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/launch.go tools/docscheck/launch_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck turn launcher, process-group teardown, and artifact writer"
```

---

### Task 9: Verifier Blinding, Clustering, Ranking, and Output Writers

**Files:**
- Create: `tools/docscheck/report.go`
- Create: `tools/docscheck/report_test.go`

**Interfaces:**
- Consumes: `Finding`, `FileLine`, `Verdict`, `VerifierInputItem` (Task 5); `SnapshotFiles`, `QuoteVerdict` (Task 3); `RefusedCall`, `CheckResult` (Task 7); `*Redactor` (Task 6)
- Produces:
  - `const FindingsNoticeLine = "Every persona in this check is fictional, and all of its feedback is synthetic. No real person or real company is described."`
  - `const MaxVerifierBatchSize = 40`
  - `type TurnLens struct { Turn int `json:"turn"`; Lens string `json:"lens"` }`
  - `type TrackedFinding struct { ID string `json:"id"`; Turn int `json:"turn"`; Lens string `json:"lens"`; Finding Finding `json:"finding"`; AlsoRaisedBy []TurnLens `json:"also_raised_by,omitempty"` }`
  - `type UnverifiedItem struct { Tracked TrackedFinding `json:"finding"`; Turns []TurnLens `json:"turns"`; Reason string `json:"reason"` }`
  - `type QuoteFailedItem struct { Turn int `json:"turn"`; Lens string `json:"lens"`; Index int `json:"index"`; Finding Finding `json:"finding"`; Code QuoteVerdict `json:"code"` }`
  - `type BlindedBatches struct { Seed uint64; CanonToBlind, BlindToCanon map[string]string; Batches [][]VerifierInputItem }`
  - `type MergedItem struct { Best TrackedFinding `json:"best"`; Verdict Verdict `json:"verdict"`; Turns []TurnLens `json:"turns"`; TruthEvidence []FileLine `json:"truth_evidence"` }`
  - `type GroupedFindings struct { ActOn []MergedItem `json:"act_on"`; TrueNotUseful []MergedItem `json:"true_not_useful"`; Rejected []MergedItem `json:"rejected"`; NotVerified []UnverifiedItem `json:"not_verified"`; QuoteNotFound []QuoteFailedItem `json:"quote_not_found"` }`
  - `type TurnReport struct { Label string `json:"label"`; Role string `json:"role"`; Turn int `json:"turn"`; Lens string `json:"lens,omitempty"`; Status string `json:"status"`; KnownCost bool `json:"known_cost"`; CostUSD float64 `json:"cost_usd"`; ReadBackModels []string `json:"read_back_models"`; ReadBackEfforts []string `json:"read_back_efforts"`; Checks []CheckResult `json:"checks,omitempty"`; Failure string `json:"failure,omitempty"` }` (`Status` is `"passed"`, `"failed"`, or `"unrun"`)
  - `type RunReport struct { Verified bool `json:"verified"`; Failures []string `json:"failures"`; CLIVersion string `json:"cli_version"`; Page string `json:"page"`; Commit string `json:"commit"`; ResolvedCommit string `json:"resolved_commit"`; Cards []string `json:"cards"`; Goal string `json:"goal"`; MaxUSD float64 `json:"max_usd"`; DirtyTracked bool `json:"dirty_tracked"`; DirtyNote string `json:"dirty_note,omitempty"`; TotalCostUSD float64 `json:"total_cost_usd"`; Turns []TurnReport `json:"turns"`; VerifierRan bool `json:"verifier_ran"`; VerifierSeed uint64 `json:"verifier_seed,omitzero"`; CanonToBlind map[string]string `json:"id_mapping,omitempty"`; Refusals []RefusedCall `json:"refusals"`; TrackedFindings []TrackedFinding `json:"findings,omitempty"`; UnmergedVerdicts map[string]Verdict `json:"unmerged_verdicts,omitempty"`; Groups GroupedFindings `json:"groups"` }`
  - `func BuildVerifierBatches(findings []TrackedFinding, files *SnapshotFiles, seed uint64) BlindedBatches`
  - `func RemapVerdicts(verdicts []Verdict, blindToCanon map[string]string) ([]Verdict, error)` (translates `ID` and allocates fresh `string` copies for `*SameAs` so caller's blinded verdict map is never mutated)
  - `func AssembleReport(findings []TrackedFinding, canonVerdicts map[string]Verdict, unverified []UnverifiedItem, quoteFailed []QuoteFailedItem) GroupedFindings` (clusters only findings present in `canonVerdicts`; never merges unverified findings; populates deduplicated ascending-`Turn` `Turns` on both `MergedItem` and `UnverifiedItem`)
  - `func NextRunDir(outDir, page, shortCommit string, now time.Time) (string, error)` (creates and returns `<out>/<page slug>/<UTC YYYY-MM-DD>-<short commit>-<n>`)
  - `func WriteRunOutputs(runDir string, report RunReport, redact *Redactor) (findingsPath string, stdoutLines [3]string, err error)`

- [ ] **Step 1: Write failing tests in `tools/docscheck/report_test.go`**

Pin these tests:
- `TestBuildVerifierBatches_BlindingGroupingAndReviewFocus3`:
  - Assigns fresh unique random `v-<8-hex>` IDs deterministically from `seed` (calling twice with identical `seed` produces identical IDs and batch order — zero Go map iteration randomness), symmetric `CanonToBlind`/`BlindToCanon`, keeps `{file, line}` groups intact when `<= 40` (including packing boundary `35 + 10` -> 2 batches without splitting the `10`-item group), handles `0` findings cleanly, and builds ±10 line excerpts.
  - **Review Focus #3:** A single `{file, line}` group of `45` findings splits cleanly into a batch of `40` and a batch of `5` (no infinite loop, no batch `> 40`).
- `TestRemapVerdicts`: translates blinded `ID` and `*SameAs` to canonical IDs without mutating original `*SameAs` pointers; rejects unknown blinded ID.
- `TestAssembleReport_ClusteringRankingAndReviewFocus2`:
  - **Review Focus #2:** Transitive multi-hop `same_as` chain `f10 -> f2 -> f1` collapses into one cluster; Turn 2 both naming `f1` in `also_raises` AND reporting `f2` (`same_as: f1`) counts Turn 2 once with `Turns` sorted ascending by `Turn` (`1:plain`, `2:platform`).
  - Best member selected strictly by `Group 1 > Group 2 > Group 3` (pinning a later Group 1 member beating an earlier Group 2 member via `same_as`), then `blocker > risky guess > friction > polish`, then earliest turn, then **numeric** canonical ID (`f2 < f10`, never `"f10" < "f2"`).
  - Group 1 ranks by best member `severity`, distinct-turn count (descending), best member `file`, `line`, turn, numeric canonical ID; deduplicates & sorts `truth_evidence` by `(file, line)`.
  - Group 2 displays Group 1 fields + best member `not_useful_reason`, ranked by `severity`, `file`, `line`, turn, numeric ID (not distinct-turn count).
  - Group 3 displays `file`, `line`, `severity`, `quote`, `claim`, `not_useful_reason`, deduplicated & sorted `truth_evidence` (both non-empty `false` and empty `unverifiable`), and `<turn>:<lens>`, ranked by `severity`, `file`, `line`, turn, numeric ID.
  - Group 4 displays `file`, `line`, `severity`, `quote`, `claim`, `ask`, deduplicated ascending `<turn>:<lens>` (including `also_raises` turns), and unverified reason, ranked by `severity`, `file`, `line`, turn, numeric ID (never merged with `canonVerdicts`).
  - Group 5 displays raw `file`, `line`, `severity`, `quote`, `claim`, `<turn>:<lens>`, and quote failure code (`no-text`, `too-short`, `no-file`, `not-near`), ordered by turn then original finding index.
- `TestNextRunDir_SlugAndReviewFocus5`:
  - `docs/message-systems.md` -> `<out>/docs__message-systems/<UTC YYYY-MM-DD>-<7-char-sha>-1`; `README.md` -> `<out>/README/...`; non-UTC input timestamp converts to UTC date; ignores unrelated sibling folders.
  - **Review Focus #5:** When `-2` and `-10` already exist, returns `-11` (numeric max + 1, not lexicographic `"2"`).
- `TestWriteRunOutputs`:
  - `findings.md` opens with exact `FindingsNoticeLine`, status line, dirty-tree note (when set), per-group counts, total cost, Check 4 refusals (omitted when 0, shown when non-zero), model/effort read-back (both uniform summary and mismatched/`"(missing)"` entries on failed turns, skipping `Status == "unrun"` turns from missing-entry warnings), and all 5 sections.
  - Handles 0-finding / skipped-verifier / failed-turn runs cleanly (empty JSON arrays `[]`, never `null`; `verifier_seed` omitted via `omitzero` when `VerifierRan == false`; failed reviewer turn named in status and recorded in `run.json` while omitted from all 5 groups of `findings.md`).
  - `run.json` decodes cleanly and includes `cli_version`, flags, resolved commit, dirty-tree flag, `turns`, `verifier_seed` (when verifier ran), `id_mapping`, `refusals`, `findings` (`TrackedFindings`), `unmerged_verdicts`, per-turn costs, and `groups`.
  - Redacts full serialized `findings.md`, `run.json`, and `stdoutLines` (covering `Goal`, `Failures`, `CheckResult.Detail`, `DirtyNote`, findings, and refusals).
  - Returns exact 3-line `stdout` summary with `\r`/`\n` collapsed on line 1 (`verified` or `not verified: <failure>`, counts + total cost, path to `findings.md`).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./tools/docscheck -run 'Test(BuildVerifierBatches|RemapVerdicts|AssembleReport|NextRunDir|WriteRunOutputs)'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/report.go`**

Split cleanly into `<15`-branch helpers for `crap` (`groupFindingsByLine`, `packVerifierBatches`, `clusterSameAs`, `compareBestMember`, `sortMergedGroup`, `formatFindingsHeader`, `formatModelEffortSummary`, `formatGroup1`..`formatGroup5`):
- In `BuildVerifierBatches`: gather `{file, line}` groups in deterministic first-seen slice order (never raw Go map iteration!) before shuffling with `rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))`; guard `v-<8-hex>` generation against a `seen` map so collisions are impossible; split any `{file, line}` group `>40` into consecutive chunks of at most 40.
- In `AssembleReport`: cluster `same_as` with union-find over canonical IDs present in `canonVerdicts`; parse integer suffix (`strconv.Atoi(strings.TrimPrefix(id, "f"))`) for numeric tie-breaking; deduplicate and sort `Turns` ascending by `Turn` and `TruthEvidence` by `(File, Line)`.
- In `NextRunDir`: `slug := strings.ReplaceAll(strings.TrimSuffix(page, ".md"), "/", "__")`, format date via `now.UTC().Format("2006-01-02")`, scan matching `<date>-<shortCommit>-<int>` entries numerically, create dir with `os.MkdirAll`.
- In `WriteRunOutputs`: redact the complete rendered `findings.md`, complete marshaled `run.json` (`encoding/json/v2`), and `stdoutLines` (collapsing `\r`/`\n` in line 1).

- [ ] **Step 4: Run tests and floor check**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS`).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/report.go tools/docscheck/report_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add docscheck verifier blinding, clustering, and report writers"
```

---

### Task 10: End-to-End Orchestrator, Signal Handling, and Fake-`claude` Integration Suite

**Files:**
- Create: `tools/docscheck/main.go`
- Create: `tools/docscheck/runner.go`
- Create: `tools/docscheck/runner_test.go`

**Interfaces:**
- Consumes: all exports from Tasks 1–9
- Produces:
  - `func main()` (tiny wrapper: calls `os.Exit(runMain(os.Args[1:], os.Stdout, os.Stderr))`)
  - `func runMain(args []string, stdout, stderr io.Writer) int`
  - `func runWithContext(ctx context.Context, args []string, repoDir string, stdout, stderr io.Writer) int`
  - `func newUUIDv4() (string, error)` (RFC 4122 v4 UUID using `crypto/rand`)

- [ ] **Step 1: Write failing integration tests in `tools/docscheck/runner_test.go`**

Implement `TestMain(m *testing.M)` checking `RPDC_FAKE_CLAUDE=1` before `m.Run()`, driven by a per-test JSON scenario file (`RPDC_FAKE_CLAUDE_SCENARIO`) so the fake `claude` stays tiny (`<15` branches per helper) and never leaks env vars into the parent test process. Install it via a `#!/bin/sh` wrapper (`RPDC_FAKE_CLAUDE=1 exec '<testbin>' "$@"`) in a temp dir first on `PATH` (handling `--version`, stream JSONL, `<HOME>/.claude/projects/<slug>/<session>.jsonl` transcripts with `entry.permissionDecision`, `SIGINT`/sleep, cost anomalies, Check 7 mismatches, `>40` findings, etc.):

Pin these end-to-end integration tests:
- `TestRunner_HappyPathDefaultCards`: full run (`1:plain`, `2:platform`, `3:actions`, `4:security`, verifier batch 1) including a finding with an un-normalised path (`./docs/page.md:10` or `<snap>/docs/page.md`) normalised cleanly into `PriorFindingSummary`, `{file, line}` grouping, verifier `Excerpt`, and `findings.md` -> exit `0`, 3-line `stdout` starting `verified`, `findings.md`, `run.json` (with both `findings` and `unmerged_verdicts`), and `sessions/{reviewer-1-plain,reviewer-2-platform,reviewer-3-actions,reviewer-4-security,verifier-1}/` present; synthetic email absent from every file on disk.
- `TestRunner_CardsNoneAndAgain`: `--cards none` runs only Turn 1 + verifier (exit 0); `--cards again,again,again` runs 4 reviewer turns with identical stdin sliced cleanly via `entries[prevCount:]` and `<turn>:again` labels (exit 0).
- `TestRunner_ZeroFindingsSkipsVerifier`: Turn 1 returns `findings: []` with non-empty `no_findings_reason` (`--cards none`) -> verifier never invoked, no `sessions/verifier-*` dir, exit `0`; also test Turn 1 passing with 0 findings + Turn 2 failing -> verifier skipped AND exit `2` (`verified == false`).
- `TestRunner_MultiBatchVerifierResume`: `>40` quote-passing findings (e.g. `15 + 8 + 8 + 8 + 5 = 44` across 5 turns with `--max-usd 5` or scripted turn costs `<= $0.20` each so default `--max-usd 3` budget allows all turns + 2 verifier batches) triggers 2 verifier batches via `--resume` -> exit `0`, cross-batch `same_as` merged.
- `TestRunner_FailClosedMatrix`: table/subtests proving exit `2` + named failure on `stdout` line 1 + exact Group 4 / Group 5 / omission rules for:
  - Missing section 15 at `--commit` (no LLM turn runs, exit 2, run folder written).
  - Missing transcript (`0` matches from `FindTranscript`) on Turn 2 -> fails Turn 2 Check 0, writes Turn 2 `sessions/` artifacts, charges reported stream delta cost when `stream` has a valid `result` (or full cap when `stream` has no valid `result`), verifies Turn 1 findings, exit 2.
  - Turn 1 fails Check 8 (or >50% quote failures, or no known cost) -> turns `2..n` and verifier do not run, Turn 1 findings omitted from all 5 groups of `findings.md`, unrun turns named.
  - Turn 2 fails Check 2 (or >50% quote failures, or no known cost) -> Turn 3 does not run, Turn 2 findings omitted from all 5 groups (including Group 5) and `also_raises`, Turn 1 findings still verified in Groups 1–3, failed and unrun turns named.
  - Budget reservation trips before Turn 3 (`--max-usd 2.50`, Turn 1 spends `$0.50`, Turn 2 spends `$0.40`: `0.50+1.75=2.25 <= 2.50` so Turn 2 runs, then `0.90+1.75=2.65 > 2.50`) -> Turn 3+ skipped, Turn 1+2 findings still verified using reserved `$1.00`, unrun turns named, exit 2.
  - Verifier batch 1 fails verdict rule (or hits `--max-usd` before batch 2) -> further verifier batches stop, unverified findings land in Group 4 (`Not verified`), never Groups 1–3, exit 2.
  - Check 7 email mismatch (and missing `~/.claude.json`) -> Check 7 fails closed (exit 2) AND every email present in *either* source is redacted across every written file (`findings.md`, `run.json`, `sessions/*`), including earlier sessions if a later session introduces a new mismatched email.
  - `SIGINT`/context cancel during Turn 2 (or during verifier) -> active turn's process group killed, turn charged full cap, verifier immediately skipped (does NOT launch verifier after Turn 2 interruption), passed turns' unverified findings placed in Group 4, lock released, exit 2.
- `TestRunner_DirtyTreeWarningOnStderr`: dirty tracked file at `HEAD` prints warning to `stderr` while `stdout` line 1 remains `verified` (3-line layout intact) and `findings.md`/`run.json` record the dirty-tree note.
- `TestRunner_UsageErrorsExit1`: bad flag / uncommitted `<page>` / lock held -> exit `1`, error on `stderr`, empty `stdout`, no run folder created (exercising `runMain` directly in at least one subtest so `runMain` has `crap` coverage).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./tools/docscheck -run 'TestRunner_'`
Expected: FAIL.

- [ ] **Step 3: Implement `tools/docscheck/main.go` and `tools/docscheck/runner.go`**

- `main.go`: tiny `main()` calling `os.Exit(runMain(os.Args[1:], os.Stdout, os.Stderr))`, with `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`.
- `runner.go`: decompose into `<15`-branch functions (`runPreflightStage`, `runReviewerStage`, `executeReviewerTurn`, `runVerifierStage`, `executeVerifierBatch`, `finishRun`, `newUUIDv4`):
  1. `ParseArgs` -> `ResolvePreflight` -> resolve `os.UserCacheDir()` and `os.UserHomeDir()` (errors -> `stderr` + exit 1) -> `AcquireLock` (errors -> `stderr` + exit 1, no run folder). Defer `lock.Release()`.
  2. Read `configEmail, configErr := ReadConfigEmail(homeDir)` (missing `~/.claude.json` is NOT exit 1; it feeds Check 7 and redaction). Seed `observedEmails` with `configEmail` if non-empty.
  3. Emit `opts.DirtyWarning` to `stderr` if set. Allocate `runDir` via `NextRunDir` (error -> `stderr` + exit 1, no run folder created). Accumulate all failures in `failures []string` (never overwriting earlier failures).
  4. `UnpackSnapshot(ctx, opts.RepoRoot, opts.ResolvedCommit, cacheDir)` + `ExtractSection15` + `OpenSnapshotFiles` (any failure -> record failure, write `not verified` run folder, print 3-line `stdout`, exit 2).
  5. **Reviewer stage** (generate RFC 4122 v4 `reviewerSessionID`):
     - Turn 1 (`label: "1:plain"`, dir `sessions/reviewer-1-plain/`): check `ctx.Err() != nil` before launch; run `executeReviewerTurn` -> `RunTurn` (if `cmd.Start()` itself returns `launchErr != nil`, fail the turn closed with `$0` charged, mark remaining turns `unrun`, skip verifier, exit 2) -> `FindTranscript` (if `findErr != nil`, pass `""` as `transcriptPath` to `BuildTurnRecord` and pass `findErr` into `VerifyTurn` as `recErr`) -> `ExtractSessionEmail` + update `observedEmails` + build `Redactor` -> `VerifyTurn` -> `budget.Charge(sessionID, Turn1CapUSD, tv.KnownCost, tv.SessionTotalUSD)` -> `WriteTurnArtifacts` -> if `tv.Passed`, run `CheckQuote` and check `failed*2 <= total`. Overwrite `f.File = normFile` on quote-passing findings before storing `TrackedFinding` (keeping raw `f.File` on `QuoteFailedItem` for Group 5). Only commit Turn 1's `passedFindings` and `quoteFailed` if BOTH `tv.Passed` AND `failed*2 <= total`; otherwise record failure, mark remaining turns unrun, omit Turn 1 from `findings.md`, and skip Turns `2..n` and Verifier.
     - Turns `2..n` (`label: "<n>:<lens>"`, dir `sessions/reviewer-<n>-<lens>/`): before each turn, check `ctx.Err() != nil` (on interrupt, stop reviewer AND set `interrupted = true` so Verifier is skipped and earlier `passedFindings` go straight to Group 4), then check `budget.CanStartCardTurn()` (if exceeded, record failure naming unrun turns and break to Verifier using reserved `$1.00`); record `prevCount` via `CountJSONLLines`, run `executeReviewerTurn` (if `launchErr != nil`, fail turn closed with `$0` charged, name failed/unrun turns, break to Verifier), charge `budget.Charge(sessionID, LaterTurnCapUSD, ...)`, write redacted artifacts. Overwrite `f.File = normFile` on quote-passing findings; commit `passedFindings`, `quoteFailed`, and `also_raises` ONLY if both `tv.Passed` and `failed*2 <= total`; otherwise record failure, name failed & unrun turns, break to Verifier (unless `tv` was signalled -> `interrupted = true`).
  6. **Verifier stage:**
     - If `interrupted || ctx.Err() != nil`: skip verifier and place all `passedFindings` into `unverified` (Group 4, reason `"stopped by signal"`).
     - Else if `len(passedFindings) == 0`: skip verifier (preserving `verified = len(failures) == 0`, so a failed Turn 2 after 0-finding Turn 1 still exits `2`).
     - Else generate random `seed` (`crypto/rand`) + `verifierSessionID` (`newUUIDv4`), build blinded batches via `BuildVerifierBatches`, maintain `priorBlindVerdicts` (blinded IDs for `DecodeVerifierReply`) separately from `canonVerdicts` (remapped via `RemapVerdicts`). Before each batch (`sessions/verifier-<n>/`): check `ctx.Err() != nil` and `budget.CanStartVerifierBatch()`; record `prevCount`, run `executeVerifierBatch` (on `launchErr != nil`, charge `$0`), update `observedEmails`, charge `budget.Charge(verifierSessionID, VerifierCapUSD, ...)`, write redacted artifacts; on stop/failure/rule break, record failure, halt remaining batches, and place this batch + all remaining unverified batches into `unverified` (Group 4).
  7. If `observedEmails` grew after earlier turns wrote artifacts, run `RedactDirFiles(filepath.Join(runDir, "sessions"), redact)`. Assemble report (`AssembleReport`), populate `RunReport` (including `TrackedFindings: passedFindings` and `UnmergedVerdicts: canonVerdicts`), call `WriteRunOutputs`, print 3-line `stdout`, return `0` if `len(failures) == 0` else `2`.

- [ ] **Step 4: Run full test suite and quality floor**

Run: `go test -race -v ./tools/docscheck`
Run: `go tool floor fix && go tool floor check`
Expected: PASS (`Result: PASS` across `.`, `examples`, and `proofs`, with `tools/docscheck` fully judged under `crap` and zero new suppressions).

- [ ] **Step 5: Commit**

```bash
git add tools/docscheck/main.go tools/docscheck/runner.go tools/docscheck/runner_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Wire docscheck end-to-end runner and fake-claude integration tests"
```

---

### Task 11: Acceptance Runs, Verifier Audit, and Pre-Committed Default-Card Rule (Maintainer Stop)

**Files:**
- Possibly modify (only if §12's pre-committed rule triggers a default change and maintainer confirms after reading raw counts): `tools/docscheck/cli.go`, `tools/docscheck/cli_test.go`, `tools/docscheck/runner_test.go`

**Interfaces:**
- Consumes: built `go run ./tools/docscheck` command (Tasks 1–10)
- Produces: 5 run folders outside the repo (`rollproof-work/docs-check/...`), plus the `K1`–`K10` scoring table, verifier mark audit with source citations, and default-card decision report presented to the maintainer (and if saved as files, stored only under `rollproof-work/docs-check/` outside the repo — never committed inside the repo).

- [ ] **Step 1: STOP GATE — Maintainer approval before spending**

Ask the maintainer's explicit word before running any command under their Claude login (5 runs, estimated `$5`–`$8` at API prices against plan limits; spec §12). Also confirm whether the maintainer wants to merge/rebase `main` (`go1.27.5` / `x/net v0.64.0`) into `docs-check` before running acceptance.

- [ ] **Step 2: Run the 4 acceptance runs on `c6b95b9:docs/message-systems.md`**

Use flags before `<page>` (`spec §3 L85–86`), passing `--goal` set verbatim to the plain brief in `spec §12 L758–768` (stripping markdown `> ` blockquote prefixes and line wraps). Because the brief contains both apostrophes (`team's`, `message's`, `system's`) and backticks (`` `billing.in` ``, etc.), quote safely for both `bash` and `fish` using single-quote splicing (`'Your team'\''s ...'` — never double quotes, which execute backticks in `bash`, and never heredocs, which fail in `fish`):

```sh
go run ./tools/docscheck --commit c6b95b9 --cards <CARDS> --goal 'Your team'\''s system consumes messages from RabbitMQ. It takes JSON messages from the queue `billing.in`, and for each it publishes the same JSON to the queue `billing.out`. A message'\''s id is the string field `invoice` of that JSON. The system'\''s chart is the folder `chart/` of your repository, and its image is `rollproof-example-system:dev` in the container engine. Its values for a test are in `system-values.yaml` in your repository. A second file, `system-values-fault.yaml`, makes your system lose messages when a pod stops. Copy an example for your own system as `docs/message-systems.md` tells you, and reach a run whose verdict is pass. Then make a second run with `system-values-fault.yaml` in the place of `system-values.yaml`. That run must fail.' docs/message-systems.md
```

Run with `<CARDS>` set to:
1. `platform,actions,security`
2. `actions,security,platform`
3. `security,platform,actions`
4. `again,again,again`

**Fail-fast rule:** if any run exits non-`0`, stop immediately before starting remaining runs and report `stdout` line 1 + `sessions/*/checks.json` to the maintainer.
For every completed run:
- confirm exit `0` (`verified`);
- record per-turn costs and total cost (target `$1.00`–`$1.50` per 3-card / 3-later-turn run);
- confirm spec §1's criterion: every finding in `findings.md` Groups 1–3 has a verified verdict in `run.json` (`unmerged_verdicts`) / `sessions/verifier-*/`, and zero findings from Group 4, Group 5, or any failed/unrun turn appear in Groups 1–3;
- verify zero occurrences of the account email anywhere in the written run folder (without printing or writing the raw email).

- [ ] **Step 3: Run the 5th acceptance run at `HEAD` on `docs/first-run.md`**

Run: `go run ./tools/docscheck docs/first-run.md`
Apply the same fail-fast rule and checks (exit `0`, per-turn and total cost against the `$1.00`–`$1.50` target, no unchecked finding in Groups 1–3, zero account email in run folder). Inspect `findings.md` for setup artifacts, any trace of `tools/docscheck` files, or message-system-specific findings leaking from cards — report any leak as a defect to the maintainer before accepting.

- [ ] **Step 4: Score `K1`–`K10`, audit verifier marks, and evaluate §12's exhaustive default-card rule**

- Read individual unmerged per-finding metadata and verdicts from `run.json`'s `findings` + `unmerged_verdicts` (cross-checked against `sessions/verifier-*/reply.json` and `id_mapping`).
- Score each of the 4 `c6b95b9` runs against `K1`–`K10` (spec §12) for turn 1 alone (using turn 1's own unmerged verdicts so a later `same_as` link cannot inflate turn-1 recall) and all turns together, reporting both Group 1 (`Act on these`) and Groups 1–3 recall, alongside the §12 yardsticks (`5.33` / `8 of 10` plain Haiku, `6 of 10` Sonnet) for context, listing every match for the maintainer to check.
- Audit against the snapshot source (recording how random samples were drawn):
  - every `false` mark;
  - every `unverifiable` (including `setup artifact`) mark;
  - up to 10 distinct `true, useful` marks **chosen at random** (all if fewer than 10, deduplicated across runs, checking both `truth` and `useful`);
  - up to 5 distinct `true, not useful` marks **chosen at random** (all if fewer than 5, deduplicated across runs, checking both `truth` and `useful`).
  Verify pass threshold: at most 1 audited `false`+`unverifiable` mark wrong and at most 1 audited `true` mark wrong. **If the verifier audit fails, halt here — do NOT apply §12's default-card rule or run Step 5 — and bring the verifier model choice back to the maintainer.**
- Once the verifier audit passes, compute:
  - `added beyond turn 1` per run (distinct Group 1 `same_as` clusters whose `Turns` set lacks `1:plain`, excluding any cluster joined to any turn-1 finding);
  - pooled `false-finding share` over individual unmerged verified findings per turn (excluding `Quote not found` and `Not verified`; `0/0` passes);
  - the 4-run turn-1 pooled baseline;
  - the outcome of §12's exhaustive 4-case decision table.
  Present the raw counts and decision outcome to the maintainer before changing any default.

- [ ] **Step 5: Apply default `--cards` change if triggered, verify floor, and commit**

Only if the verifier audit passed and the maintainer confirms a change to `DefaultCards` (`again,again,again` or `none`): update `DefaultCards` in `tools/docscheck/cli.go` and its tests (preserving an explicit `--cards platform,actions,security` test in `runner_test.go` so multi-card lens formatting stays covered), run `go tool floor fix && go tool floor check` (`Result: PASS`), and commit.
