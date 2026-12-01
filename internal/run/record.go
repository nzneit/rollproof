package run

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/nzneit/rollproof/internal/config"
	"github.com/nzneit/rollproof/internal/deploy"
	"github.com/nzneit/rollproof/internal/probe"
	"github.com/nzneit/rollproof/internal/report"
	"github.com/nzneit/rollproof/internal/verdict"
	"github.com/nzneit/rollproof/internal/watch"
)

// facts is everything the run has learned, in the units' own types, at the
// moment it writes a record. probeStop says how the tool's stop of the probe
// went; probe holds what its Stop returned, which the record uses when the stop
// was asked. probeLines and probeJSONText are the probe's counts as Counts gave
// them, which the record uses otherwise. probeBegun says that the tool started
// the probe. settling is the install as watch reported it.
type facts struct {
	cfg                       *config.Config
	decision                  verdict.Decision
	transitions               []transitionFacts
	install                   watch.Install
	settling                  watch.Settling
	releases                  []deploy.Release
	probe                     probe.Facts
	probeStop                 probeStop
	probeLines, probeJSONText int
	probeBegun                bool
	target                    probe.Target
	images                    map[string]config.ImageRef
	removed                   []string
	warnings                  []string
	cluster                   *report.Cluster
	version, out              string
}

// transitionFacts is one transition as the units reported it: what the
// watcher saw, how the command ended or, for a restart, how the watcher's
// restart went, and the pods that were stopping or starting at the window's
// first failure. restart is nil for a deploy and a rollback.
type transitionFacts struct {
	tr                 watch.Transition
	cmd                deploy.Result
	restart            *watch.Restart
	stopping, starting []watch.PodNote
}

// record returns the report's record of the run so far, final or not. It
// copies and renames; it decides nothing. It never reads a command's output or
// a header's value.
func record(f facts) report.Run {
	r := report.Run{
		Schema:  1,
		Verdict: string(f.decision.Verdict),
		Tool:    report.Tool{Version: f.version},
		Out:     f.out,
		Cluster: f.cluster,
	}
	for _, reason := range f.decision.Reasons {
		r.Reasons = append(r.Reasons, reasonRecord(reason, f.transitions))
	}
	for _, w := range f.decision.Windows {
		if w.Name == verdict.Install {
			continue // reported apart from the other windows (section 10)
		}
		r.Windows = append(r.Windows, windowRecord(w))
	}
	r.Install = installRecord(f)
	r.Warnings = append(r.Warnings, f.warnings...)
	for _, c := range f.decision.Ignored {
		r.Warnings = append(r.Warnings, "after the last window: "+c.Error())
	}
	r.Transitions = transitionRecords(f.transitions)
	for _, x := range f.releases {
		r.Releases = append(r.Releases, report.Release{
			Role: x.Role, Program: x.Program, Chart: x.Chart,
			Version: x.Version, Source: x.Source, ValuesFiles: x.ValueFiles, InlineKeys: x.InlineKeys,
		})
	}
	r.RemovedVariables = f.removed
	if f.cfg == nil {
		return r
	}
	switch {
	case f.cfg.Deploy.Helm != nil:
		r.Driver, r.Name = "helm", f.cfg.Deploy.Helm.Release
	case f.cfg.Deploy.Commands != nil:
		// The commands driver has no release name: the console's name is the namespace (section 10).
		r.Driver, r.Name = "commands", f.cfg.Deploy.Namespace
	}
	var probeSettings []report.Setting
	for _, s := range f.cfg.Settings() {
		x := report.Setting{Key: s.Key, Value: s.Value, Default: s.Default}
		if strings.HasPrefix(s.Key, "probe.") {
			if strings.HasPrefix(s.Key, "probe.http") {
				probeSettings = append(probeSettings, x)
			}
			continue
		}
		r.Settings = append(r.Settings, x)
	}
	if f.probeBegun {
		switch {
		case f.cfg.Probe.HTTP != nil:
			r.Probes = []report.Probe{probeRecord(f, f.cfg.Probe.HTTP, probeSettings)}
		case f.cfg.Probe.Custom != nil:
			r.Probes = []report.Probe{customRecord(f, f.cfg.Probe.Custom)}
		}
	}
	r.Images = imageRecords(f)
	return r
}

// installRecord returns the install's record: nil before the install was ready, its counts from
// the install window once that began, and its settling when it came.
func installRecord(f facts) *report.Install {
	if f.install.Ready.IsZero() {
		return nil
	}
	in := report.Install{
		Ready: f.install.Ready, Settled: timePtr(f.settling.Settled),
		SettleRestartedBy: f.settling.Restarts,
	}
	for _, w := range f.decision.Windows {
		if w.Name != verdict.Install || w.Start.IsZero() {
			continue
		}
		in.FirstObservation, in.Checks, in.Failed = timePtr(w.Start), w.Checks, w.Failed
		in.LastFailure = timePtr(w.LastFailure)
		in.SlowestMs, in.LagMs = floatPtr(w.SlowestMs, w.HasSlowest), floatPtr(w.LagMs, w.HasLag)
		in.FailedByClass = classCopy(w.ByClass)
		break
	}
	return &in
}

func reasonRecord(reason verdict.Reason, trs []transitionFacts) report.Reason {
	lines := strings.Split(strings.ReplaceAll(reason.Text, "\r\n", "\n"), "\n")
	out := report.Reason{
		Code: string(reason.Code), Verdict: string(reason.Verdict),
		Window: string(reason.Window), Text: lines[0], Decided: reason.Decided,
	}
	out.Detail = append(out.Detail, lines[1:]...)
	for _, t := range trs {
		if t.tr.Name != reason.Window {
			continue
		}
		switch reason.Code {
		case verdict.ProbeFailures:
			out.Detail = append(out.Detail, podLines(t)...)
		case verdict.TransitionStalled:
			out.Detail = append(out.Detail, t.tr.Incomplete...)
			if t.tr.LastEvent != "" {
				out.Detail = append(out.Detail, "the last event: "+t.tr.LastEvent)
			}
		case verdict.PodUnschedulable, verdict.CommandFailed, verdict.ConfigRejected,
			verdict.RunnerUnsupported, verdict.ClusterFailed, verdict.ChartFetchFailed,
			verdict.SetupFailed, verdict.InstallFailed, verdict.NothingWatched,
			verdict.WorkloadUnsupported, verdict.TargetUnsupported, verdict.ProbeNotStarted,
			verdict.ProbeExited, verdict.ProbeLineInvalid, verdict.SteadyNotClean,
			verdict.ProbeSilent, verdict.NoPodReplaced, verdict.RestartFailed,
			verdict.Interrupted, verdict.InternalError:
			// These codes take no detail lines from the transition.
		}
	}
	return out
}

// podLines returns the lines about the pods that were stopping and starting
// when the window's first failure came.
func podLines(t transitionFacts) []string {
	var lines []string
	for _, p := range t.stopping {
		lines = append(lines, "stopping then   "+podText(t.tr.Name, p, "told to stop"))
	}
	if len(t.stopping) == 0 {
		lines = append(lines, "stopping then   none")
	}
	for _, p := range t.starting {
		lines = append(lines, "starting then   "+podText(t.tr.Name, p, "created"))
	}
	if len(t.starting) == 0 {
		lines = append(lines, "starting then   none")
	}
	return lines
}

// podText names the pod and the release it ran. In the deploy an old pod ran
// the previous release; in the rollback the releases change sides. For any
// other window the pod's release is not named.
func podText(w verdict.WindowName, p watch.PodNote, what string) string {
	name := p.Name
	switch {
	case w == verdict.Deploy && p.Old, w == verdict.Rollback && !p.Old:
		name += " (previous release)"
	case w == verdict.Deploy, w == verdict.Rollback:
		name += " (candidate)"
	}
	return fmt.Sprintf("%s, %s %.1f s before", name, what, p.For.Seconds())
}

func windowRecord(w verdict.WindowResult) report.Window {
	out := report.Window{
		Name: string(w.Name), Start: timePtr(w.Start), End: timePtr(w.End),
		Result: string(w.Result), Checks: w.Checks, Failed: w.Failed, FailedAfterFinish: w.AfterFinish,
		CrossedStart: w.Crossed, FirstFailure: timePtr(w.FirstFailure),
		SlowestMs: floatPtr(w.SlowestMs, w.HasSlowest), LagMs: floatPtr(w.LagMs, w.HasLag),
		FailedByClass: classCopy(w.ByClass),
	}
	return out
}

// classCopy returns a copy of a window's classes, so that the record does not share the decision's
// map. A nil map stays nil.
func classCopy(byClass map[string]int) map[string]int {
	if byClass == nil {
		return nil
	}
	out := make(map[string]int, len(byClass))
	maps.Copy(out, byClass)
	return out
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// floatPtr returns v as a pointer when has is true, so that the record tells a figure of 0 from one
// the probe did not give, and nil otherwise.
func floatPtr(v float64, has bool) *float64 {
	if !has {
		return nil
	}
	return new(v)
}

// transitionRecords returns the transitions' records. A restart has no command: its record says
// whether the API server took the change instead (restartAnswer). A deploy and a rollback give
// their command's ending and no restart.
func transitionRecords(trs []transitionFacts) []report.Transition {
	var out []report.Transition
	for _, t := range trs {
		x := report.Transition{Name: string(t.tr.Name), Stalled: t.tr.Stalled, SettleRestartedBy: t.tr.SettleRestarts}
		if t.tr.Name == verdict.Restart {
			x.Restart = restartAnswer(t.restart)
		} else {
			x.Command = new(string(t.cmd.Ending))
		}
		for _, c := range t.tr.Workloads {
			w := report.Workload{
				Workload: c.Workload.String(), PodsAtStart: c.AtStart, PodsReplaced: c.Replaced,
				PodsCreated: c.Created, Added: c.Added, Removed: c.Removed, Probed: c.Probed,
			}
			if c.QuickestStop != 0 {
				ms := c.QuickestStop.Milliseconds()
				w.QuickestStopMs = &ms
			}
			x.Workloads = append(x.Workloads, w)
		}
		out = append(out, x)
	}
	return out
}

// restartAnswer is a restart's answer in result.json: "accepted" when the API server took every
// change, "refused" when it refused one, which the Restart names, and nil when there is no Restart
// yet, or the run's context cut it short or limits.timeout stopped it, so that the server refused
// nothing.
func restartAnswer(rs *watch.Restart) *string {
	switch {
	case rs == nil:
		return nil
	case rs.Accepted:
		return new("accepted")
	case rs.Workload != "":
		return new("refused")
	}
	return nil
}

// probeRecord returns the built-in probe's entry, with its counts, its stop and its notes as
// withStop gives them.
func probeRecord(f facts, h *config.HTTP, settings []report.Setting) report.Probe {
	var names []string
	for k := range h.Headers { // names only: a header's value is never read
		names = append(names, k)
	}
	sort.Strings(names)
	return withStop(f, report.Probe{
		Kind: "http", Target: "GET " + h.URL, Settings: settings, Headers: names,
		// On http there is no certificate to check, so none is left unchecked.
		CertificateChecked: new(certificateChecked(h.URL)),
		Notes:              f.target.Notes,
	})
}

// customRecord returns a custom probe's entry: its image as resolved, the names of its env
// entries in the configuration's order, and the counts of its command and args, never their
// values (section 8, "Secrets"). It has no settings and no certificate check, which the tool does
// not know (decision 9); its counts, its stop and its notes are as withStop gives them.
func customRecord(f facts, cu *config.Custom) report.Probe {
	var names []string
	for _, e := range cu.Env {
		names = append(names, e.Name)
	}
	return withStop(f, report.Probe{
		Kind: "custom", Target: cu.Image, EnvNames: names,
		CommandCount: len(cu.Command), ArgsCount: len(cu.Args), Notes: f.target.Notes,
	})
}

// withStop gives p the probe's counts and stop. When the tool asked the probe to stop and Stop
// returned no error, the counts and stopped_when_asked are those of its Facts. Otherwise
// stopped_when_asked is null, the counts are those that Counts gave, and a note after p's own
// says why (section 10).
func withStop(f facts, p report.Probe) report.Probe {
	if f.probeStop == asked {
		p.Lines, p.JSONLinesWithoutOK = f.probe.Lines, f.probe.JSONTextLines
		p.StoppedWhenAsked = new(f.probe.StoppedWhenAsked)
		return p
	}
	p.Lines, p.JSONLinesWithoutOK = f.probeLines, f.probeJSONText
	// A new slice, so that the target's own notes are not written into.
	p.Notes = append(append([]string(nil), p.Notes...), f.probeStop.note())
	return p
}

// note is the sentence of a probe entry whose stop the tool did not judge, and empty for asked,
// whose Facts say how the probe stopped.
func (p probeStop) note() string {
	switch p {
	case notAsked:
		return "the run was interrupted, so the tool did not ask the probe to stop"
	case cutBySignal:
		return "the run was interrupted while the tool waited for the probe to stop"
	case stopFailed:
		return "the tool failed while it stopped the probe"
	case asked:
		// No note: its Facts say how the probe stopped.
	}
	return ""
}

// certificateChecked says whether the probe checks a certificate. The scheme
// is read as the parser reads it, which lowercases it, so HTTPS:// counts. A
// URL that cannot be read counts as one whose certificate is not checked.
func certificateChecked(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && u.Scheme != "https"
}

func imageRecords(f facts) []report.Image {
	var names []string
	for name := range f.cfg.Images {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []report.Image
	for _, name := range names {
		digest := f.images[name].Digest
		im := report.Image{Name: name, Digest: digest}
		if digest != "" {
			for _, c := range f.install.Workloads {
				if hasDigest(c, digest) {
					im.RunBy = append(im.RunBy, report.RunBy{Workload: c.Workload.String(), Transition: "install"})
				}
			}
			for _, t := range f.transitions {
				for _, c := range t.tr.Workloads {
					if hasDigest(c, digest) {
						im.RunBy = append(im.RunBy, report.RunBy{Workload: c.Workload.String(), Transition: string(t.tr.Name)})
					}
				}
			}
		}
		out = append(out, im)
	}
	return out
}

func hasDigest(c watch.Count, digest string) bool {
	return slices.Contains(c.Digests, digest)
}
