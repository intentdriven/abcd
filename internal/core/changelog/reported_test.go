package changelog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// A cut takes reported_in with each record and keeps origin's addresses alone
// (itd-2612251109551385).
func TestShippedSinceKeepsOriginsReportsAlone(t *testing.T) {
	r := baseRepo(t)
	r.git("remote", "add", "origin", "git@github.com:o/r.git")
	r.write(resolvedDir+"iss-50-a.md", "---\nid: iss-50\nimpact: fix\nreported_in: [\"https://github.com/o/r/issues/1\", \"https://github.com/o/other/issues/2\", \"https://github.com/o/r/issues/1\"]\n---\n\nbody\n")
	r.write(resolvedDir+"iss-51-b.md", "---\nid: iss-51\nimpact: fix\nreported_in: [\"jane@example.org\"]\n---\n\nbody\n")
	r.write(resolvedDir+"iss-52-c.md", "---\nid: iss-52\nimpact: fix\n---\n\nbody\n")
	r.commit("resolve three")

	set, err := ShippedSince(r.root, "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, rec := range set.Added {
		got[rec.ID] = strings.Join(rec.ReportedIn, " ")
	}
	want := map[string]string{"iss-50": "https://github.com/o/r/issues/1", "iss-51": "", "iss-52": ""}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s: ReportedIn = %q, want %q (all: %v)", id, got[id], w, got)
		}
	}
}

// reportedRepo is a released repository with one resolved issue since, which
// carries a report address.
func reportedRepo(t *testing.T) *fixtureRepo {
	t.Helper()
	r := baseRepo(t)
	r.write(resolvedDir+"iss-50-a.md", "---\nid: iss-50\nimpact: fix\nreported_in: [\"https://github.com/o/r/issues/1\"]\n---\n\nbody\n")
	r.commit("resolve one")
	return r
}

// onlyRecord is the one record fixed since the release.
func onlyRecord(t *testing.T, r *fixtureRepo) Record {
	t.Helper()
	set, err := ShippedSince(r.root, "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Added) != 1 {
		t.Fatalf("added = %+v, want the one issue", set.Added)
	}
	return set.Added[0]
}

// With no origin there is no repository an address could lie in: the record
// has none and nothing is reported.
func TestShippedSinceReportsNothingWithNoOrigin(t *testing.T) {
	got := onlyRecord(t, reportedRepo(t))
	if len(got.ReportedIn) != 0 || got.ReportsUnread != "" {
		t.Errorf("ReportedIn = %v, ReportsUnread = %q", got.ReportedIn, got.ReportsUnread)
	}
}

// A git that does not say where origin is leaves the address uncompared, and
// the record says why, never the address: a failed asking and one past its
// deadline alike.
func TestShippedSinceSaysWhyAnAddressWasNotCompared(t *testing.T) {
	for name, c := range map[string]struct {
		break_ func(*testing.T)
		want   string
	}{
		"git fails": {func(t *testing.T) {
			gittest.ShimGit(t, []string{"remote", "get-url", "origin"}, "", 128)
		}, "git could not read where origin is"},
		"past the deadline": {func(t *testing.T) {
			was := originAskTimeout
			originAskTimeout = time.Duration(0)
			t.Cleanup(func() { originAskTimeout = was })
		}, "git did not answer in time where origin is"},
	} {
		t.Run(name, func(t *testing.T) {
			r := reportedRepo(t)
			r.git("remote", "add", "origin", "git@github.com:o/r.git")
			c.break_(t)
			got := onlyRecord(t, r)
			if len(got.ReportedIn) != 0 || !strings.HasPrefix(got.ReportsUnread, c.want) {
				t.Errorf("ReportedIn = %v, ReportsUnread = %q, want none and %q", got.ReportedIn, got.ReportsUnread, c.want)
			}
			if strings.Contains(got.ReportsUnread, "o/r") {
				t.Errorf("the reason repeats the address: %q", got.ReportsUnread)
			}
		})
	}
}

// An origin whose hostname is only an ssh alias cannot be compared with an address, so
// the record says so rather than passing it over.
func TestShippedSinceNamesAnSSHAliasItCannotCompare(t *testing.T) {
	r := reportedRepo(t)
	r.git("remote", "add", "origin", "git@work:o/r.git")
	got := onlyRecord(t, r)
	if len(got.ReportedIn) != 0 || !strings.Contains(got.ReportsUnread, "ssh alias") {
		t.Errorf("ReportedIn = %v, ReportsUnread = %q, want none and the alias named", got.ReportedIn, got.ReportsUnread)
	}
	if strings.Contains(got.ReportsUnread, "o/r") {
		t.Errorf("the reason repeats the address: %q", got.ReportsUnread)
	}
}

// countOriginAsks puts a git first on PATH that notes each time it is asked
// where origin is, and answers how many times that was.
func countOriginAsks(t *testing.T) func() int {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "asked")
	script := "#!/bin/sh\n" +
		"case \"$*\" in\n" +
		"*'remote get-url origin') echo asked >>'" + log + "' ;;\n" +
		"esac\n" +
		"exec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() int {
		raw, _ := os.ReadFile(log)
		return strings.Count(string(raw), "asked")
	}
}

// One derivation asks where origin is once, however many records hold an
// address, and not at all where none does.
func TestShippedSinceAsksOriginOnceAndOnlyForAnAddress(t *testing.T) {
	r := baseRepo(t)
	r.write(resolvedDir+"iss-50-a.md", "---\nid: iss-50\nimpact: fix\n---\n\nbody\n")
	r.commit("resolve one with no address")
	r.git("remote", "add", "origin", "git@github.com:o/r.git")
	asked := countOriginAsks(t)
	if _, err := ShippedSince(r.root, "v0.1.0"); err != nil {
		t.Fatal(err)
	}
	if n := asked(); n != 0 {
		t.Errorf("with no address, origin was asked %d times", n)
	}
	for _, id := range []string{"iss-51", "iss-52", "iss-53"} {
		r.write(resolvedDir+id+"-a.md", "---\nid: "+id+"\nimpact: fix\nreported_in: [\"https://github.com/o/r/issues/1\"]\n---\n\nbody\n")
	}
	r.commit("resolve three with an address")
	set, err := ShippedSince(r.root, "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if n := asked(); n != 1 {
		t.Errorf("three records with an address asked origin %d times, want once", n)
	}
	for _, rec := range set.Added {
		if rec.ID != "iss-50" && len(rec.ReportedIn) != 1 {
			t.Errorf("%s: ReportedIn = %v", rec.ID, rec.ReportedIn)
		}
	}
}
