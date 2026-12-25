package cli

// The stand-in home of a gated go test (iss-2612232316506102): the gate, and
// every other command it starts, keeps the real home.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/implement"
)

// standInFor is the stand-in home command is to run under: the one
// implement.TestHomeEnv names where command is `go test` itself, after a -C,
// and "" for every other command.
func standInFor(command []string) string {
	if len(command) < 2 || filepath.Base(command[0]) != "go" {
		return ""
	}
	rest := command[1:]
	switch {
	case rest[0] == "-C" && len(rest) > 2:
		rest = rest[2:]
	case strings.HasPrefix(rest[0], "-C="):
		rest = rest[1:]
	}
	if len(rest) == 0 || rest[0] != "test" {
		return ""
	}
	return os.Getenv(implement.TestHomeEnv)
}

// runGatedTest is runGated with a go test given its stand-in home. env is as
// runGated takes it. It says so when the folder exists after the run, as a test
// running as root can make it, since the next run is then refused.
func runGatedTest(cmd *cobra.Command, command, env []string, stderr io.Writer, started func()) (int, error) {
	standIn := standInFor(command)
	if standIn == "" {
		return runGated(cmd, command, env, stderr, started)
	}
	if env == nil {
		env = os.Environ()
	}
	goBin, err := gatedProgram(command[0])
	if err != nil {
		return 0, err
	}
	env, err = implement.TestEnv(env, goBin)
	if err != nil {
		return 0, err
	}
	code, err := runGated(cmd, command, env, stderr, started)
	if _, statErr := os.Lstat(standIn); statErr == nil {
		fmt.Fprintf(stderr, "abcd implement load --wait: %s, the stand-in home %s names, exists after the go test: something made it, so look at what it holds and remove it, or the next run is refused\n",
			standIn, implement.TestHomeEnv)
	}
	return code, err
}
