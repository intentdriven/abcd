//go:build live

package runner

// The live proof of iss-2612160104546713's grant, against the opencode on PATH:
// it asks opencode for the rules a run has with and without the grant, over
// configurations a person might keep, and calls no model. Nothing runs it by
// default; opencode_session_live_test.go proves a whole session:
//
//	GOFLAGS=-trimpath go test -tags live -count=1 -v -run TestLiveOpenCode ./internal/core/runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLiveOpenCodeGrantStandsBesideThePersonsRules(t *testing.T) {
	needOpenCode(t)
	o := newOpenCode("")
	bin, err := o.launch.admit(OpenCode, "opencode", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, own string
		// folder is what the run's folder comes to: "refused" for a run that
		// is not started over a denial, "undecided" for one not started since
		// a later rule decides over the grant; other is what a folder beside
		// it comes to.
		folder, other string
		// home is the person's ~/.opencode/opencode.json, "" for none.
		home string
	}{
		{"no rules", `{}`, "allow", "ask", ""},
		{"asked in one word", `{"permission":{"external_directory":"ask"}}`, "allow", "ask", ""},
		{"allowed in one word", `{"permission":{"external_directory":"allow"}}`, "allow", "allow", ""},
		{"everything allowed", `{"permission":"allow"}`, "allow", "allow", ""},
		{"denied in one word", `{"permission":{"external_directory":"deny"}}`, "refused", "", ""},
		{"everything denied", `{"permission":{"*":"deny"}}`, "refused", "", ""},
		{"denied by the old tools map", `{"tools":{"external_directory":false}}`, "refused", "", ""},
		{"another folder denied", `{"permission":{"external_directory":{"*/beside/*":"deny"}}}`, "allow", "deny", ""},
		{"asked for the agent", `{"agent":{"build":{"permission":{"external_directory":"ask"}}}}`, "undecided", "", ""},
		{"denied for the agent", `{"agent":{"build":{"permission":{"external_directory":"deny"}}}}`, "refused", "", ""},
		{"asked in the home file", `{}`, "undecided", "", `{"permission":{"external_directory":"ask"}}`},
		{"denied in the home file", `{}`, "refused", "", `{"permission":{"external_directory":"deny"}}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			repo, lane, beside := filepath.Join(root, "repo"), filepath.Join(root, "lane"), filepath.Join(root, "beside")
			scratchOpenCode(t, c.own)
			if c.home != "" {
				dir := filepath.Join(os.Getenv("HOME"), ".opencode")
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(c.home), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for _, d := range []string{repo, lane, beside} {
				if err := os.MkdirAll(d, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			req := Request{Role: "live-check", Dir: repo, Brief: filepath.Join(lane, "brief.md"), Receipt: filepath.Join(lane, "receipt.json")}
			folders := handoffFolders(req)
			cfg, err := o.sealedConfig("")
			if err != nil {
				t.Fatal(err)
			}
			s, err := o.seal(req, cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(s.dir)
			before, err := o.rules(context.Background(), bin, s.env(), repo, buildAgent)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Permission, err = grants(folders, before.Permission)
			if c.folder == "refused" {
				if err == nil {
					t.Fatal("a folder the person denies was not refused")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := s.write(cfg); err != nil {
				t.Fatal(err)
			}
			after, err := o.rules(context.Background(), bin, s.env(), repo, buildAgent)
			if err != nil {
				t.Fatal(err)
			}
			if err := granted(folders, after.Permission); (err != nil) != (c.folder == "undecided") {
				t.Fatalf("the run's folder comes to %s (%v), want %s", ruling(after.Permission, lane), err, c.folder)
			} else if err != nil {
				return
			}
			for _, d := range []string{beside, root, filepath.Join(lane, "sub")} {
				if got, was := ruling(after.Permission, d), ruling(before.Permission, d); got != was {
					t.Errorf("the grant changed %s from %s to %s", d, was, got)
				}
			}
			if got := ruling(after.Permission, beside); got != c.other {
				t.Errorf("a folder beside it comes to %s, want %s", got, c.other)
			}
		})
	}
}
