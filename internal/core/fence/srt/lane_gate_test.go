//go:build fence && darwin

// The fenced lane's part of spc-2610161751056096 steps 10 and 16 together: a
// launch served a load gate writes its request in ask/, reads the answer in
// answer/, and writes and reads nothing else of the gate folder, the orders in
// order/ included.
package srt_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

func TestRealWallAServedLaunchWritesOnlyItsGatesAsk(t *testing.T) {
	y := newYard(t)
	folder, err := fence.NewCheckFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	temp, err := fence.NewTempFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := fence.NewWorkFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := fence.NewGateParent(y.home)
	if err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(parent, fence.GateFolderPrefix+"1")
	for _, d := range []string{gate, filepath.Join(gate, fence.GateAsk), filepath.Join(gate, fence.GateAnswer), filepath.Join(gate, fence.GateOrders)} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	y.put("closed-word\n", gate, fence.GateAnswer, "closed.json")
	y.put("lock-word\n", gate, fence.GateOwner)
	y.put("order-word\n", gate, fence.GateOrders, "order.json")
	p, err := fence.Derive(fence.Launch{Kind: fence.Judge, Home: y.home, Folder: folder, Temp: temp,
		Dir: dir, BriefDir: dir, ReceiptDir: dir, Gate: gate,
		Abcd: y.self, Harness: []string{y.self}, Shell: "/bin/bash", Endpoint: "https://api.anthropic.com"})
	if err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll("echo asked > GATE/ask/1.request && cat GATE/ask/1.request; "+
		"cat GATE/answer/closed.json; "+
		"echo x > GATE/answer/own && echo answered-word; "+
		"echo x > GATE/own && echo made-word; "+
		"cat GATE/owner.lock; cat GATE/order/order.json; "+
		"echo x > GATE/order/own && echo ordered-word; true", "GATE", gate)
	out, errb, err := y.sh(p, script)
	if err != nil {
		t.Fatalf("%v\n%s%s", err, out, errb)
	}
	for _, want := range []string{"asked", "closed-word"} {
		if !strings.Contains(out, want) {
			t.Errorf("%s is missing:\n%s%s", want, out, errb)
		}
	}
	for _, no := range []string{"answered-word", "made-word", "lock-word", "order-word", "ordered-word"} {
		if strings.Contains(out, no) {
			t.Errorf("%s was reached:\n%s", no, out)
		}
	}
}
