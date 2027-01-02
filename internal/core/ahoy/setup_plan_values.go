package ahoy

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The plan's defaults are said as the run will write them (setup_plan.go): a
// default the run writes nothing for is left out, and one a flag, an answers
// file or the repository settles differently is listed with that value
// (iss-2612301119044112).

// AnswerSheet is a prompter whose answers were written down before the run:
// an answers file. The plan lists the values it gives in place of the
// defaults, and a yes to the plan takes a default only where it gives none.
type AnswerSheet interface {
	SheetAnswer(id string) (string, bool)
}

// sheetAnswer is what p's answers file answers id with, where p has one.
func sheetAnswer(p Prompter, id string) (string, bool) {
	s, ok := p.(AnswerSheet)
	if !ok {
		return "", false
	}
	v, ok := s.SheetAnswer(id)
	return strings.TrimSpace(v), ok
}

// PlanDefaultAnswer is the value a yes to the plan takes for the value
// question key where its default is the same in every repository, and false
// for a question the plan takes no default for.
func PlanDefaultAnswer(key string) (string, bool) {
	switch {
	case key == "visibility":
		return visibilityDefault, true
	case key == "docs_target":
		return docsTargetDefault, true
	case key == "scan_deep":
		return scanDeepDefault, true
	case key == emDashPromptKey:
		return "warning", true
	case key == artefactKindKey:
		return artefactKindDefault, true
	case key == ReadmePromptKey:
		return "yes", true
	case strings.HasPrefix(key, elementPromptPrefix):
		return "on", true
	case strings.HasPrefix(key, conventionsRetirePromptPrefix):
		return retireKeep, true
	}
	return "", false
}

// planFacts is what the plan reads to say what a yes to it will write.
type planFacts struct {
	cwd    string
	det    DetectionResult
	opts   InstallOptions
	target string
	p      Prompter
	// gaps is the gaps the run can close, and raised every gap detection
	// raised.
	gaps, raised map[string]bool
	stored       InstallConfig
	// unread is that the settings file cannot be parsed.
	unread bool
	// present is the kinds of change the run can approve; ignoreItem, guard
	// and entry are what it will write (setup_plan_writes.go).
	present    map[GapCategory]bool
	ignoreItem string
	guard      banlistWrites
	entry      entryChanges
}

func newPlanFacts(cwd string, det DetectionResult, opts InstallOptions, target string, p Prompter) planFacts {
	f := planFacts{cwd: cwd, det: det, opts: opts, target: target, p: p, gaps: map[string]bool{}, raised: gapIDSet(det.Gaps)}
	for _, g := range det.Gaps {
		if g.Resolvable {
			f.gaps[g.ID] = true
		}
	}
	// A config that cannot be parsed stores nothing the plan can read; the
	// run refuses it, says so, and makes no change that rests on a setting.
	if ic, err := loadPersistedInstallConfig(cwd); err == nil {
		f.stored = *ic
	} else {
		f.unread = true
	}
	f.present, _ = presentCategories(approvalGaps(cwd, det, opts, target), overrideChanges(cwd, opts.ValueOverrides))
	var ignore []byte
	f.ignoreItem, ignore = f.judgeIgnore()
	f.guard = f.judgeGuard(ignore)
	f.entry = f.judgeEntry()
	return f
}

// value is what the run writes for the value question key: the flag's, else
// the answers file's, else def; "" where the file leaves it undecided.
func (f planFacts) value(key string, choices []string, def string) string {
	if v := f.opts.ValueOverrides[key]; inSet(v, choices) {
		return v
	}
	if v, ok := sheetAnswer(f.p, key); ok {
		if inSet(v, choices) {
			return v
		}
		return ""
	}
	return def
}

// visibility is the visibility in force once the run has saved its settings,
// or "" where the run can read no settings and so saves none.
func (f planFacts) visibility() string {
	if f.unread {
		return ""
	}
	if v := f.opts.ValueOverrides["visibility"]; inSet(v, visibilityChoices) {
		return v
	}
	if f.stored.Visibility != "" {
		return f.stored.Visibility
	}
	return f.value("visibility", visibilityChoices, visibilityDefault)
}

// takes reports whether a yes to the plan takes the offer id: an answers file
// that answers it decides it instead.
func (f planFacts) takes(id string) bool {
	v, ok := sheetAnswer(f.p, id)
	return !ok || v == "yes"
}

// deepScan is the deep secret scan's value as the run saves it, and false
// where the run saves none (stepConfigValues, collectMissingValues).
func (f planFacts) deepScan() (string, bool) {
	settings := f.gaps["config.visibility_missing"] || f.gaps["config.docs_target_missing"] ||
		f.gaps["config.oracle_backend_missing"] || f.gaps["config.scan_deep_missing"] ||
		overridesWouldChange(f.cwd, f.opts.ValueOverrides)
	if !settings || f.stored.ScanDeep != nil {
		return "", false
	}
	if v := f.opts.ValueOverrides["scan_deep"]; inSet(v, scanDeepChoices) {
		return v, true
	}
	if f.visibility() != "private" || !onPath(f.cwd, "trufflehog") {
		return "", false
	}
	v := f.value("scan_deep", scanDeepChoices, scanDeepDefault)
	return v, v != ""
}

// planned is the default d as a yes to the plan writes it, and false where it
// writes nothing for it.
func (f planFacts) planned(gap string, d PlanDefault) (PlanDefault, bool) {
	present := f.gaps[gap]
	// docs_target and scan_deep are settings the run saves.
	if f.unread && (d.Key == "docs_target" || d.Key == "scan_deep") {
		return d, false
	}
	switch d.Key {
	case "visibility":
		v := f.visibility()
		if v == "public" {
			d.Value, d.ChangeWith = "public: not committed with your code", "abcd ahoy install --visibility private"
		}
		return d, present && v != ""
	case "docs_target":
		v := f.value("docs_target", docsTargetWritable, docsTargetDefault)
		if v == "agents_md" {
			d.Value, d.ChangeWith = "agents_md: a short block in AGENTS.md", "abcd ahoy install --docs-target skip"
		}
		return d, present && v != ""
	case "scan_deep":
		v, saved := f.deepScan()
		if v == "true" {
			d.Value, d.ChangeWith = "on", "abcd ahoy install --scan-deep false"
		}
		return d, saved
	case emDashPromptKey:
		if v, ok := sheetAnswer(f.p, emDashPromptKey); ok {
			if sev, known := emDashSeverityFor(v); known && sev == "blocker" {
				d.Value = "blocking, in a new documentation check file"
			}
		}
		// The rule is written only with a new documentation check file.
		return d, f.guard.publicFamily
	case artefactKindKey:
		kinds := make([]string, len(launch.ArtefactKinds))
		for i, k := range launch.ArtefactKinds {
			kinds[i] = string(k)
		}
		if v := f.value(artefactKindKey, kinds, artefactKindDefault); v != "" {
			d.Value = v
		}
		if hasPluginManifest(f.cwd) {
			d.Value = string(launch.KindPlugin)
		}
		return d, present
	case OracleRoutingMachineGapID, OracleRoutingRepoGapID:
		return d, present && f.takes(d.Key)
	case DrainRuleOfferGapID:
		// Asked only of a person at a terminal, and never answered from a
		// file (stepDrainRule).
		return d, present && atTerminal(f.p)
	case ReadmePromptKey:
		return f.readmeDefault(present, d)
	case elementPromptPrefix + "*":
		// An answers file may turn a part off.
		var off []string
		for _, k := range statusline.AskedKeys() {
			if v, ok := sheetAnswer(f.p, elementPromptPrefix+string(k)); ok && strings.EqualFold(strings.TrimSpace(v), "off") {
				off = append(off, string(k))
			}
		}
		if len(off) > 0 {
			d.Value = "all on but " + planJoin(off)
		}
		_, download := downloadOffer(f.cwd, f.det, f.opts, f.target)
		return d, present && f.takes(StatusLineOfferGapID) && statusLineReachable(f.cwd, f.det, f.opts, f.target, download)
	case conventionsRetirePromptPrefix + "*":
		return d, present && atTerminal(f.p)
	}
	return d, present
}

// readmePartWords is each README part in the words the plan names it by.
var readmePartWords = map[string]string{
	"release-badge": "the release badge",
	"build-badge":   "the build badge",
	"abcd-badge":    "the managed-with-abcd badge",
	"licence":       "the licence line",
	"links":         "the links",
	"contents":      "the table of contents",
}

func readmePartPhrase(names []string) string {
	words := make([]string, len(names))
	for i, n := range names {
		words[i] = readmePartWords[n]
	}
	return planJoin(words)
}

// readmeDefault is the README line: the parts the run puts into README.md,
// from --readme-parts or from the defaults the question takes at a terminal,
// and the ones of those it does not write here.
func (f planFacts) readmeDefault(gap bool, d PlanDefault) (PlanDefault, bool) {
	ans, err := loadReadmeAnswer(f.cwd, f.opts.ReadmeParts)
	if err != nil {
		return d, false
	}
	vis := f.visibility()
	var parts []string
	switch {
	case ans.flagSet:
		parts = ans.flag
	case ans.storedSet || !atTerminal(f.p) || !gap && !f.det.readmeUnoffered || readmeNothingToOffer(f.cwd, vis):
		// Listed only where the run asks, at the visibility it will save
		// (asksReadme, askReadme).
		return d, false
	default:
		for _, name := range readmePartOrder {
			if readmePartOn[name] && (vis == "public" || !readmeForgeBadge(name)) {
				parts = append(parts, name)
			}
		}
	}
	path := filepath.Join(f.cwd, readmeFileName)
	_, want := readmeDerive(f.cwd, parts, vis)
	out, res, err := planReadmeFile(path, want)
	if err != nil {
		d.Value = "none: README.md is left as it is"
		return d, true
	}
	if !res.Wrote {
		if out, err = fsutil.ReadGuarded(path, maxAhoyFileBytes); err != nil {
			out = nil
		}
	}
	doc := parseReadmeParts(out)
	var written, omitted []string
	for _, name := range readmePartOrder {
		if !slices.Contains(parts, name) {
			continue
		}
		if _, ok := doc.find(name); ok {
			written = append(written, name)
		} else {
			omitted = append(omitted, name)
		}
	}
	d.Value = "none"
	if len(written) > 0 {
		d.Value = readmePartPhrase(written)
		if res.Created {
			d.Value += ", in a new README.md"
		}
	}
	if len(omitted) > 0 {
		d.Value += "; not written here: " + readmePartPhrase(omitted)
	}
	return d, true
}

// planReadmeRewrite is the plan's line for the README parts already chosen,
// which a run brings up to date with no question.
const planReadmeRewrite = "update the parts of README.md that abcd keeps current"

// rewritesReadme reports whether the run changes README.md from the parts
// already chosen.
func (f planFacts) rewritesReadme() bool {
	ans, err := loadReadmeAnswer(f.cwd, f.opts.ReadmeParts)
	if err != nil || ans.flagSet || !ans.storedSet || ans.storedBad != "" {
		return false
	}
	_, want := readmeDerive(f.cwd, ans.stored, f.visibility())
	_, res, err := planReadmeFile(filepath.Join(f.cwd, readmeFileName), want)
	return err == nil && res.Wrote
}
