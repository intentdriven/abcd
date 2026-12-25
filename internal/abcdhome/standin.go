package abcdhome

// The stand-in home of a test run (iss-2612232316506102): a test that has set
// no home of its own finds none, so what it reads or writes by way of HOME is
// not the person's. A full path into the person's folders is not covered. Go's
// own folders, GOENV among them, stay the person's, even for a test that sets a
// HOME of its own, so a test must not run `go env -w`, `go install` or `go
// clean`.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// LoadCheckHomeEnv names, under a stand-in home, the home a test harness's own
// load check is to read: the one the stand-in replaced, as MachineHome
// answered it there. Nothing else reads it.
const LoadCheckHomeEnv = "ABCD_LOAD_CHECK_HOME"

// goFolderNames are Go's own places that follow HOME unless each is named.
var goFolderNames = []string{"GOCACHE", "GOMODCACHE", "GOPATH", "GOENV"}

// leadBackNames are variables that reach the person's folders whatever HOME
// says, and there may be others: the two that name a home to MachineHome; the
// XDG folders for settings, data, state and programs; git's global settings
// file; and the settings folders of the harness and of gh.
var leadBackNames = []string{PersonHomeEnv, StageHomeEnv,
	"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_BIN_HOME",
	"GIT_CONFIG_GLOBAL", "CLAUDE_CONFIG_DIR", "GH_CONFIG_DIR"}

// goEnvWait bounds the one `go env` that answers them.
const goEnvWait = 30 * time.Second

// GoFolders is where the go program goBin keeps its caches, its path and its
// settings file under env, as NAME to value. It is asked before env's HOME is
// replaced, in the temporary directory and with no other toolchain, so no
// module's go.mod is read and nothing is fetched to answer.
func GoFolders(goBin string, env []string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), goEnvWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, goBin, append([]string{"env", "-json"}, goFolderNames...)...)
	cmd.Dir = os.TempDir()
	cmd.Env = append(slices.Clone(env), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go env did not say where Go's folders are: %w", err)
	}
	var folders map[string]string
	if err := json.Unmarshal(out, &folders); err != nil {
		return nil, fmt.Errorf("go env did not say where Go's folders are: %w", err)
	}
	return folders, nil
}

// StandInEnv is env with HOME standIn: Go's folders pinned as folders has them,
// XDG_CACHE_HOME pinned where it is unset (the command package's TestMain,
// internal/surface/cli/testtemp_test.go, makes its temporary folder there when
// the one it was given will not do), LoadCheckHomeEnv naming the home
// replaced, and leadBackNames taken out. Go's folders must have been asked
// before, since GOENV follows one of them on Linux.
func StandInEnv(env []string, standIn string, folders map[string]string) []string {
	was := map[string]string{}
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		was[name] = value
	}
	set := map[string]string{"HOME": standIn}
	for _, name := range goFolderNames {
		if v := folders[name]; v != "" {
			set[name] = v
		}
	}
	if home := was["HOME"]; home != standIn {
		// For the command package's TestMain; Go's own cache is pinned by name.
		if was["XDG_CACHE_HOME"] == "" && filepath.IsAbs(home) {
			set["XDG_CACHE_HOME"] = filepath.Join(home, ".cache")
		}
		if person := was[PersonHomeEnv]; filepath.IsAbs(person) && was[StageHomeEnv] == home {
			home = filepath.Clean(person)
		}
		set[LoadCheckHomeEnv] = home
	}
	out := make([]string, 0, len(env)+len(set))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if _, replaced := set[name]; !replaced && !slices.Contains(leadBackNames, name) {
			out = append(out, kv)
		}
	}
	for _, name := range append([]string{"HOME", "XDG_CACHE_HOME", LoadCheckHomeEnv}, goFolderNames...) {
		if v, ok := set[name]; ok {
			out = append(out, name+"="+v)
		}
	}
	return out
}
