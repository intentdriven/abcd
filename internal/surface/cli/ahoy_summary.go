package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The detail flags of bare `abcd ahoy`: --list prints the whole detection as
// it always was, --show <part> one part of it.
const (
	ahoyListFlag = "list"
	ahoyShowFlag = "show"
)

// ahoyShowParts is every value --show takes: every gap with its step, and the
// banlist's hooks, layers and reach.
var ahoyShowParts = []string{"gaps", "banlist"}

// ahoyInstallRow is the row every gap an install closes is counted in.
const ahoyInstallRow = "Set up by ahoy install"

// ahoyGapRow is a gap no install closes as a row of the summary: a few words
// for what it is, and the command or step that clears it. A gap this table
// does not name keeps its own title, cut to fit, and points at its step in
// the detail.
func ahoyGapRow(g ahoy.Gap) (label, cmd string) {
	detail := "abcd ahoy --" + ahoyShowFlag + " gaps"
	switch {
	case g.ID == "plugin.root_missing":
		return "Plugin not found", "reinstall the abcd plugin"
	case g.ID == ahoy.ProviderAdapterGapID:
		return "Model service, optional", "abcd ahoy connect"
	case g.ID == ahoy.ProviderAdapterRefusedGapID:
		return "Model service refused", "abcd ahoy --providers"
	case g.ID == ahoy.ProviderAdapterRouteSkippedGapID:
		return "Model route skipped", "abcd ahoy --providers"
	case g.ID == ahoy.StoreWorktreeUnlinkedGapID:
		return "Worktree unlinked", detail
	case g.ID == ahoy.FilterRootsIgnoredGapID:
		return "Filter roots ignored", detail
	case g.ID == ahoy.MainCheckoutBehindGapID:
		return "Main checkout behind", detail
	case g.ID == ahoy.StatusLineUntrustedGapID:
		return "Status line untrusted", detail
	case strings.HasPrefix(g.ID, ahoy.HarnessStrayHookGapPrefix+"."):
		return "Stray harness hooks", detail
	}
	label = g.Title
	if label == "" {
		label = g.ID
	}
	if !g.Required {
		label += ", optional"
	}
	return label, detail
}

// ahoyGapGroups is the gaps as summary rows by what clears them: every gap
// an install closes in one row, every other gap in the row of its own step,
// two gaps with one label and step sharing it; largest first.
func ahoyGapGroups(gaps []ahoy.Gap) []summary.Group {
	var out []summary.Group
	index := map[string]int{}
	add := func(label, cmd string) {
		key := label + "\x00" + cmd
		if i, ok := index[key]; ok {
			out[i].Count++
			return
		}
		index[key] = len(out)
		out = append(out, summary.Group{Label: label, Count: 1, Sub: cmd})
	}
	for _, g := range gaps {
		if g.Resolvable {
			add(ahoyInstallRow, "abcd ahoy install")
			continue
		}
		add(ahoyGapRow(g))
	}
	// Stable, so rows of one count keep the order the detection found them.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Count > out[j-1].Count; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// ahoyGuardWarning is the guard's health as a warning, or "" when it is armed
// and whole.
func ahoyGuardWarning(h *ahoy.GuardHealth) summary.Warning {
	switch {
	case h == nil:
		return summary.Warning{}
	case h.Healthy() && h.Disabled:
		return summary.Warning{Text: "Guard switched off"}
	case h.Healthy() && h.RepoOverridesDropped:
		return summary.Warning{Text: "Guard overrides dropped"}
	case h.Healthy():
		return summary.Warning{}
	case !h.PluginRootResolved:
		return summary.Warning{Text: "Guard not checked"}
	}
	return summary.Warning{Text: "Guard not armed", Sub: "abcd ahoy install"}
}

// ahoySummary is bare ahoy's text: short warnings for what was not checked or
// is out of date, how far the binary is behind what it is compared with, and
// the gaps by what clears them, largest first, every gap in a row with its
// command; the install as the command to run while one is waiting.
func ahoySummary(out ahoyOutput, vin ahoy.VintageStatus) summary.Model {
	res := out.DetectionResult
	m := summary.Model{Title: summary.Title{Name: "abcd ahoy"}}
	switch res.FolderKind {
	case ahoy.UnmanagedRepo:
		m.Title.Mode = "not adopted"
	case ahoy.UnmanagedFolder:
		m.Title.Mode = "not a git repository"
	}
	if res.RootSHA == "" && res.RepoIdentity.RootErr() != nil {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Root commit not read", Sub: "abcd ahoy"})
	}
	if res.FolderKind != ahoy.UnmanagedFolder {
		if w := ahoyGuardWarning(res.Guard); w.Text != "" {
			m.Warnings = append(m.Warnings, w)
		}
	}
	if out.SupersededRoot != "" {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Plugin folder superseded", Sub: "abcd ahoy --list"})
	}
	tip := vin.Source == ahoy.VintageSourceCheckoutTip
	switch vin.Report.Outcome {
	case vintage.Fresh:
		noun, sub := "versions behind", "the plugin pin"
		if tip {
			noun, sub = "commits behind", "the checkout tip"
		}
		m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkPositive, Count: 0, Noun: noun, Sub: sub})
	case vintage.Stale:
		if tip {
			m.Warnings = append(m.Warnings, summary.Warning{Text: "Binary behind the checkout tip", Sub: "make build"})
		} else {
			m.Warnings = append(m.Warnings, summary.Warning{Text: "Binary differs from its plugin pin", Sub: "abcd update --check"})
		}
	default:
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Binary version not compared"})
	}

	groups := ahoyGapGroups(res.Gaps)
	head := summary.Headline{Mark: summary.MarkPositive, Label: "Gaps", Count: len(res.Gaps), Groups: groups}
	if len(res.Gaps) > 0 {
		head.Mark = summary.MarkNegative
	}
	m.Headlines = []summary.Headline{head}
	switch {
	case res.FolderKind == ahoy.UnmanagedFolder:
	case res.FolderKind == ahoy.UnmanagedRepo:
		m.Run.Command = "abcd ahoy install"
	case len(groups) > 0:
		for _, g := range groups {
			if g.Label == ahoyInstallRow {
				m.Run.Command = g.Sub
			}
		}
		if m.Run.Command == "" && strings.HasPrefix(groups[0].Sub, "abcd ") {
			m.Run.Command = groups[0].Sub
		}
	}
	return m
}

// renderAhoyShow prints one part of bare ahoy's detection under the title
// block: every gap's title with its step, or the banlist's lines and reach.
func renderAhoyShow(w io.Writer, res ahoy.DetectionResult, part string) {
	writeSummary(w, summary.Model{Title: summary.Title{Name: "abcd ahoy", Mode: part}}, false)
	switch part {
	case "gaps":
		if len(res.Gaps) == 0 {
			fmt.Fprintln(w, "  none")
		}
		for _, g := range res.Gaps {
			fmt.Fprintf(w, "  %s\n", summary.AtMargin(termsafe.SanitizeLine(g.Title), summaryFrame(w, false)))
			step := strings.TrimSpace(g.FixHint)
			if g.Resolvable {
				step = "abcd ahoy install"
			}
			if step != "" {
				fmt.Fprintf(w, "    %s\n", summary.Whole(termsafe.SanitizeLine(step)))
			}
		}
	case "banlist":
		if res.Banlist == nil {
			fmt.Fprintln(w, "  not read")
			return
		}
		for _, line := range banlistHealthLines(*res.Banlist) {
			fmt.Fprintf(w, "  %s\n", summary.Whole(termsafe.SanitizeLine(line)))
		}
		fmt.Fprintf(w, "  reach: %s\n", summary.Whole(termsafe.SanitizeLine(res.Banlist.Reach)))
	}
}
