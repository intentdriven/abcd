package runner

import "testing"

// TestAModelsOwnFailureInACellCarriesWhatItSpent: a cell's failure that is its
// model's keeps what its transcript shows of the spending, and a zero on a
// claude result that is an error says nothing of the cost, since a crashed
// session reports one whatever it spent (iss-2612230850581213).
func TestAModelsOwnFailureInACellCarriesWhatItSpent(t *testing.T) {
	for _, tc := range []struct {
		name, runner, line string
		cost               float64
		known              bool
	}{
		{"opencode step", OpenCode, `{"type":"step_finish","sessionID":"s","part":{"cost":0.25,"tokens":{"input":10,"output":2}}}`, 0.25, true},
		{"claude error result", Claude, `{"type":"result","subtype":"error_max_turns","is_error":true,"total_cost_usd":0.4,"usage":{"input_tokens":10,"output_tokens":2}}`, 0.4, true},
		{"claude crashed result", Claude, `{"type":"result","subtype":"error_during_execution","is_error":true,"total_cost_usd":0,"usage":{"input_tokens":10,"output_tokens":2}}`, 0, false},
	} {
		fl := &Failure{Runner: tc.runner, Reason: ReasonFailed}
		keepUsed(fl, tc.runner, []byte(tc.line+"\n"))
		if fl.Used == nil || fl.Used.Usage == nil || fl.Used.Usage.PromptTokens != 10 {
			t.Errorf("%s: the failure carries %+v; want the tokens its transcript shows", tc.name, fl.Used)
			continue
		}
		if known := fl.Used.Cost != nil; known != tc.known || known && fl.Used.Cost.Amount != tc.cost {
			t.Errorf("%s: the failure's cost = %+v; want known %v at %v", tc.name, fl.Used.Cost, tc.known, tc.cost)
		}
	}
}
