package scanner

import (
	"fmt"
	"os"
	"path/filepath"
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
		if !s.unavailable {
			t.Fatal("expected scanner to fail closed (unavailable=true) when custom pattern count exceeds bound")
		}
	})

	t.Run("regex exceeds length bound", func(t *testing.T) {
		longRe := strings.Repeat("a", 600)
		cfg := fmt.Sprintf(`{"schema_version":1,"patterns":{"too_long":{"regex":%q,"severity":"warn","kind":"token:custom"}}}`, longRe)
		s, err := New(writeConfig(t, cfg))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if !s.unavailable {
			t.Fatal("expected scanner to fail closed (unavailable=true) when custom regex exceeds length bound")
		}
	})

	t.Run("regex exceeds NFA instruction bound", func(t *testing.T) {
		cfg := `{"schema_version":1,"patterns":{"nfa_bomb":{"regex":"(a{100}){100}","severity":"warn","kind":"token:custom"}}}`
		s, err := New(writeConfig(t, cfg))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if !s.unavailable {
			t.Fatal("expected scanner to fail closed (unavailable=true) when custom regex exceeds NFA instruction bound")
		}
	})
}
