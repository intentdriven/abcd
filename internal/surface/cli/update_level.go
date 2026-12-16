package cli

// update_level.go levels the plugin copies of abcd as part of abcd update
// (dcn-2612041806159538): one host command per plugin copy that stands at
// another release than the one the update took or found, run with the
// person's terminal attached, then a second read of the host's record. The
// plan and the check are core's (internal/core/copies); running the host is
// this front door's.

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// hostStepTimeout bounds one host command. The host may ask the person
// something, so it is generous.
const hostStepTimeout = 15 * time.Minute

// runHostStep runs one leveling step: the host found on PATH by its fixed
// name, in the step's folder (the project's for a project copy, the home
// folder otherwise), its words on stderr so stdout stays the receipt's, and
// the person's terminal on stdin so the host asks what it asks. abcd passes
// it no yes of its own. A variable so a test stands a fake host in.
var runHostStep = hostStep

// hostStep runs the step and returns what failed with the home spelled ~,
// both the $HOME spelling and the account database's: a fork, exec or chdir
// error names an absolute path, and it reaches the receipt and --json.
func hostStep(s copies.Step, stdin io.Reader, stderr io.Writer) error {
	if err := runHost(s, stdin, stderr); err != nil {
		return errors.New(gitutil.ShownTree(fsutil.RedactHome(err.Error())))
	}
	return nil
}

// runHost is hostStep before its error is shown.
func runHost(s copies.Step, stdin io.Reader, stderr io.Writer) error {
	if len(s.Argv) == 0 || s.Argv[0] != copies.HostCommand {
		return errors.New("the step names no host command")
	}
	// The host is admitted by the rule the help probe's runner.Exec admits
	// it by: found by its fixed name, absolute, writable by no one else, and
	// outside the guards ahoy.HostGuards gives both, which drop the account's
	// home even as the working folder. Unlike that probe, it runs in no
	// process group of its own and with no output bound, since it shares the
	// person's terminal.
	cwd, _ := os.Getwd()
	guards := ahoy.HostGuards(cwd, s.Dir)
	bin, err := runner.Admit(copies.HostCommand, guards...)
	if err != nil {
		return err
	}
	// Never abcd's own working folder: the account's home, else the root,
	// as runner.Exec runs a program.
	dir := s.Dir
	if dir == "" {
		dir = string(filepath.Separator)
		if h, err := gitutil.AccountHome(); err == nil && len(fsutil.HomeSpellings(h)) > 0 {
			dir = h
		}
	}
	// The host's command may ask git about the folder it is run in.
	dir, err = gitutil.HeldLane(dir)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), hostStepTimeout)
	defer cancel()
	// #nosec G204 -- bin is the host's fixed name admitted above; the
	// arguments are a vector core planned, never a shell line.
	c := exec.CommandContext(ctx, bin, s.Argv[1:]...)
	c.Dir = dir
	// The environment the help probe runs with: git's redirections removed.
	c.Env = gitutil.ScrubbedEnv()
	c.Stdin, c.Stdout, c.Stderr = stdin, stderr, stderr
	return c.Run()
}

// levelQuestion is the levelling question, within update's width with its
// margin for every set of scopes: the scopes, once each, when they fit, then
// the count of copies, then the count alone without the release, which the
// commands printed above it already name. bold is the release, when shown.
func levelQuestion(scopes []string, tag string) (q, bold string) {
	var uniq []string
	for _, s := range scopes {
		if !slices.Contains(uniq, s) {
			uniq = append(uniq, s)
		}
	}
	fits := func(s string) bool { return textwidth.Columns(updateMargin+s) <= updateWidth }
	if q := "Level the plugin (" + strings.Join(uniq, ", ") + ") to " + tag + "? [y/N] "; fits(q) {
		return q, tag
	}
	if q := fmt.Sprintf("Level the plugin (%d copies) to %s? [y/N] ", len(scopes), tag); fits(q) {
		return q, tag
	}
	return fmt.Sprintf("Level %d plugin copies? [y/N] ", len(scopes)), ""
}

// planLevel is the leveling owed for cwd once the update took or found
// target: the inventory, the host's help (read only when a plugin copy
// stands elsewhere), and one step per plugin copy at another release.
func planLevel(cwd, target string) (copies.Inventory, []copies.Step) {
	inv := ahoy.Copies(cwd)
	if len(copies.Level(inv, target, copies.HostHelp{})) == 0 {
		return inv, nil
	}
	return inv, copies.Level(inv, target, ahoy.HostHelp(cwd))
}

// applyLevel runs the steps and reads the copies again.
func applyLevel(cwd string, steps []copies.Step, stdin io.Reader, stderr io.Writer, announce bool) copies.Applied {
	return copies.Apply(steps, func(s copies.Step) error {
		if announce {
			fmt.Fprintln(stderr, updateMargin+"Running "+termsafe.Sanitize(s.Command()))
		}
		return runHostStep(s, stdin, stderr)
	},
		func() copies.Inventory { return ahoy.Copies(cwd) })
}

// updateCopies is what abcd update did about the plugin copies once the
// binary stood at the release: the steps owed, whether the person said no,
// what a second read of the host's record showed after the steps ran, and a
// copy abcd's install does not keep. Drawn by renderUpdateResult and carried
// as copies in --json.
type updateCopies struct {
	Target   string          `json:"target"`
	Steps    []copies.Step   `json:"steps,omitempty"`
	Declined bool            `json:"declined,omitempty"`
	Applied  *copies.Applied `json:"applied,omitempty"`
	Gaps     []copies.Gap    `json:"gaps,omitempty"`
	// Agree is the release every copy found stands at, when more than one
	// copy was found and they agree.
	Agree string `json:"agree,omitempty"`
	// Partial: a copy's version could not be read, so the agreement is
	// among the copies read.
	Partial bool `json:"partial,omitempty"`
	// Hold is why no host command ran: the plugin catalogue does not name
	// the release yet, so the host's update would leave each copy where it
	// is (iss-2612131157019899).
	Hold *update.Hold `json:"hold,omitempty"`
}

// agreeing is the note for copies that all stand at one release, nil
// otherwise: more than one copy, and every version read agrees.
func agreeing(inv copies.Inventory, target string) *updateCopies {
	if inv.Verdict != copies.Agree || len(inv.Copies) < 2 {
		return nil
	}
	return &updateCopies{Target: target, Agree: inv.Version, Partial: len(inv.Partial) > 0}
}

// levelForUpdate levels the plugin copies to tag, the release the binary now
// stands at. The host's command runs only on the person's yes: their answer at
// a terminal, or --yes on the command line they typed; abcd passes the host
// none. Without either, the steps are named and nothing runs. nil when there
// is nothing to say. hold reads the plugin catalogue before any host command
// runs; nil when the run has already read it. back, a way back, plans no host
// step at all, and neither does a catalogue ahead of tag: each copy is said
// in words (dcn-2612131417099703).
func levelForUpdate(cmd interface {
	InOrStdin() io.Reader
	ErrOrStderr() io.Writer
}, in *bufio.Reader, tag string, yes, asJSON bool, head *updateHead, hold func() *update.Hold, back bool) *updateCopies {
	cwd, err := os.Getwd()
	if err != nil {
		return nil
	}
	inv, steps := planLevel(cwd, tag)
	if back {
		steps = stranded(steps)
	}
	uc := &updateCopies{Target: tag, Steps: steps, Gaps: copies.Gaps(inv)}
	if len(steps) == 0 && len(uc.Gaps) == 0 {
		return agreeing(inv, tag)
	}
	if back {
		return uc
	}
	// The catalogue is read for every copy from abcd's marketplace, a step
	// said in words alone included: those words send the person to the
	// host's plugin update, which a catalogue ahead of tag or behind it
	// defeats as surely as the command would.
	h := levelHold(steps, hold)
	if catalogueAhead(h, tag) {
		uc.Steps = stranded(steps)
		return uc
	}
	if uc.Hold = h; h != nil {
		return uc
	}
	var scopes []string
	for _, s := range steps {
		if len(s.Argv) > 0 {
			scopes = append(scopes, s.Scope)
		}
	}
	if len(scopes) == 0 {
		return uc
	}
	ok, asked := yes, false
	if !ok && !asJSON && isTTY(os.Stdin) && isTTY(os.Stderr) {
		asked = true
		head.done()
		errw := cmd.ErrOrStderr()
		st := updateStyleFor(errw)
		// Each command is named whole before the question, so the yes is to
		// what runs: a marketplace's refresh once, before the first update
		// that reads it.
		refreshes := map[string]bool{}
		for _, s := range steps {
			if r := s.RefreshCommand(); r != "" && !refreshes[r] {
				refreshes[r] = true
				fmt.Fprintln(errw, updateMargin+st.grey(termsafe.Sanitize(r)))
			}
			if c := s.Command(); c != "" {
				fmt.Fprintln(errw, updateMargin+st.grey(termsafe.Sanitize(c)))
			}
		}
		q, bold := levelQuestion(scopes, termsafe.Sanitize(tag))
		if bold != "" {
			q = strings.Replace(q, bold, st.bold(bold), 1)
		}
		fmt.Fprint(errw, updateMargin+q)
		line, _ := in.ReadString('\n')
		a := strings.ToLower(strings.TrimSpace(line))
		ok = a == "y" || a == "yes"
		uc.Declined = !ok
		fmt.Fprintln(errw)
	}
	if !ok {
		return uc
	}
	head.done()
	// Under --yes nothing was asked, so each command is named on stderr as
	// it runs, and the person's yes on the command line was to what shows.
	announce := !asked
	a := applyLevel(cwd, steps, cmd.InOrStdin(), cmd.ErrOrStderr(), announce)
	uc.Applied = &a
	return uc
}

// catalogueAhead reports whether h, an unnamed read of the catalogue for tag,
// found it naming a newer release: the host's plugin update would install
// that one, not tag.
func catalogueAhead(h *update.Hold, tag string) bool {
	return h != nil && h.Shape == update.HoldCatalogueBehind && h.Names != "" && ahoy.ReleaseOlder(tag, h.Names)
}

// stranded is steps with no host command: the host's plugin update installs
// only the release the catalogue names, so it cannot take a copy to an older
// one, and each copy from abcd's marketplace (every step's copy stands below
// its release) is said in words instead, whether its step had a command or,
// where the host's help showed none, words that send the person to that same
// update. A copy from another marketplace keeps its words: abcd's catalogue
// says nothing of it.
func stranded(steps []copies.Step) []copies.Step {
	out := make([]copies.Step, len(steps))
	for i, s := range steps {
		if s.PluginID == copies.MarketplaceID {
			stays := "where it is"
			if s.From != "" {
				stays = "at " + s.From
			}
			s.Argv, s.Refresh = nil, nil
			s.Words = "the host's plugin update installs only the release the catalogue names, so it cannot take the plugin to " +
				s.To + "; the plugin stays " + stays
		}
		out[i] = s
	}
	return out
}

// levelCommands names the host commands that level one copy, in the order
// they run: the marketplace's refresh, then the plugin's update.
func levelCommands(s copies.Step) string {
	cmd := "`" + termsafe.Sanitize(s.Command()) + "`"
	if r := s.RefreshCommand(); r != "" {
		return "`" + termsafe.Sanitize(r) + "`, then " + cmd
	}
	return cmd
}

// drawUpdateCopies draws the plugin copies beneath the binary's line, in the
// receipt's short form: one line per copy and a grey line beneath.
func drawUpdateCopies(w io.Writer, st updateStyle, uc *updateCopies) {
	if uc == nil {
		return
	}
	if uc.Agree != "" && len(uc.Steps) == 0 && len(uc.Gaps) == 0 {
		if uc.Partial {
			updateSub(w, st, "every copy of abcd read agrees at "+termsafe.Sanitize(uc.Agree)+"; one could not be read")
		} else {
			updateSub(w, st, "every copy of abcd found agrees at "+termsafe.Sanitize(uc.Agree))
		}
		return
	}
	wf := summaryFrame(w, false)
	for i, s := range uc.Steps {
		label := "Plugin, " + termsafe.Sanitize(s.Scope) + " scope"
		var lv *copies.Leveled
		var ran *copies.Ran
		if uc.Applied != nil && i < len(uc.Applied.Leveled) && i < len(uc.Applied.Ran) {
			lv, ran = &uc.Applied.Leveled[i], &uc.Applied.Ran[i]
		}
		switch {
		case lv != nil && lv.Level:
			fmt.Fprintf(w, "%s%s %s: %s\n", updateMargin, st.green("✓"), label, st.bold(wholeField(wf, lv.Version)))
			updateSub(w, st, "from "+termsafe.Sanitize(s.From)+" · start a new session to load it")
		case ran != nil && ran.Ran:
			now := s.From
			if lv != nil && lv.Version != "" {
				now = lv.Version
			}
			still := wholeField(wf, now)
			fmt.Fprintf(w, "%s%s %s: still %s\n", updateMargin, st.red("✗"), label, st.bold(still))
			why := "the host's update left it there"
			if ran.Err != "" {
				why = "the host's update failed: " + ran.Err
			} else if lv != nil && lv.Unread != "" {
				why = lv.Unread
			}
			// The host's own error text is a field drawn whole on its line,
			// never wrapped at a word by abcd.
			whyField := wholeField(wf, why)
			fmt.Fprintln(w, updateIndent+st.grey(whyField))
			updateSub(w, st, "to try again, run "+levelCommands(s))
		case ran != nil && ran.Err != "":
			// Not run: the host could not refresh its copy of the
			// marketplace, so its update would have read a stale catalogue.
			fmt.Fprintf(w, "%s%s %s: still %s\n", updateMargin, st.red("✗"), label, st.bold(wholeField(wf, s.From)))
			whyField := wholeField(wf, ran.Err)
			fmt.Fprintln(w, updateIndent+st.grey(whyField))
			updateSub(w, st, "to try again, run "+levelCommands(s))
		default:
			fmt.Fprintf(w, "%s%s %s: %s\n", updateMargin, st.amber("↑"), label, st.bold(wholeField(wf, s.From)))
			if uc.Hold != nil {
				updateSub(w, st, "waits for its plugin catalogue to name "+termsafe.Sanitize(s.To))
			} else if s.Command() != "" {
				lead := "to take " + termsafe.Sanitize(s.To) + ", run " + levelCommands(s)
				if s.Dir != "" {
					lead += " in " + termsafe.Sanitize(fsutil.DisplayPath(s.Dir))
				}
				updateSub(w, st, lead)
			} else {
				updateSub(w, st, termsafe.Sanitize(s.Words))
			}
		}
	}
	drawHold(w, st, wf, uc.Hold)
	for _, g := range uc.Gaps {
		fmt.Fprintf(w, "%s%s A second plugin copy\n", updateMargin, st.amber("!"))
		where := ""
		if g.Dir != "" {
			where = " in " + termsafe.Sanitize(g.Dir)
		}
		updateSub(w, st, "abcd keeps one, at user scope; remove this one with `"+termsafe.Sanitize(g.Command)+"`"+where)
	}
}
