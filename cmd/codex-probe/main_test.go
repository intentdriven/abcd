package main

import (
	"context"
	"strings"
	"testing"
)

// TestTheProbeIsThePersonsToRun: an agent's session and an argument are both
// refused before anything is read or started.
func TestTheProbeIsThePersonsToRun(t *testing.T) {
	for want, c := range map[string]struct {
		args []string
		env  map[string]string
	}{
		"CLAUDECODE":    {env: map[string]string{"CLAUDECODE": "1"}},
		"CODEX_SANDBOX": {env: map[string]string{"CODEX_SANDBOX": "seatbelt"}},
		"no argument":   {args: []string{"--force"}},
	} {
		var out, errOut strings.Builder
		if code := run(context.Background(), c.args, func(k string) string { return c.env[k] }, &out, &errOut); code != 2 {
			t.Errorf("%s: exit %d, want 2", want, code)
		}
		if !strings.Contains(errOut.String(), want) || out.Len() != 0 {
			t.Errorf("%s: stderr %q, stdout %q", want, errOut.String(), out.String())
		}
	}
}
