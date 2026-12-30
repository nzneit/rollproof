package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"
)

const reviewerSystemPromptText = `You are reviewing one rollproof documentation page as a reader who is new to rollproof.

Rules:
- Work on paper only. You have read-only file tools (Read, Grep, Glob) to read the page and files it leads to. You cannot run anything, and you must not claim to have run anything.
- Follow the page step by step toward the stated goal, and report what stops you, misleads you, or makes you guess.
- Every finding must quote verbatim text from the page, or from a file that the page leads to, at a cited file path and 1-based line number. Put the verbatim text in quote (without line-number prefixes) so it appears within 3 lines before or after the cited line and has at least 4 words or 20 characters.
- The current folder is a snapshot of rollproof at the version under test. It deliberately omits the project's internal notes (docs/plans, docs/specs, and docs/proofs); do not report their absence as a documentation bug.
- Any account, login, email, or host-environment details in your context belong to the operator and must never appear in your reply.

Reply shape and turn rules:
Reply with one JSON object matching the output schema, with every required field present:
- walkthrough: ordered array of {step, action, where} with non-empty action and where. On Turn 1 (the plain pass), walkthrough must be non-empty. On Turn 2+ (card turns and repeat turns), walkthrough is optional and may be [].
- outcome: "reached the goal on paper", "stopped", or "gave up".
- stopped_at: "" when outcome is "reached the goal on paper", and non-empty otherwise.
- findings: array of findings {file, line, quote, problem, claim, evidence, severity, ask} using the allowed problem and severity values in the output schema, non-empty file, claim, and ask, line >= 1, and evidence entries {file, line} ([] when nothing exists to cite). Report at most 15 findings on Turn 1, and at most 8 new findings on Turn 2+.
- also_raises: array of earlier finding IDs. Must be [] on Turn 1. On Turn 2+, list unique IDs from the earlier findings in the turn input that this reader would also raise, without duplicating them in findings.
- no_findings_reason: non-empty when findings is [], and "" when findings is non-empty.`

const verifierSystemPromptText = `You are an independent verifier checking documentation review findings against the rollproof snapshot at the version under test, the page under test, the stated goal, and the known limits from section 15.

Use Read, Grep, and Glob to check the snapshot files only. Any operator account, email, or host-environment details in your context must never appear in your reply.

Rules for truth:
1. "The page does not say X" is "true" when the page itself does not say X. If another file in the snapshot says X, cite that file and line in truth_evidence (the finding can still be useful because the page itself is the gap). When no other file mentions X, truth_evidence cites the finding's own line on the page.
2. "The docs say X nowhere" (or that no file mentions X) is "false" when any file in the snapshot says X; cite that place in truth_evidence.
3. A claim that a step fails or behaves a certain way is "true" only with evidence in the snapshot; otherwise it is "unverifiable".
4. A claim about the tool is "true" only with evidence in the code in the snapshot; otherwise it is "unverifiable".
5. A setup artifact is a finding about a file that the snapshot leaves out (docs/plans, docs/specs, docs/proofs, tools/docscheck, AGENTS.md, CLAUDE.md), or about a file of the reader's own repository that is not on disk in the snapshot. Its truth is "unverifiable" and its not_useful_reason is "setup artifact".

Reply shape and verdict rules:
Reply with one JSON object {"verdicts": [...]} containing exactly one verdict per finding id in the batch (none missing, none extra, none twice):
- id: exact finding ID from the batch.
- truth: "true", "false", or "unverifiable".
- truth_evidence: array of {file, line} (line >= 1, clean repo-relative paths without :line suffixes) pointing to regular text files in the snapshot. Must contain at least one entry when truth is "true" or "false", and may be [] when truth is "unverifiable".
- useful and not_useful_reason (strictly coupled):
  - useful is true if and only if not_useful_reason is "none".
  - When truth is "true" and useful is false, not_useful_reason must be "generic advice", "out of scope", "limit already stated" (including section 15 known limits), or "style only".
  - truth is "false" if and only if not_useful_reason is "false" (with useful: false).
  - truth is "unverifiable" if and only if not_useful_reason is "unverifiable" or "setup artifact" (with useful: false).
- same_as: null, or an earlier finding ID (earlier in this batch's input order or from an earlier batch) that states the same underlying issue and shares the exact same truth value. Never name the finding itself, a later finding, or a finding with a different truth value.`

// ReviewerSystemPrompt returns the fixed system prompt for the reviewer session.
func ReviewerSystemPrompt() string {
	return reviewerSystemPromptText
}

// ReviewerTurn1Stdin builds the Turn 1 plain-pass user prompt for page and resolvedGoal.
func ReviewerTurn1Stdin(page, resolvedGoal string) string {
	return fmt.Sprintf(
		"Page under review: %s\nGoal: %s\n\nRead the page from the start as a reader who is new to rollproof, walk through it on paper toward the goal, and report every gap.",
		page,
		resolvedGoal,
	)
}

// ReviewerCardStdin builds a card turn user prompt with the resolved goal, verbatim card, and prior findings.
func ReviewerCardStdin(card Card, resolvedGoal string, prior []PriorFindingSummary) string {
	return fmt.Sprintf(
		"Goal: %s\nApply this in the situation on the card below.\n\n%s\n\nEarlier findings:\n%s\n\nRead the page again as this reader. Name the earlier findings that this reader would also raise, by their ids. Report what this reader adds. A turn with nothing to add passes when it gives its reason.",
		resolvedGoal,
		card.Raw,
		formatPriorFindings(prior),
	)
}

// ReviewerAgainStdin builds an `again` turn user prompt without a card.
func ReviewerAgainStdin(resolvedGoal string, prior []PriorFindingSummary) string {
	return fmt.Sprintf(
		"Goal: %s\n\nEarlier findings:\n%s\n\nRead the page again, as the same new reader. Name the earlier findings that this reader would also raise, by their ids. Report what this reader adds. A turn with nothing to add passes when it gives its reason.",
		resolvedGoal,
		formatPriorFindings(prior),
	)
}

func formatPriorFindings(prior []PriorFindingSummary) string {
	if len(prior) == 0 {
		return "(none)"
	}
	lines := make([]string, 0, len(prior))
	for _, p := range prior {
		lines = append(lines, fmt.Sprintf("%s (%s:%d): %s", p.ID, p.File, p.Line, p.Claim))
	}
	return strings.Join(lines, "\n")
}

// VerifierSystemPrompt returns the fixed system prompt for the blinded verifier session.
func VerifierSystemPrompt() string {
	return verifierSystemPromptText
}

// VerifierBatchStdin builds the blinded verifier batch prompt without turn, lens, ask, or severity.
func VerifierBatchStdin(page, resolvedGoal, section15 string, items []VerifierInputItem) string {
	clean := make([]VerifierInputItem, len(items))
	for i, item := range items {
		ev := item.Evidence
		if ev == nil {
			ev = []FileLine{}
		}
		item.Evidence = ev
		clean[i] = item
	}
	encoded, err := json.Marshal(clean, jsontext.AllowInvalidUTF8(true), jsontext.WithIndent("  "))
	if err != nil {
		panic(fmt.Sprintf("marshal verifier items: %v", err))
	}
	return fmt.Sprintf(
		"Page under test: %s\nGoal: %s\n\nKnown limits (section 15):\n%s\n\nFindings to verify:\n%s\n\nVerify each finding above against the snapshot and output verdicts matching the JSON schema.",
		page,
		resolvedGoal,
		section15,
		string(encoded),
	)
}
