package session

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type countingVerifier struct {
	calls atomic.Int64
}

func (v *countingVerifier) Verify(context.Context, string, string) (string, bool, error) {
	v.calls.Add(1)
	return "", false, errors.New("bad token")
}

type capturePeer struct {
	frames []Frame
}

func (p *capturePeer) Send(f Frame) bool {
	p.frames = append(p.frames, f)
	return true
}

func (p *capturePeer) SendLog([][]byte) bool { return true }
func (p *capturePeer) Entered()              {}
func (p *capturePeer) Close(bool, string)    {}

func TestVerifyRateLimitedPerAddressAcrossReconnects(t *testing.T) {
	v := &countingVerifier{}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	r := New(Options{
		Verifier: v,
		Repos:    []string{"org/repo"},
		Now:      func() time.Time { return now },
		Limits: Limits{
			MaxVerifies:        2,
			MaxVerifiesPerAddr: 4,
			VerifyWindow:       10 * time.Minute,
		},
	})

	msg, _ := json.Marshal(map[string]string{
		"type":  "verify",
		"token": "ghu_invalid",
		"repo":  "org/repo",
	})

	// Reconnect 4 times from the same IP, sending 2 verifies each (8 total).
	// Per-address cap (4) must stop outbound Verifier calls after 4 total.
	var lastPeer *capturePeer
	for connIdx := 0; connIdx < 4; connIdx++ {
		p := &capturePeer{}
		lastPeer = p
		c, err := r.Connect(p, "203.0.113.10")
		if err != nil {
			t.Fatalf("connect %d: %v", connIdx, err)
		}
		c.Receive(context.Background(), Frame{Data: msg})
		c.Receive(context.Background(), Frame{Data: msg})
		c.Leave()
	}

	if got := v.calls.Load(); got != 4 {
		t.Fatalf("Verifier.Verify called %d times across reconnects; want 4 (MaxVerifiesPerAddr)", got)
	}
	if len(lastPeer.frames) == 0 {
		t.Fatal("expected refusal frame on rate-limited connection")
	}
	var env map[string]string
	if err := json.Unmarshal(lastPeer.frames[0].Data, &env); err != nil {
		t.Fatalf("unmarshal refusal: %v", err)
	}
	if env["code"] != "too-many-verifies" {
		t.Fatalf("refusal code = %q; want too-many-verifies", env["code"])
	}
}
