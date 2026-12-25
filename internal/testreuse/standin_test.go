package testreuse

import (
	"os"
	"testing"
)

// homeFixtureTest holds a fixture test to the HOME the stage was told to give
// it, on both kinds of line: the one whose results are reused and the one that
// runs again, which a test starting a program takes.
const homeFixtureTest = `package homes
import (
	"os"
	"os/exec"
	"testing"
)
func TestHOMEOfAStoredResult(t *testing.T) {
	t.Log("TOKEN")
	if got, want := os.Getenv("HOME"), os.Getenv("FIXTURE_WANT_HOME"); got != want {
		t.Errorf("HOME is %q, want %q", got, want)
	}
}
func TestHOMEOfARerun(t *testing.T) {
	if err := exec.Command("true").Run(); err != nil {
		t.Fatal(err)
	}
	if got, want := os.Getenv("HOME"), os.Getenv("FIXTURE_WANT_HOME"); got != want {
		t.Errorf("HOME is %q, want %q", got, want)
	}
}
`

// TestTheStagesGoTestLinesGetTheStandInHome: where ABCD_TEST_HOME names one,
// every go test line of a stage runs under it (iss-2612232316506102), and
// without the variable under the HOME the stage has.
func TestTheStagesGoTestLinesGetTheStandInHome(t *testing.T) {
	const standIn = "/a-test-must-set-its-own-HOME"
	for name, value := range map[string]string{"named": standIn, "unnamed": ""} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.write("homes/homes_test.go", homeFixtureTest)
			w.commit("a test that reads HOME")
			want := value
			if want == "" {
				want = os.Getenv("HOME")
			}
			t.Setenv("ABCD_TEST_HOME", value)
			t.Setenv("FIXTURE_WANT_HOME", want)
			got := w.stage(w.repo, nil, allPackages...)
			if got.code != 0 {
				t.Fatalf("the stage failed:\n%s", got)
			}
		})
	}
}
