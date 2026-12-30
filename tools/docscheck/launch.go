package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// DefaultTurnTimeout is the maximum duration allowed for a single Claude CLI turn.
	DefaultTurnTimeout = 20 * time.Minute

	processGroupGrace = 200 * time.Millisecond
	processGroupPoll  = 10 * time.Millisecond
	turnWaitDelay     = 3 * time.Second
)

// TurnSpec describes the command configuration and input for one Claude CLI turn.
type TurnSpec struct {
	SnapRoot     string
	SessionID    string
	SystemPrompt string
	Stdin        string
	JSONSchema   string
	CapUSD       float64
	Resume       bool
	Timeout      time.Duration
}

// LaunchResult holds the invocation arguments, exit status, and captured streams of one turn.
type LaunchResult struct {
	Argv      []string
	ExitCode  int
	TimedOut  bool
	Signalled bool
	Stdout    []byte
	Stderr    []byte
}

type launchArtifact struct {
	Argv  []string `json:"argv"`
	Stdin string   `json:"stdin"`
}

// BuildClaudeArgv returns the pinned Claude CLI arguments for spec in exact flag order.
func BuildClaudeArgv(spec TurnSpec) []string {
	sessionFlag := "--session-id"
	if spec.Resume {
		sessionFlag = "--resume"
	}
	return []string{
		"-p",
		"--safe-mode",
		"--restricted",
		"--tools", "Read,Grep,Glob",
		"--strict-mcp-config",
		"--disable-slash-commands",
		"--permission-mode", "dontAsk",
		"--permission-prompts", "none",
		"--system-prompt", spec.SystemPrompt,
		"--model", ExpectedModel,
		"--effort", ExpectedEffort,
		sessionFlag, spec.SessionID,
		"--output-format", "stream-json",
		"--verbose",
		"--json-schema", spec.JSONSchema,
		"--max-budget-usd", strconv.FormatFloat(spec.CapUSD, 'f', 2, 64),
	}
}

// RunTurn runs one Claude CLI turn in its own process group with timeout and signal teardown.
// Once the child process starts, RunTurn returns err == nil with captured output and exit status.
func RunTurn(ctx context.Context, spec TurnSpec) (LaunchResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := spec.Timeout
	if timeout <= 0 {
		timeout = DefaultTurnTimeout
	}
	turnCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	argv := BuildClaudeArgv(spec)
	var stdoutBuf, stderrBuf bytes.Buffer

	cmd := exec.CommandContext(turnCtx, "claude", argv...)
	cmd.Dir = spec.SnapRoot
	cmd.Stdin = strings.NewReader(spec.Stdin)
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = turnWaitDelay
	cmd.Cancel = func() error {
		return cancelProcessGroup(cmd)
	}

	if err := cmd.Start(); err != nil {
		return LaunchResult{Argv: argv, ExitCode: -1}, err
	}

	_ = cmd.Wait()
	exitCode, timedOut, signalled := classifyExit(cmd, ctx, turnCtx)
	return LaunchResult{
		Argv:      argv,
		ExitCode:  exitCode,
		TimedOut:  timedOut,
		Signalled: signalled,
		Stdout:    stdoutBuf.Bytes(),
		Stderr:    stderrBuf.Bytes(),
	}, nil
}

func cancelProcessGroup(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil || cmd.Process.Pid <= 0 {
		return os.ErrProcessDone
	}
	pid := cmd.Process.Pid
	if err := syscall.Kill(-pid, syscall.SIGTERM); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}

	deadline := time.Now().Add(processGroupGrace)
	for {
		if err := syscall.Kill(-pid, 0); errors.Is(err, syscall.ESRCH) {
			return nil
		}
		if !time.Now().Before(deadline) {
			break
		}
		time.Sleep(processGroupPoll)
	}

	if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

func classifyExit(cmd *exec.Cmd, ctx, turnCtx context.Context) (exitCode int, timedOut, signalled bool) {
	exitCode = -1
	if cmd != nil && cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	}
	signalled = ctx.Err() != nil
	timedOut = !signalled && turnCtx.Err() != nil
	return exitCode, timedOut, signalled
}

// WriteTurnArtifacts writes redacted per-turn files to dir, omitting reply.json and transcript.jsonl when empty or absent.
func WriteTurnArtifacts(
	dir string,
	argv []string,
	stdin string,
	stdout, stderr []byte,
	checks []CheckResult,
	replyRaw []byte,
	transcriptSrc string,
	redact *Redactor,
) error {
	if strings.TrimSpace(dir) == "" {
		return errors.New("turn artifact directory must not be empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create turn directory %q: %w", dir, err)
	}

	if argv == nil {
		argv = []string{}
	}
	if err := writeRedactedJSON(filepath.Join(dir, "launch.json"), launchArtifact{Argv: argv, Stdin: stdin}, redact); err != nil {
		return err
	}
	if err := writeRedactedLines(filepath.Join(dir, "stream.jsonl"), stdout, redact); err != nil {
		return err
	}
	if err := writeRedactedLines(filepath.Join(dir, "stderr.txt"), stderr, redact); err != nil {
		return err
	}
	if checks == nil {
		checks = []CheckResult{}
	}
	if err := writeRedactedJSON(filepath.Join(dir, "checks.json"), checks, redact); err != nil {
		return err
	}
	if len(bytes.TrimSpace(replyRaw)) > 0 {
		if err := writeRedactedLines(filepath.Join(dir, "reply.json"), replyRaw, redact); err != nil {
			return err
		}
	}
	if strings.TrimSpace(transcriptSrc) != "" {
		if err := copyRedactedFile(filepath.Join(dir, "transcript.jsonl"), transcriptSrc, redact); err != nil {
			return err
		}
	}
	return nil
}

func writeRedactedJSON(path string, v any, redact *Redactor) error {
	data, err := json.Marshal(v, jsontext.AllowInvalidUTF8(true), jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("marshal %s: %w", filepath.Base(path), err)
	}
	redacted := redact.Text(string(data)) + "\n"
	if err := os.WriteFile(path, []byte(redacted), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func writeRedactedLines(dstPath string, data []byte, redact *Redactor) error {
	return writeRedactedFromReader(dstPath, 0o644, bytes.NewReader(data), redact)
}

func copyRedactedFile(dstPath, srcPath string, redact *Redactor) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open transcript %q: %w", srcPath, err)
	}
	defer func() { _ = src.Close() }()
	return writeRedactedFromReader(dstPath, 0o644, src, redact)
}

func writeRedactedFromReader(dstPath string, mode fs.FileMode, src io.Reader, redact *Redactor) error {
	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("create %s: %w", dstPath, err)
	}
	bw := bufio.NewWriter(dst)
	_, copyErr := copyRedactedLines(bw, src, redact)
	flushErr := bw.Flush()
	closeErr := dst.Close()
	if err := errors.Join(copyErr, flushErr, closeErr); err != nil {
		return fmt.Errorf("write %s: %w", dstPath, err)
	}
	return nil
}

func copyRedactedLines(dst io.Writer, src io.Reader, redact *Redactor) (changed bool, err error) {
	br := bufio.NewReader(src)
	for {
		line, readErr := br.ReadString('\n')
		if len(line) > 0 {
			out := redact.Text(line)
			if out != line {
				changed = true
			}
			if _, wErr := io.WriteString(dst, out); wErr != nil {
				return changed, wErr
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return changed, nil
			}
			return changed, readErr
		}
	}
}

// RedactDirFiles re-redacts every regular file under dir line-by-line using redact.
func RedactDirFiles(dir string, redact *Redactor) error {
	if strings.TrimSpace(dir) == "" {
		return errors.New("redaction directory must not be empty")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("stat %q: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", dir)
	}
	if redact == nil || redact.re == nil {
		return nil
	}

	var files []string
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		files = append(files, path)
		return nil
	}); err != nil {
		return fmt.Errorf("walk %q: %w", dir, err)
	}

	for _, path := range files {
		if err := redactFileInPlace(path, redact); err != nil {
			return err
		}
	}
	return nil
}

func redactFileInPlace(path string, redact *Redactor) error {
	src, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	info, statErr := src.Stat()
	if statErr != nil {
		_ = src.Close()
		return fmt.Errorf("stat %s: %w", path, statErr)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".docscheck-redact-*")
	if err != nil {
		_ = src.Close()
		return fmt.Errorf("create temp for %s: %w", path, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	bw := bufio.NewWriter(tmp)
	changed, copyErr := copyRedactedLines(bw, src, redact)
	srcErr := src.Close()
	flushErr := bw.Flush()
	chmodErr := tmp.Chmod(info.Mode().Perm())
	closeErr := tmp.Close()

	if err := errors.Join(copyErr, srcErr, flushErr, chmodErr, closeErr); err != nil {
		return fmt.Errorf("re-redact %s: %w", path, err)
	}
	if !changed {
		return nil
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	cleanup = false
	return nil
}
