package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy"
)

// TestTheSetupReportSaysWhatItNotedApartFromWhatIsLeft: what the run noted is
// read under its own heading, and an offer passed over is named apart from
// what needs the person (iss-2612301119044112).
func TestTheSetupReportSaysWhatItNotedApartFromWhatIsLeft(t *testing.T) {
	var b strings.Builder
	renderSetupReport(&b, ahoy.SetupReport{Noted: []string{"A noted sentence."}})
	if got := b.String(); got != "\nNoted:\n  A noted sentence.\n" {
		t.Errorf("the noted lines are drawn as %q", got)
	}

	b.Reset()
	var res ahoy.InstallResult
	res.Summary = []ahoy.SummaryItem{
		{Refs: []string{ahoy.IgnoreLineGapID}, Action: "said under noted"},
		{Refs: []string{ahoy.HooksArmGapID}, Action: "said under needs you"},
		{Refs: []string{"an.offer"}, Action: "Take the offer by running setup again"},
	}
	res.OptionalSkipped = []string{ahoy.IgnoreLineGapID, ahoy.HooksArmGapID, "an.offer"}
	renderOffersNotTaken(&b, res)
	if got := b.String(); got != "\nOptional, not taken:\n  Take the offer by running setup again\n" {
		t.Errorf("the offers passed over are drawn as %q", got)
	}
}
