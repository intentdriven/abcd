package changelog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// Derivation is the deterministic outcome of a release cut: what the next
// version is, which records decide it, and — when it cannot be decided — why.
//
// A refusal is modelled as a VALUE, not an error, in the same shape as
// launch.RetentionPlan: "this cut cannot be derived" is a legitimate result a
// read-only preview must render, not an exceptional failure. Errors are reserved
// for "the repository could not be read at all".
//
// Three states are deliberately distinguishable, because a caller that conflated
// them would write a wrong CHANGELOG heading:
//
//	Refused          — do not derive; RefusalReason says what to fix.
//	!Refused, !Bumped — nothing to release; write no heading.
//	!Refused, Bumped  — Next/NextTag are the release.
type Derivation struct {
	// Base is the version of the anchor tag the cut is measured from.
	Base launch.Semver
	// BaseTag is Base as a git tag ("v0.3.0"), empty when no anchor resolved and
	// in a repository's first release, which is measured from nothing.
	BaseTag string
	// Records is the cut: what entered and left the terminal record folders.
	Records RecordSet
	// Bump is the strongest impact in the cut — the judgement that decides the
	// version. ImpactInternal means nothing user-facing shipped.
	Bump Impact
	// Next is the derived version; only meaningful when Bumped.
	Next launch.Semver
	// NextTag is Next as a git tag, empty when nothing is released.
	NextTag string
	// Bumped reports whether the cut moves the version at all.
	Bumped bool
	// Refused reports that the cut must not be derived.
	Refused bool
	// RefusalKind classifies the refusal for a caller that must act on it. The
	// prose in RefusalReason is for a human; this is for the ship verb, which
	// decides whether to name a record, a version, or a missing tag — and must
	// not pattern-match English to tell them apart.
	RefusalKind RefusalKind
	// RefusalReason names what to fix; empty unless Refused.
	RefusalReason string
}

// RefusalKind is the machine-readable classification of a derivation refusal.
// The string values are what a machine-readable front door emits, so renaming a
// constant is safe and changing a value is a contract change.
type RefusalKind string

// The refusal kinds, one per fail-closed case in Derive.
const (
	// RefusalNone is the zero value: this derivation did not refuse.
	RefusalNone RefusalKind = ""
	// RefusalNoReleaseTag: no immutable base to measure the cut from.
	RefusalNoReleaseTag RefusalKind = "no-release-tag"
	// RefusalNoChangelog: there is no file to write the dated section into,
	// and, with no tag, nothing to show that nothing was ever released.
	RefusalNoChangelog RefusalKind = "no-changelog"
	// RefusalReleaseInFlight: the newest CHANGELOG heading is ahead of the
	// newest tag, so a release is between its merge and its tag.
	RefusalReleaseInFlight RefusalKind = "release-in-flight"
	// RefusalUnlabelledRecord: a record ADDED by the cut carries no valid impact.
	RefusalUnlabelledRecord RefusalKind = "unlabelled-record"
	// RefusalUncommittedRecords: the working tree's terminal record folders
	// differ from HEAD, which is where the cut reads them.
	RefusalUncommittedRecords RefusalKind = "uncommitted-records"
)

// Derive runs the whole deterministic release derivation over the repository at
// root and writes nothing. It is the one composition of this package's parts:
// resolve the anchor tag, refuse a release already in flight, diff the record
// end-states, then apply the version policy to the strongest impact in the cut.
//
// A repository that has never released (FirstRelease) is measured from 0.0.0
// and no tag: every record in the terminal folders is the release's contents.
//
// It refuses (rather than deriving a number that would be wrong) in five cases,
// each fail-closed:
//
//   - No tag of any name and no CHANGELOG.md, committed and in the working tree
//     (no-changelog). The changelog is what to put right, and no tag.
//   - No release tag where a release may exist. There is no immutable base;
//     inventing one would report every record ever written as this release's
//     contents.
//   - The newest CHANGELOG heading is ahead of the newest tag. auto-release.yml
//     tags AFTER the ship PR merges, so this is the post-merge/pre-tag window:
//     the heading and the tag describe different releases and the base is
//     mismatched. The next cut derives correctly once the tag lands.
//   - A record ADDED by the cut carries no valid impact. An unlabelled record
//     ranks below every real impact, so deriving over it would silently
//     under-bump a release that may contain a break. The lints gate this at the
//     record lifecycle; this is the backstop at the cut, and it names both the
//     record and the file to edit. The removed side cannot refuse — its blob is
//     read from the anchor tag's immutable tree, so an unlabelled one is
//     unfixable by definition (see RecordSet.UnlabelledAdded).
//   - The working tree's terminal record folders differ from HEAD. The cut is
//     read at HEAD, so a spec close or an issue resolve left uncommitted would
//     be silently missing from a cut that otherwise looks plausible — the
//     v0.13.0 near-miss (iss-2610050259118177). Every path is named. Dirt
//     outside those folders is not the derivation's concern: the ship's
//     pre-flight dirty-tree gate judges the whole tree before it writes.
func Derive(root string) (Derivation, error) {
	var d Derivation

	base, hasTag, err := LatestReleaseTag(root)
	if err != nil {
		return Derivation{}, err
	}
	if !hasTag {
		first, err := FirstRelease(root)
		if err != nil {
			return Derivation{}, err
		}
		if !first {
			without, err := lacksChangelog(root)
			if err != nil {
				return Derivation{}, err
			}
			if without {
				reason, err := NoChangelogReason(root, false)
				if err != nil {
					return Derivation{}, err
				}
				return refuse(d, RefusalNoChangelog, reason), nil
			}
			advice, err := noTagAdvice(root)
			if err != nil {
				return Derivation{}, err
			}
			return refuse(d, RefusalNoReleaseTag, "no release tag found — a cut needs an immutable base: "+advice), nil
		}
	} else {
		d.Base, d.BaseTag = base, base.Tag()
		inFlight, reason, err := releaseInFlight(root, base)
		if err != nil {
			return Derivation{}, err
		}
		if inFlight {
			return refuse(d, RefusalReleaseInFlight, reason), nil
		}
	}

	records, err := ShippedSince(root, d.BaseTag)
	if err != nil {
		return Derivation{}, err
	}
	d.Records = records

	// After the records are read, so a refused cut still shows the committed
	// set the operator is about to change; before the impact check, because an
	// uncommitted move means that set is not the release's at all.
	uncommitted, err := uncommittedRecords(root)
	if err != nil {
		return Derivation{}, err
	}
	if len(uncommitted) > 0 {
		return refuse(d, RefusalUncommittedRecords, uncommittedReason(uncommitted)), nil
	}

	if unlabelled := records.UnlabelledAdded(); len(unlabelled) > 0 {
		names := make([]string, 0, len(unlabelled))
		for _, rec := range unlabelled {
			names = append(names, rec.ID+" ("+rec.Path+": "+rec.ImpactErr+")")
		}
		return refuse(d, RefusalUnlabelledRecord, "records added by the cut carry no valid impact: "+strings.Join(names, "; ")), nil
	}

	d.Bump = records.Impact()
	next, bumped := DeriveNext(base, d.Bump)
	if bumped {
		d.Next, d.NextTag, d.Bumped = next, next.Tag(), true
	}
	return d, nil
}

// FirstRelease reports whether the repository has never released, asked where
// it holds no release tag. It takes positive evidence and answers false on any
// doubt: the clone is complete (a shallow one holds neither all its tags nor
// its history), it has no tag of any name (a release spelt another way), and
// CHANGELOG.md, committed and in the working tree alike, opens an
// `## [Unreleased]` section, holds no other `## ` heading and names no version
// number in a heading of any level.
func FirstRelease(root string) (bool, error) {
	tags, err := gitutil.Run(root, "for-each-ref", "--count=1", "--format=%(refname)", "refs/tags")
	if err != nil {
		return false, fmt.Errorf("listing tags: %w", err)
	}
	shallow, err := isShallow(root)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(tags) != "" || shallow {
		return false, nil
	}
	working, err := fsutil.ReadGuarded(filepath.Join(root, "CHANGELOG.md"), MaxChangelogBytes)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if atHead, err := changelogAtHead(root); err != nil || !atHead {
		return false, err
	}
	committed, err := gitutil.RunCappedAsStored(root, MaxChangelogBytes, "cat-file", "blob", "HEAD:CHANGELOG.md")
	if err != nil {
		return false, fmt.Errorf("reading CHANGELOG.md at HEAD: %w", err)
	}
	return namesNoRelease(string(working)) && namesNoRelease(committed), nil
}

var (
	versionNumberRe = regexp.MustCompile(`[0-9]+\.[0-9]+`)
	// underlineRe is the line that makes the line above it a heading.
	underlineRe = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t\r]*$`)
)

// namesNoRelease reports whether a CHANGELOG opens an [Unreleased] section,
// holds no other second-level heading and has no heading, at any level, that
// holds a version number.
func namesNoRelease(content string) bool {
	lines := strings.Split(content, "\n")
	if _, _, found := UnreleasedSection(lines); !found {
		return false
	}
	for i, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "## ") && !strings.HasPrefix(line, unreleasedHeading) {
			return false
		}
		heading := strings.HasPrefix(strings.TrimLeft(line, " "), "#") ||
			i+1 < len(lines) && underlineRe.MatchString(lines[i+1])
		if heading && versionNumberRe.MatchString(line) {
			return false
		}
	}
	return true
}

// NoChangelogReason is what a cut with no CHANGELOG.md to write into is told,
// by which copy is missing. A committed file is restored, not written over, by a
// path git reads from the top of the tree whatever folder the person is in. Where
// no release tag exists (tagged false) a project that released without one is
// told so before a new file makes its cut a first release.
func NoChangelogReason(root string, tagged bool) (string, error) {
	committed, err := changelogAtHead(root)
	if err != nil {
		return "", err
	}
	if committed {
		return "CHANGELOG.md is committed and missing from the working tree, and the cut writes the dated section " +
			"into it: restore it with `git restore --source=HEAD --staged --worktree :/CHANGELOG.md` and cut again", nil
	}
	reason := "there is no CHANGELOG.md, which the cut writes the dated section into: create it at " +
		"the repository root holding the one line `## [Unreleased]`, commit it and cut again"
	if _, err := os.Lstat(filepath.Join(root, "CHANGELOG.md")); err == nil {
		reason = "CHANGELOG.md is written and not committed, and the cut reads it at HEAD: commit it and cut again"
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if !tagged {
		reason += "; if this project has released before, fetch its tags or tag that release's commit first"
	}
	return reason, nil
}

// changelogAtHead reports whether HEAD's tree holds CHANGELOG.md.
func changelogAtHead(root string) (bool, error) {
	listed, err := gitutil.RunCappedAsStored(root, maxSnapshotListing, "ls-tree", "-z", "--name-only", "HEAD", "--", "CHANGELOG.md")
	if err != nil {
		return false, fmt.Errorf("looking for CHANGELOG.md at HEAD: %w", err)
	}
	return strings.Trim(listed, "\x00") != "", nil
}

// lacksChangelog reports whether a complete clone with no tag of any name has
// no CHANGELOG.md in the working tree or none at HEAD, so that the changelog,
// and no tag, is what to put right first.
func lacksChangelog(root string) (bool, error) {
	tags, err := gitutil.Run(root, "for-each-ref", "--count=1", "--format=%(refname)", "refs/tags")
	if err != nil {
		return false, fmt.Errorf("listing tags: %w", err)
	}
	shallow, err := isShallow(root)
	if err != nil || shallow || strings.TrimSpace(tags) != "" {
		return false, err
	}
	if _, err := os.Lstat(filepath.Join(root, "CHANGELOG.md")); os.IsNotExist(err) {
		return true, nil
	} else if err != nil {
		return false, err
	}
	committed, err := changelogAtHead(root)
	return err == nil && !committed, err
}

func isShallow(root string) (bool, error) {
	out, err := gitutil.Run(root, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return false, fmt.Errorf("asking whether the clone is shallow: %w", err)
	}
	return strings.TrimSpace(out) != "false", nil
}

// noTagAdvice says which commit to tag where a release tag is missing, for the
// refusals that ask for one (iss-2612231314387684). ShippedSince subtracts
// every record already finished at the tag, so tagging the commit a person is
// on would drop that work from every changelog. Where the repository spells its
// releases without the v, the newest of those is named, since no release tag is
// read from it.
func noTagAdvice(root string) (string, error) {
	shallow, err := isShallow(root)
	if err != nil {
		return "", err
	}
	if shallow {
		return "this is a shallow clone, which may not hold the tag there is: fetch the history and the tags " +
			"with `git fetch --unshallow --tags` and cut again", nil
	}
	advice := "tag the commit your last release was made from; if nothing has been released yet, " +
		"tag the commit before your first finished record, for example v0.0.0, not the commit you are on, " +
		"because what is finished before the tag is never listed; pushing the tag starts a release only where the " +
		"tagged commit carries a release workflow that a pushed tag starts and that does not refuse it"
	tags, err := gitutil.Run(root, "for-each-ref", "--format=%(refname:strip=2)", "refs/tags")
	if err != nil {
		return "", fmt.Errorf("listing tags: %w", err)
	}
	var newest launch.Semver
	unread := ""
	for _, tag := range strings.Fields(tags) {
		v, err := launch.ParseReleaseTag("v" + tag)
		if err == nil && (unread == "" || launch.CoreGreater(v, newest)) {
			newest, unread = v, tag
		}
	}
	if unread != "" {
		advice += "; abcd reads only tags that start with v, and the newest without one here is " + unread
	}
	return advice, nil
}

// uncommittedReason names every uncommitted record path and the way out.
//
// There is no --allow-dirty escape, and the reason says so: the cut reads its
// records at HEAD whoever allows the dirt, so a waived refusal would leave the
// uncommitted record out of the release exactly as silently as before — the
// same reasoning that keeps launch.DirtyPayloadFiles outside the flag's reach.
func uncommittedReason(paths []string) string {
	return fmt.Sprintf("%d record file(s) in the terminal folders differ from HEAD (%s) — the cut reads its records "+
		"at HEAD, so it would leave these changes out; commit them (or discard them) and run again "+
		"(--allow-dirty does not waive this: the cut would still be read from HEAD)",
		len(paths), strings.Join(paths, ", "))
}

// refuse stamps a refusal on a partially-filled derivation, clearing anything
// that could read as a derived release. Whatever was resolved before the refusal
// (the anchor, the records) is kept, because it is what the operator needs to
// see to fix the cut.
func refuse(d Derivation, kind RefusalKind, reason string) Derivation {
	d.Refused = true
	d.RefusalKind = kind
	d.RefusalReason = reason
	d.Bumped = false
	d.Next = launch.Semver{}
	d.NextTag = ""
	return d
}

// ReleaseInFlight reports whether a release sits between its cut and its tag —
// the newest CHANGELOG heading ahead of the newest release tag — and the reason
// Derive refuses it with. It reads only the tags and the CHANGELOG, so a caller
// can ask it before work that would otherwise refuse first on a symptom of the
// same window: the ship's payload parity diff, whose baseline advice names a flag
// the ship does not take (iss-2609252117203691). No tag is not in flight; Derive
// refuses that case on its own.
func ReleaseInFlight(root string) (bool, string, error) {
	base, hasTag, err := LatestReleaseTag(root)
	if err != nil || !hasTag {
		return false, "", err
	}
	return releaseInFlight(root, base)
}

// releaseInFlight is the one statement of the in-flight rule, against base, the
// newest release tag.
func releaseInFlight(root string, base launch.Semver) (bool, string, error) {
	heading, hasHeading, err := LatestChangelogVersion(root)
	if err != nil {
		return false, "", err
	}
	if hasHeading && launch.CoreGreater(heading, base) {
		step := inFlightStep(ReadAfterMerge(root, heading.String()), heading.Tag())
		return true, "release " + heading.Tag() + " in flight — tag pending (the newest CHANGELOG heading is ahead of " +
			base.Tag() + ")\n" + step, nil
	}
	return false, "", nil
}
