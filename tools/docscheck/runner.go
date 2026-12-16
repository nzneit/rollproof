package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type runEnv struct {
	opts     Options
	cacheDir string
	homeDir  string
	runDir   string
	lock     *Lock
}

type emailTracker struct {
	configEmail    string
	configErr      error
	observed       []string
	seen           map[string]bool
	wroteArtifacts bool
	grewAfterWrite bool
}

type plannedReviewerTurn struct {
	turn        int
	lens        string
	label       string
	capUSD      float64
	resume      bool
	maxFindings int
}

type turnRequest struct {
	label           string
	role            string
	turn            int
	lens            string
	dir             string
	spec            TurnSpec
	prevCount       int
	isResume        bool
	prevSessionCost float64
	validate        func(raw []byte) ([]byte, error)
}

type turnOutcome struct {
	passed         bool
	signalled      bool
	transcriptPath string
	report         TurnReport
	refused        []RefusedCall
	artifactErr    error
}

type runContext struct {
	env            runEnv
	emails         *emailTracker
	budget         *Budget
	snapRoot       string
	snapFiles      *SnapshotFiles
	section15      string
	passedFindings []TrackedFinding
	findingIdx     map[string]int
	quoteFailed    []QuoteFailedItem
	unverified     []UnverifiedItem
	canonVerdicts  map[string]Verdict
	nextCanonNum   int
	turns          []TurnReport
	refusals       []RefusedCall
	failures       []string
	interrupted    bool
	signalRecorded bool
	verifierRan    bool
	verifierSeed   uint64
	canonToBlind   map[string]string
}

func runMain(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runWithContext(ctx, args, ".", stdout, stderr)
}

func runWithContext(ctx context.Context, args []string, repoDir string, stdout, stderr io.Writer) int {
	ctx, stdout, stderr = normaliseRunIO(ctx, stdout, stderr)
	env, err := prepareRunEnvironment(ctx, args, repoDir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = env.lock.Release() }()

	if env.opts.DirtyWarning != "" {
		_, _ = fmt.Fprintln(stderr, env.opts.DirtyWarning)
	}

	rc := newRunContext(env)
	snapRoot, snapFiles, section15, err := prepareSnapshotAndLimits(ctx, env.opts, env.cacheDir)
	if err != nil {
		rc.failures = append(rc.failures, err.Error())
		return finishRun(ctx, rc, stdout, stderr)
	}
	rc.snapRoot = snapRoot
	rc.snapFiles = snapFiles
	rc.section15 = section15

	runReviewerStage(ctx, rc)
	runVerifierStage(ctx, rc)
	return finishRun(ctx, rc, stdout, stderr)
}

func normaliseRunIO(ctx context.Context, stdout, stderr io.Writer) (context.Context, io.Writer, io.Writer) {
	if ctx == nil {
		ctx = context.Background()
	}
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	return ctx, stdout, stderr
}

func prepareRunEnvironment(ctx context.Context, args []string, repoDir string) (runEnv, error) {
	opts, err := ParseArgs(args, KnownCards)
	if err != nil {
		return runEnv{}, err
	}
	opts, err = ResolvePreflight(ctx, opts, repoDir)
	if err != nil {
		return runEnv{}, err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return runEnv{}, &UsageError{Msg: fmt.Sprintf("resolve user cache directory: %v", err)}
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return runEnv{}, &UsageError{Msg: fmt.Sprintf("resolve user home directory: %v", err)}
	}
	lock, err := AcquireLock(cacheDir)
	if err != nil {
		return runEnv{}, err
	}
	runDir, err := NextRunDir(opts.OutDir, opts.Page, shortSHA(opts.ResolvedCommit), time.Now().UTC())
	if err != nil {
		_ = lock.Release()
		return runEnv{}, err
	}
	return runEnv{
		opts:     opts,
		cacheDir: cacheDir,
		homeDir:  homeDir,
		runDir:   runDir,
		lock:     lock,
	}, nil
}

func prepareSnapshotAndLimits(ctx context.Context, opts Options, cacheDir string) (string, *SnapshotFiles, string, error) {
	snapRoot, err := UnpackSnapshot(ctx, opts.RepoRoot, opts.ResolvedCommit, cacheDir)
	if err != nil {
		return "", nil, "", fmt.Errorf("unpack snapshot: %w", err)
	}
	section15, err := ExtractSection15(ctx, opts.RepoRoot, opts.ResolvedCommit)
	if err != nil {
		return "", nil, "", fmt.Errorf("extract section 15: %w", err)
	}
	snapFiles, err := OpenSnapshotFiles(snapRoot)
	if err != nil {
		return "", nil, "", fmt.Errorf("open snapshot files: %w", err)
	}
	return snapRoot, snapFiles, section15, nil
}

func newRunContext(env runEnv) *runContext {
	return &runContext{
		env:          env,
		emails:       newEmailTracker(env.homeDir),
		budget:       NewBudget(env.opts.MaxUSD),
		findingIdx:   make(map[string]int),
		nextCanonNum: 1,
	}
}

func newEmailTracker(homeDir string) *emailTracker {
	cfgEmail, cfgErr := ReadConfigEmail(homeDir)
	et := &emailTracker{
		configEmail: cfgEmail,
		configErr:   cfgErr,
		seen:        make(map[string]bool),
	}
	if cfgEmail != "" {
		et.observe(cfgEmail)
	}
	return et
}

func (e *emailTracker) observe(emails ...string) {
	for _, raw := range emails {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if e.seen[key] {
			continue
		}
		e.seen[key] = true
		e.observed = append(e.observed, trimmed)
		if e.wroteArtifacts {
			e.grewAfterWrite = true
		}
	}
}

func (e *emailTracker) markArtifactsWritten() {
	e.wroteArtifacts = true
}

func (e *emailTracker) redactor() *Redactor {
	return NewRedactor(e.observed...)
}

func (e *emailTracker) evaluate(rec TurnRecord) EmailSources {
	sessEmail, sessObserved, sessErr := ExtractSessionEmail(rec.AllEntries)
	e.observe(sessObserved...)
	e.observe(sessEmail)

	sources := CompareEmailSources(e.configEmail, e.configErr, sessEmail, sessObserved, sessErr)
	sources.AllObserved = append([]string(nil), e.observed...)
	return sources
}

func buildReviewerPlan(cards []string) []plannedReviewerTurn {
	plan := make([]plannedReviewerTurn, 0, 1+len(cards))
	plan = append(plan, plannedReviewerTurn{
		turn:        1,
		lens:        "plain",
		label:       "reviewer-1-plain",
		capUSD:      Turn1CapUSD,
		resume:      false,
		maxFindings: turn1MaxFindings,
	})
	for i, card := range cards {
		turnNum := i + 2
		plan = append(plan, plannedReviewerTurn{
			turn:        turnNum,
			lens:        card,
			label:       fmt.Sprintf("reviewer-%d-%s", turnNum, card),
			capUSD:      LaterTurnCapUSD,
			resume:      true,
			maxFindings: laterMaxFindings,
		})
	}
	return plan
}

func runReviewerStage(ctx context.Context, rc *runContext) {
	plan := buildReviewerPlan(rc.env.opts.Cards)
	sessionID, err := newUUIDv4()
	if err != nil {
		abortUnrunReviewerTurns(rc, plan, fmt.Sprintf("generate reviewer session ID: %v", err), false)
		return
	}

	transcriptPath := ""
	for i, pt := range plan {
		if reason, stop, interrupted := checkReviewerPreLaunch(ctx, rc, pt, transcriptPath); stop {
			abortUnrunReviewerTurns(rc, plan[i:], reason, interrupted)
			return
		}
		prevCount := 0
		if pt.resume {
			prevCount, err = CountJSONLLines(transcriptPath)
			if err != nil {
				abortUnrunReviewerTurns(rc, plan[i:], fmt.Sprintf("count transcript before %s: %v", pt.label, err), false)
				return
			}
		}
		nextTranscript, keepGoing := runSingleReviewerTurn(ctx, rc, pt, plan[i+1:], sessionID, prevCount)
		if !keepGoing {
			return
		}
		transcriptPath = nextTranscript
	}
}

func checkReviewerPreLaunch(ctx context.Context, rc *runContext, pt plannedReviewerTurn, transcriptPath string) (string, bool, bool) {
	if ctx.Err() != nil {
		return fmt.Sprintf("stopped by signal before %s", pt.label), true, true
	}
	if pt.resume && !rc.budget.CanStartCardTurn() {
		return fmt.Sprintf("budget limit reached before %s", pt.label), true, false
	}
	if pt.resume && transcriptPath == "" {
		return fmt.Sprintf("missing transcript before %s", pt.label), true, false
	}
	return "", false, false
}

func runSingleReviewerTurn(
	ctx context.Context,
	rc *runContext,
	pt plannedReviewerTurn,
	remaining []plannedReviewerTurn,
	sessionID string,
	prevCount int,
) (string, bool) {
	stdin, err := buildReviewerTurnStdin(pt, rc.env.opts, rc.passedFindings)
	if err != nil {
		abortUnrunReviewerTurns(rc, append([]plannedReviewerTurn{pt}, remaining...), err.Error(), false)
		return "", false
	}

	out, reply, hasReply := executeReviewerTurn(ctx, rc, pt, sessionID, prevCount, stdin)
	if out.signalled {
		rc.interrupted = true
	}
	if !out.passed {
		if out.signalled {
			rc.signalRecorded = true
		}
		rc.turns = append(rc.turns, out.report)
		recordReviewerTurnFailure(rc, out.report.Label, out.report.Failure, remaining)
		return "", false
	}
	if !hasReply {
		out.report.Status = "failed"
		out.report.Failure = "missing decoded reviewer reply"
		rc.turns = append(rc.turns, out.report)
		recordReviewerTurnFailure(rc, out.report.Label, out.report.Failure, remaining)
		return "", false
	}
	return applyReviewerQuotesAndCommit(rc, pt, remaining, out, reply)
}

func applyReviewerQuotesAndCommit(
	rc *runContext,
	pt plannedReviewerTurn,
	remaining []plannedReviewerTurn,
	out turnOutcome,
	reply ReviewerReply,
) (string, bool) {
	turnPassed, turnFailed := evaluateTurnQuotes(rc.snapFiles, pt.turn, pt.lens, reply.Findings)
	if len(turnFailed)*2 > len(reply.Findings) {
		out.report.Status = "failed"
		out.report.Failure = fmt.Sprintf("too many quote failures (%d of %d)", len(turnFailed), len(reply.Findings))
		rc.turns = append(rc.turns, out.report)
		recordReviewerTurnFailure(rc, pt.label, out.report.Failure, remaining)
		return "", false
	}

	commitReviewerTurn(rc, pt, reply.AlsoRaises, turnPassed, turnFailed)
	rc.turns = append(rc.turns, out.report)
	return out.transcriptPath, true
}

func executeReviewerTurn(
	ctx context.Context,
	rc *runContext,
	pt plannedReviewerTurn,
	sessionID string,
	prevCount int,
	stdin string,
) (turnOutcome, ReviewerReply, bool) {
	allowed := allowedFindingIDSet(rc.passedFindings)
	var decoded ReviewerReply
	hasReply := false

	req := turnRequest{
		label:           pt.label,
		role:            "reviewer",
		turn:            pt.turn,
		lens:            pt.lens,
		dir:             filepath.Join(rc.env.runDir, "sessions", pt.label),
		prevCount:       prevCount,
		isResume:        pt.resume,
		prevSessionCost: rc.budget.SessionTotal(sessionID),
		spec: TurnSpec{
			SnapRoot:     rc.snapRoot,
			SessionID:    sessionID,
			SystemPrompt: ReviewerSystemPrompt(),
			Stdin:        stdin,
			JSONSchema:   ReviewerJSONSchema(pt.maxFindings),
			CapUSD:       pt.capUSD,
			Resume:       pt.resume,
			Timeout:      DefaultTurnTimeout,
		},
		validate: func(raw []byte) ([]byte, error) {
			r, err := DecodeReviewerReply(raw, pt.turn, allowed)
			if err != nil {
				return nil, err
			}
			decoded = r
			hasReply = true
			return marshalPrettyReply(r)
		},
	}

	out := executeTurn(ctx, rc, req)
	return out, decoded, hasReply
}

func buildReviewerTurnStdin(pt plannedReviewerTurn, opts Options, passed []TrackedFinding) (string, error) {
	if pt.turn == 1 {
		return ReviewerTurn1Stdin(opts.Page, opts.Goal), nil
	}
	prior := make([]PriorFindingSummary, 0, len(passed))
	for _, tf := range passed {
		prior = append(prior, PriorFindingSummary{
			ID:    tf.ID,
			File:  tf.Finding.File,
			Line:  tf.Finding.Line,
			Claim: tf.Finding.Claim,
		})
	}
	if pt.lens == "again" {
		return ReviewerAgainStdin(opts.Goal, prior), nil
	}
	card, err := LoadCard(pt.lens)
	if err != nil {
		return "", fmt.Errorf("load card %q: %w", pt.lens, err)
	}
	return ReviewerCardStdin(card, opts.Goal, prior), nil
}

func evaluateTurnQuotes(files *SnapshotFiles, turn int, lens string, findings []Finding) ([]TrackedFinding, []QuoteFailedItem) {
	var passed []TrackedFinding
	var failed []QuoteFailedItem
	for i, f := range findings {
		verdict, normFile := files.CheckQuote(f.File, f.Line, f.Quote)
		if verdict == QuoteFound {
			cleaned := f
			cleaned.File = normFile
			passed = append(passed, TrackedFinding{
				Turn:    turn,
				Lens:    lens,
				Finding: cleaned,
			})
			continue
		}
		failed = append(failed, QuoteFailedItem{
			Turn:    turn,
			Lens:    lens,
			Index:   i,
			Finding: f,
			Code:    verdict,
		})
	}
	return passed, failed
}

func commitReviewerTurn(
	rc *runContext,
	pt plannedReviewerTurn,
	alsoRaises []string,
	turnPassed []TrackedFinding,
	turnFailed []QuoteFailedItem,
) {
	for _, id := range alsoRaises {
		idx := rc.findingIdx[id]
		rc.passedFindings[idx].AlsoRaisedBy = append(rc.passedFindings[idx].AlsoRaisedBy, TurnLens{
			Turn: pt.turn,
			Lens: pt.lens,
		})
	}
	for _, tf := range turnPassed {
		tf.ID = fmt.Sprintf("f%d", rc.nextCanonNum)
		rc.nextCanonNum++
		rc.findingIdx[tf.ID] = len(rc.passedFindings)
		rc.passedFindings = append(rc.passedFindings, tf)
	}
	rc.quoteFailed = append(rc.quoteFailed, turnFailed...)
}

func abortUnrunReviewerTurns(rc *runContext, unrun []plannedReviewerTurn, reason string, interrupted bool) {
	if interrupted {
		rc.interrupted = true
		rc.signalRecorded = true
	}
	names := make([]string, 0, len(unrun))
	for _, pt := range unrun {
		names = append(names, pt.label)
		rc.turns = append(rc.turns, TurnReport{
			Label:  pt.label,
			Role:   "reviewer",
			Turn:   pt.turn,
			Lens:   pt.lens,
			Status: "unrun",
		})
	}
	msg := reason
	if len(names) > 0 {
		msg = fmt.Sprintf("%s (unrun turns: %s)", reason, strings.Join(names, ", "))
	}
	rc.failures = append(rc.failures, msg)
}

func recordReviewerTurnFailure(rc *runContext, failedLabel, reason string, remaining []plannedReviewerTurn) {
	names := make([]string, 0, len(remaining))
	for _, pt := range remaining {
		names = append(names, pt.label)
		rc.turns = append(rc.turns, TurnReport{
			Label:  pt.label,
			Role:   "reviewer",
			Turn:   pt.turn,
			Lens:   pt.lens,
			Status: "unrun",
		})
	}
	msg := fmt.Sprintf("%s failed: %s", failedLabel, reason)
	if len(names) > 0 {
		msg = fmt.Sprintf("%s (unrun turns: %s)", msg, strings.Join(names, ", "))
	}
	rc.failures = append(rc.failures, msg)
}

func runVerifierStage(ctx context.Context, rc *runContext) {
	if rc.interrupted || ctx.Err() != nil {
		if !rc.signalRecorded {
			rc.signalRecorded = true
			rc.failures = append(rc.failures, "stopped by signal before verifier")
		}
		appendAllUnverified(rc, rc.passedFindings, "stopped by signal")
		return
	}
	if len(rc.passedFindings) == 0 {
		return
	}

	seed, err := newVerifierSeed()
	if err != nil {
		rc.failures = append(rc.failures, fmt.Sprintf("generate verifier seed: %v", err))
		appendAllUnverified(rc, rc.passedFindings, "verifier setup failed")
		return
	}
	sessionID, err := newUUIDv4()
	if err != nil {
		rc.failures = append(rc.failures, fmt.Sprintf("generate verifier session ID: %v", err))
		appendAllUnverified(rc, rc.passedFindings, "verifier setup failed")
		return
	}

	blinded := BuildVerifierBatches(rc.passedFindings, rc.snapFiles, seed)
	rc.canonVerdicts = make(map[string]Verdict, len(rc.passedFindings))
	runVerifierBatches(ctx, rc, sessionID, blinded)
}

func runVerifierBatches(ctx context.Context, rc *runContext, sessionID string, blinded BlindedBatches) {
	priorBlind := make(map[string]Verdict, len(rc.passedFindings))
	transcriptPath := ""

	for bi, batch := range blinded.Batches {
		label := fmt.Sprintf("verifier-%d", bi+1)
		if reason, unverifiedReason, stop := checkVerifierPreLaunch(ctx, rc, label, bi > 0, transcriptPath); stop {
			abortRemainingVerifierBatches(rc, blinded, bi, reason, unverifiedReason)
			return
		}
		prevCount := 0
		if bi > 0 {
			var err error
			prevCount, err = CountJSONLLines(transcriptPath)
			if err != nil {
				abortRemainingVerifierBatches(rc, blinded, bi, fmt.Sprintf("count transcript before %s: %v", label, err), "verifier setup failed")
				return
			}
		}

		rc.verifierRan = true
		rc.verifierSeed = blinded.Seed
		rc.canonToBlind = blinded.CanonToBlind

		nextTranscript, keepGoing := runSingleVerifierBatch(ctx, rc, sessionID, label, bi, batch, prevCount, blinded, priorBlind)
		if !keepGoing {
			return
		}
		transcriptPath = nextTranscript
	}
}

func checkVerifierPreLaunch(ctx context.Context, rc *runContext, label string, isResume bool, transcriptPath string) (string, string, bool) {
	if ctx.Err() != nil {
		return fmt.Sprintf("stopped by signal before %s", label), "stopped by signal", true
	}
	if !rc.budget.CanStartVerifierBatch() {
		return fmt.Sprintf("budget limit reached before %s", label), "budget limit exceeded", true
	}
	if isResume && transcriptPath == "" {
		return fmt.Sprintf("missing transcript before %s", label), "verifier setup failed", true
	}
	return "", "", false
}

func runSingleVerifierBatch(
	ctx context.Context,
	rc *runContext,
	sessionID, label string,
	batchIdx int,
	batch []VerifierInputItem,
	prevCount int,
	blinded BlindedBatches,
	priorBlind map[string]Verdict,
) (string, bool) {
	out, vReply, hasReply := executeVerifierBatch(ctx, rc, sessionID, label, batchIdx, batch, prevCount, priorBlind)
	if !out.passed || !hasReply {
		return failVerifierBatch(rc, out, blinded, batchIdx, label)
	}
	remapped, err := RemapVerdicts(vReply.Verdicts, blinded.BlindToCanon)
	if err != nil {
		out.report.Status = "failed"
		out.report.Failure = err.Error()
		return failVerifierBatch(rc, out, blinded, batchIdx, label)
	}

	for _, v := range vReply.Verdicts {
		priorBlind[v.ID] = v
	}
	for _, v := range remapped {
		rc.canonVerdicts[v.ID] = v
	}
	rc.turns = append(rc.turns, out.report)
	return out.transcriptPath, true
}

func executeVerifierBatch(
	ctx context.Context,
	rc *runContext,
	sessionID, label string,
	batchIdx int,
	batch []VerifierInputItem,
	prevCount int,
	priorBlind map[string]Verdict,
) (turnOutcome, VerifierReply, bool) {
	batchIDs := batchOrderIDs(batch)
	var decoded VerifierReply
	hasReply := false

	req := turnRequest{
		label:           label,
		role:            "verifier",
		turn:            batchIdx + 1,
		dir:             filepath.Join(rc.env.runDir, "sessions", label),
		prevCount:       prevCount,
		isResume:        batchIdx > 0,
		prevSessionCost: rc.budget.SessionTotal(sessionID),
		spec: TurnSpec{
			SnapRoot:     rc.snapRoot,
			SessionID:    sessionID,
			SystemPrompt: VerifierSystemPrompt(),
			Stdin:        VerifierBatchStdin(rc.env.opts.Page, rc.env.opts.Goal, rc.section15, batch),
			JSONSchema:   VerifierJSONSchema(),
			CapUSD:       VerifierCapUSD,
			Resume:       batchIdx > 0,
			Timeout:      DefaultTurnTimeout,
		},
		validate: func(raw []byte) ([]byte, error) {
			r, err := DecodeVerifierReply(raw, batchIDs, priorBlind, rc.snapFiles)
			if err != nil {
				return nil, err
			}
			decoded = r
			hasReply = true
			return marshalPrettyReply(r)
		},
	}

	out := executeTurn(ctx, rc, req)
	return out, decoded, hasReply
}

func failVerifierBatch(rc *runContext, out turnOutcome, blinded BlindedBatches, batchIdx int, label string) (string, bool) {
	rc.turns = append(rc.turns, out.report)
	reason := out.report.Failure
	if reason == "" {
		reason = "verifier batch failed"
	}
	unverifiedReason := "verifier batch failed"
	if out.signalled {
		rc.signalRecorded = true
		unverifiedReason = "stopped by signal"
	}
	unrunNames := markUnrunVerifierBatches(rc, batchIdx+1, len(blinded.Batches))
	msg := fmt.Sprintf("%s failed: %s", label, reason)
	if len(unrunNames) > 0 {
		msg = fmt.Sprintf("%s (unrun batches: %s)", msg, strings.Join(unrunNames, ", "))
	}
	rc.failures = append(rc.failures, msg)
	appendBatchesUnverified(rc, blinded.Batches[batchIdx:], blinded.BlindToCanon, unverifiedReason)
	return "", false
}

func abortRemainingVerifierBatches(rc *runContext, blinded BlindedBatches, startIdx int, reason, unverifiedReason string) {
	if unverifiedReason == "stopped by signal" {
		rc.signalRecorded = true
	}
	unrunNames := markUnrunVerifierBatches(rc, startIdx, len(blinded.Batches))
	msg := reason
	if len(unrunNames) > 0 {
		msg = fmt.Sprintf("%s (unrun batches: %s)", reason, strings.Join(unrunNames, ", "))
	}
	rc.failures = append(rc.failures, msg)
	appendBatchesUnverified(rc, blinded.Batches[startIdx:], blinded.BlindToCanon, unverifiedReason)
}

func markUnrunVerifierBatches(rc *runContext, fromIdx, total int) []string {
	var names []string
	for bi := fromIdx; bi < total; bi++ {
		label := fmt.Sprintf("verifier-%d", bi+1)
		names = append(names, label)
		rc.turns = append(rc.turns, TurnReport{
			Label:  label,
			Role:   "verifier",
			Turn:   bi + 1,
			Status: "unrun",
		})
	}
	return names
}

func appendAllUnverified(rc *runContext, findings []TrackedFinding, reason string) {
	for _, tf := range findings {
		rc.unverified = append(rc.unverified, UnverifiedItem{
			Tracked: tf,
			Reason:  reason,
		})
	}
}

func appendBatchesUnverified(rc *runContext, batches [][]VerifierInputItem, blindToCanon map[string]string, reason string) {
	for _, batch := range batches {
		for _, item := range batch {
			canonID := blindToCanon[item.ID]
			idx, ok := rc.findingIdx[canonID]
			if !ok {
				continue
			}
			rc.unverified = append(rc.unverified, UnverifiedItem{
				Tracked: rc.passedFindings[idx],
				Reason:  reason,
			})
		}
	}
}

func executeTurn(ctx context.Context, rc *runContext, req turnRequest) turnOutcome {
	res, launchErr := RunTurn(ctx, req.spec)
	if launchErr != nil {
		return handleTurnLaunchError(ctx, rc, req, res, launchErr)
	}

	transcriptPath, findErr := FindTranscript(rc.env.homeDir, req.spec.SessionID)
	recPath := transcriptPath
	if findErr != nil {
		recPath = ""
	}
	rec, buildErr := BuildTurnRecord(res.Stdout, recPath, req.prevCount)
	recErr := errors.Join(findErr, buildErr)

	emailSources := rc.emails.evaluate(rec)
	var replyRaw []byte
	exp := TurnExpect{
		SessionID:       req.spec.SessionID,
		SnapRoot:        rc.snapRoot,
		Stdin:           req.spec.Stdin,
		TurnLabel:       req.label,
		CapUSD:          req.spec.CapUSD,
		ExitCode:        res.ExitCode,
		TimedOut:        res.TimedOut,
		Signalled:       res.Signalled,
		IsResume:        req.isResume,
		PrevSessionCost: req.prevSessionCost,
		ValidateOutput: func(raw []byte) error {
			if req.validate == nil {
				return nil
			}
			pretty, err := req.validate(raw)
			if err != nil {
				return err
			}
			replyRaw = pretty
			return nil
		},
	}

	tv := VerifyTurn(rec, recErr, exp, emailSources)
	costUSD := rc.budget.Charge(req.spec.SessionID, req.spec.CapUSD, tv.KnownCost, tv.SessionTotalUSD)
	artErr := WriteTurnArtifacts(req.dir, res.Argv, req.spec.Stdin, res.Stdout, res.Stderr, tv.Checks, replyRaw, recPath, rc.emails.redactor())
	rc.emails.markArtifactsWritten()
	rc.refusals = append(rc.refusals, tv.Refused...)

	return buildTurnOutcome(req, res, tv, costUSD, recPath, artErr, ctx.Err() != nil)
}

func handleTurnLaunchError(ctx context.Context, rc *runContext, req turnRequest, res LaunchResult, launchErr error) turnOutcome {
	detail := fmt.Sprintf("launch failed: %v", launchErr)
	checks := []CheckResult{{Check: "0 this turn", Pass: false, Detail: detail}}
	stderrBytes := res.Stderr
	if len(bytes.TrimSpace(stderrBytes)) == 0 {
		stderrBytes = []byte(launchErr.Error() + "\n")
	}
	artErr := WriteTurnArtifacts(req.dir, res.Argv, req.spec.Stdin, res.Stdout, stderrBytes, checks, nil, "", rc.emails.redactor())
	rc.emails.markArtifactsWritten()

	failure := detail
	if artErr != nil {
		failure = fmt.Sprintf("%s; write artifacts: %v", failure, artErr)
	}
	return turnOutcome{
		passed:      false,
		signalled:   ctx.Err() != nil,
		artifactErr: artErr,
		report: TurnReport{
			Label:     req.label,
			Role:      req.role,
			Turn:      req.turn,
			Lens:      req.lens,
			Status:    "failed",
			KnownCost: false,
			CostUSD:   0,
			Checks:    checks,
			Failure:   failure,
		},
	}
}

func buildTurnOutcome(
	req turnRequest,
	res LaunchResult,
	tv TurnVerification,
	costUSD float64,
	transcriptPath string,
	artErr error,
	ctxCancelled bool,
) turnOutcome {
	signalled := res.Signalled || ctxCancelled
	passed := tv.Passed && artErr == nil
	status := "passed"
	failure := ""
	if !passed {
		status = "failed"
		failure = summariseFailedChecks(tv.Checks, res.Signalled, res.TimedOut, artErr)
	}
	return turnOutcome{
		passed:         passed,
		signalled:      signalled,
		transcriptPath: transcriptPath,
		refused:        tv.Refused,
		artifactErr:    artErr,
		report: TurnReport{
			Label:           req.label,
			Role:            req.role,
			Turn:            req.turn,
			Lens:            req.lens,
			Status:          status,
			KnownCost:       tv.KnownCost,
			CostUSD:         costUSD,
			ReadBackModels:  tv.ReadBackModels,
			ReadBackEfforts: tv.ReadBackEfforts,
			Checks:          tv.Checks,
			Failure:         failure,
		},
	}
}

func summariseFailedChecks(checks []CheckResult, signalled, timedOut bool, artErr error) string {
	if signalled {
		return "stopped by signal"
	}
	if timedOut {
		return "turn timed out"
	}
	var parts []string
	for _, c := range checks {
		if !c.Pass {
			parts = append(parts, fmt.Sprintf("%s (%s)", c.Check, c.Detail))
		}
	}
	if artErr != nil {
		parts = append(parts, fmt.Sprintf("write artifacts (%v)", artErr))
	}
	if len(parts) == 0 {
		return "verification check failed"
	}
	return strings.Join(parts, "; ")
}

func finishRun(ctx context.Context, rc *runContext, stdout, stderr io.Writer) int {
	if (rc.interrupted || ctx.Err() != nil) && !rc.signalRecorded {
		rc.signalRecorded = true
		rc.failures = append(rc.failures, "stopped by signal")
	}
	redact := rc.emails.redactor()
	if rc.emails.grewAfterWrite {
		sessionsDir := filepath.Join(rc.env.runDir, "sessions")
		if err := RedactDirFiles(sessionsDir, redact); err != nil {
			rc.failures = append(rc.failures, fmt.Sprintf("re-redact sessions: %v", err))
		}
	}

	dirtyNote := ""
	if rc.env.opts.DirtyTracked {
		dirtyNote = strings.TrimPrefix(rc.env.opts.DirtyWarning, "warning: ")
	}
	report := RunReport{
		Verified:         len(rc.failures) == 0,
		Failures:         rc.failures,
		CLIVersion:       rc.env.opts.CLIVersion,
		Page:             rc.env.opts.Page,
		Commit:           rc.env.opts.Commit,
		ResolvedCommit:   rc.env.opts.ResolvedCommit,
		Cards:            rc.env.opts.Cards,
		Goal:             rc.env.opts.Goal,
		MaxUSD:           rc.env.opts.MaxUSD,
		DirtyTracked:     rc.env.opts.DirtyTracked,
		DirtyNote:        dirtyNote,
		TotalCostUSD:     rc.budget.Spent(),
		Turns:            rc.turns,
		VerifierRan:      rc.verifierRan,
		VerifierSeed:     rc.verifierSeed,
		CanonToBlind:     rc.canonToBlind,
		Refusals:         rc.refusals,
		TrackedFindings:  rc.passedFindings,
		UnmergedVerdicts: rc.canonVerdicts,
		Groups:           AssembleReport(rc.passedFindings, rc.canonVerdicts, rc.unverified, rc.quoteFailed),
	}

	_, stdoutLines, err := WriteRunOutputs(rc.env.runDir, report, redact)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	for _, line := range stdoutLines {
		_, _ = fmt.Fprintln(stdout, line)
	}
	if report.Verified {
		return 0
	}
	return 2
}

func allowedFindingIDSet(findings []TrackedFinding) map[string]struct{} {
	allowed := make(map[string]struct{}, len(findings))
	for _, tf := range findings {
		allowed[tf.ID] = struct{}{}
	}
	return allowed
}

func batchOrderIDs(batch []VerifierInputItem) []string {
	ids := make([]string, len(batch))
	for i, item := range batch {
		ids[i] = item.ID
	}
	return ids
}

func marshalPrettyReply(v any) ([]byte, error) {
	return json.Marshal(
		v,
		json.FormatNilSliceAsNull(false),
		jsontext.AllowInvalidUTF8(true),
		jsontext.EscapeForHTML(false),
		jsontext.WithIndent("  "),
	)
}

func newUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate UUID: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func newVerifierSeed() (uint64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, fmt.Errorf("generate seed: %w", err)
	}
	seed := binary.LittleEndian.Uint64(b[:])
	if seed == 0 {
		seed = 1
	}
	return seed, nil
}
