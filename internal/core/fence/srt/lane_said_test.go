//go:build darwin || linux

package srt

import (
	"go/build"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestTheFencedLaneNamesTheRuntimeItRanAgainst: the one found and the one
// abcd names as tested, so a pass on another version reads as that.
func TestTheFencedLaneNamesTheRuntimeItRanAgainst(t *testing.T) {
	line := RuntimeLineForTest(fence.Evidence{Version: "0.0.79"})
	if !strings.Contains(line, "0.0.79") || !strings.Contains(line, TestedVersion) {
		t.Errorf("it says %q", line)
	}
	if line := RuntimeLineForTest(fence.Evidence{}); line != "" {
		t.Errorf("with no runtime found it says %q", line)
	}
}

// TestTheFencedLaneSaysWhetherItRanOnEverySystem: a system with no lane of its
// own would otherwise pass it without a word, ABCD_FENCE_REQUIRE or not.
func TestTheFencedLaneSaysWhetherItRanOnEverySystem(t *testing.T) {
	main := regexp.MustCompile(`(?m)^func TestMain\(`)
	for _, system := range []string{"darwin", "linux"} {
		ctx := build.Default
		ctx.GOOS, ctx.BuildTags = system, []string{"fence"}
		pkg, err := ctx.ImportDir(".", 0)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, f := range slices.Concat(pkg.TestGoFiles, pkg.XTestGoFiles) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			found += len(main.FindAll(src, -1))
		}
		if found != 1 {
			t.Errorf("on %s the fenced lane has %d TestMain, want the one that says it was skipped", system, found)
		}
	}
}
