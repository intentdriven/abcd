//go:build darwin

package srt

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestATryOfTheNetworkThatIsNotHeardOutsideIsNoEvidence: where the trial's own
// try does not reach the listener from outside the fence, its silence from
// inside shows nothing, and the check refuses.
func TestATryOfTheNetworkThatIsNotHeardOutsideIsNoEvidence(t *testing.T) {
	was := reachProgram
	t.Cleanup(func() { reachProgram = was })
	reachProgram = `print "abcd-net-tried\n";`
	y := newStandIn(t, TestedVersion)
	_, err := (&Adapter{Home: y.home}).Check(context.Background(), runner.Admit, fence.Policy{})
	if err == nil || !strings.Contains(err.Error(), "not heard from outside the fence") {
		t.Fatalf("the check said: %v", err)
	}
	y.left()
}

// refusingOnce is a listener that cannot take its first connection, as one out
// of descriptors cannot.
type refusingOnce struct {
	net.Listener
	refused atomic.Bool
}

func (l *refusingOnce) Accept() (net.Conn, error) {
	if !l.refused.Swap(true) {
		return nil, errors.New("too many open files")
	}
	return l.Listener.Accept()
}

// TestAConnectionTheListenerCannotTakeIsNotReadAsUnreached: a failed accept
// may have been the trial's word, so it is an error and no answer.
func TestAConnectionTheListenerCannotTakeIsNotReadAsUnreached(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	h := trialYard{netWord: word()}.hear(&refusingOnce{Listener: l})
	if a, err := h.heard(); err == nil {
		t.Errorf("it answered %+v with no error", a)
	}
}
