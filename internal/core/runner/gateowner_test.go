package runner

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/gittest"
)

// twoAskers is a launch with two waiters asking at the first gate, the one at
// 7001 the older; end makes the one at pid gone.
func twoAskers(t *testing.T) (args map[int][]string, end func(pid int)) {
	t.Helper()
	args = map[int][]string{7001: {"implement", "load", "--asking=wait"}, 7002: {"implement", "load", "--asking=wait"}}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, 2*time.Minute),
			gateProc(7002, gateRoot, time.Minute)}
	}, args)
	gone := map[int]bool{}
	gateAlive = func(pid int) bool { return !gone[pid] }
	return args, func(pid int) { gone[pid] = true }
}

// A request is its writer's: the end of another waiter at the same gate ends
// neither the request nor the place it was given.
func TestARequestEndsWithItsWriterAlone(t *testing.T) {
	const younger, older = "00000000000000aa", "00000000000000bb"
	put := func(s *GateServer, id string) {
		if err := os.WriteFile(GateRequestPath(s.Dir(), id), []byte(waitRequest), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, state := range []string{"queued", "open"} {
		bin, out := standInGate(t)
		if state == "queued" {
			t.Setenv("GATE_SILENT", "1")
		}
		args, end := twoAskers(t)
		tie(args, 7002, younger)
		tie(args, 7001, older)
		s := served(t, bin)
		// The younger's request is taken first.
		put(s, younger)
		if state == "open" {
			openAt(t, s, younger)
		} else {
			put(s, older)
			s.look()
		}
		if c := s.active[younger]; c == nil || c.asker != 7002 {
			t.Fatalf("%s: the younger's request is served for %+v", state, c)
		}
		end(7001)
		s.look()
		if _, still := s.active[younger]; !still {
			t.Errorf("%s: the older waiter's end ended the younger's request", state)
		}
		if _, err := os.Stat(filepath.Join(out, "released-"+younger)); err == nil {
			t.Errorf("%s: the younger's place was given up", state)
		}
		end(7002)
		s.look()
		if _, still := s.active[younger]; still {
			t.Errorf("%s: a request outlived its writer", state)
		}
	}
}

// A request that ends before it was answered is answered as shut.
func TestNoGateRequestEndsUnanswered(t *testing.T) {
	answer := func(s *GateServer, id, why string) {
		t.Helper()
		a, err := ReadGateAnswer(s.Dir(), id)
		if errors.Is(err, fs.ErrNotExist) || !strings.Contains(a.Refused, why) {
			t.Errorf("answer %q, %v; want it to say %q", a.Refused, err, why)
		}
	}
	for why, over := range map[string]func(s *GateServer, id string, end func(int)){
		"is gone": func(_ *GateServer, _ string, end func(int)) { end(7001) },
		"said it had ended": func(s *GateServer, id string, _ func(int)) {
			if err := os.WriteFile(GateDonePath(s.Dir(), id), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		bin, _ := standInGate(t)
		t.Setenv("GATE_SILENT", "1")
		args, end := twoAskers(t)
		s := served(t, bin)
		id := askAs(t, s, args, 7001, waitRequest)
		s.look()
		over(s, id, end)
		s.look()
		answer(s, id, why)
	}

	// A nested one ends with the place it runs under.
	bin, _ := standInGate(t)
	args := map[int][]string{7001: {"implement", "load", "--asking=wait"}, 7003: {"implement", "load", "--asking=wait"}}
	procs := []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	gateTable(t, func() []machineload.Proc { return procs }, args)
	s := served(t, bin)
	holder := askAs(t, s, args, 7001, waitRequest)
	openAt(t, s, holder)
	procs = append(procs, gateProc(7002, 7001, time.Second), gateProc(7003, 7002, time.Second))
	t.Setenv("GATE_SILENT", "1")
	nested := askAs(t, s, args, 7003, waitRequest)
	s.look()
	if c := s.active[nested]; c == nil || c.under == 0 {
		t.Fatalf("not nested: %+v", c)
	}
	if err := os.WriteFile(GateDonePath(s.Dir(), holder), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.look()
	s.look()
	answer(s, nested, "given up")
}

// A waiter that died after answering a wait that gated no command leaves its
// settle hold; one that died before it answered has its holds given up.
func TestADeadOutersSettleHoldLasts(t *testing.T) {
	for _, silent := range []string{"", "1"} {
		bin, out := standInGate(t)
		args := map[int][]string{7001: {"implement", "load", "--asking=wait"}}
		gateTable(t, func() []machineload.Proc {
			return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
		}, args)
		t.Setenv("GATE_CRASH", "1")
		t.Setenv("GATE_SILENT", silent)
		s := served(t, bin)
		askAs(t, s, args, 7001, waitRequest)
		s.look()
		for _, c := range s.active {
			<-c.exited
		}
		s.look()
		_, err := os.Stat(filepath.Join(out, "release"))
		if given := err == nil; given != (silent != "") {
			t.Errorf("silent %q: holds given up: %v", silent, given)
		}
	}
}

// The outer waiter says when what it stands for is a race run, from the asking
// waiter's command as abcd read it, and passes none of its words on.
func TestTheOuterWaiterSaysARaceRun(t *testing.T) {
	for _, c := range []struct {
		command []string
		race    bool
	}{
		{[]string{"go", "test", "-race", "./..."}, true},
		{[]string{"make", "preflight"}, false},
	} {
		bin, out := standInGate(t)
		args := map[int][]string{7001: append([]string{"implement", "load", "--asking=wait", "--"}, c.command...)}
		gateTable(t, func() []machineload.Proc {
			return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
		}, args)
		s := served(t, bin)
		id := askAs(t, s, args, 7001, waitRequest)
		openAt(t, s, id)
		_, argv := orderOf(t, out, id)
		if slices.Contains(argv, machineload.ForRaceRunFlag) != c.race || slices.Contains(argv, c.command[0]) {
			t.Errorf("%q: argv = %q", c.command, argv)
		}
	}
}

// The order names the checkout abcd runs in, for the releases being cut, and
// none where that is the launch's own.
func TestTheGateServerNamesItsOwnCheckoutForReleases(t *testing.T) {
	bin, _ := standInGate(t)
	repo := gittest.NewRepo(t)
	t.Chdir(repo.Root())
	want, err := os.Stat(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	for launch, own := range map[string]bool{repo.Root(): false, t.TempDir(): true} {
		s, err := newGateServerIn("", bin, launch, "")
		if err != nil {
			t.Fatal(err)
		}
		got, statErr := os.Stat(s.own)
		if own && (statErr != nil || !os.SameFile(got, want)) || !own && s.own != "" {
			t.Errorf("a launch in %s: own checkout %q", launch, s.own)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
