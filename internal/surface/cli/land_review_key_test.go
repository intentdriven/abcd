package cli

import (
	"strconv"
	"strings"
	"testing"
)

// Land review calls no provider for a branch with a private key in it, wherever
// among the texts it gathers the key turns up. Markers are assembled from halves at run time and
// every body is synthetic.

func TestLandReviewSendsNothingWhereAPrivateKeyIsReported(t *testing.T) {
	mark := "PRIVATE" + " KEY-----"
	begin, end := "-----BEGIN "+mark, "-----END "+mark
	body := keyBody(2612263300, 4)
	const byTheAugmenter = "zz-reported-as-a-key"
	inFile := func(text string) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) { onBranch(t, dir, map[string]string{"notes/setup.txt": text}) }
	}
	const current, before = `"notes/setup.txt"`, `"notes/setup.txt" as it was before the change`
	for name, c := range map[string]struct {
		arrange func(t *testing.T, dir string)
		line    int
		of      string
	}{
		"a key over lines":    {inFile(keyFile(body)), 2, current},
		"a key on one line":   {inFile("notes\nk := \"" + begin + `\n` + body[0] + `\n` + end + "\"\n"), 2, current},
		"a key cut short":     {inFile("notes\n" + begin + "\n" + body[0] + "\n"), 2, current},
		"a marker only named": {inFile("notes\na key opens with " + begin + " and closes.\n"), 2, current},
		"a key the change removes": {func(t *testing.T, dir string) {
			onMain(t, dir, map[string]string{"notes/setup.txt": keyFile(body)})
			onBranch(t, dir, map[string]string{"notes/setup.txt": "notes on setup\nmore notes\n"})
		}, 2, before},
		"a key in a commit message": {func(t *testing.T, dir string) {
			writeRel(t, dir, "notes/setup.txt", "notes\n")
			gitCmd(t, dir, "add", "-A")
			gitCommit(t, dir, "commit", "-q", "-m", "a fixture\n\n"+keyFile(body))
		}, 4, "a commit message"},
		"a key far from the edit": {func(t *testing.T, dir string) {
			onMain(t, dir, map[string]string{"notes/setup.txt": keyFile(body)})
			onBranch(t, dir, map[string]string{"notes/setup.txt": keyFile(body) + "one line more\n"})
		}, 2, before},
		// No marker stands here: only the outside scanner reports it.
		"a key the augmenter reports": {func(t *testing.T, dir string) {
			armGitleaks(t, dir, `grep -q `+byTheAugmenter+` "$src/transcript.txt" && `+
				`printf '[{"RuleID":"private-key","Secret":"`+byTheAugmenter+`"}]' > "$report"`+"\nexit 0\n")
			onBranch(t, dir, map[string]string{"notes/setup.txt": "notes\nstored = " + byTheAugmenter + "\n"})
		}, 2, current},
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			c.arrange(t, dir)
			f, code, stdout, stderr := reviewParts(t, dir)
			want := "what looks like part of a private key at line " + strconv.Itoa(c.line) + " of " + c.of
			if code != 1 || f.calls.Load() != 0 {
				t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
			}
			for _, say := range []string{want, "nothing was sent", "a reviewer that runs locally"} {
				if !strings.Contains(stderr, say) {
					t.Errorf("the refusal lacks %q: %q", say, stderr)
				}
			}
			for _, content := range append([]string{byTheAugmenter}, body...) {
				if strings.Contains(stdout+stderr, content) {
					t.Errorf("the refusal shows the key: %q", stderr)
				}
			}
		})
	}
}

func TestLandReviewReviewsABranchThatHoldsNoKey(t *testing.T) {
	dir, _ := landWorld(t)
	onBranch(t, dir, map[string]string{"notes/setup.txt": "a note on private keys\nrotate(everything)\n"})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 || f.calls.Load() != 1 {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	if sent := sentText(t, f); !strings.Contains(sent, "rotate(everything)") {
		t.Errorf("the file was not sent:\n%s", sent)
	}
}
