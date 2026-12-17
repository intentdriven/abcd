package experiment

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// seenRunner is standInRunner that also keeps, for every copy, the command and
// the configuration opencode was started with, in the folder it returns.
func seenRunner(t *testing.T) string {
	t.Helper()
	standInRunner(t)
	behind, _, _ := strings.Cut(os.Getenv("PATH"), ":")
	bin, seen := t.TempDir(), t.TempDir()
	script := "#!/bin/sh\n" +
		`if [ "$1" = run ]; then { printf '%s\n' "$@"; cat "$OPENCODE_CONFIG"; } > "` + seen + `/$$"; fi` + "\n" +
		`exec "` + filepath.Join(behind, "opencode") + `" "$@"` + "\n"
	if err := os.WriteFile(filepath.Join(bin, "opencode"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return seen
}

// A level chosen in the answers is in the plan the person says yes to, in the
// run's stored declaration and in what each of its copies starts with; a
// builder with none starts with none.
func TestEveryCopyStartsAtTheLevelChosenForIt(t *testing.T) {
	_, h := machine(t)
	seen := seenRunner(t)
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 2
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	planned := map[string]string{}
	for _, c := range p.Plan.Cells {
		planned[string(c.Role)+" "+c.Model] = c.Thinking
	}
	if len(planned) != 3 || planned["builder openrouter/vendor/model"] != "medium" || planned["builder openrouter/vendor/other"] != "" || planned["reviewer paid/claude-opus-5-5"] != "high" {
		t.Errorf("the plan's levels are %v", planned)
	}
	if _, _, err := p.Start(context.Background(), p.Plan.Digest, nil, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(runDirs(t, h)[0], "declaration.json"))
	if err != nil {
		t.Fatal(err)
	}
	var d matrix.Declaration
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	for _, c := range p.Plan.Cells {
		if got := d.Experiment.Levels[c.Cell]; got != c.Thinking {
			t.Errorf("the run's declaration has %s at %q; want %q", c.Cell, got, c.Thinking)
		}
	}
	starts, err := os.ReadDir(seen)
	if err != nil {
		t.Fatal(err)
	}
	if len(starts) != 4 {
		t.Fatalf("%d copies were started; want 4", len(starts))
	}
	at, without := 0, 0
	for _, s := range starts {
		raw, err := os.ReadFile(filepath.Join(seen, s.Name()))
		if err != nil {
			t.Fatal(err)
		}
		got := string(raw)
		if strings.Contains(got, "--model=openrouter/vendor/other") {
			without++
			if strings.Contains(got, "variant") {
				t.Errorf("a copy with no level chosen starts with one:\n%s", got)
			}
			continue
		}
		at++
		if !strings.Contains(got, "\n--variant=abcd-medium\n") || !strings.Contains(got, `"variants":{"abcd-medium":{"reasoning":{"effort":"medium"}}}`) {
			t.Errorf("a copy at medium starts with no such level:\n%s", got)
		}
	}
	if at != 2 || without != 2 {
		t.Errorf("%d copies of the model with a level and %d of the one without; want 2 of each", at, without)
	}
}

// A level the model's route cannot pass is refused before a lab is made, so
// before any run of it is recorded.
func TestALevelTheRouteCannotPassLeavesNoLabBehind(t *testing.T) {
	_, h := machine(t)
	for name, change := range map[string]func(*Answers){
		"a reviewer switched off": func(a *Answers) { a.Reviewer.Level = "off" },
		"a builder switched on":   func(a *Answers) { a.Builders[0].Level = "on" },
	} {
		a := chosen()
		change(&a)
		if _, err := Prepare(context.Background(), h, a); err == nil || !strings.Contains(err.Error(), "low, medium, high, xhigh, max") {
			t.Errorf("%s = %v; want it refused, naming the levels the model takes", name, err)
		}
	}
	if l := labs(t, h.Home); len(l) != 0 {
		t.Errorf("the refusals left %v", l)
	}
}
