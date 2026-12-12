package runner

// synced_plugins_resync_test.go is iss-2612111513031501: on 11 Dec a drive of
// v0.18.2 refused at its first live launch, after the account's synced plugins
// changed, with the plugins check's generic refusal. v0.18.2 knew nothing of
// account-synced plugins: it turned none off and refused every plugin not the
// harness's own in those words. v0.18.3 (iss-2612081401038761) turns off each one
// it finds in the login at every launch and names one still loaded as synced.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// plantUploadedPlugin lays out one plugin the harness has synced from the
// account's own uploads into the login at dir, as it left the drive's login on
// 11 Dec: the bucket's manifest naming it with its marketplace, its install
// record beside the manifest, its folder, and its use under the synced source.
func plantUploadedPlugin(t *testing.T, dir, name string) {
	t.Helper()
	plantSyncedPlugins(t, dir, nil, []string{name}, []string{name + "@synced"})
	bucket := filepath.Join(dir, "plugins", "synced", syncedBucket)
	raw, _ := json.Marshal(map[string]any{"lastUpdated": 2, "plugins": []map[string]string{{
		"pluginId": "plugin_y", "name": name, "version": "0001", "marketplaceName": "My Uploads",
		"installationPreference": "available", "marketplaceKind": "account_uploads"}}})
	if err := os.WriteFile(filepath.Join(bucket, "manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	meta, _ := json.Marshal(map[string]string{"server_plugin_id": "plugin_y", "marketplace_name": "My Uploads",
		"installation_preference": "available", "marketplace_kind": "account_uploads"})
	if err := os.WriteFile(filepath.Join(bucket, name+".meta.json"), meta, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestAPluginSyncedAfterTheDrivesFirstLaunchIsTurnedOffAtTheNext: a login that held
// no synced plugin at the drive's first launch, and into which the harness then
// synced one from the account's uploads, has that plugin turned off by name at the
// next launch, read again just before it; a stage whose start-up report still names
// it loaded is refused as synced from the account, not as a plugin of unknown origin;
// and a plugin neither the harness's own nor synced is still refused as before.
func TestAPluginSyncedAfterTheDrivesFirstLaunchIsTurnedOffAtTheNext(t *testing.T) {
	f, c, p := walledFake(t, "ok")
	if _, _, err := c.Run(context.Background(), shellRequest(f)); err != nil {
		t.Fatalf("the first launch: %v", err)
	}
	if s := argWith(f.argv(t, Claude), "--settings="); s != "" {
		t.Fatalf("the first launch, on a login holding no synced plugin, carries settings: %q", s)
	}

	plantUploadedPlugin(t, p.Dir, "made-up-upload")
	if _, _, err := c.Run(context.Background(), shellRequest(f)); err != nil {
		t.Fatalf("the next launch: %v", err)
	}
	if off, named := offPlugins(t, argWith(f.argv(t, Claude), "--settings="))["made-up-upload@synced"]; !named || off {
		t.Fatalf("the plugin synced since the first launch is not turned off at the next")
	}

	report := func(source string) []byte {
		raw, _ := json.Marshal(map[string]any{"type": "system", "subtype": "init", "plugins": []map[string]string{
			{"name": "made-up-upload", "path": filepath.Join(p.Dir, "plugins", "synced", syncedBucket, "made-up-upload"), "source": source}}})
		return raw
	}
	refused, _ := judgeStagePlugins(report("made-up-upload@synced"))
	var we *WallError
	if !errors.As(refused, &we) || we.Wall != WallPlugins || !strings.Contains(refused.Error(), "synced from the account") {
		t.Fatalf("a synced plugin still loaded is not named as synced: %v", refused)
	}
	refused, _ = judgeStagePlugins(report("made-up-upload@a-marketplace"))
	if !errors.As(refused, &we) || !strings.Contains(refused.Error(), "which is not the harness's own") {
		t.Fatalf("a plugin from a marketplace is not refused as before: %v", refused)
	}
}
