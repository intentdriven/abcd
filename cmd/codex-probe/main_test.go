package main

import (
	"context"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestTheProbeIsThePersonsToRun: an agent's session and an argument it does
// not know are both refused before anything is read or started.
func TestTheProbeIsThePersonsToRun(t *testing.T) {
	for want, c := range map[string]struct {
		args []string
		env  map[string]string
	}{
		"CLAUDECODE":    {env: map[string]string{"CLAUDECODE": "1"}},
		"CODEX_SANDBOX": {env: map[string]string{"CODEX_SANDBOX": "seatbelt"}},
		"--force":       {args: []string{"--force"}},
		"--model":       {args: []string{"--model"}},
		"plain folder":  {args: []string{"--profile", "../x"}},
	} {
		var out, errOut strings.Builder
		code := run(context.Background(), c.args, func(k string) string { return c.env[k] }, strings.NewReader(""), &out, &errOut)
		if code != 2 {
			t.Errorf("%s: exit %d, want 2", want, code)
		}
		if !strings.Contains(errOut.String(), want) || out.Len() != 0 {
			t.Errorf("%s: stderr %q, stdout %q", want, errOut.String(), out.String())
		}
	}
}

// TestTheProbeAsksForTheModelAtTheTerminal.
func TestTheProbeAsksForTheModelAtTheTerminal(t *testing.T) {
	var out strings.Builder
	ctx := context.Background()
	got, err := askModel(ctx, strings.NewReader(" openai/gpt-x \n"), &out)(nil)
	if err != nil || got != "openai/gpt-x" || !strings.Contains(out.String(), "openai/") || strings.Contains(out.String(), "lists") {
		t.Errorf("asked = %q, %v, %q", got, err, out.String())
	}
	out.Reset()
	if _, err := askModel(ctx, strings.NewReader("openai/b\n"), &out)([]string{"openai/a", "openai/b"}); err != nil ||
		!strings.Contains(out.String(), "openai/a, openai/b\n") {
		t.Errorf("the models codex knows: %v, %q", err, out.String())
	}
	if _, err := askModel(ctx, strings.NewReader(""), &out)(nil); err == nil || !strings.Contains(err.Error(), "--model") {
		t.Errorf("no answer: %v, want a refusal naming --model", err)
	}
}

// TestAnInterruptEndsTheModelQuestion: the probe stops with no line typed.
func TestAnInterruptEndsTheModelQuestion(t *testing.T) {
	in, typed := io.Pipe()
	defer func() { _ = typed.Close() }()
	ctx, stop := context.WithCancel(context.Background())
	stop()
	ended := make(chan error, 1)
	go func() {
		_, err := askModel(ctx, in, io.Discard)(nil)
		ended <- err
	}()
	select {
	case err := <-ended:
		if err == nil || !strings.Contains(err.Error(), "stopped") {
			t.Errorf("asked and stopped: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("the question waits for a line after the probe was stopped")
	}
}

// TestTheProbeEndsOnHangupAndTerminate: the signals that would end the probe
// without ending codex stop it through its context instead.
func TestTheProbeEndsOnHangupAndTerminate(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT} {
		ctx, stop := probeContext()
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			t.Errorf("%v did not end the probe's context", sig)
		}
		stop()
	}
}
