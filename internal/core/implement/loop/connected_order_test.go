package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// Where a review has something to wait for before it can be asked, its change
// is still screened: a rule that keeps the change at home comes first, then a
// cause in the change, then the wait.
func TestAChangeIsScreenedBeforeTheReviewWaits(t *testing.T) {
	opening := "-----BEGIN " + "OPENSSH PRIVATE KEY-----\n"
	// The setting stops naming a place this run runs.
	unclear := func(_ *testing.T, c *connectedRun) { c.o.Connected.Place = oracle.ConnectedSecond }
	noAgent := func(_ *testing.T, c *connectedRun) {
		c.route.AgentPrompt = func(string) (string, error) { return "", errors.New("no such agent definition") }
	}
	noBrief := func(t *testing.T, c *connectedRun) {
		l := currentLane(t, c.repo, c.id)
		if err := os.Remove(filepath.Join(c.repo.Root(), filepath.FromSlash(l.Brief))); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct {
		change       map[string]string
		after        func(t *testing.T, c *connectedRun)
		status, says string
	}{
		"a private key, no place named": {map[string]string{"b.txt": opening}, unclear, ConnectedHost, "private key"},
		"a private key, no agent":       {map[string]string{"b.txt": opening}, noAgent, ConnectedHost, "private key"},
		"a secret file, no brief":       {map[string]string{".env": "A=b\n"}, noBrief, ConnectedHost, "holds a secret"},
		"a binary file, no place named": {map[string]string{"blob.bin": notText}, unclear, ConnectedHeld, "not sent as text"},
		"a binary file, no agent":       {map[string]string{"blob.bin": notText}, noAgent, ConnectedHeld, "not sent as text"},
		"nothing else, no place named":  {map[string]string{"b.txt": "plain\n"}, unclear, ConnectedWaiting, "runs one"},
		"nothing else, no agent":        {map[string]string{"b.txt": "plain\n"}, noAgent, ConnectedWaiting, "no such agent definition"},
		"nothing else, no brief":        {map[string]string{"b.txt": "plain\n"}, noBrief, ConnectedWaiting, "brief"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, tc.change)
			res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
			if err != nil {
				t.Fatal(err)
			}
			tc.after(t, c)
			if _, err := ConnectedReview(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route); err != nil {
				t.Fatal(err)
			}
			p := c.place(RoleRuthless, 0).Connected
			if p == nil || p.Status != tc.status || !strings.Contains(p.Why, tc.says) {
				t.Fatalf("connected = %+v", p)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}
