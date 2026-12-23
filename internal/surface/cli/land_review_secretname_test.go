package cli

import (
	"strings"
	"testing"
)

// A touched file whose name says it holds a secret is never sent: the review is
// refused, exit 1 and nothing sent, naming the path, whether the branch adds,
// changes or deletes it (a deleted file's whole text travels in the diff).
func TestLandReviewRefusesATouchedFileNamedLikeASecret(t *testing.T) {
	for _, name := range []string{"conf/.env", ".env.local", ".env.production", "tls/server.pem", "keys/api.key", "id_rsa", "deploy/id_ed25519",
		"store.p12", "store.pfx", "gcp/credentials-prod.json", "Credentials.JSON"} {
		dir, _ := landWorld(t)
		writeRel(t, dir, name, "not a vendor-shaped token, just words\n")
		gitCmd(t, dir, "add", "-A")
		gitCommit(t, dir, "commit", "-q", "-m", "adds "+name)
		head := headOf(t, dir)
		f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
		reviewHome(t, f, false)
		code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
		if code != 1 || !strings.Contains(stderr, name) || !strings.Contains(stderr, "nothing was sent") {
			t.Errorf("%s: exit %d, stderr %q", name, code, stderr)
		}
		if f.calls.Load() != 0 {
			t.Errorf("%s: %d requests reached the provider", name, f.calls.Load())
		}
	}
}

func TestLandReviewRefusesADeletedFileNamedLikeASecret(t *testing.T) {
	dir, _ := landWorld(t)
	gitCmd(t, dir, "checkout", "-q", "main")
	writeRel(t, dir, "old.pem", "words only\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a pem on the default branch")
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "fetch", "-q", "origin")
	gitCmd(t, dir, "checkout", "-q", "feat/x")
	gitCmd(t, dir, "rebase", "-q", "main")
	gitCmd(t, dir, "rm", "-q", "old.pem")
	gitCommit(t, dir, "commit", "-q", "-m", "the pem goes")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "old.pem") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
}

// Names that only look alike are sent as ordinary files.
func TestLandReviewSendsAFileWhoseNameOnlyLooksLikeASecret(t *testing.T) {
	dir, _ := landWorld(t)
	writeRel(t, dir, "environment.go", "package x\n")
	writeRel(t, dir, "keyboard.txt", "keys\n")
	writeRel(t, dir, ".env.example", "A=1\n")
	writeRel(t, dir, "app/.ENV.Template", "A=1\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "ordinary names")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}
