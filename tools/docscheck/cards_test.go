package main

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
)

var expectedCardRoles = map[string]string{
	"solo":     "solo developer",
	"actions":  "team developer",
	"kafka":    "team developer",
	"platform": "platform engineer",
	"sre":      "SRE",
	"security": "security reviewer",
}

func makeAllowedSet(terms ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(terms))
	for _, term := range terms {
		set[term] = struct{}{}
	}
	return set
}

func validTestCardText(slug, role string) string {
	lines := []string{
		CardNoticeLine,
		"",
		"# " + slug + ": " + role,
		"",
	}
	for _, field := range CardFieldOrder {
		lines = append(lines, "**"+field+":** Valid value for "+field+".", "")
	}
	return strings.Join(lines, "\n")
}

func TestLoadAllEmbeddedCards(t *testing.T) {
	wantFields := []string{
		"System",
		"Where it runs",
		"Constraints",
		"What they know",
		"What they have not done",
		"They give up when",
		"What they care about",
		"What they push back on",
	}
	if !slices.Equal(CardFieldOrder, wantFields) {
		t.Fatalf("CardFieldOrder = %v, want %v", CardFieldOrder, wantFields)
	}

	entries, err := fs.ReadDir(embeddedCards, "cards")
	if err != nil {
		t.Fatalf("ReadDir(embeddedCards, cards) failed: %v", err)
	}
	var gotFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			t.Fatalf("unexpected directory inside embedded cards: %q", entry.Name())
		}
		gotFiles = append(gotFiles, entry.Name())
	}
	var wantFiles []string
	for _, slug := range KnownCards {
		wantFiles = append(wantFiles, slug+".md")
	}
	slices.Sort(gotFiles)
	slices.Sort(wantFiles)
	if !slices.Equal(gotFiles, wantFiles) {
		t.Fatalf("embedded card files = %v, want %v", gotFiles, wantFiles)
	}

	for _, slug := range KnownCards {
		t.Run(slug, func(t *testing.T) {
			card, err := LoadCard(slug)
			if err != nil {
				t.Fatalf("LoadCard(%q) failed: %v", slug, err)
			}
			if card.Slug != slug {
				t.Errorf("Slug = %q, want %q", card.Slug, slug)
			}
			wantRole := expectedCardRoles[slug]
			if card.Role != wantRole {
				t.Errorf("Role = %q, want %q", card.Role, wantRole)
			}
			if !strings.HasPrefix(card.Raw, CardNoticeLine+"\n") {
				t.Errorf("Raw does not start with CardNoticeLine")
			}
			rawBytes, err := fs.ReadFile(embeddedCards, "cards/"+slug+".md")
			if err != nil {
				t.Fatalf("ReadFile failed: %v", err)
			}
			if card.Raw != string(rawBytes) {
				t.Errorf("Raw differs from embedded file bytes")
			}
			if !strings.Contains(card.Raw, "\n# "+slug+": "+wantRole+"\n") {
				t.Errorf("Raw missing exact heading %q", "# "+slug+": "+wantRole)
			}
			if len(card.Fields) != len(CardFieldOrder) {
				t.Errorf("len(Fields) = %d, want %d", len(card.Fields), len(CardFieldOrder))
			}
			for _, field := range CardFieldOrder {
				val, ok := card.Fields[field]
				if !ok {
					t.Errorf("missing field %q", field)
					continue
				}
				if strings.TrimSpace(val) == "" {
					t.Errorf("field %q is empty", field)
				}
			}
		})
	}

	for _, badSlug := range []string{"", "unknown", "solo.md", "../cards.go", "cards/solo"} {
		if _, err := LoadCard(badSlug); err == nil {
			t.Errorf("LoadCard(%q) succeeded, want error", badSlug)
		}
	}
}

func TestParseCard_RejectsMalformed(t *testing.T) {
	t.Run("accepts valid card including multiline field and bold emphasis", func(t *testing.T) {
		raw := strings.Replace(
			validTestCardText("solo", "solo developer"),
			"**System:** Valid value for System.",
			"**System:** First line\n**important** second line.",
			1,
		)
		card, err := ParseCard("solo", raw)
		if err != nil {
			t.Fatalf("ParseCard failed on valid multiline card: %v", err)
		}
		if card.Fields["System"] != "First line **important** second line." {
			t.Errorf("Fields[System] = %q, want %q", card.Fields["System"], "First line **important** second line.")
		}
	})

	base := validTestCardText("solo", "solo developer")

	cases := []struct {
		name    string
		slug    string
		content string
	}{
		{
			name:    "empty slug",
			slug:    "",
			content: base,
		},
		{
			name:    "empty content",
			slug:    "solo",
			content: "",
		},
		{
			name:    "notice only missing heading",
			slug:    "solo",
			content: CardNoticeLine + "\n\n",
		},
		{
			name:    "leading blank line before notice",
			slug:    "solo",
			content: "\n" + base,
		},
		{
			name:    "wrong notice line",
			slug:    "solo",
			content: strings.Replace(base, CardNoticeLine, "> Not the notice.", 1),
		},
		{
			name:    "missing heading",
			slug:    "solo",
			content: CardNoticeLine + "\n\n**System:** Value.\n",
		},
		{
			name:    "non-blank text before heading",
			slug:    "solo",
			content: strings.Replace(base, "\n# solo: solo developer", "\nStray line\n# solo: solo developer", 1),
		},
		{
			name:    "wrong heading level",
			slug:    "solo",
			content: strings.Replace(base, "# solo: solo developer", "## solo: solo developer", 1),
		},
		{
			name:    "wrong slug in heading",
			slug:    "solo",
			content: strings.Replace(base, "# solo: solo developer", "# actions: solo developer", 1),
		},
		{
			name:    "missing colon in heading",
			slug:    "solo",
			content: strings.Replace(base, "# solo: solo developer", "# solo developer", 1),
		},
		{
			name:    "empty role in heading",
			slug:    "solo",
			content: strings.Replace(base, "# solo: solo developer", "# solo: ", 1),
		},
		{
			name:    "unexpected line before first field",
			slug:    "solo",
			content: strings.Replace(base, "**System:**", "Unexpected text.\n\n**System:**", 1),
		},
		{
			name:    "missing field",
			slug:    "solo",
			content: strings.Replace(base, "**What they push back on:** Valid value for What they push back on.\n", "", 1),
		},
		{
			name: "out of order fields",
			slug: "solo",
			content: strings.Replace(
				strings.Replace(base, "**System:** Valid value for System.", "**Where it runs:** First.", 1),
				"**Where it runs:** Valid value for Where it runs.",
				"**System:** Second.",
				1,
			),
		},
		{
			name:    "duplicate field",
			slug:    "solo",
			content: strings.Replace(base, "**Where it runs:** Valid value for Where it runs.", "**System:** Again.\n\n**Where it runs:** Valid value for Where it runs.", 1),
		},
		{
			name:    "empty field value",
			slug:    "solo",
			content: strings.Replace(base, "**System:** Valid value for System.", "**System:**   ", 1),
		},
		{
			name:    "empty final field value",
			slug:    "solo",
			content: strings.Replace(base, "**What they push back on:** Valid value for What they push back on.", "**What they push back on:**   ", 1),
		},
		{
			name:    "their goal field at end",
			slug:    "solo",
			content: base + "**Their goal:** Reach the end.\n",
		},
		{
			name:    "their goal field before system",
			slug:    "solo",
			content: strings.Replace(base, "**System:**", "**Their goal:** Reach the end.\n\n**System:**", 1),
		},
		{
			name:    "unknown bold-labelled field",
			slug:    "solo",
			content: base + "**Extra:** Anything.\n",
		},
		{
			name:    "malformed bold colon outside",
			slug:    "solo",
			content: strings.Replace(base, "**System:**", "**System**:", 1),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseCard(tc.slug, tc.content); err == nil {
				t.Errorf("ParseCard(%q) succeeded on malformed input (%s), want error", tc.slug, tc.name)
			}
		})
	}
}

func TestFindDisallowedCapitalised(t *testing.T) {
	t.Run("punctuation and markdown trimming", func(t *testing.T) {
		allowed := makeAllowedSet("OCI", "Docker", "GitHub", "GitHub Actions")
		cases := []struct {
			name string
			text string
			want []string
		}{
			{name: "parenthesised acronym", text: "uses (OCI) registry", want: nil},
			{name: "quoted name", text: `mentions "Bob" here`, want: []string{"Bob"}},
			{name: "backticked name", text: "calls `Acme` service", want: []string{"Acme"}},
			{name: "trailing period", text: "runs Docker.", want: nil},
			{name: "trailing comma on phrase", text: "uses GitHub Actions, YAML omitted", want: []string{"YAML"}},
			{name: "wrapped phrase with period", text: "uses (GitHub Actions).", want: nil},
			{name: "quoted first word breaks span", text: `uses "GitHub" Actions`, want: []string{"Actions"}},
			{name: "comma breaks span", text: "uses GitHub, Actions", want: []string{"Actions"}},
			{name: "standalone dash breaks span", text: "uses GitHub - Actions", want: []string{"Actions"}},
			{name: "standalone ellipsis ends sentence", text: "uses GitHub ... Actions", want: []string{"Actions"}},
			{name: "dangling possessive fragment ignored", text: "uses GitHub-'s and 's", want: nil},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := FindDisallowedCapitalised(tc.text, allowed)
				if !slices.Equal(got, tc.want) {
					t.Errorf("FindDisallowedCapitalised(%q) = %v, want %v", tc.text, got, tc.want)
				}
			})
		}
	})

	t.Run("pronoun I and contractions vs other I words", func(t *testing.T) {
		allowed := makeAllowedSet()
		cases := []struct {
			name string
			text string
			want []string
		}{
			{name: "I and straight contractions", text: "when I think I'm I've I'll I'd go", want: nil},
			{name: "curly contractions", text: "when I’m I’ve I’ll I’d go", want: nil},
			{name: "In is checked", text: "In practice", want: []string{"In"}},
			{name: "It is checked", text: "It fails", want: []string{"It"}},
			{name: "Ivan is checked", text: "asks Ivan directly", want: []string{"Ivan"}},
			{name: "I followed by Bob", text: "I'm Bob", want: []string{"Bob"}},
			{name: "I breaks run", text: "sees Acme I Corp", want: []string{"Acme", "Corp"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := FindDisallowedCapitalised(tc.text, allowed)
				if !slices.Equal(got, tc.want) {
					t.Errorf("FindDisallowedCapitalised(%q) = %v, want %v", tc.text, got, tc.want)
				}
			})
		}
	})

	t.Run("possessives and hyphen or slash compounds", func(t *testing.T) {
		allowed := makeAllowedSet("GitHub", "CI", "CD")
		cases := []struct {
			name string
			text string
			want []string
		}{
			{name: "allowed straight possessive", text: "uses GitHub's runner", want: nil},
			{name: "allowed curly possessive", text: "uses GitHub’s runner", want: nil},
			{name: "disallowed straight possessive", text: "uses Alice's laptop", want: []string{"Alice"}},
			{name: "disallowed curly possessive", text: "uses Alice’s laptop", want: []string{"Alice"}},
			{name: "GitHub-hosted passes", text: "on GitHub-hosted runners", want: nil},
			{name: "non-Bob catches Bob", text: "on non-Bob runners", want: []string{"Bob"}},
			{name: "Acme-Corp catches both", text: "built by Acme-Corp", want: []string{"Acme", "Corp"}},
			{name: "CI/CD passes when both allowed", text: "runs CI/CD jobs", want: nil},
			{name: "hyphen breaks multi-word phrase", text: "uses GitHub-Actions", want: []string{"Actions"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := FindDisallowedCapitalised(tc.text, allowed)
				if !slices.Equal(got, tc.want) {
					t.Errorf("FindDisallowedCapitalised(%q) = %v, want %v", tc.text, got, tc.want)
				}
			})
		}

		onlyCI := makeAllowedSet("CI")
		if got := FindDisallowedCapitalised("runs CI/CD jobs", onlyCI); !slices.Equal(got, []string{"CD"}) {
			t.Errorf("FindDisallowedCapitalised(CI/CD with only CI allowed) = %v, want [CD]", got)
		}
	})

	t.Run("greedy multi-word spans, sentence breaks, and Unicode uppercase", func(t *testing.T) {
		allowed := makeAllowedSet("GitHub", "GitHub Actions", "GitLab CI", "YAML", "The")
		cases := []struct {
			name string
			text string
			want []string
		}{
			{name: "phrase at sentence start", text: "GitHub Actions runs jobs.", want: nil},
			{name: "phrase mid-sentence with adjacent allowed term", text: "uses GitHub Actions YAML", want: nil},
			{name: "GitLab CI phrase", text: "runs GitLab CI pipelines", want: nil},
			{name: "period breaks phrase", text: "GitHub. Actions fail.", want: []string{"Actions"}},
			{name: "exclamation breaks phrase", text: "GitHub! Actions fail.", want: []string{"Actions"}},
			{name: "question mark breaks phrase", text: "GitHub? Actions fail.", want: []string{"Actions"}},
			{name: "uncovered mid-sentence run", text: "uses Acme Corp today", want: []string{"Acme Corp"}},
			{name: "uncovered two-word name run", text: "meets Alice Bob here", want: []string{"Alice Bob"}},
			{name: "allowed starter before uncovered run", text: "The Acme Corp service", want: []string{"Acme Corp"}},
			{name: "uncovered before allowed phrase", text: "sees Acme GitHub Actions", want: []string{"Acme"}},
			{name: "sentence-start unlisted word", text: "Bob runs checks.", want: []string{"Bob"}},
			{name: "non-ASCII uppercase rune", text: "meets Élodie today", want: []string{"Élodie"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := FindDisallowedCapitalised(tc.text, allowed)
				if !slices.Equal(got, tc.want) {
					t.Errorf("FindDisallowedCapitalised(%q) = %v, want %v", tc.text, got, tc.want)
				}
			})
		}
	})

	t.Run("embedded persona cards contain only approved capitalised terms", func(t *testing.T) {
		// Notice-only and field-label words ("Fictional", "Synthetic", "System", "Where",
		// "Constraints", "What", "They") are intentionally omitted here to ensure checks run
		// over the role text and 8 field values rather than Card.Raw.
		cardAllowedTerms := makeAllowedSet(
			// Technical and product terms
			"Avro",
			"CI",
			"Docker",
			"GitHub",
			"GitHub Actions",
			"GitLab",
			"GitLab CI",
			"HTTP",
			"Helm",
			"JSON",
			"Kafka",
			"Kubernetes",
			"Linux",
			"OCI",
			"Podman",
			"SRE",
			"YAML",
			// Expected sentence starters
			"A",
			"Advice",
			"Assumed",
			"Clear",
			"Comfortable",
			"Documentation",
			"Examples",
			"Experienced",
			"Familiar",
			"Getting",
			"Guidance",
			"Handles",
			"Has",
			"Having",
			"Holds",
			"Instructions",
			"Knowing",
			"Knows",
			"Long",
			"No",
			"On",
			"Overstated",
			"Production",
			"Reaching",
			"Regulated",
			"Runs",
			"Scoped",
			"Steps",
			"Tight",
			"Understanding",
			"Understands",
			"Uses",
			"Wants",
			"Works",
		)

		for _, slug := range KnownCards {
			card, err := LoadCard(slug)
			if err != nil {
				t.Fatalf("LoadCard(%q) failed: %v", slug, err)
			}
			if got := FindDisallowedCapitalised(card.Role, cardAllowedTerms); len(got) > 0 {
				t.Errorf("card %q role %q has disallowed capitalised terms: %v", slug, card.Role, got)
			}
			for _, field := range CardFieldOrder {
				val := card.Fields[field]
				if got := FindDisallowedCapitalised(val, cardAllowedTerms); len(got) > 0 {
					t.Errorf("card %q field %q has disallowed capitalised terms: %v", slug, field, got)
				}
			}
			if got := FindDisallowedCapitalised(card.Raw, cardAllowedTerms); len(got) == 0 {
				t.Errorf("card %q raw text unexpectedly had no excluded label/notice words", slug)
			}
		}
	})
}
