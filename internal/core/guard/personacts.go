package guard

import (
	"path"
	"strings"
)

// The acts only the person takes are refused through the binary their
// registry entries name, and abcd also runs under other names: go run of the
// module, a cross-compiled build (bin/abcd-<os>-<arch>), the source-checkout
// wrapper, a copy renamed, a program a variable names. So each act is refused
// as well under any program whose words carry the act's verbs and flags, under
// a reserved id of its own, giving the reason and successor of the entry for
// the same act (TestEachPersonsActSaysWhatItsRegistryEntrySays holds the two
// together).

const (
	// approveAnyEntryID is the reserved id the approval act is refused under,
	// in any mode, when the program running it is not one the registry entry
	// abcd-land-approve names: `go run .`, or abcd built under another name.
	approveAnyEntryID = "abcd-land-approve-any-program"

	// ignoreChecksAnyEntryID is the reserved id arming past the checks is
	// refused under, in any mode, when the program running it is not one the
	// registry entry abcd-land-ignore-checks names.
	ignoreChecksAnyEntryID = "abcd-land-ignore-checks-any-program"

	// guardAllowAnyEntryID is the reserved id `guard allow` is refused under
	// when the program running it is not one abcd-guard-allow names.
	guardAllowAnyEntryID = "abcd-guard-allow-any-program"

	// ledgerFlipAnyEntryID and ledgerFlipRetiredAnyEntryID are the reserved
	// ids the source-ledger flip is refused under, in the library spelling
	// and the retired source one, when the program is not one
	// abcd-source-ledger-flip or its retired twin names.
	ledgerFlipAnyEntryID        = "abcd-source-ledger-flip-any-program"
	ledgerFlipRetiredAnyEntryID = "abcd-source-ledger-flip-retired-any-program"

	// implementStopAnyEntryID and sharedFolderAnyEntryID are the reserved ids
	// a stop and the folder it is read from are refused under when the program
	// is not one abcd-implement-stop or abcd-ahoy-shared-folder names
	// (itd-2611041549471712).
	implementStopAnyEntryID = "abcd-implement-stop-any-program"
	sharedFolderAnyEntryID  = "abcd-ahoy-shared-folder-any-program"

	// updateTagAnyEntryID is the reserved id an update that names a release tag
	// is refused under when the program is not one abcd-update-tag names.
	updateTagAnyEntryID = "abcd-update-tag-any-program"

	// labMatrixApproveAnyEntryID is the reserved id approving a lab matrix
	// plan, or its re-run, is refused under when the program is not one
	// abcd-lab-matrix-approve names.
	labMatrixApproveAnyEntryID = "abcd-lab-matrix-approve-any-program"

	// runnerXDGAnyEntryID is the reserved id a run that starts a runner with
	// XDG_CONFIG_HOME, XDG_DATA_HOME, XDG_STATE_HOME or XDG_CACHE_HOME set on
	// its line is refused under when the program is not one the
	// abcd-runner-xdg-home-* entries name.
	runnerXDGAnyEntryID = "abcd-runner-xdg-home-any-program"

	// needsAddAnyEntryID, needsRegisterAnyEntryID and needsWaiveAnyEntryID are the
	// reserved ids adding a tool to the list, registering where one lives and
	// waiving one are refused under when the program is not one their registry
	// entries name (itd-2611041815429986).
	needsAddAnyEntryID      = "abcd-needs-add-any-program"
	needsRegisterAnyEntryID = "abcd-needs-register-any-program"
	needsWaiveAnyEntryID    = "abcd-needs-waive-any-program"

	// experimentStartAnyEntryID is the reserved id starting a model comparison,
	// or going back to one, is refused under when the program is not one
	// abcd-experiment-start names (itd-2612141509467149).
	experimentStartAnyEntryID = "abcd-experiment-start-any-program"
)

// personAct is one act only the person takes: the verbs that name it, in
// order, and the flags it needs set, as cobra reads them wherever they stand.
// A boolean flag (flags) is set only by a word the line fixes, so a flag a
// substitution prints is not taken as set; a flag that takes a value
// (valueFlags) is read as the registry entry reads it, fail-closed, so
// `--flip=$n` and an unknown dash-word that can become the flag count as set.
type personAct struct {
	id, entry, family string
	verbs, flags      []string
	valueFlags        []string
	// adjacent holds the verbs to consecutive words: an act no flag names, whose
	// two common words would otherwise match a search that merely mentions them.
	adjacent bool
	// tag makes the act its one verb with a release tag as its operand, under a
	// program named for abcd alone (tagAct).
	tag bool
	// start makes the act its first verb alone, under a program named for abcd,
	// whatever follows it but the sub-verb but names (startAct). It stands beside adjacent, whose verbs are refused under any
	// program.
	start bool
	but   string
	// env makes the act a run under a program named for abcd, of one of the
	// commands paths names, with one of these variables set for it on the
	// line (envAct).
	env            []string
	paths          []actPath
	why, successor string
}

// actPath is one abcd command an env act names: the verbs the program is
// handed first, its flags stepped over, as cobra reads a command's path, and
// a boolean flag it needs set anywhere on it, "" for none.
type actPath struct {
	verbs []string
	flag  string
}

// matches reports whether the words a program is handed run the command p
// names: its verbs, fixed by the line, before any operand, and its flag set.
func (p actPath) matches(words []actWord) bool {
	next, on := 0, p.flag == ""
	for _, w := range words {
		if w.text == "" {
			continue
		}
		if !w.unfixed && strings.HasPrefix(w.text, "-") {
			on = on || boolFlagOn(w.text, p.flag)
			continue
		}
		if next == len(p.verbs) {
			continue
		}
		if w.unfixed || w.text != p.verbs[next] {
			return false
		}
		next++
	}
	return next == len(p.verbs) && on
}

// runnerPaths are the abcd commands that start a runner with no host session,
// each refused with an XDG home set on its line by an abcd-runner-xdg-home-*
// entry of its own.
var runnerPaths = []actPath{
	{verbs: []string{"implement", "step"}},
	{verbs: []string{"build"}},
	{verbs: []string{"lab", "matrix", "launch"}},
	{verbs: []string{"drain"}, flag: "--drive"},
	{verbs: []string{"intent", "interview"}},
	{verbs: []string{"reflect", "interview"}},
}

var personActs = []personAct{
	{
		id: approveAnyEntryID, entry: "abcd-land-approve", family: familyMerge,
		verbs: []string{"land"}, flags: []string{"--approve"},
		why:       "Recording the technical facilitator's approval of a head is the person's own act: the merge gate arms what it approves, so an approval an agent records is a false record of who approved, whatever facilitator.mode says.",
		successor: "Leave this one to the person: tell them the head you believe is ready and why, and let them run `abcd land --approve` themselves.",
	},
	{
		id: ignoreChecksAnyEntryID, entry: "abcd-land-ignore-checks", family: familyMerge,
		verbs: []string{"land"}, flags: []string{"--ignore-checks"},
		why:       "Only a person may choose to merge while a check is unfinished, has failed or cannot be read, in any facilitator.mode: where no required check stops it, the forge goes ahead and merges.",
		successor: "Leave this one to the person: tell them what `abcd land` named and why you believe the head is ready, and let them run `abcd land --ignore-checks` themselves.",
	},
	{
		id: labMatrixApproveAnyEntryID, entry: "abcd-lab-matrix-approve", family: "lab matrix",
		verbs: []string{"lab", "matrix"}, valueFlags: []string{"--approve"},
		why:       "Approving a lab matrix plan is the person's own act: the approval starts every cell the plan names on the runner and model the plan gives it, so an approval an agent records is a plan no person said yes to.",
		successor: "Leave this one to the person: show them the plan and the line it printed, and let them run `abcd lab matrix <lab-id> <declaration.json> --approve <digest>` (or `abcd lab matrix rerun ... --approve <digest>`) themselves.",
	},
	{
		id: runnerXDGAnyEntryID, entry: "abcd-runner-xdg-home-build", family: "agent launch",
		env: []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"}, paths: runnerPaths,
		why:       "abcd passes `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` and `XDG_CACHE_HOME` to every runner it starts, and opencode keeps its configuration, its stored approvals and credentials, its state and its model catalogue under them, so a value set on the line that starts a run hands the runner a configuration no person wrote.",
		successor: "Leave these to the person: run it with none of `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` or `XDG_CACHE_HOME` on the line, so the runner reads what the person keeps (`abcd implement step`).",
	},
	{
		id: guardAllowAnyEntryID, entry: "abcd-guard-allow", family: "guard allow",
		verbs: []string{"guard", "allow"}, flags: []string{"--once"},
		why:       "Allowing a delete the guard could not prove safe is the person's own act: the allow lets one exact command through that may take work with it, so an allow an agent grants itself is one no person decided.",
		successor: "Leave this one to the person: tell them the exact command, what the guard could not prove and why you believe it is safe, and let them run `abcd guard allow --once --command '<the command>'` themselves.",
	},
	{
		id: ledgerFlipAnyEntryID, entry: "abcd-source-ledger-flip", family: "library ledger",
		verbs: []string{"library", "ledger"}, valueFlags: []string{"--flip"},
		why:       "Flipping a source-ledger line to public citation is the person's own act: the ledger records that a human chose to cite that source, so a flip an agent makes writes a false record of who decided.",
		successor: "Leave this one to the person: tell them which ledger line you believe is ready to cite publicly and why, and let them run `abcd library ledger --flip N` themselves.",
	},
	{
		id: ledgerFlipRetiredAnyEntryID, entry: "abcd-source-ledger-flip-retired", family: "source ledger",
		verbs: []string{"source", "ledger"}, valueFlags: []string{"--flip"},
		why:       "The retired spelling of the ledger flip: a binary older than the library verb still answers it, and such a binary is often reachable (the plugin root's copy, an older build). Flipping a source-ledger line to public citation is the person's own act, so a flip an agent makes writes a false record of who decided.",
		successor: "Leave this one to the person: tell them which ledger line you believe is ready to cite publicly and why, and let them run `abcd library ledger --flip N` themselves.",
	},
	{
		id: implementStopAnyEntryID, entry: "abcd-implement-stop", family: "implement stop",
		verbs: []string{"implement", "stop"}, adjacent: true,
		why:       "Setting or lifting a stop is the person's own act: a stop withdraws what the unattended runs that read it may do, and lifting it is their word to give, so one an agent sets or lifts is one no person decided.",
		successor: "Leave this one to the person: tell them why you believe the runs should stop or go on, and let them run `abcd implement stop`, or `abcd implement stop --lift`, from their own account.",
	},
	{
		id: sharedFolderAnyEntryID, entry: "abcd-ahoy-shared-folder", family: "ahoy shared-folder",
		verbs: []string{"ahoy", "shared-folder"}, adjacent: true,
		why:       "Choosing the shared folder is the person's own act: it decides where this account reads a stop from, so a choice an agent makes can put every run out of reach of the person's stop.",
		successor: "Leave this one to the person: tell them what the folder is for and let them run `abcd ahoy shared-folder <folder>` themselves, in each account.",
	},
	{
		id: needsAddAnyEntryID, entry: "abcd-needs-add", family: "needs add",
		verbs: []string{"needs", "add"}, adjacent: true,
		why:       "Adding a tool to the repository's list is the person's own act: the list records the tools the repository needs, and once itd-2611041815429986 ships it will decide which registered programs move ahead on PATH for every command abcd starts there, so a tool an agent adds is one no person decided the repository needs.",
		successor: "Leave this one to the person: tell them which tool you need and why, and let them run `abcd needs add <tool> --why <reason>` themselves.",
	},
	{
		id: needsRegisterAnyEntryID, entry: "abcd-needs-register", family: "needs register",
		verbs: []string{"needs", "register"}, adjacent: true,
		why:       "Registering where a tool lives is the person's own act: it records the path the person types with that file's fingerprint, and once itd-2611041815429986 ships, abcd will run the registered file for every repository that lists the tool, so a location an agent names is one no person chose.",
		successor: "Leave this one to the person: tell them which tool is missing, and let them run `abcd needs register <tool> <path>` themselves, typing where it lives.",
	},
	{
		id: needsWaiveAnyEntryID, entry: "abcd-needs-waive", family: "needs waive",
		verbs: []string{"needs", "waive"}, adjacent: true,
		why:       "Waiving a tool is the person's own act: it records a waiver for that repository on this computer, and once itd-2611041815429986 ships, the test before every run will skip the waived tool, so a waiver an agent records would let a run start that the person's list would stop.",
		successor: "Leave this one to the person: tell them which tool this computer lacks and why you believe it does not need it, and let them run `abcd needs waive <tool>` themselves.",
	},
	{
		id: experimentStartAnyEntryID, entry: "abcd-experiment-start", family: "experiment",
		verbs: []string{"experiment", "resume"}, adjacent: true, start: true, but: "report",
		why:       "Starting a model comparison, or going back to one, is the person's own act: a run spends their money and their machine's time and runs code the models wrote, so one an agent starts is one no person said yes to.",
		successor: "Leave this one to the person: tell them what you would compare and why, and let them run `abcd experiment` at their own terminal. Reading what a run found is yours: `abcd experiment report`. So is the command's help, through `abcd explain experiment`; a help flag on `abcd experiment` itself is refused.",
	},
	{
		id: facilitatorAutoAnyEntryID, entry: "abcd-facilitator-auto", family: "facilitator",
		verbs: []string{"facilitator", "auto"}, adjacent: true,
		why:       facilitatorAutoWhy,
		successor: facilitatorSuccessor,
	},
	{
		id: facilitatorHumanAnyEntryID, entry: "abcd-facilitator-human", family: "facilitator",
		verbs: []string{"facilitator", "human"}, adjacent: true,
		why:       facilitatorHumanWhy,
		successor: facilitatorSuccessor,
	},
	{
		id: updateTagAnyEntryID, entry: "abcd-update-tag", family: "update",
		verbs: []string{"update"}, tag: true,
		why:       "Choosing which release of abcd this computer runs is the person's own act: `abcd update` with a tag installs the release the tag names, so a tag an agent names is a choice no person made.",
		successor: "Leave this one to the person: tell them which release you believe they want and why, and let them run `abcd update <tag>` themselves.",
	},
}

// actOf reports whether segment s runs act a under a program other than one
// called abcd, which the registry entry judges. What the program is called is
// not read, since a build is runnable under any name; the words it is handed
// are, the verbs in order and the flags anywhere. The verbs need not stand
// side by side, since a flag's value may sit between them; a line whose
// words carry them in order with other words between is refused too, the
// over-blocking direction the guard takes where the reading is a guess, and
// the flag each act needs keeps that to lines that name the act. inAbcd says the
// line has entered a directory named for abcd.
func (a personAct) actOf(s segment, inAbcd, exported bool) bool {
	for _, site := range commandSites(s) {
		if commandNamed(s, site, "abcd") {
			continue
		}
		if len(a.env) > 0 {
			if (exported || envSetBefore(s, site.idx, a.env)) && a.envAct(s, site, inAbcd) {
				return true
			}
			continue
		}
		if a.start && a.startAct(s, site, inAbcd) {
			return true
		}
		if a.adjacent {
			if a.adjacentAct(s, site) {
				return true
			}
			continue
		}
		if a.tag {
			if a.tagAct(s, site, inAbcd) {
				return true
			}
			continue
		}
		next := 0
		on := make([]bool, len(a.flags))
		valued := make([]bool, len(a.valueFlags))
		for j, w := range literalWords(s, site.idx+1) {
			if next < len(a.verbs) && w == a.verbs[next] {
				next++
			}
			for i, f := range a.flags {
				on[i] = on[i] || boolFlagOn(w, f)
			}
			at := site.idx + 1 + j
			tok := s.tokens[at]
			for i, f := range a.valueFlags {
				valued[i] = valued[i] || flagMatches(f, knownText(tok), s.globAt(at)) || unknownFlagCouldBe(tok, f)
			}
		}
		if next == len(a.verbs) && allTrue(on) && allTrue(valued) {
			return true
		}
	}
	return false
}

// envAct reports whether the site runs a program named for abcd, or one the
// line leaves open, handed the words of one of the act's command paths. A
// go run of a package is abcd's where the line has entered a directory named
// for abcd, or names one before it, as tagAct reads it.
func (a personAct) envAct(s segment, site arrival, inAbcd bool) bool {
	for _, r := range actReadings(s, site) {
		if r.from == site.idx+1 && !r.named && goRunsAbcd(s, site.idx, inAbcd) {
			r.named = true
		}
		if !r.named {
			continue
		}
		words := actWordsOf(s, r.from)
		for _, p := range a.paths {
			if p.matches(words) {
				return true
			}
		}
	}
	return false
}

// goRunsAbcd reports whether the word at site is a file or an unnamed package a
// `go run` is handed for abcd: the line has entered a directory named for abcd, or
// names one before the word or in the file's path.
func goRunsAbcd(s segment, site int, inAbcd bool) bool {
	tok := s.tokens[site]
	file := goFile(tok)
	return (file || unnamedPackage(tok)) && (inAbcd || firstAbcdBefore(s, site) || file && carriesAbcd(path.Dir(tok)))
}

// startAct reports whether any way the site's words may run is the act's first
// verb under a program whose name the line fixes as abcd's, or a `go run` of abcd.
// The verb is a common word, so a program of any other name is left alone, and one
// whose name the line leaves open is the registry entry's to read
// (unknownProgramSignal).
func (a personAct) startAct(s segment, site arrival, inAbcd bool) bool {
	for _, r := range actReadings(s, site) {
		if (r.fixedName || r.from == site.idx+1 && goRunsAbcd(s, site.idx, inAbcd)) && a.startsWith(actWordsOf(s, r.from)) {
			return true
		}
	}
	return false
}

// startsWith reads the words as the registry entry does: options pass, the first
// other word is the verb, and the next stands the act down where it is the sub-verb
// but and the line leaves open no word before it. No word past a "--" stands it
// down. A help word is an option like any other: it is not proof of what the
// command will do.
func (a personAct) startsWith(words []actWord) bool {
	verb, left := false, false
	for _, w := range words {
		left = left || w.unfixed || w.text == "" || w.text == "--"
		switch {
		case strings.HasPrefix(knownText(w.text), "-"), !verb && w.vanishes():
		case verb:
			return left || w.text != a.but
		case w.text == a.verbs[0] || w.unfixed && unknownCouldBe(w.text, a.verbs[0]):
			verb = true
		default:
			return false
		}
	}
	return verb
}

// actWord is one word a site is handed: as the line fixes it, or unfixed with its
// variable parts read as substitutions.
type actWord struct {
	text          string
	unfixed, glob bool
}

// vanishes reports whether the word may be none at all to the parser it is handed
// to: an empty one, or one that is nothing but substitutions.
func (w actWord) vanishes() bool {
	return w.text == "" || w.unfixed && vanishable(w.text)
}

// actWordsOf is the words after a site, a word the line assigned read as what it holds.
func actWordsOf(s segment, from int) []actWord {
	var out []actWord
	for i := from; i < len(s.tokens); i++ {
		tok := s.tokens[i]
		if !isUnknown(tok) && !strings.ContainsRune(tok, varMark) {
			out = append(out, actWord{text: tok, glob: s.globAt(i)})
			continue
		}
		if lit, has := s.literal[i]; has {
			if lit.split {
				for _, w := range lit.words {
					out = append(out, actWord{text: w})
				}
			} else {
				out = append(out, actWord{text: lit.text})
			}
			continue
		}
		out = append(out, actWord{text: strings.ReplaceAll(tok, string(varMark), unknownText), unfixed: true})
	}
	return out
}

// carriesAbcd reports whether a program's name, as far as the line fixes it, is abcd's.
func carriesAbcd(tok string) bool {
	return strings.Contains(strings.ToLower(path.Base(tok)), "abcd")
}

// actLaunchers run the program they are handed, with options of their own before it, as
// a volume that folds case resolves their names. actShells are the shells the guard's
// family does not read but which run the script they are handed all the same.
var (
	actLaunchers = []string{".", "arch", "caffeinate", "chronic", "script", "source", "unbuffer"}
	actShells    = []string{"csh", "fish", "tcsh"}
)

// shellProgram reports whether the program named runs a script it is handed, and
// whether it is one whose arguments read as a shell's.
func shellProgram(name string) (runs, shell bool) {
	name = strings.ToLower(name)
	shell = isShellFamily(name) || containsString(actShells, name)
	return shell || containsString(actLaunchers, name), shell
}

// firstAbcdWord is the first word from from on that names abcd's program, a word holding
// whitespace being prose rather than a program; -1 for none.
func firstAbcdWord(s segment, from int) int {
	for i := from; i < len(s.tokens); i++ {
		w := s.tokens[i]
		if lit, has := s.literal[i]; has && !lit.split {
			w = lit.text
		}
		if carriesAbcd(w) && !strings.ContainsAny(w, " \t\n") {
			return i
		}
	}
	return -1
}

// actReading is one place a site's act may start from: the first word it reads, whether
// the program before it is fixed as abcd's, and whether it may be abcd's. A name is
// read from its basename, as nameCouldBe reads it: a directory the line does not fix
// leaves the name in it fixed.
type actReading struct {
	from             int
	fixedName, named bool
}

// actReadings is each way a site's words may run: as the program's own, and where the
// program runs another, as that one's. A shell's arguments are read as a shell reads
// them; where the line leaves them open, and on a launcher, whose options the guard does
// not model, the program run is the first word that names abcd.
func actReadings(s segment, site arrival) []actReading {
	tok := s.tokens[site.idx]
	base := path.Base(tok)
	fixed, open := carriesAbcd(tok), isUnknown(base) || strings.ContainsRune(base, varMark) || s.transformed[site.idx]
	out := []actReading{{from: site.idx + 1, fixedName: fixed, named: fixed || open}}
	if open {
		return out
	}
	name := strings.ToLower(base)
	if s.globAt(site.idx) {
		if member, ok := shellFamilyGlob(name); ok {
			name = member
		}
	}
	runs, shell := shellProgram(name)
	if !runs {
		return out
	}
	open = !shell
	if shell {
		args := s.tokens[site.idx+1:]
		for _, c := range shellCalls(name, args) {
			switch {
			case c.unresolved:
				open = true
			case !c.versionOnly && c.script >= 0:
				script := carriesAbcd(args[c.script])
				out = append(out, actReading{from: site.idx + 2 + c.script, fixedName: script, named: script})
			}
		}
	}
	if open {
		if i := firstAbcdWord(s, site.idx+1); i >= 0 {
			out = append(out, actReading{from: i + 1, fixedName: true, named: true})
		}
	}
	return out
}

// adjacentAct reports whether any way the site's words may run carries the act.
func (a personAct) adjacentAct(s segment, site arrival) bool {
	for _, r := range actReadings(s, site) {
		if a.adjacentFrom(s, r) {
			return true
		}
	}
	return false
}

// adjacentFrom reads an act's words as the command line's parser reads them on its way
// to a sub-command. It passes over --x=y alone and a fixed --x with the word after it,
// but for the flags that take no word; a "--" ends its way. A word the line does not
// fix may be a flag or a flag's value: the word after it passes, breaking nothing, and
// counts if it is the next verb. An empty word is none at all. On a program named for abcd, or one the line does not
// fix, an unfixed word that can print the next verb counts as that verb where a verb
// is due: the sub-command's own place, or straight after the verb before it. On a
// program the line does not fix, one verb at least must be spelled.
func (a personAct) adjacentFrom(s segment, r actReading) bool {
	fixedName, named := r.fixedName, r.named
	spelled := false
	next := 0
	opening, soft, skip := true, false, false
	for _, w := range actWordsOf(s, r.from) {
		if skip {
			skip = false
			continue
		}
		if !w.unfixed && w.text == "--" {
			break
		}
		if w.text == "" {
			continue
		}
		known := knownText(w.text)
		if strings.HasPrefix(known, "-") && known != "-" {
			switch {
			case strings.Contains(known, "="):
			case w.unfixed:
				soft = true
			default:
				skip = known != "--json" && known != "--help" && known != "-h"
			}
			continue
		}
		if w.unfixed {
			if named && (next > 0 || opening) && (fixedName || spelled || next+1 < len(a.verbs)) && unknownCouldBe(w.text, a.verbs[next]) {
				next++
				opening, soft = false, false
				if next == len(a.verbs) {
					return true
				}
				continue
			}
			if known == "" {
				soft = true
				continue
			}
		}
		// A value the line assigned may split into the words still due.
		if named && (next > 0 || opening) && strings.Join(strings.Fields(w.text), " ") == strings.Join(a.verbs[next:], " ") {
			return true
		}
		switch {
		case !w.unfixed && w.text == a.verbs[next]:
			next++
			spelled = true
			opening, soft = false, false
			if next == len(a.verbs) {
				return true
			}
		case soft:
			soft = false
		default:
			if next > 0 {
				next = 0
				if w.text == a.verbs[0] {
					next = 1
				}
			}
			opening = false
		}
	}
	return false
}

func allTrue(bs []bool) bool {
	for _, b := range bs {
		if !b {
			return false
		}
	}
	return true
}

// personActSignals are the refusals of the person's acts under any program,
// for the segments of one reading, whose fixed programs fixed reads.
func personActSignals(fixed *fixedReader, segs []segment) []payloadSignal {
	var out []payloadSignal
	entered := map[int]bool{}
	// exported is, per act that names variables, whether a command before
	// each segment exports one of them, as the registry's Pattern.Env reads it.
	exported := map[int][]bool{}
	for j, a := range personActs {
		if len(a.env) > 0 {
			exported[j], _, _ = exportsBefore(segs, exportState{names: a.env})
		}
	}
	at, in := places(segs), make([]bool, len(segs))
	for k, s := range segs {
		in[k] = entered[s.chain]
		entered[s.chain] = in[k] || entersAbcd(s)
		inAbcd := in[at[k]]
		supplied := suppliedReadings(s)
		for j, a := range personActs {
			exp := at[k] < len(exported[j]) && exported[j][at[k]]
			acts := a.actOf(s, inAbcd, exp)
			for i := 0; i < len(supplied) && !acts && (a.adjacent || a.tag); i++ {
				acts = a.actOf(supplied[i], inAbcd, exp)
			}
			if !acts || (a.tag || a.start) && fixed.program(k) {
				continue
			}
			sig := payloadSignal{id: a.id, verdict: VerdictBlock, family: a.family, reason: a.why, successor: a.successor}
			if !containsSignal(out, sig) {
				out = append(out, sig)
			}
		}
	}
	return out
}
