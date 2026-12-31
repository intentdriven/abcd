// Package codextest is the stand-in for the codex program (itd-2612090324132384):
// a shell script a test starts in codex's place. It records every start, with
// the arguments, the environment and the input, and answers with what the test
// put in the folder it records into. No test starts the real codex.
package codextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Version is the version the stand-in answers to --version.
const Version = "0.180.0"

// The files a test writes into the record folder to say what a launch does.
const (
	// Answer is what the launch writes to the file its -o names.
	Answer = "answer"
	// Events is what the launch prints, codex's event stream.
	Events = "events"
	// Exit is the status the launch ends with.
	Exit = "exit"
	// During is a shell script the launch runs before it answers.
	During = "during"
	// DuringVersion is a shell script the stand-in runs when it is asked its
	// version, which a launch does under the profile's slot and before it
	// reads the checkout again.
	DuringVersion = "during-version"
)

// Fake writes a stand-in codex into a folder of its own and returns it with
// the folder it records into.
func Fake(t testing.TB) (bin, record string) {
	t.Helper()
	bin, record = filepath.Join(t.TempDir(), "codex"), t.TempDir()
	script := "#!/bin/sh\n" +
		"r='" + record + "'\n" +
		"printf '%s\\n' \"$*\" >> \"$r/calls\"\n" +
		"if [ \"$1\" = --version ]; then /usr/bin/env > \"$r/env-version\"\n" +
		"if [ -f \"$r/" + DuringVersion + "\" ]; then /bin/sh \"$r/" + DuringVersion + "\"; fi\n" +
		"echo 'codex-cli " + Version + "'; exit 0; fi\n" +
		"printf '%s\\n' \"$@\" > \"$r/argv\"\n" +
		"/usr/bin/env > \"$r/env\"\n" +
		"/bin/cat > \"$r/stdin\"\n" +
		"out=''; before=''\n" +
		"for a in \"$@\"; do if [ \"$before\" = -o ]; then out=\"$a\"; fi; before=\"$a\"; done\n" +
		"if [ -f \"$r/" + During + "\" ]; then /bin/sh \"$r/" + During + "\"; fi\n" +
		"if [ -f \"$r/" + Answer + "\" ]; then /bin/cat \"$r/" + Answer + "\" > \"$out\"; fi\n" +
		"if [ -f \"$r/" + Events + "\" ]; then /bin/cat \"$r/" + Events + "\"; fi\n" +
		"if [ -f \"$r/" + Exit + "\" ]; then exit \"$(/bin/cat \"$r/" + Exit + "\")\"; fi\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, record
}

// Calls are the command lines the stand-in was started with, one a start.
func Calls(record string) []string {
	data, _ := os.ReadFile(filepath.Join(record, "calls"))
	return strings.FieldsFunc(string(data), func(r rune) bool { return r == '\n' })
}

// Recorded is what the stand-in recorded under name: "argv", "env" or "stdin".
func Recorded(record, name string) string {
	data, _ := os.ReadFile(filepath.Join(record, name))
	return string(data)
}

// Put writes one of the files that say what a launch does.
func Put(t testing.TB, record, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(record, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Answered has the next launch complete its turn with message, printed as the
// documented events and written to the answer's file.
func Answered(t testing.TB, record, message string) {
	t.Helper()
	Put(t, record, Answer, message)
	Put(t, record, Events, Stream(
		map[string]any{"type": "thread.started", "thread_id": "stand-in"},
		map[string]any{"type": "turn.started"},
		map[string]any{"type": "item.completed", "item": map[string]any{"id": "item_0", "type": "agent_message", "text": message}},
		map[string]any{"type": "turn.completed", "usage": map[string]any{
			"input_tokens": 1200, "cached_input_tokens": 200, "output_tokens": 90, "reasoning_output_tokens": 30}},
	))
}

// Failed has the next launch end its turn failed with message, and exit 1.
func Failed(t testing.TB, record, message string) {
	t.Helper()
	Put(t, record, Events, Stream(
		map[string]any{"type": "turn.started"},
		map[string]any{"type": "error", "message": message},
		map[string]any{"type": "turn.failed", "error": map[string]any{"message": message}},
	))
	Put(t, record, Exit, "1")
}

// Stream is events as JSON lines.
func Stream(events ...map[string]any) string {
	var b strings.Builder
	for _, e := range events {
		line, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.String()
}
