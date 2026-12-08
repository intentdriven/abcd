package runner

// synced_plugins_test.go holds the drive login's account-synced plugins
// (iss-2612081401038761): the harness syncs the plugins a person keeps in their
// account into every login, the drive's own among them, and a launch turns off
// each one it finds there, by name, so none shapes a lane agent unseen.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// syncedBucket is the folder the harness keeps one account's synced plugins in.
const syncedBucket = "00000000-0000-0000-0000-000000000001_00000000-0000-0000-0000-000000000002"

// plantSyncedPlugins lays out a login dir as the harness leaves it once it has
// synced the account's plugins: the bucket's manifest naming some, a folder for
// each of others, and the usage the login's state file records for the rest.
func plantSyncedPlugins(t *testing.T, dir string, manifest, folders, usage []string) {
	t.Helper()
	bucket := filepath.Join(dir, "plugins", "synced", syncedBucket)
	if err := os.MkdirAll(bucket, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plugins", "synced", ".bucket-"+syncedBucket), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var listed []map[string]string
	for _, n := range manifest {
		listed = append(listed, map[string]string{"pluginId": "plugin_x", "name": n, "description": "d"})
	}
	raw, _ := json.Marshal(map[string]any{"lastUpdated": 1, "plugins": listed})
	if err := os.WriteFile(filepath.Join(bucket, "manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, n := range folders {
		meta := filepath.Join(bucket, n, ".claude-plugin")
		if err := os.MkdirAll(meta, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(meta, "plugin.json"), []byte(`{"name":"`+n+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	uses := map[string]any{"cc-plugin-agents-md@builtin": map[string]any{"usageCount": 0}}
	for _, n := range usage {
		uses[n] = map[string]any{"usageCount": 0}
	}
	raw, _ = json.Marshal(map[string]any{"numStartups": 3, "pluginUsage": uses})
	if err := os.WriteFile(filepath.Join(dir, ".claude.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// offPlugins decodes the enabledPlugins of a settings JSON object.
func offPlugins(t *testing.T, settings string) map[string]bool {
	t.Helper()
	var s struct {
		Plugins map[string]bool `json:"enabledPlugins"`
	}
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		t.Fatalf("the settings are one JSON object: %v in %q", err, settings)
	}
	return s.Plugins
}

// TestAWalledLaunchTurnsOffEveryAccountSyncedPlugin: a plugin synced from the account
// into the drive's login, wherever the harness records it, is turned off by name in
// the launch's own settings; a name no plugin could carry is left for the check to
// refuse, and a login holding none carries no settings of the launch's own.
func TestAWalledLaunchTurnsOffEveryAccountSyncedPlugin(t *testing.T) {
	f, c, p := walledFake(t, "ok")
	plantSyncedPlugins(t, p.Dir, []string{"acct-listed", "acct-both"}, []string{"acct-folder", "acct-both"},
		[]string{"acct-used@synced", "persons@a-marketplace", `bad "name@synced`})
	if _, _, err := c.Run(context.Background(), shellRequest(f)); err != nil {
		t.Fatalf("run: %v", err)
	}
	argv := f.argv(t, Claude)
	got := offPlugins(t, argWith(argv, "--settings="))
	want := map[string]bool{"acct-listed@synced": false, "acct-both@synced": false, "acct-folder@synced": false, "acct-used@synced": false}
	if len(got) != len(want) {
		t.Fatalf("the launch turns off %v, want %v", got, want)
	}
	for k := range want {
		if on, named := got[k]; !named || on {
			t.Errorf("%s is turned off by name: %v", k, got)
		}
	}
	if !slices.Contains(argv, "--setting-sources=user") {
		t.Errorf("the profile's own layer still stands: %q", argv)
	}

	f2, c2, _ := walledFake(t, "ok")
	if _, _, err := c2.Run(context.Background(), shellRequest(f2)); err != nil {
		t.Fatalf("run: %v", err)
	}
	if s := argWith(f2.argv(t, Claude), "--settings="); s != "" {
		t.Errorf("a login with no synced plugin carries no settings of the launch's own: %q", s)
	}
}

// TestSyncedPluginsReadsOnlyWhatTheHarnessSynced: a plugin a marketplace installed, a
// built-in, a folder with no plugin manifest, and a link standing in for the synced
// folder are none of them read as synced.
func TestSyncedPluginsReadsOnlyWhatTheHarnessSynced(t *testing.T) {
	dir := t.TempDir()
	plantSyncedPlugins(t, dir, nil, []string{"acct-real"}, []string{"persons@a-marketplace"})
	if err := os.MkdirAll(filepath.Join(dir, "plugins", "synced", syncedBucket, "no-manifest"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := syncedPlugins(dir); !slices.Equal(got, []string{"acct-real"}) {
		t.Fatalf("syncedPlugins = %q", got)
	}

	linked := t.TempDir()
	elsewhere := t.TempDir()
	plantSyncedPlugins(t, elsewhere, []string{"far-away"}, nil, nil)
	if err := os.MkdirAll(filepath.Join(linked, "plugins"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, "plugins", "synced"), filepath.Join(linked, "plugins", "synced")); err != nil {
		t.Fatal(err)
	}
	if got := syncedPlugins(linked); len(got) != 0 {
		t.Fatalf("a linked synced folder is not the login's: %q", got)
	}
}

// TestTheProofNamesAnAccountSyncedPluginAsSynced: a synced plugin the launch still
// loaded is refused, named as synced from the account, with the step that clears it.
func TestTheProofNamesAnAccountSyncedPluginAsSynced(t *testing.T) {
	init := wallInitLine(t)
	init["plugins"] = append(init["plugins"].([]any), map[string]any{
		"name": "acct-plugin", "path": "/profile/plugins/synced/b/acct-plugin", "source": "acct-plugin@synced"})
	err := readWallProof(wallProofStream(init), []string{"Read", "Bash"}, wallInitHome)
	var we *WallError
	if !errors.As(err, &we) || we.Wall != WallPlugins {
		t.Fatalf("the plugins wall refuses it: %v", err)
	}
	for _, says := range []string{"acct-plugin", "synced from the account", "start the drive again"} {
		if !strings.Contains(err.Error(), says) {
			t.Errorf("the refusal says %q: %v", says, err)
		}
	}
}

// TestASessionTurnsOffEveryAccountSyncedPlugin: a session on the same login turns off
// the synced plugins beside the built-ins it names, and its proof names one it still
// loaded as synced from the account.
func TestASessionTurnsOffEveryAccountSyncedPlugin(t *testing.T) {
	s := testSession(t)
	plantSyncedPlugins(t, s.Profile.Dir, []string{"acct-listed"}, []string{"acct-folder"}, nil)
	got := offPlugins(t, after(s.Args(), "--settings"))
	for _, k := range []string{"acct-listed@synced", "acct-folder@synced", "cc-plugin-agents-md@builtin"} {
		if on, named := got[k]; !named || on {
			t.Errorf("%s is turned off by name: %v", k, got)
		}
	}

	init := sessionInit()
	init["plugins"] = []map[string]string{{"name": "acct-listed", "path": "/p/plugins/synced/b/acct-listed", "source": "acct-listed@synced"}}
	_, err := judgeSessionProof(sessionStream(init, true))
	var we *WallError
	if !errors.As(err, &we) || we.Wall != WallPlugins || !strings.Contains(we.Detail, "synced from the account") || !strings.Contains(we.Detail, "acct-listed") {
		t.Fatalf("the session's proof names it as synced: %v", err)
	}
}
