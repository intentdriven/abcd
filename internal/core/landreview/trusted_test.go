package landreview

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// committed writes files into the repository at root, commits them and returns
// the commit.
func committed(t *testing.T, root string, files map[string]string) string {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = gittest.Env(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("add", "-A")
	git("commit", "-q", "-m", "more")
	return git("rev-parse", "HEAD")
}

// TestTheTrustedCommitDecidesWhatMayBeSent: a range may start at a commit the
// change itself made, so the scan settings are compared with the commit the
// caller trusts, and the declared fixture paths are read from it.
func TestTheTrustedCommitDecidesWhatMayBeSent(t *testing.T) {
	t.Run("scan settings the range's start already changed", func(t *testing.T) {
		root, trusted, _ := markerRepo(t, "plain\n")
		base := committed(t, root, map[string]string{".abcd/config/pii.json": "{}\n"})
		head := committed(t, root, map[string]string{"c.txt": "c\n"})
		g := givenOf(t, root, base, head)
		if _, err := Screen(context.Background(), g); err != nil {
			t.Fatalf("judged at the range's start: %v", err)
		}
		g.Trusted = trusted
		if r := refusalOf(t, g); !r.Home || !strings.Contains(r.Msg, "pii.json") {
			t.Fatalf("refusal = %+v", r)
		}
	})
	t.Run("a fixture list the range's start already added", func(t *testing.T) {
		root, trusted, _ := markerRepo(t, "plain\n")
		base := committed(t, root, map[string]string{".abcd/config.json": `{"land_review":{"fixture_paths":["test.pem"]}}` + "\n"})
		head := committed(t, root, map[string]string{"test.pem": "not a key\n"})
		g := givenOf(t, root, base, head)
		if _, err := Screen(context.Background(), g); err != nil {
			t.Fatalf("judged at the range's start: %v", err)
		}
		g.Trusted = trusted
		if r := refusalOf(t, g); !strings.Contains(r.Msg, "test.pem") || !strings.Contains(r.Msg, "named like a file that holds a secret") {
			t.Fatalf("refusal = %+v", r)
		}
	})
}

// TestTheTrustedCommitSaysWhichFilesAreGenerated: a generated file is sent in
// part, and which files are generated is read where the scan settings are.
func TestTheTrustedCommitSaysWhichFilesAreGenerated(t *testing.T) {
	long := func(changed string) string {
		var b strings.Builder
		for i := range 600 {
			if i == 300 {
				b.WriteString(changed + "\n")
				continue
			}
			fmt.Fprintf(&b, "line %d of a long file\n", i)
		}
		return b.String()
	}
	const marks = "long.txt linguist-generated\n"
	for name, tc := range map[string]struct {
		trusted, base string
		inPart        []string
	}{
		"marked at the range's start alone":  {"\n", marks, nil},
		"marked at the trusted commit alone": {marks, "\n", []string{"long.txt"}},
	} {
		t.Run(name, func(t *testing.T) {
			root, _, _ := markerRepo(t, "plain\n")
			trusted := committed(t, root, map[string]string{".gitattributes": tc.trusted})
			base := committed(t, root, map[string]string{".gitattributes": tc.base, "long.txt": long("as it was")})
			head := committed(t, root, map[string]string{"long.txt": long("as it is now")})
			g := givenOf(t, root, base, head)
			g.Trusted = trusted
			screened, err := Screen(context.Background(), g)
			if err != nil {
				t.Fatal(err)
			}
			if got := screened.InPart(); !slices.Equal(got, tc.inPart) {
				t.Fatalf("in part = %q, want %q", got, tc.inPart)
			}
		})
	}
}
