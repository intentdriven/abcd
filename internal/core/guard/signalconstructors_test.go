package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// blockSignalConstructors is every function in this package that builds a
// block-level payloadSignal, with whether it can rest on a guess at a program
// nothing fixes. A script's reading carries its block signals out of the
// script, so one that can rest on a guess must say so (payloadSignal.guessed).
// "guess:" names the file that marks it; "fixed:" says what the line or script
// spells, or why no program is read. The test cannot tell a wrong "fixed:"
// row: it checks only that every constructor has one of the two.
var blockSignalConstructors = map[string]string{
	// Raised while a text is read, so a script's reading carries them out.
	"interpreterStreamSignal": "guess: marked in guard.go",
	"fetchedScriptSignal":     "guess: marked in guard.go",
	"unreadProgramSignal":     "guess: marked in payload.go",
	"carriedOutputSignal":     "guess: marked in carried.go",
	"depthBlockSignal":        "guess: marked in guard.go",
	"envSpecialBlockSignal":   "guess: marked in payload.go",
	"functionFormSignal":      "guess: marked in guard.go",
	"unknownSitesBlockSignal": "guess: marked in guard.go",
	"unknownProgramSignal":    "guess: marked in script.go",
	"scriptSignals":           "guess: marked in script.go",
	"scriptWrittenSignal":     "guess: marked in script.go",
	"scriptDepthSignal":       "guess: marked in script.go",

	"braceExpansionBlockSignal": "fixed: the brace group the line writes",
	"heredocBlockSignal":        "fixed: the here-document the line writes",
	"substitutionBlockSignal":   "fixed: the substitution the line writes",
	"qualifierUnfixedSignal":    "fixed: the zsh qualifier list the line writes",
	"ifsSplitSignal":            "fixed: an unquoted output on a line that names IFS",
	"carriedUnreadSignal":       "fixed: more values than the guard reads for the line's words",
	"reboundSignal":             "fixed: the hash the line spells",
	"suppliedStringSignal":      "fixed: the xargs the line names, running its input",
	"shellCDeleteSignal":        "fixed: the delete the string spells",
	"bangAliasDepthBlockSignal": "fixed: the alias settings the line spells",
	"personActSignals":          "fixed: the act's words the line spells",
	"mergeSignals":              "fixed: the merge or review words the line spells",
	"ghFlagOrderSignals":        "fixed: that a flag stands before a gh verb",
	"githubSettingsSignals":     "fixed: the words of a GitHub settings change the line spells",
	"localeRefusal":             "fixed: the locale variable the line names",
	"hostUnreadableSignal":      "fixed: a shape of the written text",
	"functionArgumentsSignal":   "fixed: a call of a function the typed line defines, never a script's",

	// Raised from a script's reading of files a spelled command runs.
	"autoloadUnfixedSignal":   "fixed: an autoload the script names",
	"cdpathSignal":            "fixed: a cd the script names, searched in CDPATH",
	"sourcePathUnfixedSignal": "fixed: a source the script names",
	"startupExpandedSignal":   "fixed: a startup variable the line sets for a shell it names",
	"scriptBinarySignal":      "fixed: a file a command names to run",

	// Raised on the typed line alone.
	"commandTooLongSignal":   "fixed: the line's length",
	"unparsableSignal":       "fixed: a text the tokenizer cannot split",
	"deleteRefusal":          "fixed: a delete the line spells",
	"treeDeleteRefusal":      "fixed: a recursive delete the line spells",
	"allowStoreRefusal":      "fixed: a write to the allow store the line names",
	"codexProfileSignal":     "fixed: a reach into a codex profile the line names",
	"facilitatorStoreSignal": "fixed: a write to a settings file the line names",
	"needsStoreSignal":       "fixed: a write to a settings file the line names",
	"spendStoreSignal":       "fixed: a write to the spend store the line names",
	"stopStoreSignal":        "fixed: a write to the stop store the line names",
	"labMatrixRefusal":       "fixed: a write to a lab's records the line names",
	"mainCheckoutRefusal":    "fixed: a change the line spells, or a file a tool names, in a main checkout",
	"heldBlock":              "fixed: a command the guard holds for its own kind",
	"forgeDisclosureSignal":  "fixed: the forge text the line posts",
	"forgeLeakSignal":        "fixed: the forge text the line posts",
	"forgeMentionSignal":     "fixed: the forge text the line posts",
}

// TestEveryBlockSignalSaysWhetherItCanRestOnAGuess finds the constructors in
// the source and fails on one the table does not list, so a new refusal is a
// decision someone writes down.
func TestEveryBlockSignalSaysWhetherItCanRestOnAGuess(t *testing.T) {
	found := blockSignalConstructorNames(t)
	for name := range found {
		why, listed := blockSignalConstructors[name]
		if !listed {
			t.Errorf("%s builds a block-level payloadSignal and blockSignalConstructors does not list it", name)
			continue
		}
		if !strings.HasPrefix(why, "guess: ") && !strings.HasPrefix(why, "fixed: ") {
			t.Errorf("%s: %q says neither guess: nor fixed:", name, why)
		}
	}
	for name := range blockSignalConstructors {
		if !found[name] {
			t.Errorf("blockSignalConstructors lists %s, which builds no block-level payloadSignal", name)
		}
	}
}

// blockSignalConstructorNames is every function and package variable of the
// package's sources that holds a payloadSignal literal with fields whose verdict
// is not the warn, and every function that sets a verdict field to another
// value than the warn.
func blockSignalConstructorNames(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	found := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Body != nil && buildsABlock(d.Body) {
					found[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok && buildsABlock(v) {
						found[v.Names[0].Name] = true
					}
				}
			}
		}
	}
	return found
}

// buildsABlock reports whether node holds a payloadSignal literal with fields
// whose verdict is not the warn, or sets a verdict field to another value.
func buildsABlock(node ast.Node) bool {
	block := false
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit:
			for _, l := range signalLiterals(x) {
				block = block || len(l.Elts) > 0 && !warnLiteral(l)
			}
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "verdict" || i >= len(x.Rhs) {
					continue
				}
				v, ok := x.Rhs[i].(*ast.Ident)
				block = block || !ok || v.Name != "VerdictWarn"
			}
		}
		return true
	})
	return block
}

// signalLiterals is lit where it is a payloadSignal, and its elements where it
// is a slice of them.
func signalLiterals(lit *ast.CompositeLit) []*ast.CompositeLit {
	switch typ := lit.Type.(type) {
	case *ast.Ident:
		if typ.Name == "payloadSignal" {
			return []*ast.CompositeLit{lit}
		}
	case *ast.ArrayType:
		if id, ok := typ.Elt.(*ast.Ident); ok && id.Name == "payloadSignal" {
			var out []*ast.CompositeLit
			for _, el := range lit.Elts {
				if l, ok := el.(*ast.CompositeLit); ok && l.Type == nil {
					out = append(out, l)
				}
			}
			return out
		}
	}
	return nil
}

// warnLiteral reports whether a signal literal's verdict is written as the
// warn.
func warnLiteral(lit *ast.CompositeLit) bool {
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "verdict" {
			v, ok := kv.Value.(*ast.Ident)
			return ok && v.Name == "VerdictWarn"
		}
	}
	return false
}
