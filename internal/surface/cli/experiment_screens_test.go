package cli

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/term/ptytest"
	"github.com/intentdriven/abcd/internal/term/vttest"
	"github.com/intentdriven/abcd/internal/testsecret"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// experimentChildEnv marks a child of this test binary that runs `experiment`
// on a pseudo-terminal as the abcd binary does.
const experimentChildEnv = "ABCD_CLI_EXPERIMENT_PTY_CHILD"

// actAsExperimentChild reports whether the process is that child.
func actAsExperimentChild(marker string, args []string) bool {
	return marker == "1" && len(args) > 0 && args[0] == "experiment"
}

// settleExperimentChild keeps that child from what is the real machine's: the
// settings an organisation gives claude on it, and what it lets abcd read of its
// load.
func settleExperimentChild() {
	if os.Getenv(experimentChildEnv) == "" {
		return
	}
	runner.ClaudeManagedSettingsForTest(filepath.Join(os.Getenv("HOME"), "no-managed-settings"))
	// The child stands for abcd run from the person's own HOME, where the
	// settings read from the account's home alone are read.
	home := os.Getenv("HOME")
	gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil })
	experiment.MetricsForTest(map[matrix.Metric]string{matrix.MetricPowerDraw: "macOS gives the power only to an administrator"})
}

// The keys the tests type.
const (
	typeEsc   = "\x1b"
	typeRight = "\x1b[C"
	typeLeft  = "\x1b[D"
	typeEnter = "\r"
	typeDown  = "\x1b[B"
	typeUp    = "\x1b[A"
	typeCtrlC = "\x03"
)

// experimentConfig is a machine with one model that can review, two priced
// builders on one provider, one local model whose server never answers, and one
// the lab refuses.
const experimentConfig = `{"oracle":{"api":{
"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"anthropic","models":["claude-sonnet-5-5","claude-opus-5-5"]},
"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model","vendor/other"],"pins":{
 "vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"},
 "vendor/other":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/other-20240723"}}},
"local":{"base_url":"http://127.0.0.1:1/v1","models":["Ornith-1.0-35B","Inkling-2-Mini"],"pins":{"Ornith-1.0-35B":
 {"runtime":"ollama","runtime_version":"0.14.2","weights_sha256":"sha256:06C1097EFCE0431C2045FE7B2E5108366E43BEE1B4603A7ADED8F21689E90BCA","quantisation":"Q4_K_M","context_length":32768,"kv_cache_type":"f16"}}}}},
"runner":{"opencode":{},"claude":{}},
"matrix":{"spend_cap":{"amount":25,"unit":"usd"},"cost_per_copy":{
 "anthropic/claude-sonnet-5-5":{"amount":0.10,"unit":"usd"},"anthropic/claude-opus-5-5":{"amount":0.15,"unit":"usd"},
 "openrouter/vendor/model":{"amount":0.05,"unit":"usd"},"openrouter/vendor/other":{"amount":0.10,"unit":"usd"}}}}`

// noReviewerConfig is that machine with no model that can review: those of the
// person's subscription in place of the one with a key of its own.
var noReviewerConfig = regexp.MustCompile(`(?m)^.*"anthropic.*\n|,"claude":\{\}`).ReplaceAllString(experimentConfig, "")

// experimentWorld is a machine and a repository an experiment can run on, its
// harnesses stand-ins.
type experimentWorld struct {
	home, repo, bin string
}

// newExperimentWorld commits four planned intents that are ready and a check
// that the frozen commit passes.
func newExperimentWorld(t *testing.T) experimentWorld {
	t.Helper()
	w := experimentWorld{home: filepath.Join(t.TempDir(), "xq9zhome"), bin: t.TempDir()}
	w.repo = filepath.Join(w.home, "repo")
	if err := os.MkdirAll(filepath.Dir(abcdhome.Path(w.home, "config.json")), 0o700); err != nil {
		t.Fatal(err)
	}
	w.configure(t, experimentConfig)
	for i, name := range []string{"openrouter", "anthropic"} {
		if _, err := credential.Set(w.home, name, credential.Choice{Home: credential.HomeABCD, Value: testsecret.Synthetic(uint64(971+i), 40)}); err != nil {
			t.Fatal(err)
		}
	}
	gitInitAt(t, w.repo)
	writeRel(t, w.repo, "Makefile", "test:\n\t@test ! -f broken.txt\n")
	writeRel(t, w.repo, ".abcd/config.json", `{"experiment":{"check":["make","test"]}}`)
	for _, i := range []struct{ id, title, packages string }{
		{"2612130913387452", "The handover store", "internal/core/one"},
		{"2612141519352628", "A lane's time budget", "internal/core/one, internal/core/two"},
		{"2612141519367751", "The bundled rules have almost no room left", "internal/core/one, internal/core/two, internal/core/three"},
		{"2612141519373071", "The drive's wording", ""},
	} {
		w.intent(t, i.id, i.title, i.packages)
	}
	w.commit(t, "records")

	for name, recorded := range map[string]string{"stream.jsonl": "opencode-run-1.18.31.jsonl", "answers.jsonl": "claude-stream-2.1.302.jsonl"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "core", "runner", "testdata", recorded))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(w.bin, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Once hold names a number, the try after that many starts a child of its
	// own, says both process ids and never ends.
	script := strings.ReplaceAll(`#!/bin/sh
case "$1" in --version|-v) echo 1.18.31; exit 0;; esac
case "$1 $2" in "debug config") /usr/bin/sed 's/{env:[A-Z0-9_]*}//g' "$OPENCODE_CONFIG"; exit 0;; esac
case "$1" in debug) a=ask; read -r c < "$OPENCODE_CONFIG"; case "$c" in *'"external_director?"'*) a=allow;; esac; echo '{"permission":[{"permission":"external_directory","pattern":"*","action":"'$a'"}],"tools":{"task":false}}'; exit 0;; esac
r=''
for a in "$@"; do case "$a" in *'Receipt: '*) r=$(printf '%s\n' "$a" | sed -n 's/^Receipt: //p');; esac; done
echo try >> BIN/tries
while [ -e BIN/gate ] && [ ! -e BIN/open ]; do sleep 0.05; done
if [ -e BIN/hold ] && [ "$(wc -l < BIN/tries)" -gt "$(cat BIN/hold)" ]; then
	sleep 600 &
	echo "$$ $!" > BIN/pids.part && mv BIN/pids.part BIN/pids
	wait
fi
if [ -e BIN/tstp ]; then
	if [ -r /proc/$$/status ]; then sed -n 's/^SigIgn:[[:space:]]*//p' /proc/$$/status > BIN/ignored; fi
	/bin/rm -f BIN/ranon
	sh -c 'kill -TSTP $$; echo ran > BIN/ranon' &
	c=$!
	sleep 1
	if [ -e BIN/ranon ]; then echo went-on > BIN/tstpresult; else echo stopped > BIN/tstpresult; fi
	kill -CONT $c; wait $c
fi
if [ -e BIN/slowpack ]; then cp BIN/slowpack big.txt; fi # a copy that takes a while to pack
echo changed > made.md # a reviewer is shown it whole
if [ -e BIN/partly ]; then echo changed > made.txt; fi # a review reads no .txt
printf '{"schema_version": 1, "outcome": "made"}' > "$r"
cat BIN/stream.jsonl
`, "BIN", w.bin)
	if err := os.WriteFile(filepath.Join(w.bin, "opencode"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	// The reviewer finds no defect. While hold-review is there it starts a child
	// of its own, says both process ids and never ends.
	reviewer := strings.ReplaceAll(`#!/bin/sh
case "$1" in --version|-v) echo '2.1.302 (Claude Code)'; exit 0;; esac
echo review >> BIN/reviews
if [ -e BIN/hold-review ]; then
	sleep 600 &
	echo "$$ $!" > BIN/pids.part && mv BIN/pids.part BIN/pids
	wait
fi
for a in "$@"; do case "$a" in *'Receipt: '*) r=$(printf '%s\n' "$a" | sed -n 's/^Receipt: //p'); b=$(printf '%s\n' "$a" | sed -n 's/^Brief: //p');; esac; done
l=$(/usr/bin/grep -o 'copy-[0-9a-f]\{8\}' "$b" | head -1)
printf '{"label":"%s","verdict":"clean","findings":[],"author_guess":""}' "$l" > "$r"
cat BIN/answers.jsonl
`, "BIN", w.bin)
	if err := os.WriteFile(filepath.Join(w.bin, "claude"), []byte(reviewer), 0o700); err != nil {
		t.Fatal(err)
	}
	return w
}

// reviews is how many readings the stand-in reviewer was asked for.
func (w experimentWorld) reviews(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(w.bin, "reviews"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(raw), "\n")
}

func (w experimentWorld) configure(t *testing.T, config string) {
	t.Helper()
	if err := os.WriteFile(abcdhome.Path(w.home, "config.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (w experimentWorld) intent(t *testing.T, id, title, packages string) {
	t.Helper()
	writeRel(t, w.repo, ".abcd/development/intents/planned/itd-"+id+"-s.md", "---\nid: itd-"+id+"\nslug: s\nspec_id: spc-"+id+"\nkind: standalone\n---\n# "+title+"\n\n"+
		"## Mechanism\n\nWe expect it to work because it is small; shown wrong if it is not.\n\n"+
		"## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- Given x, when y, then z.\n\n"+
		"## Grounds\n\n- pursued: we expect it to read true; shown wrong if it does not\n")
	step := "1. one\n   - builds: it\n   - tests: it\n"
	if packages != "" {
		step = "1. one\n   - builds: it\n   - packages: " + packages + "\n   - tests: it\n"
	}
	writeRel(t, w.repo, ".abcd/development/specs/open/spc-"+id+"-s.md", "---\nid: spc-"+id+"\nslug: s\nintent: itd-"+id+"\n---\n# s\n\n## Summary\n\nA written design record.\n\n## Steps\n\n"+step)
}

func (w experimentWorld) commit(t *testing.T, message string) {
	t.Helper()
	gitCmd(t, w.repo, "add", "-A")
	gitCommit(t, w.repo, "commit", "-q", "-m", message)
}

// slowToPack has every try leave a file that takes seconds to pack in its copy.
// It is written here, once, and each try only copies it: a try that made it
// (as dd from /dev/urandom did) cost the run a minute on a loaded runner, and
// bytes that do not compress pack in a fraction of a second, so a stop typed
// half a second after the line could land after the pack had ended. Text a
// pack must really compress takes seconds. It is not committed: a launch scans
// the clone's files and refuses one over its cap.
func (w experimentWorld) slowToPack(t *testing.T) {
	t.Helper()
	f, err := os.Create(filepath.Join(w.bin, "slowpack"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	rng := rand.New(rand.NewPCG(1, 2))
	line := make([]byte, 64)
	for n := 0; n < 96<<20; n += len(line) + 1 {
		for i := range line {
			line[i] = "0123456789abcdef"[rng.IntN(16)]
		}
		_, _ = out.Write(line)
		_ = out.WriteByte('\n')
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// holdAfter has every try after the first n never end.
func (w experimentWorld) holdAfter(t *testing.T, n int) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(w.bin, "hold"), []byte(strconv.Itoa(n)), 0o600); err != nil {
		t.Fatal(err)
	}
}

// labs is every lab home left in the account's store, and runs every run
// recorded in them.
func (w experimentWorld) labs(t *testing.T) (labs, runs []string) {
	t.Helper()
	labs, err := filepath.Glob(filepath.Join(abcdhome.Path(w.home, "lab"), "*", "lab-*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range labs {
		found, err := filepath.Glob(filepath.Join(l, "state", "matrix", "mx-*"))
		if err != nil {
			t.Fatal(err)
		}
		runs = append(runs, found...)
	}
	return labs, runs
}

// nothingLeft holds an experiment that was not started to its word: no lab
// stands, and the registry says n were made and discarded.
func (w experimentWorld) nothingLeft(t *testing.T, n int) {
	t.Helper()
	if labs, _ := w.labs(t); len(labs) != 0 {
		t.Errorf("the labs %v are left", labs)
	}
	index, err := filepath.Glob(filepath.Join(abcdhome.Path(w.home, "lab"), "*", "index.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	discarded := 0
	for _, f := range index {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		discarded += strings.Count(string(raw), `"discarded"`)
	}
	if discarded != n {
		t.Errorf("the registry says %d labs were discarded, want %d", discarded, n)
	}
}

// experimentSession is one `abcd experiment` at a terminal of its own.
type experimentSession struct {
	t          *testing.T
	pty        *ptytest.Pty
	shell      *exec.Cmd
	dir        string // what the shell says of the command
	pid        int    // the command's
	before     syscall.Termios
	cols, rows int
	at         int // how far the output is read
}

const experimentWait = 60 * time.Second

// underAShell runs its arguments as a person's shell does: the shell leads the
// window's session and outlives the command, so the terminal can be read after
// the command ends, and a window that is closed ends the shell, whose end is
// what hangs the command up. DIR/pid is the command's process and DIR/status
// how it ended; the shell goes once DIR/seen is there.
const underAShell = `trap : INT TERM
/bin/sh -c 'echo $$ > "$DIR/pid.part"; mv "$DIR/pid.part" "$DIR/pid"; exec "$0" "$@"' "$@"
echo $? > "$DIR/status.part"; mv "$DIR/status.part" "$DIR/status"
while [ ! -e "$DIR/seen" ]; do sleep 0.05; done`

// underAJobShell is underAShell with job control on, as a person's shell has:
// the command leads a process group of its own, which is not orphaned, so the
// terminal's stop can really stop it.
const underAJobShell = "set -m\n" + underAShell

// start runs `abcd experiment` in w at a window of cols by rows.
func (w experimentWorld) start(t *testing.T, cols, rows int, env ...string) *experimentSession {
	t.Helper()
	return w.startUnder(t, underAShell, cols, rows, env...)
}

// startUnder is start under the shell the script names.
func (w experimentWorld) startUnder(t *testing.T, script string, cols, rows int, env ...string) *experimentSession {
	t.Helper()
	return w.startArgs(t, script, []string{"experiment"}, cols, rows, env...)
}

// startArgs is startUnder for the command args name.
func (w experimentWorld) startArgs(t *testing.T, script string, args []string, cols, rows int, env ...string) *experimentSession {
	t.Helper()
	s := &experimentSession{t: t, pty: ptytest.Open(t, cols, rows), dir: t.TempDir(), cols: cols, rows: rows}
	var err error
	if s.before, err = ptytest.Attrs(s.pty.Terminal); err != nil {
		t.Fatal(err)
	}
	s.shell = exec.Command("/bin/sh", append([]string{"-c", script, "sh", os.Args[0]}, args...)...)
	s.shell.Dir = w.repo
	s.shell.Env = []string{experimentChildEnv + "=1", "DIR=" + s.dir, "HOME=" + w.home, "PATH=" + w.bin + ":/usr/bin:/bin", "TMPDIR=" + os.TempDir(),
		"TERM=xterm", "LANG=en_US.UTF-8", "USER=" + os.Getenv("USER")}
	for _, name := range runner.PersonsConfigVarsForTest() {
		s.shell.Env = append(s.shell.Env, name+"=")
	}
	s.shell.Env = append(s.shell.Env, env...)
	s.shell.Stdin, s.shell.Stdout, s.shell.Stderr = s.pty.Terminal, s.pty.Terminal, s.pty.Terminal
	s.shell.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := s.shell.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = s.shell.Process.Kill()
		_ = s.shell.Wait()
		if s.pid != 0 {
			gone(t, s.pid)
		}
	})
	s.pid = s.says("pid")
	return s
}

// says waits for a number the shell writes of the command.
func (s *experimentSession) says(name string) int {
	s.t.Helper()
	for deadline := time.Now().Add(2 * experimentWait); ; time.Sleep(10 * time.Millisecond) {
		if raw, err := os.ReadFile(filepath.Join(s.dir, name)); err == nil {
			n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
			if err != nil {
				s.t.Fatal(err)
			}
			return n
		}
		if time.Now().After(deadline) {
			s.t.Fatalf("the shell never said the command's %s; the terminal shows:\n%q", name, s.pty.Output())
		}
	}
}

// signalled sends the command, and nothing else, a signal.
func (s *experimentSession) signalled(sig syscall.Signal) {
	s.t.Helper()
	if err := syscall.Kill(s.pid, sig); err != nil {
		s.t.Fatal(err)
	}
}

// closed closes the window, as its shell sees it: the shell is hung up and
// ends, and its end hangs up the command and takes the terminal from it. It
// returns once the command has ended. (The test's own end cannot close while
// its reader waits on it.)
func (s *experimentSession) closed() {
	s.t.Helper()
	if err := s.shell.Process.Signal(syscall.SIGHUP); err != nil {
		s.t.Fatal(err)
	}
	_ = s.shell.Wait()
	gone(s.t, s.pid)
}

// asks waits for the question title, and until it takes an answer.
func (s *experimentSession) asks(title string) {
	s.t.Helper()
	s.at = s.pty.WaitFor(s.t, s.at, title, experimentWait)
	s.at = s.pty.WaitFor(s.t, s.at, enterReadyMarker, experimentWait)
}

// presses types keys one at a time, each once the one before is drawn.
func (s *experimentSession) presses(keys ...string) {
	s.t.Helper()
	for _, k := range keys {
		s.pty.Type(s.t, k)
		s.pty.Settled(s.t, 60*time.Millisecond)
	}
}

// exitsWith holds the command's end to the status a shell reads, code, and the
// terminal it leaves to the one it was given.
func (s *experimentSession) exitsWith(code int) {
	s.t.Helper()
	if got := s.says("status"); got != code {
		s.t.Errorf("the command ended with %d, want %d; the terminal shows:\n%s", got, code, strings.Join(s.screen().Rows(), "\n"))
	}
	if after, err := ptytest.Attrs(s.pty.Terminal); err != nil || !ptytest.Same(s.before, after) {
		s.t.Errorf("the terminal is left in another mode (%v)", err)
	}
	if s.screen().CursorHidden {
		s.t.Error("the cursor is left hidden")
	}
}

// screen is the window as a person sees it, which takes no escape but the
// drawing's own and no line break that does not return to the margin. A run's
// id and the minutes it took, which no two runs share, are drawn as one run's.
func (s *experimentSession) screen() *vttest.Terminal {
	s.t.Helper()
	return experimentReplay(s.t, s.pty.Settled(s.t, 60*time.Millisecond), s.cols, s.rows)
}

func experimentReplay(t *testing.T, out string, cols, rows int) *vttest.Terminal {
	t.Helper()
	out = strings.ReplaceAll(out, enterReadyMarker, "")
	out = regexp.MustCompile(`mx-[0-9]{12}-[0-9a-f]{4}`).ReplaceAllString(out, "mx-261216120000-0000")
	out = regexp.MustCompile(`took [0-9]+ min`).ReplaceAllString(out, "took 1 min")
	// The day an earlier run ran on, which no two days share, as one day.
	out = regexp.MustCompile(`[0-9]{1,2} (Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\b`).ReplaceAllString(out, "14 Dec")
	out = regexp.MustCompile(`14 Dec( |\x1b\[[0-9;]*m)*[0-9]{2}:[0-9]{2}`).ReplaceAllStringFunc(out, func(m string) string {
		return regexp.MustCompile(`[0-9]{2}:[0-9]{2}$`).ReplaceAllString(m, "15:06")
	})
	for i := range out {
		if out[i] == '\n' && (i == 0 || out[i-1] != '\r') {
			t.Errorf("a line break does not return to the margin: %q", out[max(0, i-30):i+1])
		}
	}
	v := vttest.New(t, cols, rows)
	fmt.Fprint(v, strings.ReplaceAll(out, "\x1b[2K", "\x1b[K"))
	return v
}

// The switch is also read from the environment: the load gate's narrow queue
// counts a flag it does not know after the package as a whole run.
var updatePictures = flag.Bool("update-experiment-pictures", os.Getenv("ABCD_UPDATE_EXPERIMENT_PICTURES") == "1", "rewrite the stored pictures of the experiment's screens")

// looks names the styles a picture may hold.
var looks = map[vttest.Style]string{
	{}:                      "plain",
	{Bold: true}:            "bold",
	{Dim: true}:             "grey",
	{FG: 31}:                "red",
	{FG: 32}:                "green",
	{FG: 33}:                "yellow",
	{FG: 34}:                "blue",
	{FG: 36}:                "cyan",
	{Bold: true, FG: 33}:    "bold yellow",
	{Bold: true, FG: 36}:    "bold cyan",
	{Underline: true}:       "underlined",
	{FG: 31, Bold: true}:    "bold red",
	{FG: 32, Bold: true}:    "bold green",
	{Dim: true, FG: 36}:     "grey cyan",
	{Reverse: true}:         "reversed",
	{Dim: true, Bold: true}: "bold grey",
	{FG: 38}:                "orange",
}

// picture is the window as text a person can read and compare: each row with
// its runs of one style named before them, «grey» and the like, a plain run
// «plain». A blank takes the style of what it follows, since none shows on it.
// The account, which no two machines share, is masked.
func picture(t *testing.T, v *vttest.Terminal) string {
	t.Helper()
	var b strings.Builder
	rows := v.Screen()
	for len(rows) > 0 && rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}
	for i, row := range rows {
		col, look := 1, "plain"
		for _, r := range strings.TrimRight(row, " ") {
			if st := v.StyleAt(i+1, col); r != ' ' || st.Reverse || st.Underline {
				name, ok := looks[st]
				if !ok {
					t.Errorf("row %d, column %d is drawn in a style no picture names: %+v", i+1, col, st)
				}
				if name != look {
					look = name
					b.WriteString("«" + name + "»")
				}
			}
			b.WriteRune(r)
			col += textwidth.Columns(string(r))
		}
		b.WriteByte('\n')
	}
	out := b.String()
	if u, err := user.Current(); err == nil {
		out = strings.ReplaceAll(out, "Account   «plain»"+u.Username, "Account   «plain»the-account")
		out = strings.ReplaceAll(out, "Account   "+u.Username, "Account   the-account")
	}
	return out
}

// pictured holds the window to the picture stored under name.
func (s *experimentSession) pictured(name string) {
	s.t.Helper()
	holdPicture(s.t, name, picture(s.t, s.screen()))
}

// holdPicture holds got to the picture stored under name.
func holdPicture(t *testing.T, name, got string) {
	t.Helper()
	p := filepath.Join("testdata", "experiment", name+".picture")
	if *updatePictures {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the screen %s shows\n%s\nwant\n%s", name, got, want)
	}
}

// The questions' titles.
const (
	asksBuild    = "What should it build?"
	asksPick     = "Which intents to build?"
	asksWork     = "Which should it build?"
	asksReviewer = " every try?"
	asksBuilders = " every try?"
	asksThinking = "How much should each model "
	asksTries    = "How many times should each builder try each task?"
	asksTime     = "How long may each try run before it is stopped?"
	asksStart    = "Start the experiment?"
)

// pickManual answers the Pick step with Manual, its last row.
var pickManual = []string{typeDown, typeDown, typeEnter}

// toStart answers every question, one intent and the two priced builders once
// each, and waits for the Start screen.
func (s *experimentSession) toStart() { s.toStartWith(twoPriced...) }

// twoPriced ticks the two priced builders of experimentConfig, and localAndPriced
// the local model and the first of them.
var (
	twoPriced      = []string{typeDown, typeDown, typeDown, " ", typeDown, " "}
	localAndPriced = []string{typeDown, typeDown, " ", typeDown, " "}
)

// toStartWith is toStart with the builders that keys tick.
func (s *experimentSession) toStartWith(keys ...string) {
	s.t.Helper()
	s.toBuilders()
	s.presses(append(slices.Clone(keys), typeEnter)...)
	s.fromTries()
}

// toBuilders answers the questions before the Builders step and waits for it.
func (s *experimentSession) toBuilders() {
	s.t.Helper()
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(" ", typeEnter)
	s.asks(asksReviewer)
	s.presses(typeEnter)
	s.asks(asksBuilders)
}

// fromTriesAfterThinking is fromTries for a session already past the Thinking step.
func (s *experimentSession) fromTriesAfterThinking() {
	s.t.Helper()
	s.asks(asksTries)
	s.presses(typeUp, typeEnter)
	s.asks(asksTime)
	s.presses(typeEnter)
	s.asks(asksStart)
}

// fromTries answers the questions from the Tries step on, one try each, and
// waits for the Start screen.
func (s *experimentSession) fromTries() {
	s.t.Helper()
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	s.presses(typeUp, typeEnter)
	s.asks(asksTime)
	s.presses(typeEnter)
	s.asks(asksStart)
}

// Every screen of the path, at 80 columns in colour, against its stored
// picture: the first question to the end screen, which follows the y with
// nothing typed. The y records one run, every copy of it made and checked.
func TestEveryExperimentScreenIsDrawnAsApproved(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.asks(asksBuild)
	s.pictured("build-80")
	s.presses(typeEnter)
	s.asks(asksPick)
	s.pictured("pick-80")
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(" ", typeDown, " ")
	s.pictured("work-80")
	s.presses(typeEnter)
	s.asks(asksReviewer)
	s.pictured("reviewer-80")
	s.presses(typeEnter)
	s.asks(asksBuilders)
	s.presses(twoPriced...)
	s.pictured("builders-80")
	s.presses(typeEnter)
	s.asks(asksThinking)
	s.pictured("thinking-80")
	s.presses(typeEnter)
	s.asks(asksTries)
	s.pictured("tries-80")
	s.presses(typeUp, typeEnter)
	s.asks(asksTime)
	s.pictured("time-80")
	s.presses(typeEnter)
	s.asks(asksStart)
	s.pictured("start-80")
	if _, runs := w.labs(t); len(runs) != 0 {
		t.Errorf("%v is recorded before the yes", runs)
	}
	s.presses("y")
	s.exitsWith(0)
	s.pictured("end-80")
	labs, runs := w.labs(t)
	if len(labs) != 1 || len(runs) != 1 {
		t.Fatalf("the labs %v hold the runs %v; want one of each", labs, runs)
	}
	if got := trialsPassed(t, runs[0]); got != 4 {
		t.Errorf("%d tries are recorded as passed, want 4", got)
	}
	if got := w.reviews(t); got != 4 {
		t.Errorf("%d readings were asked for, want one of each try", got)
	}
	if whole, packed := w.copies(t); len(whole) != 0 || len(packed) != 4 {
		t.Errorf("the copies %v are left whole and %v are packed; want all four packed", whole, packed)
	}
}

// A try that also changed a file a reviewer is not shown is read by no one,
// and the end screen says so, naming the file, in place of the verdict.
func TestATryAReviewerCannotBeShownIsDrawnAsNotReviewed(t *testing.T) {
	w := newExperimentWorld(t)
	if err := os.WriteFile(filepath.Join(w.bin, "partly"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	s.exitsWith(0)
	screen := strings.Join(strings.Fields(strings.Join(s.screen().Rows(), " ")), " ")
	if !strings.Contains(screen, "not reviewed: it changed") || !strings.Contains(screen, "made.txt") || strings.Contains(screen, "no defect found") {
		t.Errorf("the end screen does not say the tries were not reviewed and why:\n%s", screen)
	}
	if got := w.reviews(t); got != 0 {
		t.Errorf("%d readings were asked for of tries no reviewer can be shown whole", got)
	}
}

// copies is what is left of the tries' copies of the project: those still whole,
// and those packed into one file each.
func (w experimentWorld) copies(t *testing.T) (whole, packed []string) {
	t.Helper()
	store := abcdhome.Path(w.home, "matrix", "*", "mx-*")
	whole, err := filepath.Glob(filepath.Join(store, "copy_*"))
	if err != nil {
		t.Fatal(err)
	}
	if packed, err = filepath.Glob(filepath.Join(store, "bundles", "copy_*.tar.gz")); err != nil {
		t.Fatal(err)
	}
	return whole, packed
}

// trialsPassed is how many of run's tries are recorded as passed.
func trialsPassed(t *testing.T, run string) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(filepath.Join(run, "trials"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(p)
		if strings.Contains(string(raw), `"status": "passed"`) || strings.Contains(string(raw), `"status":"passed"`) {
			n++
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return n
}

// On the Start screen a key that is neither y nor a way out writes nothing and
// starts nothing, and each way out before the run is recorded clears away the
// lab the plan was made in: ESC, which goes to the question before, Ctrl-C, a
// termination, the terminal closed, and a yes to a plan that changed while it
// was shown.
func TestEveryWayOutOfTheStartScreenClearsItsLabAway(t *testing.T) {
	t.Run("ESC, after keys that mean nothing", func(t *testing.T) {
		w := newExperimentWorld(t)
		s := w.start(t, 80, 40)
		s.toStart()
		if labs, runs := w.labs(t); len(labs) != 1 || len(runs) != 0 {
			t.Fatalf("the Start screen stands on the labs %v and the runs %v; want one lab and no run", labs, runs)
		}
		before := len(s.pty.Output())
		s.presses("n", "x", " ", typeEnter, typeUp, typeDown, "\t", "1")
		if out := s.pty.Output(); len(out) != before {
			t.Errorf("a key with no meaning wrote %q", out[before:])
		}
		if _, runs := w.labs(t); len(runs) != 0 {
			t.Errorf("a key that is not y recorded %v", runs)
		}
		s.presses(typeEsc)
		s.asks(asksTime)
		w.nothingLeft(t, 1)
		s.presses(typeCtrlC)
		s.exitsWith(130)
	})
	t.Run("Ctrl-C", func(t *testing.T) {
		w := newExperimentWorld(t)
		s := w.start(t, 80, 40)
		s.toStart()
		s.presses(typeCtrlC)
		s.exitsWith(130)
		if out := s.pty.Output(); !strings.Contains(out, "interrupted; nothing was started") {
			t.Errorf("the interrupt does not say so: %q", out[s.at:])
		}
		w.nothingLeft(t, 1)
	})
	t.Run("a termination", func(t *testing.T) {
		w := newExperimentWorld(t)
		s := w.start(t, 80, 40)
		s.toStart()
		s.signalled(syscall.SIGTERM)
		s.exitsWith(128 + int(syscall.SIGTERM))
		w.nothingLeft(t, 1)
	})
	t.Run("the terminal closed", func(t *testing.T) {
		w := newExperimentWorld(t)
		s := w.start(t, 80, 40)
		s.toStart()
		s.closed()
		w.nothingLeft(t, 1)
	})
	t.Run("a yes to a plan that changed", func(t *testing.T) {
		w := newExperimentWorld(t)
		s := w.start(t, 80, 40)
		s.toStart()
		w.configure(t, strings.Replace(experimentConfig, `"amount":25`, `"amount":250`, 1))
		s.presses("y")
		s.exitsWith(2)
		if out := s.pty.Output()[s.at:]; !strings.Contains(out, "experiment/not-started") || !strings.Contains(out, "nothing was started") {
			t.Errorf("the refusal does not say nothing was started: %q", out)
		}
		w.nothingLeft(t, 1)
	})
}

// Ctrl-C at any question ends with exit 130 and nothing started; ESC at the
// first, with exit 0.
func TestLeavingAQuestionStartsNothing(t *testing.T) {
	w := newExperimentWorld(t)
	questions := []struct{ title, answer string }{
		{asksBuild, typeEnter}, {asksPick, typeDown + typeDown + typeEnter}, {asksWork, " " + typeEnter}, {asksReviewer, typeEnter},
		{asksBuilders, " " + typeDown + " " + typeEnter},
		{asksThinking, typeEnter}, {asksTries, typeEnter}, {asksTime, typeEnter},
	}
	for n, last := range questions {
		s := w.start(t, 80, 40)
		for _, q := range questions[:n] {
			s.asks(q.title)
			for _, k := range regexp.MustCompile(`\x1b\[.|.|\r`).FindAllString(q.answer, -1) {
				s.presses(k)
			}
		}
		s.asks(last.title)
		s.presses(typeCtrlC)
		s.exitsWith(130)
		if out := s.pty.Output(); !strings.Contains(out, "interrupted; nothing was started") {
			t.Errorf("Ctrl-C at %q does not say so: %q", last.title, out[s.at:])
		}
	}
	s := w.start(t, 80, 40)
	s.asks(asksBuild)
	s.presses(typeEsc)
	s.exitsWith(0)
	if rows := s.screen().Rows(); !slices.Equal(rows, []string{"  nothing was started"}) {
		t.Errorf("ESC at the first question leaves %q", rows)
	}
	w.nothingLeft(t, 0)
}

// gone waits for a process to end.
func gone(t *testing.T, pid int) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); syscall.Kill(pid, 0) == nil; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Errorf("the process %d the run started is still alive", pid)
			_ = syscall.Kill(pid, syscall.SIGKILL)
			return
		}
	}
}

// Ctrl-C, a termination and a closed terminal in the middle of a try each end
// the try's runner and the runner's own child, and keep the try that had
// ended, with what is kept said where there is still a terminal.
func TestStoppingARunKeepsItsFinishedTries(t *testing.T) {
	for name, stop := range map[string]func(*testing.T, *experimentSession){
		"Ctrl-C":              func(t *testing.T, s *experimentSession) { s.pty.Type(t, typeCtrlC) },
		"a termination":       func(_ *testing.T, s *experimentSession) { s.signalled(syscall.SIGTERM) },
		"the terminal closed": func(_ *testing.T, s *experimentSession) { s.closed() },
	} {
		t.Run(name, func(t *testing.T) {
			w := newExperimentWorld(t)
			w.holdAfter(t, 1)
			s := w.start(t, 80, 40)
			s.toStart()
			s.presses("y")
			pids := w.held(t, s)
			stop(t, s)
			if name != "the terminal closed" {
				s.exitsWith(130)
				if out := s.pty.Output(); !strings.Contains(out, "stopped; 1 of 2 tries are kept") || strings.Contains(out, "Finished") {
					t.Errorf("the stop does not say what is kept: %q", out[s.at:])
				}
			}
			for _, pid := range pids {
				gone(t, pid)
			}
			_, runs := w.labs(t)
			if len(runs) != 1 {
				t.Fatalf("the runs are %v; want the one that was stopped", runs)
			}
			if got := trialsPassed(t, runs[0]); got != 1 {
				t.Errorf("%d finished tries are kept, want 1", got)
			}
		})
	}
}

// Where no model can review, the Reviewer step says so and what to set up, ENTER
// goes on, and the plan and the end say it too: the run asks no reading.
func TestWhereNoModelCanReviewTheRunSaysSo(t *testing.T) {
	w := newExperimentWorld(t)
	w.configure(t, noReviewerConfig)
	s := w.start(t, 80, 60)
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(" ", typeEnter)
	s.asks(asksReviewer)
	s.pictured("reviewer-none-80")
	s.presses(" ", typeDown, typeEnter)
	s.asks(asksBuilders)
	s.presses(typeDown, " ", typeDown, " ", typeEnter)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	s.presses(typeUp, typeEnter)
	s.asks(asksTime)
	s.presses(typeEnter)
	s.asks(asksStart)
	s.pictured("start-unreviewed-80")
	s.presses("y")
	s.exitsWith(0)
	s.pictured("end-unreviewed-80")
	if got := w.reviews(t); got != 0 {
		t.Errorf("%d readings were asked for, want none", got)
	}
}

// With a model that can review, the Reviewer step is not passed without one;
// with Opus 5.5 among them it starts there.
func TestTheReviewerStepIsNotPassedWithoutOne(t *testing.T) {
	w := newExperimentWorld(t)
	w.configure(t, strings.ReplaceAll(experimentConfig, "claude-opus-5-5", "claude-fable-5"))
	s := w.start(t, 80, 40)
	s.asks(asksBuild)
	s.presses(typeEnter)
	s.asks(asksPick)
	s.presses(pickManual...)
	s.asks(asksWork)
	s.presses(" ", typeEnter)
	s.asks(asksReviewer)
	s.presses(typeEnter, typeEnter)
	s.pictured("reviewer-refused-80")
	s.presses(" ", typeDown, " ", typeEnter)
	s.asks(asksBuilders)
	if got := s.sees(); !strings.Contains(got, "├─ Reviewer   claude-fable-5") {
		t.Errorf("the reviewer ticked last is not the answer:\n%s", got)
	}
}

// While the reviewer reads the last tries the screen says so, and Ctrl-C then
// ends the reviewer and its own child and keeps every try.
func TestStoppingAReviewKeepsEveryTry(t *testing.T) {
	w := newExperimentWorld(t)
	if err := os.WriteFile(filepath.Join(w.bin, "hold-review"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	pids := w.held(t, s)
	s.pictured("reading-80")
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	if out := s.pty.Output(); !strings.Contains(out, "stopped; 2 of 2 tries are kept") {
		t.Errorf("the stop does not say what is kept: %q", out[s.at:])
	}
	if rows := strings.Join(s.screen().Rows(), "\n"); strings.Contains(rows, "is reading") {
		t.Errorf("the screen still says the reviewer reads:\n%s", rows)
	}
	for _, pid := range pids {
		gone(t, pid)
	}
	if whole, packed := w.copies(t); len(whole) != 2 || len(packed) != 0 {
		t.Errorf("a stopped run leaves the copies %v whole and %v packed; want both whole", whole, packed)
	}
}

// While the copies are packed the screen says so, and Ctrl-C then ends the
// packing: the copy being packed and those after it stay whole, no half-written
// pack is left, and the run ends stopped, with 130, its results kept.
func TestStoppingWhileTheCopiesArePackedKeepsEveryTry(t *testing.T) {
	w := newExperimentWorld(t)
	w.slowToPack(t)
	s := w.start(t, 80, 40)
	s.toStart()
	s.presses("y")
	// Each try writes 200 MB before it ends, so the tries get a wait of their
	// own, sized for a loaded runner; the packing then gets the usual one.
	s.at = s.pty.WaitFor(t, s.at, "the reviewer is reading the tries", 5*experimentWait)
	s.at = s.pty.WaitFor(t, s.at, "packing the copies away", experimentWait)
	// Past the sweep's own first reads (git among them, which the terminal's
	// Ctrl-C ends as well), so it is the packing that is stopped.
	time.Sleep(500 * time.Millisecond)
	s.pty.Type(t, typeCtrlC)
	s.exitsWith(130)
	if out := s.pty.Output(); !strings.Contains(out, "stopped; 2 of 2 tries are kept") {
		t.Errorf("the stop does not say what is kept: %q", out[s.at:])
	}
	rows := strings.Join(s.screen().Rows(), "\n")
	if strings.Contains(rows, "Finished") || strings.Contains(rows, "packing the copies away") {
		t.Errorf("the last screen is\n%s\nwant a stop, with the packing line erased", rows)
	}
	whole, packed := w.copies(t)
	if len(whole) == 0 || len(whole)+len(packed) != 2 {
		t.Errorf("a stopped packing leaves the copies %v whole and %v packed; want the one it ended whole", whole, packed)
	}
	if left, _ := filepath.Glob(filepath.Join(abcdhome.Path(w.home, "matrix", "*", "mx-*"), "bundles", "*")); len(left) != len(packed) {
		t.Errorf("the bundles folder holds %v beside the packs %v", left, packed)
	}
}

// held waits for a stand-in that never ends and gives its process and its child's.
func (w experimentWorld) held(t *testing.T, s *experimentSession) []int {
	t.Helper()
	for deadline := time.Now().Add(experimentWait); ; time.Sleep(20 * time.Millisecond) {
		raw, _ := os.ReadFile(filepath.Join(w.bin, "pids"))
		var pids []int
		for _, f := range strings.Fields(string(raw)) {
			n, err := strconv.Atoi(f)
			if err != nil {
				t.Fatal(err)
			}
			pids = append(pids, n)
		}
		if len(pids) == 2 {
			return pids
		}
		if time.Now().After(deadline) {
			t.Fatalf("nothing is held; the terminal shows:\n%q", s.pty.Output())
		}
	}
}

// A run one of whose tries never ran ends in Failed, with exit 0: here the
// local model's server gives no answer. With nothing ticked to record, no
// reading of the real machine is on its end screen.
func TestARunWithATryThatNeverRanEndsInFailed(t *testing.T) {
	w := newExperimentWorld(t)
	s := w.start(t, 80, 40)
	s.toBuilders()
	s.presses(append(slices.Clone(localAndPriced), typeEnter)...)
	s.asks(asksMetrics)
	s.presses(" ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeDown, " ", typeEnter)
	s.fromTries()
	if got := s.sees(); !strings.Contains(got, "Metrics    «plain»none") && !strings.Contains(got, "Metrics    none") {
		t.Errorf("with nothing ticked the plan's tree is\n%s", got)
	}
	s.presses("y")
	s.exitsWith(0)
	s.pictured("failed-80")
	if rows := strings.Join(s.screen().Rows(), "\n"); !strings.Contains(rows, "✗ Failed") || strings.Contains(rows, "Finished") {
		t.Errorf("the end is\n%s\nwant Failed", rows)
	}
}

// An experiment on a machine that switched the fence off says once that its
// agents are not fenced.
func TestAnExperimentSaysItsAgentsAreNotFenced(t *testing.T) {
	w := newExperimentWorld(t)
	set := strings.Replace(experimentConfig, `"claude":{}},`, `"claude":{},"sandbox":{"off":true}},`, 1)
	if set == experimentConfig {
		t.Fatal("no runner block to set the switch in")
	}
	w.configure(t, set)
	s := w.start(t, 80, 60)
	s.toStart()
	s.presses("y")
	s.exitsWith(0)
	if got := strings.Count(s.pty.Output(), fenceNotFencedLine); got != 1 {
		t.Errorf("said %d times, want once", got)
	}
}

// An item's title that holds an escape sequence reaches the terminal masked,
// on the Work screen and on every one after it.
func TestAnItemsTitleIsDrawnMasked(t *testing.T) {
	w := newExperimentWorld(t)
	w.intent(t, "2612010000000001", "Red \x1b[31mherring\u2028two", "internal/core/one")
	w.commit(t, "a title from elsewhere")
	s := w.start(t, 80, 40)
	s.toStart()
	out := s.pty.Output()
	if strings.Contains(out, "\x1b[31mherring") {
		t.Error("the title's escape sequence reaches the terminal")
	}
	s.screen() // fails the test on an escape the drawing does not make
	if strings.ContainsAny(out, "\u2028\u2029") {
		t.Error("the title's line separator reaches the terminal")
	}
	if !strings.Contains(out, "Red ?[31mherring") {
		t.Errorf("the masked title is not on the Work screen: %q", out)
	}
	s.presses(typeCtrlC)
	s.exitsWith(130)
}

// One model may be both reviewer and builder, and abcd says so where the person
// decides it: on that model's row in the Builders step, and in the plan the
// person says yes to, at both widths.
func TestAModelThatReviewsAndBuildsIsSaidWhereThePersonDecides(t *testing.T) {
	for _, cols := range []int{80, 40} {
		t.Run(strconv.Itoa(cols), func(t *testing.T) {
			w := newExperimentWorld(t)
			s := w.start(t, cols, 70)
			s.toBuilders()
			s.pictured("builders-own-" + strconv.Itoa(cols))
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the Builders screen run into the window's edge", n)
			}
			s.presses(" ", typeDown, " ", typeEnter) // Sonnet and Opus, the reviewer
			// A narrow window wraps a question's title, so each is waited for
			// by its being ready to take an answer.
			s.drawn()
			s.presses(typeEnter) // the Thinking step, as set
			s.drawn()
			s.presses(typeUp, typeEnter)
			s.drawn()
			s.presses(typeEnter)
			s.drawn()
			s.pictured("start-own-" + strconv.Itoa(cols))
			if n := s.screen().Wrapped(); n != 0 {
				t.Errorf("%d rows of the plan run into the window's edge", n)
			}
			s.presses(typeCtrlC)
			s.exitsWith(130)
		})
	}
}
