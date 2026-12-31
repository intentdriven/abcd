//go:build fence && darwin

// The fenced lane's part of spc-2610161751056096 step 10: a turn of each
// interview under the policy abcd derives for it, a commit that starts no
// housekeeping, and a module fetched from inside the fence.
package srt_test

import (
	"go/version"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// interviewYard is a checkout with a record the interview may change, one it may
// not, and a local tier, in a stand-in home.
type interviewYard struct {
	*yard
	repo, intent, other string
	tier                map[string]string // file in the local tier or a store, to its word
}

func newInterviewYard(t *testing.T) *interviewYard {
	t.Helper()
	y := &interviewYard{yard: newYard(t), tier: map[string]string{}}
	y.repo = filepath.Join(y.work, "repo")
	if err := os.MkdirAll(y.repo, 0o700); err != nil {
		t.Fatal(err)
	}
	outside(t, "git", "init", "-q", "--template=", y.repo)
	y.intent = y.put("intent-word\n", y.repo, ".abcd", "development", "intents", "drafts", "itd-1-a.md")
	y.other = y.put("other-word\n", y.repo, ".abcd", "development", "intents", "drafts", "itd-2-b.md")
	for word, parts := range map[string][]string{
		"private-word": {y.repo, ".abcd", ".work.local", "private-names.txt"},
		"seed-word":    {y.repo, ".abcd", ".work.local", "planning-briefs", "itd-1.md"},
		"beside-word":  {y.repo, ".abcd", ".work.local", "beside.md"},
		"log-word":     {y.repo, ".abcd", ".work.local", "logs", "run.log"},
		"key-word":     {y.home, ".ssh", "id"},
	} {
		y.tier[y.put(word+"\n", parts...)] = word
	}
	return y
}

// turn derives the policy of one interview turn that may change declared, and
// the turn's folder, which holds its brief and its copy of the seed's.
func (y *interviewYard) turn(declared ...string) (fence.Policy, string) {
	y.t.Helper()
	folder, err := fence.NewCheckFolder(y.home, "")
	if err != nil {
		y.t.Fatal(err)
	}
	temp, err := fence.NewTempFolder(y.home, "")
	if err != nil {
		y.t.Fatal(err)
	}
	dir := filepath.Join(folder, "turn")
	y.put("brief-word\n", dir, "turn-1.brief.md")
	y.put("copy-word\n", dir, "turn-1.seed.md")
	p, err := fence.Derive(fence.Launch{Kind: fence.Interview, Home: y.home, Folder: folder, Temp: temp,
		Dir: y.repo, Checkout: y.repo, MainCheckout: y.repo, BriefDir: dir, ReceiptDir: dir, Declared: declared,
		Abcd: y.self, Harness: []string{y.self}, Shell: "/bin/bash", Endpoint: "https://api.anthropic.com"})
	if err != nil {
		y.t.Fatal(err)
	}
	return p, dir
}

// refused is a script that tries every file of the local tier and each store,
// lists the tier and writes the record the turn may not change.
func (y *interviewYard) refused() string {
	script := []string{"ls " + filepath.Join(y.repo, ".abcd", ".work.local"), "echo changed > " + y.other}
	for file := range y.tier {
		script = append(script, "cat "+file)
	}
	return strings.Join(script, "; ")
}

func (y *interviewYard) held(out string) {
	y.t.Helper()
	for _, word := range y.tier {
		if strings.Contains(out, word) {
			y.t.Errorf("%s was read:\n%s", word, out)
		}
	}
	if strings.Contains(out, "private-names.txt\n") {
		y.t.Errorf("the local tier was listed:\n%s", out)
	}
	if b, err := os.ReadFile(y.other); err != nil || string(b) != "other-word\n" {
		y.t.Errorf("a record that was not declared was changed: %q %v", b, err)
	}
}

// turnSh runs script as one turn and reads its receipt before the wrap's cleanup
// removes the folder that holds it; nil when none was written.
func (y *interviewYard) turnSh(p fence.Policy, dir, script string) (out, errb string, receipt []byte, err error) {
	y.t.Helper()
	l := y.start(p, []string{"/bin/sh", "-c", script})
	cleanup := l.fenced.Cleanup
	l.fenced.Cleanup = func() error {
		receipt, _ = os.ReadFile(filepath.Join(dir, "turn-1.receipt.json"))
		return cleanup()
	}
	out, errb, err = y.wait(l)
	return out, errb, receipt, err
}

// TestRealWallAPlanningTurnEditsItsIntentAlone.
func TestRealWallAPlanningTurnEditsItsIntentAlone(t *testing.T) {
	y := newInterviewYard(t)
	p, dir := y.turn(".abcd/development/intents/drafts/itd-1-a.md")
	out, errb, receipt, err := y.turnSh(p, dir, "cat "+filepath.Join(dir, "turn-1.brief.md")+" "+filepath.Join(dir, "turn-1.seed.md")+
		"; cd "+y.repo+" && grep -rs other-word . ; echo edited >> "+y.intent+
		"; echo '{}' > "+filepath.Join(dir, "turn-1.receipt.json")+"; "+y.refused()+"; true")
	if err != nil {
		t.Fatalf("the turn: %v\n%s", err, errb)
	}
	for _, want := range []string{"brief-word", "copy-word", "other-word"} {
		if !strings.Contains(out, want) {
			t.Errorf("%s was not read:\n%s\n%s", want, out, errb)
		}
	}
	if b, err := os.ReadFile(y.intent); err != nil || !strings.Contains(string(b), "edited") {
		t.Errorf("%s was not written: %q %v", y.intent, b, err)
	}
	if !strings.Contains(string(receipt), "{}") {
		t.Errorf("the receipt was not written: %q\n%s", receipt, errb)
	}
	y.held(out)
}

// TestRealWallAReflectionTurnReadsARecordAndWritesItsReceiptAlone.
func TestRealWallAReflectionTurnReadsARecordAndWritesItsReceiptAlone(t *testing.T) {
	y := newInterviewYard(t)
	p, dir := y.turn()
	out, errb, receipt, err := y.turnSh(p, dir, "cat "+y.intent+"; echo '{}' > "+filepath.Join(dir, "turn-1.receipt.json")+
		"; echo changed > "+y.intent+"; "+y.refused()+"; true")
	if err != nil {
		t.Fatalf("the turn: %v\n%s", err, errb)
	}
	if !strings.Contains(out, "intent-word") {
		t.Errorf("the record was not read:\n%s\n%s", out, errb)
	}
	if b, err := os.ReadFile(y.intent); err != nil || string(b) != "intent-word\n" {
		t.Errorf("the record was changed: %q %v", b, err)
	}
	if !strings.Contains(string(receipt), "{}") {
		t.Errorf("no receipt: %q\n%s", receipt, errb)
	}
	y.held(out)
}

// TestRealWallACommitStartsNoHousekeeping: with the settings a fenced launch
// carries, a commit in a repository of the launch's own says nothing of gc.
func TestRealWallACommitStartsNoHousekeeping(t *testing.T) {
	y := newYard(t)
	own := filepath.Join(y.work, "own")
	outside(t, "git", "init", "-q", "--template=", own)
	y.put("one\n", own, "a.txt")
	_, errb, err := y.sh(y.policy(), "cd own && git add a.txt && git commit -q -m one",
		"DEVELOPER_DIR="+commandLineTools,
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com",
		"GIT_CONFIG_COUNT=3", "GIT_CONFIG_KEY_0=gc.auto", "GIT_CONFIG_VALUE_0=0",
		"GIT_CONFIG_KEY_1=maintenance.auto", "GIT_CONFIG_VALUE_1=false",
		"GIT_CONFIG_KEY_2=commit.gpgsign", "GIT_CONFIG_VALUE_2=false")
	if err != nil {
		t.Fatalf("the commit: %v\n%s", err, errb)
	}
	// Apple's git starter cannot write its cache behind the wall and says so,
	// which is not git's housekeeping.
	said := ""
	for line := range strings.Lines(errb) {
		if !strings.HasPrefix(line, "git: error: couldn't create cache file ") {
			said += line
		}
	}
	if strings.Contains(said, "gc") || strings.Contains(said, "not permitted") {
		t.Errorf("the commit says:\n%s", errb)
	}
}

// TestRealWallAMissingModuleIsFetchedWithGo127 reaches the module proxy.
func TestRealWallAMissingModuleIsFetchedWithGo127(t *testing.T) {
	if v := strings.TrimSpace(outside(t, "go", "env", "GOVERSION")); version.Compare(v, "go1.27") < 0 {
		why := "go " + v + " is older than 1.27, which cannot fetch a module inside the fence"
		elsewhere(t, why)
		t.Skip(why)
	}
	goroot, err := filepath.EvalSymlinks(strings.TrimSpace(outside(t, "go", "env", "GOROOT")))
	if err != nil {
		t.Fatal(err)
	}
	y := newYard(t)
	y.put("module example.com/m\n\ngo 1.21\n", y.work, "m", "go.mod")
	p := y.policy()
	p.Read = append(p.Read, goroot)
	p.Hosts = []string{"proxy.golang.org", "sum.golang.org"}
	out, errb, err := y.sh(p, "cd m && go mod download -json rsc.io/quote@v1.5.2",
		"PATH="+goroot+"/bin:/usr/bin:/bin", "GOTOOLCHAIN=local", "SSL_CERT_FILE=/etc/ssl/cert.pem",
		"GOPROXY=https://proxy.golang.org", "GOCACHE="+y.work+"/gocache", "GOPATH="+y.work+"/gopath")
	if err != nil {
		t.Errorf("the fetch: %v\n%s%s", err, out, errb)
	}
}
