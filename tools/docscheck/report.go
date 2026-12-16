package main

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// FindingsNoticeLine is the mandatory opening line of every generated findings.md.
	FindingsNoticeLine = "Every persona in this check is fictional, and all of its feedback is synthetic. No real person or real company is described."

	// MaxVerifierBatchSize is the maximum number of findings sent in one verifier batch.
	MaxVerifierBatchSize = 40

	verifierExcerptRadius = 10
	pcgStreamMix          = uint64(0x9e3779b97f4a7c15)
)

// TurnLens pairs a 1-based reviewer turn number with its lens label (such as plain, card slug, or again).
type TurnLens struct {
	Turn int    `json:"turn"`
	Lens string `json:"lens"`
}

// TrackedFinding pairs a quote-passing finding with its canonical ID, origin turn, and later also_raises turns.
type TrackedFinding struct {
	ID           string     `json:"id"`
	Turn         int        `json:"turn"`
	Lens         string     `json:"lens"`
	Finding      Finding    `json:"finding"`
	AlsoRaisedBy []TurnLens `json:"also_raised_by,omitempty"`
}

// UnverifiedItem records a quote-passing finding from a passed reviewer turn that could not be verified.
type UnverifiedItem struct {
	Tracked TrackedFinding `json:"finding"`
	Turns   []TurnLens     `json:"turns"`
	Reason  string         `json:"reason"`
}

// QuoteFailedItem records a finding from a passed reviewer turn rejected by the quote or path check.
type QuoteFailedItem struct {
	Turn    int          `json:"turn"`
	Lens    string       `json:"lens"`
	Index   int          `json:"index"`
	Finding Finding      `json:"finding"`
	Code    QuoteVerdict `json:"code"`
}

// BlindedBatches holds deterministically blinded verifier batches and bidirectional canonical ID mappings.
type BlindedBatches struct {
	Seed         uint64
	CanonToBlind map[string]string
	BlindToCanon map[string]string
	Batches      [][]VerifierInputItem
}

// MergedItem represents a same_as cluster of verified findings headed by its deterministic best member.
type MergedItem struct {
	Best          TrackedFinding `json:"best"`
	Verdict       Verdict        `json:"verdict"`
	Turns         []TurnLens     `json:"turns"`
	TruthEvidence []FileLine     `json:"truth_evidence"`
}

// GroupedFindings holds all five ranked output groups written to findings.md and run.json.
type GroupedFindings struct {
	ActOn         []MergedItem      `json:"act_on"`
	TrueNotUseful []MergedItem      `json:"true_not_useful"`
	Rejected      []MergedItem      `json:"rejected"`
	NotVerified   []UnverifiedItem  `json:"not_verified"`
	QuoteNotFound []QuoteFailedItem `json:"quote_not_found"`
}

// TurnReport records execution status, cost, read-back metadata, and checks for one turn in run.json.
type TurnReport struct {
	Label           string        `json:"label"`
	Role            string        `json:"role"`
	Turn            int           `json:"turn"`
	Lens            string        `json:"lens,omitempty"`
	Status          string        `json:"status"`
	KnownCost       bool          `json:"known_cost"`
	CostUSD         float64       `json:"cost_usd"`
	ReadBackModels  []string      `json:"read_back_models"`
	ReadBackEfforts []string      `json:"read_back_efforts"`
	Checks          []CheckResult `json:"checks,omitempty"`
	Failure         string        `json:"failure,omitempty"`
}

// RunReport captures the full run state written to run.json and rendered into findings.md.
type RunReport struct {
	Verified         bool               `json:"verified"`
	Failures         []string           `json:"failures"`
	CLIVersion       string             `json:"cli_version"`
	Page             string             `json:"page"`
	Commit           string             `json:"commit"`
	ResolvedCommit   string             `json:"resolved_commit"`
	Cards            []string           `json:"cards"`
	Goal             string             `json:"goal"`
	MaxUSD           float64            `json:"max_usd"`
	DirtyTracked     bool               `json:"dirty_tracked"`
	DirtyNote        string             `json:"dirty_note,omitempty"`
	TotalCostUSD     float64            `json:"total_cost_usd"`
	Turns            []TurnReport       `json:"turns"`
	VerifierRan      bool               `json:"verifier_ran"`
	VerifierSeed     uint64             `json:"verifier_seed,omitzero"`
	CanonToBlind     map[string]string  `json:"id_mapping,omitempty"`
	Refusals         []RefusedCall      `json:"refusals"`
	TrackedFindings  []TrackedFinding   `json:"findings,omitempty"`
	UnmergedVerdicts map[string]Verdict `json:"unmerged_verdicts,omitempty"`
	Groups           GroupedFindings    `json:"groups"`
}

// BuildVerifierBatches deterministically assigns fresh v-<8-hex> IDs from seed, groups findings by {file, line},
// shuffles groups (and items within each group), and packs batches of at most MaxVerifierBatchSize.
func BuildVerifierBatches(findings []TrackedFinding, files *SnapshotFiles, seed uint64) BlindedBatches {
	out := BlindedBatches{
		Seed:         seed,
		CanonToBlind: make(map[string]string, len(findings)),
		BlindToCanon: make(map[string]string, len(findings)),
		Batches:      [][]VerifierInputItem{},
	}
	if len(findings) == 0 {
		return out
	}

	rng := rand.New(rand.NewPCG(seed, seed^pcgStreamMix))
	seenBlind := make(map[string]bool, len(findings))
	items := make([]VerifierInputItem, 0, len(findings))
	for _, tf := range findings {
		blindID := nextBlindID(rng, seenBlind)
		out.CanonToBlind[tf.ID] = blindID
		out.BlindToCanon[blindID] = tf.ID
		items = append(items, VerifierInputItem{
			ID:       blindID,
			File:     tf.Finding.File,
			Line:     tf.Finding.Line,
			Quote:    tf.Finding.Quote,
			Problem:  tf.Finding.Problem,
			Claim:    tf.Finding.Claim,
			Evidence: cloneFileLinesOrEmpty(tf.Finding.Evidence),
			Excerpt:  files.Excerpt(tf.Finding.File, tf.Finding.Line, verifierExcerptRadius),
		})
	}

	groups := groupFindingsByLine(items)
	for _, g := range groups {
		rng.Shuffle(len(g), func(i, j int) { g[i], g[j] = g[j], g[i] })
	}
	rng.Shuffle(len(groups), func(i, j int) { groups[i], groups[j] = groups[j], groups[i] })
	out.Batches = packVerifierBatches(groups, MaxVerifierBatchSize)
	return out
}

func nextBlindID(rng *rand.Rand, seen map[string]bool) string {
	for {
		id := fmt.Sprintf("v-%08x", rng.Uint32())
		if !seen[id] {
			seen[id] = true
			return id
		}
	}
}

func groupFindingsByLine(items []VerifierInputItem) [][]VerifierInputItem {
	groups := make([][]VerifierInputItem, 0)
	indexByLoc := make(map[FileLine]int, len(items))
	for _, item := range items {
		loc := FileLine{File: item.File, Line: item.Line}
		idx, ok := indexByLoc[loc]
		if !ok {
			indexByLoc[loc] = len(groups)
			groups = append(groups, []VerifierInputItem{item})
			continue
		}
		groups[idx] = append(groups[idx], item)
	}
	return groups
}

func packVerifierBatches(groups [][]VerifierInputItem, maxBatch int) [][]VerifierInputItem {
	batches := make([][]VerifierInputItem, 0)
	var current []VerifierInputItem
	for _, group := range groups {
		for len(group) > maxBatch {
			if len(current) > 0 {
				batches = append(batches, current)
				current = nil
			}
			batches = append(batches, slices.Clone(group[:maxBatch]))
			group = group[maxBatch:]
		}
		if len(current) > 0 && len(current)+len(group) > maxBatch {
			batches = append(batches, current)
			current = nil
		}
		current = append(current, group...)
	}
	if len(current) > 0 {
		batches = append(batches, current)
	}
	return batches
}

// RemapVerdicts translates blinded verifier IDs and *SameAs pointers back to canonical IDs,
// allocating fresh string copies for *SameAs without mutating the caller's input slice or pointers.
func RemapVerdicts(verdicts []Verdict, blindToCanon map[string]string) ([]Verdict, error) {
	out := make([]Verdict, 0, len(verdicts))
	for _, v := range verdicts {
		canonID, ok := blindToCanon[v.ID]
		if !ok || canonID == "" {
			return nil, fmt.Errorf("unknown blinded verdict ID %q", v.ID)
		}
		remapped := v
		remapped.ID = canonID
		remapped.TruthEvidence = cloneFileLinesOrEmpty(v.TruthEvidence)
		if v.SameAs != nil {
			canonSame, sameOK := blindToCanon[*v.SameAs]
			if !sameOK || canonSame == "" {
				return nil, fmt.Errorf("verdict %q references unknown blinded same_as ID %q", v.ID, *v.SameAs)
			}
			sameCopy := canonSame
			remapped.SameAs = &sameCopy
		}
		out = append(out, remapped)
	}
	return out, nil
}

// AssembleReport clusters verified findings by transitive same_as links, selects deterministic best members,
// and populates and ranks all five output groups without merging unverified findings.
func AssembleReport(
	findings []TrackedFinding,
	canonVerdicts map[string]Verdict,
	unverified []UnverifiedItem,
	quoteFailed []QuoteFailedItem,
) GroupedFindings {
	grouped := GroupedFindings{
		ActOn:         []MergedItem{},
		TrueNotUseful: []MergedItem{},
		Rejected:      []MergedItem{},
		NotVerified:   buildUnverifiedGroup(unverified),
		QuoteNotFound: buildQuoteFailedGroup(quoteFailed),
	}

	verified, indexByID := collectVerifiedFindings(findings, canonVerdicts)
	clusters := clusterSameAs(verified, indexByID, canonVerdicts)
	for _, indices := range clusters {
		item, group := buildMergedItem(indices, verified, canonVerdicts)
		switch group {
		case 1:
			grouped.ActOn = append(grouped.ActOn, item)
		case 2:
			grouped.TrueNotUseful = append(grouped.TrueNotUseful, item)
		default:
			grouped.Rejected = append(grouped.Rejected, item)
		}
	}

	sortMergedGroup(grouped.ActOn, true)
	sortMergedGroup(grouped.TrueNotUseful, false)
	sortMergedGroup(grouped.Rejected, false)
	return grouped
}

func collectVerifiedFindings(findings []TrackedFinding, canonVerdicts map[string]Verdict) ([]TrackedFinding, map[string]int) {
	verified := make([]TrackedFinding, 0, len(findings))
	indexByID := make(map[string]int, len(findings))
	for _, f := range findings {
		if _, ok := canonVerdicts[f.ID]; !ok {
			continue
		}
		if _, dup := indexByID[f.ID]; dup {
			continue
		}
		indexByID[f.ID] = len(verified)
		verified = append(verified, f)
	}
	return verified, indexByID
}

type unionFind struct {
	parent []int
}

func newUnionFind(n int) *unionFind {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return &unionFind{parent: p}
}

func (u *unionFind) find(x int) int {
	for u.parent[x] != x {
		u.parent[x] = u.parent[u.parent[x]]
		x = u.parent[x]
	}
	return x
}

func (u *unionFind) union(a, b int) {
	ra, rb := u.find(a), u.find(b)
	if ra != rb {
		u.parent[rb] = ra
	}
}

func clusterSameAs(verified []TrackedFinding, indexByID map[string]int, canonVerdicts map[string]Verdict) [][]int {
	uf := newUnionFind(len(verified))
	for i, f := range verified {
		v := canonVerdicts[f.ID]
		if v.SameAs == nil {
			continue
		}
		if targetIdx, ok := indexByID[*v.SameAs]; ok {
			uf.union(i, targetIdx)
		}
	}

	clusters := make([][]int, 0)
	clusterByRoot := make(map[int]int, len(verified))
	for i := range verified {
		root := uf.find(i)
		cIdx, ok := clusterByRoot[root]
		if !ok {
			cIdx = len(clusters)
			clusterByRoot[root] = cIdx
			clusters = append(clusters, nil)
		}
		clusters[cIdx] = append(clusters[cIdx], i)
	}
	return clusters
}

func buildMergedItem(indices []int, verified []TrackedFinding, canonVerdicts map[string]Verdict) (MergedItem, int) {
	bestIdx := indices[0]
	bestF := verified[bestIdx]
	bestV := canonVerdicts[bestF.ID]

	turnSources := make([][]TurnLens, 0, len(indices)*2)
	var allEvidence []FileLine
	for _, idx := range indices {
		f := verified[idx]
		v := canonVerdicts[f.ID]
		if compareBestMember(f, v, bestF, bestV) < 0 {
			bestF = f
			bestV = v
		}
		turnSources = append(turnSources, []TurnLens{{Turn: f.Turn, Lens: f.Lens}}, f.AlsoRaisedBy)
		allEvidence = append(allEvidence, v.TruthEvidence...)
	}

	return MergedItem{
		Best:          cloneTrackedFinding(bestF),
		Verdict:       cloneVerdict(bestV),
		Turns:         dedupSortTurns(turnSources...),
		TruthEvidence: dedupSortFileLines(allEvidence),
	}, verdictGroupRank(bestV)
}

func verdictGroupRank(v Verdict) int {
	if v.Truth == "true" {
		if v.Useful {
			return 1
		}
		return 2
	}
	return 3
}

func severityRank(severity string) int {
	switch severity {
	case "blocker":
		return 0
	case "risky guess":
		return 1
	case "friction":
		return 2
	case "polish":
		return 3
	default:
		return 4
	}
}

func compareBestMember(aF TrackedFinding, aV Verdict, bF TrackedFinding, bV Verdict) int {
	if c := cmp.Compare(verdictGroupRank(aV), verdictGroupRank(bV)); c != 0 {
		return c
	}
	if c := cmp.Compare(severityRank(aF.Finding.Severity), severityRank(bF.Finding.Severity)); c != 0 {
		return c
	}
	if c := cmp.Compare(aF.Turn, bF.Turn); c != 0 {
		return c
	}
	return compareCanonID(aF.ID, bF.ID)
}

func compareCanonID(a, b string) int {
	numA, okA := parseCanonIDNum(a)
	numB, okB := parseCanonIDNum(b)
	if okA && okB {
		if c := cmp.Compare(numA, numB); c != 0 {
			return c
		}
	}
	return cmp.Compare(a, b)
}

func parseCanonIDNum(id string) (int, bool) {
	rest, ok := strings.CutPrefix(id, "f")
	if !ok || !isASCIIDigits(rest) {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	return n, err == nil
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func sortMergedGroup(items []MergedItem, byTurnCount bool) {
	slices.SortFunc(items, func(a, b MergedItem) int {
		if c := cmp.Compare(severityRank(a.Best.Finding.Severity), severityRank(b.Best.Finding.Severity)); c != 0 {
			return c
		}
		if byTurnCount {
			if c := cmp.Compare(len(b.Turns), len(a.Turns)); c != 0 {
				return c
			}
		}
		return compareTrackedTieBreak(a.Best, b.Best)
	})
}

func compareTrackedTieBreak(a, b TrackedFinding) int {
	if c := cmp.Compare(a.Finding.File, b.Finding.File); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Finding.Line, b.Finding.Line); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Turn, b.Turn); c != 0 {
		return c
	}
	return compareCanonID(a.ID, b.ID)
}

func buildUnverifiedGroup(unverified []UnverifiedItem) []UnverifiedItem {
	out := make([]UnverifiedItem, 0, len(unverified))
	for _, item := range unverified {
		tracked := cloneTrackedFinding(item.Tracked)
		var origin []TurnLens
		if tracked.Turn > 0 || tracked.Lens != "" {
			origin = []TurnLens{{Turn: tracked.Turn, Lens: tracked.Lens}}
		}
		out = append(out, UnverifiedItem{
			Tracked: tracked,
			Turns:   dedupSortTurns(origin, tracked.AlsoRaisedBy, item.Turns),
			Reason:  item.Reason,
		})
	}
	slices.SortFunc(out, func(a, b UnverifiedItem) int {
		if c := cmp.Compare(severityRank(a.Tracked.Finding.Severity), severityRank(b.Tracked.Finding.Severity)); c != 0 {
			return c
		}
		return compareTrackedTieBreak(a.Tracked, b.Tracked)
	})
	return out
}

func buildQuoteFailedGroup(quoteFailed []QuoteFailedItem) []QuoteFailedItem {
	out := make([]QuoteFailedItem, 0, len(quoteFailed))
	for _, item := range quoteFailed {
		copyItem := item
		copyItem.Finding.Evidence = cloneFileLinesOrEmpty(item.Finding.Evidence)
		out = append(out, copyItem)
	}
	slices.SortFunc(out, func(a, b QuoteFailedItem) int {
		if c := cmp.Compare(a.Turn, b.Turn); c != 0 {
			return c
		}
		return cmp.Compare(a.Index, b.Index)
	})
	return out
}

func dedupSortTurns(sources ...[]TurnLens) []TurnLens {
	byTurn := make(map[int]TurnLens)
	for _, src := range sources {
		for _, tl := range src {
			existing, ok := byTurn[tl.Turn]
			if !ok || (existing.Lens == "" && tl.Lens != "") {
				byTurn[tl.Turn] = tl
			}
		}
	}
	out := make([]TurnLens, 0, len(byTurn))
	for _, tl := range byTurn {
		out = append(out, tl)
	}
	slices.SortFunc(out, func(a, b TurnLens) int {
		if c := cmp.Compare(a.Turn, b.Turn); c != 0 {
			return c
		}
		return cmp.Compare(a.Lens, b.Lens)
	})
	return out
}

func dedupSortFileLines(lines []FileLine) []FileLine {
	if len(lines) == 0 {
		return []FileLine{}
	}
	seen := make(map[FileLine]bool, len(lines))
	out := make([]FileLine, 0, len(lines))
	for _, fl := range lines {
		if !seen[fl] {
			seen[fl] = true
			out = append(out, fl)
		}
	}
	slices.SortFunc(out, func(a, b FileLine) int {
		if c := cmp.Compare(a.File, b.File); c != 0 {
			return c
		}
		return cmp.Compare(a.Line, b.Line)
	})
	return out
}

func cloneTrackedFinding(tf TrackedFinding) TrackedFinding {
	out := tf
	out.Finding.Evidence = cloneFileLinesOrEmpty(tf.Finding.Evidence)
	if tf.AlsoRaisedBy != nil {
		out.AlsoRaisedBy = slices.Clone(tf.AlsoRaisedBy)
	}
	return out
}

func cloneVerdict(v Verdict) Verdict {
	out := v
	out.TruthEvidence = cloneFileLinesOrEmpty(v.TruthEvidence)
	if v.SameAs != nil {
		s := *v.SameAs
		out.SameAs = &s
	}
	return out
}

func cloneFileLinesOrEmpty(lines []FileLine) []FileLine {
	if len(lines) == 0 {
		return []FileLine{}
	}
	return slices.Clone(lines)
}

// NextRunDir allocates, creates, and returns <outDir>/<page slug>/<UTC YYYY-MM-DD>-<shortCommit>-<n>.
func NextRunDir(outDir, page, shortCommit string, now time.Time) (string, error) {
	if strings.TrimSpace(outDir) == "" || strings.TrimSpace(page) == "" || strings.TrimSpace(shortCommit) == "" {
		return "", errors.New("outDir, page, and shortCommit must not be empty")
	}
	if strings.Contains(shortCommit, "/") || strings.Contains(shortCommit, "..") {
		return "", fmt.Errorf("invalid shortCommit %q", shortCommit)
	}
	cleanPage := path.Clean(page)
	slug := strings.ReplaceAll(strings.TrimSuffix(cleanPage, ".md"), "/", "__")
	if slug == "" || slug == "." || slug == ".." {
		return "", fmt.Errorf("invalid page slug for %q", page)
	}

	slugDir := filepath.Join(outDir, slug)
	if err := os.MkdirAll(slugDir, 0o755); err != nil {
		return "", fmt.Errorf("create page output directory %q: %w", slugDir, err)
	}
	entries, err := os.ReadDir(slugDir)
	if err != nil {
		return "", fmt.Errorf("read page output directory %q: %w", slugDir, err)
	}

	prefix := now.UTC().Format("2006-01-02") + "-" + shortCommit + "-"
	maxN := 0
	for _, entry := range entries {
		suffix, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || !isASCIIDigits(suffix) {
			continue
		}
		n, convErr := strconv.Atoi(suffix)
		if convErr == nil && n > maxN {
			maxN = n
		}
	}

	runDir := filepath.Join(slugDir, prefix+strconv.Itoa(maxN+1))
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return "", fmt.Errorf("create run directory %q: %w", runDir, err)
	}
	return runDir, nil
}

// WriteRunOutputs writes redacted findings.md and run.json into runDir and returns the 3-line stdout summary.
func WriteRunOutputs(runDir string, report RunReport, redact *Redactor) (findingsPath string, stdoutLines [3]string, err error) {
	if strings.TrimSpace(runDir) == "" {
		return "", stdoutLines, errors.New("runDir must not be empty")
	}
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return "", stdoutLines, fmt.Errorf("create run directory %q: %w", runDir, err)
	}

	norm := normaliseRunReport(report)
	findingsPath = filepath.Join(runDir, "findings.md")
	runJSONPath := filepath.Join(runDir, "run.json")

	md := redact.Text(renderFindingsMarkdown(norm))
	if err := os.WriteFile(findingsPath, []byte(md), 0o644); err != nil {
		return "", stdoutLines, fmt.Errorf("write %s: %w", findingsPath, err)
	}

	encoded, err := json.Marshal(
		&norm,
		json.Deterministic(true),
		json.FormatNilSliceAsNull(false),
		jsontext.AllowInvalidUTF8(true),
		jsontext.EscapeForHTML(false),
		jsontext.WithIndent("  "),
	)
	if err != nil {
		return "", stdoutLines, fmt.Errorf("marshal run.json: %w", err)
	}
	redactedJSON := redact.Text(string(encoded)) + "\n"
	if err := os.WriteFile(runJSONPath, []byte(redactedJSON), 0o644); err != nil {
		return "", stdoutLines, fmt.Errorf("write %s: %w", runJSONPath, err)
	}

	stdoutLines = buildStdoutLines(norm, findingsPath, redact)
	return findingsPath, stdoutLines, nil
}

func normaliseRunReport(r RunReport) RunReport {
	out := r
	if !out.VerifierRan {
		out.VerifierSeed = 0
	}
	out.Failures = cloneStringsOrEmpty(r.Failures)
	out.Cards = cloneStringsOrEmpty(r.Cards)
	out.Refusals = cloneSliceOrEmpty(r.Refusals)
	out.Turns = normaliseTurnReports(r.Turns)
	if r.TrackedFindings != nil {
		out.TrackedFindings = make([]TrackedFinding, len(r.TrackedFindings))
		for i, tf := range r.TrackedFindings {
			out.TrackedFindings[i] = cloneTrackedFinding(tf)
		}
	}
	if r.UnmergedVerdicts != nil {
		out.UnmergedVerdicts = make(map[string]Verdict, len(r.UnmergedVerdicts))
		for k, v := range r.UnmergedVerdicts {
			out.UnmergedVerdicts[k] = cloneVerdict(v)
		}
	}
	out.Groups = normaliseGroupedFindings(r.Groups)
	return out
}

func normaliseTurnReports(turns []TurnReport) []TurnReport {
	out := make([]TurnReport, len(turns))
	for i, t := range turns {
		t.ReadBackModels = cloneStringsOrEmpty(t.ReadBackModels)
		t.ReadBackEfforts = cloneStringsOrEmpty(t.ReadBackEfforts)
		if t.Checks != nil {
			t.Checks = slices.Clone(t.Checks)
		}
		out[i] = t
	}
	return out
}

func normaliseGroupedFindings(g GroupedFindings) GroupedFindings {
	return GroupedFindings{
		ActOn:         normaliseMergedItems(g.ActOn),
		TrueNotUseful: normaliseMergedItems(g.TrueNotUseful),
		Rejected:      normaliseMergedItems(g.Rejected),
		NotVerified:   normaliseUnverifiedItems(g.NotVerified),
		QuoteNotFound: normaliseQuoteFailedItems(g.QuoteNotFound),
	}
}

func normaliseMergedItems(items []MergedItem) []MergedItem {
	out := make([]MergedItem, len(items))
	for i, item := range items {
		out[i] = MergedItem{
			Best:          cloneTrackedFinding(item.Best),
			Verdict:       cloneVerdict(item.Verdict),
			Turns:         cloneSliceOrEmpty(item.Turns),
			TruthEvidence: cloneFileLinesOrEmpty(item.TruthEvidence),
		}
	}
	return out
}

func normaliseUnverifiedItems(items []UnverifiedItem) []UnverifiedItem {
	out := make([]UnverifiedItem, len(items))
	for i, item := range items {
		out[i] = UnverifiedItem{
			Tracked: cloneTrackedFinding(item.Tracked),
			Turns:   cloneSliceOrEmpty(item.Turns),
			Reason:  item.Reason,
		}
	}
	return out
}

func normaliseQuoteFailedItems(items []QuoteFailedItem) []QuoteFailedItem {
	out := make([]QuoteFailedItem, len(items))
	for i, item := range items {
		item.Finding.Evidence = cloneFileLinesOrEmpty(item.Finding.Evidence)
		out[i] = item
	}
	return out
}

func cloneStringsOrEmpty(s []string) []string {
	if len(s) == 0 {
		return []string{}
	}
	return slices.Clone(s)
}

func cloneSliceOrEmpty[T any](s []T) []T {
	if len(s) == 0 {
		return []T{}
	}
	return slices.Clone(s)
}

func buildStdoutLines(report RunReport, findingsPath string, redact *Redactor) [3]string {
	g := report.Groups
	line1 := collapseLineBreaks(redact.Text(statusSummary(report)))
	line2 := collapseLineBreaks(redact.Text(fmt.Sprintf(
		"act_on=%d true_not_useful=%d rejected=%d not_verified=%d quote_not_found=%d total_cost=%s",
		len(g.ActOn),
		len(g.TrueNotUseful),
		len(g.Rejected),
		len(g.NotVerified),
		len(g.QuoteNotFound),
		formatUSD(report.TotalCostUSD),
	)))
	line3 := collapseLineBreaks(redact.Text(findingsPath))
	return [3]string{line1, line2, line3}
}

func statusSummary(report RunReport) string {
	if report.Verified {
		return "verified"
	}
	reasons := collectFailureReasons(report)
	if len(reasons) == 0 {
		return "not verified: verification failed"
	}
	return "not verified: " + strings.Join(reasons, "; ")
}

func collectFailureReasons(report RunReport) []string {
	if len(report.Failures) > 0 {
		out := make([]string, 0, len(report.Failures))
		for _, f := range report.Failures {
			if clean := strings.TrimSpace(collapseLineBreaks(f)); clean != "" {
				out = append(out, clean)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	var fallback []string
	for _, t := range report.Turns {
		if t.Status == "failed" {
			msg := t.Label
			if strings.TrimSpace(t.Failure) != "" {
				msg += ": " + strings.TrimSpace(collapseLineBreaks(t.Failure))
			}
			fallback = append(fallback, msg)
		}
	}
	return fallback
}

func collapseLineBreaks(s string) string {
	replacer := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")
	return strings.TrimSpace(replacer.Replace(s))
}

func formatUSD(v float64) string {
	formatted := strconv.FormatFloat(v, 'f', 4, 64)
	dot := strings.IndexByte(formatted, '.')
	if dot < 0 {
		return "$" + formatted + ".00"
	}
	for len(formatted) > dot+3 && formatted[len(formatted)-1] == '0' {
		formatted = formatted[:len(formatted)-1]
	}
	return "$" + formatted
}

func renderFindingsMarkdown(report RunReport) string {
	var b strings.Builder
	b.WriteString(FindingsNoticeLine)
	b.WriteString("\n\n")
	formatFindingsHeader(&b, report)
	formatGroup1(&b, report.Groups.ActOn)
	formatGroup2(&b, report.Groups.TrueNotUseful)
	formatGroup3(&b, report.Groups.Rejected)
	formatGroup4(&b, report.Groups.NotVerified)
	formatGroup5(&b, report.Groups.QuoteNotFound)
	return b.String()
}

func formatFindingsHeader(b *strings.Builder, report RunReport) {
	fmt.Fprintf(b, "Status: %s\n", statusSummary(report))
	if dirty := formatDirtyLine(report); dirty != "" {
		fmt.Fprintf(b, "Dirty tree: %s\n", dirty)
	}
	fmt.Fprintf(b, "Page: %s (%s)\n", report.Page, shortSHA(report.ResolvedCommit))
	fmt.Fprintf(b, "Goal: %s\n", report.Goal)
	g := report.Groups
	fmt.Fprintf(
		b,
		"Counts: Act on these: %d | True, but not useful: %d | False, unverifiable, or a setup artifact: %d | Not verified: %d | Quote not found: %d\n",
		len(g.ActOn),
		len(g.TrueNotUseful),
		len(g.Rejected),
		len(g.NotVerified),
		len(g.QuoteNotFound),
	)
	fmt.Fprintf(b, "Total cost: %s\n", formatUSD(report.TotalCostUSD))
	if len(report.Refusals) > 0 {
		fmt.Fprintf(b, "Check 4 refusals (%d): %s\n", len(report.Refusals), formatRefusals(report.Refusals))
	}
	for _, line := range formatModelEffortSummary(report.Turns) {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	formatFailedTurnDetails(b, report.Turns)
}

func formatDirtyLine(report RunReport) string {
	if strings.TrimSpace(report.DirtyNote) != "" {
		return strings.TrimSpace(report.DirtyNote)
	}
	if report.DirtyTracked {
		return "working tree had uncommitted changes to other tracked files; checked committed snapshot only"
	}
	return ""
}

func shortSHA(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func formatRefusals(refusals []RefusedCall) string {
	parts := make([]string, 0, len(refusals))
	for _, r := range refusals {
		parts = append(parts, fmt.Sprintf("%s %s (%s)", r.Turn, r.Tool, r.ReasonCode))
	}
	return strings.Join(parts, "; ")
}

func formatModelEffortSummary(turns []TurnReport) []string {
	executed := make([]TurnReport, 0, len(turns))
	for _, t := range turns {
		if t.Status != "unrun" {
			executed = append(executed, t)
		}
	}
	if len(executed) == 0 {
		return []string{"Model and effort: none (no turns ran)"}
	}
	if isUniformExpectedReadBack(executed) {
		roles := collectRoleList(executed)
		return []string{fmt.Sprintf("Model and effort: %s / %s (uniform across %s)", ExpectedModel, ExpectedEffort, strings.Join(roles, ", "))}
	}

	lines := make([]string, 0, 1+len(executed))
	lines = append(lines, "Model and effort (mismatch or missing entries):")
	for _, t := range executed {
		lines = append(lines, fmt.Sprintf(
			"- %s (%s): model=%s effort=%s",
			t.Label,
			t.Status,
			formatReadBackList(t.ReadBackModels),
			formatReadBackList(t.ReadBackEfforts),
		))
	}
	return lines
}

func isUniformExpectedReadBack(executed []TurnReport) bool {
	for _, t := range executed {
		if len(t.ReadBackModels) != 1 || t.ReadBackModels[0] != ExpectedModel {
			return false
		}
		if len(t.ReadBackEfforts) != 1 || t.ReadBackEfforts[0] != ExpectedEffort {
			return false
		}
	}
	return true
}

func collectRoleList(executed []TurnReport) []string {
	seen := make(map[string]bool, len(executed))
	var roles []string
	for _, t := range executed {
		if t.Role != "" && !seen[t.Role] {
			seen[t.Role] = true
			roles = append(roles, t.Role)
		}
	}
	return roles
}

func formatReadBackList(vals []string) string {
	if len(vals) == 0 {
		return "(missing)"
	}
	return strings.Join(vals, ", ")
}

func formatFailedTurnDetails(b *strings.Builder, turns []TurnReport) {
	for _, t := range turns {
		if t.Status != "failed" {
			continue
		}
		if strings.TrimSpace(t.Failure) != "" {
			fmt.Fprintf(b, "Failed turn %s: %s\n", t.Label, collapseLineBreaks(t.Failure))
		}
		for _, chk := range t.Checks {
			if !chk.Pass && strings.TrimSpace(chk.Detail) != "" {
				fmt.Fprintf(b, "- %s check %s: %s\n", t.Label, chk.Check, collapseLineBreaks(chk.Detail))
			}
		}
	}
}

func formatGroup1(b *strings.Builder, items []MergedItem) {
	fmt.Fprintf(b, "\n## 1. Act on these (%d)\n", len(items))
	if len(items) == 0 {
		b.WriteString("\n_None._\n")
		return
	}
	for _, item := range items {
		f := item.Best.Finding
		fmt.Fprintf(b, "\n### [%s] %s:%d (%s)\n", f.Severity, f.File, f.Line, item.Best.ID)
		writeQuoteAndClaim(b, f.Quote, f.Claim)
		fmt.Fprintf(b, "- **Ask:** %s\n", f.Ask)
		fmt.Fprintf(b, "- **Truth evidence:** %s\n", formatFileLines(item.TruthEvidence))
		fmt.Fprintf(b, "- **Turns:** %s\n", formatTurnLenses(item.Turns))
	}
}

func formatGroup2(b *strings.Builder, items []MergedItem) {
	fmt.Fprintf(b, "\n## 2. True, but not useful (%d)\n", len(items))
	if len(items) == 0 {
		b.WriteString("\n_None._\n")
		return
	}
	for _, item := range items {
		f := item.Best.Finding
		fmt.Fprintf(b, "\n### [%s] %s:%d (%s)\n", f.Severity, f.File, f.Line, item.Best.ID)
		writeQuoteAndClaim(b, f.Quote, f.Claim)
		fmt.Fprintf(b, "- **Ask:** %s\n", f.Ask)
		fmt.Fprintf(b, "- **Not useful reason:** %s\n", item.Verdict.NotUsefulReason)
		fmt.Fprintf(b, "- **Truth evidence:** %s\n", formatFileLines(item.TruthEvidence))
		fmt.Fprintf(b, "- **Turns:** %s\n", formatTurnLenses(item.Turns))
	}
}

func formatGroup3(b *strings.Builder, items []MergedItem) {
	fmt.Fprintf(b, "\n## 3. False, unverifiable, or a setup artifact (%d)\n", len(items))
	if len(items) == 0 {
		b.WriteString("\n_None._\n")
		return
	}
	for _, item := range items {
		f := item.Best.Finding
		fmt.Fprintf(b, "\n### [%s] %s:%d (%s)\n", f.Severity, f.File, f.Line, item.Best.ID)
		writeQuoteAndClaim(b, f.Quote, f.Claim)
		fmt.Fprintf(b, "- **Not useful reason:** %s\n", item.Verdict.NotUsefulReason)
		if len(item.TruthEvidence) > 0 {
			fmt.Fprintf(b, "- **Truth evidence:** %s\n", formatFileLines(item.TruthEvidence))
		}
		fmt.Fprintf(b, "- **Turns:** %s\n", formatTurnLenses(item.Turns))
	}
}

func formatGroup4(b *strings.Builder, items []UnverifiedItem) {
	fmt.Fprintf(b, "\n## 4. Not verified (%d)\n", len(items))
	if len(items) == 0 {
		b.WriteString("\n_None._\n")
		return
	}
	for _, item := range items {
		f := item.Tracked.Finding
		fmt.Fprintf(b, "\n### [%s] %s:%d (%s)\n", f.Severity, f.File, f.Line, item.Tracked.ID)
		writeQuoteAndClaim(b, f.Quote, f.Claim)
		fmt.Fprintf(b, "- **Ask:** %s\n", f.Ask)
		fmt.Fprintf(b, "- **Turns:** %s\n", formatTurnLenses(item.Turns))
		fmt.Fprintf(b, "- **Unverified reason:** %s\n", item.Reason)
	}
}

func formatGroup5(b *strings.Builder, items []QuoteFailedItem) {
	fmt.Fprintf(b, "\n## 5. Quote not found (%d)\n", len(items))
	if len(items) == 0 {
		b.WriteString("\n_None._\n")
		return
	}
	for _, item := range items {
		f := item.Finding
		fmt.Fprintf(b, "\n### [%s] %s:%d\n", f.Severity, f.File, f.Line)
		writeQuoteAndClaim(b, f.Quote, f.Claim)
		fmt.Fprintf(b, "- **Turn:** %d:%s\n", item.Turn, item.Lens)
		fmt.Fprintf(b, "- **Code:** %s\n", item.Code)
	}
}

func writeQuoteAndClaim(b *strings.Builder, quote, claim string) {
	cleanQuote := strings.ReplaceAll(quote, "\r\n", "\n")
	if strings.Contains(cleanQuote, "\n") {
		b.WriteString("- **Quote:**\n")
		for line := range strings.SplitSeq(cleanQuote, "\n") {
			fmt.Fprintf(b, "  > %s\n", line)
		}
	} else {
		fmt.Fprintf(b, "- **Quote:** %s\n", cleanQuote)
	}
	fmt.Fprintf(b, "- **Claim:** %s\n", claim)
}

func formatFileLines(lines []FileLine) string {
	if len(lines) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(lines))
	for _, fl := range lines {
		parts = append(parts, fmt.Sprintf("%s:%d", fl.File, fl.Line))
	}
	return strings.Join(parts, ", ")
}

func formatTurnLenses(turns []TurnLens) string {
	if len(turns) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(turns))
	for _, tl := range turns {
		parts = append(parts, fmt.Sprintf("%d:%s", tl.Turn, tl.Lens))
	}
	return strings.Join(parts, ", ")
}
