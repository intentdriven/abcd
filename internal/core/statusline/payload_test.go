package statusline

import (
	"encoding/json"
	"strings"
	"testing"
)

// fullPayloadJSON is the reference fixture: one harness status payload
// carrying every field the four payload-sourced elements read, in the nesting
// the first harness in the roster supplies (itd-200's scope condition
// cond-2609012158058166).
const fullPayloadJSON = `{
  "hook_event_name": "Status",
  "session_id": "abc123",
  "cwd": "/repo",
  "model": {"id": "claude-opus-4-1", "display_name": "Opus"},
  "effort": {"level": "high"},
  "workspace": {"current_dir": "/repo", "project_dir": "/repo"},
  "version": "1.0.80",
  "context_window": {
    "context_window_size": 200000,
    "used_percentage": 8,
    "remaining_percentage": 92
  },
  "exceeds_200k_tokens": false,
  "rate_limits": {
    "five_hour": {"used_percentage": 23.5, "resets_at": 1738425600},
    "seven_day": {"used_percentage": 41.2, "resets_at": 1738857600}
  }
}`

func TestParsePayloadReadsEveryField(t *testing.T) {
	p, err := ParsePayload([]byte(fullPayloadJSON))
	if err != nil {
		t.Fatalf("ParsePayload: %v", err)
	}
	if p.Model != "Opus" {
		t.Fatalf("Model = %q, want %q", p.Model, "Opus")
	}
	for _, f := range []struct {
		name string
		got  *float64
		want float64
	}{
		{"ContextPct", p.ContextPct, 8},
		{"FiveHourPct", p.FiveHourPct, 23.5},
		{"SevenDayPct", p.SevenDayPct, 41.2},
	} {
		if f.got == nil {
			t.Fatalf("%s is absent, want %v", f.name, f.want)
		}
		if *f.got != f.want {
			t.Fatalf("%s = %v, want %v", f.name, *f.got, f.want)
		}
	}
}

// TestParsePayloadTreatsEveryFieldAsOptional walks the payload one removal at
// a time. Every one of these shapes is real: rate_limits appears only for some
// plans and only after the first API response, each window is independently
// dropped once it resets, and used_percentage is null early in a session and
// again after a compaction.
func TestParsePayloadTreatsEveryFieldAsOptional(t *testing.T) {
	cases := []struct {
		name  string
		json  string
		check func(t *testing.T, p Payload)
	}{
		{
			name: "empty object",
			json: `{}`,
			check: func(t *testing.T, p Payload) {
				if p.Model != "" || p.ContextPct != nil || p.FiveHourPct != nil || p.SevenDayPct != nil {
					t.Fatalf("an empty payload yielded %+v", p)
				}
			},
		},
		{
			name: "model object absent",
			json: `{"context_window":{"used_percentage":8}}`,
			check: func(t *testing.T, p Payload) {
				if p.Model != "" {
					t.Fatalf("Model = %q, want empty", p.Model)
				}
			},
		},
		{
			name: "model falls back to the id when the display name is absent",
			json: `{"model":{"id":"claude-opus-4-1"}}`,
			check: func(t *testing.T, p Payload) {
				if p.Model != "claude-opus-4-1" {
					t.Fatalf("Model = %q, want the id", p.Model)
				}
			},
		},
		{
			name: "context window present but used_percentage null",
			json: `{"context_window":{"context_window_size":200000,"used_percentage":null}}`,
			check: func(t *testing.T, p Payload) {
				if p.ContextPct != nil {
					t.Fatalf("ContextPct = %v, want absent", *p.ContextPct)
				}
			},
		},
		{
			name: "rate limits absent entirely",
			json: `{"model":{"display_name":"Opus"}}`,
			check: func(t *testing.T, p Payload) {
				if p.FiveHourPct != nil || p.SevenDayPct != nil {
					t.Fatalf("usage percentages present without rate_limits: %+v", p)
				}
			},
		},
		{
			name: "one rate-limit window dropped",
			json: `{"rate_limits":{"seven_day":{"used_percentage":41.2}}}`,
			check: func(t *testing.T, p Payload) {
				if p.FiveHourPct != nil {
					t.Fatalf("FiveHourPct = %v, want absent", *p.FiveHourPct)
				}
				if p.SevenDayPct == nil || *p.SevenDayPct != 41.2 {
					t.Fatalf("SevenDayPct = %v, want 41.2", p.SevenDayPct)
				}
			},
		},
		{
			name: "zero is a value, not an absence",
			json: `{"context_window":{"used_percentage":0}}`,
			check: func(t *testing.T, p Payload) {
				if p.ContextPct == nil {
					t.Fatal("ContextPct is absent, but the payload carried 0")
				}
				if *p.ContextPct != 0 {
					t.Fatalf("ContextPct = %v, want 0", *p.ContextPct)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParsePayload([]byte(tc.json))
			if err != nil {
				t.Fatalf("ParsePayload: %v", err)
			}
			tc.check(t, p)
		})
	}
}

// TestParsePayloadRefusesMalformedJSON: the harness hands the payload on
// stdin, so a truncated or empty read is a real state and must be an error the
// front door can fall back on, not a zero-value row.
func TestParsePayloadRefusesMalformedJSON(t *testing.T) {
	for _, in := range []string{``, `{`, `not json`, `[]`, `null`} {
		if _, err := ParsePayload([]byte(in)); err == nil {
			t.Fatalf("ParsePayload(%q) returned no error", in)
		}
	}
}

// TestParsePayloadSanitizesTheModelName: the model name is payload text that
// reaches a terminal, so it goes through the repo's one canonical sanitiser
// rather than being trusted (termsafe, iss-81's sibling discipline).
func TestParsePayloadSanitizesTheModelName(t *testing.T) {
	// A raw ESC, JSON-escaped as \u001b, is exactly what encoding/json passes
	// through untouched — the case termsafe exists for.
	p, err := ParsePayload([]byte(`{"model":{"display_name":"Op\u001b[31mus"}}`))
	if err != nil {
		t.Fatalf("ParsePayload: %v", err)
	}
	if strings.ContainsRune(p.Model, 0x1b) {
		t.Fatalf("Model = %q — the escape reached the row unsanitised", p.Model)
	}
	if want := "Op?[31mus"; p.Model != want {
		t.Fatalf("Model = %q, want %q", p.Model, want)
	}
}

// TestParsePayloadLiftsTheWorkingDirectory: the status verb resolves the
// checkout the harness is standing in from the payload, not from its own
// process directory, because the harness runs the status command from wherever
// it was launched. `cwd` wins; `workspace.current_dir` is the fallback; both
// absent is an empty string the front door replaces with its own Getwd. The
// value is for filesystem resolution only and is never printed, which is why
// it is not sanitised and why its JSON tag hides it from every envelope.
func TestParsePayloadLiftsTheWorkingDirectory(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"cwd wins", `{"cwd":"/a","workspace":{"current_dir":"/b"}}`, "/a"},
		{"workspace fallback", `{"cwd":"","workspace":{"current_dir":"/b"}}`, "/b"},
		{"workspace only", `{"workspace":{"current_dir":"/b"}}`, "/b"},
		{"neither", `{"model":{"id":"m"}}`, ""},
		{"null cwd", `{"cwd":null,"workspace":null}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParsePayload([]byte(tc.in))
			if err != nil {
				t.Fatalf("ParsePayload: %v", err)
			}
			if p.Cwd != tc.want {
				t.Fatalf("Cwd = %q, want %q", p.Cwd, tc.want)
			}
		})
	}
	full, err := ParsePayload([]byte(fullPayloadJSON))
	if err != nil {
		t.Fatal(err)
	}
	if full.Cwd != "/repo" {
		t.Fatalf("fixture Cwd = %q, want /repo", full.Cwd)
	}
}

// TestParsePayloadLiftsTheSessionName is the status line's half of C1: the
// payload's session_name (a title the person or abcd's session-start hook
// gave the session) is lifted sanitised and cut to 32 characters, and an
// absent, null or empty one is absence.
func TestParsePayloadLiftsTheSessionName(t *testing.T) {
	for name, c := range map[string]struct {
		json, want string
	}{
		"named":   {`{"session_name":"Alice"}`, "Alice"},
		"a round": {`{"session_name":"Alice Two"}`, "Alice Two"},
		// The row names the repository itself, so abcd's title is shown
		// without it, and a long one never cuts the name off.
		"abcd's title":      {`{"session_name":"myproject: Alice (v0.19.3)"}`, "Alice (v0.19.3)"},
		"a long repository": {`{"session_name":"a-very-long-repository-n: Alice Two (v0.19.3, outdated)"}`, "Alice Two (v0.19.3, outdated)"},
		"a person's colon":  {`{"session_name":"notes: the parser"}`, "notes: the parser"},
		"trimmed":           {`{"session_name":"  Bob  "}`, "Bob"},
		"absent":            {`{}`, ""},
		"null":              {`{"session_name":null}`, ""},
		"empty":             {`{"session_name":""}`, ""},
		"cut":               {`{"session_name":"` + strings.Repeat("é", 40) + `"}`, strings.Repeat("é", 32)},
		"escape":            {`{"session_name":"Al\u001b[31mice"}`, "Al?[31mice"},
		"bidi":              {`{"session_name":"Ali‮ce"}`, "Ali?ce"},
		"line broken":       {`{"session_name":"Al\nice"}`, "Al?ice"},
	} {
		p, err := ParsePayload([]byte(c.json))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if p.SessionName != c.want {
			t.Errorf("%s: SessionName = %q, want %q", name, p.SessionName, c.want)
		}
	}
}

// TestParsePayloadLiftsTheSessionIDAndNeverEchoesIt: the payload's
// session_id is lifted as given, for naming the session's fill file
// (spc-2610111627213138 step 5), an absent or null one is empty, and like the
// working directory it is kept out of the JSON envelope, which carries the
// row's values only.
func TestParsePayloadLiftsTheSessionIDAndNeverEchoesIt(t *testing.T) {
	for name, c := range map[string]struct {
		json, want string
	}{
		"given":  {`{"session_id":"abc123"}`, "abc123"},
		"absent": {`{}`, ""},
		"null":   {`{"session_id":null}`, ""},
	} {
		p, err := ParsePayload([]byte(c.json))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if p.SessionID != c.want {
			t.Errorf("%s: SessionID = %q, want %q", name, p.SessionID, c.want)
		}
	}
	full, err := ParsePayload([]byte(fullPayloadJSON))
	if err != nil {
		t.Fatal(err)
	}
	if full.SessionID != "abc123" {
		t.Fatalf("fixture SessionID = %q, want abc123", full.SessionID)
	}
	out, err := json.Marshal(full)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "abc123") {
		t.Errorf("the session id reached the envelope: %s", out)
	}
}

// TestParsePayloadReadsEffortAndFastMode: effort.level and fast_mode parse,
// and an absent one drops its detail (spc-2611281205023617 step 1).
func TestParsePayloadReadsEffortAndFastMode(t *testing.T) {
	p, err := ParsePayload([]byte(`{"model":{"display_name":"Opus 5.5"},"effort":{"level":"high"},"fast_mode":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.Effort != "high" || !p.Fast {
		t.Fatalf("effort %q, fast %t; want high, true", p.Effort, p.Fast)
	}
	for _, body := range []string{`{}`, `{"effort":{}}`, `{"effort":{"level":null},"fast_mode":false}`, `{"effort":null}`} {
		p, err := ParsePayload([]byte(body))
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		if p.Effort != "" || p.Fast {
			t.Errorf("%s: effort %q, fast %t; want neither", body, p.Effort, p.Fast)
		}
	}
}

// TestParsePayloadStripsHiddenRunesBeforeSanitizing: a model name and an
// effort level carrying ESC, U+009B, U+202E or a zero-width rune come out in
// the order of dcn-2611281727255637: the bidirectional override and the
// zero-width rune removed rather than shown as '?', ESC and U+009B masked as
// Sanitize masks them.
func TestParsePayloadStripsHiddenRunesBeforeSanitizing(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`Op\u001b[31mus`, "Op?[31mus"},
		{`Op\u009bus`, "Op?us"},
		{`Op‮us`, "Opus"},
		{`Op​us`, "Opus"},
		{`Op⁦‍us`, "Opus"},
	} {
		p, err := ParsePayload([]byte(`{"model":{"display_name":"` + c.in + `"},"effort":{"level":"` + c.in + `"}}`))
		if err != nil {
			t.Fatal(err)
		}
		if p.Model != c.want {
			t.Errorf("model %s = %q, want %q", c.in, p.Model, c.want)
		}
		if p.Effort != c.want {
			t.Errorf("effort %s = %q, want %q", c.in, p.Effort, c.want)
		}
	}
}
