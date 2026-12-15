package session

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type stubVerifier struct {
	calls atomic.Int64
}

func (v *stubVerifier) Verify(_ context.Context, token, _ string) (string, bool, error) {
	v.calls.Add(1)
	if token == "ghu_valid" {
		return "alice", true, nil
	}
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

func TestVerifyRateLimitedPerAddressFailedOnlyWithExpiryAndIPv6(t *testing.T) {
	v := &stubVerifier{}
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

	badMsg, _ := json.Marshal(map[string]string{
		"type":  "verify",
		"token": "ghu_invalid",
		"repo":  "org/repo",
	})
	goodMsg, _ := json.Marshal(map[string]string{
		"type":  "verify",
		"token": "ghu_valid",
		"repo":  "org/repo",
	})

	// 1. Successful verifies behind shared NAT must never trip the failure cap.
	for i := 0; i < 6; i++ {
		p := &capturePeer{}
		c, err := r.Connect(p, "203.0.113.5")
		if err != nil {
			t.Fatalf("connect valid %d: %v", i, err)
		}
		c.Receive(context.Background(), Frame{Data: goodMsg})
		c.Leave()
		if len(p.frames) == 0 {
			t.Fatalf("valid %d: expected verified frame", i)
		}
		var env map[string]any
		if err := json.Unmarshal(p.frames[0].Data, &env); err != nil {
			t.Fatalf("unmarshal valid %d: %v", i, err)
		}
		if env["type"] != "verified" {
			t.Fatalf("valid %d: got %v; want verified", i, env)
		}
	}

	// 2. Failed verifies across reconnects from one IPv6 /48 cap at MaxVerifiesPerAddr (4).
	baseCalls := v.calls.Load()
	var lastPeer *capturePeer
	addrs := []string{"2001:db8:1::1", "2001:db8:1::2", "2001:db8:1::3", "2001:db8:1::4"}
	for i, addr := range addrs {
		p := &capturePeer{}
		lastPeer = p
		c, err := r.Connect(p, addr)
		if err != nil {
			t.Fatalf("connect ipv6 %d: %v", i, err)
		}
		c.Receive(context.Background(), Frame{Data: badMsg})
		c.Receive(context.Background(), Frame{Data: badMsg})
		c.Leave()
	}
	if got := v.calls.Load() - baseCalls; got != 4 {
		t.Fatalf("failed Verifier.Verify calls across IPv6 /48 reconnects = %d; want 4", got)
	}
	var env map[string]string
	if err := json.Unmarshal(lastPeer.frames[0].Data, &env); err != nil {
		t.Fatalf("unmarshal refusal: %v", err)
	}
	if env["code"] != "too-many-verifies" {
		t.Fatalf("refusal code = %q; want too-many-verifies", env["code"])
	}

	// 3. Advancing past VerifyWindow clears the block.
	now = now.Add(11 * time.Minute)
	p := &capturePeer{}
	c, err := r.Connect(p, "2001:db8:1::9")
	if err != nil {
		t.Fatalf("connect post-window: %v", err)
	}
	c.Receive(context.Background(), Frame{Data: goodMsg})
	c.Leave()
	var postEnv map[string]any
	if err := json.Unmarshal(p.frames[0].Data, &postEnv); err != nil {
		t.Fatalf("unmarshal post-window: %v", err)
	}
	if postEnv["type"] != "verified" {
		t.Fatalf("post-window verify = %v; want verified", postEnv)
	}
}
