package writewall

// Where the tests of the true sandbox make their stand-ins. This one starts no
// sandbox, and every home in it is a stand-in.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

func TestStandInsAreMadeOutsideTheHomeTheBackstopRefuses(t *testing.T) {
	home := standIn(t)
	elsewhere := filepath.Join(filepath.Dir(home), "elsewhere")
	mkdir(t, elsewhere)
	for _, variable := range []string{"TMPDIR", "GOTMPDIR"} {
		t.Run(variable, func(t *testing.T) {
			inside := filepath.Join(home, "tmp")
			mkdir(t, inside)
			t.Setenv("TMPDIR", elsewhere)
			t.Setenv("GOTMPDIR", "")
			t.Setenv(variable, inside)
			gittest.TempOutside(t, home, func() (string, error) { return elsewhere, nil })
			made, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if within(made, home) || !within(made, elsewhere) || within(os.TempDir(), home) {
				t.Errorf("with %s below the home, a test's folder is made at %s", variable, made)
			}
		})
	}
}
