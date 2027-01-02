package cli

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// terminalWritersPending names, one "command<TAB>file.go func" a line, each
// command a summary names whose writer is not yet held to the summary's
// promise, with the function that holds its run. It only shrinks.
const terminalWritersPending = "testdata/terminal-writers-pending.txt"

// terminalWriterCommands maps each command a summary names (its Run line, a
// fact's or warning's Sub, or an ahoy gap's fix) to the writer that prints
// its text, held to the summary's promise with every function it passes its
// stream to. A bare command whose text is its summary maps to writeSummary.
var terminalWriterCommands = map[string]string{
	"abcd":                               "summary_frame.go writeSummary",
	"abcd ahoy":                          "summary_frame.go writeSummary",
	"abcd ahoy --show":                   "ahoy_summary.go renderAhoyShow",
	"abcd capture --show":                "capture_summary.go writeReadingItems",
	"abcd lint":                          "summary_frame.go writeSummary",
	"abcd lint --show":                   "lint_summary.go renderLintShow",
	"abcd ahoy --list":                   "cli.go renderAhoyList",
	"abcd banlist add":                   "banlist.go newBanlistAddCommand",
	"abcd banlist list":                  "summary_frame.go writeSummary",
	"abcd banlist list --private":        "summary_frame.go writeSummary",
	"abcd banlist list --public":         "summary_frame.go writeSummary",
	"abcd checklist":                     "summary_frame.go writeSummary",
	"abcd checklist --list":              "summary_frame.go writeSummary",
	"abcd checklist --state":             "summary_frame.go writeSummary",
	"abcd embargo --list":                "summary_frame.go writeSummary",
	"abcd lab --list":                    "summary_frame.go writeSummary",
	"abcd capture list --skipped":        "capture_summary.go writeSkippedRecords",
	"abcd capture owed":                  "capture_owed.go runOwedList",
	"abcd decide":                        "decide.go listDecisions",
	"abcd decide --list":                 "decide.go listDecisions",
	"abcd drain --dry-run":               "summary_frame.go writeSummary",
	"abcd identity render":               "identity.go renderProposal",
	"abcd implement status":              "build.go newImplementStatusCommand",
	"abcd implement outage":              "summary_frame.go writeSummary",
	"abcd implement step --discard":      "summary_frame.go writeSummary",
	"abcd implement step --run":          "summary_frame.go writeSummary",
	"abcd inbox":                         "report.go newInboxCommand",
	"abcd launch --dry-run":              "summary_frame.go writeSummary",
	"abcd launch pin --tag":              "pin.go renderPin",
	"abcd launch receipts --carry":       "launch_receipts.go renderReceiptCarry",
	"abcd launch reland":                 "launch_reland.go relandList",
	"abcd lint docs":                     "cli.go newLintDocsCommand",
	"abcd peers":                         "summary_frame.go writeSummary",
	"abcd peers --list":                  "peers_summary.go renderPeersList",
	"abcd peers --show":                  "peers_summary.go renderPeersShow",
	"abcd rules":                         "cli.go newRulesCommand",
	"abcd status":                        "summary_frame.go writeSummary",
	"abcd status --list":                 "status.go renderStatus",
	"abcd sweep --show":                  "sweep_summary.go renderSweepShow",
	"abcd agents --all":                  "summary_frame.go writeSummary",
	"abcd agents --list":                 "summary_frame.go writeSummary",
	"abcd agents --run":                  "summary_frame.go writeSummary",
	"abcd agents --session":              "summary_frame.go writeSummary",
	"abcd dashboard --list":              "summary_frame.go writeSummary",
	"abcd drain":                         "summary_frame.go writeSummary",
	"abcd drain --full":                  "summary_frame.go writeSummary",
	"abcd drain --judgement":             "summary_frame.go writeSummary",
	"abcd implement --list":              "summary_frame.go writeSummary",
	"abcd library --list":                "summary_frame.go writeSummary",
	"abcd memory list":                   "summary_frame.go writeSummary",
	"abcd mode --list":                   "summary_frame.go writeSummary",
	"abcd mode queue":                    "summary_frame.go writeSummary",
	"abcd reading ingest --reading-json": "summary_frame.go writeSummary",
	"abcd site build":                    "summary_frame.go writeSummary",
	"abcd update --check":                "update.go newUpdateCommand",
	"abcd ahoy worktree list":            "ahoy_worktree.go newAhoyWorktreeCommand",
}

// terminalWriterCommandsExempt are the commands a summary names whose text
// holds nothing from a repository or a remote, each with its reason.
var terminalWriterCommandsExempt = map[string]string{
	"abcd dashboard start":       "the dashboard's address and state on this machine, in abcd's own words",
	"abcd dashboard stop":        "the dashboard's address and state on this machine, in abcd's own words",
	"abcd explain":               "how to call a command or what a refusal code means, read from the binary's own command tree and refusal registry",
	"abcd library init":          "the corpus directory it creates on this machine, in abcd's own words",
	"abcd start":                 "the separate login and copy of abcd it makes on this machine, in abcd's own words",
	"abcd guard check --command": "a verdict in abcd's own words on the command line the person gives it",
	"abcd history capture":       "the person's own transcript store, on this machine",
	"abcd history drain":         "the person's own transcript store, on this machine",
	"abcd history list":          "the person's own transcript store, on this machine",
	"abcd history staged":        "the person's own transcript store, on this machine",
}

// summaryCommandWord is one word of a command a summary names.
var summaryCommandWord = regexp.MustCompile(`^([a-z][a-z-]*|--[a-z][a-z-]*|[A-Z]+)$`)

// summaryCommandDepth is how many package functions deep the derivation
// follows a call that builds a command; a deeper chain fails the test.
const summaryCommandDepth = 4

// summaryCommandForwards are the Command, Sub and FixHint values the
// derivation cannot read, keyed "file.go: expr", each with the reason the
// command it carries is read elsewhere.
var summaryCommandForwards = map[string]string{
	"ahoy_summary.go: g.Sub":         "a gap group's Sub, read where ahoyGapGroups sets it",
	"ahoy_summary.go: groups[0].Sub": "a gap group's Sub, read where ahoyGapGroups sets it",
	"agents_summary.go: safe(e.ID)":  "a launch's id, from the session's launch records; no command",
	"agents_summary.go: safe(\"await \" + r.Await + \" · \" + r.Run + \" \" + r.Lane)": "the await, run and lane two launches share, from the launch records; no command",
	"agents_summary.go: safe(id)":                                               "a launch id written by a newer abcd, from the launch records; no command",
	"agents_summary.go: safe(u.Why)":                                            "why a launch record could not be read, in abcd's own words; no command",
	"board_summary.go: termsafe.SanitizeLine(u.What)":                           "what the copy in use is (plugin, user scope), as package copies composes it; no command",
	"drain_move_summary.go: drainHandBackRows[i].command":                       "a hand-back row's command, read where drainHandBackRows sets it",
	"drain_move_summary.go: groups[0].Sub":                                      "the largest hand-back row's command, read where drainHandBackRows sets it",
	"drain_move_summary.go: why":                                                "why the drain ended, drainEndedWhy's own words or the loop's stop reason; no command",
	"drain_move_summary.go: res.Lane.Issue":                                     "the issue id of the lane in work, record text; no command",
	"drain_move_summary.go: res.Judged.Issue":                                   "the issue id a judgement was taken on, record text; no command",
	"drain_move_summary.go: res.Judging.Issue":                                  "the issue id a judgement is awaited on, record text; no command",
	"inbox_summary.go: from":                                                    "the sender's name or key of an unreadable report, inbox text; no command",
	"library_summary.go: cmd":                                                   "the command a memory drift sentence names (package memory, bare.go), split out by libraryDrift",
	"library_summary.go: termsafe.Sanitize(why)":                                "why a store could not be read, package memory's or the corpus's note; no command",
	"memory_summary.go: termsafe.Sanitize(u.Reason)":                            "why a memory layer could not be read, package recall's refusal; no command",
	"mode_summary.go: modeWaiting(o.State)":                                     "whom the badge's state waits on, package mode's words (State.WaitingOn); no command",
	"step_summary.go: handBackStoppedAs(res.HandBack)":                          "how the lane stopped, the hand-back's kind and fix rounds in abcd's words; no command",
	"step_summary.go: lane":                                                     "the lane id the step moved, from the run state; no command",
	"site_summary.go: site.ManifestRelPath":                                     "the site manifest's path, a constant of package site; no command",
	"site_summary.go: termsafe.Sanitize(st.UIPath)":                             "the interface strings' path package site reads; no command",
	"site_summary.go: termsafe.Sanitize(st.BaselinePath)":                       "the reference baseline's path package site reads; no command",
	"site_summary.go: termsafe.Sanitize(scrubPaths(errors.New(st.OutRefused)))": "why the output directory was refused, package site's text with paths scrubbed; no command",
	"site_summary.go: out":                                                      "the site's output directory; no command",
	"barestate.go: guard.RepoRelPath":                                           "the guard file's path, a constant of package guard; no command",
	"board_summary.go: termsafe.SanitizeLine(g)":                                "the host command that removes a plugin copy abcd does not keep, as package copies' Gaps compose it; no abcd command",
	"capture_summary.go: g.sub":                                                 "a mention group's sub, read where mentionGroups sets it",
	"capture_summary.go: issueSummary(iss)":                                     "the issue's own note, record text; no command",
	"decide_summary.go: termsafe.Sanitize(l.Frozen)":                            "the frozen history's place, record text; no command",
	"detect.go: plan.Why":                                                       "the tool plan's reason, package tools' text; no command",
	"embargo_summary.go: publish":                                               "the publish command package embargo composes for a ready advisory (ReadyAdvisory.PublishWith, status.go)",
	"embargo_summary.go: out.Ready[0].PublishWith":                              "the publish command package embargo composes for a ready advisory (ReadyAdvisory.PublishWith, status.go)",
	"embargo_summary.go: r.PublishWith":                                         "the publish command package embargo composes for a ready advisory (ReadyAdvisory.PublishWith, status.go)",
	"embargo_summary.go: termsafe.Sanitize(r.Reason)":                           "a waiting advisory's reason, package embargo's text; no command",
	"drain_summary.go: g.command":                                               "a drain group's command, read where the group table sets it",
	"drain_summary.go: run":                                                     "the first group's command, read where the group table sets it",
	"harness_strays.go: f.remedy":                                               "a stray's remedy, read where each stray sets it",
	"launch_summary.go: sub":                                                    "the next tag and its impact; no command",
	"lint_summary.go: errs[0].Sub":                                              "a lint group's Sub, read at the group table's cmd",
	"lint_summary.go: g.cmd":                                                    "a lint group's cmd, read where the group table sets it",
	"lint_summary.go: warns[0].Sub":                                             "a lint group's Sub, read at the group table's cmd",
	"peers_summary.go: g.Sub":                                                   "a peers group's Sub, read where peersSummary sets it",
	"peers_summary.go: groups[0].Sub":                                           "a peers group's Sub, read where peersSummary sets it",
	"record_summary.go: d.NextCommand":                                          "the record's next command, read where package record sets NextCommand",
	"sweep_summary.go: again":                                                   "the preview gate's again, the command line with --apply that previewAgain builds",
	"sweep_summary.go: subs[l]":                                                 "a kept group's command, read where each sweepKept sets it",
	"sweep_summary.go: sweepRunNext(keptRows, clears)":                          "a kept group's Sub, read where each sweepKept sets it",
}

// summaryCommandGap stands in a command's text for a part the derivation
// cannot read, such as an operand the command takes.
const summaryCommandGap = "\x00"

// summaryNamedCommands is every command the summary code names, keyed by
// the command's path and the flag that follows it (when it has that flag),
// each with the file that names it: the Command and Sub (and the command,
// cmd and sub of their own groups) of package cli's summary files and bare
// group states, every FixHint (and gap remedy) of package ahoy, and every
// NextCommand of package record.
// It fails closed. A value is read through literals, constants, package
// variables and their composite elements, the values a function gives a
// local name, the arguments every call gives a parameter, and the returns of
// a package function, a function literal or a package's only method of that
// name, up to summaryCommandDepth deep; each value may read as several
// texts. An operand of a concatenation or a verb of a format it cannot read
// stands as a gap, and "abcd " with a gap straight after it names the root
// command, given an operand. A value it cannot read at all (a field, a
// range variable, a parameter some call gives no readable value, a call
// outside the package, a chain past the depth) fails the test, naming the
// site, unless summaryCommandForwards names it with its reason; so does an
// unkeyed summary composite.
func summaryNamedCommands(t *testing.T, root *cobra.Command) map[string]string {
	t.Helper()
	out := map[string]string{}
	consts := map[string]ast.Expr{}
	vars := map[string]ast.Expr{}
	funcs := map[string]*ast.FuncDecl{}
	methods := map[string][]*ast.FuncDecl{}
	type source struct {
		glob string
		keys map[string]bool
		only func(string) bool
	}
	sources := []source{
		{"*.go", map[string]bool{"Command": true, "Sub": true, "command": true, "cmd": true, "sub": true}, terminalWriterKeyEnforcedByFile},
		{filepath.Join("..", "..", "core", "ahoy", "*.go"), map[string]bool{"FixHint": true, "remedy": true}, func(string) bool { return true }},
		{filepath.Join("..", "..", "core", "record", "*.go"), map[string]bool{"NextCommand": true}, func(string) bool { return true }},
	}
	fset := token.NewFileSet()
	parsed := map[string]*ast.File{}
	for _, src := range sources {
		files, err := filepath.Glob(src.glob)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			af, err := parser.ParseFile(fset, f, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			parsed[f] = af
			for _, d := range af.Decls {
				switch v := d.(type) {
				case *ast.FuncDecl:
					if v.Recv == nil {
						funcs[filepath.Dir(f)+" "+v.Name.Name] = v
					} else {
						methods[filepath.Dir(f)+" "+v.Name.Name] = append(methods[filepath.Dir(f)+" "+v.Name.Name], v)
					}
				case *ast.GenDecl:
					for _, s := range v.Specs {
						vs, ok := s.(*ast.ValueSpec)
						if !ok {
							continue
						}
						into := vars
						if v.Tok == token.CONST {
							into = consts
						}
						for i, n := range vs.Names {
							if i < len(vs.Values) {
								into[filepath.Dir(f)+" "+n.Name] = vs.Values[i]
							}
						}
					}
				}
			}
		}
	}
	text := func(e ast.Node) string {
		var b strings.Builder
		if err := printer.Fprint(&b, fset, e); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	usedForwards := map[string]bool{}
	var byDir map[string][]*ast.File
	// flagIn is the first --flag in words that c defines, or "".
	flagIn := func(c *cobra.Command, words []string) string {
		for _, w := range words {
			if strings.HasPrefix(w, "--") {
				if c.Flags().Lookup(w[2:]) != nil {
					return " " + w
				}
				return ""
			}
		}
		return ""
	}
	wordsOf := func(text string) []string {
		var words []string
		for _, w := range strings.Fields(text) {
			w = strings.TrimRight(w, ",.;:)`'\"")
			if !summaryCommandWord.MatchString(w) {
				break
			}
			words = append(words, w)
		}
		return words
	}
	// name records every command s names. "abcd " with an operand straight
	// after it (abcd <id>) names the root command.
	name := func(s, where string) {
		for i := strings.Index(s, "abcd "); i >= 0; {
			rest := s[i+len("abcd "):]
			if after, operand := strings.CutPrefix(strings.TrimLeft(rest, " "), summaryCommandGap); operand {
				out[root.CommandPath()+flagIn(root, wordsOf(strings.SplitN(after, summaryCommandGap, 2)[0]))] = where
			} else {
				words := wordsOf(strings.SplitN(rest, summaryCommandGap, 2)[0])
				var path []string
				for _, w := range words {
					if strings.HasPrefix(w, "--") {
						break
					}
					path = append(path, w)
				}
				if c, args, err := root.Find(path); err == nil && c != root {
					out[c.CommandPath()+flagIn(c, words[len(path)-len(args):])] = where
				}
			}
			j := strings.Index(rest, "abcd ")
			if j < 0 {
				break
			}
			i += len("abcd ") + j
		}
	}
	// summaryCommandAlternatives caps how many texts one value may read as.
	const summaryCommandAlternatives = 256
	// union is every text of each of parts, or an error past the cap.
	union := func(parts ...[]string) ([]string, error) {
		seen := map[string]bool{}
		var out []string
		for _, p := range parts {
			for _, s := range p {
				if !seen[s] {
					seen[s] = true
					out = append(out, s)
				}
			}
		}
		if len(out) > summaryCommandAlternatives {
			return nil, fmt.Errorf("reads as more than %d texts", summaryCommandAlternatives)
		}
		return out, nil
	}
	// read is every text e can name, summaryCommandGap standing for each
	// operand of a concatenation or verb of a format it cannot read.
	var read func(e ast.Expr, dir string, fn *ast.FuncDecl, depth int) ([]string, error)
	// readResults is every text of the result at place at of the returns
	// of call: a package function's, the one method of the package by that
	// name, or a function literal fn gives the name.
	readResults := func(call *ast.CallExpr, dir string, fn *ast.FuncDecl, depth, at int) ([]string, error) {
		var body *ast.BlockStmt
		callee := fn
		switch f := call.Fun.(type) {
		case *ast.Ident:
			if vals, local := localValues(fn, f.Name, byDir[dir]); local {
				if len(vals) == 1 {
					if lit, isLit := vals[0].e.(*ast.FuncLit); isLit {
						body = lit.Body
					}
				}
			} else if d := funcs[dir+" "+f.Name]; d != nil {
				body, callee = d.Body, d
			}
		case *ast.SelectorExpr:
			if ms := methods[dir+" "+f.Sel.Name]; len(ms) == 1 {
				body, callee = ms[0].Body, ms[0]
			}
		}
		if body == nil {
			return nil, fmt.Errorf("cannot read %s", text(call))
		}
		if depth >= summaryCommandDepth {
			return nil, fmt.Errorf("builds a command through calls deeper than %d", summaryCommandDepth)
		}
		var all []string
		var ferr error
		ast.Inspect(body, func(n ast.Node) bool {
			if lit, ok := n.(*ast.FuncLit); ok && lit.Body != body {
				return false
			}
			r, ok := n.(*ast.ReturnStmt)
			if !ok || ferr != nil {
				return ferr == nil
			}
			if at >= len(r.Results) {
				ferr = fmt.Errorf("cannot read the results of %s, which returns them by name", text(call))
				return false
			}
			s, err := read(r.Results[at], dir, callee, depth+1)
			if err == nil {
				all, err = union(all, s)
			}
			ferr = err
			return true
		})
		return all, ferr
	}
	// compositeValues is every value of the composite literal e names (a
	// package variable, a local, or an element of either), at any depth.
	var compositeValues func(e ast.Expr, dir string, fn *ast.FuncDecl) ([]ast.Expr, error)
	compositeValues = func(e ast.Expr, dir string, fn *ast.FuncDecl) ([]ast.Expr, error) {
		var lits []ast.Expr
		switch v := e.(type) {
		case *ast.Ident:
			if vals, local := localValues(fn, v.Name, byDir[dir]); local {
				for _, val := range vals {
					lits = append(lits, val.e)
				}
			} else if pv, ok := vars[dir+" "+v.Name]; ok {
				lits = append(lits, pv)
			}
		case *ast.IndexExpr:
			outer, err := compositeValues(v.X, dir, fn)
			if err != nil {
				return nil, err
			}
			lits = outer
		}
		var out []ast.Expr
		for _, l := range lits {
			cl, ok := l.(*ast.CompositeLit)
			if !ok {
				if _, isIndex := e.(*ast.IndexExpr); isIndex {
					out = append(out, l)
					continue
				}
				return nil, fmt.Errorf("cannot read %s, which is not a composite literal", text(e))
			}
			for _, el := range cl.Elts {
				if kv, ok := el.(*ast.KeyValueExpr); ok {
					el = kv.Value
				}
				out = append(out, el)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("cannot read %s", text(e))
		}
		return out, nil
	}
	gap := []string{summaryCommandGap}
	read = func(e ast.Expr, dir string, fn *ast.FuncDecl, depth int) ([]string, error) {
		switch v := e.(type) {
		case *ast.BasicLit:
			if v.Kind == token.STRING {
				s, err := strconv.Unquote(v.Value)
				return []string{s}, err
			}
			return gap, nil
		case *ast.ParenExpr:
			return read(v.X, dir, fn, depth)
		case *ast.Ident:
			if vals, local := localValues(fn, v.Name, byDir[dir]); local {
				var own []summaryValue
				for _, val := range vals {
					if _, bad := val.e.(*ast.BadExpr); bad {
						return nil, fmt.Errorf("cannot read %s, a parameter no call gives a value, a range variable or a name a multiple assignment sets", v.Name)
					}
					// The name passed on to itself (sub given as the
					// argument of a literal's parameter sub) adds nothing
					// the other values do not.
					if id, same := val.e.(*ast.Ident); !same || id.Name != v.Name || val.fn != fn {
						own = append(own, val)
					}
				}
				if len(own) == 0 {
					return nil, fmt.Errorf("cannot read %s", v.Name)
				}
				if depth >= summaryCommandDepth {
					return nil, fmt.Errorf("builds a command through names deeper than %d", summaryCommandDepth)
				}
				var all []string
				for _, val := range own {
					s, err := read(val.e, dir, val.fn, depth+1)
					if err == nil {
						all, err = union(all, s)
					}
					if err != nil {
						return nil, err
					}
				}
				return all, nil
			}
			if c, ok := consts[dir+" "+v.Name]; ok {
				return read(c, dir, nil, depth)
			}
			if pv, ok := vars[dir+" "+v.Name]; ok {
				return read(pv, dir, nil, depth)
			}
		case *ast.BinaryExpr:
			if v.Op == token.ADD {
				l, lerr := read(v.X, dir, fn, depth)
				r, rerr := read(v.Y, dir, fn, depth)
				switch {
				case lerr != nil && rerr != nil:
					return nil, lerr
				case lerr != nil:
					l = gap
				case rerr != nil:
					r = gap
				}
				if len(l)*len(r) > summaryCommandAlternatives {
					return nil, fmt.Errorf("reads as more than %d texts", summaryCommandAlternatives)
				}
				var all []string
				for _, a := range l {
					for _, b := range r {
						all = append(all, a+b)
					}
				}
				return union(all)
			}
		case *ast.IndexExpr:
			if v.Lbrack == token.NoPos {
				// A result's place: of a call, or the value of a
				// comma-ok form (v, ok := m[k]).
				at, _ := strconv.Atoi(v.Index.(*ast.BasicLit).Value)
				if call, isCall := v.X.(*ast.CallExpr); isCall {
					return readResults(call, dir, fn, depth, at)
				}
				if at > 0 {
					return gap, nil
				}
				return read(v.X, dir, fn, depth)
			}
			elems, err := compositeValues(v.X, dir, fn)
			if err != nil {
				return nil, err
			}
			var all []string
			for _, el := range elems {
				s, err := read(el, dir, fn, depth)
				if err == nil {
					all, err = union(all, s)
				}
				if err != nil {
					return nil, err
				}
			}
			return all, nil
		case *ast.CallExpr:
			x, n := writerCallName(v)
			switch {
			case x == "fmt" && n == "Sprintf" && len(v.Args) > 0:
				formats, err := read(v.Args[0], dir, fn, depth)
				if err != nil {
					return nil, err
				}
				verb := regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z]`)
				for i, f := range formats {
					formats[i] = verb.ReplaceAllString(f, summaryCommandGap)
				}
				return formats, nil
			case x == "termsafe" && len(v.Args) == 1:
				return read(v.Args[0], dir, fn, depth)
			case x == "":
				return readResults(v, dir, fn, depth, 0)
			default:
				if _, isSel := v.Fun.(*ast.SelectorExpr); isSel && len(methods[dir+" "+n]) == 1 {
					return readResults(v, dir, fn, depth, 0)
				}
			}
		}
		return nil, fmt.Errorf("cannot read %s", text(e))
	}
	var paths []string
	for f := range parsed {
		paths = append(paths, f)
	}
	sort.Strings(paths)
	byDir = map[string][]*ast.File{}
	for _, f := range paths {
		byDir[filepath.Dir(f)] = append(byDir[filepath.Dir(f)], parsed[f])
	}
	for _, src := range sources {
		for _, f := range paths {
			if ok, _ := filepath.Match(src.glob, f); !ok || !src.only(filepath.Base(f)) {
				continue
			}
			where := filepath.Base(f)
			var fn *ast.FuncDecl
			judge := func(e ast.Expr) {
				site := where + ": " + text(e)
				texts, err := read(e, filepath.Dir(f), fn, 0)
				for _, s := range texts {
					name(s, where)
				}
				if err == nil {
					return
				}
				if _, ok := summaryCommandForwards[site]; ok {
					usedForwards[site] = true
					return
				}
				t.Errorf("%s (%s) %v; make it a literal, a constant or a package function's result, or name it in summaryCommandForwards with the reason its command is read elsewhere", site, fset.Position(e.Pos()), err)
			}
			for _, d := range parsed[f].Decls {
				fn, _ = d.(*ast.FuncDecl)
				ast.Inspect(d, func(n ast.Node) bool {
					switch v := n.(type) {
					case *ast.CompositeLit:
						if sel, ok := v.Type.(*ast.SelectorExpr); ok {
							if x, ok := sel.X.(*ast.Ident); ok && x.Name == "summary" {
								for _, el := range v.Elts {
									if _, ok := el.(*ast.KeyValueExpr); !ok {
										t.Errorf("%s (%s): an unkeyed summary.%s, whose command the derivation cannot read; key its fields", where, fset.Position(v.Pos()), sel.Sel.Name)
										break
									}
								}
							}
						}
					case *ast.KeyValueExpr:
						if k, ok := v.Key.(*ast.Ident); ok && src.keys[k.Name] {
							judge(v.Value)
						}
					case *ast.AssignStmt:
						for i, l := range v.Lhs {
							if s, ok := l.(*ast.SelectorExpr); ok && src.keys[s.Sel.Name] && i < len(v.Rhs) {
								judge(v.Rhs[i])
							}
						}
					}
					return true
				})
			}
		}
	}
	for site := range summaryCommandForwards {
		if !usedForwards[site] {
			t.Errorf("summaryCommandForwards names %s, which the derivation reads, or which no summary names any more; delete it", site)
		}
	}
	return out
}

// summaryValue is one value a name takes, with the function it is given in.
type summaryValue struct {
	e  ast.Expr
	fn *ast.FuncDecl
}

// localValues is every value name takes in fn, and whether name is fn's
// own: each value fn's body gives it (name := v, name = v, var name = v);
// for a parameter of fn, the argument every call to fn in files passes; for
// a parameter of a function literal fn's body names (f := func…), the
// argument every call to that name in fn passes. A value it cannot tell (a
// range's, a multiple assignment's, a variadic or an unnamed literal's
// parameter, a parameter no call gives) is a *ast.BadExpr. A name given one
// of a call's several results takes that call indexed by the result's
// place, an *ast.IndexExpr with no bracket position.
func localValues(fn *ast.FuncDecl, name string, files []*ast.File) ([]summaryValue, bool) {
	if fn == nil {
		return nil, false
	}
	bad := summaryValue{&ast.BadExpr{}, fn}
	local := false
	var vals []summaryValue
	paramAt := func(ft *ast.FuncType) (int, bool) {
		i := 0
		for _, p := range ft.Params.List {
			for _, n := range p.Names {
				if n.Name == name {
					_, variadic := p.Type.(*ast.Ellipsis)
					return i, !variadic
				}
				i++
			}
		}
		return -1, false
	}
	argsOf := func(where ast.Node, callee string, at int, in func(ast.Node) *ast.FuncDecl) []summaryValue {
		var out []summaryValue
		ast.Inspect(where, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == callee {
				switch {
				case at < len(c.Args):
					out = append(out, summaryValue{c.Args[at], in(c)})
				case len(c.Args) == 1:
					// f(g()): the result of g at the parameter's place.
					if inner, isCall := c.Args[0].(*ast.CallExpr); isCall {
						out = append(out, summaryValue{&ast.IndexExpr{X: inner, Index: &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(at)}}, in(c)})
						break
					}
					out = append(out, bad)
				default:
					out = append(out, bad)
				}
			}
			return true
		})
		return out
	}
	if at, ok := paramAt(fn.Type); at >= 0 {
		local = true
		var calls []summaryValue
		for _, f := range files {
			for _, d := range f.Decls {
				if caller, isFunc := d.(*ast.FuncDecl); isFunc && fn.Recv == nil && caller.Body != nil {
					calls = append(calls, argsOf(caller.Body, fn.Name.Name, at, func(ast.Node) *ast.FuncDecl { return caller })...)
				}
			}
		}
		if !ok || len(calls) == 0 {
			calls = append(calls, bad)
		}
		vals = append(vals, calls...)
	}
	for _, list := range []*ast.FieldList{fn.Type.Results} {
		if list == nil {
			continue
		}
		for _, p := range list.List {
			for _, n := range p.Names {
				if n.Name == name {
					local = true
				}
			}
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.FuncLit:
			if at, ok := paramAt(v.Type); at >= 0 {
				local = true
				bound := ""
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if as, isAssign := n.(*ast.AssignStmt); isAssign && len(as.Lhs) == len(as.Rhs) {
						for i, r := range as.Rhs {
							if r == v {
								if id, isIdent := as.Lhs[i].(*ast.Ident); isIdent {
									bound = id.Name
								}
							}
						}
					}
					return true
				})
				var calls []summaryValue
				if bound != "" {
					calls = argsOf(fn.Body, bound, at, func(ast.Node) *ast.FuncDecl { return fn })
				}
				if !ok || len(calls) == 0 {
					calls = append(calls, bad)
				}
				vals = append(vals, calls...)
			}
		case *ast.AssignStmt:
			for i, l := range v.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == name {
					local = true
					switch {
					case len(v.Lhs) == len(v.Rhs):
						vals = append(vals, summaryValue{v.Rhs[i], fn})
					case len(v.Rhs) == 1:
						// One of a call's results: read as the call
						// indexed by the result's place, with no bracket.
						vals = append(vals, summaryValue{&ast.IndexExpr{X: v.Rhs[0], Index: &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(i)}}, fn})
					default:
						vals = append(vals, bad)
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range v.Names {
				if id.Name == name {
					local = true
					if i < len(v.Values) {
						vals = append(vals, summaryValue{v.Values[i], fn})
					}
				}
			}
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{v.Key, v.Value} {
				if id, ok := e.(*ast.Ident); ok && id.Name == name {
					local = true
					vals = append(vals, bad)
				}
			}
		}
		return true
	})
	return vals, local
}

// runHolder is "file.go func" for the package function whose body holds
// c's run, as sc names it, or "" when c has none.
func runHolder(c *cobra.Command, sc terminalWriterScan) string {
	var fn any
	switch {
	case c.RunE != nil:
		fn = c.RunE
	case c.Run != nil:
		fn = c.Run
	default:
		return ""
	}
	f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer())
	if f == nil {
		return ""
	}
	name := f.Name()
	name = name[strings.LastIndex(name, "/")+1:]
	name = strings.TrimPrefix(name, "cli.")
	name, _, _ = strings.Cut(name, ".func")
	for k := range sc.funcs {
		if _, fn, _ := strings.Cut(k, " "); fn == name {
			return k
		}
	}
	return name
}

// TestSummaryNamedCommandsWriteThroughTheSummary: every command the summary
// code names maps to a writer held to the summary's promise, which the
// function holding its run is held to as well or passes its stream to, to an
// exemption
// with its reason, or to its line in the frozen pending list, which names the
// function that holds its run, unless that function is itself held to the
// promise; a command no summary names any more is in none of them.
func TestSummaryNamedCommandsWriteThroughTheSummary(t *testing.T) {
	root := NewRootCommand()
	named := summaryNamedCommands(t, root)
	sc := scanTerminalWriters(t)
	enforced := sc.enforced(terminalWriterRoots())
	pending := map[string]string{}
	f, err := os.Open(terminalWritersPending)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		line := lines.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cmd, holder, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatalf("%s: %q is not \"command<TAB>file.go func\"", terminalWritersPending, line)
		}
		pending[cmd] = holder
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	var cmds []string
	for c := range named {
		cmds = append(cmds, c)
	}
	sort.Strings(cmds)
	for _, cmd := range cmds {
		w, isWriter := terminalWriterCommands[cmd]
		_, isExempt := terminalWriterCommandsExempt[cmd]
		holder, isPending := pending[cmd]
		switch {
		case isWriter && (isExempt || isPending), isExempt && isPending:
			t.Errorf("%s (named in %s) is in more than one of terminalWriterCommands, terminalWriterCommandsExempt and %s", cmd, named[cmd], terminalWritersPending)
		case isWriter:
			// A mapped writer is a root of the audit by its mapping
			// (terminalWriterRoots), so it is held to the promise; what is
			// left to judge is the function holding the command's run.
			c, _, _ := root.Find(strings.Fields(strings.TrimPrefix(strings.Split(cmd, " --")[0], "abcd ")))
			holder := runHolder(c, sc)
			if _, ok := enforced[holder]; !ok && !sc.reaches(holder, w) {
				t.Errorf("%s (named in %s) maps to %s, but %s, which holds its run, neither is held to the summary's promise nor passes its stream to %s", cmd, named[cmd], w, holder, w)
			}
		case isExempt:
		case isPending:
			c, _, _ := root.Find(strings.Fields(strings.TrimPrefix(strings.Split(cmd, " --")[0], "abcd ")))
			if got := runHolder(c, sc); holder != got {
				t.Errorf("%s: %s holds its run in %s, not %s", terminalWritersPending, cmd, got, holder)
			}
		default:
			c, _, _ := root.Find(strings.Fields(strings.TrimPrefix(strings.Split(cmd, " --")[0], "abcd ")))
			if _, ok := enforced[runHolder(c, sc)]; ok {
				continue
			}
			t.Errorf("%s names %s, whose writer is not held to the summary's promise; map it in terminalWriterCommands to a writer, or exempt it with its reason (the pending list only shrinks): %s\t%s", named[cmd], cmd, cmd, runHolder(c, sc))
		}
	}
	for _, m := range []map[string]string{terminalWriterCommands, terminalWriterCommandsExempt, pending} {
		for cmd := range m {
			if _, ok := named[cmd]; !ok {
				t.Errorf("%s is listed, but no summary names it any more; delete it", cmd)
			}
		}
	}
}
