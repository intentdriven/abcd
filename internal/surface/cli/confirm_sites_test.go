package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// confirmFuncs is every function of the front door that asks a yes or no
// itself, through package ask; every other one goes through the setup
// prompters, which are among them. A new one is added here and, where its yes
// changes something, to confirmSites.
var confirmFuncs = []string{
	"internal/surface/cli/ahoy_connect_wizard.go: terminalConfirm",
	"internal/surface/cli/cli.go: Confirm",
	"internal/surface/cli/cli.go: askToolAtTerminal",
	"internal/surface/cli/cli.go: newPrompter",
	"internal/surface/cli/decide_gap.go: reviewDecision",
	"internal/surface/cli/drain_drive.go: driveConsent",
	"internal/surface/cli/experiment_screens.go: goOnAnyway",
	"internal/surface/cli/fence.go: offerFence",
	"internal/surface/cli/history_recovery.go: askAdoptions",
	"internal/surface/cli/needs.go: confirmRegistration",
	"internal/surface/cli/update.go: newUpdateCommand",
	"internal/surface/cli/update_level.go: levelQuestion",
}

// terminalReads is every other function that reads what a person types, or
// wraps the input in a reader of its own, and why it is no confirm.
var terminalReads = map[string]string{
	"cmd/ci-watchdog/main.go: run":                               "hands its input to the command it runs",
	"cmd/codex-probe/main.go: main":                              "hands its input to run, where the person types the model's name; no yes or no",
	"cmd/precheck-audits/main.go: lead":                          "waits for its parent to end; reads no answer",
	"internal/core/fence/srt/settings.go: alwaysRefused":         "names the terminal as a path no launch may write; reads nothing",
	"internal/surface/cli/ahoy_connect.go: connectReadHidden":    "the key's hidden paste, which term reads",
	"internal/surface/cli/ask/confirm.go: Ask":                   "the shared line reader",
	"internal/surface/cli/ask/confirm.go: ConfirmKey":            "the shared one-key confirm",
	"internal/surface/cli/ask/confirm.go: NewLines":              "the shared line reader",
	"internal/surface/cli/ask/cursor.go: startSession":           "raw mode for the shared loop; reads no key",
	"internal/surface/cli/ask/cursor.go: Quiet":                  "keeps typed keys off the screen; reads none",
	"internal/surface/cli/ask/loop.go: run":                      "the shared loop of every drawn list",
	"internal/surface/cli/ask/multi.go: WaitBackOrDone":          "back or done on a finished screen",
	"internal/surface/cli/ask/numbered.go: line":                 "the shared numbered list",
	"internal/surface/cli/drain_drive.go: driveAskKeys":          "the drive's start, read by the approval's rule (ask.KeyGate)",
	"internal/surface/cli/drain_drive_screen.go: newDriveScreen": "the drive's running board",
	"internal/surface/cli/drain_drive_term.go: driveTermKeys":    "the drive's keys; its start is driveAskKeys",
	"internal/surface/cli/drain_drive_term.go: run":              "the drive's one reader of its terminal",
	"internal/surface/cli/guard_approve.go: readApproveLine":     "the host's messages, no person's typing",
	"internal/surface/cli/guard_approve.go: serveApprover":       "the host's messages, no person's typing",
}

// terminalCallers is every function that calls one of terminalReads and is not
// in confirmFuncs, and what it asks there. What calls PutList or MultiSelect,
// a plain list put on the terminal, is held with them (plainLists).
var terminalCallers = map[string]string{
	"cmd/ci-watchdog/main.go: main":                                 "runs a command; asks nothing",
	"cmd/precheck-audits/main.go: main":                             "runs the audits; asks nothing",
	"internal/surface/cli/drain_drive.go: driveRun":                 "draws the running board; its start is driveConsent",
	"internal/surface/cli/drain_drive_term.go: driveStartKeys":      "enters key mode for the board and for driveAskKeys",
	"internal/surface/cli/drain_drive_term.go: readDriveAnswers":    "starts the drive's one reader",
	"internal/surface/cli/guard_approve.go: newGuardApproveCommand": "the host's messages, no person's typing",
	"internal/surface/cli/guard_approve.go: serveApprover":          "the host's messages, no person's typing",
	"internal/surface/cli/ahoy_connect.go: newAhoyConnectCommand":   "a run of its own, the setup; not the drive's reader",
	"internal/surface/cli/record_open.go: open":                     "a run of its own, the person's editor; not the drive's reader",
	"internal/surface/cli/ahoy_connect.go: readConnectKeyAfter":     "the key's hidden paste; replacing a saved one is asked by terminalConfirm",
	"internal/surface/cli/ahoy_connect_flow.go: connectBackOrDone":  "leaves a finished screen",
	"internal/surface/cli/ahoy_connect_flow.go: terminalChooseUses": "ticks uses; nothing is ticked to start",
	"internal/surface/cli/ask/confirm.go: Confirm":                  "the shared line confirm",
	"internal/surface/cli/ask/list.go: PutList":                     "the shared plain list",
	"internal/surface/cli/ask/details.go: PutLines":                 "lines to read until ESC; asks nothing",
	"internal/surface/cli/ask/levels.go: PutLevels":                 "the shared list of levels, set where the person chooses",
	"internal/surface/cli/ask/plan.go: PutPlan":                     "the shared plan to say yes to",
	"internal/surface/cli/experiment_screens.go: askStart":          "an experiment's start, on the shared plan",
	"internal/surface/cli/experiment_screens.go: checkFirst":        "keeps the keys quiet while the check runs on the frozen commit",
	"internal/surface/cli/experiment_screens.go: list":              "an experiment's questions, on the shared plain list",
	"internal/surface/cli/experiment_resume.go: drive":              "keeps the keys quiet while the tries run",
	"internal/surface/cli/experiment_resume.go: resume":             "an experiment's return, on the shared plan",
	"internal/surface/cli/experiment_screens.go: wait":              "keeps the keys quiet while a question is made ready",
	"internal/surface/cli/ask/loop.go: arrows":                      "the shared numbered list",
	"internal/surface/cli/ask/loop.go: run":                         "the shared loop of every drawn list",
	"internal/surface/cli/ask/multi.go: MultiSelect":                "the shared list of ticks; nothing is ticked to start but what its caller says",
	"internal/surface/cli/ask/numbered.go: numbered":                "the shared numbered list",
	"internal/surface/cli/cli.go: Plan":                             "the plan's typed answer, through the shared line reader",
	"internal/surface/cli/cli.go: ask":                              "a value's typed answer, through the shared line reader",
}

// plainLists are the functions that put a plain list on the terminal through
// the shared loop; whatever calls one is listed in terminalCallers.
var plainLists = map[string]string{
	"internal/surface/cli/ask/list.go: PutList":      "the shared plain list",
	"internal/surface/cli/ask/plan.go: PutPlan":      "the shared plan to say yes to",
	"internal/surface/cli/ask/multi.go: MultiSelect": "the shared list of ticks",
}

// pipedReads is every function that reads a whole document from standard input,
// as a hook or a command given one does: no person answers a question there.
var pipedReads = map[string]string{
	"internal/surface/cli/ahoy_connect.go: readKey":                  "a key piped in",
	"internal/surface/cli/ahoy_connect.go: readKeyTrimmed":           "a key piped in",
	"internal/surface/cli/ahoy_connect_guide.go: readResume":         "a resume document",
	"internal/surface/cli/banlist.go: readPatternFromStdin":          "a pattern piped in",
	"internal/surface/cli/build.go: readPreflightLog":                "a log file",
	"internal/surface/cli/capture_owed.go: owedReadText":             "a capture's text",
	"internal/surface/cli/cli.go: readCappedStdin":                   "a document piped in",
	"internal/surface/cli/cli.go: readHookInput":                     "a hook's payload",
	"internal/surface/cli/guard.go: guardCandidate":                  "a command piped in",
	"internal/surface/cli/guard.go: guardHookDecide":                 "a hook's payload",
	"internal/surface/cli/guard_probe.go: readProbeInput":            "shell lines piped in",
	"internal/surface/cli/guard_question_verb.go: readQuestionDraft": "a draft piped in",
	"internal/surface/cli/homestop.go: admitsRename":                 "a hook's payload",
	"internal/surface/cli/hook_stop.go: readStopPayload":             "a hook's payload",
	"internal/surface/cli/lint_outbound.go: outboundArtefact":        "a text piped in",
	"internal/surface/cli/report.go: newReportCommand":               "a report piped in",
	"internal/surface/cli/source.go: newSourceCiteCheckCommand":      "a text piped in",
	"internal/surface/cli/source.go: readSourceMeta":                 "a document piped in",
	"internal/surface/cli/statusline.go: readStatusPayload":          "the host's payload",
}

// handedInputs is every function that hands its input to another package or to
// a program it starts, and what is read of it there: a yes or no asked beyond
// the front door is named here.
var handedInputs = map[string]string{
	"internal/surface/cli/ask/confirm.go: NewLines":                   "the shared line reader, which keeps it",
	"internal/surface/cli/cli.go: run":                                "the command tree, whose own functions read it",
	"internal/surface/cli/drain_drive.go: runDrive":                   "the drive's log, which measures the window",
	"internal/surface/cli/drain_drive_term.go: sharedDriveAnswers":    "the drive's one reader of its terminal",
	"internal/surface/cli/embargo.go: newEmbargoCheckCommand":         "a document the embargo check reads",
	"internal/surface/cli/implement_load.go: startGated":              "the command the load gate runs, and the make target ahead of it",
	"internal/surface/cli/launch_deep.go: newLaunchSmokePagesCommand": "a document piped in, which the JSON decoder reads",
	"internal/surface/cli/record_open.go: systemOpener":               "the person's editor",
	"internal/surface/cli/report.go: reportFromEditor":                "the person's editor",
	"internal/surface/cli/update_level.go: runHost":                   "the host's own update, after the person's yes",
}

// plainChoices is every function that says its question is a plain choice
// (question.Question.Choice), and why no answer to it changes anything alone.
var plainChoices = map[string]string{
	"internal/core/ahoy/setup_question.go: valueQuestion":          "a value of the setup; one that decides later by itself is an approval",
	"internal/core/question/safe.go: Safe":                         "copies what the question says",
	"internal/core/source/add.go: ClassQuestion":                   "which shelf an item is filed on",
	"internal/surface/cli/ahoy_connect_limit.go: terminalAskLimit": "an amount the person types, or keeps, or leaves at the default; no answer switches anything on",
	"internal/surface/cli/ahoy_connect_wizard.go: chooseDefault":   "a value of the setup; the key step is an approval",
	"internal/surface/cli/written_interview.go: drawnAnswerer":     "an interview's answer, which is recorded and changes nothing",
}

// readsTerminal are the calls that read a typed answer, or put a terminal in a
// mode to read keys; readsDocument those that read input to its end or a
// length. Both are judged in the front door, where a reader is a person's input
// or a pipe. terminalSource are the names of the terminal itself, judged
// everywhere else, where a reader is a file or a service's answer.
var (
	readsTerminal = map[string]bool{"NewReader": true, "NewReaderSize": true, "NewScanner": true, "ReadString": true, "ReadBytes": true,
		"ReadLine": true, "ReadRune": true, "Read": true, "StartRaw": true, "StartKeys": true, "ReadHiddenBack": true}
	readsDocument  = map[string]bool{"ReadAll": true, "ReadFull": true, "ReadAtLeast": true}
	terminalSource = map[string]bool{"Stdin": true, "InOrStdin": true, "StartRaw": true, "StartKeys": true, "ReadHiddenBack": true}
)

var yesNoPrompt = regexp.MustCompile(`\((?i:y/n)\)|\[(?i:y/n)\]`)

// frontDoor is the folder of the package that asks and everything under it.
const frontDoor = "internal/surface/cli"

// siteDecl is one top-level declaration of the module's sources.
type siteDecl struct {
	dir, name string // its folder, and "file: function"
	fn        string // the function, or a variable's first name
	method    bool
	pkgs      map[string]string // each import's name, and its folder or path
	declared  map[string]bool   // the front door's methods
	node      ast.Node
}

// siteDecls is every declaration under internal/ and cmd/, tests left out.
func siteDecls(t *testing.T, root string) []siteDecl {
	t.Helper()
	var out []siteDecl
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "testdata" {
				return fs.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, file)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			pkgs := map[string]string{}
			for _, im := range f.Imports {
				at := strings.Trim(im.Path.Value, `"`)
				name := path.Base(at)
				if im.Name != nil {
					name = im.Name.Name
				}
				pkgs[name] = strings.TrimPrefix(at, "github.com/intentdriven/abcd/")
			}
			add := func(fn string, method bool, n ast.Node) {
				out = append(out, siteDecl{dir: path.Dir(rel), name: rel + ": " + fn, fn: fn, method: method, pkgs: pkgs, node: n})
			}
			for _, decl := range f.Decls {
				switch decl := decl.(type) {
				case *ast.FuncDecl:
					add(decl.Name.Name, decl.Recv != nil, decl)
				case *ast.GenDecl:
					for _, sp := range decl.Specs {
						if v, ok := sp.(*ast.ValueSpec); ok {
							add(v.Names[0].Name, false, v)
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// called is the function a call names: its package's folder or import path
// ("" for one of the caller's own package or a method), its name, and whether
// it is called on a value.
func (d siteDecl) called(c *ast.CallExpr) (pkg, name string, method bool) {
	switch fun := c.Fun.(type) {
	case *ast.Ident:
		return d.dir, fun.Name, false
	case *ast.SelectorExpr:
		if x, ok := fun.X.(*ast.Ident); ok && d.pkgs[x.Name] != "" {
			return d.pkgs[x.Name], fun.Sel.Name, false
		}
		return "", fun.Sel.Name, true
	}
	return "", "", false
}

// foundSites is what a walk of the sources finds, each a set of siteDecl names.
type foundSites struct{ confirms, reads, piped, callers, handed, choices map[string]bool }

// findSites walks decls for the calls the lists above hold; listed is the
// functions whose callers are found.
func findSites(decls []siteDecl, listed map[string]string) foundSites {
	f := foundSites{map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
	var targets []siteDecl
	for _, d := range decls {
		if listed[d.name] != "" {
			targets = append(targets, d)
		}
	}
	methods := map[string]bool{}
	for _, d := range decls {
		if d.method && strings.HasPrefix(d.dir, frontDoor) {
			methods[d.fn] = true
		}
	}
	for _, d := range decls {
		d.declared = methods
		front := d.dir == frontDoor || strings.HasPrefix(d.dir, frontDoor+"/")
		if front && d.handsInput() {
			f.handed[d.name] = true
		}
		ast.Inspect(d.node, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING && (front && yesNoPrompt.MatchString(n.Value)) {
					f.confirms[d.name] = true
				}
				if n.Kind == token.STRING && strings.Contains(n.Value, "/dev/tty") {
					f.reads[d.name] = true
				}
			case *ast.SelectorExpr:
				if x, ok := n.X.(*ast.Ident); !front && ok && d.pkgs[x.Name] == "os" && n.Sel.Name == "Stdin" {
					f.reads[d.name] = true
				}
			case *ast.KeyValueExpr:
				if k, ok := n.Key.(*ast.Ident); ok && k.Name == "Choice" && !isFalse(n.Value) {
					f.choices[d.name] = true
				}
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					if sel, ok := l.(*ast.SelectorExpr); ok && sel.Sel.Name == "Choice" && !(i < len(n.Rhs) && isFalse(n.Rhs[i])) {
						f.choices[d.name] = true
					}
				}
			case *ast.CallExpr:
				pkg, call, method := d.called(n)
				for _, c := range targets {
					if c.fn == call && c.name != d.name && c.method == method &&
						(pkg == c.dir || method && (d.dir == c.dir || ast.IsExported(call) && slices.Contains(slices.Collect(maps.Values(d.pkgs)), c.dir))) {
						f.callers[d.name] = true
					}
				}
				switch {
				case call == "NewLines", call == "ConfirmKey":
					f.confirms[d.name] = true
				case !front:
					if terminalSource[call] && pkg != d.dir {
						f.reads[d.name] = true
					}
				case pkg == "strings", pkg == "bytes", call == "Read" && (!method || len(n.Args) != 1):
					// No input: a string's reader, a Read that fills no buffer.
				case readsTerminal[call], pkg == "fmt" && strings.Contains(strings.ToLower(call), "scan"):
					f.reads[d.name] = true
				case readsDocument[call]:
					f.piped[d.name] = true
				}
			}
			return true
		})
	}
	return f
}

// handsInput reports whether d hands its input on: passes it, alone or in a
// struct, to a function outside the front door or to a method the front door
// does not declare, or sets it on a field. Its input is InOrStdin, os.Stdin, a
// parameter of a reader's or a file's type, and a name given one of those.
// What only wraps the input or reads it here (readsTerminal, readsDocument),
// package term included, hands nothing on.
func (d siteDecl) handsInput() bool {
	names := map[string]bool{}
	var isInput func(e ast.Node) bool
	isInput = func(e ast.Node) bool {
		found := false
		ast.Inspect(e, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				// What a call answers is input only where the call is the input
				// or a limit or a buffer round it.
				pkg, call, _ := d.called(n)
				found = found || call == "InOrStdin"
				return (pkg == "io" || pkg == "bufio") && !readsDocument[call]
			case *ast.FuncLit:
				return false
			case *ast.SelectorExpr:
				x, ok := n.X.(*ast.Ident)
				found = found || ok && d.pkgs[x.Name] == "os" && n.Sel.Name == "Stdin"
				return false
			case *ast.KeyValueExpr:
				found = found || isInput(n.Value)
				return false
			case *ast.Ident:
				found = found || names[n.Name]
			}
			return !found
		})
		return found
	}
	hands := false
	ast.Inspect(d.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncType:
			for _, p := range n.Params.List {
				typ := types.ExprString(p.Type)
				for _, name := range p.Names {
					if typ == "io.Reader" || typ == "*os.File" {
						names[name.Name] = true
					}
				}
			}
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				if i >= len(n.Rhs) || !isInput(n.Rhs[i]) {
					continue
				}
				switch l := l.(type) {
				case *ast.Ident:
					names[l.Name] = true
				case *ast.SelectorExpr:
					hands = true
				}
			}
		case *ast.CallExpr:
			pkg, call, method := d.called(n)
			switch {
			case pkg == d.dir, strings.HasPrefix(pkg, frontDoor), pkg == "io", pkg == "bufio", pkg == "fmt", pkg == "internal/term":
				return true
			case method && d.declared[call]:
				return true
			}
			for _, a := range n.Args {
				hands = hands || isInput(a)
			}
		}
		return true
	})
	return hands
}

func isFalse(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "false"
}

// TestEveryTerminalReadIsListed finds, in the sources of internal/ and cmd/,
// every function that asks a yes or no, reads the terminal itself, calls one
// that does, reads a document from standard input, hands its input to another
// package, or calls its question a plain choice, and holds each to the lists
// above: a confirm that skips package ask fails here.
func TestEveryTerminalReadIsListed(t *testing.T) {
	listed := maps.Clone(terminalReads)
	maps.Copy(listed, plainLists)
	f := findSites(siteDecls(t, moduleRoot(t)), listed)
	for _, name := range confirmFuncs {
		delete(f.callers, name)
	}
	for _, c := range []struct {
		what  string
		found map[string]bool
		list  map[string]string
	}{
		{"terminalReads", f.reads, terminalReads},
		{"terminalCallers", f.callers, terminalCallers},
		{"pipedReads", f.piped, pipedReads},
		{"handedInputs", f.handed, handedInputs},
		{"plainChoices", f.choices, plainChoices},
	} {
		for _, name := range slices.Sorted(maps.Keys(c.found)) {
			if c.list[name] == "" {
				t.Errorf("%s is not in %s: ask through package ask, or say there why it is no confirm", name, c.what)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(c.list)) {
			if !c.found[name] {
				t.Errorf("%s is in %s and does nothing of the kind", name, c.what)
			}
		}
	}
	got := slices.Sorted(maps.Keys(f.confirms))
	if !slices.Equal(got, confirmFuncs) {
		t.Errorf("the functions that ask a yes or no are\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(confirmFuncs, "\n  "))
	}
}
