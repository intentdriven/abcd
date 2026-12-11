package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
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

// fetchedDefault reads origin's default branch as just fetched, with the
// facilitator's mode at its tip (landing.ReadFetchedDefault): the reading a
// front door takes when the mode grants an act, as the merge gate does, since
// a ref this checkout holds is one an agent can move. A variable so a test can
// stand in for origin.
var fetchedDefault = landing.ReadFetchedDefault

// fetchedAuto reports whether facilitator.mode is auto as origin's default
// branch holds it when fetched; a read that fails counts as human.
func fetchedAuto(root string) bool {
	d, err := fetchedDefault(root)
	return err == nil && d.Facilitator.Mode == landing.ModeAuto
}

// guardSettingsResult is the check's report: the default branch and the
// merge-base it compared with, which side it judged (the staged file, or the
// working tree's when nothing is staged), the facilitator's mode, every
// change and whether an agent may commit it.
type guardSettingsResult struct {
	Branch   string               `json:"default_branch"`
	Base     string               `json:"base"`
	Judged   string               `json:"judged"`
	Auto     bool                 `json:"facilitator_auto"`
	Changes  []settingsdir.Change `json:"changes"`
	Stricter bool                 `json:"stricter"`
	Agent    bool                 `json:"agent_may_commit"`
}

// The two sides guard settings may judge.
const (
	judgedStaged  = "staged"
	judgedWorking = "working tree"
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
			"why. No change, or one an agent may commit, exits 0. It writes nothing.\n\n" +
			"It advises an agent that asks; nothing at land runs it, so it does not\n" +
			"enforce. Rulesets and GitHub's own settings are not judged here: they stay\n" +
			"the person's.",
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
			d, err := fetchedDefault(root)
			if err != nil {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+termsafe.Sanitize(scrubPaths(err))+
					"; without the default branch as origin holds it, a settings change is the person's")
			}
			ctx, cancel := context.WithTimeout(owedContext(cmd), decideReadTimeout)
			defer cancel()
			base, err := gitutil.RunLimitedContext(ctx, root, 4096, "merge-base", "HEAD", d.Tip)
			base = strings.TrimSpace(base)
			if err != nil || !gitutil.IsFullSHA(base) {
				return refused(3, refusal.GuardSettingsPerson, verb+": this branch shares no commit with origin's "+
					termsafe.Sanitize(d.Branch)+", so there is no base to judge the change against, and it is the person's")
			}
			before, err := committedSettings(ctx, root, base)
			if err != nil {
				return fmt.Errorf("%s: %s", verb, scrubPaths(err))
			}
			after, judged, err := pendingSettings(ctx, root)
			if err != nil {
				return fmt.Errorf("%s: %s cannot be read: %s", verb, settingsRel, scrubPaths(err))
			}
			cmp, err := settingsdir.Compare(before, after)
			if err != nil {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+termsafe.Sanitize(err.Error())+": a file whose change cannot be read is the person's")
			}
			res := guardSettingsResult{Branch: d.Branch, Base: base, Judged: judged, Auto: d.Facilitator.Mode == landing.ModeAuto,
				Changes: cmp.Changes, Stricter: cmp.Stricter}
			res.Agent = len(cmp.Changes) == 0 || (res.Auto && cmp.Stricter)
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

// committedSettings is .abcd/config.json as commit holds it, nil where it
// holds none.
func committedSettings(ctx context.Context, root, commit string) ([]byte, error) {
	listed, err := gitutil.RunLimitedContext(ctx, root, 4096, "ls-tree", "--name-only", commit, "--", settingsRel)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read at %s: %w", settingsRel, commit, err)
	}
	if strings.TrimSpace(listed) == "" {
		return nil, nil
	}
	out, err := gitutil.RunLimitedContext(ctx, root, maxSettingsBytes, "show", commit+":"+settingsRel)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read at %s: %w", settingsRel, commit, err)
	}
	return []byte(out), nil
}

// pendingSettings is the .abcd/config.json about to be committed: the staged
// blob when the index holds a change to it (nil when the change removes it),
// otherwise the working tree's file (nil when there is none), with which side
// it read.
func pendingSettings(ctx context.Context, root string) ([]byte, string, error) {
	staged, err := gitutil.RunLimitedContext(ctx, root, 4096, "diff", "--cached", "--name-only", "--no-renames", "--", settingsRel)
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(staged) == "" {
		b, err := fsutil.ReadGuarded(filepath.Join(root, filepath.FromSlash(settingsRel)), maxSettingsBytes)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, judgedWorking, nil
		}
		return b, judgedWorking, err
	}
	listed, err := gitutil.RunLimitedContext(ctx, root, 4096, "ls-files", "--stage", "--", settingsRel)
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(listed) == "" {
		return nil, judgedStaged, nil
	}
	out, err := gitutil.RunLimitedContext(ctx, root, maxSettingsBytes, "show", ":"+settingsRel)
	if err != nil {
		return nil, "", err
	}
	return []byte(out), judgedStaged, nil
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
