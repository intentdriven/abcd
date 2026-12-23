package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// `abcd status` and a release whose plugin catalogue pin is still owed
// (iss-2612222305158750), in a repository with a plugin of its own.

// publishPlugin lands on the default branch at root the files that say a plugin
// archive is published, that v1.9.0 and v1.10.0 are releases, and that the
// catalogue names tag's archive.
func publishPlugin(t *testing.T, root, tag string) {
	t.Helper()
	writeRel(t, root, ".abcd/config/version-location.json", `{"publishes_plugin_archive": true}`)
	writeRel(t, root, ".claude-plugin/plugin.json", `{"name": "example", "repository": "https://github.com/example-org/example-app"}`)
	writeRel(t, root, ".claude-plugin/marketplace.json", `{"plugins": [{"name": "example", "source": {"source": "archive", "url": `+
		`"https://github.com/example-org/example-app/releases/download/`+tag+`/example-plugin-`+tag+`.zip", "sha256": "`+strings.Repeat("0a", 32)+`"}}]}`)
	writeRel(t, root, "CHANGELOG.md", "# Changelog\n\n## [1.10.0] - 2026-01-03\n\n- A change.\n\n## [1.9.0] - 2026-01-02\n\n- A change.\n")
	gitCmd(t, root, "add", "--", ".abcd/config/version-location.json", ".claude-plugin", "CHANGELOG.md")
	gitCmd(t, root, "commit", "-q", "-m", "name "+tag+" in the plugin catalogue")
	gitCmd(t, root, "push", "-q", "origin", "HEAD:refs/heads/main")
}

// pinOwedJSON is the part of --json this names.
type pinOwedJSON struct {
	Owed *struct {
		Release string `json:"release"`
		Names   string `json:"names"`
		Text    string `json:"text"`
	} `json:"pin_owed"`
}

// TestStatusNamesAReleaseWhosePinIsOwed: the summary warns, the listing and
// --json carry the line, and a pin that landed clears all three; the exit stays
// the fetch's.
func TestStatusNamesAReleaseWhosePinIsOwed(t *testing.T) {
	w := newReserveWorld(t)
	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
	standInForge(t, "", false)
	publishPlugin(t, pat, "v1.9.0")
	gitCmd(t, w.origin, "tag", "v1.10.0", "main")

	code, stdout, stderr := reserveRun(t, pat, "status", "--json")
	if code != 0 {
		t.Fatalf("status --json: exit %d, %s", code, stderr)
	}
	var got pinOwedJSON
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, stdout)
	}
	if got.Owed == nil || got.Owed.Release != "v1.10.0" || got.Owed.Names != "v1.9.0" ||
		!strings.Contains(got.Owed.Text, "`abcd launch pin --tag v1.10.0`") {
		t.Fatalf("--json's pin_owed = %+v; want v1.10.0 over v1.9.0 and the command", got.Owed)
	}
	if _, text, _ := reserveRun(t, pat, "status", "--list"); !strings.Contains(text, "  "+got.Owed.Text+"\n") {
		t.Fatalf("status --list:\n%s\nwant the line %q", text, got.Owed.Text)
	}
	if _, text, _ := reserveRun(t, pat, "status"); !strings.Contains(text, "  ! Plugin catalogue behind\n    abcd launch pin --tag v1.10.0\n") {
		t.Fatalf("status:\n%s\nwant the warning and its command", text)
	}

	publishPlugin(t, pat, "v1.10.0")
	for _, args := range [][]string{{"status"}, {"status", "--list"}, {"status", "--json"}} {
		code, text, stderr := reserveRun(t, pat, args...)
		if code != 0 {
			t.Fatalf("%v: exit %d, %s", args, code, stderr)
		}
		if strings.Contains(text, "launch pin") || strings.Contains(text, "pin_owed") {
			t.Errorf("%v speaks of a pin that landed:\n%s", args, text)
		}
	}
}
