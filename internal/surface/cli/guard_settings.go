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

// guardSettingsResult is the check's report: the base it compared with, the
// facilitator's mode, every change and whether an agent may commit it.
type guardSettingsResult struct {
	Base     string               `json:"base"`
	Auto     bool                 `json:"facilitator_auto"`
	Changes  []settingsdir.Change `json:"changes"`
	Stricter bool                 `json:"stricter"`
	Agent    bool                 `json:"agent_may_commit"`
}

// newGuardSettingsCommand builds `abcd guard settings` (iss-2612111730242945,
// dcn-2612111730178396): it compares the working tree's .abcd/config.json with
// the one the base commit holds and says whether an agent may commit the
// change. Under facilitator.mode auto it may when every change is stricter;
// otherwise, and for any change that loosens something, touches a choice or
// whose direction cannot be told, the change is the person's, exit 3.
func newGuardSettingsCommand(asJSON *bool) *cobra.Command {
	var base string
	cmd := &cobra.Command{
		Use: "settings [--base <ref>]",
		Long: "Say whether an agent may commit the change to this checkout's " + settingsRel + ".\n\n" +
			"It compares the working tree's file with the one --base holds (by default\n" +
			"origin's default branch as this checkout last fetched it) key by key. Under\n" +
			"facilitator.mode auto an agent may commit a change in which every change is\n" +
			"stricter: a check turned on (outbound.forge, outbound.hook,\n" +
			"outbound.declare_mentions), a required reviewer added (review.reviewers), or a\n" +
			"limit lowered (load.*, consistency.max_request_bytes). A change that loosens\n" +
			"anything, touches a choice (facilitator, oracle, providers, keys, dogfood,\n" +
			"trusted roots, github, repo, sessions) or whose direction cannot be told is the\n" +
			"person's, and so is every change while the mode is not auto: exit 3\n" +
			"(guard/settings-person), naming each change and why. No change, or one an\n" +
			"agent may commit, exits 0. It writes nothing. Rulesets and GitHub's own\n" +
			"settings are not judged here: they stay the person's.",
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
			ctx, cancel := context.WithTimeout(owedContext(cmd), decideReadTimeout)
			defer cancel()
			ref := strings.TrimSpace(base)
			if ref == "" {
				ref = gitutil.DefaultRefContext(ctx, root)
			}
			if ref == "" || strings.HasPrefix(ref, "-") {
				return fmt.Errorf("%s: no base to compare with: name one with --base <ref>", verb)
			}
			before, err := committedSettings(ctx, root, ref)
			if err != nil {
				return fmt.Errorf("%s: %s", verb, scrubPaths(err))
			}
			after, err := fsutil.ReadGuarded(filepath.Join(root, filepath.FromSlash(settingsRel)), maxSettingsBytes)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("%s: %s cannot be read: %s", verb, settingsRel, scrubPaths(err))
			}
			cmp, err := settingsdir.Compare(before, after)
			if err != nil {
				return refused(3, refusal.GuardSettingsPerson, verb+": "+termsafe.Sanitize(err.Error())+": a file whose change cannot be read is the person's")
			}
			res := guardSettingsResult{Base: ref, Auto: decideFacilitatorAuto(ctx, root), Changes: cmp.Changes, Stricter: cmp.Stricter}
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
	cmd.Flags().StringVar(&base, "base", "", "the commit to compare with (default: origin's default branch as last fetched)")
	return cmd
}

// committedSettings is .abcd/config.json as ref holds it, nil where it holds
// none.
func committedSettings(ctx context.Context, root, ref string) ([]byte, error) {
	listed, err := gitutil.RunLimitedContext(ctx, root, 4096, "ls-tree", "--name-only", ref, "--", settingsRel)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read at %s: %w", settingsRel, ref, err)
	}
	if strings.TrimSpace(listed) == "" {
		return nil, nil
	}
	out, err := gitutil.RunLimitedContext(ctx, root, maxSettingsBytes, "show", ref+":"+settingsRel)
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read at %s: %w", settingsRel, ref, err)
	}
	return []byte(out), nil
}

// renderGuardSettings is the plain report, one change a line.
func renderGuardSettings(w io.Writer, res guardSettingsResult) {
	mode := "not on auto"
	if res.Auto {
		mode = "on auto"
	}
	wf := summaryFrame(w, false)
	fmt.Fprintf(w, "abcd guard settings — %s against %s, the technical facilitator %s\n", settingsRel, wholeField(wf, res.Base), mode)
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
