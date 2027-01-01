package memory

import (
	"strings"
	"testing"
)

// The count of replaced spans the library reports is what was replaced in what
// it wrote: never lower, the scanner's spans and the home sweep's together, and
// nothing for a value a later ingest did not write again.

// The token is FAKE: a ghp_ shape of literal 'A's.
var countedToken = "ghp_" + strings.Repeat("A", 40)

func TestTheCountHoldsTheScannersSpansAndTheHomeSweeps(t *testing.T) {
	// The detector leaves a user name inside a URL's path alone, so a URL
	// naming the caller's user folder is one the sweep alone rewrites.
	t.Setenv("HOME", "/srv/data/zzhomeuser42")
	r, err := newStoreRedactor(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const home = "/Users/zzhomeuser42" // abcd-lint:allow
	line := "see https://ci.example.com/builds" + home + "/log\n"
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"the sweep alone": {line + line + line, 3},
		"both":            {"key " + countedToken + "\n" + line + line + line, 4},
	} {
		before := r.spans
		got, _, err := r.redactText(c.text, "page")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(got, home) || strings.Contains(got, countedToken) {
			t.Fatalf("%s: not replaced:\n%s", name, got)
		}
		if n := r.spans - before; n != c.want {
			t.Errorf("%s: %d spans counted, want %d", name, n, c.want)
		}
	}
}

// A second ingest of a source already held writes the register alone, so the
// source's name, replaced as it was first written, is not counted again.
func TestAnIngestThatWritesOnlyTheRegisterCountsOnlyWhatItWrote(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	src := writeSource(t, repo, countedToken+".md", "Rotate keys every day.\n")
	ingest := func() IngestResult {
		t.Helper()
		res, err := Ingest(IngestRequest{RepoRoot: repo, Source: src, Now: fixedNow,
			Distiller: func(normalised string, _ map[string]any) ([]map[string]any, error) {
				return []map[string]any{{"type": "topic", "domain": "auth", "slug": "keys", "body": normalised}}, nil
			}})
		if err != nil {
			t.Fatalf("ingest: %v", err)
		}
		return res
	}
	if first := ingest(); first.Status != "ingested" || first.Redacted == 0 {
		t.Fatalf("the first ingest: %q, %d replaced", first.Status, first.Redacted)
	}
	if second := ingest(); second.Status != "registry_only" || second.Redacted != 0 {
		t.Errorf("the second ingest: %q, %d replaced", second.Status, second.Redacted)
	}
}
