package checklist_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tracked_env_test.go — git's pathspec settings in the caller's environment
// change nothing about the answer to what abcd asks git of the checklist's
// files.

func TestPathspecSettingsDoNotChangeGitsAnswer(t *testing.T) {
	for name, set := range map[string][]string{
		"literal":          {"GIT_LITERAL_PATHSPECS"},
		"glob":             {"GIT_GLOB_PATHSPECS"},
		"no glob":          {"GIT_NOGLOB_PATHSPECS"},
		"any case":         {"GIT_ICASE_PATHSPECS"},
		"literal and glob": {"GIT_LITERAL_PATHSPECS", "GIT_GLOB_PATHSPECS"},
	} {
		for _, tracked := range []bool{true, false} {
			what := name + ", untracked"
			if tracked {
				what = name + ", tracked"
			}
			t.Run(what, func(t *testing.T) {
				repo, root := gitCheckout(t, "")
				if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
				if tracked {
					repo.Git("add", "-f", liveRel)
				}
				for _, v := range set {
					t.Setenv(v, "1")
				}
				res := checklist.Read(root)
				err := addEntry(root, "added")
				if tracked {
					if !strings.Contains(res.Reason, "checklist.live.json is tracked by git") {
						t.Errorf("the read = %s", res.Reason)
					}
					if !errors.Is(err, checklist.ErrTracked) {
						t.Errorf("a write = %v, want ErrTracked", err)
					}
					return
				}
				if res.Source != checklist.FromFile || res.Warn {
					t.Errorf("the read = %+v", res)
				}
				if err != nil {
					t.Errorf("a write = %v", err)
				}
			})
		}
	}
}
