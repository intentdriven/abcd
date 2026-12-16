package runner

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

// openCodeSteeringVars are the variables beyond the three configuration ones
// that opencode 1.18 reads its permissions, configuration, model catalogue,
// credentials, plugins or addresses through: OPENCODE_PERMISSION (permission
// rules over its configuration), OPENCODE_TEST_HOME (the home its home
// configuration is read from), OPENCODE_TEST_MANAGED_CONFIG_DIR (the managed
// configuration's directory), OPENCODE_MODELS_PATH and OPENCODE_MODELS_URL
// (the model catalogue, a file or an address, which sets each provider's
// address and the package opencode loads for it), OPENCODE_AUTH_CONTENT (its
// credentials, which can name an address whose configuration it fetches),
// OPENCODE_DB (the database holding its stored permission approvals and
// credentials), OPENCODE_TUI_CONFIG (a configuration file that lists
// plugins), OPENCODE_PLUGIN_META_FILE (the file it rewrites with its plugins'
// records), ANTHROPIC_BASE_URL, OPENAI_BASE_URL and NEON_AI_GATEWAY_BASE_URL
// (where a provider's requests, and its key, go), and
// OPENCODE_REPO_CLONE_GITHUB_BASE_URL (where a GitHub repository it clones is
// fetched from).
var openCodeSteeringVars = []string{"OPENCODE_PERMISSION", "OPENCODE_TEST_HOME", "OPENCODE_TEST_MANAGED_CONFIG_DIR",
	"OPENCODE_MODELS_PATH", "OPENCODE_MODELS_URL", "OPENCODE_AUTH_CONTENT", "OPENCODE_DB", "OPENCODE_TUI_CONFIG",
	"OPENCODE_PLUGIN_META_FILE", "ANTHROPIC_BASE_URL", "OPENAI_BASE_URL", "NEON_AI_GATEWAY_BASE_URL",
	"OPENCODE_REPO_CLONE_GITHUB_BASE_URL"}

// TestAnOpenCodeLaunchCarriesNoSteeringVariable: opencode is started with
// none of openCodeSteeringVars set. A launch, pinned or not, where one is set
// and not empty is refused before anything is launched, naming the variable
// and never its value; one set empty is taken out of the launch's
// environment.
func TestAnOpenCodeLaunchCarriesNoSteeringVariable(t *testing.T) {
	for _, name := range openCodeSteeringVars {
		for _, pinned := range []bool{false, true} {
			t.Run(name+map[bool]string{false: "/unpinned", true: "/pinned"}[pinned], func(t *testing.T) {
				f := newFake(t, "ok", OpenCode)
				t.Setenv("TMPDIR", t.TempDir())
				for _, other := range openCodeSteeringVars {
					t.Setenv(other, "")
				}
				t.Setenv(name, "/home/someone/opencode-steer") // abcd-lint:allow
				o := newOpenCode("openrouter/" + orModel)
				if pinned {
					pin := testPin
					o.pin = &pin
				}
				_, _, err := o.Run(context.Background(), f.request("ruthless-reviewer"))
				var fl *Failure
				if !errors.As(err, &fl) || fl.Reason != ReasonFailed {
					t.Fatalf("err = %v, want a refusal", err)
				}
				for _, want := range []string{name, "unset"} {
					if !strings.Contains(fl.Detail, want) {
						t.Errorf("the refusal does not say %q: %s", want, fl.Detail)
					}
				}
				// Every run is pointed at a sealed file through OPENCODE_CONFIG, so
				// the words speak of the person's variables, not of all of them.
				if !pinned && !strings.Contains(fl.Detail, "with none of your opencode configuration variables set") {
					t.Errorf("the refusal does not say whose variables are left out: %s", fl.Detail)
				}
				if strings.Contains(fl.Detail, "opencode-steer") {
					t.Errorf("the refusal quotes the variable's value: %s", fl.Detail)
				}
				if f.launched(OpenCode) {
					t.Fatal("opencode was launched")
				}
			})
		}
	}
	t.Run("set empty", func(t *testing.T) {
		f := newFake(t, "ok", OpenCode)
		for _, name := range openCodeSteeringVars {
			t.Setenv(name, "")
		}
		if _, _, err := newOpenCode("openrouter/"+orModel).Run(context.Background(), f.request("ruthless-reviewer")); err != nil {
			t.Fatal(err)
		}
		env := envOf(t, f, OpenCode+".env")
		for _, name := range openCodeSteeringVars {
			if _, set := envValue(env, name); set {
				t.Errorf("the launch's environment carries %s", name)
			}
		}
	})
}

// TestTheFakeClearsEveryVariableALaunchRefuses: a machine that exports one of
// the variables an opencode launch refuses (a gateway's address, say) runs the
// fake harnesses with none of them set, so a test that expects a launch gets
// one there as anywhere.
func TestTheFakeClearsEveryVariableALaunchRefuses(t *testing.T) {
	for _, name := range personsConfigVars {
		t.Setenv(name, "set-by-the-machine")
	}
	newFake(t, "ok", OpenCode)
	for _, name := range personsConfigVars {
		if os.Getenv(name) != "" {
			t.Errorf("newFake leaves %s set", name)
		}
	}
}
