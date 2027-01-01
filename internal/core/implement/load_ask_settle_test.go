package implement

import (
	"encoding/json"
	"testing"
)

// A served wait that gated no command leaves its settle hold to last its
// settle once its waiter has gone, at the first gate and at the race gate; one
// that gated a command gives its hold up.
func TestAServedWaitKeepsTheSettleOfNoCommand(t *testing.T) {
	for _, gate := range []string{GateTests, GateRace} {
		for _, command := range []bool{false, true} {
			home := t.TempDir()
			outer := waitReq(home, 90, &fakeClock{now: waitT0}, poll{load: 1})
			// Above one preflight at a time the race gate takes a hold too.
			outer.Getenv = func(name string) string {
				if name == "ABCD_LOAD_PREFLIGHTS" {
					return "3"
				}
				return ""
			}
			o := order(gate)
			o.HasCommand = command
			if res, _ := serveOnce(t, o, outer); res.Status != WaitOpen {
				t.Fatalf("%s: %+v", gate, res)
			}
			got := holds(t, home)
			if command {
				if len(got) != 0 {
					t.Errorf("%s with a command: holds stayed: %v", gate, got)
				}
				continue
			}
			var h WaitHolder
			if err := json.Unmarshal([]byte(got[gate]), &h); err != nil {
				t.Errorf("%s with no command: no hold stayed: %v, %v", gate, got, err)
				continue
			}
			if h.PID != 90 || h.Form != HoldSettle || h.Until.Sub(h.Opened) != WaitSettle {
				t.Errorf("%s with no command: hold = %+v", gate, h)
			}
		}
	}
}
