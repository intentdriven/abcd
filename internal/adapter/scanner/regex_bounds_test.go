package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"strings"
	"testing"
)

func TestCustomRegexBoundsFailClosed(t *testing.T) {
	writeConfig := func(t *testing.T, body string) string {
		t.Helper()
		root := t.TempDir()
		cfgDir := filepath.Join(root, ".abcd", "config")
		if err := os.MkdirAll(cfgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cfgDir, "pii.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}

	t.Run("valid custom pattern within bounds works", func(t *testing.T) {
		cfg := `{"schema_version":1,"patterns":{"acme_tok":{"regex":"acme_[a-z0-9]{12}","severity":"warn","kind":"token:custom"}}}`
		s, err := New(writeConfig(t, cfg))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if s.unavailable {
			t.Fatalf("valid custom pattern marked scanner unavailable: %s", s.unavailReason)
		}
	})

	t.Run("too many custom patterns", func(t *testing.T) {
		var b strings.Builder
		b.WriteString(`{"schema_version":1,"patterns":{`)
		for i := 0; i < 65; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `"custom_%02d":{"regex":"tok_%02d_[a-z]{8}","severity":"warn","kind":"token:custom"}`, i, i)
		}
		b.WriteString(`}}`)
		s, err := New(writeConfig(t, b.String()))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if !s.unavailable || !strings.Contains(s.unavailReason, "too many custom patterns") {
			t.Fatalf("got unavailable=%v reason=%q; want too many custom patterns", s.unavailable, s.unavailReason)
		}
	})

	t.Run("regex exceeds length bound", func(t *testing.T) {
		longRe := strings.Repeat("a", 600)
		cfg := fmt.Sprintf(`{"schema_version":1,"patterns":{"too_long":{"regex":%q,"severity":"warn","kind":"token:custom"}}}`, longRe)
		s, err := New(writeConfig(t, cfg))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if !s.unavailable || !strings.Contains(s.unavailReason, "exceeds 512 bytes") {
			t.Fatalf("got unavailable=%v reason=%q; want exceeds 512 bytes", s.unavailable, s.unavailReason)
		}
	})

	t.Run("valid regex exceeds NFA instruction bound", func(t *testing.T) {
		// Verify the pattern itself is valid Go syntax so this test exercises
		// the NFA instruction bound rather than syntax.Parse's repeat-depth cap.
		expr := `(abcdef){1000}`
		if _, err := syntax.Parse(expr, syntax.Perl); err != nil {
			t.Fatalf("test regex must parse cleanly: %v", err)
		}
		cfg := fmt.Sprintf(`{"schema_version":1,"patterns":{"nfa_heavy":{"regex":%q,"severity":"warn","kind":"token:custom"}}}`, expr)
		s, err := New(writeConfig(t, cfg))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if !s.unavailable || !strings.Contains(s.unavailReason, "exceeds complexity bound") {
			t.Fatalf("got unavailable=%v reason=%q; want exceeds complexity bound", s.unavailable, s.unavailReason)
		}
	})
}
