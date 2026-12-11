package cilimits

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeEnvelope writes body as the envelope under a fresh checkout root.
func writeEnvelope(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	if body == "" {
		return root
	}
	p := filepath.Join(root, filepath.FromSlash(EnvelopeRelPath))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

const goodEnvelope = `{"schema_version":1,"queue":{"ceiling_minutes":120},"jobs":{"ubuntu-loop-race":{"ceiling_minutes":110}},
"margin":{"queue_over_job_minutes":5,"room_minutes":10}}`

// TestAnAbsentEnvelopeIsNoEnvelopeAndNoError: with no file beside the mirror
// there is no envelope, and the reading goes on to warn without proposing.
func TestAnAbsentEnvelopeIsNoEnvelopeAndNoError(t *testing.T) {
	e, err := readEnvelope(writeEnvelope(t, ""))
	if e != nil || err != nil {
		t.Fatalf("readEnvelope with no file = %+v, %v; want nil, nil", e, err)
	}
}

// TestTheEnvelopeIsReadStrictlyAndHeldToTheCeilingRuling: a good envelope is
// read with its ceilings; a queue ceiling past 120 minutes (the person's ruling
// of 8 December), a job ceiling above the queue's less its margin, an unknown
// key and another schema are each refused, never read as no envelope.
func TestTheEnvelopeIsReadStrictlyAndHeldToTheCeilingRuling(t *testing.T) {
	e, err := readEnvelope(writeEnvelope(t, goodEnvelope))
	if err != nil || e == nil {
		t.Fatalf("readEnvelope = %v, %v; want the envelope", e, err)
	}
	if e.QueueCeiling() != 120 || e.JobCeiling("ubuntu-loop-race") != 110 || e.JobCeiling("other") != 115 {
		t.Errorf("ceilings queue %d, named job %d, other job %d; want 120, 110, 115", e.QueueCeiling(), e.JobCeiling("ubuntu-loop-race"), e.JobCeiling("other"))
	}
	for name, body := range map[string]string{
		"queue past 120":    strings.Replace(goodEnvelope, `"ceiling_minutes":120`, `"ceiling_minutes":125`, 1),
		"job above queue":   strings.Replace(goodEnvelope, `"ceiling_minutes":110`, `"ceiling_minutes":118`, 1),
		"unknown key":       strings.Replace(goodEnvelope, `"schema_version":1,`, `"schema_version":1,"apply":true,`, 1),
		"another schema":    strings.Replace(goodEnvelope, `"schema_version":1`, `"schema_version":2`, 1),
		"duplicate key":     strings.Replace(goodEnvelope, `"schema_version":1,`, `"schema_version":1,"schema_version":1,`, 1),
		"negative margin":   strings.Replace(goodEnvelope, `"room_minutes":10`, `"room_minutes":-1`, 1),
		"room past 120":     strings.Replace(goodEnvelope, `"room_minutes":10`, `"room_minutes":121`, 1),
		"not json":          "{",
		"no queue ceiling":  `{"schema_version":1,"margin":{"queue_over_job_minutes":5,"room_minutes":10}}`,
		"fraction too high": strings.Replace(goodEnvelope, `"margin"`, `"fraction":1.5,"margin"`, 1),
	} {
		if e, err := readEnvelope(writeEnvelope(t, body)); err == nil {
			t.Errorf("%s: readEnvelope = %+v, nil; want a refusal", name, e)
		}
	}
}

// TestTheEnvelopeRestatesTheWarningRulesNumbers: a window, horizon or
// fraction the envelope names replaces the default; the rest stay.
func TestTheEnvelopeRestatesTheWarningRulesNumbers(t *testing.T) {
	e, err := readEnvelope(writeEnvelope(t, strings.Replace(goodEnvelope, `"margin"`, `"horizon_days":21,"margin"`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	p := e.Params(Defaults)
	if p.Horizon != 21*24*60*60*1e9 || p.Window != Defaults.Window || p.Fraction != Defaults.Fraction {
		t.Fatalf("Params = %+v; want the horizon at 21 days and the rest the defaults", p)
	}
	var none *Envelope
	if none.Params(Defaults) != Defaults {
		t.Errorf("no envelope changed the defaults")
	}
}
