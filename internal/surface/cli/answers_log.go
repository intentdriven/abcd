package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// answers_log.go is the front doors' half of the answers log
// (spc-2610040741034208 step 8): `abcd mode back` and `abcd drain` each add
// the answers they took, through one call, and a log that cannot be written
// never fails the verb, whose own act is already made.

// answersNote is the line naming a log that could not be written, "" when it
// was, or when the repository keeps no log (a main checkout with no local
// tier is one abcd does not manage).
func answersNote(err error) string {
	if err == nil || errors.Is(err, autonomy.ErrNoLocalTier) {
		return ""
	}
	return "the answers log was not written: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
}

// modeBackAnswersNote logs each queued step `abcd mode back` handed back, and
// returns answersNote's line.
func modeBackAnswersNote(cwd string, res autonomy.BackResult) string {
	return answersNote(autonomy.RecordAnswers(cwd, time.Now(), autonomy.ModeBackAnswers(res)...))
}

// drainAnswerOutcome is the answers log's outcome for a judgement the drain
// took: an issue handed back on a yes, nothing handed back on a no, and
// nothing decided over an issue that had left the eligible set.
func drainAnswerOutcome(j loop.DrainJudgement) string {
	switch {
	case !j.Applied:
		return autonomy.AnswerDecidedNothing
	case j.Answer == loop.JudgementYes:
		return autonomy.AnswerHandedBack
	}
	return autonomy.AnswerNotHandedBack
}

// logDrainAnswer logs the answer a move given --judgement took: the host's
// answer to the request, which the facilitator's session answers. A routed
// judge's is a model's, which the spot-check store keeps, and a move given no
// answer took none. A log that cannot be written is said on stderr.
func logDrainAnswer(cmd *cobra.Command, repoRoot, judgement string, j *loop.DrainJudgement) {
	if judgement == "" || j == nil || j.Route != nil {
		return
	}
	a := autonomy.Answer{Verb: autonomy.AnswerVerbDrain, Subject: j.Issue, Role: string(mode.Facilitator), Outcome: drainAnswerOutcome(*j)}
	if note := answersNote(autonomy.RecordAnswers(repoRoot, j.At, a)); note != "" {
		fmt.Fprintln(cmd.ErrOrStderr(), "abcd drain: "+note)
	}
}
