package autonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// promptStore is a managed checkout's away store under a HOME the test owns,
// with the checkout's root and that home.
func promptStore(t *testing.T) (Store, string, string) {
	t.Helper()
	root, home := managedCopy(t)
	_, st, err := Resolve(root, Options{Home: home})
	if err != nil {
		t.Fatal(err)
	}
	return st, root, home
}

func mustRecord(t *testing.T, st Store, root string, p Prompt, at time.Time) {
	t.Helper()
	if err := st.RecordPrompt(root, p, at); err != nil {
		t.Fatal(err)
	}
}

func mustPrompts(t *testing.T, st Store) []Prompt {
	t.Helper()
	got, err := st.Prompts()
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// A refused prompt and a waiting one are kept in the away store's folder,
// owner-only, and read back newest first with every field the listing names.
func TestRecordPromptKeepsEachPromptNewestFirst(t *testing.T) {
	st, root, _ := promptStore(t)
	t0 := time.Date(2026, 11, 29, 3, 17, 0, 0, time.UTC)
	mustRecord(t, st, root, Prompt{Session: "s-one", Tool: "Bash", Summary: "git status",
		Reason: PromptReasonAway, Outcome: PromptRefused}, t0)
	mustRecord(t, st, root, Prompt{Session: "s-two", Summary: "Claude needs your permission to use Bash",
		Reason: PromptReasonUnattended, Outcome: PromptWaiting}, t0.Add(time.Hour))
	got := mustPrompts(t, st)
	if len(got) != 2 {
		t.Fatalf("got %d prompts, want 2: %+v", len(got), got)
	}
	if got[0].Session != "s-two" || got[0].Outcome != PromptWaiting || got[0].Reason != PromptReasonUnattended ||
		!got[0].At.Equal(t0.Add(time.Hour)) || got[0].Tool != "Bash" {
		t.Errorf("newest = %+v", got[0])
	}
	if got[1].Session != "s-one" || got[1].Tool != "Bash" || got[1].Summary != "git status" ||
		got[1].Outcome != PromptRefused || got[1].Reason != PromptReasonAway || !got[1].At.Equal(t0) {
		t.Errorf("oldest = %+v", got[1])
	}
	fi, err := os.Lstat(filepath.Join(st.Dir(), PromptsFile))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != abcdhome.FileMode {
		t.Errorf("%s mode = %v, want %v", PromptsFile, fi.Mode().Perm(), abcdhome.FileMode)
	}
}

// A waiting prompt's message is kept only in the host's known shape, "<name>
// needs your permission to use <tool>", and then names the tool too. Any
// other message is dropped, keeping the tool name alone when the hook gave
// one. A session id abcd would not key a file on is dropped.
func TestRecordPromptKeepsOnlyTheHostsMessageShape(t *testing.T) {
	_, _, home := promptStore(t)
	other := "cat " + filepath.Join(home, "notes.txt") + " \x1b[31m https://user:sekrit@example.com/x"
	for _, tc := range []struct {
		name, msg, tool, wantSummary, wantTool string
	}{
		{"the host's shape", "Claude needs your permission to use Bash", "", "Claude needs your permission to use Bash", "Bash"},
		{"an MCP tool", "Claude needs your permission to use mcp__srv__create_issue", "", "Claude needs your permission to use mcp__srv__create_issue", "mcp__srv__create_issue"},
		{"a command in the message", "Claude needs your permission to run curl -u admin:" + "sekrit", "", "", ""},
		{"words after the tool", "Claude needs your permission to use Bash rm -rf build", "", "", ""},
		{"no tool named", "Claude needs your permission", "", "", ""},
		{"a control byte", "Claude needs your permission to use Bash\x1b[2J", "", "", ""},
		{"a second line", "Claude needs your permission to use Bash\nSECOND-LINE-BODY", "", "", ""},
		{"another message", other, "", "", ""},
		{"another message with the tool given", other, "Edit", "", "Edit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, root, _ := promptStore(t)
			mustRecord(t, st, root, Prompt{Session: "bad id/../x", Tool: tc.tool, Summary: tc.msg,
				Reason: PromptReasonAway, Outcome: PromptWaiting}, time.Now())
			got := mustPrompts(t, st)
			if len(got) != 1 || got[0].Summary != tc.wantSummary || got[0].Tool != tc.wantTool {
				t.Fatalf("entry = %+v, want summary %q and tool %q", got, tc.wantSummary, tc.wantTool)
			}
			if got[0].Session != "" {
				t.Errorf("an invalid session id was kept: %q", got[0].Session)
			}
			raw, err := st.ReadFile(PromptsFile)
			if err != nil {
				t.Fatal(err)
			}
			for _, bad := range []string{"sekrit", "SECOND-LINE-BODY", "notes.txt", "rm -rf"} {
				if strings.Contains(string(raw), bad) {
					t.Errorf("the file keeps %q:\n%s", bad, raw)
				}
			}
		})
	}
}

// A refused command keeps no argument: only the program's base name and up
// to two sub-command words, each a plain word, with leading assignments and
// env, sudo and command prefixes skipped, an ellipsis when anything was left
// out, and "(and more)" when the line chains further commands. Each summary
// is compared whole, so no argument can be kept beside the expected words.
func TestRecordPromptKeepsNoArgument(t *testing.T) {
	apiKey := "k3y" + strings.Repeat("Q7", 16)
	glToken := "glpat-" + strings.Repeat("b2", 10)
	ghToken := "ghp_" + strings.Repeat("A1", 18)
	password := "hunter2" + "-correct-horse"
	userAndPassword := strings.Join([]string{"admin", password}, ":")
	for _, tc := range []struct {
		name, cmd, want string
	}{
		{"api key header", `curl -sS -H "X-Api-Key: ` + apiKey + `" https://api.example.com/v1/me`, "curl …"},
		{"private token header", `curl --header 'PRIVATE-TOKEN: ` + glToken + `' https://gitlab.example.com/api/v4/user`, "curl …"},
		{"json body", `curl -X POST -d '{"password":"` + password + `"}' https://api.example.com/login`, "curl …"},
		{"user and password", strings.Join([]string{"curl", "-u", userAndPassword, "https://api.example.com"}, " "), "curl …"},
		{"glued password", "mysql -p" + password + " -u root shop", "mysql …"},
		{"password program", "sshpass -p " + password + " ssh deploy@example.com", "sshpass …"},
		{"flag after the sub-command", "git push --force origin main", "git push …"},
		{"three words", "gh pr create --title fix --body " + password, "gh pr create …"},
		{"a script", "python3 ~/x.py " + password, "python3 …"},
		{"a heredoc", "python3 - <<EOF\nprint('" + password + "')\nEOF", "python3 …"},
		{"a removal", "rm -rf /var/lib/" + password, "rm …"},
		{"a full path", "/usr/bin/git status", "git status"},
		{"and chain", "cd /srv/" + password + " && git push origin main", "cd … (and more)"},
		{"semicolon chain", "make build; make deploy TOKEN=" + password, "make build (and more)"},
		{"pipe chain", "ls -la | grep " + password, "ls … (and more)"},
		{"assignment prefix", "GITHUB_TOKEN=" + ghToken + " gh api user", "gh api user …"},
		{"env prefix", "env DB_PASSWORD=" + password + " psql shop", "psql shop …"},
		{"sudo prefix", "sudo rm -rf /root/" + password, "rm …"},
		{"sudo with a flag", "sudo -u " + password + " psql", "sudo …"},
		{"command prefix", "command git push origin main", "git push origin …"},
		{"no plain program", `"$(cat ` + password + `)" run`, "…"},
		{"echo", "echo hunter2", "echo …"},
		{"printf", "printf x", "printf …"},
		{"redis auth", "redis-cli AUTH pass", "redis-cli AUTH …"},
		{"mysqladmin password", "mysqladmin password new", "mysqladmin password …"},
		{"openssl passwd", "openssl passwd pass", "openssl passwd …"},
		{"credential word first", "vault login s3cr3t", "vault login …"},
		{"credential program", "passwd alice", "passwd …"},
		{"xargs echo", "xargs echo hunter2", "xargs echo …"},
		{"time echo", "time echo hunter2", "time echo …"},
		{"nohup printf", "nohup printf x", "nohup printf …"},
		{"builtin echo", "builtin echo x", "builtin echo …"},
		{"set-password", "mytool set-password hunter2", "mytool set-password …"},
		{"api-key", "mytool api-key k3y", "mytool api-key …"},
		{"apikey", "mytool apikey k3y", "mytool apikey …"},
		{"access-token", "mytool access-token t0k", "mytool access-token …"},
		{"client-secret", "mytool client-secret s3c", "mytool client-secret …"},
		{"credentials", "mytool credentials c4d", "mytool credentials …"},
		{"authtoken", "mytool authtoken x", "mytool authtoken …"},
		{"privatekey", "mytool privatekey x", "mytool privatekey …"},
		{"accesskey", "mytool accesskey x", "mytool accesskey …"},
		{"passphrase", "mytool passphrase x", "mytool passphrase …"},
		{"credential", "mytool credential x", "mytool credential …"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, root, _ := promptStore(t)
			mustRecord(t, st, root, Prompt{Session: "s-cred", Tool: "Bash", Summary: tc.cmd,
				Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now())
			got := mustPrompts(t, st)
			if len(got) != 1 || got[0].Summary != tc.want {
				t.Fatalf("summary of %q = %+v, want %q", tc.cmd, got, tc.want)
			}
			raw, err := st.ReadFile(PromptsFile)
			if err != nil {
				t.Fatal(err)
			}
			for _, secret := range []string{apiKey, glToken, ghToken, password} {
				if strings.Contains(string(raw), secret) {
					t.Errorf("the file keeps an argument:\n%s", raw)
				}
			}
		})
	}
}

// A token shaped as a plain word can stand among the kept words; the
// repository's redactor, the summary's last pass, seals it.
func TestRecordPromptSealsATokenAmongTheKeptWords(t *testing.T) {
	st, root, _ := promptStore(t)
	ghToken := "ghp_" + strings.Repeat("A1", 18)
	mustRecord(t, st, root, Prompt{Tool: "Bash", Summary: "git clone " + ghToken,
		Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now())
	s := mustPrompts(t, st)[0].Summary
	if strings.Contains(s, ghToken) || strings.Contains(s, "A1A1A1") || !strings.HasPrefix(s, "git clone ") {
		t.Errorf("summary %q keeps the token or lost the program", s)
	}
}

// A redactor that cannot vouch for the kept words (a per-repo scanner config
// that does not parse) leaves only a description of their length.
func TestRecordPromptDescribesTheWordsWhenTheRedactorFails(t *testing.T) {
	st, root, _ := promptStore(t)
	if err := os.MkdirAll(filepath.Join(root, ".abcd", "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".abcd", "config", "pii.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRecord(t, st, root, Prompt{Tool: "Bash", Summary: "git push origin main",
		Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now())
	s := mustPrompts(t, st)[0].Summary
	if strings.Contains(s, "push") || !strings.Contains(s, "not quoted") {
		t.Errorf("summary %q is not a description of the kept words", s)
	}
}

// Each summary builds the repository's redactor once: it stays well inside
// the hook's 10-second budget, and the mean is logged.
func TestPromptSummaryStaysInsideTheHookBudget(t *testing.T) {
	_, root, home := promptStore(t)
	const n = 10
	start := time.Now()
	for range n {
		commandSummary(root, "GITHUB_TOKEN=x curl -H 'Authorization: Bearer y' https://example.com")
		messageSummary(root, "Claude needs your permission to use Bash", home)
	}
	mean := time.Since(start) / n
	t.Logf("commandSummary and messageSummary: mean %s over %d pairs of calls", mean, n)
	if mean > 2*time.Second {
		t.Errorf("a pair of summaries takes %s, past a fifth of the hook's 10-second timeout", mean)
	}
}

// A cut lands on a rune boundary: a multi-byte tool name past its cap is cut
// whole runes short, never mid-rune.
func TestRecordPromptCutsOnARuneBoundary(t *testing.T) {
	st, root, _ := promptStore(t)
	// One byte first, so a plain byte cut at the even cap splits a rune.
	text := "x" + strings.Repeat("é", 200)
	mustRecord(t, st, root, Prompt{Tool: text, Reason: PromptReasonAway, Outcome: PromptWaiting}, time.Now())
	s := mustPrompts(t, st)[0].Tool
	if !utf8.ValidString(s) || s == text || len(s) > maxPromptTool || !strings.HasPrefix(text, s) {
		t.Errorf("tool %q (%d bytes) is not a whole-rune prefix within %d bytes", s, len(s), maxPromptTool)
	}
}

// The file keeps the newest MaxPrompts entries.
func TestRecordPromptKeepsTheNewestMaxPrompts(t *testing.T) {
	st, root, _ := promptStore(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	for i := range MaxPrompts + 5 {
		mustRecord(t, st, root, Prompt{Session: "s-new", Summary: "step", Reason: PromptReasonAway, Outcome: PromptRefused},
			now.Add(time.Duration(i)*time.Minute))
	}
	got := mustPrompts(t, st)
	if len(got) != MaxPrompts {
		t.Fatalf("kept %d, want %d", len(got), MaxPrompts)
	}
	if want := now.Add(time.Duration(MaxPrompts+4) * time.Minute); !got[0].At.Equal(want) {
		t.Errorf("newest at %v, want %v", got[0].At, want)
	}
}

// An entry older than PromptKeep is let go at the next write, with far fewer
// than MaxPrompts entries, so the count cap plays no part.
func TestRecordPromptLetsGoOfEntriesPastPromptKeep(t *testing.T) {
	st, root, _ := promptStore(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	mustRecord(t, st, root, Prompt{Session: "s-old", Summary: "old", Reason: PromptReasonAway, Outcome: PromptRefused},
		now.Add(-PromptKeep-time.Hour))
	mustRecord(t, st, root, Prompt{Session: "s-new", Summary: "new", Reason: PromptReasonAway, Outcome: PromptRefused}, now)
	got := mustPrompts(t, st)
	if len(got) != 1 || got[0].Session != "s-new" {
		t.Errorf("kept %+v, want only the new entry", got)
	}
}

// A waiting prompt is recorded even one second after the same session's
// refusal: it may be a later prompt of that session, and nobody answers it.
func TestRecordPromptKeepsAWaitingPromptJustAfterARefusal(t *testing.T) {
	st, root, _ := promptStore(t)
	t0 := time.Date(2026, 11, 29, 3, 17, 0, 0, time.UTC)
	mustRecord(t, st, root, Prompt{Session: "s-one", Tool: "Bash", Summary: "rm -rf build",
		Reason: PromptReasonAway, Outcome: PromptRefused}, t0)
	mustRecord(t, st, root, Prompt{Session: "s-one", Summary: "Claude needs your permission to use Edit",
		Reason: PromptReasonAway, Outcome: PromptWaiting}, t0.Add(time.Second))
	got := mustPrompts(t, st)
	if len(got) != 2 || got[0].Outcome != PromptWaiting || got[1].Outcome != PromptRefused {
		t.Fatalf("entries = %+v, want the waiting prompt above the refusal", got)
	}
}

// An outcome or reason outside the closed words is refused, with nothing
// written; an absent file reads as no prompts.
func TestRecordPromptRefusesAnUnknownOutcome(t *testing.T) {
	st, root, _ := promptStore(t)
	if got := mustPrompts(t, st); len(got) != 0 {
		t.Fatalf("absent file: %+v", got)
	}
	for _, p := range []Prompt{
		{Summary: "x", Reason: PromptReasonAway, Outcome: "granted"},
		{Summary: "x", Reason: "bored", Outcome: PromptRefused},
	} {
		if err := st.RecordPrompt(root, p, time.Now()); err == nil {
			t.Errorf("RecordPrompt(%+v) wrote", p)
		}
	}
	if _, err := os.Lstat(filepath.Join(st.Dir(), PromptsFile)); !os.IsNotExist(err) {
		t.Errorf("a refused prompt left the file: %v", err)
	}
}
