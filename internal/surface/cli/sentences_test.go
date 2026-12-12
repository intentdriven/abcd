package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/spf13/cobra"
)

// sentences_test.go holds itd-2609212113220149: every visible verb and sub-verb
// opens with one sentence (does / writes / refuses), declared once in the
// surface manifest and rendered byte-identically onto the command list, the
// verb's own --help, the agents block and the verb's plugin page.

// helpOf renders the help of the command at path on a fresh tree from build,
// as `<path> --help` prints it. The root's list is rendered with --agent where
// the tree has that flag, so both blocks are in view.
func helpOf(t *testing.T, build func() *cobra.Command, path []string) string {
	t.Helper()
	root := build()
	args := append(append([]string{}, path...), "--help")
	if len(path) == 0 && root.Flags().Lookup("agent") != nil {
		args = append(args, "--agent")
	}
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		t.Fatalf("%s %v: %v\n%s", root.Name(), args, err, out.String())
	}
	return out.String()
}

// visibleCommands is every command of the tree a reader can see: the root and
// each command with no hidden command on its path. A stub a moved spelling
// leaves (itd-2609212130136102) is deprecated, which cobra lists nowhere, so a
// reader never meets it and it carries no sentence.
func visibleCommands(root *cobra.Command) []*cobra.Command {
	out := []*cobra.Command{root}
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if sub.Hidden || sub.Deprecated != "" {
				continue
			}
			out = append(out, sub)
			walk(sub)
		}
	}
	walk(root)
	return out
}

// executedTree returns a builder for build's tree with the commands cobra adds
// to the root only when the tree executes, `help` and `completion`, already
// added, so a walk sees every command `abcd --help` lists.
func executedTree(build func() *cobra.Command) func() *cobra.Command {
	return func() *cobra.Command {
		root := build()
		root.InitDefaultHelpCmd()
		root.InitDefaultCompletionCmd()
		return root
	}
}

// frameworkCommands are the visible commands cobra itself adds when the tree
// executes: `help` and `completion` with its four shells. `abcd --help` lists
// them under Set-up with cobra's own text, and the manifest carries no sentence
// for them, because they are the framework's (dcn-2609250000000022 and
// dcn-2609250000000024, the sentence lane's rulings). The gate exempts them by name, and
// TestTheFrameworkCommandsAreTheOnlyExemption holds the name list to the tree,
// so the gate never reads as covering every listed verb while some are outside it.
var frameworkCommands = map[string]bool{
	"abcd help":                  true,
	"abcd completion":            true,
	"abcd completion bash":       true,
	"abcd completion fish":       true,
	"abcd completion powershell": true,
	"abcd completion zsh":        true,
}

// listsSentence reports whether a rendered help lists the entry name with the
// sentence as its whole summary, as cobra's command list and the root's groups
// print it: the name, padding, the sentence, and nothing after it but the page
// an agents-block line names. A verb's help folds a long entry within 80
// columns (wrapHelp), so a fold between two of the sentence's words stands
// for the space between them.
func listsSentence(help, name, sentence string) bool {
	words := strings.Fields(sentence)
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	re := regexp.MustCompile(`(?m)^ +` + regexp.QuoteMeta(name) + ` +` + strings.Join(words, `(?: |\n +)`) + `( \(read [^)]+\))?$`)
	return re.MatchString(help)
}

// listsPhrase reports whether a rendered help lists the entry name with the
// sentence's phrase (its words before the colon) as its summary, as a verb's
// own help lists its sub-commands (verbhelp.go): the name, padding, then the
// phrase, or its first words and an ellipsis where the line ran out.
func listsPhrase(help, name, sentence string) bool {
	phrase, _, _ := strings.Cut(sentence, ":")
	re := regexp.MustCompile(`(?m)^ +` + regexp.QuoteMeta(name) + ` {2,}(\S.*)$`)
	for _, m := range re.FindAllStringSubmatch(help, -1) {
		shown := strings.TrimSuffix(strings.TrimSuffix(m[1], "…"), "...")
		if shown != "" && strings.HasPrefix(phrase, shown) {
			return true
		}
	}
	return false
}

// sentenceDefects walks every visible command of the tree build makes and names
// each one whose sentence is missing, malformed, or rendered differently in any
// of its places: the manifest (form), the command list of its parent (the
// whole sentence in the root's, its phrase in a verb's own help), its Short
// (which `abcd explain` opens with), and — for a verb with a plugin page — the
// page's description, which is the sentence followed by the page's declared
// use-when text where useWhen holds one and the sentence alone where it does
// not. pages maps a page name (a top-level verb, or the root's name) to the
// page's bytes.
func sentenceDefects(t *testing.T, build func() *cobra.Command, manifest func(string) (string, bool),
	pages map[string]string, useWhen map[string]string) []string {
	t.Helper()
	var out []string
	for _, cmd := range visibleCommands(build()) {
		path := cmd.CommandPath()
		sentence, ok := manifest(path)
		if !ok && frameworkCommands[path] {
			continue // cobra's own, exempt by name
		}
		if !ok {
			out = append(out, path+": no sentence in the manifest")
			continue
		}
		if _, err := surface.ParseSentence(sentence); err != nil {
			out = append(out, fmt.Sprintf("%s: %v", path, err))
		}
		words := strings.Fields(path)[1:]
		if cmd.HasParent() {
			parentHelp := helpOf(t, build, words[:len(words)-1])
			if !listsSentence(parentHelp, cmd.Name(), sentence) && !listsPhrase(parentHelp, cmd.Name(), sentence) {
				out = append(out, fmt.Sprintf("%s: the command list of %q does not show the manifest's sentence", path, cmd.Parent().CommandPath()))
			}
		}
		if cmd.Short != sentence {
			out = append(out, fmt.Sprintf("%s: its Short, which explain opens with, is %q, not the manifest's sentence", path, cmd.Short))
		}
		page := cmd.Name()
		if cmd.HasParent() && cmd.Parent().HasParent() {
			continue // a sub-verb has no page of its own
		}
		body, ok := pages[page]
		if !ok {
			continue
		}
		head, _ := frontmatter.Split(body)
		field, has := frontmatter.Fields(strings.Split(head, "\n"))["description"]
		value, scalar := frontmatter.ScalarString(field.Value)
		switch {
		case !has || !scalar:
			out = append(out, fmt.Sprintf("%s: commands/%s.md has no single-line description", path, page))
		case value != pageDescription(useWhen, page, sentence):
			out = append(out, fmt.Sprintf("%s: commands/%s.md's description differs from the manifest's sentence and the page's use-when text: %q", path, page, value))
		}
	}
	return out
}

// TestEveryVisibleVerbCarriesItsSentenceEverywhere is criteria 1, 2 and 3 on the
// tree that ships: every visible verb and sub-verb has a well-formed sentence in
// the manifest, and the command list, its own --help and its plugin page all
// render that sentence byte for byte.
func TestEveryVisibleVerbCarriesItsSentenceEverywhere(t *testing.T) {
	build := executedTree(NewRootCommand)
	if n := len(visibleCommands(build())); n < 100 {
		t.Fatalf("the walk saw %d visible commands; the tree has more than a hundred, so the check would pass on a fraction", n)
	}
	for _, d := range sentenceDefects(t, build, surface.SentenceFor, commandFileBodies(t), pageUseWhen) {
		t.Error(d)
	}
}

// TestTheFrameworkCommandsAreTheOnlyExemption: on the executed tree, the
// visible commands with no sentence are exactly frameworkCommands, and the two
// top-level ones are listed by `abcd --help`. A stale name in the list, a new
// framework command, or a verb of abcd's own that lost its sentence all fail
// here, so the exemption stays the named one.
func TestTheFrameworkCommandsAreTheOnlyExemption(t *testing.T) {
	var bare []string
	for _, cmd := range visibleCommands(executedTree(NewRootCommand)()) {
		if _, ok := surface.SentenceFor(cmd.CommandPath()); !ok {
			bare = append(bare, cmd.CommandPath())
		}
	}
	var want []string
	for p := range frameworkCommands {
		want = append(want, p)
	}
	slices.Sort(bare)
	slices.Sort(want)
	if !slices.Equal(bare, want) {
		t.Fatalf("visible commands with no sentence = %q, want exactly the framework's %q", bare, want)
	}
	help := helpOf(t, NewRootCommand, nil)
	for _, name := range []string{"help", "completion"} {
		if !regexp.MustCompile(`(?m)^ +` + name + ` +\S`).MatchString(help) {
			t.Errorf("abcd --help does not list %q, so the exemption names a command no reader meets:\n%s", name, help)
		}
	}
}

// TestSentenceDefectsNamesTheVerbAndTheDefect is criterion 3's negative control:
// on a synthetic tree, a verb with no sentence, one over the cap, one missing a
// clause, one whose command list shows other text and one whose page differs are
// each named with their defect, and the well-formed verb is not named at all.
func TestSentenceDefectsNamesTheVerbAndTheDefect(t *testing.T) {
	good := "Do the thing: Writes nothing; refuses an unknown thing."
	manifest := map[string]string{
		"tool":         "Run the tool: Writes nothing; refuses an unknown verb.",
		"tool good":    good,
		"tool long":    "Do the " + strings.Repeat("long ", 40) + "thing: Writes nothing; refuses nothing.",
		"tool clause":  "Do the thing: Writes nothing.",
		"tool differs": good,
		"tool paged":   good,
		"tool when":    good,
		"tool bare":    good,
	}
	build := func() *cobra.Command {
		root := &cobra.Command{Use: "tool", Run: func(*cobra.Command, []string) {}}
		for _, name := range []string{"good", "missing", "long", "clause", "differs", "paged", "when", "bare"} {
			root.AddCommand(&cobra.Command{Use: name, Run: func(*cobra.Command, []string) {}})
		}
		applySentences(root, func(path string) (string, bool) { s, ok := manifest[path]; return s, ok })
		findByPath(root, []string{"differs"}).Short = "Some other text."
		return root
	}
	pages := map[string]string{
		"good":  "---\nname: good\ndescription: " + frontmatter.QuoteScalar(good) + "\n---\n\n# good\n",
		"paged": "---\nname: paged\ndescription: Something else.\n---\n\n# paged\n",
		// when declares use-when text and its page carries it after the
		// sentence; bare declares it too, and its page carries the sentence alone.
		"when": "---\nname: when\ndescription: " + frontmatter.QuoteScalar(good+" Use when the user says go.") + "\n---\n\n# when\n",
		"bare": "---\nname: bare\ndescription: " + frontmatter.QuoteScalar(good) + "\n---\n\n# bare\n",
	}
	useWhen := map[string]string{"when": "Use when the user says go.", "bare": "Use when the user says stop."}
	lookup := func(path string) (string, bool) { s, ok := manifest[path]; return s, ok }
	defects := sentenceDefects(t, build, lookup, pages, useWhen)

	joined := strings.Join(defects, "\n")
	for _, want := range []struct{ verb, defect string }{
		{"tool missing", "no sentence"},
		{"tool long", "over the cap"},
		{"tool clause", "semicolon"},
		{"tool differs", "command list"},
		{"tool differs", "its Short"},
		{"tool paged", "commands/paged.md's description differs"},
		{"tool bare", "commands/bare.md's description differs"},
	} {
		found := false
		for _, d := range defects {
			if strings.HasPrefix(d, want.verb+":") && strings.Contains(d, want.defect) {
				found = true
			}
		}
		if !found {
			t.Errorf("no defect names %q with %q; got:\n%s", want.verb, want.defect, joined)
		}
	}
	for _, d := range defects {
		if strings.HasPrefix(d, "tool good:") || strings.HasPrefix(d, "tool:") || strings.HasPrefix(d, "tool when:") {
			t.Errorf("a well-formed verb was named: %s", d)
		}
	}
}

// TestExplainOpensWithTheSentenceAndEndsWithTheLongHelp pins where the long
// text a verb's own --help leaves out is read, on one verb with a long body:
// `abcd explain` opens with the path and the sentence, and its long help
// follows under About:, folded as prose.
func TestExplainOpensWithTheSentenceAndEndsWithTheLongHelp(t *testing.T) {
	sentence, ok := surface.SentenceFor("abcd peers")
	if !ok {
		t.Fatal("abcd peers has no sentence in the manifest")
	}
	out := string(runCLI(t, "explain", "peers"))
	cmd := findByPath(NewRootCommand(), []string{"peers"})
	if !strings.HasPrefix(out, "abcd peers — "+sentence+"\n") {
		t.Errorf("abcd explain peers does not open with the sentence:\n%s", out)
	}
	if want := "\nAbout:\n" + wrapProse(strings.TrimSpace(cmd.Long)) + "\n"; !strings.HasSuffix(out, want) {
		t.Errorf("abcd explain peers does not end with its long help under About:\n%s", out)
	}
	help := helpOf(t, NewRootCommand, []string{"peers"})
	if strings.Contains(help, sentence) || strings.Contains(help, strings.TrimSpace(cmd.Long)[:60]) {
		t.Errorf("abcd peers --help still carries the sentence or the long help:\n%s", help)
	}
}

// TestAgentBlockLinesAreTheSentences is criterion 4: with --help --agent, each
// line of the agents-and-hosts block is the entry's name, its sentence from the
// manifest, and the page it names, and nothing else.
func TestAgentBlockLinesAreTheSentences(t *testing.T) {
	help, root := executedHelp(t, "--help", "--agent")
	_, block, found := strings.Cut(help, "\n"+helpAgentsTitle+"\n")
	if !found {
		t.Fatalf("no agents-and-hosts block\n%s", help)
	}
	block, _, _ = strings.Cut(block, "\n\n")
	entries := agentEntries(root)
	if len(entries) == 0 {
		t.Fatal("the agents block lists nothing; the check would pass vacuously")
	}
	lines := strings.Split(block, "\n")
	if len(lines) != len(entries) {
		t.Fatalf("the block has %d lines for %d entries\n%s", len(lines), len(entries), block)
	}
	for i, e := range entries {
		sentence, ok := surface.SentenceFor("abcd " + e.name)
		if !ok {
			t.Errorf("abcd %s: no sentence in the manifest", e.name)
			continue
		}
		re := regexp.MustCompile(`^  ` + regexp.QuoteMeta(e.name) + ` +` + regexp.QuoteMeta(sentence) +
			regexp.QuoteMeta(" (read "+e.page+")") + `$`)
		if !re.MatchString(lines[i]) {
			t.Errorf("agents block line %d = %q, want %q's sentence and page", i+1, lines[i], e.name)
		}
	}
}

// TestSentencesAreCheckedByTheDocsLint is criterion 5: the sentences are on a
// page the docs lint walks, so they are checked as any page is. The generated
// CLI reference renders every sentence as its own line, the reference lies
// under a root the committed docs-lint configuration declares, and the lint's
// banned-token rules find nothing in any sentence — while a sentence carrying a
// banned token is caught, so the check is not passing by not looking.
func TestSentencesAreCheckedByTheDocsLint(t *testing.T) {
	repo := testRepoRoot()
	cfg, err := lint.LoadConfig(filepath.Join(repo, ".abcd", "docs-lint.json"))
	if err != nil {
		t.Fatalf("loading the docs-lint configuration: %v", err)
	}
	const reference = "docs/reference/cli/commands.md"
	covered := false
	for _, root := range cfg.Roots {
		if root == reference || strings.HasPrefix(reference, strings.TrimSuffix(root, "/")+"/") {
			covered = true
		}
	}
	if !covered {
		t.Fatalf("no docs-lint root %v covers %s, so the lint never reads the sentences", cfg.Roots, reference)
	}
	data, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(reference)))
	if err != nil {
		t.Fatalf("reading %s: %v", reference, err)
	}
	lines := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		lines[l] = true
	}
	checker, err := lint.NewTokenChecker(cfg.BannedTokens)
	if err != nil {
		t.Fatalf("compiling the banned tokens: %v", err)
	}
	if checker.Len() == 0 {
		t.Fatal("the docs-lint configuration arms no banned token; the check would pass vacuously")
	}
	for _, cmd := range visibleCommands(NewRootCommand()) {
		sentence, ok := surface.SentenceFor(cmd.CommandPath())
		if !ok {
			continue // named by TestEveryVisibleVerbCarriesItsSentenceEverywhere
		}
		if !lines[sentence] {
			t.Errorf("%s: its sentence is not a line of %s, so the docs lint does not read it", cmd.CommandPath(), reference)
		}
		for _, f := range checker.LintComposed(reference, sentence, false, nil) {
			t.Errorf("%s: the docs lint refuses its sentence: %s", cmd.CommandPath(), f.Message)
		}
	}
	if len(checker.LintComposed(reference, "Do the thing as it previously did: Writes nothing; refuses nothing.", false, nil)) == 0 {
		t.Fatal("a sentence carrying a banned token passed the docs lint's rules")
	}
}

// TestSentencePagesReproduceTheCommittedPages is the pages' drift test: the
// generator's rendering of every page equals the committed bytes, so running
// `go generate ./internal/surface/cli` over a current tree changes nothing.
func TestSentencePagesReproduceTheCommittedPages(t *testing.T) {
	pages, err := SentencePages(testRepoRoot())
	if err != nil {
		t.Fatalf("SentencePages: %v", err)
	}
	if len(pages) < 20 {
		t.Fatalf("SentencePages rendered %d pages; every top-level verb with a page has one", len(pages))
	}
	for _, p := range pages {
		if p.Committed != p.Want {
			t.Errorf("%s is stale against the sentence manifest; run `go generate ./internal/surface/cli`", p.File)
		}
	}
}

// TestWithDescriptionRewritesOnlyTheDescription: the page rewrite replaces the
// frontmatter's description line with the quoted sentence and leaves every other
// byte of the page alone, and a page with no description is refused rather than
// given one in a guessed place.
func TestWithDescriptionRewritesOnlyTheDescription(t *testing.T) {
	page := "---\nname: x\ndescription: Old words, by invoking the binary.\nblock: people\n---\n\n# x\n\ndescription: body text stays.\n"
	got, err := withDescription(page, `Do "x": Writes nothing; refuses y.`)
	if err != nil {
		t.Fatalf("withDescription: %v", err)
	}
	want := "---\nname: x\ndescription: \"Do \\\"x\\\": Writes nothing; refuses y.\"\nblock: people\n---\n\n# x\n\ndescription: body text stays.\n"
	if got != want {
		t.Fatalf("withDescription:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if _, err := withDescription("---\nname: x\n---\n\n# x\n", "S: Writes nothing; refuses y."); err == nil {
		t.Fatal("a page with no description was rewritten instead of refused")
	}
	if _, err := withDescription("# x\n", "S: Writes nothing; refuses y."); err == nil {
		t.Fatal("a page with no frontmatter was rewritten instead of refused")
	}
	// The block is read on frontmatter.Close's terms, the reader's: a leading
	// `---` that nothing closes is no frontmatter, so the description line under
	// it is body prose and is not rewritten.
	if _, err := withDescription("---\ndescription: Old words.\n\n# x\n", "S: Writes nothing; refuses y."); err == nil {
		t.Fatal("a page whose frontmatter is never closed was rewritten instead of refused")
	}
}

// committedDescription reads the committed description of commands/<page>.md.
func committedDescription(t *testing.T, page string) string {
	t.Helper()
	body, ok := commandFileBodies(t)[page]
	if !ok {
		t.Fatalf("there is no commands/%s.md", page)
	}
	head, _ := frontmatter.Split(body)
	field, has := frontmatter.Fields(strings.Split(head, "\n"))["description"]
	value, scalar := frontmatter.ScalarString(field.Value)
	if !has || !scalar {
		t.Fatalf("commands/%s.md has no single-line description", page)
	}
	return value
}

// TestFoldedPagesCarryTheirUseWhenText: the library and ahoy pages carry the
// host workflows of pages the verb split deleted (register and consult on
// library, the repository preparation on ahoy), so their descriptions carry
// the trigger phrases those pages' descriptions gave the host, after the bare
// verb's sentence. Library's says registering is `library add`, and never
// names `library ingest`, which distils and registers nothing
// (iss-2610110233253365).
func TestFoldedPagesCarryTheirUseWhenText(t *testing.T) {
	for _, c := range []struct {
		page    string
		phrases []string
	}{
		{"library", []string{"ingest this", "register this source", "add this source", "consult sources",
			"check the corpus", "what do my sources say", "library add"}},
		{"ahoy", []string{"install", "prepare", "onboard", "scaffold", "bootstrap", "conventions"}},
	} {
		sentence, ok := surface.SentenceFor("abcd " + c.page)
		if !ok {
			t.Fatalf("abcd %s has no sentence in the manifest", c.page)
		}
		got := committedDescription(t, c.page)
		rest, found := strings.CutPrefix(got, sentence+" ")
		if !found {
			t.Errorf("commands/%s.md's description does not open with the sentence and then more: %q", c.page, got)
			continue
		}
		if !strings.HasPrefix(rest, "Use when ") {
			t.Errorf("commands/%s.md's description carries no use-when text after the sentence: %q", c.page, got)
		}
		for _, p := range c.phrases {
			if !strings.Contains(rest, p) {
				t.Errorf("commands/%s.md's use-when text lacks %q: %q", c.page, p, rest)
			}
		}
	}
	if d := committedDescription(t, "library"); strings.Contains(d, "library ingest") {
		t.Errorf("commands/library.md's description names library ingest, which registers nothing: %q", d)
	}
}

// TestUseWhenTextNeverReachesTheHelp: the use-when text is the page's alone.
// The command list and each verb's explain still show the bare sentence,
// byte for byte, and neither they nor its own --help show the use-when text.
func TestUseWhenTextNeverReachesTheHelp(t *testing.T) {
	if len(pageUseWhen) == 0 {
		t.Fatal("no page declares use-when text; the check would pass vacuously")
	}
	rootHelp := helpOf(t, NewRootCommand, nil)
	for page, when := range pageUseWhen {
		sentence, ok := surface.SentenceFor("abcd " + page)
		if !ok {
			t.Fatalf("abcd %s has no sentence in the manifest", page)
		}
		if !listsSentence(rootHelp, page, sentence) {
			t.Errorf("abcd --help does not list %s with its bare sentence", page)
		}
		own := helpOf(t, NewRootCommand, []string{page})
		explained := string(runCLI(t, "explain", page))
		if first, _, _ := strings.Cut(explained, "\n"); first != "abcd "+page+" — "+sentence {
			t.Errorf("abcd explain %s opens with %q, not the bare sentence", page, first)
		}
		own += explained
		if strings.Contains(rootHelp, when) || strings.Contains(strings.Join(strings.Fields(own), " "), when) {
			t.Errorf("abcd %s: the page's use-when text reached the help", page)
		}
	}
}

// TestPagesOutsideTheUseWhenMapCarryTheSentenceAlone: every generated page
// whose name the map does not hold has the bare sentence as its description.
func TestPagesOutsideTheUseWhenMapCarryTheSentenceAlone(t *testing.T) {
	bodies := commandFileBodies(t)
	checked := 0
	for _, cmd := range append([]*cobra.Command{NewRootCommand()}, NewRootCommand().Commands()...) {
		if cmd.Hidden || cmd.Deprecated != "" {
			continue
		}
		if _, declared := pageUseWhen[cmd.Name()]; declared {
			continue
		}
		if _, ok := bodies[cmd.Name()]; !ok {
			continue
		}
		sentence, ok := surface.SentenceFor(cmd.CommandPath())
		if !ok {
			continue
		}
		if got := committedDescription(t, cmd.Name()); got != sentence {
			t.Errorf("commands/%s.md's description is not its bare sentence: %q", cmd.Name(), got)
		}
		checked++
	}
	if checked < 20 {
		t.Fatalf("checked %d pages; every top-level verb with a page outside the map is one", checked)
	}
}

// TestUseWhenEntriesAreWellFormed: each declared entry names a visible
// top-level verb that has a page, is one line opening with "Use when " and
// closing with a period, and runs to at most UseWhenCap characters.
func TestUseWhenEntriesAreWellFormed(t *testing.T) {
	bodies := commandFileBodies(t)
	root := NewRootCommand()
	for page, when := range pageUseWhen {
		cmd := findByPath(root, []string{page})
		if cmd == nil || cmd == root || cmd.Hidden || cmd.Deprecated != "" {
			t.Errorf("use-when key %q is not a visible top-level verb", page)
		}
		if _, ok := bodies[page]; !ok {
			t.Errorf("use-when key %q has no commands/%s.md", page, page)
		}
		if err := checkUseWhen(when); err != nil {
			t.Errorf("use-when text of %s: %v", page, err)
		}
	}
	for _, bad := range []string{
		"",
		"When the user says go.",
		"Use when the user says go",
		"Use when the user says go.\nAnd again.",
		"Use when " + strings.Repeat("x", UseWhenCap) + ".",
	} {
		if checkUseWhen(bad) == nil {
			t.Errorf("checkUseWhen accepted %q", bad)
		}
	}
}

// TestRootCommandsBuildAtTheSameTime: root commands built at the same time
// (hooks run in parallel inside one process) build without writing cobra's
// shared template functions together.
func TestRootCommandsBuildAtTheSameTime(t *testing.T) {
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 8 {
				NewRootCommand()
			}
		}()
	}
	wg.Wait()
}
