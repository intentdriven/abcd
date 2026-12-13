package guard

import (
	"embed"
	"path"
	"regexp"
	"strings"
	"sync"
)

// The activate scripts uv and virtualenv write are read by text, not by the
// allow-list: each runs commands the allow-list refuses in any other file
// (alias and unalias of pydoc, exit, a pydoc function, a substitution as a
// command word, zsh's `${(%):-%x}`, and in virtualenv 21 a loop and
// arithmetic), and widening the list for them would admit those commands in
// every file a line sources. A file that is one of the templates below, byte
// for byte, with only the values the tool fills in differing, and each of
// those a quoted literal, changes neither the shell's directory nor what a
// later word means: it sets PATH and the names the standard library's script
// sets, defines deactivate and pydoc, and runs only programs that print a
// name. Any other text, a copy edited in one byte included, is judged by the
// allow-list as before.
//
// The templates are the projects' own sources, unfilled:
//   - uv-0.11.29.activate: astral-sh/uv tag 0.11.29,
//     crates/uv-virtualenv/src/activator/activate
//   - uv-0.13.15.activate: astral-sh/uv tag 0.13.15, the same path
//   - virtualenv-20.39.1.activate.sh: pypa/virtualenv tag 20.39.1,
//     src/virtualenv/activation/bash/activate.sh
//   - virtualenv-21.17.5.activate.sh: pypa/virtualenv tag 21.17.5, the same
//     path
//
//go:embed stockactivate/*
var stockActivateFiles embed.FS

// Patterns a filled-in value must match, so the value is data wherever the
// template places it: a bare word of the characters shlex leaves unquoted, or
// a single-quoted word, and inside the quotes none of the characters a double
// quote around the template's text would read (`$`, a backquote, `\`, `"`)
// and no quote that ends the word.
const (
	// stockLiteral is the text inside quotes the template writes itself.
	stockLiteral = "[^\\x00-\\x1f\\x7f'\"$`\\\\]*"
	// stockShellWord is a value virtualenv quotes with shlex.quote.
	stockShellWord = `(?:[A-Za-z0-9@%+:,./_-][A-Za-z0-9@%+=:,./_-]*|'` + stockLiteral + `')`
	// stockPromptText is uv's prompt, written inside double quotes as given.
	stockPromptText = "[^\\x00-\\x1f\\x7f\"$`\\\\]*"
)

// stockUVRelocatable is the value uv writes for the folder of a venv made
// with --relocatable: the folder two levels above the script's own path.
const stockUVRelocatable = `'"$(dirname -- "$(dirname -- "$(realpath -- "$SCRIPT_PATH")")")"'`

// stockTemplate is one template, the pattern each of its placeholders'
// values matches, and how the template spells a placeholder.
type stockTemplate struct {
	file        string
	placeholder *regexp.Regexp
	values      map[string]string
}

var stockTemplates = []stockTemplate{
	{file: "uv-0.11.29.activate", placeholder: stockUVPlaceholder, values: stockUVValues},
	{file: "uv-0.13.15.activate", placeholder: stockUVPlaceholder, values: stockUVValues},
	{file: "virtualenv-20.39.1.activate.sh", placeholder: stockVirtualenvPlaceholder, values: stockVirtualenvValues},
	{file: "virtualenv-21.17.5.activate.sh", placeholder: stockVirtualenvPlaceholder, values: stockVirtualenvValues},
}

var (
	stockUVPlaceholder = regexp.MustCompile(`\{\{ ([A-Z0-9_]+) \}\}`)
	stockUVValues      = map[string]string{
		"VIRTUAL_ENV_DIR": `(?:` + stockLiteral + `|` + regexp.QuoteMeta(stockUVRelocatable) + `)`,
		"BIN_NAME":        `bin`,
		"VIRTUAL_PROMPT":  stockPromptText,
		"RELOCATABLE":     `(?:true|false)`,
	}
	stockVirtualenvPlaceholder = regexp.MustCompile(`__([A-Z_]+?)__`)
	stockVirtualenvValues      = map[string]string{
		"VIRTUAL_ENV":    stockShellWord,
		"VIRTUAL_PROMPT": stockShellWord,
		"BIN_NAME":       `bin`,
		"TCL_LIBRARY":    stockShellWord,
		"TK_LIBRARY":     stockShellWord,
	}
)

// stockMatcher is a template compiled: the whole text with each placeholder
// a group, and the placeholder each group stands for.
type stockMatcher struct {
	re    *regexp.Regexp
	names []string
}

// stockMatchers compiles the templates once. A template that names a
// placeholder with no pattern, or that cannot be read, matches nothing.
var stockMatchers = sync.OnceValue(func() []stockMatcher {
	var out []stockMatcher
	for _, t := range stockTemplates {
		data, err := stockActivateFiles.ReadFile(path.Join("stockactivate", t.file))
		if err != nil {
			continue
		}
		m, ok := compileStockTemplate(string(data), t)
		if ok {
			out = append(out, m)
		}
	}
	return out
})

// compileStockTemplate builds the pattern of text whose placeholders t
// spells: the text between them literal, each placeholder its value's
// pattern.
func compileStockTemplate(text string, t stockTemplate) (stockMatcher, bool) {
	var b strings.Builder
	var names []string
	b.WriteString(`\A`)
	last := 0
	for _, loc := range t.placeholder.FindAllStringSubmatchIndex(text, -1) {
		name := text[loc[2]:loc[3]]
		pat, ok := t.values[name]
		if !ok {
			return stockMatcher{}, false
		}
		b.WriteString(regexp.QuoteMeta(text[last:loc[0]]))
		b.WriteString("(" + pat + ")")
		names = append(names, name)
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(text[last:]))
	b.WriteString(`\z`)
	re, err := regexp.Compile(b.String())
	if err != nil {
		return stockMatcher{}, false
	}
	return stockMatcher{re: re, names: names}, true
}

// stockActivate reports whether text is one of the activate scripts uv or
// virtualenv writes, as the tool wrote it: one of stockTemplates with each
// placeholder filled by a value its pattern allows, the same value wherever
// the placeholder stands.
func stockActivate(text string) bool {
	for _, m := range stockMatchers() {
		got := m.re.FindStringSubmatch(text)
		if got == nil {
			continue
		}
		seen := map[string]string{}
		same := true
		for i, n := range m.names {
			if v, ok := seen[n]; ok && v != got[i+1] {
				same = false
				break
			}
			seen[n] = got[i+1]
		}
		if same {
			return true
		}
	}
	return false
}
