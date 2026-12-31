package checklist_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// undo_names_test.go — after an undo that stops half way, each stamped name a
// message gives has a file under it (iss-2612241040232726).

var stampedName = regexp.MustCompile(`checklist\.(kept|taken|unreadable)-[0-9]{8}T[0-9]{6}Z(-[0-9]+)?\.json`)

// namesGone is the stamped names text gives that the tier no longer holds.
func namesGone(t *testing.T, root, text string) []string {
	t.Helper()
	there := tierFiles(t, root)
	var gone []string
	for _, name := range stampedName.FindAllString(text, -1) {
		if _, ok := there[name]; !ok {
			gone = append(gone, name)
		}
	}
	return gone
}

func TestAHalfUndoneMoveNamesNoFileThatIsGone(t *testing.T) {
	withoutGit(t)
	starts := map[string]func(string) []string{
		"a write": func(root string) []string {
			if err := addEntry(root, "added"); err != nil {
				return []string{err.Error()}
			}
			return nil
		},
		"a session start": func(root string) []string {
			beside, err := checklist.Protect(context.Background(), root)
			if err != nil {
				return []string{err.Error(), beside.Differed()}
			}
			return nil
		},
	}
	for what, lay := range movingFixtures() {
		for via, start := range starts {
			for stop := 1; ; stop++ {
				root := lay(t)
				backs := 0
				restore := checklist.SwapStepForTest(func(name string) error {
					switch name {
					case "mkdir":
						return errStop
					case "put-back":
						if backs++; backs == stop {
							return errStop
						}
					}
					return nil
				})
				said := start(root)
				restore()
				if backs < stop {
					break
				}
				for _, text := range said {
					if gone := namesGone(t, root, text); len(gone) > 0 {
						t.Errorf("%s, %s, put-back %d names %v, which are not there: %s", what, via, stop, gone, text)
					}
				}
			}
		}
	}
}
