package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/gitleaks"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
)

// An exemption written in the branch's text counts for nothing in a review: an
// armed gitleaks is run so that it honours none, and one that cannot run so
// ends the review.

// armGitleaks has the base commit arm gitleaks with a stand-in binary whose
// body is script; $src is the folder it scans, $report its report and $strict
// set when it is told to honour no gitleaks:allow comment.
func armGitleaks(t *testing.T, dir, script string) {
	t.Helper()
	t.Cleanup(scanner.SetDefaultAugmenter(gitleaks.NewAugmenter))
	bin := filepath.Join(t.TempDir(), "gitleaks")
	head := "#!/bin/sh\nsrc=$2\nreport=$6\nstrict=\nfor a in \"$@\"; do [ \"$a\" = --ignore-gitleaks-allow ] && strict=1; done\n"
	if err := os.WriteFile(bin, []byte(head+script), 0o755); err != nil {
		t.Fatal(err)
	}
	onMain(t, dir, map[string]string{".abcd/config/gitleaks.json": `{"schema_version":1,"enabled":true,"path":"` + bin + `"}` + "\n"})
}

func TestLandReviewHonoursNoExemptionInTheBranch(t *testing.T) {
	const value = "zz-exempted-value"
	exempted := "token = " + value + " # gitleaks" + ":allow\n"
	t.Run("masked", func(t *testing.T) {
		dir, _ := landWorld(t)
		// Like gitleaks, the stand-in reports the line only when told to
		// honour no comment.
		armGitleaks(t, dir, `[ -n "$strict" ] && grep -q `+value+` "$src/transcript.txt" && `+
			`printf '[{"RuleID":"generic-api-key","Secret":"`+value+`"}]' > "$report"`+"\nexit 0\n")
		onBranch(t, dir, map[string]string{"tool.conf": exempted})
		f, code, _, stderr := reviewParts(t, dir)
		if code != 0 || f.calls.Load() != 1 {
			t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
		}
		if strings.Contains(sentText(t, f), value) {
			t.Error("the value reached the provider")
		}
	})
	t.Run("a binary that cannot", func(t *testing.T) {
		dir, _ := landWorld(t)
		armGitleaks(t, dir, `[ -n "$strict" ] && exit 126`+"\nexit 0\n")
		onBranch(t, dir, map[string]string{"tool.conf": exempted})
		f, code, _, stderr := reviewParts(t, dir)
		if code != 2 || f.calls.Load() != 0 || !strings.Contains(stderr, "gitleaks") || !strings.Contains(stderr, "nothing was sent") {
			t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
		}
	})
}
