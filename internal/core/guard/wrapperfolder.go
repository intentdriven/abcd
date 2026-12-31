package guard

import (
	"path"
	"slices"
	"sort"
	"strings"
)

// The folders wrappers name (env, sudo, unshare) are read once for a command:
// each wrapper's own options, up to where its own words end, give at most its
// own folder, and one pass over the command's words settles which folders
// stand before each word.

// maxWrapperFolders bounds the folders composed for one word. A command given
// more is judged as in a folder the line does not fix.
const maxWrapperFolders = 16

// wrapperFolder is what one env, sudo or unshare says of the folder it runs
// its command in.
type wrapperFolder struct {
	// wrapper is the wrapper's word, and opt the first word of its options
	// that names a folder, or that could.
	wrapper, opt int
	// val is the word of its own holding the folder, -1 where the option glues
	// it on, takes none, or no folder option is read.
	val int
	// change is the last folder option read, where spelled.
	change  wrapperChdir
	spelled bool
	// unsure says the folder is not fixed by these options: an option no table
	// names, a word the line does not spell out, or a second folder.
	unsure bool
	// named says the options hold a folder option, or, for env, a word the line
	// does not spell out that stands where an option may.
	named bool
	env   bool
}

// found reports whether the options name a folder, or could.
func (f wrapperFolder) found() bool { return f.spelled || f.unsure }

// from is the folder f leads to from at, fixed false where the line does not
// fix it before index end of s.
func (f wrapperFolder) from(rc *readCtx, s segment, at *shellState, end int) (string, bool) {
	tally(1)
	c := f.change
	if !f.spelled || c.unfixed || c.idx >= end {
		return "", false
	}
	if _, ok := fixedToken(s, c.idx); !ok {
		return "", false
	}
	return at.resolve(rc, c.word, c.tilde)
}

// The wrappers that name a folder, as bits of the words a reading has passed.
var folderWrapperBit = map[string]uint8{"env": 1, "sudo": 2, "unshare": 4}

// readFolderOptions reads the options of the wrapper called name (env, sudo or
// unshare) at toks[at]: long options whole or abbreviated, and short options
// cluster letter by letter, against wrapperDirFlags and wrapperValueFlags, up
// to the first word that is no option, value or assignment of its own. An
// option neither table names leaves the folder unsure. split is the word of
// env's split-string option, -1 with none. seen, where not nil, marks the
// words a reading of this wrapper's name has passed, so a second reading that
// meets the first stops there. whole takes a long option only where it is
// written whole, and ends at env's lone dash (envChdir).
func readFolderOptions(toks []string, name string, at int, seen []uint8, whole bool) (f wrapperFolder, split int) {
	opts, vf := wrapperDirFlags[name], wrapperValueFlags[name]
	f = wrapperFolder{wrapper: at, opt: -1, val: -1, env: name == "env"}
	split = -1
	unsure := func(i int) {
		if f.opt < 0 {
			f.opt = i
		}
		f.unsure = true
	}
	give := func(opt, val int, c wrapperChdir) {
		if f.spelled {
			f.unsure = true
		}
		if f.opt < 0 {
			f.opt = opt
		}
		f.change, f.val, f.spelled, f.named = c, val, true, true
	}
	// named is a folder option whose value is glued on as v, or is the next
	// word, at index i of the option; it returns the last word it read.
	named := func(flag string, i int, glued bool, v string) int {
		switch {
		case !containsString(vf, flag):
			give(i, -1, wrapperChdir{flag: flag, idx: i, unfixed: true})
		case glued:
			give(i, -1, wrapperChdir{flag: flag, idx: i, word: v})
		case i+1 == len(toks):
			give(i, -1, wrapperChdir{flag: flag, idx: i, unfixed: true})
		default:
			i++
			give(i-1, i, wrapperChdir{flag: flag, idx: i, word: toks[i], tilde: strings.HasPrefix(toks[i], "~")})
		}
		return i
	}
	for i := at + 1; i < len(toks); i++ {
		if seen != nil {
			if seen[i]&folderWrapperBit[name] != 0 {
				return f, split
			}
			seen[i] |= folderWrapperBit[name]
		}
		tally(1)
		t := toks[i]
		switch {
		case t == "--":
			return f, split
		case name == "env" && t == "-" && !whole: // env's lone dash clears the environment
		case strings.HasPrefix(t, "--"):
			long, v, glued := strings.Cut(t, "=")
			if name == "env" && isSplitStringLong(long) && (!whole || long == "--split-string") {
				if split < 0 {
					split = i
				}
				if !glued {
					i++
				}
				continue
			}
			if flag, ok := longChdirFlag(long, opts.chdir); ok && !containsString(opts.keep, long) && (!whole || flag == long) {
				i = named(flag, i, glued, v)
				continue
			}
			flag, known := keptLong(long, opts.keep)
			if !known || whole && flag != long {
				unsure(i)
				flag = long
			}
			if !glued && (containsString(vf, flag) || !whole && abbreviatesValueFlag(flag, vf)) {
				i++
			}
		case len(t) > 1 && t[0] == '-':
			for j := 1; j < len(t); j++ {
				flag := "-" + t[j:j+1]
				if name == "env" && flag == "-S" {
					if split < 0 {
						split = i
					}
					if j+1 == len(t) {
						i++
					}
					break
				}
				takes := containsString(vf, flag)
				if containsString(opts.chdir, flag) {
					if !takes {
						named(flag, i, false, "")
						continue
					}
					i = named(flag, i, j+1 < len(t), t[j+1:])
					break
				}
				if !containsString(opts.keep, flag) {
					unsure(i)
				}
				if takes {
					if j+1 == len(t) {
						i++
					}
					break
				}
			}
		case envAssigns[name] && strings.Contains(t, "="):
		case name == "env" && (isUnknown(t) || strings.ContainsRune(t, varMark)):
			unsure(i)
			f.named = true
			return f, split
		default:
			return f, split
		}
	}
	return f, split
}

// keptLong is the long option of keep that the word long is, written whole or
// abbreviated.
func keptLong(long string, keep []string) (string, bool) {
	if containsString(keep, long) {
		return long, true
	}
	if len(long) > 2 {
		for _, k := range keep {
			if strings.HasPrefix(k, long) {
				return k, true
			}
		}
	}
	return "", false
}

// folderPlan is what one command's words say of the folders its wrappers name,
// worked out once for all of them.
type folderPlan struct {
	// split is the word of the split-string option of the env at splitEnv that
	// splits the string the command runs, -1 with none.
	split, splitEnv int
	// given is what each wrapper that names a folder, or could, says of it, in
	// the order of the words that say it.
	given []wrapperFolder
	// envNamed is the first env the main-checkout rule reads a folder for, and
	// niceNumber the first adjustment nice has written as -10, which that rule
	// does not read past; both the number of words with none.
	envNamed, niceNumber int
	// readable marks the words the strict reading of the wrappers arrives at
	// (readWrapperChain), and the line's end where it arrives there.
	readable []bool
	// commands are the command words among them, in order.
	commands []int
}

// readFolders works out the folder plan of s.
func readFolders(s segment) *folderPlan {
	p := &folderPlan{split: -1, readable: make([]bool, len(s.tokens)+1), envNamed: len(s.tokens), niceNumber: len(s.tokens)}
	for i := len(s.tokens) - 1; i > 0; i-- {
		if t := s.tokens[i]; len(t) > 1 && t[0] == '-' && allDigits(t[1:]) && strings.EqualFold(path.Base(s.tokens[i-1]), "nice") {
			p.niceNumber = i
		}
	}
	readWrapperChain(s, len(s.tokens), func(i int) { p.readable[i] = true })
	seen, seenWhole := make([]uint8, len(s.tokens)), make([]uint8, len(s.tokens))
	for _, a := range arrivalsOf(s) {
		tally(1)
		if a.idx >= len(s.tokens) {
			continue
		}
		if !a.wrapper {
			if p.readable[a.idx] {
				p.commands = append(p.commands, a.idx)
			}
			continue
		}
		if a.idx < p.envNamed && nameCouldBe(s.tokens[a.idx], "env") {
			if f, _ := readFolderOptions(s.tokens, "env", a.idx, seenWhole, true); f.named {
				p.envNamed = a.idx
			}
		}
		name := strings.ToLower(path.Base(s.tokens[a.idx]))
		if folderWrapperBit[name] == 0 {
			continue
		}
		f, split := readFolderOptions(s.tokens, name, a.idx, seen, false)
		if split >= 0 && p.split < 0 {
			p.split, p.splitEnv = split, a.idx
		}
		if f.found() {
			p.given = append(p.given, f)
		}
	}
	sort.SliceStable(p.given, func(i, j int) bool { return p.given[i].opt < p.given[j].opt })
	// Two readings can meet the same option, which names its folder once.
	p.given = slices.CompactFunc(p.given, func(a, b wrapperFolder) bool { return a.opt == b.opt })
	return p
}

// moves reports whether the main-checkout rule takes the wrappers before index
// end to run a command from another folder: where their words are read whole,
// one names a folder; else an env does. False judges the line's own folder,
// and each folder named, in full.
func (p *folderPlan) moves(end int) bool {
	if p.readable[end] && end <= p.niceNumber {
		return p.before(end) > 0
	}
	return p.envNamed < end
}

// before is how many of the plan's folders are named before index end.
func (p *folderPlan) before(end int) int {
	return sort.Search(len(p.given), func(i int) bool { return p.given[i].opt >= end })
}

// readableFrom is the word the folders before index site are read at: site
// itself where the strict reading arrives there. A word it does not arrive at
// may be one another command runs, so the first command word it does arrive
// at, with no folder named after it, is taken; -1 with none.
func (p *folderPlan) readableFrom(site int) int {
	if p.readable[site] {
		return site
	}
	from := 0
	if n := p.before(site); n > 0 {
		from = p.given[n-1].wrapper
	}
	if i := sort.SearchInts(p.commands, from); i < len(p.commands) && p.commands[i] < site {
		return p.commands[i]
	}
	return -1
}

// fixed is st as the folders named before index end of s leave it, false where
// the line does not fix one of them.
func (p *folderPlan) fixed(rc *readCtx, s segment, st *shellState, end int) (*shellState, bool) {
	n := p.before(end)
	if n > maxWrapperFolders {
		return nil, false
	}
	at := *st
	at.dirOK = st.dirOK && st.dir != ""
	for _, f := range p.given[:n] {
		dir, ok := f.from(rc, s, &at, end)
		if !ok || f.unsure {
			return nil, false
		}
		at.dir, at.dirOK = dir, true
	}
	return &at, true
}

// spelledBefore is the folder the wrappers before index end of s spell, one
// after another from st; false where none is spelled or the line does not fix
// where they lead.
func (p *folderPlan) spelledBefore(rc *readCtx, s segment, st *shellState, end int) (*shellState, bool) {
	n := p.before(end)
	if n > maxWrapperFolders {
		return nil, false
	}
	at := st.clone()
	at.dirOK = st.dirOK && st.dir != ""
	spelled := false
	for _, f := range p.given[:n] {
		if f.spelled {
			at.dir, at.dirOK = f.from(rc, s, at, end)
			spelled = true
		}
	}
	return at, spelled && at.dirOK
}

// folderKey names the words a folder plan was worked out from.
type folderKey struct {
	words *string
	n     int
}

// folders is the folder plan of s, worked out once for the words it holds.
func (rc *readCtx) folders(s segment) *folderPlan {
	if len(s.tokens) == 0 {
		return readFolders(s)
	}
	k := folderKey{&s.tokens[0], len(s.tokens)}
	if p, ok := rc.folderPlans[k]; ok {
		return p
	}
	if rc.folderPlans == nil {
		rc.folderPlans = map[folderKey]*folderPlan{}
	}
	p := readFolders(s)
	rc.folderPlans[k] = p
	return p
}

// openedStates is the states the command at index site of s can open its
// paths in, where st is the shell's state: st as the wrappers before it leave
// it. Where a wrapper changes the folder and the line does not fix which, the
// folder is unknown, and two further readings are judged beside it, each marked
// shellState.lineFolder: the line's own folder, and the folder the wrappers
// name where they spell one. Neither is marked, and both count in full, where
// the wrappers do not move the command as the main-checkout rule reads them
// (folderPlan.moves). The line's redirections are the shell's, and are never
// resolved in these.
func openedStates(rc *readCtx, s segment, st *shellState, site int) []*shellState {
	p := rc.folders(s)
	// An env that splits a string is the command itself: the words before
	// that option say where the string runs.
	if p.split >= 0 && p.splitEnv <= site {
		site = p.split
	}
	if cut := p.readableFrom(site); cut >= 0 {
		if at, ok := p.fixed(rc, s, st, cut); ok {
			// Read short of the command's own word, by wrappers that leave
			// the folder as the main-checkout rule reads them: the line's too.
			if p.moves(site) || at.dir == st.dir {
				return []*shellState{at}
			}
			return []*shellState{at, st}
		}
	}
	if p.before(site) == 0 {
		return []*shellState{st}
	}
	line := st.clone()
	line.lineFolder = st.lineFolder || p.moves(site)
	out := []*shellState{st.unresolved(), line}
	if named, ok := p.spelledBefore(rc, s, st, site); ok && (!st.dirOK || named.dir != st.dir) {
		named.lineFolder = line.lineFolder
		out = append(out, named)
	}
	return out
}

// commandStates is openedStates for the segment's command as a whole: at its
// last command word, or at the line's end where it has none.
func commandStates(rc *readCtx, s segment, st *shellState) []*shellState {
	return openedStates(rc, s, st, lastSite(s))
}
