package launch

import (
	"strconv"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// versionLocationRelPath is the committed version-location decision artefact.
const versionLocationRelPath = ".abcd/config/version-location.json"

// DryRunRequest is the input to a dry-run.
type DryRunRequest struct {
	RepoRoot string
	// Version is the release version this launch would publish, SUPPLIED by the
	// caller. adr-19 leaves no version key in the source tree, so there is
	// nothing here for the core to read: the version is a fact about the release
	// cut, and the front door that knows the cut injects it. Empty is honest —
	// it means the caller could not name one, and retention says so.
	Version      string
	ExistingTags []Semver // injected; nil → default `git tag -l v*` provider
	// Citations is the citation baseline's state, MEASURED by the caller.
	// Grading it needs internal/core/lint, which imports this package for its
	// semver — so the front door that holds both hands the result in as data
	// rather than this package reaching back. Nil means the repo has not armed
	// the citation gate.
	Citations *CitationPreflight
	// RateTable is the state of the rate table the tree carries, MEASURED by the
	// caller for the reason Citations is. Nil means the tree holds none.
	RateTable *RateTablePreflight
	// Receipts is the semantic-pass receipts' state, MEASURED by the caller for
	// the same reason as Citations: it needs a git rev-parse and a directory
	// read, and this package does not reach back through the front door. Nil
	// means the measurement was not taken, which the gate reports as such rather
	// than as an absence of receipts.
	Receipts *ReceiptPreflight
	// DocAudit is the documentation audit's result, MEASURED by the caller for
	// the same reason as Citations. Nil means the repository has not armed a
	// docs-lint configuration, which the gate reports as such.
	DocAudit *DocAuditPreflight
	// Parity is the parity diff's input: the previous release's tag and, when
	// the operator asked for it, the release-asset fetcher. Nil runs no diff.
	Parity *ParityInput
	// DeepSmoke is the isolated page runner the installability smoke's deep
	// tier renders every page through. Nil keeps the preview at the light tier:
	// the deep tier is opt-in here and always on in the cut.
	DeepSmoke PageRunner
	// Targets are the planned intents that name a release they must land by
	// (itd-2609212103572513), MEASURED by the caller for the reason Citations
	// is: reading them needs the intent store, which sits above this package.
	// The preview lists them and refuses nothing on them.
	Targets []TargetedIntent
	// MacOSSuite is the macOS suite's latest verdict on the default branch,
	// READ by the caller from what the scheduled refresh kept: the reader is
	// the reservation package's, which reaches this one through the changelog.
	// Nil reports the row not measured.
	MacOSSuite *MacOSSuitePreflight
}

// GateSummary records one gate's disposition.
type GateSummary struct {
	Name string `json:"name"`
	// Status is "ran", "not_implemented", "not_armed" (the repository has not
	// adopted what the gate reads) or "host-run".
	Status string `json:"status"`
	Detail string `json:"detail"`
	// Tier is what a finding in the row does: TierHardFail refuses, TierWarn
	// surfaces. Empty for a row whose refusals are reported elsewhere.
	Tier string `json:"tier,omitempty"`
	// Findings are the row's located concerns, each also carried as a line in
	// would_refuse_on (hard-fail) or warnings (warn).
	Findings []GateFinding `json:"findings,omitempty"`
}

// DryRunReport is the full dry-run preview. No artefact is written.
type DryRunReport struct {
	Version string `json:"version"`
	// Kind is the declared artefact kind the preview ran against.
	Kind ArtefactKind `json:"kind"`
	// ScannedTree names the tree the bundle and its scan cover: the plugin
	// payload, or the tree the release tag would archive.
	ScannedTree string             `json:"scanned_tree"`
	Bundle      Bundle             `json:"bundle"`
	Scan        scanner.ScanResult `json:"scan"`
	Lockstep    LockstepResult     `json:"lockstep"`
	Retention   RetentionPlan      `json:"retention"`
	Smoke       SmokeReport        `json:"smoke"`
	// DeepSmoke is the deep installability tier, present when it was asked for.
	DeepSmoke *DeepSmokeReport `json:"deep_smoke,omitempty"`
	// Parity is the file-level diff against the previous release's payload.
	Parity        *ParityReport `json:"parity,omitempty"`
	Gates         []GateSummary `json:"gates"`
	WouldPublish  bool          `json:"would_publish"` // always false in dry-run
	WouldRefuseOn []string      `json:"would_refuse_on,omitempty"`
	// GatesRunInCut reports whether `launch ship` runs the pre-flight checks by
	// itself here, which it does only where it renders the payload for a
	// published plugin archive. Where it is false, nothing in the cut refuses
	// on what WouldRefuseOn lists but the rate table's lines, which `launch
	// ship` judges whatever it renders (RateTableRefusals).
	GatesRunInCut bool `json:"gates_run_in_cut"`
	// Warnings are the warn-tier concerns: surfaced, refusing nothing unless
	// the repository configures the suite strict.
	Warnings []string `json:"warnings,omitempty"`
	// ReportPath is the repo-relative directory the front door wrote this
	// preview's pre-flight report into; ReportError says why it could not.
	ReportPath  string `json:"report_path,omitempty"`
	ReportError string `json:"report_error,omitempty"`
	// Targets lists every planned intent that names a release it must land by
	// and has not shipped (itd-2609212103572513): reported, never refused on.
	Targets []TargetedIntent `json:"targets,omitempty"`
}

// DryRun assembles the bundle, scans it, checks lockstep, previews retention and
// runs the pre-flight gate suite, then reports what a real ship WOULD refuse on.
// It ALWAYS returns exit-0 semantics: an error is returned only for a preflight
// fault (bad include config) that makes a report impossible — never on a
// finding. It writes nothing; the front door writes the pre-flight report.
func DryRun(req DryRunRequest) (DryRunReport, error) {
	var report DryRunReport

	// The declaration first: every read below is chosen by the declared kind,
	// and a repository that has not declared one is told where to, not handed
	// the first missing file a plugin-shaped read would trip on
	// (itd-2609150819432059 AC1).
	art, err := LoadArtefact(req.RepoRoot)
	if err != nil {
		return DryRunReport{}, err // preflight fault only
	}
	report.Kind = art.Kind
	report.Targets = req.Targets
	// A contract that cannot be read leaves this false; the lockstep check
	// reports the contract itself.
	if archive, err := DeclaresPluginArchive(req.RepoRoot); err == nil {
		report.GatesRunInCut = archive
	}

	bundle, tree, err := kindBundle(req.RepoRoot, art)
	if err != nil {
		return DryRunReport{}, err // preflight fault only
	}
	report.Bundle, report.ScannedTree = bundle, tree
	policy, err := kindGatePolicy(req.RepoRoot, art)
	if err != nil {
		return DryRunReport{}, err // preflight fault only
	}

	scan := scanBundle(req.RepoRoot, bundle)
	report.Scan = scan

	// The DEV polarity is the one the SOURCE TREE must satisfy: adr-19 keeps the
	// version keys out of the committed manifests, so a public check here would
	// accuse a correct repository of drift and prescribe the exact key the ADR
	// forbids. The public polarity belongs over the rendered payload, where
	// RenderPayload applies it to its own output.
	lockstep := kindLockstep(TreeDev, req.RepoRoot, art)
	report.Lockstep = lockstep

	report.Version = req.Version
	report.Retention = computeRetentionForReport(req.Version, req)

	// The smoke reads the RESOLVED BUNDLE, not the working tree: a file present
	// in the tree but excluded from the payload is exactly the break it exists
	// to catch. It subsumes itd-65's placeholder `plugin.json-parse` gate, which
	// asserted a strict subset of what the light tier asserts.
	// A kind that ships no plugin has no plugin surface to install, so the
	// smoke is not armed for it rather than failing on a manifest it never had.
	smoke := SmokeReport{Tier: SmokeTierLight, OK: true}
	smokeRow := pluginOnlyRow("installability-smoke", art.Kind)
	if art.IsPlugin() {
		smoke = SmokeLight(NewBundleTree(bundle))
		smokeRow = GateSummary{Name: "installability-smoke", Status: "ran", Detail: smokeDetail(smoke)}
	}
	report.Smoke = smoke

	// The preview has no override flag, so the dirty-tree gate runs at its
	// refusing default: a dirty tree is reported as what a cut would refuse on.
	suite := runGateSuite(suiteRequest{
		RepoRoot: req.RepoRoot, Bundle: bundle, Dirty: DirtyRefuse,
		DocAudit: req.DocAudit, Policy: policy, Kind: art.Kind, MacOS: req.MacOSSuite,
	})

	report.Gates = append([]GateSummary{
		{Name: "secret+pii-scan", Status: "ran", Detail: scanDetail(scan)},
		smokeRow,
	}, suite.Gates...)
	report.Gates = append(report.Gates,
		citationGate(req.Citations),
		rateTableGate(req.RateTable),
		// Reporting-only: the semantic passes are host-run and release.yml owns
		// the required-gates list, so this row never feeds WouldRefuseOn.
		receiptGate(req.Receipts),
	)

	switch {
	case req.DeepSmoke != nil && art.IsPlugin():
		deep := smokeDeepOverBundle(bundle, req.DeepSmoke)
		report.DeepSmoke = &deep
		report.Gates = append(report.Gates, deepSmokeGate(&deep))
	case req.DeepSmoke != nil:
		report.Gates = append(report.Gates, pluginOnlyRow("installability-smoke-deep", art.Kind))
	}
	switch {
	case req.Parity != nil && art.IsPlugin():
		parity := PayloadParity(req.RepoRoot, bundle, *req.Parity)
		report.Parity = &parity
		report.Gates = append(report.Gates, parityGate(&parity))
	case req.Parity != nil:
		report.Gates = append(report.Gates, pluginOnlyRow("payload-parity", art.Kind))
	}

	report.WouldRefuseOn = wouldRefuseOn(bundle, scan, lockstep, report.Retention, smoke)
	report.WouldRefuseOn = append(report.WouldRefuseOn, deepSmokeRefusals(report.DeepSmoke)...)
	report.WouldRefuseOn = append(report.WouldRefuseOn, parityRefusals(report.Parity)...)
	report.WouldRefuseOn = append(report.WouldRefuseOn, suite.Refusals...)
	report.WouldRefuseOn = append(report.WouldRefuseOn, citationRefusals(req.Citations)...)
	report.WouldRefuseOn = append(report.WouldRefuseOn, RateTableRefusals(req.RateTable)...)
	report.Warnings = suite.Warnings
	scanWarnings := exclusionWarnings(scan)
	report.Warnings = append(report.Warnings, scanWarnings...)
	if policy.StrictWarnings {
		report.WouldRefuseOn = append(report.WouldRefuseOn, strictReasons(scanWarnings)...)
	}
	report.WouldPublish = false
	return report, nil
}

// scanBundle adapts the bundle's Included files to the scanner and runs it.
// It is a variable so a test can keep the scan a render of this repository
// made, rather than scan the same payload a second time.
var scanBundle = func(repoRoot string, bundle Bundle) scanner.ScanResult {
	sc, err := scanner.New(repoRoot)
	if err != nil {
		return scanner.ScanResult{Unavailable: true, UnavailableReason: err.Error()}
	}
	files := make([]scanner.BundleFile, 0, len(bundle.Included))
	for _, f := range bundle.Included {
		files = append(files, scanner.BundleFile{LogicalPath: f.LogicalPath, ResolvedPath: f.ResolvedPath})
	}
	res, _ := sc.ScanBundle(files)
	return res
}

// computeRetentionForReport builds the retention preview, resolving the existing
// tag list from the injected slice or the default git provider.
func computeRetentionForReport(version string, req DryRunRequest) RetentionPlan {
	pub, err := ParseSemver(version)
	if err != nil {
		return RetentionPlan{
			Published: "v" + version, Refused: true,
			RefusalReason: "published version is not strict SemVer: " + version,
		}
	}
	existing := req.ExistingTags
	if existing == nil {
		// A listing that FAILED is not an empty release set: read as one, it
		// previews "nothing to prune" for a repository whose tags were never
		// seen, indistinguishable from a genuine nothing-to-prune (iss-194).
		tags, err := GitExistingTags(req.RepoRoot)
		if err != nil {
			return RetentionPlan{
				Published: pub.Tag(), Line: pub.Line(), Refused: true,
				RefusalReason: "the existing release tags could not be listed, so the plan cannot say what the release would prune: " + err.Error(),
			}
		}
		// A shallow checkout's listing SUCCEEDS but holds only the tags that
		// were fetched, so it is not the release set either
		// (iss-2609251238184553).
		if err := gitutil.RequireFullHistory(req.RepoRoot); err != nil {
			return RetentionPlan{
				Published: pub.Tag(), Line: pub.Line(), Refused: true,
				RefusalReason: "the tag listing is not known to be the release set (a shallow checkout's holds only the tags that were fetched), so the plan cannot say what the release would prune — fetch the full history and tags first: " + err.Error(),
			}
		}
		existing = tags
	}
	return ComputeRetention(pub, existing)
}

// ShallowCheckout reports whether the checkout at repoRoot is a shallow clone.
// A shallow clone's tag listing succeeds while holding only the tags that were
// fetched, so neither the retention plan nor the parity diff's baseline may
// read that listing as the release set. An error is a checkout whose shallowness
// git could not report, which a caller treats as shallow.
func ShallowCheckout(repoRoot string) (bool, error) {
	out, err := gitutil.Run(repoRoot, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return true, err
	}
	return out != "false", nil
}

// scanRefusals collects the secret/PII scan gate's refusals: scanner
// unavailability, secret/PII hard-fails, and fail-closed coverage gaps. It is
// the scan slice of wouldRefuseOn, extracted so the render's MATERIALISING path
// (PrecheckPayload) fails closed on exactly the same scan verdict the dry-run and
// ship gates report — one scanner, one notion of "what the scan refuses"
// (gh-328).
func scanRefusals(scan scanner.ScanResult) []string {
	var reasons []string
	if scan.Unavailable {
		reasons = append(reasons, "scanner unavailable: "+scan.UnavailableReason)
	}
	// Keyed on the findings kept rather than on HardFails: the augmenter gap
	// counts as a hard fail with no finding behind it and is refused below
	// under its own reason. The kept list holds the hard fails first, so it is
	// non-empty whenever a finding is one.
	if hardFailFindings(scan) > 0 {
		reasons = append(reasons, hardFailReason(scan))
	}
	// Fail closed on the coverage gap: any include-selected file the scanner
	// could not cover (unreadable, over the byte-scan cap, a non-regular leaf,
	// or binary without a reviewed skip) is refused rather than shipped raw,
	// and the reason travels with the path. "Some other file scanned" is not
	// coverage of the unscanned one, so a single scanned README cannot disarm
	// this (GHSA-5mmm-3whv-3rqp). Skip-listed files (scan.ScannedBinary) were
	// byte-scanned with the secret, harness-leak and long-literal identity
	// rules, no format decoded, so their plaintext regions are covered and
	// their findings arrive through HardFails like any other
	// (GHSA-9wv7-88w3-f77m). A container format abcd decodes
	// (scan.ContentDecoded) was opened as well and its entries scanned with
	// the same rules, so a token inside a gzip member, a zip entry or a PNG
	// zTXt chunk arrives through HardFails too. What remains
	// (scan.ContentUnverified) is what the decoder could not account for: a
	// format it cannot read (a JPEG entropy stream, a PDF, an mp4 box), a
	// stream a decode bound refused, or a file whose STRUCTURE did not add up
	// — an archive whose entries do not tile it, a tar entry padded with
	// something other than zeros, a header field carrying a member nothing
	// read. Those got the byte scan alone and, per iss-2608291832160371, do
	// not refuse on their own. A file an unreviewed skip alone matched (a skip
	// fragment, or an extension or filename the repository's config adds) is
	// in scan.Unscanned and refuses below, while a file a declared exclusion
	// matched (scan.Excluded) was left out by choice, its reason recorded,
	// and does not (iss-2610090821506490). The gate row counts that tier apart from the decoded
	// one rather than folding the two into a single green, and the scan
	// result carries each unverified path's reason and detected format.
	for _, p := range scan.Unscanned {
		// The augmenter the repository configured (gitleaks) did not run over
		// the payload, its binary not installed: the payload is short of the
		// coverage the repository asked for, and the release refuses on it
		// (the 2026-09-25 ruling on iss-2608291814575788).
		if p == scanner.AugmenterGapPath {
			reasons = append(reasons, "the scanner augmenter this repository configured did not run over the payload "+
				"(fail-closed coverage gap): "+scan.UnscannedWhy[p])
			continue
		}
		reason := "unscanned payload file (fail-closed coverage gap): " + p
		if why := scan.UnscannedWhy[p]; why != "" {
			reason += " (" + why + ")"
		}
		reasons = append(reasons, reason)
	}
	return reasons
}

// exclusionWarnings is the scan's warn tier: every declared exclusion
// fragment that matched no payload file. Such a fragment leaves nothing out,
// so a typo'd one reads as working while the files it was meant for are
// scanned, and one left behind by a rename stands ready to exclude whatever
// next takes the name (iss-2610120929469571). Warn-tier like the suite's
// warnings: surfaced on every path that reports the scan, and a refusal under
// strict_warnings (strictReasons).
func exclusionWarnings(scan scanner.ScanResult) []string {
	var out []string
	for _, frag := range scan.UnmatchedExclusions {
		out = append(out, "secret+pii-scan: the exclusion fragment "+strconv.Quote(frag)+
			" in .abcd/config/pii.json matched no payload file, so it leaves nothing out; correct it or remove it")
	}
	return out
}

// strictReasons is the refusal each warning becomes under strict_warnings,
// spelled as the gate suite spells its own.
func strictReasons(warnings []string) []string {
	out := make([]string, 0, len(warnings))
	for _, w := range warnings {
		out = append(out, "strict "+w)
	}
	return out
}

// wouldRefuseOn collects everything a real ship WOULD block on: scan hard-fails,
// bundle rejections, lockstep drift/unreadable, retention refusal, and an
// uninstallable declared surface.
func wouldRefuseOn(bundle Bundle, scan scanner.ScanResult, lockstep LockstepResult, retention RetentionPlan, smoke SmokeReport) []string {
	reasons := scanRefusals(scan)
	for _, r := range bundle.Rejected {
		reasons = append(reasons, "bundle rejected: "+r.LogicalPath+" ("+string(r.Reason)+")")
	}
	if lockstep.Unreadable {
		reasons = append(reasons, "lockstep contract unreadable: "+lockstep.Detail)
	}
	for _, d := range lockstep.Drifts {
		reasons = append(reasons, "lockstep drift: "+d)
	}
	if retention.Refused {
		reasons = append(reasons, "retention refused: "+retention.RefusalReason)
	}
	reasons = append(reasons, smokeRefusals(smoke)...)
	return reasons
}

func hardFailReason(scan scanner.ScanResult) string {
	return "secret/PII hard-fail findings: " + itoa(hardFailFindings(scan))
}

// hardFailFindings counts the hard-fail findings the scan kept.
func hardFailFindings(scan scanner.ScanResult) int {
	n := 0
	for _, f := range scan.Findings {
		if f.Severity == scanner.SeverityHardFail {
			n++
		}
	}
	return n
}

func scanDetail(scan scanner.ScanResult) string {
	if scan.Unavailable {
		return "unavailable: " + scan.UnavailableReason
	}
	return "scanned " + itoa(scan.FilesScanned) + " files with the full rule set, " +
		itoa(len(scan.ScannedBinary)) + " binary (byte rules only), " +
		itoa(len(scan.ContentDecoded)) + " decoded (entries scanned), " +
		itoa(len(scan.ContentUnverified)) + " compressed (not content-verified), " +
		excludedDetail(scan) + itoa(scan.HardFails) + " hard-fails"
}

// excludedDetail counts the files a declared exclusion left out, apart from
// every scanned tier, when there are any.
func excludedDetail(scan scanner.ScanResult) string {
	if len(scan.Excluded) == 0 {
		return ""
	}
	return itoa(len(scan.Excluded)) + " excluded by choice, "
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
