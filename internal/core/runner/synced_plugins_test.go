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
	"strconv"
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
	if got, err := syncedPlugins(dir); err != nil || !slices.Equal(got, []string{"acct-real"}) {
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
	if got, _ := syncedPlugins(linked); len(got) != 0 {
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
	read, err := SyncedPlugins(s.Profile.Dir)
	if err != nil {
		t.Fatal(err)
	}
	s.SyncedPlugins = read
	got := offPlugins(t, after(s.Args(), "--settings"))
	for _, k := range []string{"acct-listed@synced", "acct-folder@synced", "cc-plugin-agents-md@builtin"} {
		if on, named := got[k]; !named || on {
			t.Errorf("%s is turned off by name: %v", k, got)
		}
	}

	init := sessionInit()
	init["plugins"] = []map[string]string{{"name": "acct-listed", "path": "/p/plugins/synced/b/acct-listed", "source": "acct-listed@synced"}}
	_, err = judgeSessionProof(sessionStream(init, true))
	var we *WallError
	if !errors.As(err, &we) || we.Wall != WallPlugins || !strings.Contains(we.Detail, "synced from the account") || !strings.Contains(we.Detail, "acct-listed") {
		t.Fatalf("the session's proof names it as synced: %v", err)
	}
}

// TestPastTheCapAWalledLaunchStartsNothing: a login naming more synced plugins than a
// launch turns off by name refuses the stage before it starts, saying so, rather than
// turning off some and loading the rest; at the cap it starts.
func TestPastTheCapAWalledLaunchStartsNothing(t *testing.T) {
	names := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = "acct-" + strconv.Itoa(i)
		}
		return out
	}
	f, c, p := walledFake(t, "ok")
	plantSyncedPlugins(t, p.Dir, names(syncedPluginCap), nil, nil)
	if _, _, err := c.Run(context.Background(), shellRequest(f)); err != nil {
		t.Fatalf("at the cap the stage starts: %v", err)
	}
	if got := offPlugins(t, argWith(f.argv(t, Claude), "--settings=")); len(got) != syncedPluginCap {
		t.Fatalf("every one is turned off: %d", len(got))
	}

	f2, c2, p2 := walledFake(t, "ok")
	plantSyncedPlugins(t, p2.Dir, names(syncedPluginCap+1), nil, nil)
	_, _, err := c2.Run(context.Background(), shellRequest(f2))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonRefused || !strings.Contains(err.Error(), strconv.Itoa(syncedPluginCap)) ||
		!strings.Contains(err.Error(), "synced from the account") {
		t.Fatalf("past the cap the stage is refused, naming the cap: %v", err)
	}
	if f2.launched(Claude) {
		t.Fatal("no launch started past the cap")
	}
	if _, err := syncedPlugins(p2.Dir); err == nil {
		t.Fatal("syncedPlugins refuses past the cap")
	}
}

// TestAStageThatLoadedAPluginNotTheHarnessOwnFails: each stage judges the plugins its
// own start-up report names as the proof does, so a plugin synced into the login after
// the proof never does a stage's work unseen; a built-in passes.
func TestAStageThatLoadedAPluginNotTheHarnessOwnFails(t *testing.T) {
	for _, c := range []struct {
		name, plugin, source, says string
	}{
		{"synced from the account", "acct-late", "acct-late@synced", "synced from the account"},
		{"from a marketplace", "persons-plugin", "persons-plugin@a-marketplace", "not the harness's own"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out := []byte(`{"type":"system","subtype":"init","model":"claude-opus-4-6","session_id":"s","plugins":[` +
				`{"name":"cc-plugin-agents-md","path":"builtin","source":"cc-plugin-agents-md@builtin"},` +
				`{"name":"` + c.plugin + `","path":"/p/plugins/x/` + c.plugin + `","source":"` + c.source + `"}]}` + "\n" +
				`{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"s"}` + "\n")
			err, _ := judgeStagePlugins(out)
			var we *WallError
			if !errors.As(err, &we) || we.Wall != WallPlugins || !strings.Contains(err.Error(), c.plugin) || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("the stage's plugins are refused by name: %v", err)
			}
		})
	}
	builtin := []byte(`{"type":"system","subtype":"init","plugins":[{"name":"cc-plugin-agents-md","path":"builtin","source":"cc-plugin-agents-md@builtin"}]}` + "\n")
	if refused, unjudged := judgeStagePlugins(builtin); refused != nil || unjudged != nil {
		t.Fatalf("a built-in passes: %v %v", refused, unjudged)
	}
}

// TestAWalledStageThatLoadedASyncedPluginIsAFailedStage: the stage's launch finished,
// but its start-up report names a synced plugin, so the run fails closed as refused.
func TestAWalledStageThatLoadedASyncedPluginIsAFailedStage(t *testing.T) {
	f, c, _ := walledFake(t, "init-synced-plugin")
	_, _, err := c.Run(context.Background(), shellRequest(f))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonRefused || !strings.Contains(err.Error(), "synced from the account") {
		t.Fatalf("the stage is refused: %v", err)
	}
}

// TestPastTheCapTheLimitProbeStartsNothing: the probe is a walled launch too, and past
// the cap it starts nothing rather than launching with the synced plugins left on.
func TestPastTheCapTheLimitProbeStartsNothing(t *testing.T) {
	f, c, p := walledFake(t, "probe-ok")
	plantSyncedPlugins(t, p.Dir, func() []string {
		out := make([]string, syncedPluginCap+1)
		for i := range out {
			out[i] = "acct-" + strconv.Itoa(i)
		}
		return out
	}(), nil, nil)
	ok, fl := c.probeLimit(context.Background(), p.Ledger, "probe-model")
	if ok || fl == nil || fl.Reason != ReasonRefused || !strings.Contains(fl.Detail, strconv.Itoa(syncedPluginCap)) {
		t.Fatalf("past the cap the probe is refused, naming the cap: %v %v", ok, fl)
	}
	if f.launched(Claude) {
		t.Fatal("no probe launch started past the cap")
	}
}

// TestASessionBuildsItsSettingsFromTheListItRead: the session's settings turn off the
// list its start read, never a second read of the login, so a login crossing the cap
// after the start's read cannot leave a synced plugin on; past the cap the read refuses.
func TestASessionBuildsItsSettingsFromTheListItRead(t *testing.T) {
	s := testSession(t)
	s.SyncedPlugins = []string{"acct-read"}
	got := offPlugins(t, string(s.Settings()))
	if on, named := got["acct-read@synced"]; !named || on {
		t.Fatalf("the list read is turned off: %v", got)
	}
	plantSyncedPlugins(t, s.Profile.Dir, nil, []string{"acct-later"}, nil)
	if _, named := offPlugins(t, string(s.Settings()))["acct-later@synced"]; named {
		t.Fatal("the settings come from the list read, not a second read of the login")
	}
	many := make([]string, syncedPluginCap+1)
	for i := range many {
		many[i] = "acct-" + strconv.Itoa(i)
	}
	plantSyncedPlugins(t, s.Profile.Dir, many, nil, nil)
	if _, err := SyncedPlugins(s.Profile.Dir); err == nil || !strings.Contains(err.Error(), strconv.Itoa(syncedPluginCap)) {
		t.Fatalf("past the cap the read refuses: %v", err)
	}
}

// TestAStageWhosePluginsGoUnjudgedFails: a start-up report that cannot be read, one
// that names no plugins, and no report at all each leave the stage's plugins unjudged,
// and the stage fails as the proof would; a stage that failed for its own reason first
// keeps that reason.
func TestAStageWhosePluginsGoUnjudgedFails(t *testing.T) {
	result := `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"s"}` + "\n"
	for _, c := range []struct{ name, out, says string }{
		{"an init that cannot be read", `{"type":"system","subtype":"init","plugins":"acct-late"}` + "\n" + result, "could not be read"},
		{"an init naming no plugins", `{"type":"system","subtype":"init","model":"m"}` + "\n" + result, "did not report its plugins"},
		{"no init at all", result, "no start-up report"},
	} {
		t.Run(c.name, func(t *testing.T) {
			refused, unjudged := judgeStagePlugins([]byte(c.out))
			var we *WallError
			if refused != nil || !errors.As(unjudged, &we) || we.Wall != WallPlugins || !strings.Contains(we.Detail, c.says) {
				t.Fatalf("unjudged, saying %q: %v %v", c.says, refused, unjudged)
			}
		})
	}
	for mode, says := range map[string]string{"init-no-plugins": "did not report its plugins", "init-unreadable-plugins": "could not be read", "no-init": "no start-up report"} {
		t.Run("a walled stage in mode "+mode, func(t *testing.T) {
			f, c, _ := walledFake(t, mode)
			_, _, err := c.Run(context.Background(), shellRequest(f))
			var fl *Failure
			if !errors.As(err, &fl) || fl.Reason != ReasonRefused || !strings.Contains(err.Error(), says) {
				t.Fatalf("the stage is refused, saying %q: %v", says, err)
			}
		})
	}
	t.Run("a stage that failed first keeps its reason", func(t *testing.T) {
		f, c, _ := walledFake(t, "no-init-unparsable")
		_, _, err := c.Run(context.Background(), shellRequest(f))
		var fl *Failure
		if !errors.As(err, &fl) || fl.Reason != ReasonUnparsable {
			t.Fatalf("its own reason stands: %v", err)
		}
	})
}
