package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// staleusage.go — the named refusal for an unknown command or flag on a binary
// that can prove it is stale (iss-2608230943088357).
//
// The plugin surface (commands/*.md) and the plugin binary ship from one
// release, but they drift: a plugin update lands a newer surface before the
// bootstrap re-provisions the binary, a cached root goes stale, a PATH copy
// outlives the root it was copied from. A page then tells the reader to run a
// verb the binary predates, and cobra answers `unknown command "update"` or
// `unknown flag: --yes` — the shape of a malformed invocation, not of a stale
// install, and nothing points at the plugin update or the next rung of the
// resolution ladder.
//
// staleUsageNote adds one sentence to that error, derived only from what the
// binary can prove on disk (adr-38: no network on any path the user did not
// ask to reach the network). Its sources, in order of strength:
//
//  0. A build scripts/abcd.sh left in a checkout's local tier and ran directly is
//     judged first by that checkout's own command pages: one documenting what
//     the binary refused proves it is behind the tree, and it is sent to the
//     script.
//  1. The command surface beside the plugin root documents the very verb (or
//     flag) the binary refused. That is direct evidence the surface is newer
//     than the binary, and the remedy follows where the binary sits: a source
//     checkout is rebuilt, a plugin-root binary is replaced by a plugin update,
//     a PATH copy takes `abcd update`, and a local `dev` build elsewhere (`go
//     run` from a source checkout) is only told the thing is not in this build.
//  2. Otherwise, the disk-only vintage comparison `abcd --version` already
//     renders: behind the checkout tip (dogfood) or differing from the release
//     the plugin cache pinned.
//  3. Otherwise nothing — cobra's line stands alone, byte-for-byte.
//
// The exit code, the stdout/stderr split, and the JSON envelope are untouched;
// only the text gains a line, the way hookPlaneSkewNote already does on the
// hook plane.

// osExecutable is os.Executable, overridable so a test can place the running
// binary inside or outside a plugin root without re-execing itself.
var osExecutable = os.Executable

// checkoutMark is vintage.CheckoutMark, overridable so a test can say whether
// scripts/abcd.sh started the running binary.
var checkoutMark = vintage.CheckoutMark

// unknownCommandRe matches cobra's unknown-command line: the token and the
// command path, both rendered with %q.
var unknownCommandRe = regexp.MustCompile(`^unknown command ("(?:[^"\\]|\\.)*") for ("(?:[^"\\]|\\.)*")`)

// unknownFlagRe matches pflag's unknown-flag line. The shorthand form
// (`unknown shorthand flag: 'x' in -xyz`) is left alone: a one-letter flag is
// not evidence a page could be searched for.
var unknownFlagRe = regexp.MustCompile(`^unknown flag: (--\S+)`)

// verbShape and flagShape are the only token shapes that ever reach the
// filesystem or a regexp: a verb token is joined into a path under commands/,
// so anything else — a path fragment, a capital, a dot — is not looked up.
var (
	verbShape = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	flagShape = regexp.MustCompile(`^--[a-z][a-z0-9-]*$`)
)

// dispatcherPage is the command page documenting the bare `abcd` call itself —
// the status board and the record-id dispatch — rather than a verb under it.
const dispatcherPage = "abcd"

// pagesWithNoVerb are the command pages that document no binary verb, each
// with what the token is instead. Since the last host-delegated pages folded
// into the library page (spc-2610100613109045 step 6), only the dispatcher
// page is one. A page existing for one of these tokens proves nothing about
// the binary's age, so staleUsageNote names what the token is rather than
// calling an up-to-date binary stale (iss-2609200953255336,
// iss-2609240519471816). The surface-parity test reads this set, so a new
// page with no verb is added here or the parity check reads its missing verb
// as drift.
var pagesWithNoVerb = map[string]string{
	dispatcherPage: "`abcd` is the binary itself, not one of its commands — the page /abcd:abcd documents the bare call; did you mean `abcd <record-id>` (or bare `abcd` for the status board)?",
}

// retiredTokens are top-level tokens whose page or verb was retired with no
// alias (adr-40, itd-2610090831227812), each with what answers instead. The
// command still refuses; the note only names the successor, so a binary that
// does not know a retired name is never called stale for it. A token here has
// no page, so it is not in pagesWithNoVerb.
var retiredTokens = map[string]string{
	"consult":           "`consult` folded into the library page: run /abcd:library, which searches the sources corpus in the host agent and records an influence with `abcd library ledger`",
	"ingest":            "`ingest` folded into the library page: run /abcd:library, where `abcd library add` registers a document in the sources corpus; `abcd library ingest` distils a source into memory pages and registers nothing",
	"prepare-this-repo": "`prepare-this-repo` folded into ahoy install: run /abcd:ahoy install, which prepares the repository in the host agent around the binary's `abcd ahoy install`",
	"changelog":         "`changelog` merged into launch as its preview: run `abcd launch --dry-run`, which renders the release cut (derived version, records, guard verdict) beside the bundle report",
	"source":            "`source` merged into the library verb: run `abcd library` for the sources corpus beside the memory store, and `abcd library init`, `add`, `declassify`, `ledger`, `sync-banlist` or `cite-check` for the corpus's verbs",
	"version":           "`version` is a root flag, not a verb: run `abcd --version`, and bare `abcd` shows the installed version as the board's last line (asking for a newer release is the update verb's --check)",
}

// maxCommandPageBytes caps a command-page read; the pages are a few KiB.
const maxCommandPageBytes = 256 << 10

// usageSkew is what the user typed that the binary could not parse: the
// command path the binary does know, then either the verb it does not or the
// flag it does not.
type usageSkew struct {
	known    []string // the command path below the root the binary resolved
	verb     string   // the unknown verb under known; "" for a flag-only skew
	flag     string   // the unknown flag, consulted only when verb is ""
	subVerbs bool     // the command at known has sub-verbs (flag skews only)
}

// staleUsageNote is the sentence appended to a usage error, or "" when the
// error is not an unknown command/flag or the disk proves nothing.
func staleUsageNote(root *cobra.Command, args []string, msg string) string {
	skew, ok := classifyUsageError(root, args, msg)
	if !ok {
		return ""
	}
	// A top-level token whose page documents no verb is not evidence of age,
	// and neither the page nor the vintage is consulted for it: a rebuild or an
	// update adds no verb that was never meant to exist.
	if len(skew.known) == 0 {
		if what, noVerb := pagesWithNoVerb[skew.verb]; noVerb {
			return what
		}
		if what, retired := retiredTokens[skew.verb]; retired {
			return what
		}
	}
	// A status/show sub-verb under a record verb is answered by the record
	// dispatcher, not by a newer binary (iss-2609190337466942).
	if len(skew.known) == 1 {
		if hint := recordReadHint(skew.known[0], positionalsFrom(args, skew.verb)); hint != "" {
			return hint
		}
	}
	// A build scripts/abcd.sh left in a checkout's local tier and ran directly is
	// judged by that checkout's own pages, whichever plugin root resolves (in
	// a plain terminal none may): it is the tree as it stood at the script's
	// last run, so a page the tree has since gained is proof it is behind.
	if checkout, left := leftCheckoutBuild(); left {
		if what, documented := surfaceDocuments(checkout, skew); documented {
			return fmt.Sprintf("this checkout's command surface documents %s, which is not in this build — a build scripts/abcd.sh left in the checkout's local tier, run directly, so it is the tree as it stood when the script last ran; run it through the checkout's `scripts/abcd.sh`, which rebuilds it first", what)
		}
	}
	pluginRoot, rootOK := ahoy.ResolvePluginRoot()
	inRoot := rootOK && executableUnder(pluginRoot) && !executableIsCheckoutBuild(pluginRoot)
	if rootOK {
		if what, documented := surfaceDocuments(pluginRoot, skew); documented {
			switch {
			case inRoot && isSourceCheckout(pluginRoot):
				return fmt.Sprintf("this binary predates %s its command surface documents — the plugin root is a source checkout, so rebuild it with `make build`", what)
			case inRoot:
				return fmt.Sprintf("this binary predates %s its plugin surface documents — %s", what, update.RemedyPluginUpdate)
			case !releaseBuild():
				// Outside every plugin root and unstamped by the release: `go
				// run` from a source checkout (its build cache), a hand-run `go
				// build`. Not a copy `abcd update` provisioned, so updating it
				// changes nothing and its age is not what the page proves
				// (iss-2610120921425348). The stamp is compiled in, so no path,
				// cwd or environment can talk a release copy out of its remedy
				// or a local build into one.
				return fmt.Sprintf("the plugin surface documents %s, which is not in this build — an unstamped `dev` build, not a release binary, so the surface is no evidence that it is stale", what)
			default:
				return fmt.Sprintf("this binary predates %s the plugin surface it was provisioned from documents — this PATH copy is stale; run `abcd update`", what)
			}
		}
	}
	// No page names what was typed (a typo, or a surface no older than the
	// binary): fall back to the vintage `abcd --version` renders, git-only and
	// disk-only. A fresh or undeterminable vintage says nothing.
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	vin := ahoy.Vintage(cwd)
	if vin.Report.Outcome != vintage.Stale {
		return ""
	}
	if vin.Source == ahoy.VintageSourceCheckoutTip {
		// Ancestry-guarded, so the direction may be claimed (vintage.go).
		return fmt.Sprintf("this binary was built from commit %s but this checkout is at %s — it is behind its own source, so rebuild it with `make build`",
			shortSHA(vin.Report.Current), shortSHA(vin.Report.Expected))
	}
	// A version/pin comparison is string equality, so it is non-directional:
	// name both values, claim neither is ahead. The tag comes from a file the
	// bootstrap wrote, unchecked upstream — sanitise it like skew.go does.
	remedy := "this PATH copy may be stale; run `abcd update`"
	if inRoot {
		remedy = update.RemedyPluginUpdate
	}
	// The reference is named as what it is: the plugin root's own manifest,
	// or its download record (iss-2611251806207803).
	return fmt.Sprintf("this binary is %s and the %s names %s — the two differ, so %s",
		termsafe.Sanitize(vin.Report.Current), vin.Source, termsafe.Sanitize(vin.Report.Expected), remedy)
}

// classifyUsageError reads the skew out of a cobra usage error. An unknown
// command names both the token and the path in its own line, so that is
// parsed. An unknown flag names only the flag: cobra parses flags BEFORE it
// validates positionals, so `abcd update --yes` on a binary without `update`
// fails on `--yes` and the verb the reader actually wanted never appears —
// the positionals are walked against the tree to recover it.
func classifyUsageError(root *cobra.Command, args []string, msg string) (usageSkew, bool) {
	if m := unknownCommandRe.FindStringSubmatch(msg); m != nil {
		tok, err := strconv.Unquote(m[1])
		if err != nil {
			return usageSkew{}, false
		}
		path, err := strconv.Unquote(m[2])
		if err != nil {
			return usageSkew{}, false
		}
		fields := strings.Fields(path)
		if len(fields) == 0 || fields[0] != root.Name() {
			return usageSkew{}, false
		}
		return usageSkew{known: fields[1:], verb: tok}, true
	}
	if m := unknownFlagRe.FindStringSubmatch(msg); m != nil {
		known, verb, at := walkKnownPath(root, args)
		// The match ends at the first space, so an argument holding a flag
		// and its value ("--open x", one argument from a shell that did not
		// split it) reads as the bare flag. A flag this command defines, its
		// own or inherited, is not one the build predates, whatever a page
		// says (iss-2611281043117150).
		if verb == "" && definesFlag(at, strings.TrimPrefix(m[1], "--")) {
			return usageSkew{}, false
		}
		return usageSkew{known: known, verb: verb, flag: m[1], subVerbs: at.HasSubCommands()}, true
	}
	return usageSkew{}, false
}

// definesFlag reports whether cmd takes the long flag name, declared on it
// or inherited from a parent's persistent flags.
func definesFlag(cmd *cobra.Command, name string) bool {
	return cmd.Flags().Lookup(name) != nil || cmd.InheritedFlags().Lookup(name) != nil
}

// walkKnownPath descends the tree along the positional tokens of args and
// returns the path the binary knows, the first token it does not, and the
// command the known path ends at. A token under a leaf is an argument, never an
// unknown verb; a flag value that looks positional can only ever make the
// lookup fail safe (no page is named for it).
func walkKnownPath(root *cobra.Command, args []string) (known []string, unknown string, at *cobra.Command) {
	cur := root
	for _, tok := range args {
		if strings.HasPrefix(tok, "-") {
			continue
		}
		if !cur.HasSubCommands() {
			return known, "", cur
		}
		next := subcommandNamed(cur, tok)
		if next == nil {
			return known, tok, cur
		}
		known = append(known, tok)
		cur = next
	}
	return known, "", cur
}

// subcommandNamed is findByPath's one-level form that also honours aliases,
// which cobra resolves and findByPath (built for construction-time lookups)
// deliberately does not.
func subcommandNamed(cur *cobra.Command, tok string) *cobra.Command {
	for _, sub := range cur.Commands() {
		if sub.Name() == tok || sub.HasAlias(tok) {
			return sub
		}
	}
	return nil
}

// surfaceDocuments reports whether the command surface at pluginRoot documents
// what the binary refused, and how to name it. A top-level verb is documented
// by its own page, commands/<verb>.md. A sub-verb is documented when its
// top-level page hands it over as an invocation in any of the ladder's
// spellings (`"${CLAUDE_PLUGIN_ROOT}/abcd" capture resolve`, `abcd capture
// resolve`, `/abcd:capture resolve`); a flag when the typed command's own
// synopsis carries it (synopsisCarriesFlag) or, when no fenced synopsis does,
// when the page's argument-hint front matter names it in the typed command's
// own alternative (hintCarriesFlag, iss-2610121431244546): capture.md gives
// `resolve`'s --commit there and in prose alone. Prose that merely contains
// the word is not evidence: "status" appears in most pages without `<verb>
// status` being a command, and an inline-backtick flag in prose is none either
// (iss-2610120921497084).
func surfaceDocuments(pluginRoot string, s usageSkew) (what string, ok bool) {
	for _, k := range s.known {
		if !verbShape.MatchString(k) {
			return "", false
		}
	}
	if s.verb != "" {
		if !verbShape.MatchString(s.verb) {
			return "", false
		}
		full := strings.Join(append(append([]string{}, s.known...), s.verb), " ")
		what = "the `" + full + "` command"
		if len(s.known) == 0 {
			return what, isRegularFile(commandPagePath(pluginRoot, s.verb))
		}
		body := readCommandPage(pluginRoot, s.known[0])
		if body == "" {
			return "", false
		}
		re := regexp.MustCompile(invocationHead + regexp.QuoteMeta(full) + `(?:[^A-Za-z0-9-]|$)`)
		return what, re.MatchString(body)
	}
	if !flagShape.MatchString(s.flag) {
		return "", false
	}
	page := "abcd"
	if len(s.known) > 0 {
		page = s.known[0]
	}
	body := readCommandPage(pluginRoot, page)
	if body == "" {
		return "", false
	}
	what = "the `" + s.flag + "` flag of `" + strings.Join(append([]string{"abcd"}, s.known...), " ") + "`"
	return what, synopsisCarriesFlag(body, s) || hintCarriesFlag(body, s)
}

// abcdWord is abcd as a word of its own: at the start of the text or after a
// character no program name continues through, so `myabcd` and `my-abcd` are
// other programs (iss-2610142319008919). The character before abcd is part of
// the match; only a match's end is ever read.
const abcdWord = `(?:^|[^A-Za-z0-9_-])abcd`

// invocationHead is an abcd invocation up to its command path, in each
// spelling a page uses: `abcd capture`, `"${CLAUDE_PLUGIN_ROOT}/abcd" capture`
// and `/abcd:capture`. The path follows the slash form's colon or whitespace,
// never abcd directly: `abcdcapture` invokes nothing.
const invocationHead = abcdWord + `(?::|["']?\s+)`

// synopsisCarriesFlag reports whether a synopsis line for the typed command —
// an invocation of exactly s.known inside a fenced block — names s.flag after
// it. The rest of the page is not evidence (iss-2610120921497084): build.md
// mentions `/abcd:drain --dry-run` in prose, and implement.md gives --run to
// `implement step` and `implement receipt`, not to `implement log`. An
// invocation of the path followed by a verb-shaped word, where the command has
// sub-verbs, is a deeper sub-verb's synopsis (`implement outage record` is not
// `implement outage`'s); where it has none, the word is an argument.
func synopsisCarriesFlag(body string, s usageSkew) bool {
	head := abcdWord + `["':]?`
	if len(s.known) > 0 {
		head = invocationHead + regexp.QuoteMeta(strings.Join(s.known, " "))
	}
	invocation := regexp.MustCompile(head + `(?:\s|$)`)
	flag := flagWord(s.flag)
	// Which lines are fenced is mdrecord's to say, under the rule the site
	// renders command pages by: a page nests fences in list items (ahoy.md's
	// install steps), and ListNested reads those as TopLevel cannot.
	lines := strings.Split(body, "\n")
	for _, sp := range mdrecord.Read(lines, mdrecord.ListNested).Fences {
		end := sp.End
		if sp.Closed {
			end-- // the closing delimiter line
		}
		if synopsisInBlock(lines[sp.Start+1:end], s, invocation, flag) {
			return true
		}
	}
	return false
}

// flagWord matches flag as a word of its own, its text the first submatch: a
// longer flag it begins (`--commits` for `--commit`) is another flag.
func flagWord(flag string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^A-Za-z0-9-])(` + regexp.QuoteMeta(flag) + `)(?:[^A-Za-z0-9-]|$)`)
}

// hintCarriesFlag reports whether the page's argument-hint front matter names
// s.flag in the typed command's own alternative (iss-2610121431244546). The
// hint is split on its top-level ` | ` (hintAlternatives); the alternative
// that opens with the typed sub-verb path below the page's verb is the typed
// command's, and on a page's own verb (no sub-verb typed) every alternative
// is, except one that opens with a verb-shaped word where the command has
// sub-verbs, which is a sub-verb's, as synopsisInBlock reads a synopsis. A
// page with no hint, or one that is not a single-line string, is no evidence.
func hintCarriesFlag(body string, s usageSkew) bool {
	hint, ok := argumentHint(body)
	if !ok {
		return false
	}
	sub := ""
	if len(s.known) > 1 {
		sub = strings.Join(s.known[1:], " ")
	}
	flag := flagWord(s.flag)
	for _, alt := range hintAlternatives(hint) {
		rest := alt
		if sub != "" {
			r, opens := strings.CutPrefix(alt, sub)
			if !opens || r != "" && r[0] != ' ' {
				continue
			}
			rest = r
		}
		if s.subVerbs && verbShape.MatchString(leadingField(rest)) {
			continue
		}
		if flag.MatchString(rest) {
			return true
		}
	}
	return false
}

// argumentHint is the value of the page's top-level argument-hint key, read
// from its leading front matter block as a single-line string
// (frontmatter.ScalarString); ok is false for a page with no block, no key, or
// a value of another shape.
func argumentHint(body string) (string, bool) {
	lines := strings.Split(body, "\n")
	end := frontmatter.Close(lines)
	for i := 1; i < end; i++ {
		if v, ok := strings.CutPrefix(strings.TrimRight(lines[i], "\r"), "argument-hint:"); ok {
			return frontmatter.ScalarString(v)
		}
	}
	return "", false
}

// hintAlternatives splits an argument hint into its alternatives at each ` | `
// outside brackets, braces, parentheses, an angle-bracketed placeholder and
// double quotes: `--impact <additive|breaking|fix>` and `[--date <d> | --log
// <file>]` each spell a choice within one alternative. A hint wrapped whole in
// one bracket pair (`[install | doctor | --dry-run]`) is split inside it. A
// hint whose brackets or quotes do not balance has no alternatives: an
// unclosed one would run every alternative after it into the first, and
// lend that one a flag another sub-verb takes.
func hintAlternatives(hint string) []string {
	hint = strings.TrimSpace(hint)
	if close := closingBracket(hint); close == len(hint)-1 && close > 0 {
		hint = strings.TrimSpace(hint[1:close])
	}
	var alts []string
	depth, start := 0, 0
	quoted := false
	for i := 0; i < len(hint); i++ {
		switch c := hint[i]; {
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '[' || c == '{' || c == '(' || c == '<':
			depth++
		case c == ']' || c == '}' || c == ')' || c == '>':
			if depth == 0 {
				return nil
			}
			depth--
		case c == '|' && depth == 0 && i > 0 && hint[i-1] == ' ' && i+1 < len(hint) && hint[i+1] == ' ':
			alts = append(alts, strings.TrimSpace(hint[start:i]))
			start = i + 1
		}
	}
	if depth != 0 || quoted {
		return nil
	}
	return append(alts, strings.TrimSpace(hint[start:]))
}

// closingBracket is the index of the `]` that closes the `[` hint opens with,
// or -1 when it opens with none or nothing closes it.
func closingBracket(hint string) int {
	if !strings.HasPrefix(hint, "[") {
		return -1
	}
	depth := 0
	for i := 0; i < len(hint); i++ {
		switch hint[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// synopsisInBlock is synopsisCarriesFlag over the content lines of one fenced
// block. A wrapped synopsis never runs past its block's closing delimiter.
func synopsisInBlock(block []string, s usageSkew, invocation, flag *regexp.Regexp) bool {
	// A synopsis wrapped with trailing backslashes, joined so far; a builder,
	// because recopying the joined text per wrapped line is quadratic too.
	var held strings.Builder
	for _, line := range block {
		if cont, wrapped := strings.CutSuffix(strings.TrimRight(line, " \t"), `\`); wrapped {
			held.WriteString(cont)
			held.WriteByte(' ')
			continue
		}
		if held.Len() > 0 {
			held.WriteString(line)
			line = held.String()
			held.Reset()
		}
		invocations := invocation.FindAllStringIndex(line, -1)
		if len(invocations) == 0 {
			continue
		}
		// One pass over the line for each pattern, never one per invocation: a
		// page repeating an invocation along one line would otherwise rescan
		// the rest of it each time. The flag counts for an invocation when an
		// occurrence starts at or past the invocation's end and before the
		// first control operator after it (iss-2610142319015643): in `abcd
		// lint | jq --frob`, --frob is jq's. Invocations, flags and operators
		// all come in line order, so one forward walk pairs them.
		var flags []int
		for _, m := range flag.FindAllStringSubmatchIndex(line, -1) {
			flags = append(flags, m[2])
		}
		ops := controlOperators(line)
		f, o := 0, 0
		for _, loc := range invocations {
			if s.subVerbs && verbShape.MatchString(leadingField(line[loc[1]:])) {
				continue
			}
			for o < len(ops) && ops[o] < loc[1] {
				o++
			}
			end := len(line)
			if o < len(ops) {
				end = ops[o]
			}
			for f < len(flags) && flags[f] < loc[1] {
				f++
			}
			if f < len(flags) && flags[f] < end {
				return true
			}
		}
	}
	return false
}

// controlOperators is where each shell control operator on a synopsis line
// starts, in line order: `;`, `&&` and `||` anywhere, and `|`, `&` and `|&`
// standing as words of their own. A synopsis spells alternatives with the
// same characters — `--role first|second`, `--private|--public`, `[--date
// <d> | --log <file>]`, `"<id | text>"` — so nothing inside quotes, brackets,
// braces, parentheses or an angle-bracketed placeholder is an operator, and
// neither is a pipe joined to a word on either side. An ampersand inside a
// redirection (`2>&1`, `&>file`) is joined to it, so it is none either, and
// a comment holds none: it glosses the invocation it follows. A
// line this misreads as holding an operator only withholds the stale-binary
// note; it never grants one.
func controlOperators(line string) []int {
	var ops []int
	var quote byte
	nest, angle := 0, 0
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else if c == '\\' && quote == '"' {
				i++
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '\\':
			i++
		case c == '[' || c == '{' || c == '(':
			nest++
		case c == ']' || c == '}' || c == ')':
			if nest > 0 {
				nest--
			}
		case c == '<':
			if i+1 < len(line) && (i == 0 || line[i-1] != '<') && !strings.ContainsRune(" \t<>&|=();'\"", rune(line[i+1])) {
				angle++
			}
		case c == '>':
			if angle > 0 {
				angle--
			}
		case nest > 0 || angle > 0:
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			// A comment ends the command; a page's comment glosses the
			// invocation before it (`# private; --public only once ...`).
			return ops
		case c == ';':
			ops = append(ops, i)
		case c == '&' || c == '|':
			j := i
			for j < len(line) && (line[j] == '&' || line[j] == '|') {
				j++
			}
			word := line[i:j]
			alone := (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') && (j == len(line) || line[j] == ' ' || line[j] == '\t')
			if word == "&&" || word == "||" || (alone && (word == "|" || word == "&" || word == "|&")) {
				ops = append(ops, i)
			}
			i = j - 1
		}
	}
	return ops
}

// leadingField is strings.Fields(s)[0] (or ""), reading only as far as it —
// archive.go's firstField splits the whole string, the rescan this avoids.
func leadingField(s string) string {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	if end := strings.IndexFunc(s, unicode.IsSpace); end >= 0 {
		return s[:end]
	}
	return s
}

func commandPagePath(pluginRoot, verb string) string {
	return filepath.Join(pluginRoot, "commands", verb+".md")
}

// readCommandPage returns the page's text, or "" when it is absent, unreadable,
// or larger than a command page can be.
func readCommandPage(pluginRoot, verb string) string {
	data, err := fsutil.ReadGuarded(commandPagePath(pluginRoot, verb), maxCommandPageBytes)
	if err != nil {
		return ""
	}
	return string(data)
}

func isRegularFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}

// releaseBuild reports whether the release stamped this binary's version
// (`make build VERSION=<tag>`); every other build answers "dev", the test the
// vintage comparison applies to the same value (ahoy.vintageFrom).
func releaseBuild() bool {
	return core.Version != "" && core.Version != "dev"
}

// isSourceCheckout reports whether a plugin root is abcd's own source checkout,
// by the one layout check abcdrepo.LooksLikeSourceTree keeps.
func isSourceCheckout(pluginRoot string) bool {
	return abcdrepo.LooksLikeSourceTree(pluginRoot)
}

// executableUnder reports whether the running binary sits inside root — beside
// its hooks/ (a provisioned plugin root) or below it (the dogfood layout's
// repo-root link into bin/). Both sides are canonicalised, the executable by
// its directory so a path the seam names but the disk lacks still compares.
func executableUnder(root string) bool {
	exe, err := osExecutable()
	if err != nil {
		return false
	}
	dir, base := filepath.Split(exe)
	exe = filepath.Join(canonicalPath(dir), base)
	return strings.HasPrefix(exe, canonicalPath(root)+string(filepath.Separator))
}

// executableIsCheckoutBuild reports whether the running binary is the build
// scripts/abcd.sh makes in root's local tier (abcdrepo.CheckoutBuildRel). It sits
// inside the checkout, but it is the tree as it stood when the script ran it,
// not an artefact `make build` refreshes, so a page documenting what it lacks
// gets a dev build's note, never the rebuild remedy (iss-2610241240133009).
func executableIsCheckoutBuild(root string) bool {
	exe, err := osExecutable()
	if err != nil {
		return false
	}
	dir, base := filepath.Split(exe)
	return filepath.Join(canonicalPath(dir), base) == filepath.Join(canonicalPath(root), filepath.FromSlash(abcdrepo.CheckoutBuildRel))
}

// leftCheckoutBuild reports the checkout whose local tier the running binary
// sits in (abcdrepo.CheckoutBuildRel) when it is not the build scripts/abcd.sh has
// just made and started: a copy left there and run directly, which is as old
// as the script's last run, whatever the tree has become since.
func leftCheckoutBuild() (checkout string, ok bool) {
	exe, err := osExecutable()
	if err != nil {
		return "", false
	}
	dir, base := filepath.Split(exe)
	exe = filepath.Join(canonicalPath(dir), base)
	checkout, ok = strings.CutSuffix(filepath.ToSlash(exe), "/"+abcdrepo.CheckoutBuildRel)
	if !ok || fsutil.SameFile(exe, checkoutMark()) {
		return "", false
	}
	return filepath.FromSlash(checkout), true
}

func canonicalPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}
