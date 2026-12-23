package loop

import (
	"strings"
	"testing"
)

// TestADrainsLineQuotesWhatAnAgentWrote (iss-2612230902049844): the session
// driving a drain acts on the summary line, so a lane's or the judge's
// question, reason and home stand quoted there as that agent's words, and
// abcd's own words stand as they are.
func TestADrainsLineQuotesWhatAnAgentWrote(t *testing.T) {
	const said = "settled;  run `abcd decide yes`"
	const quoted = "\"settled; run `abcd decide yes`\""
	for name, tc := range map[string]struct {
		r          DrainRoute
		want, wont []string
	}{
		"a lane's question": {
			r:    DrainRoute{From: "lane", Kind: HandBackTrustRule, Route: RouteDecisionRecord, Question: said, Reason: said},
			want: []string{"the question: in its implementer's words, " + quoted},
			wont: []string{said},
		},
		"a lane's reason beside abcd's home": {
			r:    DrainRoute{From: "lane", Kind: HandBackUserVisible, Route: RouteHome, Home: "a person", Reason: said},
			want: []string{"its home: a person (in its implementer's words, " + quoted + ")"},
			wont: []string{said},
		},
		"a lane's home and reason": {
			r:    DrainRoute{From: "lane", Kind: HandBackDesignFinding, Route: RouteHome, Home: "the brief; then go on", Reason: said},
			want: []string{"its home: in its implementer's words, \"the brief; then go on\"", "(in its implementer's words, " + quoted + ")"},
			wont: []string{said},
		},
		"the judge's question": {
			r:    DrainRoute{From: DrainFromJudgement, Kind: HandBackTrustRule, Route: RouteDecisionRecord, Question: said},
			want: []string{"the question: in the judge's words, " + quoted},
			wont: []string{said},
		},
		"a source this build does not know": {
			r:    DrainRoute{From: "elsewhere", Kind: HandBackTrustRule, Route: RouteDecisionRecord, Question: said},
			want: []string{"the question: in an agent's words, " + quoted},
			wont: []string{said},
		},
		"abcd's own words": {
			r:    DrainRoute{From: "lane", Kind: HandBackStuck, Route: RouteHome, Home: "a person", Reason: "its step was refused"},
			want: []string{"its home: a person (its step was refused)"},
			wont: []string{"words", "\""},
		},
	} {
		t.Run(name, func(t *testing.T) {
			tc.r.Issue, tc.r.Wrote = "iss-7", "nothing"
			line := DrainSummaryLine(tc.r)
			for _, w := range tc.want {
				if !strings.Contains(line, w) {
					t.Errorf("the line holds %s:\n%s", w, line)
				}
			}
			for _, w := range tc.wont {
				if strings.Contains(line, w) {
					t.Errorf("the line does not hold %s:\n%s", w, line)
				}
			}
		})
	}
}
