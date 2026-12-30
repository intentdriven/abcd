package loop

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// masked returns the state with every string it stores passed through
// termsafe's mask (iss-2610121542240257): every id, path, sha, step title,
// note and reason, at any depth, by the explicit walk below, which
// TestMaskedReachesEveryStringOfTheState holds complete: a string field added
// to the state without a line here fails that test by its path. The text a
// repository or a tool wrote legitimately carries what they wrote (a spec in a
// right-to-left language, a coloured hook failure), so a control, bidi or
// zero-width rune in it is masked rather than refused: a run abcd wrote stays
// readable. The ruling is "both: mask when stored and when shown"
// (dcn-2610120000000001): storeState stores what masked
// returns, and readStateIn returns it, so every surface that shows a run's
// state shows it masked, a run written before the mask included.
//
// One line is masked whole (termsafe.Sanitize), and free text a reader is
// shown has the home directory redacted first (free); a transcript's scan gap
// keeps its line breaks, and the prose a lane hands in (a resolution's note
// and grounds) its line breaks and tabs. The hand-back
// and receipt text the loop already holds to one plain line is also refused
// when it is read (handBacksWritten, receiptsWritten), so here it is clean
// already. The mask is idempotent and leaves clean text as it was, so a state
// of clean text round-trips byte for byte, and an id or a step title compared
// with the text it came from (brief.go's step title, the pick's commit) still
// equals it.
//
// masked copies every slice and pointer it rewrites, so the state it was
// called on is never changed underneath its caller.
//
// The home is read once for the whole state (homeRedaction), and every method
// below that redacts free text is handed that one reading.
func (st State) masked() State {
	home := &homeRedaction{}
	st.RunID, st.Key, st.Intent, st.Spec = line(st.RunID), line(st.Key), line(st.Intent), line(st.Spec)
	st.Driver = Driver(line(string(st.Driver)))
	st.Profile, st.Frozen = line(st.Profile), line(st.Frozen)
	st.Pace = maskPtr(st.Pace, Pace.masked)
	st.Review = maskPtr(st.Review, ReviewSet.masked)
	st.Pick = maskPtr(st.Pick, redacting(home, RunPick.masked))
	st.Admitted = maskPtr(st.Admitted, func(a Admitted) Admitted {
		a.Kind, a.Record, a.Path = line(a.Kind), line(a.Record), line(a.Path)
		return a
	})
	st.Lanes = maskEach(st.Lanes, redacting(home, Lane.masked))
	st.Waiting = maskEach(st.Waiting, func(w Waiting) Waiting {
		w.Lane, w.Role = line(w.Lane), line(w.Role)
		return w
	})
	st.Pending = maskEach(st.Pending, func(p PendingStep) PendingStep {
		p.Title = line(p.Title)
		return p
	})
	st.Record = maskEach(st.Record, func(e Entry) Entry {
		e.Lane, e.Stage, e.Note = line(e.Lane), line(e.Stage), home.free(e.Note)
		return e
	})
	st.Transcripts = maskEach(st.Transcripts, redacting(home, Transcript.masked))
	st.Fallbacks = maskEach(st.Fallbacks, func(f runner.FallbackReceipt) runner.FallbackReceipt {
		f.Role, f.Asked, f.Detail, f.Ran = line(f.Role), line(f.Asked), home.free(f.Detail), line(f.Ran)
		f.Place = line(f.Place)
		f.Reason = runner.Reason(line(string(f.Reason)))
		f.Spent = maskPtr(f.Spent, func(s runner.Spend) runner.Spend {
			s.Cost = maskPtr(s.Cost, func(c oracle.Cost) oracle.Cost {
				c.Unit = line(c.Unit)
				return c
			})
			return s
		})
		return f
	})
	st = st.maskedBundle()
	return st
}

// masked is State.masked for one lane.
func (l Lane) masked(home *homeRedaction) Lane {
	l.ID, l.Key, l.StepTitle = line(l.ID), line(l.Key), line(l.StepTitle)
	l.Stage = Stage(line(string(l.Stage)))
	l.Awaits = maskEach(l.Awaits, func(a Await) Await {
		a.Role, a.Brief, a.Receipt, a.Kept = line(a.Role), line(a.Brief), line(a.Receipt), home.free(a.Kept)
		a.Class, a.Model, a.Effort = line(a.Class), line(a.Model), line(a.Effort)
		a.Answered = maskPtr(a.Answered, func(r RouteAnswer) RouteAnswer {
			r.Route, r.SHA256 = line(r.Route), line(r.SHA256)
			return r
		})
		a.Paused = maskPtr(a.Paused, func(p RunnerPause) RunnerPause {
			p.Runner, p.Reason = line(p.Runner), runner.Reason(line(string(p.Reason)))
			p.Detail, p.Stderr = home.free(p.Detail), home.free(p.Stderr)
			return p
		})
		a.Running = maskPtr(a.Running, func(c RunnerClaim) RunnerClaim {
			c.Runner, c.Session = line(c.Runner), line(c.Session)
			return c
		})
		return a
	})
	l.Syncs = maskEach(l.Syncs, func(s Sync) Sync {
		s.Siblings, s.Paths = maskEach(s.Siblings, line), maskEach(s.Paths, line)
		s.Merged, s.Brief, s.Receipt, s.Head = line(s.Merged), line(s.Brief), line(s.Receipt), line(s.Head)
		s.PreflightLog = line(s.PreflightLog)
		return s
	})
	l.Hold = maskPtr(l.Hold, func(h Hold) Hold {
		h.Cause, h.Head, h.Before = line(h.Cause), line(h.Head), line(h.Before)
		return h
	})
	l.Branch, l.BaseSHA, l.HeadSHA = line(l.Branch), line(l.BaseSHA), line(l.HeadSHA)
	l.Worktree, l.Brief, l.Receipt, l.PickSHA = line(l.Worktree), line(l.Brief), line(l.Receipt), line(l.PickSHA)
	l.Validation = maskEach(l.Validation, redacting(home, ValidationRound.masked))
	l.HandBack = maskPtr(l.HandBack, HandBack.masked)
	l.Receipts = maskEach(l.Receipts, func(r ReceiptRecord) ReceiptRecord {
		r.Role, r.Receipt, r.Model, r.Named = line(r.Role), line(r.Receipt), line(r.Model), line(r.Named)
		r.Route = maskPtr(r.Route, maskRoute)
		return r
	})
	l.Launched = maskEach(l.Launched, func(w LaunchedWriter) LaunchedWriter {
		w.Model = line(w.Model)
		return w
	})
	l.Resolves = maskEach(l.Resolves, func(r Resolution) Resolution {
		r.Issue, r.Commit, r.Impact = line(r.Issue), line(r.Commit), line(r.Impact)
		r.Note, r.Grounds = prose(r.Note), prose(r.Grounds)
		return r
	})
	l.Landing = maskPtr(l.Landing, func(ld Landing) Landing {
		ld.Records, ld.PreflightReceipt, ld.Pushed = line(ld.Records), line(ld.PreflightReceipt), line(ld.Pushed)
		ld.AdoptedFrom = line(ld.AdoptedFrom)
		ld.Body, ld.PRURL, ld.Merge, ld.Merged = line(ld.Body), line(ld.PRURL), line(ld.Merge), line(ld.Merged)
		ld.PreflightFailed = maskPtr(ld.PreflightFailed, func(f PreflightFailure) PreflightFailure {
			f.Head, f.Log = line(f.Head), line(f.Log)
			return f
		})
		ld.QueueStuck = maskPtr(ld.QueueStuck, func(q QueueStuck) QueueStuck {
			q.Head, q.Entry = line(q.Head), line(q.Entry)
			return q
		})
		return ld
	})
	l.Refused = maskPtr(l.Refused, func(r LaneRefused) LaneRefused {
		r.Stage, r.Check, r.Reason, r.Final = line(r.Stage), line(r.Check), home.free(r.Reason), home.free(r.Final)
		return r
	})
	l.AutoPlan = maskPtr(l.AutoPlan, func(ap AutoPlan) AutoPlan {
		ap.Draft, ap.Digest, ap.Checkout, ap.Planned, ap.Spec = line(ap.Draft), line(ap.Digest), line(ap.Checkout), line(ap.Planned), line(ap.Spec)
		ap.UncopiedIndex = line(ap.UncopiedIndex)
		ap.Reviews = maskEach(ap.Reviews, func(r PlanReview) PlanReview {
			r.Lens, r.Role, r.Brief, r.Return, r.Verdict = line(r.Lens), line(r.Role), line(r.Brief), line(r.Return), line(r.Verdict)
			return r
		})
		return ap
	})
	l.OutputHeld = line(l.OutputHeld)
	return l
}

// masked is State.masked for one validation round.
func (r ValidationRound) masked(home *homeRedaction) ValidationRound {
	r.HeadSHA, r.Fix = line(r.HeadSHA), line(r.Fix)
	r.ResolvesShown = maskEach(r.ResolvesShown, line)
	r.Validators = maskEach(r.Validators, func(v ValidatorRun) ValidatorRun {
		v.Role, v.Brief, v.Return, v.Verdict = line(v.Role), line(v.Brief), line(v.Return), line(v.Verdict)
		v.Class, v.Model, v.ModelStatus, v.Effort = line(v.Class), line(v.Model), line(v.ModelStatus), line(v.Effort)
		v.WriterModels, v.ReviewerModel, v.ReviewerNamed = maskEach(v.WriterModels, line), line(v.ReviewerModel), line(v.ReviewerNamed)
		v.ReturnSHA256 = line(v.ReturnSHA256)
		v.Audit = maskPtr(v.Audit, func(a AuditRun) AuditRun {
			a.ReceiptID, a.Request, a.BaseSHA, a.HeadSHA, a.Worst = line(a.ReceiptID), line(a.Request), line(a.BaseSHA), line(a.HeadSHA), line(a.Worst)
			a.NotMet, a.Inconclusive, a.Unmeetable = maskEach(a.NotMet, line), maskEach(a.Inconclusive, line), maskEach(a.Unmeetable, line)
			return a
		})
		v.Route = maskPtr(v.Route, maskRoute)
		v.Connected = maskPtr(v.Connected, func(c ConnectedPlace) ConnectedPlace {
			c.Provider, c.Model, c.Status, c.Kept = line(c.Provider), line(c.Model), line(c.Status), line(c.Kept)
			c.ReplyKey, c.Reply, c.ReplySHA256 = line(c.ReplyKey), line(c.Reply), line(c.ReplySHA256)
			c.Why, c.Profile = home.free(c.Why), line(c.Profile)
			return c
		})
		v.Findings = maskEach(v.Findings, func(f Finding) Finding {
			f.File, f.Status, f.Reason = line(f.File), line(f.Status), line(f.Reason)
			f.CitedBy = maskEach(f.CitedBy, func(c Citer) Citer {
				c.Role = line(c.Role)
				return c
			})
			return f
		})
		return v
	})
	r.Routes = maskEach(r.Routes, func(t Round) Round {
		t.Role, t.Note = line(t.Role), home.free(t.Note)
		t.Tier, t.EscalatedFrom = oracle.Tier(line(string(t.Tier))), oracle.Tier(line(string(t.EscalatedFrom)))
		// The mask can lengthen text (an invalid byte becomes an escape), so
		// the bound holds after it too.
		t.GateOutput = boundGateOutput(home.free(boundGateOutput(t.GateOutput)))
		return t
	})
	r.Comparisons = maskEach(r.Comparisons, func(c Comparison) Comparison {
		c.Role, c.Outcome, c.Verdicts = line(c.Role), line(c.Outcome), maskEach(c.Verdicts, line)
		return c
	})
	r.Judge = maskPtr(r.Judge, func(j RoundJudge) RoundJudge {
		j.Roles = maskEach(j.Roles, line)
		j.Class, j.Model, j.Effort = line(j.Class), line(j.Model), line(j.Effort)
		j.Brief, j.Return, j.Unlaunched = line(j.Brief), line(j.Return), line(j.Unlaunched)
		j.Strikes = maskEach(j.Strikes, func(s JudgeStrike) JudgeStrike {
			s.File, s.Reason = line(s.File), line(s.Reason)
			return s
		})
		return j
	})
	return r
}

// masked is State.masked for one hand-back.
func (h HandBack) masked() HandBack {
	h.Kind, h.Reason, h.Home, h.Discarded = line(h.Kind), line(h.Reason), line(h.Home), line(h.Discarded)
	h.Verdict, h.Verdicts = line(h.Verdict), line(h.Verdicts)
	h.Findings, h.NotMet, h.Undecided = maskEach(h.Findings, line), maskEach(h.NotMet, line), maskEach(h.Undecided, line)
	h.Unmeetable = maskEach(h.Unmeetable, line)
	return h
}

// masked is State.masked for the pace a run started on.
func (p Pace) masked() Pace {
	for _, v := range []*PaceValue{&p.WorkMinutes, &p.PauseMinutes, &p.SubAgents, &p.FixRounds} {
		v.Layer, v.Origin = line(v.Layer), line(v.Origin)
	}
	return p
}

// masked is State.masked for the review set a run started on.
func (rs ReviewSet) masked() ReviewSet {
	rs.MaxReviewers.Layer, rs.MaxReviewers.Origin = line(rs.MaxReviewers.Layer), line(rs.MaxReviewers.Origin)
	class := func(c ReviewClass) ReviewClass {
		c.Class, c.Model, c.MapLayer, c.MapOrigin = line(c.Class), line(c.Model), line(c.MapLayer), line(c.MapOrigin)
		c.Effort, c.EffortLayer, c.EffortOrigin = line(c.Effort), line(c.EffortLayer), line(c.EffortOrigin)
		return c
	}
	rs.Roles = maskEach(rs.Roles, func(r RoleReviewers) RoleReviewers {
		r.Role, r.Layer, r.Origin = line(r.Role), line(r.Layer), line(r.Origin)
		r.Reviewers = maskEach(r.Reviewers, class)
		return r
	})
	rs.Classes = maskEach(rs.Classes, class)
	rs.Unlaunchable = maskEach(rs.Unlaunchable, func(u RoleClasses) RoleClasses {
		u.Role, u.Classes = line(u.Role), maskEach(u.Classes, line)
		return u
	})
	rs.Judge = maskPtr(rs.Judge, func(j ReviewJudge) ReviewJudge {
		j.Class, j.Model, j.MapLayer, j.MapOrigin = line(j.Class), line(j.Model), line(j.MapLayer), line(j.MapOrigin)
		j.Layer, j.Origin, j.Status = line(j.Layer), line(j.Origin), line(j.Status)
		j.Effort, j.EffortLayer, j.EffortOrigin = line(j.Effort), line(j.EffortLayer), line(j.EffortOrigin)
		return j
	})
	return rs
}

// masked is State.masked for the pick a run was started from. Its entry is
// masked and never rewritten otherwise: the pick commit carries it, and the
// check that the lane's record holds it compares the two.
func (p RunPick) masked(home *homeRedaction) RunPick {
	p.Lane, p.Entry = line(p.Lane), line(p.Entry)
	p.Pick.Chosen = maskCandidate(p.Pick.Chosen)
	p.Pick.RunnerUp = maskPtr(p.Pick.RunnerUp, maskCandidate)
	p.Pick.Candidates = maskEach(p.Pick.Candidates, maskCandidate)
	p.Pick.Rule, p.Pick.Falsifier = line(p.Pick.Rule), line(p.Pick.Falsifier)
	p.Excluded = maskEach(p.Excluded, func(e Excluded) Excluded {
		e.ID, e.Check, e.Reason = line(e.ID), line(e.Check), home.free(e.Reason)
		return e
	})
	return p
}

// maskCandidate masks a pick candidate's id and the details of its score.
func maskCandidate(c intent.PickCandidate) intent.PickCandidate {
	c.ID = line(c.ID)
	for _, part := range []*intent.ReadinessPart{&c.Score.Criteria, &c.Score.TestPath, &c.Score.Footprint} {
		part.Detail = line(part.Detail)
	}
	return c
}

// masked is State.masked for one captured transcript. Its scan gap is the
// missing tools' explanations, one per line, which the record renders line by
// line, so the mask keeps its line breaks (termsafe.SanitizeBlock).
func (t Transcript) masked(home *homeRedaction) Transcript {
	t.Path, t.Session, t.Stored = home.free(t.Path), line(t.Session), home.free(t.Stored)
	t.ScanGap = termsafe.SanitizeBlock(home.text(t.ScanGap))
	return t
}

// maskRoute masks the route a runner reported, its model above all, and both
// sides of its run (itd-166), each string the harness supplied included, and
// the pin a pinned opencode run was pointed at (iss-2610161734413178), or
// the local pin and what its server reported (iss-2610161734428291).
func maskRoute(r runner.RouteRecord) runner.RouteRecord {
	r.Asked, r.Ran, r.Model, r.Override = line(r.Asked), line(r.Ran), line(r.Model), line(r.Override)
	s := &r.Sides
	s.ModelAsked, s.ServedProvider, s.FinishReason = line(s.ModelAsked), line(s.ServedProvider), line(s.FinishReason)
	s.HarnessVersion, s.PromptSHA256, s.EffortAsked = line(s.HarnessVersion), line(s.PromptSHA256), line(s.EffortAsked)
	s.ServedModels = maskEach(s.ServedModels, line)
	s.PinConfigSHA256 = line(s.PinConfigSHA256)
	s.ProviderPin = maskPtr(s.ProviderPin, func(p oracle.Pin) oracle.Pin {
		p.Order, p.Quantizations = maskEach(p.Order, line), maskEach(p.Quantizations, line)
		p.DataCollection, p.CanonicalSlug = line(p.DataCollection), line(p.CanonicalSlug)
		return p
	})
	s.LocalPin = maskPtr(s.LocalPin, func(p oracle.LocalPin) oracle.LocalPin {
		p.Runtime, p.RuntimeVersion, p.WeightsSHA256 = line(p.Runtime), line(p.RuntimeVersion), line(p.WeightsSHA256)
		p.WeightsFile, p.Quantisation, p.KVCacheType = line(p.WeightsFile), line(p.Quantisation), line(p.KVCacheType)
		return p
	})
	s.LocalServed = maskPtr(s.LocalServed, func(v oracle.LocalServed) oracle.LocalServed {
		v.Model, v.RuntimeVersion, v.WeightsSHA256 = line(v.Model), line(v.RuntimeVersion), line(v.WeightsSHA256)
		v.Quantisation = line(v.Quantisation)
		return v
	})
	s.Cost = maskPtr(s.Cost, func(c oracle.Cost) oracle.Cost {
		c.Unit = line(c.Unit)
		return c
	})
	s.Unpinned = maskEach(s.Unpinned, func(u oracle.Unpinned) oracle.Unpinned {
		u.Field, u.Reason = oracle.Field(line(string(u.Field))), oracle.UnpinnedReason(line(string(u.Reason)))
		return u
	})
	return r
}

// line masks one line of stored text whole: a newline in it is masked too.
func line(s string) string { return termsafe.Sanitize(s) }

// homeRedaction is one mask's redaction of the home directory: the home is
// read and resolved on the first free text that needs it, that reading serves
// every other string of the same mask, and it is dropped with the mask. It is
// a value handed down, never kept in a package variable: a home that moves
// between two masks is read afresh by the second.
type homeRedaction struct{ redact func(string) string }

// text is s with the home redacted (fsutil.HomeRedactor), and nothing read for
// empty text.
func (h *homeRedaction) text(s string) string {
	if s == "" {
		return s
	}
	if h.redact == nil {
		h.redact = fsutil.HomeRedactor()
	}
	return h.redact(s)
}

// free masks one line of free text the loop composes for a reader (a record
// note, a kept or exclusion reason, a fallback's detail, a transcript's
// home-redacted paths), redacting the home directory first. Every surface
// redacts the home again when it shows the text, but after the mask: a home
// whose name carries a rune the mask replaces no longer matches there, so the
// redaction that holds is this one, made before the mask runs. It is applied
// only to text nothing compares with its source: a step title (compared with
// the spec's), the pick's entry (with the pick commit's), the receipts and a
// lane's worktree (a path the loop acts on) are masked by line alone.
func (h *homeRedaction) free(s string) string { return termsafe.Sanitize(h.text(s)) }

// redacting is masked for maskEach and maskPtr, with the mask's one reading of
// the home handed to it.
func redacting[T any](home *homeRedaction, masked func(T, *homeRedaction) T) func(T) T {
	return func(v T) T { return masked(v, home) }
}

// prose masks prose a lane hands in, keeping its line breaks (the CR of a
// CRLF pair included) and its tabs, the shape proseWritten admits.
func prose(s string) string {
	parts := strings.Split(s, "\t")
	for i, p := range parts {
		parts[i] = termsafe.SanitizeBlock(p)
	}
	return strings.Join(parts, "\t")
}

// maskEach returns a copy of s with f applied to each element; nil stays nil
// and empty stays empty, so the stored shape is unchanged.
func maskEach[T any](s []T, f func(T) T) []T {
	if s == nil {
		return nil
	}
	out := make([]T, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

// maskPtr returns a pointer to f applied to a copy of *p; nil stays nil.
func maskPtr[T any](p *T, f func(T) T) *T {
	if p == nil {
		return nil
	}
	v := f(*p)
	return &v
}
