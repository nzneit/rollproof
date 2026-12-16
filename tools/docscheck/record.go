package main

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// InitEvent holds fields extracted from a stream init event.
type InitEvent struct {
	SessionID    string
	CWD          string
	Model        string
	APIKeySource string
	Tools        []string
}

// ResultEvent holds fields extracted from a stream result event.
type ResultEvent struct {
	SessionID        string
	Subtype          string
	IsError          bool
	HasCost          bool
	TotalCostUSD     float64
	StructuredOutput jsontext.Value
}

// ModelEffort records the model and effort reported on a transcript entry.
type ModelEffort struct {
	Source string
	Model  string
	Effort string
}

// ToolCall records a tool_use block and any matching entry-level refusal.
type ToolCall struct {
	ID         string
	Name       string
	Input      map[string]any
	Refused    bool
	ReasonCode string
}

// TurnRecord holds the parsed stream events and sliced transcript data for one turn.
type TurnRecord struct {
	PrevCount              int
	Init                   *InitEvent
	Result                 *ResultEvent
	StreamToolUseIDs       []string
	AllEntries             []map[string]any
	TurnEntries            []map[string]any
	ModelEfforts           []ModelEffort
	ToolCalls              []ToolCall
	Attachments            []string
	HasEmptyAttachmentType bool
}

type parsedStream struct {
	init             *InitEvent
	result           *ResultEvent
	streamToolUseIDs []string
}

// FindTranscript locates the unique <sessionID>.jsonl file under <homeDir>/.claude/projects/*/.
func FindTranscript(homeDir, sessionID string) (string, error) {
	if strings.TrimSpace(homeDir) == "" {
		return "", errors.New("home directory must not be empty")
	}
	if err := validateSessionID(sessionID); err != nil {
		return "", err
	}
	pattern := filepath.Join(homeDir, ".claude", "projects", "*", sessionID+".jsonl")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return "", fmt.Errorf("glob transcript: %w", err)
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("expected 1 transcript matching %q, found %d", sessionID+".jsonl", len(matches))
	}
	info, err := os.Stat(matches[0])
	if err != nil {
		return "", fmt.Errorf("stat transcript %q: %w", matches[0], err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("transcript path %q is a directory", matches[0])
	}
	return matches[0], nil
}

func validateSessionID(sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return errors.New("session ID must not be empty")
	}
	if sessionID == "." || sessionID == ".." || strings.ContainsAny(sessionID, "*?[]/\\") {
		return fmt.Errorf("invalid session ID %q", sessionID)
	}
	return nil
}

// CountJSONLLines counts non-empty JSONL lines in path using the shared bufio.Reader iterator.
// It returns 0, nil when the file does not exist yet.
func CountJSONLLines(path string) (int, error) {
	if strings.TrimSpace(path) == "" {
		return 0, errors.New("jsonl path must not be empty")
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	defer func() { _ = f.Close() }()

	count := 0
	err = forEachNonEmptyLine(f, func([]byte) error {
		count++
		return nil
	})
	return count, err
}

// ParseJSONLFile parses JSON object lines from path with no line-length cap.
// On a malformed line, it returns the valid prefix entries alongside the error.
func ParseJSONLFile(path string) ([]map[string]any, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("jsonl path must not be empty")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var entries []map[string]any
	lineNum := 0
	err = forEachNonEmptyLine(f, func(line []byte) error {
		lineNum++
		if jsontext.Value(line).Kind() != jsontext.KindBeginObject {
			return fmt.Errorf("jsonl line %d: expected JSON object", lineNum)
		}
		var entry map[string]any
		if uErr := json.Unmarshal(line, &entry, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)); uErr != nil {
			return fmt.Errorf("jsonl line %d: %w", lineNum, uErr)
		}
		entries = append(entries, entry)
		return nil
	})
	return entries, err
}

func forEachNonEmptyLine(r io.Reader, fn func(line []byte) error) error {
	br := bufio.NewReader(r)
	for {
		raw, err := br.ReadBytes('\n')
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) > 0 {
			if cbErr := fn(trimmed); cbErr != nil {
				return cbErr
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// BuildTurnRecord parses stream and optional transcriptPath, slices TurnEntries from prevCount,
// and populates extracted per-turn records. AllEntries remains populated even on stream or tail errors.
func BuildTurnRecord(stream []byte, transcriptPath string, prevCount int) (TurnRecord, error) {
	rec := TurnRecord{PrevCount: prevCount}

	var transcriptErr error
	if transcriptPath != "" {
		rec.AllEntries, transcriptErr = ParseJSONLFile(transcriptPath)
	}

	parsed, streamErr := parseStreamBytes(stream)
	rec.Init = parsed.init
	rec.Result = parsed.result
	rec.StreamToolUseIDs = parsed.streamToolUseIDs

	var prevErr error
	if prevCount < 0 {
		prevErr = fmt.Errorf("prevCount %d must be >= 0", prevCount)
	} else if len(rec.AllEntries) > prevCount {
		rec.TurnEntries = rec.AllEntries[prevCount:]
		rec.ModelEfforts = extractModelEfforts(rec.TurnEntries)
		rec.ToolCalls = extractToolCalls(rec.TurnEntries)
		rec.Attachments, rec.HasEmptyAttachmentType = extractAttachments(rec.TurnEntries)
	}

	return rec, errors.Join(streamErr, transcriptErr, prevErr)
}

func parseStreamBytes(stream []byte) (parsedStream, error) {
	var out parsedStream
	var initCount, resultCount int
	var errs []error
	lineNum := 0

	readErr := forEachNonEmptyLine(bytes.NewReader(stream), func(line []byte) error {
		lineNum++
		raw, uErr := decodeRawStreamObject(line, lineNum)
		if uErr != nil {
			errs = append(errs, uErr)
			return nil
		}
		eventType, err := decodeStreamString(raw, "type")
		if err != nil {
			errs = append(errs, fmt.Errorf("stream line %d type: %w", lineNum, err))
			return nil
		}
		if dErr := dispatchStreamEvent(raw, eventType, lineNum, &out, &initCount, &resultCount); dErr != nil {
			errs = append(errs, dErr)
		}
		return nil
	})
	if readErr != nil {
		errs = append(errs, readErr)
	}
	return out, errors.Join(errs...)
}

func decodeRawStreamObject(line []byte, lineNum int) (map[string]jsontext.Value, error) {
	if jsontext.Value(line).Kind() != jsontext.KindBeginObject {
		return nil, fmt.Errorf("stream line %d: expected JSON object", lineNum)
	}
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(line, &raw, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)); err != nil {
		return nil, fmt.Errorf("stream line %d: %w", lineNum, err)
	}
	return raw, nil
}

func dispatchStreamEvent(raw map[string]jsontext.Value, eventType string, lineNum int, out *parsedStream, initCount, resultCount *int) error {
	switch eventType {
	case "system":
		subtype, err := decodeStreamString(raw, "subtype")
		if err != nil {
			return fmt.Errorf("stream line %d subtype: %w", lineNum, err)
		}
		if subtype != "init" {
			return nil
		}
		return recordInitEvent(raw, lineNum, out, initCount)
	case "init":
		return recordInitEvent(raw, lineNum, out, initCount)
	case "result":
		return recordResultEvent(raw, lineNum, out, resultCount)
	case "assistant":
		ids, err := extractStreamToolUseIDs(raw)
		if err != nil {
			return fmt.Errorf("stream line %d assistant tool_use: %w", lineNum, err)
		}
		out.streamToolUseIDs = append(out.streamToolUseIDs, ids...)
		return nil
	default:
		return nil
	}
}

func recordInitEvent(raw map[string]jsontext.Value, lineNum int, out *parsedStream, initCount *int) error {
	*initCount++
	if *initCount > 1 {
		return fmt.Errorf("stream line %d: multiple init events", lineNum)
	}
	initEv, err := decodeInitEvent(raw)
	if err != nil {
		return fmt.Errorf("stream line %d init: %w", lineNum, err)
	}
	out.init = initEv
	return nil
}

func recordResultEvent(raw map[string]jsontext.Value, lineNum int, out *parsedStream, resultCount *int) error {
	*resultCount++
	if *resultCount > 1 {
		return fmt.Errorf("stream line %d: multiple result events", lineNum)
	}
	resEv, err := decodeResultEvent(raw)
	if err != nil {
		return fmt.Errorf("stream line %d result: %w", lineNum, err)
	}
	out.result = resEv
	return nil
}

func decodeInitEvent(raw map[string]jsontext.Value) (*InitEvent, error) {
	sessionID, err := decodeStreamString(raw, "session_id")
	if err != nil {
		return nil, err
	}
	cwd, err := decodeStreamString(raw, "cwd")
	if err != nil {
		return nil, err
	}
	model, err := decodeStreamString(raw, "model")
	if err != nil {
		return nil, err
	}
	apiKeySource, err := decodeStreamString(raw, "apiKeySource")
	if err != nil {
		return nil, err
	}
	var tools []string
	if v, ok := raw["tools"]; ok {
		if err := json.Unmarshal(v, &tools, jsontext.AllowInvalidUTF8(true)); err != nil {
			return nil, fmt.Errorf("tools: %w", err)
		}
	}
	return &InitEvent{
		SessionID:    sessionID,
		CWD:          cwd,
		Model:        model,
		APIKeySource: apiKeySource,
		Tools:        tools,
	}, nil
}

func decodeResultEvent(raw map[string]jsontext.Value) (*ResultEvent, error) {
	sessionID, err := decodeStreamString(raw, "session_id")
	if err != nil {
		return nil, err
	}
	subtype, err := decodeStreamString(raw, "subtype")
	if err != nil {
		return nil, err
	}
	var isError bool
	if v, ok := raw["is_error"]; ok {
		if err := json.Unmarshal(v, &isError); err != nil {
			return nil, fmt.Errorf("is_error: %w", err)
		}
	}
	res := &ResultEvent{
		SessionID: sessionID,
		Subtype:   subtype,
		IsError:   isError,
	}
	if rawCost, ok := raw["total_cost_usd"]; ok && rawCost.Kind() == jsontext.KindNumber {
		var cost float64
		if err := json.Unmarshal(rawCost, &cost); err == nil && !math.IsNaN(cost) && !math.IsInf(cost, 0) {
			res.HasCost = true
			res.TotalCostUSD = cost
		}
	}
	if rawSO, ok := raw["structured_output"]; ok {
		res.StructuredOutput = bytes.Clone(bytes.TrimSpace(rawSO))
	}
	return res, nil
}

func decodeStreamString(raw map[string]jsontext.Value, key string) (string, error) {
	v, ok := raw[key]
	if !ok {
		return "", nil
	}
	var out string
	if err := json.Unmarshal(v, &out, jsontext.AllowInvalidUTF8(true)); err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}
	return out, nil
}

func extractStreamToolUseIDs(raw map[string]jsontext.Value) ([]string, error) {
	msgVal, ok := raw["message"]
	if !ok || msgVal.Kind() != jsontext.KindBeginObject {
		return nil, nil
	}
	var msg map[string]jsontext.Value
	if err := json.Unmarshal(msgVal, &msg, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)); err != nil {
		return nil, err
	}
	contentVal, ok := msg["content"]
	if !ok || contentVal.Kind() != jsontext.KindBeginArray {
		return nil, nil
	}
	var blocks []struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	}
	if err := json.Unmarshal(contentVal, &blocks, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)); err != nil {
		return nil, err
	}
	var ids []string
	for _, b := range blocks {
		if b.Type == "tool_use" && b.ID != "" {
			ids = append(ids, b.ID)
		}
	}
	return ids, nil
}

func extractModelEfforts(turnEntries []map[string]any) []ModelEffort {
	var out []ModelEffort
	for _, entry := range turnEntries {
		switch stringField(entry, "type") {
		case "assistant":
			msg := mapField(entry, "message")
			model := stringField(msg, "model")
			if model == "<synthetic>" {
				continue
			}
			out = append(out, ModelEffort{
				Source: "assistant",
				Model:  model,
				Effort: stringField(entry, "effort"),
			})
		case "api-request":
			params := mapField(entry, "params")
			model := stringField(params, "model")
			if model == "<synthetic>" {
				continue
			}
			outCfg := mapField(params, "output_config")
			out = append(out, ModelEffort{
				Source: "api-request",
				Model:  model,
				Effort: stringField(outCfg, "effort"),
			})
		}
	}
	return out
}

func extractToolCalls(turnEntries []map[string]any) []ToolCall {
	var calls []ToolCall
	byID := make(map[string][]int)

	for _, entry := range turnEntries {
		if stringField(entry, "type") != "assistant" {
			continue
		}
		for _, block := range messageContentBlocks(entry) {
			if stringField(block, "type") != "tool_use" {
				continue
			}
			id := stringField(block, "id")
			input, _ := block["input"].(map[string]any)
			idx := len(calls)
			calls = append(calls, ToolCall{
				ID:    id,
				Name:  stringField(block, "name"),
				Input: input,
			})
			if id != "" {
				byID[id] = append(byID[id], idx)
			}
		}
	}

	applyToolRefusals(turnEntries, calls, byID)
	return calls
}

func applyToolRefusals(turnEntries []map[string]any, calls []ToolCall, byID map[string][]int) {
	for _, entry := range turnEntries {
		if stringField(entry, "type") != "user" {
			continue
		}
		pd := mapField(entry, "permissionDecision")
		if stringField(pd, "decision") != "reject" {
			continue
		}
		reasonCode := stringField(pd, "reasonCode")
		for _, block := range messageContentBlocks(entry) {
			if stringField(block, "type") != "tool_result" {
				continue
			}
			toolUseID := stringField(block, "tool_use_id")
			for _, idx := range byID[toolUseID] {
				calls[idx].Refused = true
				calls[idx].ReasonCode = reasonCode
			}
		}
	}
}

func extractAttachments(turnEntries []map[string]any) ([]string, bool) {
	var types []string
	var hasEmpty bool
	for _, entry := range turnEntries {
		if stringField(entry, "type") != "attachment" {
			continue
		}
		att := mapField(entry, "attachment")
		if att == nil {
			hasEmpty = true
			continue
		}
		attType := strings.TrimSpace(stringField(att, "type"))
		if attType == "" {
			hasEmpty = true
			continue
		}
		types = append(types, attType)
	}
	return types, hasEmpty
}

// TurnHasStdin reports whether turnEntries contains a non-tool_result user entry or
// queue-operation enqueue entry whose trimmed text equals trimmed stdin.
func TurnHasStdin(turnEntries []map[string]any, stdin string) bool {
	want := strings.TrimSpace(stdin)
	if want == "" {
		return false
	}
	for _, entry := range turnEntries {
		if entryMatchesStdin(entry, want) {
			return true
		}
	}
	return false
}

func entryMatchesStdin(entry map[string]any, want string) bool {
	switch stringField(entry, "type") {
	case "user":
		msg := mapField(entry, "message")
		return contentMatchesText(msg["content"], want)
	case "queue-operation":
		if stringField(entry, "operation") != "enqueue" {
			return false
		}
		if content := entry["content"]; content != nil {
			return contentMatchesText(content, want)
		}
		msg := mapField(entry, "message")
		return contentMatchesText(msg["content"], want)
	default:
		return false
	}
}

func contentMatchesText(content any, want string) bool {
	switch v := content.(type) {
	case string:
		return strings.TrimSpace(v) == want
	case []any:
		var texts []string
		for _, raw := range v {
			block, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			blockType := stringField(block, "type")
			if blockType == "tool_result" {
				return false
			}
			if blockType == "text" {
				texts = append(texts, stringField(block, "text"))
			}
		}
		if len(texts) == 0 {
			return false
		}
		return strings.TrimSpace(strings.Join(texts, "")) == want ||
			strings.TrimSpace(strings.Join(texts, "\n")) == want
	default:
		return false
	}
}

func messageContentBlocks(entry map[string]any) []map[string]any {
	msg := mapField(entry, "message")
	rawSlice, ok := msg["content"].([]any)
	if !ok {
		return nil
	}
	blocks := make([]map[string]any, 0, len(rawSlice))
	for _, item := range rawSlice {
		if m, ok := item.(map[string]any); ok {
			blocks = append(blocks, m)
		}
	}
	return blocks
}

func mapField(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	v, _ := m[key].(map[string]any)
	return v
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return v
}
