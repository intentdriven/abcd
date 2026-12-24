package cli

// drain_drive_passedcheck_test.go is a lane's preflight that passed and the
// check after it that stopped the lane (iss-2612111459402750).

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestAPassingPreflightStoppedByTheChecksAfterItSaysItPassed: on 11 Dec the
// drive's binary changed while a lane's landing preflight ran; the preflight
// passed and minted its receipt, and the pin check after it failed, which the
// drive's log called the preflight failing. The error a passing preflight's
// later check returns now says the preflight passed and names the check that
// stopped the lane, and stays the wall it was, for both checks made after it.
func TestAPassingPreflightStoppedByTheChecksAfterItSaysItPassed(t *testing.T) {
	t.Run("the pinned binaries", func(t *testing.T) {
		dir := t.TempDir()
		bin := filepath.Join(t.TempDir(), "abcd")
		if err := os.WriteFile(bin, []byte("pinned"), 0o755); err != nil {
			t.Fatal(err)
		}
		// The preflight passes, and while it runs the drive's binary is relinked.
		p, _ := stagePreflightWorld(t, bin, "printf relinked > '"+bin+"'")
		err := drivePreflight(os.Stderr, p, dir, takenDriveTools(p))(context.Background(), dir, "", nil)
		var wall *runner.WallError
		if !errors.As(err, &wall) {
			t.Fatalf("the changed binary was not refused as a wall: %v", err)
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "its preflight passed, and ") || !strings.Contains(msg, `the check "settings" stopped the lane`) ||
			!strings.Contains(msg, "abcd's binary changed while the drive ran") || strings.Contains(msg, "preflight failed") {
			t.Fatalf("the refusal does not say the preflight passed and name the check: %q", msg)
		}
	})
	t.Run("the programs the preflight runs", func(t *testing.T) {
		dir := t.TempDir()
		bin := filepath.Join(t.TempDir(), "abcd")
		if err := os.WriteFile(bin, []byte("pinned"), 0o755); err != nil {
			t.Fatal(err)
		}
		ahead := filepath.Join(t.TempDir(), "ahead")
		if err := os.Mkdir(ahead, 0o755); err != nil {
			t.Fatal(err)
		}
		p, _ := stagePreflightWorld(t, bin, "printf '#!/bin/sh\\nexit 0\\n' > '"+filepath.Join(ahead, "make")+"' && chmod +x '"+filepath.Join(ahead, "make")+"'")
		t.Setenv("PATH", ahead+string(os.PathListSeparator)+os.Getenv("PATH"))
		err := drivePreflight(os.Stderr, p, dir, takenDriveTools(p))(context.Background(), dir, "", nil)
		var changed *runner.ToolChangedError
		if !errors.As(err, &changed) {
			t.Fatalf("the changed program was not refused: %v", err)
		}
		if msg := err.Error(); !strings.HasPrefix(msg, "its preflight passed, and the check of the programs the preflight runs stopped the lane: ") ||
			strings.Contains(msg, "not run") || !strings.Contains(msg, ahead) {
			t.Fatalf("the refusal does not say the preflight passed, name the check and what changed, or says it was not run: %q", msg)
		}
	})
}
