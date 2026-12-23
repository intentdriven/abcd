package fsutil

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// ValidRelPath reports whether p is a safe repo-relative slash path: non-empty,
// not absolute, already clean, free of empty, ".", ".." or control-character
// segments, and containing no backslash. It is the canonical lexical guard for a
// path that arrives as data — a committed configuration value, a packed
// lifeboat's manifest entry — before it is joined onto a trusted root. Lexical
// only: it says nothing about symlinks, so a caller that then follows the path
// still needs the guarded read/write primitives.
//
// A backslash is refused outright, on every host. path.Clean is slash-only, so
// it leaves a backslash untouched: `..\..\x` is "clean" and slash-traversal-free,
// yet on a Windows target (abcd cross-compiles Windows binaries) filepath.FromSlash
// turns those backslashes into separators and the join walks out of the intended
// root. A legitimate committed repo-relative path is always a forward-slash path
// and never contains a backslash, so refusing it everywhere closes the Windows
// escape while keeping the gate identical across platforms (iss-2608280807166510).
func ValidRelPath(p string) bool {
	if p == "" || path.IsAbs(p) || strings.HasPrefix(p, "/") {
		return false
	}
	if strings.ContainsRune(p, '\\') {
		return false
	}
	if p != path.Clean(p) {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
		for _, r := range seg {
			if r < 0x20 || r == 0x7f {
				return false
			}
		}
	}
	return true
}

// InsideGitDir reports whether the repo-relative path p names the git directory
// or anything under it.
//
// ValidRelPath accepts ".git/config" — it is clean, relative, and inside the
// containment root — so a configuration value that arrives as data and is then
// READ AND PUBLISHED needs this second gate on top of it: .git/config carries a
// credential-bearing remote URL (on a CI runner, the checkout token in an
// `http.…extraheader` line), and nothing under .git is ever a legitimate source
// of rendered text. The first segment is compared case-insensitively, because a
// case-folding filesystem reaches the same .git through ".GIT" (iss-150).
//
// Only the leading segment is examined, so ".github/workflows/ci.yml" and
// ".gitignore" — different directories that merely start with the same bytes —
// are not caught.
func InsideGitDir(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	return strings.EqualFold(first, ".git")
}

// CaseFoldingFS reports whether the platform's default filesystem folds case.
// macOS (APFS/HFS+ default) and Windows do; abcd assumes this default rather
// than probing each volume, and the only cost of a false assumption is a
// stricter comparison.
func CaseFoldingFS() bool {
	return runtime.GOOS == "darwin" || runtime.GOOS == "windows"
}

// caseFoldingFS is the package's own view of CaseFoldingFS, held as a var for the
// same reason launch and lifeboat keep one: a redactor's case-folding branch
// cannot be provoked on a case-SENSITIVE host, so substituting the predicate is
// the only way a test can prove a case-variant root is redacted — and, with it
// false, that a case-sensitive host keeps exact-match semantics.
var caseFoldingFS = CaseFoldingFS

// FoldPath returns p in the spelling a path comparison uses: case-folded AND
// Unicode-normalised (NFC) when fold is set, unchanged otherwise. It is the single
// place a case-folding comparison key is minted, so a containment gate and a
// duplicate-target map fold identically rather than drifting apart.
//
// A case-folding filesystem (APFS/HFS+, Windows) is ALSO normalisation-
// insensitive: the NFC and NFD spellings of one name address the same file, so a
// key that folds only case leaves the NFC/NFD half of the equivalence class open —
// the payload-destination gate, the pack overlap gate and embark's claimed key all
// then read two spellings of one directory as distinct (iss-2608270926030978). NFC
// is applied AFTER the lower-casing so the key is always in composed form. When
// fold is false the host is case-sensitive and normalisation-sensitive (Linux), so
// the key stays byte-exact and two distinct spellings remain distinct.
//
// fold is a parameter rather than a call to CaseFoldingFS because a fail-closed
// gate's case-folding branch cannot be provoked on a case-sensitive host: the
// caller passes its own predicate, and a test passes the branch it means to
// prove.
func FoldPath(p string, fold bool) string {
	if fold {
		// A full Unicode case fold over the decomposed form, as a case-folding
		// volume compares names, so a name a plain lower-casing leaves alone
		// (a long s, a ligature) keys as the file it resolves to.
		return norm.NFC.String(cases.Fold().String(norm.NFD.String(p)))
	}
	return p
}

// FoldedPathMatch reports whether path, a clean slash path relative to a tree,
// is name, or, with under set, lies below it, each part compared as a
// case-folding filesystem compares names (FoldPath with fold set), whatever this
// machine's filesystem does: a tree is checked out on machines whose
// filesystems may fold it, so a gate on a path holds for every spelling such a
// filesystem resolves to it. It is the one comparison the drive's gate list and
// a stage's gate files share.
func FoldedPathMatch(path, name string, under bool) bool {
	parts, nameParts := strings.Split(path, "/"), strings.Split(name, "/")
	if len(parts) < len(nameParts) || (!under && len(parts) != len(nameParts)) {
		return false
	}
	for i, n := range nameParts {
		if FoldPath(parts[i], true) != FoldPath(n, true) {
			return false
		}
	}
	return true
}

// PathWithin reports whether child is equal to or nested inside parent. With
// fold set the comparison is case-insensitive: otherwise a destination like
// ".../REPO/dist" computes as an out-of-tree sibling of ".../repo" and slips a
// containment gate, even though the two name the SAME directory on a
// case-folding filesystem — and the write then lands inside the tree the gate
// exists to protect. Erring toward "within" is the safe direction for a
// destructive-write gate (iss-2608270500192615).
//
// It is the canonical containment comparison: the launch payload-destination
// gate and the lifeboat pack overlap gate both route through it rather than
// keeping divergent prefix tests.
func PathWithin(child, parent string, fold bool) bool {
	child = FoldPath(child, fold)
	parent = FoldPath(parent, fold)
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// RelWithin is child relative to parent, in child's own spelling, and whether
// child lies at or inside parent, both compared as PathWithin compares them:
// with fold set, a child whose parent part differs from parent only in case or
// normalisation is placed below parent rather than read as a sibling of it.
func RelWithin(parent, child string, fold bool) (string, bool) {
	parent, child = filepath.Clean(parent), filepath.Clean(child)
	if !PathWithin(child, parent, fold) {
		return "", false
	}
	rel, err := filepath.Rel(FoldPath(parent, fold), FoldPath(child, fold))
	if err != nil {
		return "", false
	}
	if rel == "." {
		return rel, true
	}
	// Folding changes no separator, so the folded rel has as many parts as
	// child has below parent; they are taken from child as written.
	n := len(strings.Split(rel, string(filepath.Separator)))
	parts := strings.Split(child, string(filepath.Separator))
	if n > len(parts) {
		return "", false
	}
	return filepath.Join(parts[len(parts)-n:]...), true
}

// PathsOverlap reports whether a and b are the same directory or one contains
// the other — either way a write under one touches the other.
func PathsOverlap(a, b string, fold bool) bool {
	return PathWithin(a, b, fold) || PathWithin(b, a, fold)
}

// RealExistingPath returns p made absolute with its longest EXISTING prefix
// symlink-resolved and the absent remainder rejoined lexically. A destination
// that does not exist yet still resolves through its real parent, so a
// containment gate compares real locations rather than lexical strings a
// symlinked ancestor could disguise — and on a platform whose temp root is
// itself a symlink (/var -> /private/var on macOS) an unresolved comparison
// would silently miss an overlap. An empty p is returned empty rather than
// resolved to the working directory.
//
// It is the canonical existing-prefix resolver: the launch payload-destination
// gate, the lifeboat pack destination gate and the site output-directory gate
// all route through it rather than keeping divergent copies. It does not
// case-canonicalise (Go's darwin EvalSymlinks keeps the caller's spelling for
// every non-symlink component), so compare its results with PathWithin under
// CaseFoldingFS.
func RealExistingPath(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	rest := ""
	cur := abs
	for {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// RepoRel renders target as a path relative to base — the repo root, or the
// working directory — so machine output never carries an absolute
// developer-identity path (iss-81). A target outside base yields a "../…" form,
// which is acceptable: the contract is only that the result is never an absolute
// /Users/<name>/… path. It falls back to the base name when a relative form
// cannot be computed (a different volume, a relative target, or an empty base)
// and to target unchanged when target is already relative. A non-path value that
// merely looks absolute-free (e.g. a URL) is returned untouched.
func RepoRel(base, target string) string {
	if target == "" {
		return target
	}
	if base != "" {
		if rel, err := filepath.Rel(base, target); err == nil {
			return rel
		}
	}
	if filepath.IsAbs(target) {
		return filepath.Base(target)
	}
	return target
}

// RedactRoot replaces every occurrence of the absolute directory root in s with
// repl — both a path UNDER the root (root + separator + …) and the BARE root
// itself when it sits at a right boundary: the end of s, or any byte that is not
// a letter or a digit (NameContinues), so "<root>.", "<root>-old" and
// "<root>_snapshot" are redacted while "/rootfs" under "/root" is not. The
// bare-root case matters because a message that names exactly
// $HOME (e.g. "cannot access /Users/eve") would otherwise leak the developer abcd-audit:allow
// identity — its base segment IS the username. The filesystem root ("/") and
// empty or relative roots are skipped so a message is never mangled.
//
// An occurrence is redacted only where it STARTS a path: at the start of s, or
// after a character that cannot continue a path segment (a space, a quote, a
// colon, an equals sign — and a separator, so a file:/// URL still redacts).
// The same bytes as the tail of a longer path — root /var/… inside the
// symlink-resolved /private/var/… — name a different directory, and redacting
// them would strand that path's head in front of repl ("/private~/wt/a"),
// neither redacted nor intact (iss-2609230641546141).
//
// It is the one statement of what a developer-identity root looks like in
// rendered output: the CLI's error scrub redacts the working directory and the
// home directory out of every command error, and `ahoy install`'s receipt
// redacts the same two roots out of every write it reports (iss-177). Callers
// pass the root and the replacement because the polarity differs — "." for the
// repo, "~" for home — but the boundary rule must not.
//
// On a case-folding filesystem the match is case-insensitive: a message that
// echoes $HOME in a case variant (as a shell or a syscall may on macOS/APFS)
// names the same directory, so the identity must still be scrubbed. The original
// casing of any UNREDACTED text is preserved, and on a case-sensitive host the
// match stays byte-exact so two distinct paths are never merged (iss-2608270908341622).
func RedactRoot(s, root, repl string) string {
	if len(root) <= 1 || !filepath.IsAbs(root) {
		return s
	}
	return replaceRoot(s, root, repl, caseFoldingFS())
}

// replaceRoot replaces each occurrence of root that starts a path (a left
// boundary) and is either the whole path or its directory prefix (a right
// boundary: no letter or digit follows it, NameContinues). A span that
// is not redacted is re-emitted in its original casing, and the scan resumes
// one byte on so an occurrence overlapping a rejected one is still judged.
func replaceRoot(s, root, repl string, fold bool) string {
	return replaceRoots(s, []string{root}, repl, fold)
}

// replaceRoots is replaceRoot over several spellings of one directory at once,
// in a single pass: at each point the earliest occurrence of any spelling that
// passes both boundaries is replaced, the longest spelling winning a tie, and
// the scan resumes after it. So a span is redacted once — the text a
// replacement leaves is never read again, which a pass per spelling would do,
// reading the "~" as a left boundary before whatever path follows it — and a
// shorter spelling that is a prefix of a longer one ("/h" and "/h/.") never
// strands the longer one's tail.
func replaceRoots(s string, roots []string, repl string, fold bool) string {
	out, _ := scanRoots(s, roots, repl, fold)
	return out
}

// scanRoots is replaceRoots, also returning how many bytes of s the search for
// roots walked, summed over the roots, so a test can hold the pass linear.
//
// Each root's next occurrence is remembered between replacements: one at or
// after the resume point is still that root's first occurrence from there, so
// it is searched again only once the pass has moved past it, and a root with
// no occurrence left is never searched again. Each root's search therefore
// walks s once, whatever the number of replacements; searching every root
// afresh after each one rescanned the text to its end per replacement.
func scanRoots(s string, roots []string, repl string, fold bool) (string, int) {
	var b strings.Builder
	written, from, scanned := 0, 0, 0
	next := make([]int, len(roots)) // each root's next occurrence; -1 when none is left
	searched := make([]bool, len(roots))
	for from <= len(s) {
		at, size := -1, 0
		for k, root := range roots {
			if !searched[k] || (next[k] >= 0 && next[k] < from) {
				n := 0
				next[k], n = nextRoot(s, root, from, fold, EndsInDotSegment(root))
				searched[k] = true
				scanned += n
			}
			if i := next[k]; i >= 0 && (at < 0 || i < at || (i == at && len(root) > size)) {
				at, size = i, len(root)
			}
		}
		if at < 0 {
			break
		}
		b.WriteString(s[written:at])
		b.WriteString(repl)
		written, from = at+size, at+size
	}
	b.WriteString(s[written:])
	return b.String(), scanned
}

// nextRoot is the index of the first occurrence of root in s at or after from
// that starts a path (a left boundary) and is the whole path or its directory
// prefix (a right boundary: no letter or digit follows it, NameContinues), or
// -1, and how many bytes it walked to answer (to the occurrence, or to the end
// of s). A rejected occurrence moves the scan one byte on, so an occurrence
// overlapping it is still judged.
//
// A strict root — one whose last segment is "." or "..", a HOME written as
// "/h/alex/." — is a directory prefix only where a separator follows it or a
// byte that cannot continue a path segment: its dot is a whole segment, so
// "/h/alex/._Documents" and "/h/alex/../bob" are a name and a climb under
// /h/alex, not the root followed by "_Documents" or "./bob".
func nextRoot(s, root string, from int, fold, strict bool) (int, int) {
	start := from
	for from <= len(s) {
		j := indexFold(s[from:], root, fold)
		if j < 0 {
			return -1, max(len(s)-start, 0)
		}
		i := from + j
		after := i + len(root)
		left := i == 0 || s[i-1] == os.PathSeparator || !IsPathSegmentByte(s[i-1])
		right := !NameContinues(s, after)
		if strict {
			right = after == len(s) || s[after] == os.PathSeparator || !IsPathSegmentByte(s[after])
		}
		if left && right {
			return i, i - start
		}
		from = i + 1
	}
	return -1, max(len(s)-start, 0)
}

// EndsInDotSegment reports whether root's last segment is "." or "..": such a
// spelling of a directory is its prefix only where a separator, or a byte that
// cannot continue a path segment, follows it (nextRoot).
func EndsInDotSegment(root string) bool {
	sep := string(os.PathSeparator)
	return strings.HasSuffix(root, sep+".") || strings.HasSuffix(root, sep+"..")
}

// indexFold is strings.Index, comparing case-insensitively when fold is set so a
// case-variant root spelling is still located on a case-folding filesystem. The
// scan advances one byte at a time and compares equal-length windows with
// EqualFold, so the returned index always addresses the ORIGINAL string — a
// ToLower of the whole haystack could shift byte offsets when a fold changes a
// rune's width.
func indexFold(s, sub string, fold bool) int {
	if !fold {
		return strings.Index(s, sub)
	}
	if sub == "" {
		return 0
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if strings.EqualFold(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

// RedactHome replaces the user's home directory in s with "~" wherever it
// appears — the home-polarity shortcut over RedactRoot for a success or receipt
// envelope that carries an absolute path the CLI error scrub (which runs only on
// the error value) never sees. A home-resolution failure leaves s unchanged, and
// so does a root-level home in any spelling ("/", "//", "/."), which names no
// one and would match every path; the primitive is never worse than the raw
// string.
//
// The home is redacted in both spellings a path can carry it in: the one the
// environment names, and its symlink-resolved one, which is what git and the
// kernel report back wherever the home sits behind a link (macOS's /var →
// /private/var). Where one spelling is the tail of the other, RedactRoot's left
// boundary keeps the shorter from matching inside the longer.
//
// The environment's spelling is itself two: as written, and cleaned. A HOME
// with a doubled slash or a dot segment in it ("/Users//alice", "/Users/./alice") abcd-lint:allow
// reaches a message as written wherever a path was concatenated onto it, and
// cleaned wherever filepath.Join built the path or the kernel reported it, so
// both are redacted (iss-2611270714040589). Every spelling is matched in one
// pass, longest first (RedactHomeAt).
//
// Inside a walled stage, where HOME is the stage's (abcdhome.StageHomeEnv) and
// the person's own home is named beside it (abcdhome.PersonHomeEnv), the
// machine's shared records sit under the person's home, so that home is
// redacted too, in the same spellings (abcdhome.MachineHome).
func RedactHome(s string) string {
	return HomeRedactor()(s)
}

// HomeRedactor is RedactHome with the home read and resolved once, now: the
// function it returns redacts every string it is given with the spellings as
// they stood when it was made. It is for one pass over many strings, such as a
// run state's mask (iss-2611070737220024, dcn-2612230717216603), made for that
// pass and dropped with it. A caller that kept it longer would keep a home that
// may since have moved, and leave a path under the new one whole.
func HomeRedactor() func(string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return func(s string) string { return s }
	}
	homes := []string{home}
	if machine, err := abcdhome.MachineHome(); err == nil && machine != home {
		// MachineHome gives the person's home cleaned; the variable as
		// written is the raw spelling a concatenated path keeps.
		homes = append(homes, machine, os.Getenv(abcdhome.PersonHomeEnv))
	}
	return redactorAt(homes)
}

// dataVolumeFirmlink is whether a home under /Users is also reachable as
// /System/Volumes/Data/Users/…, macOS's firmlink into the data volume; a var
// so a test can provoke either answer on any host.
var dataVolumeFirmlink = runtime.GOOS == "darwin"

// RedactHomeAt is RedactHome for homes the caller names rather than the
// process's own: each home in s is replaced with "~" in every spelling a path
// can carry it in (HomeSpellings). The spellings are matched in a single pass,
// the longest first where two start at the same byte, so a span is redacted
// once and a shorter spelling never strands a longer one's tail ("~/x" for
// "/h/./x" under a HOME of "/h/."). The boundary and case rules are
// RedactRoot's, save that a spelling ending in a dot segment must be followed by
// a separator or a byte that cannot continue a path (nextRoot).
func RedactHomeAt(s string, homes ...string) string {
	return redactorAt(homes)(s)
}

// redactorAt is RedactHomeAt with every home's spellings read once, for every
// string the returned function is given.
func redactorAt(homes []string) func(string) string {
	var roots []string
	for _, home := range homes {
		for _, sp := range HomeSpellings(home) {
			if !slices.Contains(roots, sp) {
				roots = append(roots, sp)
			}
		}
	}
	if len(roots) == 0 {
		return func(s string) string { return s }
	}
	fold := caseFoldingFS()
	return func(s string) string { return replaceRoots(s, roots, "~", fold) }
}

// HomeSpellings is every spelling a path can carry home in, without
// duplicates: as given (less a trailing separator, which is no part of the name
// and would swallow the one after it), cleaned, and symlink-resolved from both
// of those (a ".." after a link climbs from the link's target, which the
// cleaned spelling does not name); on macOS, a home under /Users also as
// /System/Volumes/Data/Users/…, the firmlink into the data volume; and each of
// those in both Unicode normal forms, NFC and NFD, since the filesystem may hand
// back a name in the form it was not typed in. It is the one list RedactHome
// and the scanner's literal home sweep both read (iss-2609290055092630). An
// empty, relative or root-level home ("/", "//", "/.") has none.
func HomeSpellings(home string) []string {
	clean := filepath.Clean(home)
	if !filepath.IsAbs(clean) || len(clean) <= 1 {
		return nil // empty, relative or root-level in every spelling
	}
	var out []string
	add := func(sp string) {
		if len(sp) > 1 && filepath.IsAbs(sp) && !slices.Contains(out, sp) {
			out = append(out, sp)
		}
	}
	spellings := []string{strings.TrimRight(home, string(os.PathSeparator)), clean}
	// A home written as it cleans is one path, resolved once.
	for _, p := range slices.Compact([]string{home, clean}) {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			spellings = append(spellings, real)
		}
	}
	for _, sp := range spellings {
		forms := []string{sp}
		if dataVolumeFirmlink && strings.HasPrefix(sp, "/Users/") {
			forms = append(forms, "/System/Volumes/Data"+sp)
		}
		for _, f := range forms {
			add(f)
			add(norm.NFC.String(f))
			add(norm.NFD.String(f))
		}
	}
	return out
}

// DisplayPath is the one statement of how a surface prints a directory it names
// — a checkout, a worktree, a repository root: under HOME it is the
// home-relative form RedactHome gives ("~/rel", or "~" for HOME itself), and
// outside HOME it is the directory's base name. RedactHome alone leaves a path
// outside HOME whole, and printed whole it is an absolute local path in output a
// person pastes elsewhere (iss-2609281329007423). A relative or empty p is
// returned unchanged.
//
// It is for a path shown so a reader can recognise it, not one the reader must
// type to act: a store directory the person passed with a flag, a brief an
// agent is handed or a receipt it must write keep RedactHome, because a base
// name there would leave the reader unable to act on it.
func DisplayPath(p string) string {
	if shown := RedactHome(p); !filepath.IsAbs(shown) {
		return shown
	}
	return filepath.Base(p)
}

// DisplayPathsIn is DisplayPath inside a message: s is home-redacted, and each
// absolute path in paths is replaced by its DisplayPath wherever it starts a
// path in s (RedactRoot's boundary rule), in both the spelling given and its
// symlink-resolved one (the one git and the kernel report back). A longer path
// under it keeps its tail ("/tmp/wt/.git" becomes "wt/.git"). It is for a
// reason or an error that carries a path the caller already knows, such as a
// peer's not-read reason naming the peer's directory.
func DisplayPathsIn(s string, paths ...string) string {
	s = RedactHome(s)
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			continue
		}
		shown := DisplayPath(p)
		s = RedactRoot(s, p, shown)
		if real, err := filepath.EvalSymlinks(p); err == nil && real != p {
			s = RedactRoot(s, real, shown)
		}
	}
	return s
}

// RepoRelativePath is a path as a report names it when the report is about the
// inside of a root the caller passes. A report travels into --json, and machine
// output never carries an absolute developer-identity path (iss-81): a path
// inside repoRoot is named relative to it, slash-separated; one outside it has
// the home directory redacted to "~" (RedactHome); a relative path is reported
// as it was given. It is for display only — a caller that acts on the path keeps
// the working value beside it.
//
// Three primitives, three rules: RedactHome names the home directory "~" in any
// text; DisplayPath names a directory a surface points at (a checkout, a
// worktree); RepoRelativePath names a path reported inside a root.
//
// Inside is judged lexically first and then over the real locations, so a path
// the kernel resolved (macOS's /private/var for /var) still reads as inside a
// repoRoot spelled the other way.
func RepoRelativePath(repoRoot, p string) string {
	if !filepath.IsAbs(p) {
		return p
	}
	if rel, ok := relInside(repoRoot, p); ok {
		return filepath.ToSlash(rel)
	}
	if rel, ok := relInside(RealExistingPath(repoRoot), RealExistingPath(p)); ok {
		return filepath.ToSlash(rel)
	}
	return RedactHome(p)
}

// relInside is p relative to root when p is root or lies under it.
func relInside(root, p string) (string, bool) {
	if root == "" || p == "" {
		return "", false
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// IsPathSegmentByte reports whether b can be part of a path segment — a
// letter, a digit, '.', '-', '_' or the '/' separator — so a root that starts
// straight after such a byte is the tail of a longer path rather than a path
// of its own. It is the one statement of the leading boundary: RedactRoot reads
// it here and the scanner's home detectors import it (iss-2608292037564347).
func IsPathSegmentByte(b byte) bool {
	return b == '/' || b == '.' || b == '-' || b == '_' ||
		(b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

// NameContinues reports whether the name ending at byte offset end of s goes
// on: a letter or a digit at end continues it, and nothing else does. It is the
// one statement of the trailing boundary, shared by RedactRoot and the
// scanner's home sweep, detector and backstop (iss-2608292037564347). The only
// false positive a trailing anchor exists for is a longer alphanumeric name
// that starts with the root ("/rootfs" under "/root"); '.', '-' and '_' end
// the name, so "<root>." at a sentence end, "<root>-old" and "<root>_snapshot"
// carry the root with a suffix and are redacted. Over-redacting a suffixed
// sibling is the safe side for an identity-bearing root.
func NameContinues(s string, end int) bool {
	return end < len(s) && ((s[end] >= 'A' && s[end] <= 'Z') || (s[end] >= 'a' && s[end] <= 'z') || (s[end] >= '0' && s[end] <= '9'))
}

// notPresent reports whether a stat/open error means the path cannot exist: it
// is absent (ErrNotExist), or a component of its prefix is not a directory
// (ENOTDIR, e.g. asking about a/b where a is a regular file). Both are "not
// present", not a filesystem fault, so a fail-closed caller must not abort on
// them.
func notPresent(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// Exists reports whether path exists, following symlinks — so a link to a real
// file exists and a dangling link does not. A stat error other than not-exist is
// returned rather than swallowed, so a caller checking a convention fails closed
// on a permission error instead of silently reporting "absent".
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if notPresent(err) {
		return false, nil
	}
	return false, err
}

// ExistsNoFollow reports whether a filesystem entry occupies path, NEVER
// following a symlink at the leaf — so a dangling symlink still exists: the
// name is taken, and whatever occupies it (including a link whose target
// string is itself sensitive) is what a placement check must see. Ancestor
// components are resolved by the kernel as usual. Error handling mirrors
// Exists: not-present is false with no error, anything else fails closed.
func ExistsNoFollow(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if notPresent(err) {
		return false, nil
	}
	return false, err
}

// IsDir reports whether path exists and is a directory. An absent path is false
// with no error; any other stat error is returned (fail closed).
//
// It follows symlinks: use IsRealDir where a symlinked directory must read as
// false (the owned-store guard).
func IsDir(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err == nil {
		return fi.IsDir(), nil
	}
	if notPresent(err) {
		return false, nil
	}
	return false, err
}

// DirHasEntries reports whether path is a directory holding at least one entry,
// dotfiles included — a directory kept alive by a lone .gitkeep is not empty.
//
// An absent path is false with no error: "missing" and "empty" are distinct
// conditions, and pairing this with Exists lets a presence rule and a non-empty
// rule report independently rather than one masking the other. A path that
// exists but is not a directory is likewise false with no error.
func DirHasEntries(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		if notPresent(err) {
			return false, nil
		}
		return false, err
	}
	defer f.Close()

	names, err := f.Readdirnames(1)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return false, nil // an empty directory
		}
		// Readdirnames on a non-directory errors; that is "no entries", not a
		// broken filesystem, so it stays a soft false.
		if isDir, dirErr := IsDir(path); dirErr == nil && !isDir {
			return false, nil
		}
		return false, err
	}
	return len(names) > 0, nil
}

// ModuleRoot walks up from start until it finds the directory holding go.mod —
// the module root.
//
// It exists for the repo's code generators, which must write to the same file
// whether they are invoked by `go generate` (the working directory is the package
// being generated) or run directly from the repo root. Anchoring on go.mod rather
// than on .git means a generator also works inside a worktree or an export where
// the git directory is not where the walk expects it.
//
// A start outside any module is an error rather than a fallback to the working
// directory: a generator that silently wrote its artefact into an unrelated
// directory would be worse than one that refuses.
func ModuleRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("fsutil: go.mod not found at or above %s", start)
		}
		dir = parent
	}
}

// ErrOwnerUnknown is OwnerUID's sentinel for a path that exists but whose owning
// uid the platform did not report. abcd builds only darwin and linux, where
// os.FileInfo.Sys() always carries a *syscall.Stat_t, so it cannot arise there —
// it exists so a fail-closed caller has a named condition to refuse on rather
// than an "ok" it never earned.
var ErrOwnerUnknown = errors.New("fsutil: owning uid unavailable")

// OwnerUID reports the uid that owns path, following symlinks (the caller has
// usually resolved the path already, and a link's own uid is not the uid that
// controls its content). It is the canonical ownership lookup: code asking "is
// this directory mine?" compares this against os.Getuid() instead of reaching
// for syscall.Stat_t itself, so exactly one place knows the platform's stat
// shape.
//
// The error is returned rather than folded into a boolean because ownership is
// a fail-closed question: a caller that cannot learn the owner must be able to
// tell that from learning the owner is itself, and a (uid, bool) shape makes the
// two look alike at the call site.
func OwnerUID(path string) (uint32, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return InfoOwnerUID(fi)
}

// InfoOwnerUID is the uid owning what fi describes, for a caller holding the
// FileInfo of the file it means to judge rather than a path.
func InfoOwnerUID(fi os.FileInfo) (uint32, error) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, ErrOwnerUnknown
	}
	return uint32(st.Uid), nil
}

// ExpandTilde resolves a leading `~` the way a shell's tilde expansion does
// for the account's own home: `~` alone is home, and `~/rest` is rest under
// home. Any other p — `~user`, a `~` later in the word, no `~` at all — is
// returned as written, and so is every p when home is empty.
//
// It is TildeHome's result cleaned. TildeHome is the one tilde expander: the
// shell guard resolving a script a command names and judging a command's
// operands (internal/core/guard), the guard hook judging a path the host's
// file tools write, and the harness trust check resolving a binary's path
// (ExpandHome) all route through it rather than keeping copies.
func ExpandTilde(p, home string) string {
	if p == "~" {
		if home == "" {
			return p
		}
		return home
	}
	if e, ok := TildeHome(p, home); ok {
		return filepath.Clean(e)
	}
	return p
}

// TildeHome is p with a leading `~` or `~/` replaced by home, the way a shell
// expands a tilde for the account's own home, and true; the rest of p is kept
// as written, not cleaned, so a `..` after a link is still there for a reading
// that resolves the link before it climbs. It answers p and false for any
// other p (`~user`, a `~` later in the word, no `~` at all) and for every p
// when home is empty.
func TildeHome(p, home string) (string, bool) {
	if home == "" || (p != "~" && !strings.HasPrefix(p, "~/")) {
		return p, false
	}
	if p == "~" {
		return home, true
	}
	return strings.TrimSuffix(home, string(filepath.Separator)) + p[1:], true
}

// ExpandHome is ExpandTilde, and also the parameter spellings of the home
// directory a command line may carry unexpanded (`$HOME/`, `${HOME}/`). It is
// for text no shell has expanded yet; a word a shell has already expanded
// takes ExpandTilde alone, because a `$HOME` left in it was quoted.
func ExpandHome(p, home string) string {
	if home == "" {
		return p
	}
	for _, prefix := range []string{"$HOME/", "${HOME}/"} {
		if rest, ok := strings.CutPrefix(p, prefix); ok {
			return filepath.Join(home, rest)
		}
	}
	return ExpandTilde(p, home)
}
