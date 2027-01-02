package cli

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// terminalWritersBaseline holds the writers outside the enforced set that
// already print a termsafe value straight to a stream, keyed by file and
// enclosing function with how many such calls each makes. It only shrinks.
const terminalWritersBaseline = "testdata/terminal-writers-baseline.txt"

// terminalWritersNamed are the writers held to the summary's promise beside
// the writers of the commands a summary names: every verb's refusal lines
// (run, writeRefusal), the prompt hook's status lines (routerStatus), and
// the launch dry run's cut, deep smoke and parity listings.
var terminalWritersNamed = []string{
	"cli.go run",
	"cli.go writeRefusal",
	"identity.go renderIdentity",
	"launch_deep.go renderDeepSmoke",
	"launch_deep.go renderParity",
	"ship.go renderCut",
	"ship.go renderEntries",
	"ship.go renderPageSet",
	"status.go routerStatus",
}

// terminalWriterFileSets are the files every function of which is held to
// the summary's promise: each summary file, the bare group states and the
// record view.
var terminalWriterFileSets = []string{"*_summary.go", "barestate.go", "record_open.go"}

// terminalWriterKeyEnforcedByFile reports whether key, "file.go func", is in
// a file of terminalWriterFileSets.
func terminalWriterKeyEnforcedByFile(key string) bool {
	file, _, _ := strings.Cut(key, " ")
	for _, set := range terminalWriterFileSets {
		if ok, _ := filepath.Match(set, file); ok {
			return true
		}
	}
	return false
}

// terminalWriterArgsAllowed are the arguments an enforced writer may print
// that are neither a literal nor prepared text, keyed "file.go func: expr",
// each with the reason it holds no text from a record or a remote. A name
// read in an entry is checked further: every value the function assigns,
// adds or appends to it must be a literal, a field, or allowed here too. A
// local name the function builds itself needs no entry: it is judged by
// those values alone.
var terminalWriterArgsAllowed = map[string]string{
	"banlist.go newBanlistAddCommand: plural(res.Entries)":                                              "the ending of abcd's own noun, picked by a count",
	"banlist.go newBanlistAddCommand: res.Entries":                                                      "a count",
	"build.go newImplementStatusCommand: e.At.Format(\"2006-01-02T15:04:05Z\")":                         "a time abcd formats",
	"build.go newImplementStatusCommand: noteLine(n)":                                                   "a note on this machine's own configuration roots, printed only through noteLine",
	"build.go newImplementStatusCommand: st.NextEligibleAt.UTC().Format(\"2006-01-02T15:04:05Z07:00\")": "a time abcd formats",
	"build.go renderFallbacks: c.Total":                                                                 "a count",
	"build.go renderLaneLine: l.SpecStep":                                                               "a step number",
	"build.go renderLaneLine: r.Round":                                                                  "a round number",
	"build.go renderSlots: st.Ceiling()":                                                                "a count",
	"build.go renderSlots: st.SlotsInUse()":                                                             "a count",
	"capture_owed.go runOwedList: out.More":                                                             "a count",
	"capture_owed.go runOwedList: out.PrivateCount":                                                     "a count",
	"lint_docs_summary.go renderDocsLintRows: f.Line":                                                   "a line number",
	"lint_docs_summary.go renderDocsLintRows: res.Blockers":                                             "a count",
	"drain_summary.go renderDrainShow: l":                                                               "a line summary.Render drew",
	"drain_drive_yours.go driveYoursIn: termsafe.Sanitize(fsutil.RedactHome(err.Error()))":              "an error abcd composes reading its own untracked yours file, home redacted and sanitised",
	"drain_drive_yours.go driveYoursIn: noteLine(\"yours list: \" + n)":                                 "a note readDriveYours composes in abcd's own words, drawn by noteLine",
	"drain_drive_yours.go renderDriveYours: f.Mask(y.Log)":                                              "the drive log's path, checked against abcd's own log name and masked by the drive screen's frame",
	"drain_drive_yours.go renderDriveYours: f.Mask(e.Command)":                                          "a command abcd composes from a route and target when the yours list is read, masked by the drive screen's frame",
	"homestop.go layHomeIgnore: abcdhome.Display()":                                                     "this machine's abcd home, as abcd names it",
	"homestop.go layHomeIgnore: homeignore.IgnoreName":                                                  "a constant file name",
	"homestop.go renderHomeStop: stop.Line":                                                             "abcd's own words on this machine's abcd home",
	"homestop.go renderHomeStop: stop.Short":                                                            "abcd's own words on this machine's abcd home",
	"identity.go renderBlockFields: max(width, len(name)+1)":                                            "a column width",
	"identity.go renderIdentity: rep.Drifted()":                                                         "a count",
	"identity.go renderProposal: p.Report.Drifted()":                                                    "a count",
	"identity.go renderProposal: proposalLines(w, d.Unified)":                                           "a unified diff of the repository's own files, kept line for line and byte for byte so the patch still applies; termsafe makes each line terminal-safe, and a line that draws as two blank cells or more and then the Run line's word (summary.OpensAsRunLine) is quoted past its leading spaces, so no line opens as the Run line does. A line longer than the window is not cut: a row a terminal wraps it into can open with blanks",
	"implement_outage.go renderOutage: o.Failures()":                                                    "a count",
	"launch_deep.go renderDeepSmoke: d.Checked":                                                         "a count",
	"launch_deep.go renderParity: p.Added":                                                              "a count",
	"launch_deep.go renderParity: p.Changed":                                                            "a count",
	"launch_deep.go renderParity: p.Removed":                                                            "a count",
	"launch_deep.go renderParity: p.Unchanged":                                                          "a count",
	"launch_receipts.go renderReceiptCarry: release.CommitPlace":                                        "a constant sentence of abcd's own on where a release commits",
	"launch_reland.go relandList: p.Number":                                                             "a pull request number",
	"launch_summary.go renderLaunchList: rep.Scan.HardFails":                                            "a count",
	"launch_summary.go renderLaunchList: rep.WouldPublish":                                              "a yes or no",
	"match.go resolveMatch: noteLine(n)":                                                                "a note on this machine's own configuration roots, printed only through noteLine",
	"match.go renderMatch: m.Score":                                                                     "a score",
	"match.go renderMatch: o.Compared":                                                                  "a count",
	"match.go renderMatch: o.Threshold":                                                                 "a threshold",
	"next_steps.go writeDocument: doc":                                                                  "a JSON document for --json, never text drawn for the terminal",
	"next_steps.go writeDocument: ruled":                                                                "that same JSON document, with the constant of embargo_rule.go joined to it as one encoded member or nothing added",
	"peers.go renderReservations: ageText(*out.View.AgeSeconds)":                                        "an age abcd words from a count of seconds",
	"peers.go renderReservations: c.Elsewhere":                                                          "a count",
	"peers.go renderReservations: c.Limit":                                                              "a count",
	"peers.go renderReservations: c.Live":                                                               "a count",
	"peers.go renderReservations: c.ThisCopy":                                                           "a count",
	"peers.go renderReservations: h.More":                                                               "a count",
	"peers.go renderReservations: out.LiveByHolder[n]":                                                  "a count",
	"peers.go renderReservations: s.Live":                                                               "a count",
	"peers.go renderWorktreePeers: countOf(out.IDs, \"record\")":                                        "a count and abcd's own noun",
	"peers.go renderWorktreePeers: countOf(out.Live, \"live peer\")":                                    "a count and abcd's own noun",
	"peers.go renderWorktreePeers: skippedNote(out.Skipped)":                                            "counts and abcd's own skip reasons",
	"peers_summary.go renderPeersShow: l":                                                               "a line summary.Render drew",
	"pin.go renderPin: launch.CatalogFile":                                                              "a constant path",
	"pin.go renderPin: res.Bytes":                                                                       "a count",
	"report.go newInboxCommand: p.Redacted":                                                             "a count",
	"rules_prompt.go renderRulesPrompt: n.Rank":                                                         "a rank",
	"rules_prompt.go renderRulesPrompt: n.Score":                                                        "a score",
	"rules_prompt.go renderRulesPrompt: p.Rank":                                                         "a rank",
	"rules_prompt.go renderRulesPrompt: p.Score":                                                        "a score",
	"rules_prompt.go renderTermScores: ts.Contribution":                                                 "a score",
	"ship.go renderCut: m.Line":                                                                         "a line number",
	"ship.go renderCut: strings.Repeat(\" \", len(line)-len(text))":                                     "blanks the render lays as a refusal line's own indent",
	"ship.go renderCut: verb":                                                                           "the command's own name, from its caller",
	"ship.go renderEntries: label":                                                                      "abcd's own word, from its caller",
	"ship.go renderPageSet: release.PageFile":                                                           "a constant path",
	"summary_frame.go writeSummary: l":                                                                  "a line summary.Render drew",
	"sweep_summary.go renderSweepShow: l":                                                               "a line summary.Render or shortRows drew",
	"version.go renderVersion: termsafe.SanitizeLine(out.Check.NextStep)":                               "abcd's own words on how this machine's install takes an update (update.NextStep), a path on this machine at most, masked as one line; a field would quote the step, which opens with the Run line's word",
	"version.go renderVersion: copies.LevelCommand":                                                     "a constant command",
	// update's plain output keeps its own short form (update_style.go,
	// iss-2612041752017561): its margins are constant blanks, its marks
	// abcd's own glyphs, and every value from outside is a field before it
	// is painted. Outside text that can carry blanks or the Run line's word
	// (a refusal's detail, the host's error) is drawn whole on its line,
	// never wrapped at a word by updateSub.
	"update.go newUpdateCommand: updateMargin":                                                                                         "the constant blanks of update's margin",
	"update.go newUpdateCommand: st.bold(wholeField(wf, installedVersion(rep)))":                                                       "a field painted bold",
	"update.go newUpdateCommand: st.bold(wholeField(wf, tag))":                                                                         "a field painted bold",
	"update.go renderUpdateResult: updateMargin":                                                                                       "the constant blanks of update's margin",
	"update.go renderUpdateResult: updateIndent":                                                                                       "the constant blanks of update's indent",
	"update.go renderUpdateResult: st.green(\"✓\")":                                                                                    "a mark abcd paints",
	"update.go renderUpdateResult: st.red(\"✗\")":                                                                                      "a mark abcd paints",
	"update.go renderUpdateResult: st.bold(wholeField(wf, rep.NewVersion))":                                                            "a field painted bold",
	"update.go renderUpdateResult: st.bold(wholeField(wf, rep.Tag))":                                                                   "a field painted bold",
	"update.go renderUpdateResult: st.bold(termsafe.SanitizeLine(rep.Refusal.Shape))":                                                  "abcd's own name for the refusal's shape: a fixed word or an install kind abcd classifies",
	"update.go renderUpdateResult: st.grey(wholeField(wf, rep.Refusal.Detail))":                                                        "a field painted grey, drawn whole on its line",
	"update.go renderUpdateResult: st.grey(\"ignored from the environment: \" + wholeField(wf, strings.Join(rep.EnvIgnored, \", \")))": "abcd's own words and a field, painted grey",
	"update.go drawHold: updateMargin":                                                                                                 "the constant blanks of update's margin",
	"update.go drawHold: updateIndent":                                                                                                 "the constant blanks of update's indent",
	"update.go drawHold: st.amber(\"…\")":                                                                                              "a mark abcd paints",
	"update.go drawHold: st.bold(wholeField(wf, h.Summary))":                                                                           "a field painted bold",
	"update.go drawHold: st.grey(wholeField(wf, h.Detail))":                                                                            "a field painted grey, drawn whole on its line",
	"update.go runUpdateCheck: updateMargin":                                                                                           "the constant blanks of update's margin",
	"update.go runUpdateCheck: st.green(\"✓\")":                                                                                        "a mark abcd paints",
	"update.go runUpdateCheck: st.red(\"✗\")":                                                                                          "a mark abcd paints",
	"update.go runUpdateCheck: st.amber(\"↑\")":                                                                                        "a mark abcd paints",
	"update.go runUpdateCheck: st.bold(res.Latest)":                                                                                    "a release tag runReleaseCheck holds to the release-tag shape, painted bold",
	"update.go runUpdateCheck: st.bold(termsafe.Sanitize(v.Version))":                                                                  "this binary's own version stamp, painted bold",
	"update.go runUpdateCheck: cmd.OutOrStdout()":                                                                                      "the stream itself, which summaryFrame reads for its width",
	"update.go runUpdateCheck: updateIndent":                                                                                           "the constant blanks of update's indent",
	"update.go runUpdateCheck: st.grey(wholeField(summaryFrame(w, false), res.looked))":                                                "a field painted grey, drawn whole on its line: that the release still waits, or the hold's summary",
	"update_level.go applyLevel: updateMargin":                                                                                         "the constant blanks of update's margin",
	"update_level.go applyLevel: termsafe.Sanitize(s.Command())":                                                                       "the host command abcd composes from the host's help to level one plugin copy (copies.Step), named whole as it runs",
	"update_level.go levelForUpdate: updateMargin":                                                                                     "the constant blanks of update's margin",
	"update_level.go levelForUpdate: st.grey(termsafe.Sanitize(r))":                                                                    "the host's marketplace refresh abcd composes for one plugin copy's marketplace (copies.Step), named whole before the question",
	"update_level.go levelForUpdate: st.grey(termsafe.Sanitize(c))":                                                                    "the host command abcd composes from the host's help to level one plugin copy (copies.Step), named whole before the question",
	"update_level.go levelForUpdate: strings.Replace(q, bold, st.bold(bold), 1)":                                                       "abcd's own question (levelQuestion), the release tag in it held to the release-tag shape and painted bold",
	"update_level.go drawUpdateCopies: updateMargin":                                                                                   "the constant blanks of update's margin",
	"update_level.go drawUpdateCopies: updateIndent":                                                                                   "the constant blanks of update's indent",
	"update_level.go drawUpdateCopies: st.green(\"✓\")":                                                                                "a mark abcd paints",
	"update_level.go drawUpdateCopies: st.red(\"✗\")":                                                                                  "a mark abcd paints",
	"update_level.go drawUpdateCopies: st.amber(\"↑\")":                                                                                "a mark abcd paints",
	"update_level.go drawUpdateCopies: st.amber(\"!\")":                                                                                "a mark abcd paints",
	"update_level.go drawUpdateCopies: termsafe.Sanitize(s.Scope)":                                                                     "a plugin copy's scope, a word package copies classifies",
	"update_level.go drawUpdateCopies: st.bold(wholeField(wf, lv.Version))":                                                            "a field painted bold",
	"update_level.go drawUpdateCopies: st.bold(still)":                                                                                 "a field painted bold",
	"update_level.go drawUpdateCopies: st.bold(wholeField(wf, s.From))":                                                                "a field painted bold",
	"update_level.go drawUpdateCopies: st.grey(whyField)":                                                                              "a field painted grey, drawn whole on its line",
	"update_level.go drawUpdateCopies: summaryFrame(w, false)":                                                                         "the frame its fields are prepared in; no text",
	"update_level.go levelForUpdate: s.Command()":                                                                                      "the host command abcd composes from the host's help to level one plugin copy (copies.Step)",
	"update_level.go levelForUpdate: s.RefreshCommand()":                                                                               "the host's marketplace refresh abcd composes for one plugin copy's marketplace (copies.Step)",
	"update.go newUpdateCommand: summaryFrame(cmd.ErrOrStderr(), false)":                                                               "the frame its fields are prepared in; no text",
	"update.go renderUpdateResult: summaryFrame(w, false)":                                                                             "the frame its fields are prepared in; no text",
	"update_style.go startUpdateHead: updateMargin":                                                                                    "the constant blanks of update's margin",
	"update_style.go startUpdateHead: st.grey(checking)":                                                                               "abcd's own checking line, a literal from its caller",
	"update_style.go writeUpdateTitle: updateMargin":                                                                                   "the constant blanks of update's margin",
	"update_style.go writeUpdateTitle: s.grey(mode)":                                                                                   "the mode word, a literal from its caller",
	"update_style.go updateLabelled: updateIndent":                                                                                     "the constant blanks of update's indent",
	"update_style.go updateLabelled: s.grey(fmt.Sprintf(\"%-10s%s\", label, wholeField(summaryFrame(w, false), value)))":               "a label abcd names and a field, painted grey",
	"update_style.go updatePlain: updateMargin":                                                                                        "the constant blanks of update's margin",
	"update_style.go updatePlain: l":                                                                                                   "a line of abcd's own closing words (a refusal's remedy, the check's next step), masked as one line and wrapped at a space outside a code span; a field would quote a step that opens with the Run line's word",
	"update_style.go updateSub: updateIndent":                                                                                          "the constant blanks of update's indent",
	"update_style.go updateSub: s.grey(l)":                                                                                             "a line of abcd's own words wrapped at a space, its values (a version, a path, the release source) sanitised by its callers; outside text that can carry blanks or the Run line's word is drawn whole as a field instead",
}

// terminalWriterTypes are the parameter types that carry a stream: a
// command carries its own (OutOrStdout, ErrOrStderr).
var terminalWriterTypes = map[string]bool{
	"*cobra.Command": true, "io.Writer": true, "*bufio.Writer": true, "*os.File": true, "lineSafe": true, "*tabwriter.Writer": true,
	"*lockedWriter": true, "*nextStepsWriter": true, "*wroteWriter": true, "http.ResponseWriter": true,
}

// writerCallName is the package (or receiver) and name of a call.
func writerCallName(c *ast.CallExpr) (string, string) {
	switch fun := c.Fun.(type) {
	case *ast.SelectorExpr:
		if id, ok := fun.X.(*ast.Ident); ok {
			return id.Name, fun.Sel.Name
		}
		return "?", fun.Sel.Name
	case *ast.Ident:
		return "", fun.Name
	}
	return "?", "?"
}

// writtenArgs is the arguments c writes to a stream when c is a write call:
// fmt.Fprint* (past the writer), fmt.Print*, io.WriteString (past the
// writer), and a Print, Println, Printf, PrintErr, PrintErrln, PrintErrf,
// Write, WriteString, WriteRune or WriteByte method (a command's, a
// writer's, a bufio or strings writer's), and the prompt package ask writes
// for its Ask, Confirm and ConfirmKey, their last argument.
func writtenArgs(c *ast.CallExpr) []ast.Expr {
	x, n := writerCallName(c)
	switch {
	case x == "fmt" && strings.HasPrefix(n, "Fprint"), x == "io" && n == "WriteString":
		if len(c.Args) > 0 {
			return c.Args[1:]
		}
	case x == "fmt" && strings.HasPrefix(n, "Print"):
		return c.Args
	case x != "fmt" && x != "":
		switch n {
		case "Ask", "Confirm", "ConfirmKey":
			if len(c.Args) > 1 {
				return c.Args[len(c.Args)-1:]
			}
		case "Print", "Println", "Printf", "PrintErr", "PrintErrln", "PrintErrf", "Write", "WriteString", "WriteRune", "WriteByte":
			return c.Args
		}
	}
	return nil
}

// writtenParts walks e into the parts a write prints: through parentheses,
// binary expressions, a byte-slice conversion and the arguments of a
// fmt.Sprint* call, stopping at a field (wholeField, wholeLines,
// summary.Field) or at text summary.AtMargin prepared.
func writtenParts(e ast.Expr, visit func(ast.Expr)) {
	switch v := e.(type) {
	case *ast.ParenExpr:
		writtenParts(v.X, visit)
		return
	case *ast.BinaryExpr:
		writtenParts(v.X, visit)
		writtenParts(v.Y, visit)
		return
	case *ast.CallExpr:
		x, n := writerCallName(v)
		if x == "summary" && (n == "Field" || n == "AtMargin") || x == "" && (n == "wholeField" || n == "wholeLines") {
			return
		}
		if x == "fmt" && strings.HasPrefix(n, "Sprint") {
			for _, a := range v.Args {
				writtenParts(a, visit)
			}
			return
		}
		if _, ok := v.Fun.(*ast.ArrayType); ok && len(v.Args) == 1 {
			writtenParts(v.Args[0], visit)
			return
		}
	}
	visit(e)
}

// plainPart reports whether e, one part a write prints, holds no text:
// a literal, a length, or a new empty slice or map.
func plainPart(e ast.Expr) bool {
	switch v := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.CallExpr:
		x, n := writerCallName(v)
		return x == "" && (n == "len" || n == "cap" || n == "make")
	}
	return false
}

// terminalWriterFunc is one function of package cli as the audit reads it.
type terminalWriterFunc struct {
	// parts are the parts its write calls print that are not plain.
	parts []ast.Expr
	// termsafe is how many of its write calls print a termsafe value.
	termsafe int
	// assigned is, per local name, each value assigned, added or appended
	// to it, or to one of its elements.
	assigned map[string][]ast.Expr
	// bound are the names that take a value from outside the function's
	// own assignments: its parameters, a function literal's, and the
	// variables of a range.
	bound map[string]bool
	// calls are the functions of the package it passes a stream to, or
	// passes by name beside a stream.
	calls map[string]bool
}

// terminalWriterScan is package cli's own files read once.
type terminalWriterScan struct {
	fset  *token.FileSet
	funcs map[string]*terminalWriterFunc
	files []string
}

func (sc terminalWriterScan) text(t *testing.T, e ast.Node) string {
	t.Helper()
	var b strings.Builder
	if err := printer.Fprint(&b, sc.fset, e); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func scanTerminalWriters(t *testing.T) terminalWriterScan {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	sc := terminalWriterScan{fset: token.NewFileSet(), funcs: map[string]*terminalWriterFunc{}}
	type body struct {
		key  string
		node ast.Node
		typ  *ast.FuncType
	}
	var bodies []body
	byName := map[string]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		sc.files = append(sc.files, f)
		af, err := parser.ParseFile(sc.fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range af.Decls {
			switch v := d.(type) {
			case *ast.FuncDecl:
				fn := v.Name.Name
				if v.Recv != nil && len(v.Recv.List) > 0 {
					fn = strings.TrimPrefix(sc.text(t, v.Recv.List[0].Type), "*") + "." + fn
				} else {
					byName[fn] = f + " " + fn
				}
				bodies = append(bodies, body{f + " " + fn, v, v.Type})
			case *ast.GenDecl:
				for _, s := range v.Specs {
					vs, ok := s.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, n := range vs.Names {
						if i < len(vs.Values) {
							if fl, ok := vs.Values[i].(*ast.FuncLit); ok {
								byName[n.Name] = f + " " + n.Name
								bodies = append(bodies, body{f + " " + n.Name, fl, fl.Type})
							}
						}
					}
				}
			}
		}
	}
	for _, b := range bodies {
		fn := &terminalWriterFunc{assigned: map[string][]ast.Expr{}, bound: map[string]bool{}, calls: map[string]bool{}}
		sc.funcs[b.key] = fn
		writers, locals, aliases := map[string]bool{}, map[string]bool{}, map[string]string{}
		params := func(ft *ast.FuncType) {
			for _, p := range ft.Params.List {
				for _, n := range p.Names {
					locals[n.Name] = true
					fn.bound[n.Name] = true
					if terminalWriterTypes[sc.text(t, p.Type)] {
						writers[n.Name] = true
					}
				}
			}
		}
		params(b.typ)
		var stream func(e ast.Expr) bool
		stream = func(e ast.Expr) bool {
			switch v := e.(type) {
			case *ast.Ident:
				return writers[v.Name]
			case *ast.ParenExpr:
				return stream(v.X)
			case *ast.UnaryExpr:
				return stream(v.X)
			case *ast.SelectorExpr:
				x, ok := v.X.(*ast.Ident)
				return ok && x.Name == "os" && (v.Sel.Name == "Stdout" || v.Sel.Name == "Stderr")
			case *ast.CompositeLit:
				for _, el := range v.Elts {
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						el = kv.Value
					}
					if stream(el) {
						return true
					}
				}
			case *ast.CallExpr:
				_, n := writerCallName(v)
				switch {
				case n == "OutOrStdout", n == "ErrOrStderr", n == "OutOrStderr":
					return true
				case strings.HasSuffix(n, "Writer"):
					for _, a := range v.Args {
						if stream(a) {
							return true
						}
					}
				}
			}
			return false
		}
		ast.Inspect(b.node, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.FuncLit:
				params(v.Type)
			case *ast.AssignStmt:
				for i, l := range v.Lhs {
					if ix, ok := l.(*ast.IndexExpr); ok {
						if id, ok := ix.X.(*ast.Ident); ok && len(v.Lhs) == len(v.Rhs) {
							fn.assigned[id.Name] = append(fn.assigned[id.Name], v.Rhs[i])
						}
						continue
					}
					id, ok := l.(*ast.Ident)
					if !ok {
						continue
					}
					if v.Tok == token.DEFINE {
						locals[id.Name] = true
					}
					if i >= len(v.Rhs) || len(v.Lhs) != len(v.Rhs) {
						continue
					}
					fn.assigned[id.Name] = append(fn.assigned[id.Name], v.Rhs[i])
					if stream(v.Rhs[i]) {
						writers[id.Name] = true
					}
					if r, ok := v.Rhs[i].(*ast.Ident); ok && byName[r.Name] != "" && !locals[r.Name] {
						aliases[id.Name] = byName[r.Name]
					}
				}
			case *ast.ValueSpec:
				for i, id := range v.Names {
					locals[id.Name] = true
					if i < len(v.Values) {
						fn.assigned[id.Name] = append(fn.assigned[id.Name], v.Values[i])
						if stream(v.Values[i]) {
							writers[id.Name] = true
						}
					}
				}
			case *ast.RangeStmt:
				for _, e := range []ast.Expr{v.Key, v.Value} {
					if id, ok := e.(*ast.Ident); ok {
						locals[id.Name] = true
						fn.bound[id.Name] = true
					}
				}
			}
			return true
		})
		ast.Inspect(b.node, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			passes := false
			for _, a := range c.Args {
				passes = passes || stream(a)
			}
			if passes {
				if id, ok := c.Fun.(*ast.Ident); ok {
					switch {
					case aliases[id.Name] != "":
						fn.calls[aliases[id.Name]] = true
					case byName[id.Name] != "" && !locals[id.Name]:
						fn.calls[byName[id.Name]] = true
					}
				}
				for _, a := range c.Args {
					if id, ok := a.(*ast.Ident); ok && byName[id.Name] != "" && !locals[id.Name] {
						fn.calls[byName[id.Name]] = true
					}
				}
			}
			viaTermsafe := false
			for _, a := range writtenArgs(c) {
				writtenParts(a, func(e ast.Expr) {
					if call, ok := e.(*ast.CallExpr); ok {
						if x, _ := writerCallName(call); x == "termsafe" {
							viaTermsafe = true
						}
					}
					if !plainPart(e) {
						fn.parts = append(fn.parts, e)
					}
				})
			}
			if viaTermsafe {
				fn.termsafe++
			}
			return true
		})
	}
	return sc
}

// reaches reports whether from passes its stream to to, directly or through
// the functions it passes its stream to.
func (sc terminalWriterScan) reaches(from, to string) bool {
	seen := map[string]bool{from: true}
	queue := []string{from}
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		if k == to {
			return true
		}
		if f := sc.funcs[k]; f != nil {
			for c := range f.calls {
				if !seen[c] {
					seen[c] = true
					queue = append(queue, c)
				}
			}
		}
	}
	return false
}

// enforced is every function held to the summary's promise, each with the
// function that reached it ("" for a root): the roots, and every function
// an enforced one passes its stream to, or passes by name beside it.
func (sc terminalWriterScan) enforced(roots []string) map[string]string {
	out := map[string]string{}
	var queue []string
	for k := range sc.funcs {
		if terminalWriterKeyEnforcedByFile(k) {
			out[k] = ""
			queue = append(queue, k)
		}
	}
	for _, k := range roots {
		if _, ok := sc.funcs[k]; ok {
			if _, seen := out[k]; !seen {
				out[k] = ""
				queue = append(queue, k)
			}
		}
	}
	sort.Strings(queue)
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		var next []string
		for c := range sc.funcs[k].calls {
			if _, ok := out[c]; !ok {
				out[c] = k
				next = append(next, c)
			}
		}
		sort.Strings(next)
		queue = append(queue, next...)
	}
	return out
}

// terminalWriterRoots are the writers held to the summary's promise by name:
// terminalWritersNamed and the writer of every command a summary names.
func terminalWriterRoots() []string {
	roots := append([]string(nil), terminalWritersNamed...)
	for _, k := range terminalWriterCommands {
		roots = append(roots, k)
	}
	return roots
}

// TestTerminalWritersDrawWholeTextThroughTheSummary: the writers that carry
// or point to the summary's promise, and every function they pass their
// stream (or their command) to, print only literals, lengths, fields
// (wholeField, wholeLines, summary.Field), text summary.AtMargin prepared,
// and the parts terminalWriterArgsAllowed names with their reasons, each
// built only from such parts. Every other writer in package cli that prints
// a termsafe value straight to a stream is in the frozen baseline, so no new
// one is added, and the baseline names only writers that still do, as often
// as they do.
//
// The walk follows a call by a plain name only: a package function or a
// package-level function value, called with a stream or passed by name
// beside one. It does not follow a method call, a function value held in a
// map or a struct field, or a value a multiple assignment gives a name (s,
// err = f()); a writer reached only those ways is neither enforced nor
// counted in the baseline. The audit is a ratchet on what it reads, not a
// proof about every write.
func TestTerminalWritersDrawWholeTextThroughTheSummary(t *testing.T) {
	sc := scanTerminalWriters(t)
	roots := terminalWriterRoots()
	for _, k := range roots {
		if sc.funcs[k] == nil {
			t.Errorf("%s is named as a writer to hold to the summary's promise, but no such function exists", k)
		}
	}
	for _, set := range terminalWriterFileSets {
		found := false
		for _, f := range sc.files {
			if ok, _ := filepath.Match(set, f); ok {
				found = true
			}
		}
		if !found {
			t.Errorf("terminalWriterFileSets names %s, which matches no file of the package", set)
		}
	}
	enforced := sc.enforced(roots)
	var keys []string
	for k := range enforced {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	used := map[string]bool{}
	for _, k := range keys {
		fn := sc.funcs[k]
		via := ""
		if from := enforced[k]; from != "" {
			via = " (reached from " + from + ")"
		}
		checked := map[string]bool{}
		var check func(e ast.Expr, how string)
		check = func(e ast.Expr, how string) {
			if id := builtName(e); id != nil && !fn.bound[id.Name] && len(fn.assigned[id.Name]) > 0 {
				checkName(id.Name, fn, checked, check)
				return
			}
			part := sc.text(t, e)
			allowed := k + ": " + part
			if _, ok := terminalWriterArgsAllowed[allowed]; ok {
				used[allowed] = true
				namesIn(e, func(name string) { checkName(name, fn, checked, check) })
				return
			}
			t.Errorf("%s%s %s %s, which is neither a literal nor a field; write it through wholeField, or name it in terminalWriterArgsAllowed with its reason", k, via, how, part)
		}
		for _, e := range fn.parts {
			check(e, "prints")
		}
	}
	for k := range terminalWriterArgsAllowed {
		if !used[k] {
			t.Errorf("terminalWriterArgsAllowed names %s, which no enforced writer prints, or which is a name built only from literals and fields; delete it", k)
		}
	}
	baseline := readTerminalWritersBaseline(t)
	var all []string
	for k, fn := range sc.funcs {
		if fn.termsafe > 0 {
			all = append(all, k)
		}
	}
	for k := range baseline {
		if f := sc.funcs[k]; f == nil || f.termsafe == 0 {
			all = append(all, k)
		}
	}
	sort.Strings(all)
	for _, k := range all {
		got, want := 0, baseline[k]
		if f := sc.funcs[k]; f != nil {
			got = f.termsafe
		}
		_, isEnforced := enforced[k]
		switch {
		case isEnforced && want > 0:
			t.Errorf("%s holds to the summary's promise and cannot be in %s; delete its line", k, terminalWritersBaseline)
		case isEnforced:
			// Reported above, part by part.
		case got > want:
			t.Errorf("%s prints %d termsafe value(s) straight to a stream, %d more than %s allows; write the new one(s) through wholeField", k, got, got-want, terminalWritersBaseline)
		case got == 0 && want > 0:
			t.Errorf("%s no longer prints a termsafe value straight to a stream; delete its line in %s", k, terminalWritersBaseline)
		case got < want:
			t.Errorf("%s now prints %d termsafe value(s) straight to a stream, not %d; lower its line in %s to %d", k, got, want, terminalWritersBaseline, got)
		}
	}
}

// builtName is the local name e prints, when e is a name or the names of
// a list joined with a literal; nil otherwise. Such a name is judged by
// what the function assigns, adds and appends to it.
func builtName(e ast.Expr) *ast.Ident {
	switch v := e.(type) {
	case *ast.Ident:
		return v
	case *ast.CallExpr:
		if x, n := writerCallName(v); x == "strings" && n == "Join" && len(v.Args) == 2 {
			if _, ok := v.Args[1].(*ast.BasicLit); ok {
				id, _ := v.Args[0].(*ast.Ident)
				return id
			}
		}
	}
	return nil
}

// namesIn calls visit with each name e reads its text from: e itself, or
// an argument of a call in it, but not the struct a field is read from and
// not a name only measured by len or cap.
func namesIn(e ast.Expr, visit func(string)) {
	switch v := e.(type) {
	case *ast.Ident:
		visit(v.Name)
	case *ast.ParenExpr:
		namesIn(v.X, visit)
	case *ast.StarExpr:
		namesIn(v.X, visit)
	case *ast.UnaryExpr:
		namesIn(v.X, visit)
	case *ast.BinaryExpr:
		namesIn(v.X, visit)
		namesIn(v.Y, visit)
	case *ast.CallExpr:
		if x, n := writerCallName(v); x == "" && (n == "len" || n == "cap") {
			return
		}
		for _, a := range v.Args {
			namesIn(a, visit)
		}
	}
}

// checkName holds every value fn assigns, adds or appends to name to the
// same rule as a part it prints, once.
func checkName(name string, fn *terminalWriterFunc, checked map[string]bool, check func(ast.Expr, string)) {
	if checked[name] {
		return
	}
	checked[name] = true
	for _, rhs := range fn.assigned[name] {
		vals := []ast.Expr{rhs}
		if c, ok := rhs.(*ast.CallExpr); ok {
			if _, n := writerCallName(c); n == "append" && len(c.Args) > 0 {
				if id, ok := c.Args[0].(*ast.Ident); ok && id.Name == name {
					vals = c.Args[1:]
				}
			}
		}
		for i := 0; i < len(vals); i++ {
			v := vals[i]
			if cl, ok := v.(*ast.CompositeLit); ok {
				vals = append(vals, cl.Elts...)
				continue
			}
			writtenParts(v, func(e ast.Expr) {
				if !plainPart(e) {
					check(e, "builds "+name+" from")
				}
			})
		}
	}
}

func readTerminalWritersBaseline(t *testing.T) map[string]int {
	t.Helper()
	baseline := map[string]int{}
	f, err := os.Open(terminalWritersBaseline)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, " ")
		if i < 0 {
			t.Fatalf("%s: %q is not \"file.go func count\"", terminalWritersBaseline, line)
		}
		n, err := strconv.Atoi(line[i+1:])
		if err != nil {
			t.Fatalf("%s: %q is not \"file.go func count\"", terminalWritersBaseline, line)
		}
		baseline[line[:i]] = n
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return baseline
}
