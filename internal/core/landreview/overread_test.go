package landreview

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A diff or commit messages past what is read of them make the change too
// large, and the rules that need no diff text are still judged, so that one of
// them gives the review to the host.
func TestAChangePastTheReadLimitIsStillJudgedForWhatKeepsItAtHome(t *testing.T) {
	huge := strings.Repeat("a line of a generated text file\n", maxReadTotalBytes/32+40000)
	for name, tc := range map[string]struct {
		after      map[string]string
		message    bool
		setup      func(t *testing.T, root string)
		kind, says string
	}{
		"nothing kept home":        {kind: kindChange, says: "over the cap"},
		"a file named as a secret": {after: map[string]string{".env": "A=b\n"}, kind: kindHome, says: "holds a secret"},
		"changed scan settings":    {after: map[string]string{".abcd/config/pii.json": "{}\n"}, kind: kindHome, says: "pii.json"},
		"a private name":           {after: map[string]string{"b.txt": "for Zorbelfex\n"}, setup: privateNames, kind: kindHome, says: "codename"},
		"a private name in a file's name": {after: map[string]string{"zorbelfex.txt": "plain\n"}, setup: privateNames,
			kind: kindHome, says: "the name of a touched file"},
		"a private key": {after: map[string]string{"b.txt": keyOpening + "\n"}, kind: kindHome, says: "private key"},
		"commit messages past it, and a secret file": {after: map[string]string{".env": "A=b\n"}, message: true,
			kind: kindHome, says: "holds a secret"},
	} {
		t.Run(name, func(t *testing.T) {
			after := map[string]string{}
			if !tc.message {
				after["huge.txt"] = huge
			}
			for p, body := range tc.after {
				after[p] = body
			}
			root, base, head := changeRepo(t, nil, after)
			if tc.message {
				file := filepath.Join(t.TempDir(), "message")
				if err := os.WriteFile(file, []byte(huge), 0o600); err != nil {
					t.Fatal(err)
				}
				gitAt(t, root, "commit", "-q", "--allow-empty", "-F", file)
				head = gitAt(t, root, "rev-parse", "HEAD")
			}
			g := givenOf(t, root, base, head)
			if tc.setup != nil {
				tc.setup(t, root)
			}
			r := refusalOf(t, g)
			if kindOf(r) != tc.kind || !strings.Contains(r.Msg, tc.says) || strings.Contains(strings.ToLower(r.Msg), "zorbelfex") {
				t.Fatalf("refusal is %s: %s\nwant %s, saying %q", kindOf(r), r.Msg, tc.kind, tc.says)
			}
		})
	}
}

// `abcd land review` reads no further than its own limit, and judges nothing
// past it.
func TestTheHandRunAssemblyStopsAtItsReadLimit(t *testing.T) {
	root, base, head := changeRepo(t, nil, map[string]string{".env": "A=b\n",
		"huge.txt": strings.Repeat("a line of a generated text file\n", MaxMaterialBytes/32+1000)})
	t.Setenv("HOME", t.TempDir())
	_, err := screen(context.Background(), Result{Base: base, Head: head}, root, nil, "tok0123456789abcdef", frame{})
	if err == nil || !strings.Contains(err.Error(), "over the cap of 900000 bytes") {
		t.Fatalf("err = %v", err)
	}
}
