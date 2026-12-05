package dashboard

// redact.go — one redaction, at the model's edge (spc-2610040741034208 D20).
// Every string of the board model passes through Redactor.Text before the
// snapshot holds it, by a walk over the whole model (redactModel), so a field
// a later panel adds is redacted without anyone remembering to.

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// maxTextRunes cuts every string of the model: a tile's words are a line or
// two, and a cap keeps a hostile record from swelling the model.
const maxTextRunes = 400

// rootCommitShown is what the root commit reads as wherever a string names
// it, abcdhome.Display's form for the key under abcd's home.
const rootCommitShown = "<root>"

// Redactor is the one redaction of every text field of the model: the
// project's checkouts become repository-relative, the home folder `~`, the
// root commit `<root>`, a secret in a command line or a URL is masked, and a
// control, bidi or zero-width rune is masked.
type Redactor struct {
	homes      []string
	roots      []string
	rootCommit string
}

// newRedactor is the redaction for a project whose checkouts are roots (the
// main checkout and its linked worktrees), whose root commit is rootCommit,
// read by the person whose home is home.
func newRedactor(home string, roots []string, rootCommit string) *Redactor {
	r := &Redactor{rootCommit: strings.ToLower(rootCommit)}
	if home != "" {
		r.homes = append(r.homes, home)
	}
	for _, root := range roots {
		for _, sp := range []string{root, filepath.Clean(root)} {
			if filepath.IsAbs(sp) && !slices.Contains(r.roots, sp) {
				r.roots = append(r.roots, sp)
			}
			if real, err := filepath.EvalSymlinks(sp); err == nil && filepath.IsAbs(real) && !slices.Contains(r.roots, real) {
				r.roots = append(r.roots, real)
			}
		}
	}
	// The longest first, so a worktree under the main checkout is replaced
	// before the checkout's shorter prefix could cut it.
	slices.SortFunc(r.roots, func(a, b string) int { return len(b) - len(a) })
	return r
}

// Text is s as the model holds it.
func (r *Redactor) Text(s string) string {
	if s == "" {
		return s
	}
	s = sealSecrets(s)
	s = gitutil.ScrubURLCredentials(s)
	for _, root := range r.roots {
		s = fsutil.RedactRoot(s, root, ".")
	}
	s = fsutil.RedactHomeAt(s, r.homes...)
	s = fsutil.RedactHome(s)
	if r.rootCommit != "" {
		s = replaceFold(s, r.rootCommit, rootCommitShown)
	}
	s = termsafe.SanitizeLine(s)
	if rs := []rune(s); len(rs) > maxTextRunes {
		s = string(rs[:maxTextRunes-1]) + "…"
	}
	return s
}

// sealSecrets masks every secret the bundled patterns find in s. It reads no
// repository's configuration: the board is served to every admitted device,
// and a repository's own file is not one to narrow what is masked. It fails
// closed: text the seal leaves a secret in is described, never kept.
func sealSecrets(s string) string {
	found := secretFindings(s)
	if len(found) == 0 {
		return s
	}
	sealed, _ := scanner.Redact(s, found)
	if len(secretFindings(sealed)) > 0 {
		return termsafe.DescribeRefused(s)
	}
	return sealed
}

// secretFindings is every secret the bundled patterns find in s, the
// identity kinds left to the path redaction.
func secretFindings(s string) []scanner.Finding {
	found := scanner.ScanText(s, scanner.Identity{}, scanner.DefaultPatterns(), nil, abcdhome.Rel())
	return slices.DeleteFunc(found, func(f scanner.Finding) bool { return scanner.IsIdentityKind(f.Kind) })
}

// replaceFold replaces every occurrence of old in s, matched without regard
// to case, with repl. old is ASCII (an object name), so byte offsets in the
// lowered copy are offsets in s.
func replaceFold(s, old, repl string) string {
	lower := strings.ToLower(s)
	if !strings.Contains(lower, old) {
		return s
	}
	var b strings.Builder
	for {
		i := strings.Index(lower, old)
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		b.WriteString(repl)
		s, lower = s[i+len(old):], lower[i+len(old):]
	}
}

// redactModel passes every string reachable from v, a pointer, through r:
// struct fields, slice and array elements, and pointed-to values. The model
// holds no map and no interface, so the walk reaches every string it holds;
// a map or an interface met on the way is a fault in the model's shape, and
// is emptied rather than served unredacted.
func redactModel(r *Redactor, v any) {
	redactValue(r, reflect.ValueOf(v))
}

func redactValue(r *Redactor, v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			redactValue(r, v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if f := v.Field(i); f.CanSet() {
				redactValue(r, f)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			redactValue(r, v.Index(i))
		}
	case reflect.String:
		if v.CanSet() {
			v.SetString(r.Text(v.String()))
		}
	case reflect.Map, reflect.Interface:
		if v.CanSet() {
			v.Set(reflect.Zero(v.Type()))
		}
	}
}
