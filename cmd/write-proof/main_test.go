package main

// The runner's two halves, with a wall and a replacing start of the test's own
// and stand-in homes only: nothing here starts a wall or a command.

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/writewall"
)

type standInWall struct {
	order *[]string
	got   *writewall.Protection
	err   error
}

func (w standInWall) Wrap(_ context.Context, p writewall.Protection, argv []string) ([]string, error) {
	*w.order = append(*w.order, "wall")
	*w.got = p
	return append([]string{"/the/wall"}, argv...), w.err
}

// rig is a runner of the test's own: a hosted one, with one stand-in home.
type rig struct {
	runner
	home    string
	order   []string
	wrapped writewall.Protection
	started []string
	proof   writewall.ProofRun
	out     bytes.Buffer
	env     map[string]string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{home: filepath.Join(dir, "home"), env: map[string]string{writewall.RunnerEnv: writewall.HostedRunner}}
	work := filepath.Join(r.home, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	r.runner = runner{
		wall: writewall.RunnerWall{Name: "test wall", Wall: standInWall{order: &r.order, got: &r.wrapped}, WholeHomes: true},
		homes: func() ([]string, error) {
			return []string{filepath.Join(dir, "no-such-home"), r.home}, nil
		},
		getenv: func(name string) string { return r.env[name] },
		self:   func() (string, error) { return "/the/proof", nil },
		goFolders: func() (map[string]string, error) {
			return map[string]string{"GOCACHE": filepath.Join(r.home, "cache")}, nil
		},
		checkout: func() (string, []string, error) { return work, nil, nil },
		lookPath: func(name string) (string, error) { return "/bin/" + name, nil },
		replace: func(path string, argv []string) error {
			r.order = append(r.order, "start")
			r.started = append([]string{path}, argv...)
			return nil
		},
		prove: func(p writewall.ProofRun) int {
			r.order = append(r.order, "proof")
			r.proof = p
			return 0
		},
		out: &r.out,
	}
	return r
}

func TestTheWallIsRaisedBeforeAnythingIsStarted(t *testing.T) {
	r := newRig(t)
	if code := r.around(true, []string{"go", "test", "./..."}); code != 0 {
		t.Fatalf("exit %d\n%s", code, r.out.String())
	}
	if !slices.Equal(r.order, []string{"wall", "start"}) {
		t.Errorf("order %q", r.order)
	}
	want := []string{"/the/wall", "/the/wall", "/the/proof", "-inside", "-try-missing", "--", "go", "test", "./..."}
	if !slices.Equal(r.started, want) {
		t.Errorf("started %q, want %q", r.started, want)
	}
	if !slices.Equal(r.wrapped.Personal, []string{r.home}) {
		t.Errorf("refused homes %q", r.wrapped.Personal)
	}
	for _, written := range []string{"work", "cache"} {
		if !slices.Contains(r.wrapped.Open, filepath.Join(r.home, written)) {
			t.Errorf("%s is not left writable: %q", written, r.wrapped.Open)
		}
	}
	if info, err := os.Stat(filepath.Join(r.home, "cache")); err != nil || !info.IsDir() {
		t.Errorf("a cache that is not there yet was not made before the wall: %v", err)
	}
}

func TestTheCommandStartsOnlyAfterAProofThatPassed(t *testing.T) {
	r := newRig(t)
	if code := r.inside(true, []string{"go", "test"}); code != 0 {
		t.Fatalf("exit %d\n%s", code, r.out.String())
	}
	if !slices.Equal(r.order, []string{"proof", "start"}) || !slices.Equal(r.started, []string{"/bin/go", "go", "test"}) {
		t.Errorf("order %q, started %q", r.order, r.started)
	}
	p := r.proof
	if !p.MakeMissing || !p.WholeHomes || p.Wall == nil || p.Off != nil || p.Record != "" ||
		!slices.Equal(p.Request.Homes, []string{r.home}) {
		t.Errorf("the proof was asked %+v", p)
	}
	if !strings.Contains(r.out.String(), "no-such-home is not there") {
		t.Errorf("a home that is not there is not said:\n%s", r.out.String())
	}

	for _, verdict := range []int{int(writewall.GotThrough), int(writewall.NotProved)} {
		r := newRig(t)
		r.prove = func(writewall.ProofRun) int { return verdict }
		if code := r.inside(true, []string{"go", "test"}); code != verdict || r.started != nil {
			t.Errorf("proof %d: exit %d, started %q", verdict, code, r.started)
		}
	}
}

// TestNothingUnfencedFailsTheStep is the proof as it is, with nothing refusing
// a write: the command is not started and nothing is left behind.
func TestNothingUnfencedFailsTheStep(t *testing.T) {
	r := newRig(t)
	r.wall.WholeHomes = false
	r.prove = writewall.ProofRun.Run
	listed := filepath.Join(r.home, ".zshrc")
	if err := os.WriteFile(listed, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := r.inside(true, []string{"go", "test"}); code != int(writewall.GotThrough) || r.started != nil {
		t.Errorf("exit %d, started %q\n%s", code, r.started, r.out.String())
	}
	if raw, err := os.ReadFile(listed); err != nil || string(raw) != "keep" {
		t.Errorf("the listed file is changed: %q %v", raw, err)
	}
}

func TestARunnersStepFailsWhereTheWallCannotBeRaised(t *testing.T) {
	for name, change := range map[string]func(*rig){
		"no wall on this system":        func(r *rig) { r.wall = writewall.RunnerWall{} },
		"the wall does not go up":       func(r *rig) { r.wall.Wall = standInWall{order: &r.order, got: &r.wrapped, err: errors.New("no")} },
		"Go's folders are not known":    func(r *rig) { r.goFolders = func() (map[string]string, error) { return nil, errors.New("no") } },
		"the checkout is not known":     func(r *rig) { r.checkout = func() (string, []string, error) { return "", nil, errors.New("no") } },
		"missing files off the forge":   func(r *rig) { delete(r.env, writewall.RunnerEnv) },
		"missing files on own hardware": func(r *rig) { r.env[writewall.RunnerEnv] = "self-hosted" },
	} {
		r := newRig(t)
		change(r)
		if code := r.around(true, []string{"go", "test"}); code == 0 || r.started != nil {
			t.Errorf("%s: exit %d, started %q\n%s", name, code, r.started, r.out.String())
		}
	}
	// The inner half refuses the same machine, typed by hand.
	r := newRig(t)
	delete(r.env, writewall.RunnerEnv)
	if code := r.inside(true, []string{"go", "test"}); code == 0 || r.order != nil {
		t.Errorf("off the forge: exit %d, %q", code, r.order)
	}
	// And a step that names no command starts nothing.
	r = newRig(t)
	if code := r.around(false, nil); code == 0 || r.order != nil {
		t.Errorf("no command: exit %d, %q", code, r.order)
	}
}
