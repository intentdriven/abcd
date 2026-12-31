package checklist_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_stops_test.go — a write stopped or failed between any two of its steps
// leaves no file kept beside that nothing names (iss-2612241040232726).

func stopFixtures() map[string]func(*testing.T) string {
	secret := listAt("10", entry("held-back", "paste "+token(), checklist.Working))
	return map[string]func(*testing.T) string{
		"two lists that differ": movingFixtures()["two lists that differ"],
		"a list holding a secret beside the old name": func(t *testing.T) string {
			root := unmoved(t, listAt("20", entry("first", "First", checklist.Working)))
			plant(t, abs(root, liveRel), marshal(t, secret))
			return root
		},
		"a list holding a secret beside the folder": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("20", entry("first", "First", checklist.Working))); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, liveRel), marshal(t, secret))
			return root
		},
		"a list and a copy that differ beside the folder": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("20", open("x", "Ours"))); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, mirrorRel), marshal(t, listAt("10", open("x", "Theirs"))))
			return root
		},
		"a list alone that cannot be read": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("20", open("first", "First"))); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(abs(root, mirrorRel)); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, liveRel), []byte("{ torn"))
			return root
		},
		"a record the reader refuses": func(t *testing.T) string {
			root := twoLists("10", "20")(t)
			plant(t, abs(root, checklist.UntoldRelPath), []byte("{ not a record"))
			return root
		},
	}
}

// saidBy is everything a write's notice can carry.
func saidBy(kept string, b checklist.Beside, err error) string {
	said := kept + " " + strings.Join(b.Aside, " ") + " " + b.Differed() + " " + b.SecretHeld()
	if err != nil {
		said += " " + err.Error()
	}
	return said
}

// nothingUnsaid reads and writes root after a stop and fails for each file kept
// beside that neither the stop, the read nor that write names.
func nothingUnsaid(t *testing.T, root, said string) {
	t.Helper()
	said += " " + checklist.Read(root).Reason
	anHourOn(t, root)
	releasedCleanup(t, root)
	var beside checklist.Beside
	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		c := res.Checklist
		if res.Source == checklist.FromNothing {
			c = listAt("40")
		}
		c.UpdatedAt = "2026-12-25T11:00:00Z"
		c.Items = append(c.Items, entry("later", "Later", checklist.Working))
		return c, nil
	}, &beside)
	said += " " + saidBy(kept, beside, err) + " " + checklist.Read(root).Reason
	secretKept := false
	for name, data := range tierFiles(t, root) {
		if !strings.HasPrefix(name, "checklist.kept-") && !strings.HasPrefix(name, "checklist.unreadable-") &&
			!strings.HasPrefix(name, "checklist.taken-") {
			continue
		}
		if !strings.Contains(said, name) {
			t.Errorf("%s is kept and nothing names it\nsaid: %s", name, said)
		}
		secretKept = secretKept || strings.HasPrefix(name, "checklist.unreadable-") && strings.Contains(data, token())
	}
	if secretKept && !strings.Contains(said, "A secret is why ") {
		t.Errorf("a file kept for its secret is not said to hold one\nsaid: %s", said)
	}
}

func TestEveryStopLeavesNothingKeptUnsaid(t *testing.T) {
	withoutGit(t)
	for what, lay := range stopFixtures() {
		steps := stepsOfAWrite(t, lay(t))
		for stop, name := range steps {
			t.Run(fmt.Sprintf("%s/killed before %d %s", what, stop, name), func(t *testing.T) {
				root := lay(t)
				if !stoppedBefore(t, stop, func() error { return addEntry(root, "added") }) {
					t.Fatal("the write ended before it reached the step to be killed at")
				}
				nothingUnsaid(t, root, "")
			})
			t.Run(fmt.Sprintf("%s/failed at %d %s and not taken back", what, stop, name), func(t *testing.T) {
				root := lay(t)
				n := 0
				restore := checklist.SwapStepForTest(func(s string) error {
					if s == "put-back" {
						return errStop
					}
					n++
					if n == stop+1 {
						return errStop
					}
					return nil
				})
				var beside checklist.Beside
				kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
					c := res.Checklist
					if res.Source == checklist.FromNothing {
						c = listAt("40")
					}
					c.Items = append(c.Items, entry("added", "Added", checklist.Working))
					return c, nil
				}, &beside)
				restore()
				said := ""
				if err != nil {
					said = err.Error()
				} else {
					said = saidBy(kept, beside, nil)
					checklist.Told(root, beside)
				}
				nothingUnsaid(t, root, said)
			})
		}
	}
}
