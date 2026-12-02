package runner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestAWalledLaunchTellsItsHooksItsRole: the role a stage runs reaches its
// hooks as one more sealed variable, so the stop hook reads an implementer's
// closing text for findings and leaves any other role's alone
// (spc-2611252115253843 step 2).
func TestAWalledLaunchTellsItsHooksItsRole(t *testing.T) {
	for _, role := range []string{"implementer", "ruthless-reviewer"} {
		f, c, _ := walledFake(t, "ok")
		req := shellRequest(f)
		req.Role = role
		if _, _, err := c.Run(context.Background(), req); err != nil {
			t.Fatalf("run: %v", err)
		}
		raw, err := os.ReadFile(filepath.Join(f.log, "claude.env"))
		if err != nil {
			t.Fatal(err)
		}
		if env := strings.Split(string(raw), "\n"); !slices.Contains(env, StageRoleEnv+"="+role) {
			t.Errorf("the hooks' environment lacks %s=%s", StageRoleEnv, role)
		}
	}
}
