package fence

import (
	"slices"
	"testing"
)

// TestOnlyALaneRunsTests: the field opens ports, so a kind that runs no tests
// is refused it.
func TestOnlyALaneRunsTests(t *testing.T) {
	y := newYard(t)
	for _, l := range y.every() {
		l.RunsTests = true
		if l.Kind == Lane {
			p := y.derive(l)
			if !p.RunsTests || !slices.Equal(p.ListenDeny, shippedPorts) {
				t.Errorf("a lane that runs tests: runs %v, may not listen on %v", p.RunsTests, p.ListenDeny)
			}
			continue
		}
		y.refuses(string(l.Kind)+" with tests to run", l, "tests to run")
	}
}

// TestALaunchThatRunsNoTestsOpensNoPort, and every kind of launch looks into no
// process but its own.
func TestALaunchThatRunsNoTestsOpensNoPort(t *testing.T) {
	y := newYard(t)
	for _, l := range y.every() {
		p := y.derive(l)
		if p.RunsTests || len(p.ListenDeny) != 0 {
			t.Errorf("%s: runs tests %v, ports %v", l.Kind, p.RunsTests, p.ListenDeny)
		}
		if !p.OwnProcessesOnly {
			t.Errorf("%s may look into a process outside its fence", l.Kind)
		}
	}
}

// TestTheShippedPorts: each is a port, listed once and in order, and the ones a
// database or a sign-in takes by default are there.
func TestTheShippedPorts(t *testing.T) {
	if !slices.IsSorted(shippedPorts) || len(slices.Compact(slices.Clone(shippedPorts))) != len(shippedPorts) {
		t.Errorf("the list is not sorted, or names a port twice: %v", shippedPorts)
	}
	for _, p := range shippedPorts {
		if p < 1 || p > 65535 {
			t.Errorf("%d is no port", p)
		}
	}
	for _, p := range []int{1455, 3000, 3306, 5173, 5432, 6379, 8000, 8080, 11434, 27017} {
		if !slices.Contains(shippedPorts, p) {
			t.Errorf("port %d is not listed", p)
		}
	}
}
