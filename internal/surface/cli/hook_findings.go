package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/findings"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// hook_findings.go — a session's own closing text read and its stop held, and
// the notice at its start (step 2 of spc-2611252115253843,
// itd-2611251831138387). The stop reads the closing text for the block and
// the words, puts what they find on the list under abcd's home, and holds the
// stop once for each entry of its session not yet held for. The hold carries
// entry text and goes to the session that owns it alone; the person's line,
// the notice and every diagnostic carry handles, kinds and the count.
//
// Every fault is fail-open and said: a list or a mark that cannot be read or
// written allows the stop, and the person's line names why.

// stopFindingsBudget bounds the findings part of the stop: the rules' kill
// switch, the records' questions, the redactor's scan, the place and the
// store's reads and writes. The owed read's own budget is moved out by the
// time this part took, up to this budget and no further, so the away check
// keeps all of its and the hook stays inside the host's timeout.
//
// A var only so a test can spend it.
var stopFindingsBudget = 4 * time.Second

// stopFindingsJudge is the findings part as the away check's stop runs it.
// A var only so a test can make it slow.
var stopFindingsJudge = stopFindings

// stopFindingsInput is what the findings part reads of the stop.
type stopFindingsInput struct {
	payload stopPayload
	// root is the checkout the payload's directory is in; copyRoot the
	// session's start copy.
	root, copyRoot, rootSHA string
	// all counts every open entry of the session, those the words alone made
	// among them: the person away, or an implementer's stage.
	all bool
	// putOnly puts the closing text's findings and neither holds nor marks:
	// the home-folder alarm holds the stop alone (autonomy.JudgeAlarm).
	putOnly bool
}

// findingsAbcd is the abcd a hold and a notice name: the hook's own
// executable, so it exists and is the version that read the list.
func findingsAbcd() string {
	if exe := subagentAbcd(); exe != "" {
		return exe
	}
	return "abcd"
}

// findingsRulesOff reports whether the rules are switched off for root, the
// one case the list is neither read nor held. A load that fails is not off.
func findingsRulesOff(ctx context.Context, root string) bool {
	at, err := rulesRootContext(ctx, root, io.Discard)
	if err != nil {
		return false
	}
	rs, err := rulesForHook(at, io.Discard)
	return err == nil && rs.Disabled
}

// findingsStore is the list of the repository rootSHA keys, under the
// person's home.
func findingsStore(rootSHA string) (findings.Store, error) {
	home, err := abcdhome.MachineHome()
	if err != nil {
		return findings.Store{}, err
	}
	return findings.NewStore(home, rootSHA)
}

// stopFindings reads the closing text, puts what it finds, and judges the
// list's hold: once for each entry of the session the mark does not yet name,
// at most findings.MaxHoldChain times in one chain of held stops. The mark is
// written before the hold is returned. With in.putOnly the closing text is
// put and nothing else is done: the line says only a put that failed.
func stopFindings(cmd *cobra.Command, in stopFindingsInput) (h autonomy.FindingsHold) {
	p := in.payload
	if !autonomy.ValidSessionID(p.SessionID) || in.rootSHA == "" {
		return h
	}
	ctx, cancel := context.WithTimeout(context.Background(), stopFindingsBudget)
	defer cancel()
	if findingsRulesOff(ctx, in.root) {
		return h
	}
	abcd := findingsAbcd()
	say := func(format string, a ...any) autonomy.FindingsHold {
		line := fmt.Sprintf("abcd: "+format, a...)
		diagnosticLine(cmd.ErrOrStderr(), "%s", line)
		return autonomy.FindingsHold{Line: line}
	}
	s, err := findingsStore(in.rootSHA)
	if err != nil {
		return say("the findings list could not be opened (%s), so this stop is not held for it", findingsWords(err))
	}
	var notes []string
	if p.LastAssistantMessage != "" {
		if note := stopPutReading(ctx, s, in); note != "" {
			notes = append(notes, note)
		}
	}
	if in.putOnly {
		if len(notes) > 0 {
			return say("%s", notes[0])
		}
		return h
	}
	v, err := s.Read()
	if err != nil {
		return say("the findings list could not be read (%s), so this stop is not held for it", findingsWords(err))
	}
	if v.Full {
		notes = append(notes, "the findings list is full, so nothing more is put on it")
	}
	mark, err := s.Held(p.SessionID)
	if err != nil {
		return say("the mark of what this session's stops were held for could not be read (%s), so this stop is not held for the findings list", findingsWords(err))
	}
	owed := v.SessionOwed(p.SessionID, in.all)
	held := mark.Set()
	fresh := map[string]bool{}
	for _, e := range owed {
		if !held[e.Name] {
			fresh[e.Name] = true
		}
	}
	line := findings.OwedLine(len(v.SessionOwed(p.SessionID, true)), abcd)
	withNotes := func(s string) string {
		for _, n := range notes {
			s = strings.TrimSpace(s + " " + "abcd: " + n + ".")
		}
		return s
	}
	if len(fresh) == 0 {
		// A stop outside any chain of held stops ends the chain the mark
		// counts, so a chain another hold begins counts from none.
		if !p.StopHookActive && mark.Chain != 0 {
			mark.Chain, mark.At = 0, time.Now().UTC()
			if err := s.MarkHeld(ctx, p.SessionID, mark); err != nil {
				notes = append(notes, fmt.Sprintf("the mark of what this session's stops were held for could not be written (%s), so a later chain of held stops may be held fewer times", findingsWords(err)))
			}
		}
		return autonomy.FindingsHold{Line: withNotes(line)}
	}
	chain := 0
	if p.StopHookActive {
		chain = mark.Chain
	}
	// The mark names what this session still owes and was held for: an entry
	// settled since drops out of it, so it holds again if it is put again.
	open := map[string]bool{}
	for _, e := range v.SessionOwed(p.SessionID, true) {
		open[e.Name] = true
	}
	next := findings.Held{Chain: chain, At: time.Now().UTC()}
	for _, n := range mark.Names {
		if open[n] {
			next.Names = append(next.Names, n)
		}
	}
	for _, e := range owed {
		if fresh[e.Name] {
			next.Names = append(next.Names, e.Name)
		}
	}
	if chain >= findings.MaxHoldChain {
		if err := s.MarkHeld(ctx, p.SessionID, next); err != nil {
			return say("the mark of what this session's stops were held for could not be written (%s), so this stop is not held for the findings list", findingsWords(err))
		}
		return autonomy.FindingsHold{Line: withNotes(fmt.Sprintf("abcd: the findings list held this chain of stops %d times, so this one is allowed. %s", findings.MaxHoldChain, line))}
	}
	next.Chain = chain + 1
	if err := s.MarkHeld(ctx, p.SessionID, next); err != nil {
		return say("the mark of what this session's stops were held for could not be written (%s), so this stop is not held for the findings list", findingsWords(err))
	}
	reason, short := findings.HoldWords(owed, fresh, abcd)
	if len(notes) > 0 {
		reason = withNotes(reason)
		if len(reason) > findings.MaxHoldBytes {
			reason = short
		}
	}
	return autonomy.FindingsHold{Hold: true, Reason: reason, Short: short, Line: withNotes(line)}
}

// findingsWords is a store or git fault as a line may name it: one line, the
// home in tilde form, cut.
func findingsWords(err error) string {
	return termsafe.CleanProseLine(fsutil.RedactHome(err.Error()), 300)
}

// handleShapeRe finds a handle in a closing text, before the list is read
// for one.
var handleShapeRe = regexp.MustCompile(`\bf-[0-9a-f]{8}\b`)

// stopPutReading reads the payload's closing text and puts what it finds,
// and returns a note for the person where the put failed. In a chain of held
// stops a text that names a handle of its session, open or settled, answers
// the hold: it is read for the block and not for the words. A words line
// naming a handle of the list, or one its session settled, is passed.
func stopPutReading(ctx context.Context, s findings.Store, in stopFindingsInput) string {
	p := in.payload
	text := p.LastAssistantMessage
	handles := map[string]bool{}
	answers := false
	if handleShapeRe.MatchString(text) {
		if v, err := s.Read(); err == nil {
			mine := map[string]bool{}
			for _, e := range v.Open {
				handles[e.Handle()] = true
				if e.Session == p.SessionID {
					mine[e.Handle()] = true
				}
			}
			// A handle this session has settled answers too: the hold asks
			// for the entry to be cleared and then named.
			named := handleShapeRe.FindAllString(text, -1)
			var gone []string
			for _, h := range named {
				if !handles[h] {
					gone = append(gone, h)
				}
			}
			if settled, err := s.SettledOf(p.SessionID, gone); err == nil {
				for h := range settled {
					handles[h], mine[h] = true, true
				}
			}
			for _, h := range named {
				answers = answers || mine[h]
			}
		}
	}
	reading := findings.ReadClosingText(findings.ReadInput{
		Text:      text,
		BlockOnly: p.StopHookActive && answers,
		Records:   findings.NewRecords(ctx, in.root, in.copyRoot),
		Handles:   handles,
	})
	if len(reading.Found) == 0 {
		return ""
	}
	home, _ := abcdhome.MachineHome()
	place, run, lane := findingsPlace(ctx, in.root, in.copyRoot, in.rootSHA, home)
	position := transcriptPosition(p.TranscriptPath)
	now := time.Now().UTC()
	es := make([]findings.Entry, 0, len(reading.Found))
	for _, f := range reading.Found {
		e := findings.Entry{Kind: f.Kind, Session: p.SessionID, Checkout: in.root, Place: place, Run: run, Lane: lane,
			Text: f.Text, Words: f.Words, At: now}
		if position != "" {
			e.Position = fmt.Sprintf("%s:%d", position, f.Index)
		}
		es = append(es, e)
	}
	if _, _, err := s.Put(ctx, es...); err != nil {
		return fmt.Sprintf("the %d finding(s) this closing text gave were not put on the list (%s)", len(es), findingsWords(err))
	}
	return ""
}

// transcriptPosition is where in the transcript the closing text stands: the
// transcript's size when the stop read it, so a re-read of the same stop is
// the same position and a later stop another. It is no function of the text
// alone, so a withheld entry is never named by its text. "" where the
// transcript cannot be read.
func transcriptPosition(path string) string {
	if path == "" || !filepath.IsAbs(path) {
		return ""
	}
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	return fmt.Sprintf("transcript@%d", fi.Size())
}

// laneDirRe is a lane's worktree's name in the store: the run's id, then the
// lane's.
var laneDirRe = regexp.MustCompile(`^(run-[0-9]{16})-(lane-[1-9][0-9]{0,3})$`)

// findingsPlace is the place, run and lane of an entry put from root: root is
// a lane's when it is the worktree the store derives for a run's lane and a
// run's state in the main checkout or the session's start copy names that
// lane. It is never read from what a transcript says. Every other entry is
// unplaced (all three "").
func findingsPlace(ctx context.Context, root, copyRoot, rootSHA, home string) (place, run, lane string) {
	m := laneDirRe.FindStringSubmatch(filepath.Base(root))
	if m == nil || home == "" || !loop.ValidRunID(m[1]) || !loop.ValidLaneID(m[2]) {
		return "", "", ""
	}
	store := filepath.Join(home, filepath.FromSlash(worktree.StoreRel), rootSHA)
	if real, err := filepath.EvalSymlinks(store); err == nil {
		store = real
	}
	if filepath.Dir(root) != store {
		return "", "", ""
	}
	checkouts := []string{copyRoot}
	if common, err := gitutil.CommonDirContext(ctx, root); err == nil && filepath.Base(common) == ".git" {
		checkouts = append([]string{filepath.Dir(common)}, checkouts...)
	}
	rel := loop.StateRelPath(m[1])
	for _, co := range checkouts {
		if co == "" || co == root {
			continue
		}
		if runNamesLane(ctx, co, rel, m[2]) {
			return root, m[1], m[2]
		}
	}
	return "", "", ""
}

// runNamesLane reports whether the run state at rel in checkout co, untracked
// as the local tier is, names lane.
func runNamesLane(ctx context.Context, co, rel, lane string) bool {
	if localtier.UntrackedContext(ctx, co, rel) != nil {
		return false
	}
	rt, err := os.OpenRoot(co)
	if err != nil {
		return false
	}
	defer rt.Close()
	raw, err := fsutil.ReadGuardedInRoot(rt, rel, 8<<20)
	if err != nil {
		return false
	}
	var st struct {
		Lanes []struct {
			ID string `json:"id"`
		} `json:"lanes"`
	}
	if json.Unmarshal(raw, &st) != nil {
		return false
	}
	for _, l := range st.Lanes {
		if l.ID == lane {
			return true
		}
	}
	return false
}

// The session-start notice's bounds.
const (
	noticeNamed = 10
	noticeBytes = 600
)

// sessionStartFindings is the session-start notice: the count of the entries
// an earlier session left in this checkout, each by handle and kind, ten at
// most, the command that lists them, within noticeBytes; "" where there are
// none, outside a checkout abcd manages, in a stage, or with the rules off.
// It carries no entry's text. A list that cannot be read is said on stderr.
func sessionStartFindings(ctx context.Context, stderr io.Writer, session, cwd string) string {
	if stageActive() {
		return ""
	}
	root, ok := managedRootContext(ctx, cwd)
	if !ok {
		return ""
	}
	sha, err := gitutil.RootCommitContext(ctx, root)
	if err != nil || sha == "" || findingsRulesOff(ctx, root) {
		return ""
	}
	s, err := findingsStore(sha)
	if err != nil {
		return ""
	}
	v, err := s.Read()
	if err != nil {
		diagnosticLine(stderr, "abcd: the findings list could not be read at this start (%s); `abcd capture owed` says why", findingsWords(err))
		return ""
	}
	var left []findings.Entry
	for _, e := range v.Ordered(root) {
		if e.Checkout == root && e.Kind != findings.KindPrivate && (session == "" || e.Session != session) {
			left = append(left, e)
		}
	}
	if len(left) == 0 {
		return ""
	}
	return findingsNotice(left, findingsAbcd())
}

// findingsNotice is the notice over left, within noticeBytes.
func findingsNotice(left []findings.Entry, abcd string) string {
	head := fmt.Sprintf("abcd: %d finding(s) an earlier session left in this checkout are owed:", len(left))
	tail := fmt.Sprintf(". `%s capture owed` lists them and the act that clears each.\n", abcd)
	if len(head)+len(tail) > noticeBytes {
		tail = ". `abcd capture owed` lists them.\n"
	}
	var b strings.Builder
	b.WriteString(head)
	named := 0
	for i, e := range left {
		if named == noticeNamed {
			break
		}
		part := " " + e.Handle() + " (" + string(e.Kind) + ")"
		if i > 0 {
			part = "," + part
		}
		more := ""
		if rest := len(left) - named - 1; rest > 0 {
			more = fmt.Sprintf(", and %d more", rest)
		}
		if b.Len()+len(part)+len(more)+len(tail) > noticeBytes {
			break
		}
		b.WriteString(part)
		named++
	}
	if rest := len(left) - named; rest > 0 {
		fmt.Fprintf(&b, ", and %d more", rest)
	}
	b.WriteString(tail)
	return b.String()
}
