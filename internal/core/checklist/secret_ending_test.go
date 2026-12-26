package checklist_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// secret_ending_test.go — a file set aside for a secret, in a write that fails
// (iss-2612241040232726).

// TestAFileSetAsideForASecretIsNamedHoweverTheWriteEnds.
func TestAFileSetAsideForASecretIsNamedHoweverTheWriteEnds(t *testing.T) {
	bad := sample()
	bad.Items[1].Title = "paste " + token()
	for name, tc := range map[string]struct {
		lay  func(t *testing.T) string
		fail []string
	}{
		"the list's write fails": {
			lay: func(t *testing.T) string {
				root := newRepo(t)
				if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
				plant(t, abs(root, liveRel), marshal(t, bad))
				return root
			},
			fail: []string{"write-list"},
		},
		"the copy's write fails": {
			lay: func(t *testing.T) string {
				root := newRepo(t)
				if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
				plant(t, abs(root, liveRel), marshal(t, bad))
				return root
			},
			fail: []string{"write-list-mirror"},
		},
		"a move that cannot be taken back": {
			lay: func(t *testing.T) string {
				root := unmoved(t, sample())
				plant(t, abs(root, liveRel), marshal(t, bad))
				return root
			},
			fail: []string{"mkdir", "put-back"},
		},
		"a change that cannot be taken back after the move": {
			lay: func(t *testing.T) string {
				root := unmoved(t, sample())
				plant(t, abs(root, liveRel), marshal(t, bad))
				return root
			},
			fail: []string{"write-list", "put-back"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := tc.lay(t)
			restore := checklist.SwapStepForTest(func(name string) error {
				if slices.Contains(tc.fail, name) {
					return errStop
				}
				return nil
			})
			defer restore()
			err := checklist.Update(root, keepAsItIs)
			if err == nil || !checklist.Wrote(err) {
				t.Fatalf("the write did not leave a change behind: %v", err)
			}
			if got := strings.Count(err.Error(), "still holds the secret"); got != 1 {
				t.Errorf("the failure says %d times that a file still holds a secret: %v", got, err)
			}
		})
	}
}
