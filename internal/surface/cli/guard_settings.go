package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/settingsdir"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// settingsRel is the committed settings file the check judges.
const settingsRel = ".abcd/config.json"

// maxSettingsBytes caps either side of the comparison.
const maxSettingsBytes = 256 << 10

// fetchedAuto reports whether facilitator.mode is auto as origin's default
// branch holds it, fetched now (landing.ReadFetchedDefault): the reading a
// front door takes when the mode grants an act, as the merge gate does, since
// a ref this checkout holds is one an agent can move. A read that fails counts
// as human.
func fetchedAuto(root string) bool {
	d, err := landing.ReadFetchedDefault(root)
	return err == nil && d.Facilitator.Mode == landing.ModeAuto
}

// guardSettingsResult is the check's report: the default branch and the
// merge-base it compared with, which side it reports (the staged file, or the
// working tree's when nothing is staged) and every side it judged, the
// facilitator's mode, every change and whether an agent may commit it.
type guardSettingsResult struct {
	Branch   string               `json:"default_branch"`
	Base     string               `json:"base"`
	Judged   string               `json:"judged"`
	Sides    []string             `json:"sides_judged"`
	Auto     bool                 `json:"facilitator_auto"`
	Changes  []settingsdir.Change `json:"changes"`
	Stricter bool                 `json:"stricter"`
	Agent    bool                 `json:"agent_may_commit"`
}

// The two sides guard settings may judge.
const (
	judgedStaged  = "staged"
	judgedWorking = "working tree"
	// judgedHead is the copy the branch already committed, judged when it
	// differs from the base and from every copy about to be committed: a
	// loosening committed earlier, the working file then put back, is still
	// on the branch.
	judgedHead = "HEAD"
)

// newGuardSettingsCommand builds `abcd guard settings` (iss-2612111730242945,
// dcn-2612111730178396): it compares the .abcd/config.json about to be
// committed with the one the default branch held where this branch left it,
// and says whether an agent may commit the change. Under facilitator.mode auto
// it may when every change is stricter; otherwise, and for any change that
// loosens something, touches a choice or whose direction cannot be told, the
// change is the person's, exit 3. It advises: nothing at land runs it.
func newGuardSettingsCommand(asJSON *bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "settings",
		Long: "Say whether an agent may commit the change to this checkout's " + settingsRel + ".\n\n" +
			"It judges the staged file, or the working tree's when nothing is staged, against\n" +
			"the one the default branch held where this branch left it: the merge-base of\n" +
			"HEAD with origin's default branch, fetched now as the merge gate fetches it,\n" +
			"and it reads facilitator.mode there too. Origin that cannot be asked leaves\n" +
			"the change the person's. Under facilitator.mode auto an agent may commit a\n" +
			"change in which every change is stricter: a check turned on (outbound.forge,\n" +
			"outbound.hook, outbound.declare_mentions) or a load limit lowered (load.*). A\n" +
			"change that loosens anything, touches a choice (facilitator, oracle,\n" +
			"providers, keys, review, dogfood, trusted roots, github, repo, sessions) or\n" +
			"whose direction cannot be told is the person's, and so is every change while\n" +
			"the mode is not auto: exit 3 (guard/settings-person), naming each change and\n" +
			"why. No change, or one an agent may commit, exits 0. When the staged file and\n" +
			"the working tree's differ, it judges both, and HEAD's copy too where the\n" +
			"branch committed one that differs, and reports the less strict. It\n" +
			"changes no file, though the fetch moves origin's remote-tracking ref as any\n" +
			"fetch does. History is read as stored, never through a replace ref or a\n" +
			"graft, and a file past " + strconv.Itoa(maxSettingsBytes>>10) + " KiB or naming a key twice is the person's, as\n" +
			"is any change in a shallow checkout, whose cut history moves the base.\n\n" +
			"It advises an agent that asks; nothing at land runs it, so it does not\n" +
			"enforce.\n\n" +
			"A ruleset or a GitHub setting is outside what this command judges. Those,\n" +
			"and `abcd ahoy remote apply`, are the person's. One case differs. It takes a\n" +
			"grant from the person, written among the repository's own rules where\n" +
			"origin's default branch has them, and facilitator.mode at auto. A session\n" +
			"may then tighten those settings by hand; loosening them stays shut to it. It\n" +
			"reads the grant's own steps in full first. Nothing a third party has\n" +
			"written moves a setting. The default branch's log also shows who brought the\n" +
			"grant in, and a grant somebody else brought in, or one the log gives no\n" +
			"clear answer for, is treated as absent. The log cannot separate what the\n" +
			"person did from what an agent did, because an agent's commits and landings\n" +
			"carry the person's name, so nothing here confirms the person. For that\n" +
			"reason a grant reaches no further than stricter changes that hinder no one.\n" +
			"The exception covers the repository's own\n" +
			"settings only, never an organisation's or an account's,\n" +
			"and a change whose direction is unclear, or one that could hinder the owner\n" +
			"in anything, hold up a landing or a security repair, stop a scan or a\n" +
			"vulnerability report, or that takes access from someone, stays the\n" +
			"person's. Writing or widening that grant is for the person alone. A session\n" +
			"may take from it or delete it, and an edit whose direction it cannot tell\n" +
			"counts as loosening.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd guard settings"
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root, err := gitutil.Toplevel(cwd)
			if err != nil {
				return fmt.Errorf("%s: not inside a git checkout", verb)
			}
			// A shallow checkout's .git/shallow cuts history where it names,
			// which moves the merge-base and is no replace ref or graft the
			// as-stored reads leave out; its base cannot be trusted.
			if err := gitutil.RequireFullHistory(root); err != nil {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+termsafe.Sanitize(scrubPaths(err))+
					"; in a shallow checkout the base cannot be told, so a settings change is the person's")
			}
			d, err := landing.ReadFetchedDefault(root)
			if err != nil {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+termsafe.Sanitize(scrubPaths(err))+
					"; without the default branch as origin holds it, a settings change is the person's")
			}
			ctx, cancel := context.WithTimeout(owedContext(cmd), decideReadTimeout)
			defer cancel()
			base, why := settingsBase(ctx, root, d)
			if why != "" {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+why+", so there is no base to judge the change against, and it is the person's")
			}
			person := func(what string, err error) error {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+what+": "+termsafe.Sanitize(scrubPaths(err))+
					"; a file whose change cannot be read whole is the person's")
			}
			before, err := committedSettings(ctx, root, base)
			if err != nil {
				return person(settingsRel+" at the base", err)
			}
			sides, err := pendingSettings(ctx, root)
			if err != nil {
				return person(settingsRel+" about to be committed", err)
			}
			head, err := committedSettings(ctx, root, "HEAD")
			if err != nil {
				return person(settingsRel+" at HEAD", err)
			}
			if !bytes.Equal(head, before) && !slices.ContainsFunc(sides, func(p pendingSide) bool { return bytes.Equal(p.data, head) }) {
				sides = append(sides, pendingSide{judgedHead, head})
			}
			res := guardSettingsResult{Branch: d.Branch, Base: base, Auto: d.Facilitator.Mode == landing.ModeAuto}
			rank := 3
			for _, side := range sides {
				cmp, err := settingsdir.Compare(before, side.data)
				if err != nil {
					return person("the "+side.name+" "+settingsRel, err)
				}
				res.Sides = append(res.Sides, side.name)
				if r := strictness(cmp); r < rank {
					rank, res.Judged, res.Changes, res.Stricter = r, side.name, cmp.Changes, cmp.Stricter
				}
			}
			res.Agent = len(res.Changes) == 0 || (res.Auto && res.Stricter)
			if err := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderGuardSettings(w, res) }); err != nil {
				return err
			}
			if !res.Agent {
				why := "the technical facilitator is not on auto, so a settings change is the person's"
				if res.Auto {
					why = "a change loosens something, touches a choice, or its direction cannot be told, so it is the person's"
				}
				return refused(3, refusal.GuardSettingsPerson, verb+": "+why+" (the changes are listed above)")
			}
			return nil
		},
	}
	return cmd
}

// storedGit runs one git question for the check, reading history as stored
// (no replace ref, graft or commit-graph stands in for an object) and
// refusing an answer past maxBytes rather than cutting it short.
func storedGit(ctx context.Context, root string, maxBytes int, args ...string) (string, error) {
	out, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxBytes, args...)
	return string(out), err
}

// settingsBase is the merge-base of HEAD with the fetched tip, or why there
// is none: an unborn HEAD, no shared history, git not answering in time, or
// another failure, each named.
func settingsBase(ctx context.Context, root string, d landing.FetchedDefault) (string, string) {
	branch := termsafe.Sanitize(d.Branch)
	late := func(err error) bool {
		return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
	}
	if _, err := storedGit(ctx, root, 4096, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		if late(err) {
			return "", "git did not answer in time when asked for HEAD"
		}
		return "", "HEAD names no commit yet (an unborn branch)"
	}
	out, err := storedGit(ctx, root, 4096, "merge-base", "HEAD", d.Tip)
	base := strings.TrimSpace(out)
	switch {
	case late(err):
		return "", "git did not answer in time when asked where this branch left origin's " + branch
	case err != nil && gitutil.ExitCode(err) == 1 && base == "":
		return "", "this branch shares no commit with origin's " + branch
	case err != nil:
		return "", "git could not find where this branch left origin's " + branch + " (" + termsafe.Sanitize(scrubPaths(err)) + ")"
	case !gitutil.IsFullSHA(base):
		return "", "git named no commit where this branch left origin's " + branch
	}
	return base, ""
}

// strictness ranks a comparison for choosing the less strict of two sides:
// one with a change that is not stricter (0), then one whose every change is
// stricter (1), then no change (2).
func strictness(cmp settingsdir.Result) int {
	switch {
	case !cmp.Stricter:
		return 0
	case len(cmp.Changes) > 0:
		return 1
	}
	return 2
}

// committedSettings is .abcd/config.json as commit holds it, nil where it
// holds none, read as stored and whole.
func committedSettings(ctx context.Context, root, commit string) ([]byte, error) {
	listed, err := storedGit(ctx, root, 4096, "ls-tree", "--name-only", commit, "--", settingsRel)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(listed) == "" {
		return nil, nil
	}
	out, err := storedGit(ctx, root, maxSettingsBytes, "cat-file", "blob", commit+":"+settingsRel)
	if err != nil {
		return nil, err
	}
	return []byte(out), nil
}

// pendingSide is one copy of .abcd/config.json that could be committed, and
// where it was read.
type pendingSide struct {
	name string
	data []byte
}

// pendingSettings is every .abcd/config.json about to be committed: the
// working tree's when the index holds no change to it; otherwise the staged
// blob (nil when the change removes it), and the working tree's too when it
// differs from the staged one, since a commit of every change takes it. Each
// is read whole: an answer past maxSettingsBytes is an error.
func pendingSettings(ctx context.Context, root string) ([]pendingSide, error) {
	working, err := fsutil.ReadGuarded(filepath.Join(root, filepath.FromSlash(settingsRel)), maxSettingsBytes)
	if errors.Is(err, fs.ErrNotExist) {
		working, err = nil, nil
	}
	if err != nil {
		return nil, err
	}
	staged, err := storedGit(ctx, root, 4096, "diff", "--cached", "--name-only", "--no-renames", "--no-ext-diff", "--", settingsRel)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(staged) == "" {
		return []pendingSide{{judgedWorking, working}}, nil
	}
	listed, err := storedGit(ctx, root, 4096, "ls-files", "--stage", "--", settingsRel)
	if err != nil {
		return nil, err
	}
	var blob []byte
	if strings.TrimSpace(listed) != "" {
		out, err := storedGit(ctx, root, maxSettingsBytes, "cat-file", "blob", ":"+settingsRel)
		if err != nil {
			return nil, err
		}
		blob = []byte(out)
	}
	sides := []pendingSide{{judgedStaged, blob}}
	if !bytes.Equal(blob, working) {
		sides = append(sides, pendingSide{judgedWorking, working})
	}
	return sides, nil
}

// renderGuardSettings is the plain report, one change a line.
func renderGuardSettings(w io.Writer, res guardSettingsResult) {
	mode := "not on auto"
	if res.Auto {
		mode = "on auto"
	}
	wf := summaryFrame(w, false)
	base := res.Base
	if len(base) > 12 {
		base = base[:12]
	}
	fmt.Fprintf(w, "abcd guard settings — %s (%s) against where this branch left origin's %s (%s), the technical facilitator %s\n",
		settingsRel, res.Judged, wholeField(wf, res.Branch), base, mode)
	if len(res.Sides) > 1 {
		fmt.Fprintf(w, "  the copies differ (%s): each judged, the less strict (%s) shown\n", strings.Join(res.Sides, ", "), res.Judged)
	}
	if len(res.Changes) == 0 {
		fmt.Fprintln(w, "  no change")
	}
	for _, c := range res.Changes {
		line := fmt.Sprintf("  %s: %s -> %s, %s", c.Key, orNone(c.Before), orNone(c.After), c.Direction)
		if c.Why != "" {
			line += " (" + c.Why + ")"
		}
		fmt.Fprintln(w, "  "+wholeField(wf, strings.TrimPrefix(line, "  ")))
	}
	if res.Agent {
		fmt.Fprintln(w, "an agent may commit it")
	} else {
		fmt.Fprintln(w, "it is the person's")
	}
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}
