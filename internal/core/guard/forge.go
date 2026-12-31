package guard

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/assistedby"
	"github.com/intentdriven/abcd/internal/core/issuemention"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The forge-text check (iss-2610142210511831). The text an agent hands the
// forge CLI for a pull request, an issue or a comment is public the moment it
// is posted, and the forge keeps the pre-edit revision of it, so a live
// agent-session URL or a tool's attribution footer in it cannot be taken back.
// The commit-msg gate judges commit messages only; nothing judged this text
// before it left but an agent re-reading what it had already posted.
//
// The shell guard already sees every command an agent runs, so it is where the
// check goes, and it is abcd itself that runs it: no binary is looked up, and
// none can be missing. It judges with scanner.CheckOutbound, the one definition
// of the outbound policy `abcd lint outbound` applies, never a second pattern
// list.
//
// It is the repository's choice and never abcd's default (abcd-fixes-what-it-
// adds): it runs only where `.abcd/config.json` carries `outbound.forge: true`,
// which `abcd ahoy install --outbound` writes. That is a fact about the
// repository and the text, not about the command's words, so no Pattern can say
// it; the guard raises it under reserved ids of its own, as git-stash-shared-
// stack does.
//
// What it reads (first version): `gh pr create|new|edit|comment` and `gh issue
// create|new|edit|comment`, their --title/-t, --body/-b and --body-file/-F in
// every spelling (`--body x`, `--body=x`, `-b x`, `-bx`, `-b=x`), a value written
// out in full on the line, a `$(cat <<'EOF' … EOF)` the tokenizer reads as the
// document it prints, and a body file read through the guard's guarded read.
// What it does not see is named in commands/guard.md.
//
// Two checks a hosted run made after the push are made here too, on a pull
// request's own text (`gh pr create|new|edit`), because a failure either found
// in CI cost a push and a run to learn what the text on the line already said:
//
//   - the disclosure (iss-2609061525437969): a body carries an Assisted-by line
//     in one of the three accepted forms, judged as the attribution gate's
//     body arm judges it (assistedby.JudgeBody), under the same opt-in, since
//     the bundled COMMITTING rule holds a pull request's body to it as it holds
//     a commit;
//   - the mentions (iss-2610261152125261): every issue id the title and body
//     name is declared by a `Resolves:` or `Refs:` line (RS004, through
//     issuemention), under an opt-in of its own, `outbound.declare_mentions`,
//     since RS004 is a rule a repository adopts, not one abcd bundles.

const (
	// forgeTextEntryID is the reserved id a posting command whose text breaks
	// the outbound policy is blocked under.
	forgeTextEntryID = "forge-text-outbound"

	// forgeUnreadEntryID is the reserved id for forge text the guard could not
	// judge: a body file it cannot read or place, or a scanner configuration
	// that does not load. A warn, never a block and never a silent pass.
	forgeUnreadEntryID = "forge-text-unread"

	// forgeDisclosureEntryID is the reserved id a pull request's body is
	// blocked under when it carries no Assisted-by line in an accepted form
	// (iss-2609061525437969).
	forgeDisclosureEntryID = "forge-text-disclosure"

	// forgeMentionEntryID is the reserved id a pull request's title and body
	// are blocked under when they name an issue id without declaring their
	// relation to it (iss-2610261152125261).
	forgeMentionEntryID = "forge-text-mention"

	// forgeCommentEntryID is the reserved id a pull request's body is warned
	// under when it holds an HTML comment outside a fenced block: hidden on
	// the rendered page, read whole by every gate (iss-2612052215175468).
	forgeCommentEntryID = "forge-text-comment"

	familyForge = "forge text"

	// maxForgeTexts bounds the texts one check judges. Each builds a scanner
	// from the repository's configuration, so a line of thousands of posting
	// commands would cost thousands of them; past the bound the check warns
	// that it stopped (forge-text-unread). No posting command carries more
	// than three texts, and no everyday line holds more than a few commands.
	maxForgeTexts = 16

	// maxForgeReadBytes is the body files' own read budget for one check.
	// It is never the scripts' budget (maxScriptFiles, maxScriptReadBytes):
	// the forge check runs first, so drawing on that one let a line's body
	// files spend what a script it then runs needed, and a script the guard
	// would block was only warned about. The file count is bounded by
	// maxForgeTexts already.
	maxForgeReadBytes = 1 << 20

	// maxForgeConfigBytes caps the config.json the opt-in is read from, the cap
	// the registry load uses for .abcd/guard.json.
	maxForgeConfigBytes = maxGuardFileBytes
)

// ForgeTextOptedIn reports whether the repository at repoRoot opted into the
// forge-text check: `.abcd/config.json` carries `outbound.forge: true`, a JSON
// boolean. Anything else — no file, a file that does not parse, a symlinked
// .abcd or config.json, a value that is not true — is not opted in. It is the
// one reader of the key; `abcd ahoy` asks it too.
func ForgeTextOptedIn(repoRoot string) bool {
	forge, _ := forgeOptIns(repoRoot)
	return forge
}

// ForgeMentionsOptedIn reports whether the repository at repoRoot also opted
// into the mention check: `outbound.declare_mentions: true` beside
// `outbound.forge: true`. `abcd land` asks it before it judges the body it
// composes, so a body is held to the rules the guard would hold it to.
func ForgeMentionsOptedIn(repoRoot string) bool {
	_, mentions := forgeOptIns(repoRoot)
	return mentions
}

// forgeOptIns reads both of the check's keys from `.abcd/config.json`:
// `outbound.forge` and `outbound.declare_mentions`, each on only as the JSON
// boolean true, and the second only beside the first.
func forgeOptIns(repoRoot string) (forge, mentions bool) {
	if repoRoot == "" {
		return false, false
	}
	if di, err := os.Lstat(filepath.Join(repoRoot, ".abcd")); err != nil || di.Mode()&os.ModeSymlink != 0 {
		return false, false
	}
	data, err := fsutil.ReadGuarded(filepath.Join(repoRoot, ".abcd", "config.json"), maxForgeConfigBytes)
	if err != nil {
		return false, false
	}
	var cfg struct {
		Outbound struct {
			Forge           bool `json:"forge"`
			DeclareMentions bool `json:"declare_mentions"`
		} `json:"outbound"`
	}
	if json.Unmarshal(data, &cfg) != nil {
		return false, false
	}
	return cfg.Outbound.Forge, cfg.Outbound.Forge && cfg.Outbound.DeclareMentions
}

// forgeGate is the opt-in of the repository a registry was loaded for, read
// the first time a posting command asks, so a line with no gh in it costs no
// file read.
type forgeGate struct {
	root     string
	once     sync.Once
	armed    bool
	mentions bool
}

func newForgeGate(root string) *forgeGate { return &forgeGate{root: root} }

func (g *forgeGate) read() { g.once.Do(func() { g.armed, g.mentions = forgeOptIns(g.root) }) }

func (g *forgeGate) on() bool {
	g.read()
	return g.armed
}

// mentionsOn reports whether the mention check runs too.
func (g *forgeGate) mentionsOn() bool {
	g.read()
	return g.mentions
}

// forgePost is one posting command on the line: the segment it stands in, the
// command as `gh <group> <verb>`, and the text values it hands the forge.
// opaque reports a body or body-file flag whose value the line does not fix
// (`--body "$BODY"`), which no check reads but which may hold what a check
// looks for; opaqueTitle reports the same of a title.
type forgePost struct {
	seg         int
	command     string
	values      []forgeValue
	opaque      bool
	opaqueTitle bool
}

// forgeValue is one value of --title, --body or --body-file. tok is the token
// index of a value written as its own word, -1 for one attached to its flag;
// fixed reports whether the line fixes the word (no substitution whose output
// is unknown, no variable). shadowed marks a title a later title flag on the
// same command overrides: gh, through pflag, posts the last value of a
// repeated string flag, so the mention check reads only that one.
type forgeValue struct {
	flag     string
	text     string
	tok      int
	fixed    bool
	shadowed bool
}

// forgePosting reports whether `gh <group> <verb>` posts text to the forge.
func forgePosting(group, verb string) bool {
	if group != "pr" && group != "issue" {
		return false
	}
	switch verb {
	case "create", "new", "edit", "comment":
		return true
	}
	return false
}

// forgeWord is the text of token i as gh will receive it, when the line fixes
// it: a literal word, or a word whose substitutions print fixed text (a
// `$(cat <<'EOF' … EOF)`). fixed is false for the second, which has no token
// text a path can be resolved from.
func forgeWord(s segment, i int) (text string, fixed, ok bool) {
	tok := s.tokens[i]
	if !isUnknown(tok) && !strings.ContainsRune(tok, varMark) {
		return tok, true, true
	}
	lit, has := s.literal[i]
	if !has {
		return "", false, false
	}
	if lit.split {
		return strings.Join(lit.words, " "), false, true
	}
	return lit.text, false, true
}

// ghRepoFlags are gh's options that take the next word as their value
// wherever they stand, before the command group as after it: `gh -R o/r pr
// create` is `gh pr create` on o/r.
var ghRepoFlags = []string{"-R", "--repo"}

// forgePostsOf returns the posting commands segment s runs. complete is false
// when a gh site's words had more readings than the guard follows, so a
// posting command among them may not have been found.
func forgePostsOf(s segment, seg int) (out []forgePost, complete bool) {
	complete = true
	for _, a := range sitesNamed(s, "gh") {
		args := s.tokens[a.idx+1:]
		readings, all := operandReadings(args, ghRepoFlags, 2)
		complete = complete && all
		for _, idx := range readings {
			if len(idx) < 2 {
				continue
			}
			group, _, ok1 := forgeWord(s, a.idx+1+idx[0])
			verb, _, ok2 := forgeWord(s, a.idx+1+idx[1])
			if !ok1 || !ok2 || !forgePosting(group, verb) {
				continue
			}
			values, opaque, opaqueTitle := forgeValues(s, a.idx+1+idx[1]+1)
			out = append(out, forgePost{seg: seg, command: "gh " + group + " " + verb, values: values, opaque: opaque, opaqueTitle: opaqueTitle})
			break
		}
	}
	return out, complete
}

// The text flags, by what each hands the forge.
const (
	forgeTitle    = "title"
	forgeBody     = "body"
	forgeBodyFile = "body file"
)

// ghBoolShorts are the boolean shorthands of gh's posting commands (--draft,
// --editor, --fill, --web, --help), the ones pflag lets a text flag follow in
// one word: `-db x` is --draft then --body x.
const ghBoolShorts = "defwh"

// forgeFlag names the text flag a word sets (forgeTitle, forgeBody,
// forgeBodyFile), and the value attached to it, if any: `--body`, `--body=x`,
// `-b`, `-bx`, `-b=x`, and each of those behind boolean shorthands (`-db x`,
// `-dbx`). Any other shorthand takes the rest of the word as its own value.
func forgeFlag(w string) (name, val string, attached bool) {
	longs := map[string]string{"--title": forgeTitle, "--body": forgeBody, "--body-file": forgeBodyFile}
	if strings.HasPrefix(w, "--") {
		n, v, eq := strings.Cut(w, "=")
		if l, ok := longs[n]; ok {
			return l, v, eq
		}
		return "", "", false
	}
	if len(w) < 2 || w[0] != '-' {
		return "", "", false
	}
	shorts := map[byte]string{'t': forgeTitle, 'b': forgeBody, 'F': forgeBodyFile}
	for i := 1; i < len(w); i++ {
		if l, ok := shorts[w[i]]; ok {
			if i+1 == len(w) {
				return l, "", false
			}
			return l, strings.TrimPrefix(w[i+1:], "="), true
		}
		if !strings.ContainsRune(ghBoolShorts, rune(w[i])) {
			break
		}
	}
	return "", "", false
}

// forgeValues reads the text flags in the words from start on, up to `--`.
// opaque reports a body or body-file flag the line sets to a value it does not
// fix. opaqueTitle reports the same of the title gh posts, the last title flag
// (pflag keeps the last value of a repeated string flag); every title before
// it is marked shadowed.
func forgeValues(s segment, start int) (out []forgeValue, opaque, opaqueTitle bool) {
	lastTitle := -1 // the index in out of the posted title, when the line fixes it
	hide := func(name string) {
		if name == forgeTitle {
			opaqueTitle, lastTitle = true, -1
		} else {
			opaque = true
		}
	}
	add := func(v forgeValue) {
		if v.flag == forgeTitle {
			opaqueTitle, lastTitle = false, len(out)
		}
		out = append(out, v)
	}
	for j := start; j < len(s.tokens); j++ {
		w, fixed, ok := forgeWord(s, j)
		if !ok {
			// `--body="$BODY"` is one word the line does not fix; its flag is
			// still read from the word's head.
			if name, _, _ := forgeFlag(s.tokens[j]); name != "" {
				hide(name)
			}
			continue
		}
		if w == "--" {
			break
		}
		name, val, attached := forgeFlag(w)
		if name == "" {
			continue
		}
		if attached {
			add(forgeValue{flag: name, text: val, tok: -1, fixed: fixed})
			continue
		}
		if j+1 >= len(s.tokens) {
			break
		}
		j++
		v, vfixed, vok := forgeWord(s, j)
		if !vok {
			// A value the line does not fix (`--body "$BODY"`) is not seen.
			hide(name)
			continue
		}
		add(forgeValue{flag: name, text: v, tok: j, fixed: vfixed})
	}
	for i := range out {
		if out[i].flag == forgeTitle && i != lastTitle {
			out[i].shadowed = true
		}
	}
	return out, opaque, opaqueTitle
}

// forgeSeen gathers the texts of one posting command the guard read in full,
// for the check that judges a pull request's title and body together. opaque
// is set by any body or body file of it the guard did not read in full,
// opaqueTitle by such a title.
type forgeSeen struct {
	titles, bodies []string
	opaque         bool
	opaqueTitle    bool
}

// forgeHoldsPR reports whether command posts a pull request's own title and
// body, the text the disclosure and mention checks hold.
func forgeHoldsPR(command string) bool {
	switch command {
	case "gh pr create", "gh pr new", "gh pr edit":
		return true
	}
	return false
}

// forgeText is the check over one reading of a command line: every posting
// command's text values, judged when the repository opted in. recs holds the
// shell states each segment runs in, from which a body file's path resolves.
func (r Registry) forgeText(rc *readCtx, segs []segment, recs []scriptSeg) []payloadSignal {
	if r.forge == nil {
		return nil
	}
	var posts []forgePost
	complete := true
	for i, s := range segs {
		p, all := forgePostsOf(s, i)
		posts = append(posts, p...)
		complete = complete && all
	}
	if (len(posts) == 0 && complete) || !r.forge.on() {
		return nil
	}
	var out []payloadSignal
	add := func(sig payloadSignal) {
		if !containsSignal(out, sig) {
			out = append(out, sig)
		}
	}
	if !complete {
		add(payloadSignal{
			id: forgeUnreadEntryID, verdict: VerdictWarn, family: familyForge,
			reason: "This line's gh words can be read more ways than the guard follows, so it could not tell which gh " +
				"command runs and has not checked any text it hands the forge for a live agent-session URL or a tool " +
				"attribution footer.",
			successor: "Write the gh command out in full, with no word left to a substitution or a variable, so the guard " +
				"checks what is posted.",
		})
	}
	judged, readBytes := 0, 0
	for _, p := range posts {
		seen := &forgeSeen{opaque: p.opaque, opaqueTitle: p.opaqueTitle}
		for _, v := range p.values {
			if judged >= maxForgeTexts {
				add(payloadSignal{
					id: forgeUnreadEntryID, verdict: VerdictWarn, family: familyForge,
					reason: fmt.Sprintf("This line hands the forge more than the %d texts one check judges, so the guard stopped "+
						"and has not checked the rest for a live agent-session URL or a tool attribution footer.", maxForgeTexts),
					successor: "Post each pull request, issue or comment in a command of its own, so the guard checks what is posted.",
				})
				return out
			}
			judged++
			if v.flag == forgeBodyFile {
				r.forgeFile(rc, segs, recs, p, v, &readBytes, add, seen)
				continue
			}
			if v.shadowed {
				// A title gh will not post is still judged for a leak, but
				// what it hides or names is no part of the pull request.
				r.forgeJudge(p.command, v.flag, v.text, add, &forgeSeen{})
				continue
			}
			r.forgeJudge(p.command, v.flag, v.text, add, seen)
		}
		r.forgeMentions(p.command, seen, add)
	}
	return out
}

// forgeFile reads a --body-file the line names and judges it. `-` is standard
// input, which the guard does not read, and a path the line does not fix is
// not seen, as a body held in a variable is not; every other way the file goes
// unread warns.
//
// readBytes is the bytes this check has read for body files so far, on their
// own budget (maxForgeReadBytes), never the scripts'.
//
// Every way the file goes unjudged marks seen opaque.
func (r Registry) forgeFile(rc *readCtx, segs []segment, recs []scriptSeg, p forgePost, v forgeValue, readBytes *int, add func(payloadSignal), seen *forgeSeen) {
	if v.text == "-" || !v.fixed || strings.TrimSpace(v.text) == "" {
		seen.opaque = true
		return
	}
	s := segs[p.seg]
	if v.tok >= 0 && s.globAt(v.tok) {
		seen.opaque = true
		return
	}
	var paths []string
	// certain marks a path a reading other than one beside an unfixed folder
	// gives (shellState.lineFolder): only such a path is called missing.
	certain := map[string]bool{}
	unplaced := false
	var opened []*shellState
	for _, st := range recs[p.seg].states {
		opened = append(opened, commandStates(rc, s, st)...)
	}
	for _, st := range opened {
		var pth string
		var ok bool
		if v.tok >= 0 {
			pth, ok = st.resolveToken(rc, s, v.tok)
		} else {
			pth, ok = st.resolve(rc, v.text, false)
		}
		if !ok {
			unplaced = true
			continue
		}
		certain[pth] = certain[pth] || !st.lineFolder
		if !containsString(paths, pth) {
			paths = append(paths, pth)
		}
	}
	if unplaced {
		seen.opaque = true
		add(forgeUnreadSignal(p.command, "is relative to a directory this line leaves unknown"))
	}
	if len(paths) == 0 {
		seen.opaque = true
		return
	}
	var before []writeTarget
	for j := range segs {
		if j != p.seg && earlier(recs[j].order, recs[p.seg].order) {
			for _, st := range recs[j].states {
				before = append(before, writesAsRun(rc, segs[j], st)...)
			}
		}
	}
	for _, pth := range paths {
		if written, _ := writtenBefore(pth, before); written {
			seen.opaque = true
			add(forgeUnreadSignal(p.command, "is written earlier on this line, so the file the guard could read now is not the one gh will post"))
			continue
		}
		real, err := filepath.EvalSymlinks(pth)
		if err != nil {
			seen.opaque = true
			if errors.Is(err, os.ErrNotExist) && !certain[pth] {
				continue
			}
			if errors.Is(err, os.ErrNotExist) {
				add(forgeUnreadSignal(p.command, "does not exist"))
			} else {
				add(forgeUnreadSignal(p.command, "cannot be resolved"))
			}
			continue
		}
		if *readBytes >= maxForgeReadBytes {
			seen.opaque = true
			add(forgeUnreadSignal(p.command, fmt.Sprintf("is past the %d KiB of body files one check reads", maxForgeReadBytes>>10)))
			continue
		}
		fr := rc.files.read(real)
		*readBytes += len(fr.data)
		tally(len(fr.data))
		switch {
		case fr.err != nil:
			seen.opaque = true
			add(forgeUnreadSignal(p.command, "cannot be read as a regular file (a pipe, a directory, or a file this account may not read)"))
		case fr.tooBig:
			seen.opaque = true
			add(forgeUnreadSignal(p.command, fmt.Sprintf("is over the %d KiB the guard reads", maxScriptBytes>>10)))
		default:
			r.forgeJudge(p.command, forgeBodyFile, string(fr.data), add, seen)
		}
	}
}

// forgeJudge runs the outbound check over one text, and over a pull request's
// body the disclosure check, and gathers it into seen. The text is never
// carried into the verdict: only the kind and the line of what was found.
//
// A text holding output the line does not fix (an unquoted document's
// variable) is judged for the outbound policy on the part it does fix, and
// marks seen opaque: the part it does not fix may hold the very line the
// disclosure and mention checks look for.
func (r Registry) forgeJudge(command, what, text string, add func(payloadSignal), seen *forgeSeen) {
	whole := !strings.Contains(text, unknownText) && !strings.ContainsRune(text, varMark)
	text = strings.NewReplacer(unknownText, "", string(varMark), "").Replace(text)
	switch {
	case !whole && what == forgeTitle:
		seen.opaqueTitle = true
	case !whole:
		seen.opaque = true
	case what == forgeTitle:
		seen.titles = append(seen.titles, text)
	default:
		seen.bodies = append(seen.bodies, text)
	}
	if strings.TrimSpace(text) != "" {
		findings, err := scanner.CheckOutbound(r.forge.root, text, "the "+what+" of "+command)
		if len(findings) > 0 {
			// One refusal per text: the leak is the one that cannot be taken back.
			add(forgeLeakSignal(command, what, findings))
			return
		}
		if err != nil {
			add(forgeConfigSignal(command, what))
		}
	}
	if whole && what != forgeTitle && forgeHoldsPR(command) {
		if fault := assistedby.JudgeBody(text); fault != assistedby.BodyClean {
			add(forgeDisclosureSignal(command, what, fault))
		}
		if lines := issuemention.CommentLines(text); len(lines) > 0 {
			add(forgeCommentSignal(command, what, lines[0]))
		}
	}
}

// forgeCommentSignal is the warn for a pull request's body holding an HTML
// comment, naming the line of the first, never its text.
func forgeCommentSignal(command, what string, line int) payloadSignal {
	return payloadSignal{
		id: forgeCommentEntryID, verdict: VerdictWarn, family: familyForge,
		reason: fmt.Sprintf("The %s this `%s` hands the forge holds an HTML comment (line %d): the rendered pull request hides it, "+
			"and every gate reads it whole, so an issue id or a note in it is judged as if it were shown.", what, command, line),
		successor: "Move what the comment says into the visible body, or drop it, before posting.",
	}
}

// forgeMentions is the mention check over one posting command, run once its
// texts are read: the ids the title and each body name, against the
// declarations the two carry. It judges only a body the guard read in full,
// with every title the line gives, and nothing when a body was opaque, since
// the part not read may be the declaration.
//
// A title the line does not fix leaves the body judged, as a warn rather than
// a block (iss-2612152303037818): a title is one line and the gate wants a
// declaration on a line of its own, so the hidden title is unlikely to be the
// declaration, but it is not known not to be.
func (r Registry) forgeMentions(command string, seen *forgeSeen, add func(payloadSignal)) {
	if !forgeHoldsPR(command) || seen.opaque || len(seen.bodies) == 0 || !r.forge.mentionsOn() {
		return
	}
	titles := seen.titles
	if len(titles) == 0 {
		titles = []string{""}
	}
	var ids []string
	for _, t := range titles {
		for _, b := range seen.bodies {
			for _, id := range issuemention.Undeclared(t, b) {
				if !containsString(ids, id) {
					ids = append(ids, id)
				}
			}
		}
	}
	switch {
	case len(ids) == 0:
	case seen.opaqueTitle:
		add(forgeMentionWarnSignal(command, ids))
	default:
		add(forgeMentionSignal(command, ids))
	}
}

// forgeConfigSignal is the warn for a text the guard could not judge because
// the scanner's configuration does not load.
func forgeConfigSignal(command, what string) payloadSignal {
	return payloadSignal{
		id: forgeUnreadEntryID, verdict: VerdictWarn, family: familyForge,
		reason: "The guard could not judge the " + what + " this `" + command + "` hands the forge: the repository's scanner " +
			"configuration (.abcd/config/pii.json) does not load, and judging with fewer detectors than it declares would " +
			"be a clearance nobody earned.",
		successor: "Repair .abcd/config/pii.json, or remove any session URL and tool attribution footer from the text yourself " +
			"before posting.",
	}
}

// forgeDisclosureSignal is the block for a pull request's body the
// attribution gate's body arm would refuse. It names the fault, never the text.
func forgeDisclosureSignal(command, what string, fault assistedby.BodyFault) payloadSignal {
	fix := "Add a line of its own, outside any fenced block, in one of the three accepted forms: " +
		"Assisted-by: <Vendor>:<model-version> where a model assisted (Assisted-by: Claude:claude-opus-5-5), " +
		"Assisted-by: None where none did, or the Assisted-by: abcd:<version> label abcd itself writes; then run the same command again."
	switch fault {
	case assistedby.BodyCoAuthor:
		fix = "Remove the Co-authored-by line and disclose assistance with Assisted-by: <Vendor>:<model-version> on a line of its own instead, " +
			"then run the same command again."
	case assistedby.BodyGeneratedFooter:
		fix = "Replace the footer with Assisted-by: <Vendor>:<model-version> on a line of its own, then run the same command again."
	case assistedby.BodyMalformedLabel:
		fix = "Write the abcd label exactly as abcd writes it (Assisted-by: abcd:dev or Assisted-by: abcd:v1.2.3), or replace it with " +
			"Assisted-by: <Vendor>:<model-version> where a model wrote the text, then run the same command again."
	}
	return payloadSignal{
		id: forgeDisclosureEntryID, verdict: VerdictBlock, family: familyForge,
		reason: "The " + what + " this `" + command + "` hands the forge carries " + fault.String() + ". This repository checks " +
			"the text it posts (outbound.forge in .abcd/config.json), and a pull request's body discloses assistance as its " +
			"commits do, judged as abcd's attribution gate judges a pull request's body.",
		successor: fix,
	}
}

// forgeMentionSignal is the block for a pull request whose title and body
// name issue ids without declaring them. The ids are record ids, not secrets,
// so the refusal names them.
func forgeMentionSignal(command string, ids []string) payloadSignal {
	return payloadSignal{
		id: forgeMentionEntryID, verdict: VerdictBlock, family: familyForge,
		reason: "The title and body this `" + command + "` hands the forge name " + strings.Join(ids, ", ") + " without declaring " +
			"their relation to it. This repository holds a pull request to the rule its commits follow (RS004; " +
			"outbound.declare_mentions in .abcd/config.json), and the hosted check refuses it after the push.",
		successor: "Add a line of its own to the body for each: Resolves: " + ids[0] + " if this change fixes it, or Refs: " + ids[0] +
			" if it is touched but not fixed. One line may list several issue ids, comma-separated, and issue ids only: " +
			"an intent or ADR id on the same line makes it no declaration. Then run the same command again.",
	}
}

// forgeMentionWarnSignal is the warn for a pull request whose body, read in
// full, names issue ids it does not declare beside a title the line does not
// fix: the hidden title could carry the declaration, so the command runs, but
// the hosted check refuses it after the push if it does not.
func forgeMentionWarnSignal(command string, ids []string) payloadSignal {
	return payloadSignal{
		id: forgeMentionEntryID, verdict: VerdictWarn, family: familyForge,
		reason: "The body this `" + command + "` hands the forge names " + strings.Join(ids, ", ") + " without declaring " +
			"their relation to it, and the title is not fixed on the line, so the guard cannot see whether it declares them. " +
			"This repository holds a pull request to the rule its commits follow (RS004; outbound.declare_mentions in " +
			".abcd/config.json), and the hosted check refuses it after the push unless the title is the declaration.",
		successor: "Add a line of its own to the body for each, with nothing after the id: Refs: " + ids[0] +
			" if it is touched but not fixed, or Resolves: " + ids[0] + " if this change fixes it. One line may list " +
			"several issue ids, comma-separated, and issue ids only.",
	}
}

// forgeKindDesc names a finding kind in plain words.
func forgeKindDesc(kind string) string {
	switch kind {
	case "harness:session_url":
		return "a live agent-session URL"
	case "harness:attribution_footer":
		return "a tool attribution footer"
	}
	return "an outbound-policy finding"
}

// forgeLeakSignal is the block. It names what was found and where, never the
// matched text: a refusal is shown to the person and handed to the agent, and
// reprinting the session URL would publish it into another log.
func forgeLeakSignal(command, what string, findings []scanner.Finding) payloadSignal {
	f := findings[0]
	found := fmt.Sprintf("%s on line %d", forgeKindDesc(f.Kind), f.Line)
	if n := len(findings); n > 1 {
		found = fmt.Sprintf("%d outbound-policy findings, the first %s", n, found)
	}
	return payloadSignal{
		id: forgeTextEntryID, verdict: VerdictBlock, family: familyForge,
		reason: "The " + what + " this `" + command + "` hands the forge carries " + found + ". This repository checks the " +
			"text it posts (outbound.forge in .abcd/config.json), and a forge keeps the pre-edit revision of whatever is " +
			"posted, so it cannot be taken back once sent.",
		successor: "Remove the session URL, and replace a tool attribution footer with the repository's own disclosure " +
			"trailer (Assisted-by: <Vendor>:<model-version>), then run the same command again.",
	}
}

// forgeUnreadSignal is the warn for a body file the guard did not read; why
// completes "The body file this `<command>` names …".
func forgeUnreadSignal(command, why string) payloadSignal {
	return payloadSignal{
		id: forgeUnreadEntryID, verdict: VerdictWarn, family: familyForge,
		reason: "The body file this `" + command + "` names " + why + ", so the guard has not checked it for a live " +
			"agent-session URL or a tool attribution footer.",
		successor: "Write the body file in a command of its own first and name it by a path the line fixes, or pass the " +
			"text with --body, so the guard checks what is posted.",
	}
}
