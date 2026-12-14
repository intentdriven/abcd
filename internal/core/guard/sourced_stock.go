package guard

import (
	"embed"
	"path"
	"regexp"
	"strings"
	"sync"
)

// The activate scripts virtualenv and uv write are read by text, not by the
// allow-list: each runs commands the allow-list
// refuses in any other file (alias and unalias of pydoc, exit, a pydoc
// function, an eval of fixed text, and in later virtualenv releases a loop
// and arithmetic), and widening the list for them would admit those commands
// in every file a line sources. A file that is one of the templates below,
// byte for byte, with only the values the tool fills in differing, each in
// the form the tool writes and the same wherever it stands, changes neither
// the shell's directory nor what a later word means: it sets PATH and the
// names the standard library's script sets, defines deactivate and pydoc,
// and runs only programs that print a name. Any other text, a copy edited in
// one byte included, is judged by the allow-list as before.
//
// stockactivate/ holds every distinct bash template virtualenv released from
// 20.38.0 to 21.17.5, each named for the first release that carries it and
// taken unfilled from src/virtualenv/activation/bash/activate.sh at that tag,
// and every distinct one uv released from 0.4.0 to 0.13.15, named the same
// way and taken from crates/uv-virtualenv/src/activator/activate. Every uv
// template but 0.5.17's runs a command substitution as a command word, which
// the script-reading rule reads through stockReading. LICENSES.txt there is
// the upstream licences, which no template names.
//
//go:embed stockactivate/*
var stockActivateFiles embed.FS

// stockTemplates is each kept template, the releases that write it as
// measured (a venv made with each release, its folder written back as the
// placeholder, matched the tag's template), and how its placeholders are
// filled.
var stockTemplates = []stockTemplate{
	{file: "virtualenv-20.38.0.activate.sh", covers: "virtualenv 20.38.0, 20.39.0, 20.39.1, 21.0.0, 21.1.0", fill: stockVirtualenv},
	{file: "virtualenv-21.2.0.activate.sh", covers: "virtualenv 21.2.0 to 21.4.1", fill: stockVirtualenv},
	{file: "virtualenv-21.4.2.activate.sh", covers: "virtualenv 21.4.2", fill: stockVirtualenv},
	{file: "virtualenv-21.4.3.activate.sh", covers: "virtualenv 21.4.3 to 21.7.9", fill: stockVirtualenv},
	{file: "virtualenv-21.7.10.activate.sh", covers: "virtualenv 21.7.10 to 21.7.12", fill: stockVirtualenv},
	{file: "virtualenv-21.7.13.activate.sh", covers: "virtualenv 21.7.13, 21.7.14", fill: stockVirtualenv},
	// 21.8.0 is tagged with this template but was never published.
	{file: "virtualenv-21.7.15.activate.sh", covers: "virtualenv 21.7.15 to 21.12.1", fill: stockVirtualenv},
	{file: "virtualenv-21.13.0.activate.sh", covers: "virtualenv 21.13.0 to 21.14.3", fill: stockVirtualenv},
	{file: "virtualenv-21.14.4.activate.sh", covers: "virtualenv 21.14.4 to 21.14.6", fill: stockVirtualenv},
	{file: "virtualenv-21.14.7.activate.sh", covers: "virtualenv 21.14.7, 21.14.8", fill: stockVirtualenv},
	{file: "virtualenv-21.14.9.activate.sh", covers: "virtualenv 21.14.9 to 21.14.12", fill: stockVirtualenv},
	{file: "virtualenv-21.14.13.activate.sh", covers: "virtualenv 21.14.13 to 21.15.2", fill: stockVirtualenv},
	{file: "virtualenv-21.15.3.activate.sh", covers: "virtualenv 21.15.3 to 21.15.5", fill: stockVirtualenv},
	{file: "virtualenv-21.15.6.activate.sh", covers: "virtualenv 21.15.6, 21.15.7", fill: stockVirtualenv},
	{file: "virtualenv-21.15.8.activate.sh", covers: "virtualenv 21.15.8", fill: stockVirtualenv},
	{file: "virtualenv-21.15.9.activate.sh", covers: "virtualenv 21.15.9", fill: stockVirtualenv},
	{file: "virtualenv-21.15.10.activate.sh", covers: "virtualenv 21.15.10 to 21.16.0", fill: stockVirtualenv},
	{file: "virtualenv-21.17.0.activate.sh", covers: "virtualenv 21.17.0 to 21.17.5", fill: stockVirtualenv},
	{file: "uv-0.4.0.activate", covers: "uv 0.4.0 to 0.4.20", fill: stockUV},
	{file: "uv-0.4.21.activate", covers: "uv 0.4.21 to 0.6.12 but 0.5.17", fill: stockUV},
	{file: "uv-0.5.17.activate", covers: "uv 0.5.17", fill: stockUV},
	{file: "uv-0.6.13.activate", covers: "uv 0.6.13 to 0.7.5", fill: stockUV},
	{file: "uv-0.7.6.activate", covers: "uv 0.7.6 to 0.8.15", fill: stockUV},
	{file: "uv-0.8.16.activate", covers: "uv 0.8.16 to 0.13.1", fill: stockUV},
	{file: "uv-0.13.2.activate", covers: "uv 0.13.2 to 0.13.15", fill: stockUV},
}

// stockTemplate is one kept template and the releases it covers.
type stockTemplate struct {
	file, covers string
	fill         *stockFill
}

// stockFill is how a tool spells a placeholder and the pattern each one's
// value matches; inDouble, where a placeholder stands inside double quotes,
// the narrower pattern there (none: the wide one is safe there too).
type stockFill struct {
	placeholder *regexp.Regexp
	values      map[string]string
	inDouble    map[string]string
}

// The parts a filled-in value is made of, so the value is data wherever the
// template places it.
const (
	// stockLiteral is the text inside single quotes: none of the characters
	// a double quote around it would read (`$`, a backquote, `\`, `"`), no
	// quote that ends it and no control character.
	stockLiteral = "[^\\x00-\\x1f\\x7f'\"$`\\\\]*"
	// stockBare is a word shlex leaves unquoted, not opening with `=`.
	stockBare = `[A-Za-z0-9@%+:,./_-][A-Za-z0-9@%+=:,./_-]*`
	// stockQuoted is shlex's quoting of a value with an apostrophe in it:
	// single-quoted runs joined by a double-quoted apostrophe.
	stockQuoted = `'` + stockLiteral + `'(?:"'"'` + stockLiteral + `')*`
	// stockOctal is the printf virtualenv 21.15.10 and later writes for a
	// run of characters outside ASCII: a substitution that prints the run's
	// bytes, each written as an octal escape of a byte above 0x7f.
	stockOctal = `"\$\(unset -f printf 2>/dev/null \|\| :; \\printf '%b' '(?:\\0[23][0-7]{2})+'\)"`
	// stockPromptText is uv's prompt, which it writes inside double quotes
	// as given.
	stockPromptText = "[^\\x00-\\x1f\\x7f\"$`\\\\]*"
)

// stockUVRelocatable is the value uv writes for the folder of a venv made
// with --relocatable: the folder two levels above the script's own path.
const stockUVRelocatable = `'"$(dirname -- "$(dirname -- "$(realpath -- "$SCRIPT_PATH")")")"'`

// stockShellValue is a value virtualenv quotes (shlex.quote, and from
// 21.15.10 on a printf for each run outside ASCII); stockShellValueInDouble
// is the same where the template writes it inside double quotes, which a
// double-quoted apostrophe would close, so a value with one is not read.
var (
	stockShellValue         = `(?:` + stockBare + `|` + stockQuoted + `|` + stockOctal + `)+`
	stockShellValueInDouble = `(?:` + stockBare + `|'` + stockLiteral + `'|` + stockOctal + `)+`
)

var (
	stockVirtualenv = &stockFill{
		placeholder: regexp.MustCompile(`__(VIRTUAL_ENV|VIRTUAL_PROMPT|BIN_NAME|TCL_LIBRARY|TK_LIBRARY)__`),
		values: map[string]string{
			"VIRTUAL_ENV": stockShellValue, "VIRTUAL_PROMPT": stockShellValue, "BIN_NAME": `bin`,
			"TCL_LIBRARY": stockShellValue, "TK_LIBRARY": stockShellValue,
		},
		inDouble: map[string]string{
			"VIRTUAL_ENV": stockShellValueInDouble, "VIRTUAL_PROMPT": stockShellValueInDouble,
			"TCL_LIBRARY": stockShellValueInDouble, "TK_LIBRARY": stockShellValueInDouble,
		},
	}
	// uv writes the folder inside the template's own single quotes, an
	// apostrophe as `'"'"'`; the bin folder's name, the prompt, and from
	// 0.13.2 whether the venv is relocatable, inside double quotes.
	stockUV = &stockFill{
		placeholder: regexp.MustCompile(`\{\{ (VIRTUAL_ENV_DIR|BIN_NAME|VIRTUAL_PROMPT|RELOCATABLE) \}\}`),
		values: map[string]string{
			"VIRTUAL_ENV_DIR": `(?:` + stockLiteral + `(?:'"'"'` + stockLiteral + `)*|` + regexp.QuoteMeta(stockUVRelocatable) + `)`,
			"BIN_NAME":        `bin`,
			"VIRTUAL_PROMPT":  stockPromptText,
			"RELOCATABLE":     `true|false`,
		},
	}
)

// stockMatcher is a template compiled: the whole text with each placeholder
// a group, and the placeholder each group stands for.
type stockMatcher struct {
	file  string
	re    *regexp.Regexp
	names []string
	// cygpath records a template whose fixed text makes uv's cygpath test
	// (stockCygpathCheck) once.
	cygpath bool
}

// stockMatchers compiles the templates once. A template that cannot be read,
// or that names a placeholder with no pattern, matches nothing.
var stockMatchers = sync.OnceValue(func() []stockMatcher {
	var out []stockMatcher
	for _, t := range stockTemplates {
		data, err := stockActivateFiles.ReadFile(path.Join("stockactivate", t.file))
		if err != nil {
			continue
		}
		if m, ok := compileStockTemplate(string(data), t); ok {
			out = append(out, m)
		}
	}
	return out
})

// compileStockTemplate builds the pattern of text whose placeholders t's
// tool spells: the text between them literal, each placeholder its value's
// pattern, the narrower one where it stands inside double quotes.
func compileStockTemplate(text string, t stockTemplate) (stockMatcher, bool) {
	var b strings.Builder
	var names []string
	b.WriteString(`\A`)
	last := 0
	locs := t.fill.placeholder.FindAllStringSubmatchIndex(text, -1)
	quoting := stockQuoting(text, t.fill.placeholder)
	for i, loc := range locs {
		name := text[loc[2]:loc[3]]
		pat, ok := t.fill.values[name]
		if !ok {
			return stockMatcher{}, false
		}
		if q, ok := t.fill.inDouble[name]; ok && quoting[i] == '"' {
			pat = q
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
	return stockMatcher{file: t.file, re: re, names: names, cygpath: strings.Count(text, stockCygpathCheck) == 1}, true
}

// stockQuoting is, for each placeholder of text in order, the quote it
// stands inside: 0 for none (a comment included), or the quote byte. It reads
// quotes, backslashes and comments only, which is enough for the kept
// templates (their test pins each answer); a substitution inside double
// quotes is not followed. A placeholder is read as a word of its own.
func stockQuoting(text string, placeholder *regexp.Regexp) []byte {
	locs := placeholder.FindAllStringIndex(text, -1)
	out := make([]byte, 0, len(locs))
	var state byte
	comment := false
	next := 0
	for i := 0; i < len(text); i++ {
		if next < len(locs) && i >= locs[next][0] {
			out = append(out, state)
			i = locs[next][1] - 1
			next++
			continue
		}
		c := text[i]
		switch {
		case comment:
			comment = c != '\n'
		case state == 0:
			switch {
			case c == '#' && (i == 0 || strings.IndexByte(" \t\n;", text[i-1]) >= 0):
				comment = true
			case c == '\\':
				i++
			case c == '\'' || c == '"':
				state = c
			}
		case state == '\'':
			if c == '\'' {
				state = 0
			}
		case c == '\\':
			i++
		case c == '"':
			state = 0
		}
	}
	for len(out) < len(locs) {
		out = append(out, '"')
	}
	return out
}

// stockActivate reports whether text is one of the activate scripts
// virtualenv or uv writes, as the tool wrote it (stockMatch).
func stockActivate(text string) bool {
	_, ok := stockMatch(text)
	return ok
}

// stockMatch is the template text is: one of stockTemplates with each
// placeholder filled by a value its pattern allows, the same value wherever
// the placeholder stands.
func stockMatch(text string) (stockMatcher, bool) {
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
			return m, true
		}
	}
	return stockMatcher{}, false
}

// stockCygpathCheck is the test uv's templates make for cygpath, but 0.5.17's:
// a substitution run as a command word whose output goes to /dev/null, so
// the word is empty, nothing more runs, and the test's status is the
// substitution's, that of the command builtin. stockCygpathReading is that
// command run as itself.
const (
	stockCygpathCheck   = "$(command -v cygpath &> /dev/null)"
	stockCygpathReading = "command -v cygpath &> /dev/null"
)

// stockReading is the text the script-reading rule judges for a file a line
// sources: a stock activate script whose template makes uv's cygpath test,
// with that test read as the command builtin it runs; any other text as it
// is. The test is the template's own text, not a value it fills in (no
// value pattern admits a `$`), so it stands in text once.
func stockReading(text string) string {
	m, ok := stockMatch(text)
	if !ok || !m.cygpath || strings.Count(text, stockCygpathCheck) != 1 {
		return text
	}
	return strings.Replace(text, stockCygpathCheck, stockCygpathReading, 1)
}
