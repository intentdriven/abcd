package scanner

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// residual.go — the stage-two discipline the committed stores share.
//
// Every store that writes free text into a committed artefact (the history
// transcript store, the memory page store) redacts through this package and
// then asks the same three questions before the write lands: what is the
// caller's home, did it survive, and which rescan findings must refuse the
// write. Each store used to carry its own copy of the answers, so the stores
// that are meant to agree on what counts as a leak could be fixed apart. The
// answers live here once; the stores call them.

// CallerHome resolves the home of the person the text is being judged for,
// trimmed of any trailing slash; empty when none resolves. It reads $HOME, so
// tests and redirected runs agree, except inside a walled stage: a stage's home
// is its own folder, named home, and that name is no account, so the person's
// home stands in through the one resolver that tells the two apart. A fixture
// that moved HOME away from the stage's home keeps the home it moved to.
func CallerHome() string {
	home, err := abcdhome.MachineHome()
	if err != nil {
		return ""
	}
	return strings.TrimRight(home, "/")
}

// BlockingResidual filters a stage-two rescan to the findings that must refuse
// a write. Severity alone is the wrong gate: the hostname patterns are shape
// heuristics and therefore warn by design, so a LAN host or device name that
// survived stage-one redaction would otherwise be committed in silence — the
// very class of leak the stores exist to stop. Any surviving IDENTITY or
// NETWORK span refuses the write whatever its severity, and so does any
// surviving TOKEN (IsTokenKind): a credential rule that only warns, so a
// hash-like committed string cannot fail a gate, still names a key no store may
// commit raw. Everything else still gates on hard_fail. After the stage-one
// detector fixes this path is rarely reachable, which is what a backstop is for.
func BlockingResidual(findings []Finding) []Finding {
	var out []Finding
	for _, f := range findings {
		if f.Severity == SeverityHardFail || IsIdentityKind(f.Kind) || IsTokenKind(f.Kind) {
			out = append(out, f)
		}
	}
	return out
}

// SweepCallerHome is the deterministic literal $HOME backstop, independent of
// the pattern heuristic: every occurrence of home that stands as a path is
// collapsed to "~". An occurrence stands as a path when nothing path-like
// precedes it (the start of the text, or a byte that cannot continue a path
// segment) and nothing name-like follows it (the end, a separator, or any
// byte outside the username-continuation set). An unanchored replace turned
// "/rootfs/etc/hosts" into "~fs/etc/hosts" under HOME=/root and "/home/abc/x" abcd-lint:allow
// into "~bc/x" under HOME=/home/a, silently corrupting the committed text; the abcd-lint:allow
// anchor is what lets a short home coexist with the paths that merely share
// its prefix. An empty home sweeps nothing.
//
// The home is read in every spelling the detector reads (backstopSpans): as
// written, and through the decoded views of each line that carries an escape,
// so "\/Users\/me", its \u002f form, a second JSON layer and "%2FUsers%2Fme" abcd-lint:allow
// are swept with the escape's own bytes, exactly as the literal home is
// (iss-2609261659041553).
//
// The home itself is read in every spelling a path carries it in, the list
// fsutil.HomeSpellings gives RedactHome too: as written, cleaned,
// symlink-resolved (a linked home's target need not be named after the user,
// so the detector has no name to find there), the macOS data-volume firmlink,
// and both Unicode normal forms (iss-2609290055092630). Each spelling is
// searched once across the text, and the spans they find are unioned, so two
// spellings that start at one byte rewrite the longer of the two, once. A
// spelling ending in a dot segment ("/Users/me/.") must be followed by a abcd-lint:allow
// separator or a byte that cannot continue a path, so "/Users/me/._x" keeps abcd-lint:allow
// its separator as the cleaned spelling gives it ("~/._x").
func SweepCallerHome(text, home string) string {
	if home == "" {
		return text
	}
	return replaceSpans(text, callerHomeSpans(text, home), "~")
}

// callerHomeSpans is the sorted, disjoint spans of text at which home stands
// as a path, in any of its spellings (callerHomeSpellings).
func callerHomeSpans(text, home string) []span {
	spellings := callerHomeSpellings(home)
	var out []span
	for _, sp := range spellings {
		accept := homeSweepable
		if fsutil.EndsInDotSegment(sp) {
			accept = dotSegmentHomeSweepable
		}
		out = append(out, backstopSpans(text, sp, true, accept)...)
	}
	if len(spellings) == 1 {
		return out
	}
	return disjointSpans(out)
}

// dotSegmentHomeSweepable is homeSweepable for a spelling whose last segment
// is "." or "..": its dot is a whole segment, so it stands as a path only
// where a separator or a byte that cannot continue a path segment follows it.
func dotSegmentHomeSweepable(text string, at, end int, urls urlSet) bool {
	if end < len(text) && text[end] != '/' && isPathSegmentByte(text[end]) {
		return false
	}
	return homeSweepable(text, at, end, urls)
}

// spellingsMemo keeps the last home's spellings: resolving them stats the
// filesystem, and a store's residue check sweeps one home line by line.
var spellingsMemo struct {
	sync.Mutex
	home      string
	spellings []string
}

// homeSpellingsOf is fsutil.HomeSpellings, a var so a test can hand the
// sweep and the detector a spelling no filesystem fixture can portably make
// (one that is not valid UTF-8).
var homeSpellingsOf = fsutil.HomeSpellings

// callerHomeSpellings is fsutil.HomeSpellings(home), each spelling in the
// forms a store receives it in (receivedForms), or home alone where that
// gives none (a relative or root-level home, swept as written, as it always
// was). A received form that ends in a separator or holds fewer segments than
// its spelling names another folder — dropping the bytes of a last segment
// that holds no valid one leaves "/home/", the parent of every account — and
// is left out.
func callerHomeSpellings(home string) []string {
	spellingsMemo.Lock()
	defer spellingsMemo.Unlock()
	if spellingsMemo.spellings == nil || spellingsMemo.home != home {
		var sp []string
		for _, s := range homeSpellingsOf(home) {
			for _, f := range receivedForms(s) {
				if f != s && (strings.HasSuffix(f, "/") || pathSegments(f) < pathSegments(s)) {
					continue
				}
				if !slices.Contains(sp, f) {
					sp = append(sp, f)
				}
			}
		}
		if len(sp) == 0 {
			sp = []string{home}
		}
		spellingsMemo.home, spellingsMemo.spellings = home, sp
	}
	return spellingsMemo.spellings
}

// pathSegments counts the non-empty segments of a slash-separated path.
func pathSegments(p string) int {
	n := 0
	for _, seg := range strings.Split(p, "/") {
		if seg != "" {
			n++
		}
	}
	return n
}

// callerUserNames is the caller's username as the last segment of the cleaned
// home, so a HOME written "/Users/me/." still names "me", in both Unicode abcd-lint:allow
// normal forms. A name that is not valid UTF-8 is refused by the scanner
// (identityNotUTF8), never matched in a guessed form.
func callerUserNames(home string) []string {
	name := home
	if filepath.IsAbs(home) {
		name = filepath.Clean(home)
	}
	user := name
	if i := strings.LastIndex(name, "/"); i >= 0 {
		user = name[i+1:]
	}
	if user == "" || user == "." || user == "/" {
		return nil
	}
	return normalForms(user)
}

// receivedForms is a home spelling s in every form a text can carry it in: as
// given, and in both Unicode normal forms; and, where s is not valid UTF-8, in
// the forms a store receives it in, since no store is handed the raw bytes —
// each invalid byte replaced by U+FFFD (as a JSON encoder writes it), each run
// of them replaced by one (strings.ToValidUTF8), and the invalid bytes dropped
// (as the history reader clips a scalar) — each in both normal forms too.
func receivedForms(s string) []string {
	bases := []string{s}
	if !utf8.ValidString(s) {
		bases = append(bases, replaceEachInvalidByte(s), strings.ToValidUTF8(s, "\uFFFD"), strings.ToValidUTF8(s, ""))
	}
	var out []string
	for _, b := range bases {
		for _, f := range normalForms(b) {
			if f != "" && !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
	}
	return out
}

// replaceEachInvalidByte is s with every byte that does not start a valid
// UTF-8 sequence replaced by U+FFFD.
func replaceEachInvalidByte(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

// normalForms is s, then its NFC and NFD forms where they differ from it.
func normalForms(s string) []string {
	forms := []string{s}
	for _, f := range []string{norm.NFC.String(s), norm.NFD.String(s)} {
		if !slices.Contains(forms, f) {
			forms = append(forms, f)
		}
	}
	return forms
}

// backstopSpans returns, sorted and disjoint, the byte spans of text at which
// needle occurs and accept holds, read in the spellings the detector reads: as
// written, and through the decoded views of every line carrying a backslash or
// a '%' (the percent pre-pass's view and each JSON-escape layer, the one
// definition in percent.go and jsonescape.go). A hit on a view is mapped back
// through the view's position map, so the span covers the whole escape units
// it was decoded from and a rewrite never splits one. accept judges an
// occurrence on the text it was found in, so the anchors read the decoded
// neighbours of an escaped home rather than the escape's letters; wantURLs
// says whether it consults the URL spans, which are then found once per text.
//
// An occurrence written straight after an odd run of backslashes is the tail
// of an escape ("\/Users/me" read from its '/'), so the raw reading leaves it abcd-lint:allow
// to the view that decodes the escape: judging the tail as written read the
// escape's backslash as a boundary and swept "x\/root" under HOME=/root, and
// rewriting from the '/' left a dangling "\~" no JSON reader accepts.
func backstopSpans(text, needle string, wantURLs bool, accept func(s string, at, end int, urls urlSet) bool) []span {
	out := needleOccurrences(text, needle, true, wantURLs, accept)
	for start := 0; start < len(text); {
		end := strings.IndexByte(text[start:], '\n')
		if end < 0 {
			end = len(text)
		} else {
			end += start
		}
		line := text[start:end]
		if strings.IndexByte(line, '\\') >= 0 || strings.IndexByte(line, '%') >= 0 {
			for _, v := range lineViews(line) {
				for _, sp := range needleOccurrences(v.text, needle, false, wantURLs, accept) {
					if rs, re, ok := mapDecodedSpan(v.posMap, sp.start, sp.end, len(line)); ok {
						out = append(out, span{start + rs, start + re})
					}
				}
			}
		}
		start = end + 1
	}
	return disjointSpans(out)
}

// needleOccurrences walks s for needle, keeping each occurrence accept holds
// and resuming past it, or one byte on where accept declines — the walk the
// sweep has always made. raw marks s as the text as written, where an
// occurrence behind an escape's backslash is left to the views.
func needleOccurrences(s, needle string, raw, wantURLs bool, accept func(s string, at, end int, urls urlSet) bool) []span {
	if needle == "" || !strings.Contains(s, needle) {
		return nil
	}
	var urls urlSet
	if wantURLs {
		urls = urlSpans(s)
	}
	var out []span
	from := 0
	for {
		i := strings.Index(s[from:], needle)
		if i < 0 {
			return out
		}
		at := from + i
		end := at + len(needle)
		if !(raw && afterEscapeBackslash(s, at)) && accept(s, at, end, urls) {
			out = append(out, span{at, end})
			from = end
			continue
		}
		from = at + 1
	}
}

// maxEscapeRunWalk bounds how far afterEscapeBackslash reads back. A run past
// it is judged even — the text as written decides, as it always did — so a
// crafted run of backslashes before every occurrence costs a constant each.
// Past the cap the raw reading spans the home alone, so the escape unit is
// still masked whole only because the JSON view of the same line spans the
// unit and disjointSpans unions the two readings: correctness there rests on
// that union, not on this walk.
const maxEscapeRunWalk = 64

// afterEscapeBackslash reports whether the byte at is escaped: an odd run of
// backslashes stands right before it.
func afterEscapeBackslash(s string, at int) bool {
	n := 0
	for j := at - 1; j >= 0 && s[j] == '\\' && n < maxEscapeRunWalk; j-- {
		n++
	}
	scanMeter.charge(stageIdentity, n)
	return n%2 == 1 && n < maxEscapeRunWalk
}

// disjointSpans sorts spans by start and unions the ones that overlap. Spans
// that merely touch stay apart, so two homes written back to back are two
// rewrites, as the literal sweep has always made them.
func disjointSpans(spans []span) []span {
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	scanMeter.charge(stageIdentity, len(spans)*searchCost(len(spans)))
	out := spans[:0]
	for _, s := range spans {
		if n := len(out); n > 0 && s.start < out[n-1].end {
			out[n-1].end = max(out[n-1].end, s.end)
			continue
		}
		out = append(out, s)
	}
	return out
}

// replaceSpans rewrites each of the sorted, disjoint spans of text to repl.
func replaceSpans(text string, spans []span, repl string) string {
	if len(spans) == 0 {
		return text
	}
	var b strings.Builder
	from := 0
	for _, sp := range spans {
		b.WriteString(text[from:sp.start])
		b.WriteString(repl)
		from = sp.end
	}
	b.WriteString(text[from:])
	return b.String()
}

// homeStandsAsPath reports whether text[at:end] — an occurrence of the home —
// is a path of its own rather than part of another. The trailing half: the
// name does not continue past it (so "/rootfs" is not "/root", while
// "/root/x", "/root" at the end and "/root-cause" are — see nameContinues).
// The leading half applies to a SINGLE-segment home only: "/var/root" and
// "~/root" are not "/root" (a preceding '/' is an empty segment, as in
// "file:///root", and does not count). A home of two or more segments
// ("/Users/me", "/home/me") carries the caller's name inside it, and a longer abcd-audit:allow
// root before it — a backup volume, a container mount — does not make that
// name someone else's, so it is swept wherever it sits; the leading anchor's
// one purpose, telling "/root" from "/var/root", has no counterpart there.
func homeStandsAsPath(text string, at, end int) bool {
	scanMeter.charge(stageIdentity, end-at)
	single := strings.IndexByte(text[at+1:end], '/') < 0
	if single && at > 0 && text[at-1] != '/' && (isPathSegmentByte(text[at-1]) || text[at-1] == '~') {
		return false
	}
	return !nameContinues(text, end)
}

// homeSweepable is homeStandsAsPath with the leading half of the anchor
// waived where the home is a URL's PATH ROOT: behind a URL host the byte
// before the home is the host's last letter, which is a path-segment byte, yet
// the path IS the caller's home ("https://ci.example.com/Users/me/build.log"). abcd-audit:allow
// The trailing half still holds there, so a longer name behind a host is not
// swept either. Deeper in a URL's path the ordinary anchor applies: the
// waiver used to hold anywhere inside the span, so under HOME=/root a
// "/root" segment anywhere in a URL path ("git@github.com:acme/root/tool.git",
// a module path ending in /root) was rewritten and hard-failed as the
// caller's home (iss-2608292005445725). A home of two or more segments is
// unaffected, since homeStandsAsPath never asks its leading anchor.
func homeSweepable(text string, at, end int, urls urlSet) bool {
	if atURLPathRoot(at, urls) {
		return !nameContinues(text, end)
	}
	return homeStandsAsPath(text, at, end)
}

// atURLPathRoot reports whether offset at is the first byte of the path of a
// URL span: the first '/' after "scheme://" and the authority, or the byte
// after the ':' of an scp-style "git@host:" remote (urlPathRoot).
func atURLPathRoot(at int, urls urlSet) bool {
	s := urls.at(at)
	return s != nil && s.root == at
}

// nameContinues is the ONE rule the home-path anchor uses for "the name goes
// on", shared by the detector, SweepCallerHome, the backstop and the
// home_path_other skip: a letter or digit continues it, and nothing else does.
// The only false positive the trailing anchor exists for is a longer
// alphanumeric name that starts with the home ("/Users/everett" under abcd-audit:allow
// HOME=/Users/eve, "/rootfs" under HOME=/root). '.', '-' and '_' are abcd-audit:allow
// boundaries: "/Users/me.zip", "/Users/me-old" and "/Users/me_snapshot" are abcd-audit:allow
// the caller's name with a suffix, not another user, and treating the
// punctuation as a continuation let every one of them through the detector
// and the backstop alike. Over-sweeping "/root-cause" to "~-cause" is the
// safe side; the unanchored sweep did the same.
//
// This is deliberately NOT wordBounded's rule: local_username matches the
// bare username as a word, where '_' must continue the word so "me" does not
// fire inside "me_2"; the home path is a longer literal that carries its own
// separators, so a suffix after it is a boundary here.
//
// The rule itself lives in fsutil (NameContinues), so RedactRoot's trailing
// boundary and this one cannot drift apart (iss-2608292037564347).
func nameContinues(text string, end int) bool {
	return fsutil.NameContinues(text, end)
}

func isAlnumByte(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

// SurvivingCallerHome is the deterministic backstop after SweepCallerHome,
// with no dependency on the pattern heuristic. It REWRITES what it can and
// reports what it cannot: a "/Users/<user>" / "/home/<user>" segment for the
// caller's local username (basename of $HOME) is rewritten to the
// local_username placeholder wherever the name does not go on — whatever
// punctuation follows it, and whatever precedes it, since "/Users/me" behind a abcd-audit:allow
// URL host or under a longer root is still the caller's name — and the $HOME
// literal standing as a path is reported (defensive: the sweep removes exactly
// those, so this fires only if the two ever disagree). A backstop that refused
// the write on a segment it could rewrite stopped every page that quoted the
// caller's own path; one that rewrites keeps the write and drops the name.
// Returned findings carry only the kind (masked Matched), enough for a
// refusal to report without exposing raw material.
func SurvivingCallerHome(text, home string) (string, []Finding) {
	var out []Finding
	if home == "" {
		return text, nil
	}
	for _, user := range callerUserNames(home) {
		for _, prefix := range []string{"/Users/", "/home/"} {
			text = sweepUserSegment(text, prefix+user, prefix+redactionReplacement(Finding{Kind: kindLocalUser}))
		}
	}
	if SweepCallerHome(text, home) != text {
		out = append(out, Finding{Kind: kindHomeSelf, Matched: "~"})
	}
	return text, out
}

// RemaskCallerHome is the home masking every redacting store writer applies
// after its pattern pass, with the number of spans it rewrote: the home
// standing as a path, in every spelling SweepCallerHome reads, becomes "~",
// then each "/Users/<user>" or "/home/<user>" segment for the caller's name
// becomes the local_username placeholder, as SurvivingCallerHome rewrites it.
// It is for rewriting text a store already holds, which has had its pattern
// pass, so it runs only these two deterministic sweeps. A text it returns,
// passed to it again, comes back unchanged with a count of zero.
func RemaskCallerHome(text, home string) (string, int) {
	if home == "" {
		return text, 0
	}
	spans := callerHomeSpans(text, home)
	text, n := replaceSpans(text, spans, "~"), len(spans)
	for _, user := range callerUserNames(home) {
		for _, prefix := range []string{"/Users/", "/home/"} {
			var m int
			text, m = sweepUserSegmentCounted(text, prefix+user, prefix+redactionReplacement(Finding{Kind: kindLocalUser}))
			n += m
		}
	}
	return text, n
}

// sweepUserSegment rewrites every occurrence of needle ("/Users/<user>" or
// "/home/<user>") that stands as a complete path segment, by the trailing
// half of the sweep's anchor (nameContinues): "/Users/me" does not falsely abcd-audit:allow
// match "/Users/metoo" (a different, longer username), while "/Users/me." at abcd-audit:allow
// a sentence end does. Only the trailing half — a leading anchor here would
// trade the old refusal for a leak, since a name behind a host or under a
// longer root is still the caller's name. The segment is read in the same
// spellings as the home (backstopSpans), escaped ones included.
func sweepUserSegment(text, needle, repl string) string {
	out, _ := sweepUserSegmentCounted(text, needle, repl)
	return out
}

// sweepUserSegmentCounted is sweepUserSegment with the number of segments it
// rewrote.
func sweepUserSegmentCounted(text, needle, repl string) (string, int) {
	spans := backstopSpans(text, needle, false, func(s string, _, end int, _ urlSet) bool {
		return !nameContinues(s, end)
	})
	return replaceSpans(text, spans, repl), len(spans)
}
