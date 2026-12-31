package implement

import (
	"slices"
	"testing"
	"time"
)

// A served wait reads the releases being cut in the checkout abcd runs in,
// never in the launch's, and the asking side is told of them. With no checkout
// of abcd's own it reads none.
func TestAServedWaitReadsReleasesWhereAbcdRuns(t *testing.T) {
	for own, want := range map[string]int{"/own": 1, "": 0} {
		var read []string
		outer := waitReq(t.TempDir(), 90, &fakeClock{now: waitT0}, poll{load: 1})
		outer.ReadReleases = func(dir string, _ time.Time) ([]ReleaseCut, error) {
			read = append(read, dir)
			return []ReleaseCut{{Release: "v0.16.0", Holder: "pat", Until: waitT0.Add(time.Hour)}}, nil
		}
		o := order(GateTests)
		o.Own = own
		res, _ := serveOnce(t, o, outer)
		if slices.ContainsFunc(read, func(d string) bool { return d != own }) || (want > 0) != (len(read) > 0) {
			t.Errorf("own %q: releases read in %q", own, read)
		}
		if len(res.ReleaseCuts) != want {
			t.Errorf("own %q: the answer names %+v", own, res.ReleaseCuts)
		}
	}
}
