package loop

import (
	"strings"
	"testing"
)

// A key misspelt in the person's own file makes the review wait too, and what is
// said of it names that file, not the repository.
func TestAMisspeltHostKeyInTheOwnFileIsNotLaidOnTheRepository(t *testing.T) {
	c := newChangedRun(t, nil, map[string]string{"b.txt": "plain\n"})
	machineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{"Review":"host","api":{"work-gemini":{"api":"vertex","base_url":"`+
		c.in.srv.URL+`/v1/projects/my-proj/locations/global",`+connectedKeyMember+`"models":["gemini-2.5-flash"]}},`+
		`"bundled_context_providers":["work-gemini"]},"spending":{"work-gemini":`+connectedSpending+`}}`)
	res := c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p == nil || p.Status != ConnectedWaiting || !strings.Contains(p.Why, "oracle.Review") {
		t.Fatalf("connected = %+v (%s)", p, res.Next)
	}
	if strings.Contains(p.Why, "repository") {
		t.Errorf("the reason speaks of the repository: %s", p.Why)
	}
}

// Where the repository's own setting on whether its reviews stay with the host
// cannot be read, or holds a value or stands under a key the ordinary readers
// refuse, at the default branch's commit, the review waits, whatever the
// checkout's file says. A setting that keeps it with the host still does.
func TestAHostSettingThatCannotBeReadLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct{ kept, status, says string }{
		"a role's key in another case": {`{"roles":{"ruthless-reviewer":{"Runner":"host"}}}`, ConnectedWaiting,
			"roles.ruthless-reviewer.Runner"},
		"an unknown key of a role": {`{"roles":{"ruthless-reviewer":{"runer":"host"}}}`, ConnectedWaiting,
			"roles.ruthless-reviewer.runer"},
		"a role in another case": {`{"roles":{"Ruthless-Reviewer":{"runner":"host"}}}`, ConnectedWaiting,
			"Ruthless-Reviewer"},
		"roles in another case":        {`{"Roles":{"ruthless-reviewer":{"runner":"host"}}}`, ConnectedWaiting, `"Roles"`},
		"a role as one dotted name":    {`{"roles.ruthless-reviewer.runner":"host"}`, ConnectedWaiting, "one dotted key"},
		"oracle in another case":       {`{"Oracle":{"review":"host"}}`, ConnectedWaiting, `"Oracle"`},
		"review in another case":       {`{"oracle":{"Review":"host"}}`, ConnectedWaiting, `"oracle.Review"`},
		"the route as one dotted name": {`{"oracle.review":"host"}`, ConnectedWaiting, "one dotted key"},
		"a misspelt key beside one that keeps it": {
			`{"oracle":{"review":"host"},"roles":{"ruthless-reviewer":{"Runner":"host"}}}`, ConnectedHost, "oracle.review"},
		"a file that does not parse": {`{"oracle":`, ConnectedWaiting, "cannot be read"},
		"an unknown reviewer route":  {`{"oracle":{"review":"Host"}}`, ConnectedWaiting, "oracle.review"},
		"an unknown role runner": {`{"roles":{"ruthless-reviewer":{"runner":"hosted"}}}`, ConnectedWaiting,
			"roles.ruthless-reviewer.runner"},
		"a value that is not a name": {`{"oracle":{"review":true}}`, ConnectedWaiting, "oracle.review"},
		"an unknown value beside one that keeps it": {`{"oracle":{"review":"Host"},"roles":{"ruthless-reviewer":{"runner":"host"}}}`,
			ConnectedHost, "roles.ruthless-reviewer.runner"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRunOver(t, map[string]string{".abcd/config.json": tc.kept},
				map[string]string{".abcd/config.json": "{}\n"}, map[string]string{"b.txt": "plain\n"})
			res := c.step()
			p := c.place(RoleRuthless, 0).Connected
			if p == nil || p.Status != tc.status || !strings.Contains(p.Why, tc.says) {
				t.Fatalf("connected = %+v (%s)", p, res.Next)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}
