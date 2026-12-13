package runner

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
)

// The tests in this file hold a --route to what the machine file assigned: a
// command line can be typed by an agent in the person's session as well as by
// the person, so a --route chooses a role's runner and model only among the
// runners the machine file's roles.<role>.runner assigns to that role.

// assignedMachine enables both runners and assigns the implementer alone to
// opencode.
const assignedMachine = `{` + twoModels + `,"roles":{"implementer":{"runner":"opencode"}},` +
	`"runner":{"claude":{},"opencode":{"model":"local/qwen3-coder"}}}`

// TestARouteToARunnerTheMachineDoesNotAssignIsRefused: a --route handing a
// role to an enabled runner the machine file does not assign to that role is
// refused before anything is routed, naming what the file assigns and the key
// that would assign it; a repository's route to the runner assigns nothing.
func TestARouteToARunnerTheMachineDoesNotAssignIsRefused(t *testing.T) {
	cases := []struct {
		name, repo, route, assigned string
	}{
		{"another runner than the role's", "", "implementer=runner:claude", "assigns it to opencode"},
		{"a role the machine assigns no runner", "", "ruthless-reviewer=runner:opencode@local/devstral", "assigns it to no runner"},
		{"a role only the repository routes", `{"roles":{"security-reviewer":{"runner":"opencode"}}}`,
			"security-reviewer=runner:opencode", "assigns it to no runner"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			role, _, _ := strings.Cut(tc.route, "=")
			c := mustLoad(t, assignedMachine, tc.repo)
			before := c.RouteFor(role)
			err := c.Override(flagRoutes(t, tc.route))
			if err == nil {
				t.Fatalf("--route %s admitted", tc.route)
			}
			for _, w := range []string{tc.assigned, "roles." + role + ".runner", abcdhome.Display("config.json"), "nothing was routed"} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not name %q", err, w)
				}
			}
			if got := c.RouteFor(role); got != before || got.Override() != "" {
				t.Fatalf("a refused --route moved the role: %+v, was %+v", got, before)
			}
			if fr := c.FlagRoutes(); fr != nil {
				t.Fatalf("a refused --route was placed: %v", fr)
			}
		})
	}
}

// TestARouteAmongTheAssignedRunnersStillRoutes: a --route naming the runner
// the machine file assigns the role chooses its model for this invocation,
// with or without a model, and does so over a repository route that keeps the
// role on the host.
func TestARouteAmongTheAssignedRunnersStillRoutes(t *testing.T) {
	for _, repo := range []string{"", `{"roles":{"implementer":{"runner":"host"}}}`} {
		for _, text := range []string{"implementer=runner:opencode@local/devstral", "implementer=runner:opencode"} {
			c := mustLoad(t, assignedMachine, repo)
			if err := c.Override(flagRoutes(t, text)); err != nil {
				t.Fatalf("repo %q, --route %s: %v", repo, text, err)
			}
			r := c.RouteFor(roleImplementer)
			if r.Runner != OpenCode || r.Layer != layered.Flag || r.Override() != text {
				t.Fatalf("repo %q, --route %s: route = %+v", repo, text, r)
			}
			want := "local/qwen3-coder"
			if strings.Contains(text, "@") {
				want = "local/devstral"
			}
			if rc, _, _ := c.runnerFor(OpenCode, roleImplementer); rc.Model != want {
				t.Fatalf("repo %q, --route %s: model = %q, want %q", repo, text, rc.Model, want)
			}
		}
	}
}
