//go:build darwin || linux

package srt

import (
	"go/build"
	"os"
	"regexp"
	"slices"
	"testing"
)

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
