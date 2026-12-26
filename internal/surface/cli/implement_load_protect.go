package cli

// The write protection of the gate's command (iss-2612240110361325): where the
// repository's own scripts ask for it, the gate puts the command it starts, and
// nothing of its own, under writewall's wall.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// loadWall is this system's wall and loadHomes the homes it protects; a test
// stands in its own of each.
var (
	loadWall  = writewall.Here
	loadHomes = writewall.Homes
)

// unprotectedFlag turns the protection off for one run.
const unprotectedFlag = "unprotected"

// beforeWallFlag names a make target the gate runs outside the protection,
// before its command and in the same place at the gate.
const beforeWallFlag = "before-the-wall"

// makeTarget is a bare target name: no variable setting, option or path.
var makeTarget = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// protectionAsked reports whether the repository asks for its runs to be
// protected on a system that can.
func protectionAsked() bool {
	return loadWall() != nil && os.Getenv(writewall.ProtectEnv) == "1"
}

// leftUnprotected reports whether the person left this run without the
// protection: --unprotected for one run, or their protect.off.
func leftUnprotected(cmd *cobra.Command) bool {
	if skip, _ := cmd.Flags().GetBool(unprotectedFlag); skip {
		return true
	}
	if !protectionAsked() {
		return false
	}
	off, _ := writewall.Off()
	return off
}

// runBeforeTheWall runs `make target` with nothing around it. It is for the
// tests of the protection itself: they start a sandbox, and macOS starts none
// inside another. Its exit status is the run's when it is not 0, and the gate's
// command is then not started.
//
// Its go tests find the stand-in home the repository names, as every go test
// the gate starts does, and it is told (SkippedEnv) whether the person left the
// run unprotected, so that tests of the protection need no sandbox then.
func runBeforeTheWall(cmd *cobra.Command, target string, env []string, stderr io.Writer) (int, error) {
	bin, err := gatedProgram("make")
	if err != nil {
		return 0, err
	}
	if env == nil {
		env = os.Environ()
	}
	if implement.TestHome(env) != "" {
		goBin, err := gatedProgram("go")
		if err != nil {
			return 0, err
		}
		if env, err = implement.TestEnv(env, goBin); err != nil {
			return 0, err
		}
	}
	skipped := ""
	if leftUnprotected(cmd) {
		skipped = "1"
	}
	env = setVar(env, writewall.SkippedEnv, skipped)
	if protectionAsked() {
		fmt.Fprintf(stderr, "abcd implement load --wait: make %s runs first, outside the write protection\n", target)
	}
	code, err := startGated(cmd, []string{bin, target}, env, false, stderr, func() {})
	if err == nil && code != 0 {
		fmt.Fprintf(stderr, "abcd implement load --wait: make %s failed, so the command was not run\n", target)
	}
	return code, err
}

// protectGated is argv as the gate is to start it and env as the command is to
// get it (nil inherits), with whether the wall is around it. It says on stderr
// why a run that was asked to be protected is not. An error is a wall that is
// broken, and nothing is to run.
//
// Nothing in the environment turns the protection off: whether a wall can be
// started is tried on every run, and SkippedEnv is taken from a protected one.
func protectGated(cmd *cobra.Command, argv, env []string, stderr io.Writer) ([]string, []string, bool, error) {
	say := func(format string, a ...any) {
		fmt.Fprintf(stderr, "abcd implement load --wait: "+format+"\n", a...)
	}
	skip, _ := cmd.Flags().GetBool(unprotectedFlag)
	if !skip {
		// The mark is a gate's word on its own run. One inherited from an outer
		// gate would leave a preflight started here with no receipt.
		env = setVar(env, writewall.SkippedEnv, "")
	}
	if skip {
		say("NOT PROTECTED: --%s was given, so this gate puts no write protection around the command. A preflight's stages run as that command mint no receipt; a gate the command starts itself decides for itself", unprotectedFlag)
		return argv, setVar(env, writewall.SkippedEnv, "1"), false, nil
	}
	if !protectionAsked() {
		return argv, env, false, nil
	}
	wall := loadWall()
	off, note := writewall.Off()
	if note != "" {
		say("%s", note)
	}
	if off {
		say("not protected by the gate: %s is set in your machine configuration", writewall.OffKey)
		return argv, env, false, nil
	}
	// A command that starts a sandbox of its own would fail inside this one, so
	// the hand-made form of a protected run keeps working.
	if startsASandbox(argv) {
		say("not protected by the gate: the command starts a sandbox of its own, and macOS starts none inside another; only its rules apply")
		return argv, env, false, nil
	}
	// A make target that asks a gate of its own for the protection is left to
	// it: under this one, the tests that gate runs first could start no sandbox.
	if target := selfGatedTarget(argv); target != "" {
		say("not protected by this gate: make %s has a rule that asks a gate of its own for the protection, which that gate could not set up from inside this one's, "+
			"so this gate leaves the target to it. It does not read a Makefile's conditions: where the rule make takes asks none, "+
			"the gates its recipe starts decide for themselves, and a step outside them runs unprotected", target)
		return argv, env, false, nil
	}
	homes, homesErr := loadHomes()
	req := writewall.Request{Homes: homes, HomesErr: homesErr, Getenv: os.Getenv, Note: func(note string, _ bool) {
		say("%s", fsutil.RedactHome(note))
	}}
	works := letThrough(&req, argv)
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	protection := writewall.Protect(req)
	for _, w := range works {
		refused, dir := refusedIn(protection, w.dir), fsutil.RedactHome(w.dir)
		switch {
		case w.lost != nil:
			say("the checkout at %s could not be looked up, so what of it lies inside your own folders may stay refused: %s",
				dir, fsutil.RedactHome(w.lost.Error()))
		case refused:
			say("writes in %s are refused: it is inside one of your own folders, and no checkout let through holds it. "+
				"Start the gate inside the checkout, or name it with make -C or go -C", dir)
		}
	}
	wrapped, err := wall.Wrap(ctx, protection, argv)
	var cannot *writewall.CannotError
	switch {
	case errors.As(err, &cannot):
		say("not protected by the gate: %s", cannot.Reason)
		return argv, env, false, nil
	case err != nil:
		if errors.Is(err, writewall.ErrTrialTimedOut) {
			// A drive reads this line as a gate that gave up, not as a check
			// that failed (gateGaveUpIn), so it opens no fix round for it.
			fmt.Fprintf(stderr, "%s: %v, so the command was not run\n", loadGateGaveUpMark, err)
		}
		return nil, nil, false, fmt.Errorf("%w (the command was not run; %s)", err, howToRunWithout)
	}
	return wrapped, env, true, nil
}

// selfGatedTarget is the one make target argv runs whose recipe hands a gate
// --before-the-wall, and so asks that gate for the protection; "" for every
// other command. It reads the Makefile make would read, as text: in the folder
// make is started in, or the one -C names, and only for a make with no option
// that reads another.
func selfGatedTarget(argv []string) string {
	if base := filepath.Base(argv[0]); base != "make" && base != "gmake" {
		return ""
	}
	target, dir := makeAsked(argv[1:])
	if target == "" {
		return ""
	}
	for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil || !handsTheGate(string(raw), target) {
			return ""
		}
		return target
	}
	return ""
}

// makeAsked reads the words given to make: its one goal, and the folder -C
// moves it to ("" for none). The target is "" for more than one goal, or none,
// and for any option but those that leave the Makefile read and its recipes run
// as they are: the directory, silence, keeping going, and a limit on jobs or
// load.
func makeAsked(words []string) (target, dir string) {
	for i := 0; i < len(words); i++ {
		word, next := words[i], ""
		if i+1 < len(words) {
			next = words[i+1]
		}
		to, moves := "", false
		switch {
		case word == "--no-print-directory", word == "--silent", word == "--quiet",
			word == "--keep-going", strings.HasPrefix(word, "--jobs="),
			strings.HasPrefix(word, "--load-average="), strings.HasPrefix(word, "--max-load="):
		// A limit may stand as the next word, which make takes for it only
		// where it reads as a number, and for a goal otherwise.
		case word == "--jobs":
			if isNumber(next) {
				i++
			}
		case word == "--load-average", word == "--max-load":
			if startsANumber(next) {
				i++
			}
		case word == "--directory":
			to, moves = next, true
			i++
		case strings.HasPrefix(word, "--directory="):
			to, moves = strings.TrimPrefix(word, "--directory="), true
		case strings.HasPrefix(word, "-"):
			o, ok := shortOptions(word[1:], next)
			if !ok {
				return "", ""
			}
			to, moves = o.dir, o.moves
			if o.tookNext {
				i++
			}
		case strings.Contains(word, "="):
		case target != "":
			return "", ""
		default:
			target = word
		}
		if !moves {
			continue
		}
		// Each -C is read from where the one before it left make.
		switch {
		case to == "":
			return "", ""
		case filepath.IsAbs(to):
			dir = to
		default:
			dir = filepath.Join(dir, to)
		}
	}
	return target, dir
}

// makeShort is what one word of make's short options asks: whether it took the
// word after it, and whether it moves make, to dir.
type makeShort struct {
	dir             string
	moves, tookNext bool
}

// shortOptions reads word, make's short options without their dash, with the
// word after it, as make does: letter by letter, the first letter that takes a
// word of its own taking the rest of this one, or else the next. ok is false
// for a letter makeAsked does not admit, and for a limit that is no number.
func shortOptions(word, next string) (o makeShort, ok bool) {
	for i := 0; i < len(word); i++ {
		rest := word[i+1:]
		switch word[i] {
		case 's', 'k':
			continue
		case 'C':
			if rest != "" {
				return makeShort{dir: rest, moves: true}, true
			}
			return makeShort{dir: next, moves: true, tookNext: true}, true
		case 'j':
			if rest != "" {
				return o, isNumber(rest)
			}
			return makeShort{tookNext: isNumber(next)}, true
		case 'l':
			if rest != "" {
				return o, startsANumber(rest)
			}
			return makeShort{tookNext: startsANumber(next)}, true
		}
		return o, false
	}
	return o, word != ""
}

// isNumber reports whether word is digits and nothing else: what make takes for
// a job count in the next word.
func isNumber(word string) bool {
	return word != "" && strings.Trim(word, "0123456789") == ""
}

// startsANumber reports whether word begins with a digit or a point: what make
// takes for a load limit.
func startsANumber(word string) bool {
	return word != "" && strings.ContainsRune("0123456789.", rune(word[0]))
}

// handsTheGate reports whether a recipe line of target in makefile holds
// --before-the-wall.
func handsTheGate(makefile, target string) bool {
	in := false
	for _, line := range strings.Split(makefile, "\n") {
		if !strings.HasPrefix(line, "\t") {
			in = strings.HasPrefix(line, target+":")
			continue
		}
		if in && !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.Contains(line, " --"+beforeWallFlag+"=") {
			return true
		}
	}
	return false
}

// startsASandbox reports whether argv is sandbox-exec, env running it, or a go
// command whose -exec runs its binaries under it. It reads these three shapes
// and no other: a script that starts one inside is not seen.
func startsASandbox(argv []string) bool {
	if len(argv) == 0 {
		return false
	}
	switch filepath.Base(argv[0]) {
	case "sandbox-exec":
		return true
	case "env":
		return startsASandbox(envCommand(argv[1:]))
	case "go":
		for i, word := range argv[1:] {
			if word == "-args" || word == "--args" {
				break
			}
			flag, value, joined := strings.Cut(word, "=")
			if flag != "-exec" && flag != "--exec" {
				continue
			}
			if !joined && i+2 < len(argv) {
				value = argv[i+2]
			}
			return startsASandbox(strings.Fields(value))
		}
	}
	return false
}

// envCommand is the command env runs, among the words given to it: what
// follows its options and its settings.
func envCommand(words []string) []string {
	for i := 0; i < len(words); i++ {
		switch w := words[i]; {
		case w == "-u" || w == "-C" || w == "-P" || w == "--unset" || w == "--chdir":
			i++
		case (w == "-S" || w == "--split-string") && i+1 < len(words):
			return envCommand(append(strings.Fields(words[i+1]), words[i+2:]...))
		case strings.HasPrefix(w, "-") || strings.Contains(w, "="):
		default:
			return words[i:]
		}
	}
	return nil
}

// workFolder is a folder the command works in, with why its checkout was not
// looked up whole, nil where it was or where there is none.
type workFolder struct {
	dir  string
	lost error
}

// letThrough gives req the checkout, with its git folders, of each folder the
// command is known to work in: the one the gate is started in, and the one
// make -C or go -C moves the command to.
func letThrough(req *writewall.Request, argv []string) []workFolder {
	cwd, err := os.Getwd()
	if err != nil {
		return []workFolder{{dir: ".", lost: err}}
	}
	dirs := []string{cwd}
	if to := commandDir(argv); to != "" {
		if !filepath.IsAbs(to) {
			to = filepath.Join(cwd, to)
		}
		dirs = append(dirs, to)
	}
	var out []workFolder
	for i, dir := range dirs {
		root, err := gitutil.CheckoutRoot(dir, "the write protection")
		if err == nil {
			var folders []string
			folders, err = gitFolders(root)
			if i == 0 {
				req.Checkout, req.GitFolders = root, folders
			} else {
				req.Also = append(append(req.Also, root), folders...)
			}
		} else if gitutil.RepoShapedRoot(dir) == "" {
			err = nil // no checkout there is no failed lookup
		}
		out = append(out, workFolder{dir: dir, lost: err})
	}
	return out
}

// refusedIn reports whether p refuses writing in dir for its being inside one
// of the person's own folders.
func refusedIn(p writewall.Protection, dir string) bool {
	at := fsutil.RealExistingPath(dir)
	within := func(folders []string) bool {
		return slices.ContainsFunc(folders, func(f string) bool { return fsutil.PathWithin(at, f, true) })
	}
	return within(p.Personal) && !within(p.Open)
}

// commandDir is the folder -C moves argv's make or go to, "" for none. It is
// read through env and no other program.
func commandDir(argv []string) string {
	if len(argv) < 2 {
		return ""
	}
	switch filepath.Base(argv[0]) {
	case "env":
		return commandDir(envCommand(argv[1:]))
	case "make", "gmake":
		return makeDir(argv[1:])
	case "go":
		return goDir(argv[1:])
	}
	return ""
}

// goDir is the folder go's words move it to: go takes -C before its verb, or
// as the verb's first flag.
func goDir(words []string) string {
	asks := func(word string) bool {
		flag, _, _ := strings.Cut(word, "=")
		return flag == "-C" || flag == "--C"
	}
	if !asks(words[0]) {
		words = words[1:]
	}
	if len(words) == 0 || !asks(words[0]) {
		return ""
	}
	if _, value, joined := strings.Cut(words[0], "="); joined {
		return value
	}
	if len(words) > 1 {
		return words[1]
	}
	return ""
}

// makeDir is the folder make's words move it to, "" for none. Unlike makeAsked
// it reads past every other option, since only the folder is asked.
func makeDir(words []string) (dir string) {
	for i := 0; i < len(words); i++ {
		word, to := words[i], ""
		switch {
		case word == "--":
			return dir
		case word == "--directory" && i+1 < len(words):
			i++
			to = words[i]
		case strings.HasPrefix(word, "--directory="):
			to = strings.TrimPrefix(word, "--directory=")
		case strings.HasPrefix(word, "--") || !strings.HasPrefix(word, "-"):
		default:
			// Of options run together, the first that takes a word takes the
			// rest, or else the next.
			at := strings.IndexAny(word, "CfIoW")
			if at < 0 {
				continue
			}
			value := word[at+1:]
			if value == "" && i+1 < len(words) {
				i++
				value = words[i]
			}
			if word[at] == 'C' {
				to = value
			}
		}
		switch {
		case to == "":
		case filepath.IsAbs(to):
			dir = to
		default:
			dir = filepath.Join(dir, to)
		}
	}
	return dir
}

// gitFolders are root's git folders: its own and the one its worktrees share.
// An error comes with those that were found.
func gitFolders(root string) ([]string, error) {
	var out []string
	own, err := gitutil.Run(root, "rev-parse", "--absolute-git-dir")
	if err == nil && own != "" {
		out = append(out, own)
	}
	common, lost := gitutil.CommonDir(root)
	if lost == nil && common != "" {
		if !filepath.IsAbs(common) {
			common = filepath.Join(root, common)
		}
		out = append(out, common)
	}
	return out, errors.Join(err, lost)
}

// setVar is env (nil for this process's own) with name set to value, or without
// it for "". An env that already says so is returned as it is.
func setVar(env []string, name, value string) []string {
	if value == "" {
		if env == nil {
			if _, held := os.LookupEnv(name); !held {
				return nil
			}
		}
	}
	if env == nil {
		env = os.Environ()
	}
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if k, _, _ := strings.Cut(kv, "="); k != name {
			out = append(out, kv)
		}
	}
	if value != "" {
		out = append(out, name+"="+value)
	}
	return out
}

// howToRunWithout is how one run is made without the protection. The gate's flag
// is no flag of make's, so abcd's own targets are named.
const howToRunWithout = "for one run without it, give --" + unprotectedFlag + " to the gate itself; make takes no such flag: " +
	"abcd's make preflight takes UNPROTECTED=1, and its make precheck has no switch for one run"

// protectedFailureNote is the one line a protected run that failed ends with:
// the gate cannot see a refused write happen.
const protectedFailureNote = "abcd implement load --wait: the command ran under write protection for your settings and personal folders; a write it refused, a sandbox it tried to start inside, and any setuid program it tried to run read as \"Operation not permitted\" (" + howToRunWithout + ")"

// releaseUnprotected is why a release cut is refused: this run's environment
// asks for protection, this system has a wall, and the person has it off. ""
// otherwise. The environment is all that is read for the request, so an abcd no
// repository script started refuses nothing here.
func releaseUnprotected() string {
	if !protectionAsked() {
		return ""
	}
	if off, _ := writewall.Off(); !off {
		return ""
	}
	return writewall.OffKey + " is set in your machine configuration, so test runs on this computer are not protected, and a release is not cut that way; take it out and run it again (nothing was written)"
}
