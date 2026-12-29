package gitleaks

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// argsBinary is a stand-in gitleaks that writes its arguments beside itself,
// one a line, and finds nothing.
func argsBinary(t *testing.T) (bin string, args func() []string) {
	t.Helper()
	dir := t.TempDir()
	bin = filepath.Join(dir, "gitleaks")
	log := filepath.Join(dir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + log + "'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, func() []string {
		t.Helper()
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}
}

// An augmenter told to honour no exemption runs gitleaks with the flag that
// ignores a gitleaks:allow comment.
func TestWithoutExemptionsRunsIgnoringAllow(t *testing.T) {
	const flag = "--ignore-gitleaks-allow"
	bin, args := argsBinary(t)
	a := &Adapter{LookPath: func(string) (string, error) { return bin, nil }, Runner: execRunner{}}
	plain := &Augmenter{adapter: a, repoRoot: t.TempDir(), cfg: Config{Enabled: true}}

	plain.Scan("some text\n", "t")
	if err := plain.Available(); err != nil {
		t.Fatal(err)
	}
	if got := args(); slices.Contains(got, flag) {
		t.Errorf("a plain run passes %s: %v", flag, got)
	}
	strict := plain.WithoutExemptions()
	strict.Scan("some text\n", "t")
	if err := strict.Available(); err != nil {
		t.Fatal(err)
	}
	if got := args(); !slices.Contains(got, flag) {
		t.Errorf("the run lacks %s: %v", flag, got)
	}
	plain.Scan("some text\n", "t")
	if got := args(); slices.Contains(got, flag) {
		t.Errorf("the plain augmenter was changed: %v", got)
	}
}

// A runner that cannot be told to honour none is not run without that.
func TestWithoutExemptionsRefusesARunnerThatCannot(t *testing.T) {
	runner := &fakeRunner{}
	a := &Adapter{LookPath: foundLookPath(t), Runner: runner}
	g := (&Augmenter{adapter: a, repoRoot: t.TempDir(), cfg: Config{Enabled: true}}).WithoutExemptions()
	g.Scan("some text\n", "t")
	if g.Available() == nil || runner.called {
		t.Errorf("Available = %v, runner called = %v; want a failure and no run", g.Available(), runner.called)
	}
}
