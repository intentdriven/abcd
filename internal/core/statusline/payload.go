package statusline

// The harness's status payload, reduced to the values the row reads: the four
// figures, the model's effort and fast mode, and the session's name; to two it never renders: the working
// directory the checkout is resolved from, and the session id the session's
// fill file is named by; and to the usage windows' resets, which the row never
// draws and the fill file keeps (lastpayload.go).
//
// The harness hands its status command a JSON object on stdin. This package
// never touches stdin — the front door reads the bytes and hands them here —
// and it deliberately keeps no model of the whole payload: it lifts four
// fields and ignores the rest, so a harness that grows a field, renames one it
// does not supply, or reorders the object changes nothing here.
//
// Every one of the four is OPTIONAL, and that is a property of the source
// rather than a defensive habit. The rate-limit object appears only for some
// plans and only after the first API response of a session, each of its
// windows is dropped independently once that window resets, and the context
// percentage is null before the first API call and again after a compaction.
// itd-200's commitment is that an absent field DROPS its element rather than
// showing a placeholder, so absence has to survive the parse as absence —
// which is why the three percentages are pointers and not zero-valued floats.
// A payload carrying 0% context is a different fact from one carrying none.

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Payload is the parsed harness payload: what the four payload-sourced
// elements need, and nothing else. A nil pointer, or an empty Model, means the
// harness did not supply the field.
type Payload struct {
	// Model is the model's display name, falling back to its identifier when
	// the harness supplies only that. Hidden runes stripped, then sanitized
	// (sourceText).
	Model string `json:"model,omitempty"`
	// Effort is the payload's `effort.level`, the model's effort detail
	// (`[high]`), empty when the harness does not supply it. Hidden runes
	// stripped, then sanitized (sourceText).
	Effort string `json:"effort,omitempty"`
	// Fast is the payload's `fast_mode`, the model part's ` fast` detail.
	Fast bool `json:"fast,omitempty"`
	// ContextPct is the percentage of the context window in use.
	ContextPct *float64 `json:"context_pct,omitempty"`
	// FiveHourPct and SevenDayPct are the percentages of the five-hour and
	// seven-day usage windows consumed. Either may read above 100.
	FiveHourPct *float64 `json:"five_hour_pct,omitempty"`
	SevenDayPct *float64 `json:"seven_day_pct,omitempty"`
	// FiveHourResetsAt and SevenDayResetsAt are when each usage window starts
	// again, the zero time when the harness did not say or said it in a form
	// this package does not read (resetInstant). The row draws neither; the
	// status line keeps them in the session's fill file (LastPayloadOf), so
	// they stay out of every JSON envelope.
	FiveHourResetsAt time.Time `json:"-"`
	SevenDayResetsAt time.Time `json:"-"`
	// Cwd is the directory the harness is standing in: the payload's `cwd`,
	// falling back to `workspace.current_dir`, empty when neither is supplied.
	// It exists so the status verb can resolve the checkout the HARNESS is in
	// rather than the one its own process happens to be in, and it is used for
	// filesystem resolution only — never rendered, never echoed, so it is not
	// sanitised and its tag keeps it out of every JSON envelope.
	Cwd string `json:"-"`
	// SessionID is the harness's own identifier for the session, the
	// payload's `session_id`, empty when it is not supplied. It exists for one
	// use: naming the session's fill file (spc-2610111627213138 step 5), which
	// the rules loader keys on its hash. Like Cwd it is never rendered and
	// never echoed, so it is not sanitised and its tag keeps it out of every
	// JSON envelope.
	SessionID string `json:"-"`
	// SessionName is the session's title: one the person gave it, or the
	// persona name abcd's prompt hook set (itd-2610111707085098), without the
	// repository's name that hook puts in front, since the row names the
	// repository itself. The harness supplies it only when the session has
	// one. Sanitized, trimmed and cut to maxSessionNameRunes.
	SessionName string `json:"session_name,omitempty"`
}

// maxSessionNameRunes bounds the session name on the row. A persona name and
// its round ("Henry Seven") are a dozen characters; a title the person typed
// can be a sentence, and the row is never truncated by this package, so one
// long title would push every later element off a narrow line.
const maxSessionNameRunes = 32

// harnessPayload is the wire shape, held privately so the exported Payload is
// abcd's own vocabulary rather than a harness's. Every level is a pointer:
// "the object is absent" and "the object is present with a null field" are
// both real states and reach the row identically, as an absence.
type harnessPayload struct {
	Model *struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Effort *struct {
		Level *string `json:"level"`
	} `json:"effort"`
	FastMode      *bool `json:"fast_mode"`
	ContextWindow *struct {
		UsedPercentage *float64 `json:"used_percentage"`
	} `json:"context_window"`
	RateLimits *struct {
		FiveHour *struct {
			UsedPercentage *float64     `json:"used_percentage"`
			ResetsAt       resetInstant `json:"resets_at"`
		} `json:"five_hour"`
		SevenDay *struct {
			UsedPercentage *float64     `json:"used_percentage"`
			ResetsAt       resetInstant `json:"resets_at"`
		} `json:"seven_day"`
	} `json:"rate_limits"`
	Cwd         *string `json:"cwd"`
	SessionID   *string `json:"session_id"`
	SessionName *string `json:"session_name"`
	Workspace   *struct {
		CurrentDir *string `json:"current_dir"`
	} `json:"workspace"`
}

// ParsePayload reads the harness's status payload.
//
// It refuses anything that is not a JSON object, the truncated stdin and the
// empty read included: a front door that mistook those for an empty payload
// would render a row that silently lost four elements, which is exactly the
// plausible-wrong-answer failure the drop rule exists to make visible. A
// caller that wants a row without payload elements passes a zero Payload.
func ParsePayload(data []byte) (Payload, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return Payload{}, fmt.Errorf("statusline: the status payload is not valid JSON: %w", err)
	}
	if probe == nil {
		return Payload{}, fmt.Errorf("statusline: the status payload is null, not an object")
	}
	var hp harnessPayload
	if err := json.Unmarshal(data, &hp); err != nil {
		return Payload{}, fmt.Errorf("statusline: the status payload is not the expected shape: %w", err)
	}

	var p Payload
	if hp.Model != nil {
		name := hp.Model.DisplayName
		if name == "" {
			name = hp.Model.ID
		}
		// Payload text that reaches a terminal has its hidden runes removed
		// and then goes through the repo's one canonical mask, in that order
		// (dcn-2611281727255637); encoding/json passes DEL, the C1 range and
		// the bidi controls through untouched.
		p.Model = sourceText(name)
	}
	if hp.Effort != nil && hp.Effort.Level != nil {
		p.Effort = sourceText(*hp.Effort.Level)
	}
	if hp.FastMode != nil {
		p.Fast = *hp.FastMode
	}
	if hp.ContextWindow != nil {
		p.ContextPct = copyPct(hp.ContextWindow.UsedPercentage)
	}
	if hp.RateLimits != nil {
		if hp.RateLimits.FiveHour != nil {
			p.FiveHourPct = copyPct(hp.RateLimits.FiveHour.UsedPercentage)
			p.FiveHourResetsAt = hp.RateLimits.FiveHour.ResetsAt.t
		}
		if hp.RateLimits.SevenDay != nil {
			p.SevenDayPct = copyPct(hp.RateLimits.SevenDay.UsedPercentage)
			p.SevenDayResetsAt = hp.RateLimits.SevenDay.ResetsAt.t
		}
	}
	if hp.SessionName != nil {
		// Sanitized first, so a tab becomes a space the trim then takes, and
		// cut by runes, so a name is never split inside a character.
		name := []rune(strings.TrimSpace(termsafe.Sanitize(sessionname.RowName(*hp.SessionName))))
		if len(name) > maxSessionNameRunes {
			name = name[:maxSessionNameRunes]
		}
		p.SessionName = string(name)
	}
	if hp.SessionID != nil {
		p.SessionID = *hp.SessionID
	}
	switch {
	case hp.Cwd != nil && *hp.Cwd != "":
		p.Cwd = *hp.Cwd
	case hp.Workspace != nil && hp.Workspace.CurrentDir != nil:
		p.Cwd = *hp.Workspace.CurrentDir
	}
	return p, nil
}

// copyPct returns an independent pointer, so the parsed Payload shares nothing
// with the intermediate wire struct.
func copyPct(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// resetInstant is a usage window's `resets_at`: Unix seconds, as the harness
// sends it, or an RFC 3339 string. It never fails the parse: a reset in
// another form, or out of the range a reset can sit in, reads as the zero
// time, so a harness that changes the field's form costs the fill file the
// reset alone and never costs the row its payload.
type resetInstant struct{ t time.Time }

// resetSecondsBound is the largest Unix second a reset is read at, the start
// of the year 2200: a figure past it is milliseconds or noise, not a time a
// window starts again.
const resetSecondsBound = 7258118400

func (r *resetInstant) UnmarshalJSON(b []byte) error {
	r.t = time.Time{}
	var secs float64
	if err := json.Unmarshal(b, &secs); err == nil {
		if !math.IsNaN(secs) && secs > 0 && secs < resetSecondsBound {
			r.t = time.Unix(int64(secs), 0).UTC()
		}
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(s)); err == nil {
			r.t = t.UTC()
		}
	}
	return nil
}
