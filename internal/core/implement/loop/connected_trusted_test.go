package loop

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/gittest"
)

// implementedWith drives the lane through its implement stage with the commit
// commit makes, and hands back the lane at validate.
func implementedWith(t *testing.T, repo *gittest.Repo, runID string, stages Stages, commit func(l Lane) string) Lane {
	t.Helper()
	stepTo(t, repo, runID, stages, StageImplement)
	if res, err := advance(repo.Root(), runID, stages, Options{}); err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleImplementer {
		t.Fatalf("the implement stage awaits an implementer: %+v %v", res, err)
	}
	l := currentLane(t, repo, runID)
	dir := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), runID, l.ID)
	sha := commit(l)
	rc := goodReceipt(t, runID, l, dir, sha)
	rc.Model = "claude-mythos-5" // a form the landing's trailer takes
	if _, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, rc), stages, Options{}); err != nil {
		t.Fatal(err)
	}
	return currentLane(t, repo, runID)
}

// passingReturn is what returnAt takes to pass role.
func passingReturn(role string) string {
	switch role {
	case RoleAuditor:
		return "MET"
	case RoleSecurity:
		return reviewerReturn("APPROVE")
	}
	return reviewerReturn("SHIP")
}

// TestTheRecordsRoundIsJudgedAtTheDefaultBranchsSettings: the round over the
// landing's records commit reads that commit alone, from a head the lane made.
// The scan settings are still compared with the default branch's commit, so a
// lane that changed one is sent nothing in this round either.
func TestTheRecordsRoundIsJudgedAtTheDefaultBranchsSettings(t *testing.T) {
	f := autoFixture(t)
	in := newConnectedStandIn(t)
	connectedHomeConfig(t, "", in.srv.URL)
	home := testHome(t)
	storeConnectedKey(t, home)
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	implementedWith(t, f.repo, f.runID, f.stages, func(l Lane) string {
		return laneCommitAt(t, f.repo, l, ".abcd/config/gitleaks.json", `{"enabled": false}`+"\n")
	})
	c := &connectedRun{t: t, repo: f.repo, id: f.runID, home: home, in: in,
		route: ConnectedRoute{Roots: layered.Roots{Repo: f.repo.Root(), Home: home},
			AgentPrompt: func(role string) (string, error) { return "name: " + role + "\n", nil }},
		o: Options{Connected: &oracle.Connected{Role: "code", Place: "first", Provider: "work-gemini", Model: "gemini-2.5-flash", Admitted: true}}}
	c.settingInMemory()

	handedToTheHost := 0
	// throughTheHost takes steps, the host answering every place it is handed,
	// until done.
	throughTheHost := func(what string, done func(l Lane) bool) {
		t.Helper()
		for range 20 {
			if done(currentLane(t, f.repo, f.runID)) {
				return
			}
			a := c.step().Awaiting
			if a == nil {
				continue
			}
			if a.Role == RoleRuthless && *a.Reviewer == 0 {
				handedToTheHost++
			}
			returnAt(t, f.repo, f.runID, f.stages, *a, passingReturn(a.Role))
		}
		t.Fatalf("never reached: %s", what)
	}
	throughTheHost("the landing", func(l Lane) bool { return l.Stage == StageLand })
	if handedToTheHost != 1 || len(in.requests()) != 0 {
		t.Fatalf("the full round: host %d, requests %d", handedToTheHost, len(in.requests()))
	}
	throughTheHost("the records round passed", func(l Lane) bool {
		if l.Landing == nil || l.Landing.Records == "" {
			return false
		}
		r := l.Validation[len(l.Validation)-1]
		return r.HeadSHA == l.Landing.Records && r.Validators[0].Verdict != ""
	})
	if n := len(in.requests()); n != 0 {
		t.Fatalf("the records round sent %d requests under the lane's own scan settings", n)
	}
	if handedToTheHost != 2 {
		t.Fatalf("the host was handed the place %d times, want once a round", handedToTheHost)
	}
	if !strings.Contains(c.record(), "gitleaks.json") {
		t.Fatalf("the record does not name the setting:\n%s", c.record())
	}
}
