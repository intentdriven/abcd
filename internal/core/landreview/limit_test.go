package landreview

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// A caller's limit is a value the assembly fits the request to, and every
// refusal says which kind it is: a rule that keeps the change at home, a cause
// in the change itself, or something outside it, the first in that order
// deciding (spc-2612281014127771 step 2).

const (
	kindOutside = "outside the change"
	kindChange  = "in the change"
	kindHome    = "keeps it at home"
)

func kindOf(r *Refusal) string {
	switch {
	case r.Home:
		return kindHome
	case r.InChange:
		return kindChange
	}
	return kindOutside
}

// gitAt runs git in root and returns its output.
func gitAt(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = gittest.Env(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// changeRepo is a repository holding before, then one commit of after.
func changeRepo(t *testing.T, before, after map[string]string) (root, base, head string) {
	t.Helper()
	root = t.TempDir()
	gitAt(t, root, "init", "-q")
	writeFiles(t, root, map[string]string{"a.txt": "a\n"})
	writeFiles(t, root, before)
	gitAt(t, root, "add", "-A", "-f")
	gitAt(t, root, "commit", "-q", "-m", "base")
	base = gitAt(t, root, "rev-parse", "HEAD")
	writeFiles(t, root, after)
	gitAt(t, root, "add", "-A", "-f")
	gitAt(t, root, "commit", "-q", "-m", "change")
	return root, base, gitAt(t, root, "rev-parse", "HEAD")
}

// privateNames lists zorbelfex on root's private names list.
func privateNames(t *testing.T, root string) {
	t.Helper()
	writeFiles(t, root, map[string]string{".abcd/.work.local/private-names.txt": "# abcd-banlist: keyed\ncodename zorbelfex\n"})
}

// brokenNames leaves root's private names list unreadable as a list, a check
// that cannot run.
func brokenNames(t *testing.T, root string) {
	t.Helper()
	writeFiles(t, root, map[string]string{".abcd/.work.local/private-names.txt": "# abcd-banlist: keyed\nbroken (unclosed\n"})
}

func numberedLines(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("line %d of the file", i+1)
	}
	return out
}

func text(lines []string) string { return strings.Join(lines, "\n") + "\n" }

func withLine(lines []string, n int, line string) []string {
	out := append([]string(nil), lines...)
	out[n-1] = line
	return out
}

// A change over a small limit but within it in parts goes: the file in part,
// the diff whole, and the request inside the limit.
func TestAChangeOverTheLimitGoesInParts(t *testing.T) {
	lines := numberedLines(2000)
	root, base, head := changeRepo(t, map[string]string{"big.txt": text(lines)},
		map[string]string{"big.txt": text(withLine(lines, 1000, "the one changed line"))})
	g := givenOf(t, root, base, head)
	g.Limit = 8000
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(sc.InPart(), ","); got != "big.txt" {
		t.Fatalf("in part = %q", got)
	}
	if n := len(sc.res.instr) + len(sc.res.clean); n > g.Limit {
		t.Fatalf("the request is %d bytes, over the limit of %d", n, g.Limit)
	}
	diff := gitAt(t, root, "diff", "--no-color", base+".."+head)
	for _, want := range []string{"-line 1000 of the file\n+the one changed line\n", "PART OF FILE big.txt"} {
		if !strings.Contains(sc.res.clean, want) {
			t.Fatalf("the request lacks %q (diff is %d bytes)", want, len(diff))
		}
	}
	if strings.Contains(sc.res.clean, "line 10 of the file\n") {
		t.Fatal("a line far from the change was sent")
	}
}

// What masking adds counts against the limit: the request that leaves stays
// inside it, or the change is too large.
func TestMaskingDoesNotTakeTheRequestOverTheLimit(t *testing.T) {
	lines := numberedLines(400)
	secret := "sk-or-v1-" + testsecret.SyntheticHex(2612281300, 64)
	root, base, head := changeRepo(t, map[string]string{"big.txt": text(lines)},
		map[string]string{"big.txt": text(withLine(lines, 200, "key "+secret))})
	g := givenOf(t, root, base, head)
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	full := len(sc.res.instr) + len(sc.res.clean)
	if sc.Redacted() == 0 || len(sc.InPart()) != 0 {
		t.Fatalf("redacted %d, in part %v", sc.Redacted(), sc.InPart())
	}
	g.Limit = full - 1
	sc, err = Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(sc.res.instr) + len(sc.res.clean); n > g.Limit {
		t.Fatalf("the request is %d bytes, over the limit of %d", n, g.Limit)
	}
	if strings.Contains(sc.res.clean, secret) {
		t.Fatal("the secret is in the request")
	}
}

// standingAugmenter reports a value only in a text that opens with it, so a
// file's own scan knows it and the request's does not, and it stays unmasked.
type standingAugmenter struct{ value string }

func (standingAugmenter) Available() error                       { return nil }
func (a standingAugmenter) WithoutExemptions() scanner.Augmenter { return a }
func (a standingAugmenter) Scan(text, _ string) []scanner.Finding {
	if !strings.HasPrefix(text, a.value) {
		return nil
	}
	return []scanner.Finding{{Line: 1, Column: 1, Matched: a.value, Kind: "token:opening"}}
}

// firstPlaceAugmenter reports a value at its first place in a text only, so
// the redactor's own verification finds a later place and clears nothing.
type firstPlaceAugmenter struct{ value string }

func (firstPlaceAugmenter) Available() error                       { return nil }
func (a firstPlaceAugmenter) WithoutExemptions() scanner.Augmenter { return a }
func (a firstPlaceAugmenter) Scan(text, _ string) []scanner.Finding {
	for i, line := range strings.Split(text, "\n") {
		if at := strings.Index(line, a.value); at >= 0 {
			return []scanner.Finding{{Line: i + 1, Column: at + 1, Matched: a.value, Kind: "token:first"}}
		}
	}
	return nil
}

var (
	keyOpening = "-----BEGIN " + "OPENSSH PRIVATE KEY-----"
	keyWhole   = keyOpening + "\n" + testsecret.Synthetic(2612281301, 64) + "\n-----END " + "OPENSSH PRIVATE KEY-----"
	routerKey  = "sk-or-v1-" + testsecret.SyntheticHex(2612281302, 64)
)

const binary = "\x00\x01\x02 not text"

// bigFile is a file over the size printed in full, at the sizes shrunk sets,
// which travels as its changed parts.
func bigFile() []string { return numberedLines(12000 / shrink) }

// Every refusal says which kind it is, names its rule and repeats nothing it
// matched; where one change gives several kinds, home comes before the change
// and the change before what lies outside it.
func TestEveryRefusalSaysWhichKindItIs(t *testing.T) {
	big := bigFile()
	// Three files of third are over the whole-request limit, at the sizes
	// shrunk sets.
	third := text(numberedLines(20000 / shrink))
	standing := "pw-" + testsecret.Synthetic(2612281303, 20)
	for name, tc := range map[string]struct {
		before, after map[string]string
		setup         func(t *testing.T, root string)
		limit         int
		kind          string
		says          string
		never         string
		// small says the case crosses a size: it runs at the sizes shrunk
		// sets, its text smaller by the same factor.
		small bool
	}{
		"a private name": {after: map[string]string{"b.txt": "for Zorbelfex\n"}, setup: privateNames,
			kind: kindHome, says: "codename", never: "zorbelfex"},
		"a file named as a secret": {after: map[string]string{".env": "A=b\n"}, kind: kindHome, says: "holds a secret"},
		"a private key":            {after: map[string]string{"b.txt": keyWhole + "\n"}, kind: kindHome, says: "private key", never: "-----BEGIN"},
		"a private key's opening line": {after: map[string]string{"b.txt": "it opens with\n" + keyOpening + "\n"},
			kind: kindHome, says: "private key", never: "-----BEGIN"},
		"a secret that cannot be blanked": {after: map[string]string{"b.txt": standing + "\n"},
			setup: func(t *testing.T, _ string) {
				t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return standingAugmenter{standing} }))
			}, kind: kindHome, says: "still stands", never: standing},
		"a secret the redactor leaves a span of": {after: map[string]string{"b.txt": standing + "\n"},
			setup: func(t *testing.T, _ string) {
				t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return firstPlaceAugmenter{standing} }))
			}, kind: kindHome, says: "could not be cleared of secrets", never: standing},
		"a secret in a part not sent": {before: map[string]string{"big.txt": text(withLine(big, 10, routerKey))},
			after: map[string]string{"big.txt": text(withLine(withLine(big, 10, routerKey), 6000/shrink, "changed"))},
			kind:  kindHome, says: "in a part that is not sent", never: routerKey, small: true},
		"changed scan settings": {after: map[string]string{".abcd/config/pii.json": "{}\n"}, kind: kindHome, says: "pii.json"},

		"a file that cannot travel as text": {after: map[string]string{"blob.bin": binary}, kind: kindChange, says: "not sent as text"},
		"a file too large to check": {before: map[string]string{"huge.txt": text(numberedLines(60000 / shrink))},
			after: map[string]string{"huge.txt": text(withLine(numberedLines(60000/shrink), 30000/shrink, "changed"))},
			kind:  kindChange, says: "huge.txt", small: true},
		"a submodule": {after: map[string]string{"b.txt": "plain\n"}, setup: nil, kind: kindChange, says: "not sent as text"},
		"too large even in parts": {after: map[string]string{"b.txt": text(numberedLines(100))}, limit: 1000,
			kind: kindChange, says: "cap of 1000"},
		"a diff over the whole-request limit": {after: map[string]string{"b.txt": third, "c.txt": third, "d.txt": third},
			kind: kindChange, says: fmt.Sprintf("cap of %d", MaxMaterialBytes/shrink), small: true},

		"a check that cannot run": {after: map[string]string{"b.txt": "plain\n"}, setup: brokenNames,
			kind: kindOutside, says: "private names list cannot be read"},

		"a secret file that is not text": {after: map[string]string{"store.p12": binary}, kind: kindHome, says: "holds a secret"},
		"a private name beside a binary file": {after: map[string]string{"blob.bin": binary, "b.txt": "for Zorbelfex\n"},
			setup: privateNames, kind: kindHome, says: "codename", never: "zorbelfex"},
		"a private key beside a binary file": {after: map[string]string{"blob.bin": binary, "b.txt": keyOpening + "\n"},
			kind: kindHome, says: "private key"},
		"a private key in a change too large": {after: map[string]string{"b.txt": text(numberedLines(100)) + keyOpening + "\n"},
			limit: 1000, kind: kindHome, says: "private key"},
		"a private name in a change too large": {after: map[string]string{"b.txt": text(numberedLines(100)) + "Zorbelfex\n"},
			setup: privateNames, limit: 1000, kind: kindHome, says: "codename", never: "zorbelfex"},
		"a private key in a diff over the whole-request limit": {after: map[string]string{"b.txt": third, "c.txt": third,
			"d.txt": third + keyOpening + "\n"}, kind: kindHome, says: "private key", small: true},
		"a binary file beside a check that cannot run": {after: map[string]string{"blob.bin": binary}, setup: brokenNames,
			kind: kindChange, says: "not sent as text"},
		"a binary file in a change too large": {after: map[string]string{"blob.bin": binary, "b.txt": text(numberedLines(100))},
			limit: 1000, kind: kindChange, says: "cap of 1000"},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.small {
				shrunk(t)
			}
			root, base, head := changeRepo(t, tc.before, tc.after)
			if name == "a submodule" {
				gitAt(t, root, "update-index", "--add", "--cacheinfo", "160000,"+base+",sub")
				gitAt(t, root, "commit", "-q", "-m", "a submodule")
				head = gitAt(t, root, "rev-parse", "HEAD")
			}
			g := givenOf(t, root, base, head)
			if tc.setup != nil {
				tc.setup(t, root)
			}
			if tc.limit > 0 {
				g.Limit = tc.limit
			}
			r := refusalOf(t, g)
			if kindOf(r) != tc.kind || !strings.Contains(r.Msg, tc.says) {
				t.Fatalf("refusal is %s: %s\nwant %s, saying %q", kindOf(r), r.Msg, tc.kind, tc.says)
			}
			if tc.never != "" && strings.Contains(strings.ToLower(r.Msg), strings.ToLower(tc.never)) {
				t.Fatalf("the refusal repeats what it matched: %s", r.Msg)
			}
		})
	}
}

// embargoed makes root a checkout of an example repository with one advisory
// under embargo, and returns its id and the test's home.
func embargoed(t *testing.T, root string) (id, home string) {
	t.Helper()
	id = "GHSA-" + strings.Join([]string{"xxxx", "xxxx", "xxxx"}, "-")
	home = os.Getenv("HOME")
	gitAt(t, root, "remote", "add", "origin", "https://github.com/example/example.git")
	bin := t.TempDir()
	advisory := `{"ghsa_id":"` + id + `","cve_id":null,"summary":"a sample report","description":"the report",` +
		`"severity":"high","state":"triage","vulnerabilities":[]}`
	script := "#!/bin/sh\nfor a in \"$@\"; do case \"$a\" in\n  state=triage) echo '[" + advisory + "]'; exit 0 ;;\n" +
		"  state=*) echo '[]'; exit 0 ;;\nesac; done\necho '" + advisory + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := embargo.Intake(embargo.IntakeRequest{Home: home, RepoRoot: root}); err != nil {
		t.Fatal(err)
	}
	return id, home
}

// Text under embargo keeps the change at home, in a change too large too.
func TestTextUnderEmbargoKeepsTheChangeAtHome(t *testing.T) {
	shrunk(t)
	id := "GHSA-" + strings.Join([]string{"xxxx", "xxxx", "xxxx"}, "-")
	filler := text(numberedLines(20000 / shrink))
	for name, after := range map[string]map[string]string{
		"in a small change": {"b.txt": "see " + id + "\n"},
		"in a change over the whole-request limit": {"b.txt": filler, "c.txt": filler, "d.txt": filler,
			"e.txt": "see " + id + "\n"},
	} {
		t.Run(name, func(t *testing.T) {
			root, base, head := changeRepo(t, nil, after)
			g := givenOf(t, root, base, head)
			embargoed(t, root)
			r := refusalOf(t, g)
			if kindOf(r) != kindHome || !strings.Contains(r.Msg, "embargo check refuses") || strings.Contains(r.Msg, id) {
				t.Fatalf("refusal is %s: %s", kindOf(r), r.Msg)
			}
		})
	}
}

// A private name keeps the change at home even where the embargo check cannot
// run.
func TestAPrivateNameStandsWhereTheEmbargoCheckCannotRun(t *testing.T) {
	root, base, head := changeRepo(t, nil, map[string]string{"b.txt": "for Zorbelfex\n"})
	g := givenOf(t, root, base, head)
	_, home := embargoed(t, root)
	privateNames(t, root)
	// The store is there and cannot be listed.
	store := abcdhome.Path(home, "worktrees")
	if err := os.Chmod(store, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(store, 0o700) })
	if _, err := embargo.CheckContext(context.Background(), embargo.CheckRequest{Home: home, RepoRoot: root, Texts: []string{"x"}}); err == nil {
		t.Skip("this account reads a folder with no permission, so the check cannot be made to fail so")
	}
	r := refusalOf(t, g)
	if kindOf(r) != kindHome || !strings.Contains(r.Msg, "codename") {
		t.Fatalf("refusal is %s: %s", kindOf(r), r.Msg)
	}
}

// `abcd land review` stops at its first refusal, as before: its assembly is
// given no record of the kinds.
func TestTheHandRunAssemblyStopsAtItsFirstRefusal(t *testing.T) {
	root, base, head := changeRepo(t, nil, map[string]string{"blob.bin": binary, "b.txt": keyOpening + "\n"})
	t.Setenv("HOME", t.TempDir())
	_, err := screen(context.Background(), Result{Base: base, Head: head}, root, nil, "tok0123456789abcdef", frame{})
	var r *Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Msg, "not sent as text") {
		t.Fatalf("err = %v", err)
	}
}
