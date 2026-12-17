package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestBuildClaudeArgv(t *testing.T) {
	if DefaultTurnTimeout != 20*time.Minute {
		t.Fatalf("DefaultTurnTimeout = %v, want 20m", DefaultTurnTimeout)
	}

	cases := []struct {
		name        string
		spec        TurnSpec
		sessionFlag string
		wantCap     string
	}{
		{
			name: "turn 1 uses session-id and 1.50",
			spec: TurnSpec{
				SessionID:    "11111111-2222-3333-4444-555555555555",
				SystemPrompt: "system prompt text",
				JSONSchema:   `{"type":"object"}`,
				CapUSD:       1.5,
				Resume:       false,
			},
			sessionFlag: "--session-id",
			wantCap:     "1.50",
		},
		{
			name: "resumed turn uses resume and 0.75",
			spec: TurnSpec{
				SessionID:    "11111111-2222-3333-4444-555555555555",
				SystemPrompt: "system prompt text",
				JSONSchema:   `{"type":"object","required":["findings"]}`,
				CapUSD:       0.75,
				Resume:       true,
			},
			sessionFlag: "--resume",
			wantCap:     "0.75",
		},
		{
			name: "verifier turn uses session-id and 1.00",
			spec: TurnSpec{
				SessionID:    "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
				SystemPrompt: "verifier system prompt",
				JSONSchema:   `{"type":"object","required":["verdicts"]}`,
				CapUSD:       1.0,
				Resume:       false,
			},
			sessionFlag: "--session-id",
			wantCap:     "1.00",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildClaudeArgv(tc.spec)
			want := []string{
				"-p",
				"--safe-mode",
				"--restricted",
				"--tools", "Read,Grep,Glob",
				"--strict-mcp-config",
				"--disable-slash-commands",
				"--permission-mode", "dontAsk",
				"--permission-prompts", "none",
				"--system-prompt", tc.spec.SystemPrompt,
				"--model", "claude-sonnet-5-5",
				"--effort", "high",
				tc.sessionFlag, tc.spec.SessionID,
				"--output-format", "stream-json",
				"--verbose",
				"--json-schema", tc.spec.JSONSchema,
				"--max-budget-usd", tc.wantCap,
			}
			if !slices.Equal(got, want) {
				t.Fatalf("BuildClaudeArgv() mismatch:\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

func TestRunTurn_CapturesOutputAndExitCode(t *testing.T) {
	t.Run("missing binary returns start error", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		res, err := RunTurn(context.Background(), TurnSpec{
			SnapRoot:   t.TempDir(),
			SessionID:  "sess-missing",
			JSONSchema: `{}`,
			CapUSD:     1.5,
		})
		if err == nil {
			t.Fatalf("RunTurn() expected start error when claude missing, got nil (res=%+v)", res)
		}
		if res.ExitCode != -1 {
			t.Fatalf("res.ExitCode = %d, want -1 on start error", res.ExitCode)
		}
	})

	t.Run("exit 0 captures >32KB and 2MB single line, stdin, and SnapRoot cwd", func(t *testing.T) {
		snapRoot := t.TempDir()
		canonSnap, err := filepath.EvalSymlinks(snapRoot)
		if err != nil {
			t.Fatalf("EvalSymlinks(%q): %v", snapRoot, err)
		}

		work := t.TempDir()
		stdoutSrc := filepath.Join(work, "stdout.src")
		cwdOut := filepath.Join(work, "cwd.txt")
		stdinOut := filepath.Join(work, "stdin.txt")
		argvOut := filepath.Join(work, "argv.txt")

		// Include >32KB preamble plus a single 2 MiB line to verify unbuffered/unlimited capture.
		line33K := strings.Repeat("a", 33*1024)
		line2MB := strings.Repeat("b", 2*1024*1024)
		wantStdout := line33K + "\n" + line2MB + "\n"
		if err := os.WriteFile(stdoutSrc, []byte(wantStdout), 0o644); err != nil {
			t.Fatalf("write stdoutSrc: %v", err)
		}

		installClaudeLaunchStub(t, `#!/bin/sh
pwd -P > "$TEST_CWD_FILE"
cat > "$TEST_STDIN_FILE"
printf '%s\n' "$@" > "$TEST_ARGV_FILE"
cat "$TEST_STDOUT_FILE"
printf 'stderr-line-1\nstderr-line-2\n' >&2
exit "${TEST_EXIT_CODE:-0}"
`)
		t.Setenv("TEST_CWD_FILE", cwdOut)
		t.Setenv("TEST_STDIN_FILE", stdinOut)
		t.Setenv("TEST_ARGV_FILE", argvOut)
		t.Setenv("TEST_STDOUT_FILE", stdoutSrc)
		t.Setenv("TEST_EXIT_CODE", "0")

		spec := TurnSpec{
			SnapRoot:     snapRoot,
			SessionID:    "sess-ok",
			SystemPrompt: "sys",
			Stdin:        "prompt body\nsecond line\n",
			JSONSchema:   `{"type":"object"}`,
			CapUSD:       1.5,
			Timeout:      10 * time.Second,
		}
		res, err := RunTurn(context.Background(), spec)
		if err != nil {
			t.Fatalf("RunTurn() error = %v", err)
		}
		if res.ExitCode != 0 || res.TimedOut || res.Signalled {
			t.Fatalf("unexpected status: ExitCode=%d TimedOut=%v Signalled=%v", res.ExitCode, res.TimedOut, res.Signalled)
		}
		if !slices.Equal(res.Argv, BuildClaudeArgv(spec)) {
			t.Fatalf("res.Argv = %q, want %q", res.Argv, BuildClaudeArgv(spec))
		}
		if string(res.Stdout) != wantStdout {
			t.Fatalf("len(res.Stdout) = %d, want %d", len(res.Stdout), len(wantStdout))
		}
		if got := string(res.Stderr); got != "stderr-line-1\nstderr-line-2\n" {
			t.Fatalf("res.Stderr = %q, want %q", got, "stderr-line-1\nstderr-line-2\n")
		}

		gotCWD, err := os.ReadFile(cwdOut)
		if err != nil {
			t.Fatalf("read cwdOut: %v", err)
		}
		if strings.TrimSpace(string(gotCWD)) != canonSnap {
			t.Fatalf("stub cwd = %q, want %q", strings.TrimSpace(string(gotCWD)), canonSnap)
		}

		gotStdin, err := os.ReadFile(stdinOut)
		if err != nil {
			t.Fatalf("read stdinOut: %v", err)
		}
		if string(gotStdin) != spec.Stdin {
			t.Fatalf("stub stdin = %q, want %q", string(gotStdin), spec.Stdin)
		}

		gotArgvRaw, err := os.ReadFile(argvOut)
		if err != nil {
			t.Fatalf("read argvOut: %v", err)
		}
		gotArgv := strings.Split(strings.TrimSuffix(string(gotArgvRaw), "\n"), "\n")
		if !slices.Equal(gotArgv, res.Argv) {
			t.Fatalf("stub argv = %q, want %q", gotArgv, res.Argv)
		}
	})

	t.Run("non-zero exit 2 returns err nil with ExitCode 2", func(t *testing.T) {
		work := t.TempDir()
		stdoutSrc := filepath.Join(work, "stdout.src")
		if err := os.WriteFile(stdoutSrc, []byte("partial-out\n"), 0o644); err != nil {
			t.Fatalf("write stdoutSrc: %v", err)
		}
		installClaudeLaunchStub(t, `#!/bin/sh
cat >/dev/null
cat "$TEST_STDOUT_FILE"
printf 'failed-turn\n' >&2
exit 2
`)
		t.Setenv("TEST_STDOUT_FILE", stdoutSrc)

		res, err := RunTurn(context.Background(), TurnSpec{
			SnapRoot:   t.TempDir(),
			SessionID:  "sess-exit2",
			JSONSchema: `{}`,
			CapUSD:     0.75,
			Resume:     true,
		})
		if err != nil {
			t.Fatalf("RunTurn() error = %v, want nil", err)
		}
		if res.ExitCode != 2 || res.TimedOut || res.Signalled {
			t.Fatalf("unexpected status: ExitCode=%d TimedOut=%v Signalled=%v", res.ExitCode, res.TimedOut, res.Signalled)
		}
		if string(res.Stdout) != "partial-out\n" || string(res.Stderr) != "failed-turn\n" {
			t.Fatalf("stdout=%q stderr=%q", string(res.Stdout), string(res.Stderr))
		}
	})

	t.Run("pre-cancelled context prevents start and returns error", func(t *testing.T) {
		installClaudeLaunchStub(t, "#!/bin/sh\nexit 0\n")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		res, err := RunTurn(ctx, TurnSpec{
			SnapRoot:   t.TempDir(),
			SessionID:  "sess-precancel",
			JSONSchema: `{}`,
			CapUSD:     1.5,
		})
		if err == nil {
			t.Fatalf("RunTurn() expected error on pre-cancelled context, got nil (res=%+v)", res)
		}
		if res.ExitCode != -1 {
			t.Fatalf("res.ExitCode = %d, want -1", res.ExitCode)
		}
	})
}

func TestRunTurn_TimeoutAndCancelKillProcessGroup(t *testing.T) {
	stubScript := `#!/bin/sh
cat >/dev/null
trap '' TERM
printf 'stub-ready\n'
(
    trap '' TERM
    printf 'PGID=%s\n' "$$" > "${TEST_READY_FILE}.tmp"
    mv "${TEST_READY_FILE}.tmp" "$TEST_READY_FILE"
    exec sleep 30
) &
grand_pid=$!
wait "$grand_pid"
`

	t.Run("short turn timeout kills process group", func(t *testing.T) {
		readyFile := filepath.Join(t.TempDir(), "ready")
		installClaudeLaunchStub(t, stubScript)
		t.Setenv("TEST_READY_FILE", readyFile)

		type outcome struct {
			res LaunchResult
			err error
		}
		done := make(chan outcome, 1)
		start := time.Now()
		go func() {
			res, err := RunTurn(context.Background(), TurnSpec{
				SnapRoot:   t.TempDir(),
				SessionID:  "sess-timeout",
				JSONSchema: `{}`,
				CapUSD:     1.5,
				Timeout:    600 * time.Millisecond,
			})
			done <- outcome{res: res, err: err}
		}()

		pgid := waitForPGID(t, readyFile, 5*time.Second)
		t.Cleanup(func() { killProcessGroupIfAlive(t, pgid) })

		var out outcome
		select {
		case out = <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("RunTurn did not return promptly after timeout")
		}
		elapsed := time.Since(start)
		if out.err != nil {
			t.Fatalf("RunTurn() error = %v, want nil", out.err)
		}
		if !out.res.TimedOut || out.res.Signalled {
			t.Fatalf("got TimedOut=%v Signalled=%v, want TimedOut=true Signalled=false", out.res.TimedOut, out.res.Signalled)
		}
		if elapsed >= 600*time.Millisecond+3*time.Second {
			t.Fatalf("RunTurn took %v, expected return within WaitDelay after timeout", elapsed)
		}
		if !strings.Contains(string(out.res.Stdout), "stub-ready\n") {
			t.Fatalf("res.Stdout = %q, expected pre-timeout output", string(out.res.Stdout))
		}
		waitForGroupESRCH(t, pgid, 500*time.Millisecond)
	})

	t.Run("parent context cancel kills process group", func(t *testing.T) {
		readyFile := filepath.Join(t.TempDir(), "ready")
		installClaudeLaunchStub(t, stubScript)
		t.Setenv("TEST_READY_FILE", readyFile)

		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)

		type outcome struct {
			res LaunchResult
			err error
		}
		done := make(chan outcome, 1)
		go func() {
			res, err := RunTurn(ctx, TurnSpec{
				SnapRoot:   t.TempDir(),
				SessionID:  "sess-cancel",
				JSONSchema: `{}`,
				CapUSD:     1.5,
				Timeout:    30 * time.Second,
			})
			done <- outcome{res: res, err: err}
		}()

		pgid := waitForPGID(t, readyFile, 5*time.Second)
		t.Cleanup(func() { killProcessGroupIfAlive(t, pgid) })

		cancelAt := time.Now()
		cancel()

		var out outcome
		select {
		case out = <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("RunTurn did not return promptly after parent cancel")
		}
		sinceCancel := time.Since(cancelAt)
		if out.err != nil {
			t.Fatalf("RunTurn() error = %v, want nil", out.err)
		}
		if !out.res.Signalled || out.res.TimedOut {
			t.Fatalf("got Signalled=%v TimedOut=%v, want Signalled=true TimedOut=false", out.res.Signalled, out.res.TimedOut)
		}
		if sinceCancel >= 3*time.Second {
			t.Fatalf("RunTurn took %v after cancel, expected return within WaitDelay", sinceCancel)
		}
		waitForGroupESRCH(t, pgid, 500*time.Millisecond)
	})

	t.Run("SIGTERM-responsive child exits cleanly without waiting full grace", func(t *testing.T) {
		readyFile := filepath.Join(t.TempDir(), "ready")
		installClaudeLaunchStub(t, `#!/bin/sh
cat >/dev/null
printf 'PGID=%s\n' "$$" > "${TEST_READY_FILE}.tmp"
mv "${TEST_READY_FILE}.tmp" "$TEST_READY_FILE"
exec sleep 30
`)
		t.Setenv("TEST_READY_FILE", readyFile)

		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)

		type outcome struct {
			res LaunchResult
			err error
		}
		done := make(chan outcome, 1)
		go func() {
			res, err := RunTurn(ctx, TurnSpec{
				SnapRoot:   t.TempDir(),
				SessionID:  "sess-term-clean",
				JSONSchema: `{}`,
				CapUSD:     1.5,
				Timeout:    30 * time.Second,
			})
			done <- outcome{res: res, err: err}
		}()

		pgid := waitForPGID(t, readyFile, 5*time.Second)
		t.Cleanup(func() { killProcessGroupIfAlive(t, pgid) })

		cancelAt := time.Now()
		cancel()

		var out outcome
		select {
		case out = <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("RunTurn did not return promptly after cancel")
		}
		if out.err != nil {
			t.Fatalf("RunTurn() error = %v, want nil", out.err)
		}
		if !out.res.Signalled || out.res.TimedOut {
			t.Fatalf("got Signalled=%v TimedOut=%v, want true/false", out.res.Signalled, out.res.TimedOut)
		}
		if elapsed := time.Since(cancelAt); elapsed >= 3*time.Second {
			t.Fatalf("RunTurn took %v after SIGTERM cancel, want prompt exit", elapsed)
		}
		waitForGroupESRCH(t, pgid, 500*time.Millisecond)
	})
}

func TestRunTurn_WaitDelayWithOrphanedGrandchild(t *testing.T) {
	readyFile := filepath.Join(t.TempDir(), "ready")
	installClaudeLaunchStub(t, `#!/bin/sh
cat >/dev/null
printf 'PGID=%s\n' "$$" > "${TEST_READY_FILE}.tmp"
mv "${TEST_READY_FILE}.tmp" "$TEST_READY_FILE"
sleep 30 &
printf 'orphan-parent-exited\n'
exit 0
`)
	t.Setenv("TEST_READY_FILE", readyFile)

	start := time.Now()
	res, err := RunTurn(context.Background(), TurnSpec{
		SnapRoot:   t.TempDir(),
		SessionID:  "sess-orphan",
		JSONSchema: `{}`,
		CapUSD:     1.0,
		Timeout:    20 * time.Second,
	})
	elapsed := time.Since(start)

	pgid := waitForPGID(t, readyFile, 2*time.Second)
	t.Cleanup(func() { killProcessGroupIfAlive(t, pgid) })

	if err != nil {
		t.Fatalf("RunTurn() error = %v, want nil", err)
	}
	if res.ExitCode != 0 || res.TimedOut || res.Signalled {
		t.Fatalf("got ExitCode=%d TimedOut=%v Signalled=%v, want 0/false/false", res.ExitCode, res.TimedOut, res.Signalled)
	}
	if string(res.Stdout) != "orphan-parent-exited\n" {
		t.Fatalf("res.Stdout = %q, want %q", string(res.Stdout), "orphan-parent-exited\n")
	}
	if elapsed < 2*time.Second || elapsed >= 10*time.Second {
		t.Fatalf("RunTurn elapsed %v, expected completion around 3s WaitDelay without hanging on sleep 30", elapsed)
	}
}

func TestWriteTurnArtifactsAndRedactDir(t *testing.T) {
	t.Run("writes and redacts all files including 2MB line and 32KB boundary, then RedactDirFiles catches second email", func(t *testing.T) {
		firstEmail := "Dev+Primary@Example.Invalid"
		secondEmail := "Second.User+Tag@Example.Invalid"
		redactor := NewRedactor(firstEmail)

		srcDir := t.TempDir()
		transcriptSrc := filepath.Join(srcDir, "session.jsonl")

		// Build a 2 MiB line with an email straddling the 32 KiB offset (32768).
		prefix32K := strings.Repeat("x", 32*1024-8)
		tail2MB := strings.Repeat("y", 2*1024*1024-len(prefix32K)-len(firstEmail)-len(secondEmail)-32)
		bigLine := `{"msg":"` + prefix32K + firstEmail + ` mid ` + secondEmail + tail2MB + `"}`
		transcriptBody := strings.Join([]string{
			`{"type":"attachment","attachment":{"type":"session_context","context":{"userEmail":"` + firstEmail + `"}}}`,
			bigLine,
			`{"tail":"` + `dev\u002bprimary\u0040example.invalid` + `"}`,
		}, "\n") + "\n"
		if err := os.WriteFile(transcriptSrc, []byte(transcriptBody), 0o600); err != nil {
			t.Fatalf("write transcriptSrc: %v", err)
		}

		turnDir := filepath.Join(t.TempDir(), "sessions", "reviewer-1-plain")
		argv := []string{"-p", "--system-prompt", "for " + firstEmail}
		stdin := "Hello " + firstEmail + " snippet \xff and " + `dev\u002bprimary\u0040example.invalid` + " and " + secondEmail
		stdout := []byte(bigLine + "\n" + `{"result":"ok for ` + firstEmail + `"}` + "\n")
		stderr := []byte("warn: " + firstEmail + "\nlater: " + secondEmail + "\n")
		checks := []CheckResult{
			{Check: "check7", Pass: false, Detail: "saw " + firstEmail + " and " + secondEmail},
		}
		replyRaw := []byte(`{"summary":"reply for ` + firstEmail + ` and ` + secondEmail + `"}` + "\n")

		if err := WriteTurnArtifacts(turnDir, argv, stdin, stdout, stderr, checks, replyRaw, transcriptSrc, redactor); err != nil {
			t.Fatalf("WriteTurnArtifacts() error = %v", err)
		}

		expectedFiles := []string{
			"launch.json",
			"stream.jsonl",
			"stderr.txt",
			"checks.json",
			"reply.json",
			"transcript.jsonl",
		}
		for _, name := range expectedFiles {
			data, err := os.ReadFile(filepath.Join(turnDir, name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			text := string(data)
			lower := strings.ToLower(text)
			if strings.Contains(lower, strings.ToLower(firstEmail)) {
				t.Fatalf("%s leaked raw firstEmail", name)
			}
			if strings.Contains(lower, `dev\u002bprimary\u0040example.invalid`) || strings.Contains(lower, `dev\\u002bprimary\\u0040example.invalid`) {
				t.Fatalf("%s leaked JSON-escaped firstEmail", name)
			}
			if !strings.Contains(text, RedactedEmail) {
				t.Fatalf("%s missing literal %s", name, RedactedEmail)
			}
			if strings.Contains(lower, `\u003c`) || strings.Contains(lower, `\u003e`) {
				t.Fatalf("%s HTML-escaped <account-email>: %q", name, text[:min(len(text), 400)])
			}
		}

		// Verify launch.json and checks.json are valid JSON with expected structure.
		launchRaw, err := os.ReadFile(filepath.Join(turnDir, "launch.json"))
		if err != nil {
			t.Fatalf("read launch.json: %v", err)
		}
		var parsedLaunch struct {
			Argv  []string `json:"argv"`
			Stdin string   `json:"stdin"`
		}
		if err := json.Unmarshal(launchRaw, &parsedLaunch); err != nil {
			t.Fatalf("launch.json invalid JSON: %v\n%s", err, string(launchRaw))
		}
		if len(parsedLaunch.Argv) != 3 || !strings.Contains(parsedLaunch.Argv[2], RedactedEmail) {
			t.Fatalf("parsedLaunch.Argv = %q, expected redacted prompt", parsedLaunch.Argv)
		}
		if !strings.Contains(parsedLaunch.Stdin, RedactedEmail) {
			t.Fatalf("parsedLaunch.Stdin = %q, expected %s", parsedLaunch.Stdin, RedactedEmail)
		}

		checksRaw, err := os.ReadFile(filepath.Join(turnDir, "checks.json"))
		if err != nil {
			t.Fatalf("read checks.json: %v", err)
		}
		var parsedChecks []CheckResult
		if err := json.Unmarshal(checksRaw, &parsedChecks); err != nil {
			t.Fatalf("checks.json invalid JSON: %v\n%s", err, string(checksRaw))
		}
		if len(parsedChecks) != 1 || parsedChecks[0].Check != "check7" || !strings.Contains(parsedChecks[0].Detail, RedactedEmail) {
			t.Fatalf("parsedChecks = %+v", parsedChecks)
		}

		// Verify 2 MiB transcript line survived intact with redaction at 32 KiB boundary.
		transcriptOut, err := os.ReadFile(filepath.Join(turnDir, "transcript.jsonl"))
		if err != nil {
			t.Fatalf("read transcript.jsonl: %v", err)
		}
		lines := strings.Split(strings.TrimSuffix(string(transcriptOut), "\n"), "\n")
		if len(lines) != 3 || len(lines[1]) < 2*1024*1024-100 {
			t.Fatalf("transcript lines = %d, big line len = %d", len(lines), len(lines[1]))
		}

		// Add a sibling findings.md (with 0600 mode), a clean file, and an external symlink target.
		runDir := filepath.Dir(filepath.Dir(turnDir))
		findingsPath := filepath.Join(runDir, "findings.md")
		if err := os.WriteFile(findingsPath, []byte("Summary mentioning "+secondEmail+"\n"), 0o600); err != nil {
			t.Fatalf("write findings.md: %v", err)
		}
		cleanPath := filepath.Join(runDir, "clean.txt")
		if err := os.WriteFile(cleanPath, []byte("no emails here\n"), 0o644); err != nil {
			t.Fatalf("write clean.txt: %v", err)
		}
		outsideTarget := filepath.Join(t.TempDir(), "outside.txt")
		if err := os.WriteFile(outsideTarget, []byte("outside "+secondEmail+"\n"), 0o644); err != nil {
			t.Fatalf("write outsideTarget: %v", err)
		}
		if err := os.Symlink(outsideTarget, filepath.Join(runDir, "link.txt")); err != nil {
			t.Fatalf("symlink: %v", err)
		}

		bothRedactor := NewRedactor(firstEmail, secondEmail)
		if err := RedactDirFiles(runDir, bothRedactor); err != nil {
			t.Fatalf("RedactDirFiles() error = %v", err)
		}

		findingsInfo, err := os.Stat(findingsPath)
		if err != nil {
			t.Fatalf("stat findings.md: %v", err)
		}
		if findingsInfo.Mode().Perm() != 0o600 {
			t.Fatalf("findings.md mode = %v, want 0600 preserved", findingsInfo.Mode().Perm())
		}
		outsideAfter, err := os.ReadFile(outsideTarget)
		if err != nil {
			t.Fatalf("read outsideTarget: %v", err)
		}
		if !strings.Contains(string(outsideAfter), secondEmail) {
			t.Fatalf("RedactDirFiles followed symlink and modified external file")
		}

		for _, rel := range append(expectedFiles, "../../findings.md", "../../clean.txt") {
			data, err := os.ReadFile(filepath.Join(turnDir, rel))
			if err != nil {
				t.Fatalf("re-read %s: %v", rel, err)
			}
			lower := strings.ToLower(string(data))
			if strings.Contains(lower, strings.ToLower(firstEmail)) || strings.Contains(lower, strings.ToLower(secondEmail)) {
				t.Fatalf("%s leaked email after RedactDirFiles", rel)
			}
			if strings.Contains(lower, `\u003c`) || strings.Contains(lower, `\u003e`) {
				t.Fatalf("%s HTML-escaped placeholder after RedactDirFiles", rel)
			}
		}
	})

	t.Run("omits optional reply.json and transcript.jsonl when empty or absent", func(t *testing.T) {
		turnDir := filepath.Join(t.TempDir(), "verifier-1")
		if err := WriteTurnArtifacts(turnDir, nil, "stdin", nil, nil, nil, []byte("   \n"), "", nil); err != nil {
			t.Fatalf("WriteTurnArtifacts() error = %v", err)
		}
		for _, required := range []string{"launch.json", "stream.jsonl", "stderr.txt", "checks.json"} {
			if _, err := os.Stat(filepath.Join(turnDir, required)); err != nil {
				t.Fatalf("expected %s to exist: %v", required, err)
			}
		}
		for _, optional := range []string{"reply.json", "transcript.jsonl"} {
			if _, err := os.Stat(filepath.Join(turnDir, optional)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("expected %s to be omitted, got err=%v", optional, err)
			}
		}
	})

	t.Run("errors on empty dir, missing transcriptSrc, or bad RedactDirFiles dir", func(t *testing.T) {
		if err := WriteTurnArtifacts("", nil, "", nil, nil, nil, nil, "", nil); err == nil {
			t.Fatal("expected error for empty dir, got nil")
		}
		turnDir := t.TempDir()
		if err := WriteTurnArtifacts(turnDir, nil, "", nil, nil, nil, nil, filepath.Join(t.TempDir(), "missing.jsonl"), nil); err == nil {
			t.Fatal("expected error for missing transcriptSrc, got nil")
		}
		if err := RedactDirFiles("", NewRedactor("a@example.invalid")); err == nil {
			t.Fatal("expected error for empty dir, got nil")
		}
		if err := RedactDirFiles(filepath.Join(t.TempDir(), "no-such-dir"), NewRedactor("a@example.invalid")); err == nil {
			t.Fatal("expected error for missing dir, got nil")
		}
		notDir := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(notDir, []byte("hi"), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if err := RedactDirFiles(notDir, NewRedactor("a@example.invalid")); err == nil {
			t.Fatal("expected error when RedactDirFiles path is a file, got nil")
		}
		if err := RedactDirFiles(turnDir, nil); err != nil {
			t.Fatalf("RedactDirFiles with nil redactor returned unexpected error: %v", err)
		}
	})
}

func installClaudeLaunchStub(t *testing.T, script string) {
	t.Helper()
	binDir := t.TempDir()
	stubPath := filepath.Join(binDir, "claude")
	if err := os.WriteFile(stubPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write claude stub: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func waitForPGID(t *testing.T, readyFile string, timeout time.Duration) int {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(readyFile)
		if err == nil {
			line := strings.TrimSpace(string(data))
			if raw, ok := strings.CutPrefix(line, "PGID="); ok {
				if pgid, convErr := strconv.Atoi(raw); convErr == nil && pgid > 0 {
					return pgid
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for PGID in %s", timeout, readyFile)
	return 0
}

func waitForGroupESRCH(t *testing.T, pgid int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("process group %d still alive after %v", pgid, timeout)
}

func killProcessGroupIfAlive(t *testing.T, pgid int) {
	t.Helper()
	if pgid <= 0 {
		return
	}
	if err := syscall.Kill(-pgid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		t.Errorf("cleanup kill(-%d, SIGKILL): %v", pgid, err)
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
