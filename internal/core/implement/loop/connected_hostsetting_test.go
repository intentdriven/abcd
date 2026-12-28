package loop

import (
	"strings"
	"testing"
)

// Where the repository's own setting on whether its reviews stay with the host
// cannot be read, or holds a value the ordinary readers refuse, at the default
// branch's commit, the review waits, whatever the checkout's file says. A
// setting that keeps it with the host still does.
func TestAHostSettingThatCannotBeReadLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct{ kept, status, says string }{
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
