package main

import (
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CardNoticeLine is the required opening line of every embedded persona card.
const CardNoticeLine = "> Fictional persona. Synthetic feedback. No real person or company."

// CardFieldOrder defines the exact required field labels and order on every card.
var CardFieldOrder = []string{
	"System",
	"Where it runs",
	"Constraints",
	"What they know",
	"What they have not done",
	"They give up when",
	"What they care about",
	"What they push back on",
}

//go:embed cards/*.md
var embeddedCards embed.FS

// Card holds a parsed persona card and its verbatim embedded markdown text.
type Card struct {
	Slug   string
	Role   string
	Raw    string
	Fields map[string]string
}

type cardToken struct {
	word          string
	sentenceStart bool
	breaksBefore  bool
	breaksAfter   bool
}

// LoadCard loads and parses the embedded persona card named by slug.
func LoadCard(slug string) (Card, error) {
	if !slices.Contains(KnownCards, slug) {
		return Card{}, fmt.Errorf("unknown card slug %q", slug)
	}
	data, err := embeddedCards.ReadFile("cards/" + slug + ".md")
	if err != nil {
		return Card{}, fmt.Errorf("read embedded card %q: %w", slug, err)
	}
	return ParseCard(slug, string(data))
}

// ParseCard validates a persona card's notice line, heading, and ordered fields.
func ParseCard(slug, content string) (Card, error) {
	if strings.TrimSpace(slug) == "" {
		return Card{}, errors.New("card slug must not be empty")
	}
	lines := strings.Split(content, "\n")
	role, bodyStart, err := parseCardHeader(slug, lines)
	if err != nil {
		return Card{}, err
	}
	fields, err := parseCardFields(lines[bodyStart:])
	if err != nil {
		return Card{}, err
	}
	return Card{
		Slug:   slug,
		Role:   role,
		Raw:    content,
		Fields: fields,
	}, nil
}

func parseCardHeader(slug string, lines []string) (string, int, error) {
	if len(lines) == 0 || lines[0] != CardNoticeLine {
		return "", 0, errors.New("card line 1 must match exact notice line")
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		role, err := parseCardHeadingLine(slug, lines[i])
		if err != nil {
			return "", 0, err
		}
		return role, i + 1, nil
	}
	return "", 0, fmt.Errorf("card %q missing heading line", slug)
}

func parseCardHeadingLine(slug, line string) (string, error) {
	if !strings.HasPrefix(line, "# ") {
		return "", fmt.Errorf("expected heading '# %s: <role>', got %q", slug, line)
	}
	gotSlug, rawRole, ok := strings.Cut(strings.TrimPrefix(line, "# "), ":")
	if !ok {
		return "", fmt.Errorf("heading %q missing ':' separator", line)
	}
	if gotSlug != slug {
		return "", fmt.Errorf("heading slug %q does not match %q", gotSlug, slug)
	}
	role := strings.TrimSpace(rawRole)
	if role == "" {
		return "", fmt.Errorf("heading %q must have non-empty role", line)
	}
	return role, nil
}

func parseCardFields(lines []string) (map[string]string, error) {
	fields := make(map[string]string, len(CardFieldOrder))
	currentLabel := ""
	var currentParts []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		label, rest, isLabel, err := parseBoldLabel(trimmed)
		if err != nil {
			return nil, err
		}
		if isLabel {
			if currentLabel != "" {
				if err := storeCardField(fields, currentLabel, currentParts); err != nil {
					return nil, err
				}
			}
			if err := validateNextFieldLabel(fields, label); err != nil {
				return nil, err
			}
			currentLabel = label
			currentParts = nil
			if rest != "" {
				currentParts = append(currentParts, rest)
			}
			continue
		}
		if currentLabel == "" {
			return nil, fmt.Errorf("unexpected text before first field: %q", trimmed)
		}
		currentParts = append(currentParts, trimmed)
	}
	if currentLabel != "" {
		if err := storeCardField(fields, currentLabel, currentParts); err != nil {
			return nil, err
		}
	}
	if len(fields) != len(CardFieldOrder) {
		return nil, fmt.Errorf("missing required field %q", CardFieldOrder[len(fields)])
	}
	return fields, nil
}

func parseBoldLabel(trimmed string) (label, rest string, isLabel bool, err error) {
	if !strings.HasPrefix(trimmed, "**") {
		return "", "", false, nil
	}
	afterPrefix := strings.TrimPrefix(trimmed, "**")
	if rawLabel, rawRest, ok := strings.Cut(afterPrefix, ":**"); ok {
		return strings.TrimSpace(rawLabel), strings.TrimSpace(rawRest), true, nil
	}
	if strings.Contains(afterPrefix, "**:") {
		return "", "", false, fmt.Errorf("malformed bold field label %q", trimmed)
	}
	return "", "", false, nil
}

func validateNextFieldLabel(fields map[string]string, label string) error {
	if !slices.Contains(CardFieldOrder, label) {
		return fmt.Errorf("unknown card field %q", label)
	}
	if _, seen := fields[label]; seen {
		return fmt.Errorf("duplicate card field %q", label)
	}
	expected := CardFieldOrder[len(fields)]
	if label != expected {
		return fmt.Errorf("expected field %q before %q", expected, label)
	}
	return nil
}

func storeCardField(fields map[string]string, label string, parts []string) error {
	val := strings.TrimSpace(strings.Join(parts, " "))
	if val == "" {
		return fmt.Errorf("card field %q must not be empty", label)
	}
	fields[label] = val
	return nil
}

// FindDisallowedCapitalised returns capitalised tokens or consecutive runs in text
// that are not covered by allowed, excluding "I" and its contractions.
func FindDisallowedCapitalised(text string, allowed map[string]struct{}) []string {
	tokens := tokeniseCardWords(text)
	return matchAllowedSpans(tokens, allowed)
}

func tokeniseCardWords(text string) []cardToken {
	rawWords := strings.Fields(text)
	tokens := make([]cardToken, 0, len(rawWords))
	sentenceStart := true
	breakBeforeNext := false

	for _, raw := range rawWords {
		var emitted []cardToken
		emitted, sentenceStart, breakBeforeNext = splitRawCardToken(raw, sentenceStart, breakBeforeNext)
		tokens = append(tokens, emitted...)
	}
	return tokens
}

func splitRawCardToken(raw string, sentenceStart, breakBeforeNext bool) ([]cardToken, bool, bool) {
	core, hadLeading, hadTrailing, endedSentence := trimTokenPunctuation(raw)
	if core == "" {
		nextStart := endedSentence || sentenceStart
		return nil, nextStart, true
	}

	parts := splitCompoundParts(core)
	out := make([]cardToken, 0, len(parts))
	for idx, part := range parts {
		tok, ok := buildCompoundToken(part, idx, len(parts), sentenceStart && len(out) == 0, breakBeforeNext, hadLeading, hadTrailing || endedSentence)
		if !ok {
			continue
		}
		out = append(out, tok)
	}
	if len(out) == 0 {
		return nil, endedSentence || sentenceStart, true
	}
	return out, endedSentence, false
}

func buildCompoundToken(part string, idx, totalParts int, isStart, breakBeforeNext, outerLeading, outerTrailing bool) (cardToken, bool) {
	partCore, partLeading, partTrailing, _ := trimTokenPunctuation(part)
	cleanWord, strippedPoss := stripPossessiveSuffix(partCore)
	if cleanWord == "" {
		return cardToken{}, false
	}
	return cardToken{
		word:          cleanWord,
		sentenceStart: isStart,
		breaksBefore:  breakBeforeNext || (idx == 0 && outerLeading) || idx > 0 || partLeading,
		breaksAfter:   idx < totalParts-1 || (idx == totalParts-1 && outerTrailing) || partTrailing || strippedPoss,
	}, true
}

func splitCompoundParts(core string) []string {
	return strings.FieldsFunc(core, func(r rune) bool {
		return r == '-' || r == '/' || r == '—' || r == '–'
	})
}

func trimTokenPunctuation(raw string) (core string, hadLeading, hadTrailing, endedSentence bool) {
	start := 0
	for start < len(raw) {
		r, size := utf8.DecodeRuneInString(raw[start:])
		if !isCardPunct(r) {
			break
		}
		hadLeading = true
		start += size
	}
	end := len(raw)
	for end > start {
		r, size := utf8.DecodeLastRuneInString(raw[start:end])
		if !isCardPunct(r) {
			break
		}
		hadTrailing = true
		if r == '.' || r == '!' || r == '?' {
			endedSentence = true
		}
		end -= size
	}
	return raw[start:end], hadLeading, hadTrailing, endedSentence
}

func isCardPunct(r rune) bool {
	return unicode.IsPunct(r) || r == '`'
}

func stripPossessiveSuffix(word string) (string, bool) {
	for _, suffix := range []string{"'s", "’s"} {
		if trimmed, ok := strings.CutSuffix(word, suffix); ok {
			cleaned, _, _, _ := trimTokenPunctuation(trimmed)
			return cleaned, true
		}
	}
	return word, false
}

func isCapitalisedCandidate(word string) bool {
	switch word {
	case "", "I", "I'm", "I've", "I'll", "I'd", "I’m", "I’ve", "I’ll", "I’d":
		return false
	}
	r, _ := utf8.DecodeRuneInString(word)
	return unicode.IsUpper(r)
}

func matchAllowedSpans(tokens []cardToken, allowed map[string]struct{}) []string {
	var disallowed []string
	for i := 0; i < len(tokens); {
		if !isCapitalisedCandidate(tokens[i].word) {
			i++
			continue
		}
		j := i + 1
		for j < len(tokens) {
			if tokens[j-1].breaksAfter || tokens[j].breaksBefore || tokens[j].sentenceStart {
				break
			}
			if !isCapitalisedCandidate(tokens[j].word) {
				break
			}
			j++
		}
		disallowed = append(disallowed, consumeAllowedSpan(tokens[i:j], allowed)...)
		i = j
	}
	return disallowed
}

func consumeAllowedSpan(span []cardToken, allowed map[string]struct{}) []string {
	var disallowed []string
	var uncovered []string

	for i := 0; i < len(span); {
		matchedLen := longestAllowedPrefix(span[i:], allowed)
		if matchedLen > 0 {
			if len(uncovered) > 0 {
				disallowed = append(disallowed, strings.Join(uncovered, " "))
				uncovered = nil
			}
			i += matchedLen
			continue
		}
		uncovered = append(uncovered, span[i].word)
		i++
	}
	if len(uncovered) > 0 {
		disallowed = append(disallowed, strings.Join(uncovered, " "))
	}
	return disallowed
}

func longestAllowedPrefix(span []cardToken, allowed map[string]struct{}) int {
	for n := len(span); n >= 1; n-- {
		words := make([]string, n)
		for k := range n {
			words[k] = span[k].word
		}
		if _, ok := allowed[strings.Join(words, " ")]; ok {
			return n
		}
	}
	return 0
}
