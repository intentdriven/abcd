package loop

import (
	"strings"
	"testing"
)

// Where the repository's own setting on whether its reviews stay with the host
// cannot be read at the default branch's commit, the review waits, whatever the
// checkout's file says.
func TestAHostSettingThatCannotBeReadLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct{ kept, status, says string }{
		"a file that does not parse": {`{"oracle":`, ConnectedWaiting, "cannot be read"},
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
