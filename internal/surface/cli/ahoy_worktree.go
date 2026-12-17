package cli

// ahoy_worktree.go is the worktree store's front door (itd-2609091014076309,
// spc-2609301811532881): `add` makes a worktree in the repository's lane,
// bare `abcd ahoy worktree` and `list` render the repository's worktrees and
// its lane, `list --all` every lane on the machine, and `prune` reclaims the
// lane's merged, clean worktrees and lists its quiet ones, reclaiming a quiet
// one only when --yes names it. The core judges each row and masks every string in it, since a
// branch, a lock reason and a path are another checkout's bytes; this door
// lays the rows out and maps a refusal or a fault to exit 2.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// worktreeForge is the forge client the worktree verbs ask, once a run, for
// the merged judgement: the repository's own bounded `gh`. A test replaces it.
var worktreeForge worktree.GH = landing.GH

// worktreeNow is prune's clock: the quiet window is measured back from it,
// and the notes archive is stamped with it. A test moves it on.
var worktreeNow = time.Now

// worktreeTrimCache is the trim of the Go build cache prune and trim-cache run,
// holding the go it asks outside each checkout it is handed as well. TestMain
// stands in for it across this package's tests, so none trims the machine's own
// cache.
var worktreeTrimCache = worktree.TrimGoCache

// pruneTrimCache is the trim prune runs, from the checkout it prunes.
func pruneTrimCache(dryRun bool, now time.Time) worktree.CacheTrim {
	return worktreeTrimCache(nil, dryRun, now)
}

// worktreeAddTimeout bounds add's `git worktree add`: gitutil.CheckoutBound,
// the bound the build loop's lane checkout has, since a checkout's time scales
// with the tree and a Git LFS download. A var so a test can shorten it.
var worktreeAddTimeout = gitutil.CheckoutBound

// worktreeGit is the git `add` hands the store for `git worktree add`, which
// checks a working tree out as the build loop's lanes do:
// gitutil.WorkingTreeCommitCommand, so the content filters in the person's
// global config apply (iss-2610111729375108) and the repository's
// post-checkout hook, its signing and its signature checks run as on the
// person's own `git worktree add` (iss-2610111729399920). Since those
// programs run, it is bounded, and a hook that waits is stopped with git, so
// git removes its lock files. The add's reads, whose answers abcd parses,
// stay isolated in the core.
var worktreeGit worktree.GitRunner = func(dir string, args ...string) (string, error) {
	out, err := gitutil.RunCommitCommandBounded(dir, worktreeAddTimeout, gitutil.ErrCheckoutStalled, args...)
	return strings.TrimSpace(out), err
}

// worktreeFault is a refusal or a fault of a worktree verb: exit 2, its text
// home-redacted and masked.
func worktreeFault(verb string, err error) error {
	return &exitError{Code: 2, Msg: "abcd ahoy worktree " + verb + ": " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
}

// worktreeCheckout is the checkout the caller stands in.
func worktreeCheckout() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return gitutil.Toplevel(cwd)
}

// newAhoyWorktreeCommand builds `ahoy worktree [list [--all]]`.
func newAhoyWorktreeCommand(asJSON *bool) *cobra.Command {
	list := func(cmd *cobra.Command, all bool) error {
		if all {
			labels, note := registryLabels()
			got, err := worktree.ListAll(worktree.AllOptions{Labels: labels, Here: hereOrNone(), Forge: worktreeForge})
			if err != nil {
				return worktreeFault("list", err)
			}
			got.ForgeNote = joinNote(note, got.ForgeNote)
			return render(cmd.OutOrStdout(), *asJSON, got, func(w io.Writer) { renderAllLanes(w, got) })
		}
		root, err := worktreeCheckout()
		if err != nil {
			return worktreeFault("list", err)
		}
		got, err := worktree.List(root, worktree.ListOptions{Forge: worktreeForge})
		if err != nil {
			return worktreeFault("list", err)
		}
		return render(cmd.OutOrStdout(), *asJSON, got, func(w io.Writer) {
			f := summaryFrame(w, false)
			fmt.Fprintf(w, "lane %s\n", wholeField(f, got.Lane))
			renderWorktreeRows(w, got.Worktrees)
			if got.ForgeNote != "" {
				fmt.Fprintf(w, "note: %s\n", wholeField(f, got.ForgeNote))
			}
		})
	}
	cmd := &cobra.Command{
		Use:   "worktree",
		Short: "List the worktrees of this repository and its lane in the worktree store",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return list(cmd, false) },
	}
	var all bool
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List the worktrees of this repository and its lane, or with --all every lane",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return list(cmd, all) },
	}
	listCmd.Flags().BoolVar(&all, "all", false, "walk every lane in the worktree store on this machine")
	cmd.AddCommand(newAhoyWorktreeAddCommand(asJSON))
	cmd.AddCommand(listCmd)
	cmd.AddCommand(newAhoyWorktreePruneCommand(asJSON))
	cmd.AddCommand(newAhoyWorktreeTrimCacheCommand(asJSON))
	return cmd
}

// worktreeAdded is what `add` reports: the worktree's name, its branch and the
// path to work in, home-redacted.
type worktreeAdded struct {
	Name   string `json:"name"`
	Branch string `json:"branch"`
	Path   string `json:"path"`
}

// newAhoyWorktreeAddCommand builds `ahoy worktree add <name> [--branch
// <existing>]`. Without --branch it makes a new branch named <name>, cut from
// the default branch as the build loop's lanes are; with it, it checks that
// existing local branch out and makes none. It prints the path alone, so a
// caller can work in it at once, and exits 2 on any refusal or fault.
func newAhoyWorktreeAddCommand(asJSON *bool) *cobra.Command {
	var branch string
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a worktree in this repository's lane of the worktree store",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := worktreeCheckout()
			if err != nil {
				return worktreeFault("add", err)
			}
			name := args[0]
			opts := worktree.AddOptions{Name: name, Git: worktreeGit}
			if cmd.Flags().Changed("branch") {
				opts.Branch, opts.Existing = branch, true
			} else {
				if err := branchTaken(root, name); err != nil {
					return worktreeFault("add", err)
				}
				// No default branch, or none git can name, is no base: the
				// core refuses that, after the repository's own refusals.
				if def := gitutil.DefaultRef(root); def != "" {
					opts.Base, _ = gitutil.Run(root, "rev-parse", "--verify", "--quiet", def+"^{commit}", "--")
				}
			}
			got, err := worktree.Add(root, opts)
			// A refusal that comes with the worktree standing (its checkout
			// hook failed) made the branch too, so it is recorded as well.
			if got.Branch != "" {
				recordAddedBranch(cmd.ErrOrStderr(), root, got.Branch, !opts.Existing)
			}
			if err != nil {
				return worktreeFault("add", err)
			}
			out := worktreeAdded{
				Name:   termsafe.Sanitize(name),
				Branch: termsafe.Sanitize(got.Branch),
				Path:   termsafe.Sanitize(fsutil.RedactHome(got.Path)),
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) { fmt.Fprintln(w, out.Path) })
		},
	}
	cmd.Flags().StringVar(&branch, "branch", "", "check out this existing local branch instead of making a new one")
	return cmd
}

// recordAddedBranch records the branch `add` made or checked out in the away
// mode's created-branch list (autonomy.RecordAdded, iss-2611211734561033),
// under the session copy's key (awayCopyRoot) and with the host session the
// environment names, as the checklist verb reads it: the guard's recorder
// reads only git command lines and never sees this verb's branch, so the stop
// check would tell the session that made it that nothing is owed. It refuses
// nothing: a store it cannot write leaves one line on w, and the worktree
// stands.
func recordAddedBranch(w io.Writer, root, branch string, made bool) {
	session := os.Getenv(hostSessionIDEnv)
	if !autonomy.ValidSessionID(session) {
		session = ""
	}
	cwd, err := os.Getwd()
	if err != nil {
		cwd = root
	}
	copyRoot, ok := awayCopyRoot(cwd, session)
	if !ok {
		return
	}
	if err := autonomy.RecordAdded(copyRoot, branch, made, autonomy.Options{SessionID: session}); err != nil {
		diagnosticLine(w, "abcd ahoy worktree add: the branch %s was not recorded for the away mode (%s); the worktree stands",
			termsafe.Sanitize(branch), scrubPaths(err))
	}
}

// branchTaken refuses a new branch whose name a local branch already holds,
// naming the flag that checks it out. The core refuses the same case without
// knowing this door's flags, and refuses a taken path in the lane first, so
// this answers only for a valid name whose place in the lane is free.
func branchTaken(root, name string) error {
	if !worktree.ValidName(name) {
		return nil
	}
	if _, err := gitutil.Run(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+name, "--"); err != nil {
		return nil
	}
	lane, err := worktree.LaneFor(root)
	if err != nil {
		return nil
	}
	if _, err := os.Lstat(lane.Path(name)); err == nil {
		return nil
	}
	return fmt.Errorf("a branch named %s already exists; check it out with `--branch %s`", name, name)
}

// newAhoyWorktreePruneCommand builds `ahoy worktree prune [--dry-run] [--yes
// <name>]…`. It lists each quiet candidate with its dossier, and reclaims one
// only when --yes names it. It exits 0 when it reclaimed a worktree, 1 when
// the run completed and reclaimed nothing, and 2 on a refusal or a fault, a
// quiet window the configuration refuses and a --yes name the lane does not
// hold among them (decision 8); a dry run answers the code the real run
// would. When it removed a worktree it also trims the Go build cache and says
// what went (worktree.TrimGoCache); what the trim finds never changes the code.
func newAhoyWorktreePruneCommand(asJSON *bool) *cobra.Command {
	var dryRun bool
	var yes []string
	cmd := &cobra.Command{
		Use:   "prune",
		Short: "Reclaim the merged, clean worktrees of this repository's lane, archiving their notes first",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return worktreeFault("prune", err)
			}
			root, err := gitutil.Toplevel(cwd)
			if err != nil {
				return worktreeFault("prune", err)
			}
			roots, notes := layered.RootsFor(root)
			for _, n := range notes {
				fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
			}
			days, err := worktree.QuietDays(roots)
			if err != nil {
				return worktreeFault("prune", err)
			}
			// The dry run first, whichever the call (iss-2611281623098395): a
			// real prune plans through it, without walking the Go cache, and
			// stands on the receipt its own --dry-run left over the same
			// worktrees, judged the same way.
			opts := worktree.PruneOptions{
				DryRun: true, Forge: worktreeForge, Held: loop.HeldWorktrees, Cwd: cwd, Now: worktreeNow,
				QuietDays: days, Yes: yes,
			}
			if dryRun {
				opts.TrimCache = pruneTrimCache
			}
			got, err := worktree.Prune(root, opts)
			if err != nil {
				return worktreeFault("prune", err)
			}
			gate, err := newItemsPreviewGate(cmd, args, root, pruneItems(got))
			if err != nil {
				return worktreeFault("prune", err)
			}
			var doc any = got
			text := func(w io.Writer) { renderPruned(w, got) }
			if dryRun {
				r, err := gate.record()
				if err != nil {
					return err
				}
				doc = withMember{v: got, key: "real_run", val: gate.realRun(r)}
				text = func(w io.Writer) { renderPruned(w, got); previewAdmits(w, gate, r) }
			} else {
				if err := gate.admit(); err != nil {
					return err
				}
				// The prune judges again as it acts; it reclaims a worktree
				// only when its row is the one the admitted dry run showed, and
				// keeps any other, naming that dry run.
				opts.Admitted = map[string]string{}
				for _, r := range got.Rows {
					if r.Outcome == worktree.OutcomeWouldReclaim {
						opts.Admitted[r.Name] = r.Digest()
					}
				}
				opts.DryRun, opts.TrimCache = false, pruneTrimCache
				if got, err = worktree.Prune(root, opts); err != nil {
					return worktreeFault("prune", err)
				}
				doc = got
			}
			if err := render(cmd.OutOrStdout(), *asJSON, doc, text); err != nil {
				return err
			}
			if got.Reclaimed() == 0 {
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "archive, remove and trim nothing; report what a real run would, which the real run needs from within the last "+receipt.BoundText)
	cmd.Flags().StringArrayVar(&yes, "yes", nil, "reclaim this quiet candidate too (repeatable); a name not in the lane refuses the run")
	return cmd
}

// pruneItems is what a prune's dry run keys its receipt on: each worktree it
// would reclaim, by name, with its branch, place, notes and the ignored paths
// that go with it, so a worktree that joins or leaves the reclaimed set, or
// changes branch or notes, between the dry run and the prune refuses the
// prune as mismatched. The kept rows are not keyed: the prune keeps them
// whatever they hold.
func pruneItems(p worktree.Pruned) map[string]string {
	items := map[string]string{}
	for _, r := range p.Rows {
		if r.Outcome == worktree.OutcomeWouldReclaim {
			items["worktree "+r.Name] = r.Digest()
		}
	}
	return items
}

// renderPruned lays out one line a worktree: its outcome, then why it was
// kept or where its notes went.
func renderPruned(w io.Writer, got worktree.Pruned) {
	head := "lane " + got.Lane
	if got.DryRun {
		head += " (dry run: nothing archived or removed)"
	}
	fmt.Fprintln(w, head)
	if len(got.Rows) == 0 {
		fmt.Fprintln(w, "  (no worktrees)")
	}
	for _, r := range got.Rows {
		line := "  " + r.Outcome + "  " + r.Name + "  " + r.Path
		switch {
		case r.Reason != "":
			line += "; " + r.Reason
		case r.Archive != "":
			line += "; notes (" + r.Notes + ") archived to " + r.Archive
		case r.Notes != "":
			line += "; notes: " + r.Notes
		}
		if r.Ignored != nil {
			line += "; " + ignoredGoingLine(*r.Ignored, r.Outcome == worktree.OutcomeReclaimed)
		}
		fmt.Fprintln(w, line)
		if r.Dossier != nil {
			renderDossier(w, *r.Dossier)
		}
	}
	if got.ForgeNote != "" {
		fmt.Fprintf(w, "note: %s\n", got.ForgeNote)
	}
	if got.CacheTrim != nil {
		fmt.Fprintln(w, cacheTrimLine(*got.CacheTrim, got.DryRun))
	}
}

// newAhoyWorktreeTrimCacheCommand builds `ahoy worktree trim-cache [--dry-run]`:
// the same trim prune runs, with no worktree to remove first. It is what a lane's
// start runs detached (kickCacheTrim), so a real run saves its answer for the next
// lane to read. It exits 0 when the cache was walked with nothing refused, a cache
// left over its limit by what it must keep among them, and 1 when it was skipped
// or an entry could not be read or removed.
func newAhoyWorktreeTrimCacheCommand(asJSON *bool) *cobra.Command {
	var dryRun bool
	var held []string
	cmd := &cobra.Command{
		Use:   "trim-cache",
		Short: "Keep the Go build cache under its limit, oldest entries first",
		Long: "Delete the oldest entries of the Go build cache until the rest fit its limit, keeping\n" +
			"every entry used in the last 3 hours whatever the limit; if those alone exceed it,\n" +
			"they stay and the line says so. The limit is `" + worktree.CacheLimitKey + "` in\n" +
			"`" + abcdhome.Display("config.json") + "`, a whole number of GiB, 100 by default, and is never read from a\n" +
			"repository; a value it cannot use, a file it cannot read, or a key under `load`\n" +
			"that nothing reads (a misspelt one among them) deletes nothing.\n\n" +
			"It acts only on the directory `go env GOCACHE` reports, and only when that is a real\n" +
			"directory this account owns, has a Go build cache's shape and is not the home or above\n" +
			"it, and there only on the entries Go's own layout defines. A build running beside it\n" +
			"finds a miss and rebuilds, and an entry a build used since the walk stays, since each\n" +
			"one is read again just before it goes; a build that looks one up in the instant\n" +
			"between that read and the unlink can still fail to open it, and a rerun rebuilds it.\n" +
			"Judge it by the cache's size: a local snapshot can hold\n" +
			"what it deleted, so free disk can lag.\n\n" +
			"The build loop runs this detached when it makes a lane, at most once an hour\n" +
			"(`" + abcdhome.Display("go-cache-trim.json") + "`), and the next lane says on stderr what it could not do.\n" +
			"A dry run deletes nothing and records nothing. Exits 0 when the cache was walked and\n" +
			"nothing refused, 1 when it was skipped or an entry could not be read or removed.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// A relative checkout would hold nothing (tools.LookPath takes only
			// an absolute one), so it is refused rather than dropped.
			for _, h := range held {
				if !filepath.IsAbs(h) {
					return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy worktree trim-cache: --"+laneCheckoutFlag+" takes an absolute path (nothing trimmed)")
				}
			}
			started := worktreeNow()
			got := worktreeTrimCache(held, dryRun, started)
			if !dryRun {
				home, err := abcdhome.MachineHome()
				if err == nil {
					err = worktree.SaveCacheTrim(home, started, got)
				}
				if err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "abcd: the Go build cache's trim could not be recorded: %s\n", shownCacheTrimText(err.Error()))
				}
			}
			if err := render(cmd.OutOrStdout(), *asJSON, got, func(w io.Writer) { fmt.Fprintln(w, cacheTrimLine(got, dryRun)) }); err != nil {
				return err
			}
			if got.Skipped != "" || got.Failed > 0 {
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "delete nothing; report what a real run would")
	cmd.Flags().StringArrayVar(&held, laneCheckoutFlag, nil, "a lane's own, passed when its start runs this detached: the checkout the lane was opened from and the lane's worktree, once each, whose working trees no go is asked from")
	if err := cmd.Flags().MarkHidden(laneCheckoutFlag); err != nil {
		panic(err)
	}
	return cmd
}

// cacheTrimLine is the one line saying what the Go build cache's trim did, or
// would do under a dry run, or why it was skipped.
func cacheTrimLine(t worktree.CacheTrim, dryRun bool) string {
	if t.Skipped != "" {
		return "go build cache not trimmed: " + t.Skipped
	}
	entries := fmt.Sprintf("%d entries", t.EntriesRemoved)
	if t.EntriesRemoved == 1 {
		entries = "1 entry"
	}
	freed, left, limit := cacheSizeText(t.BytesFreed), cacheSizeText(t.LeftBytes), cacheSizeText(t.LimitBytes)
	line := fmt.Sprintf("go build cache %s: removed %s, %s freed, %s left of a limit of %s", t.Path, entries, freed, left, limit)
	if dryRun {
		line = fmt.Sprintf("go build cache %s: would remove %s, freeing %s, leaving %s of a limit of %s", t.Path, entries, freed, left, limit)
	}
	if t.OverLimit {
		line += fmt.Sprintf("; still over the limit, since entries used in the last %d hours stay", t.KeepHours)
	}
	if t.Failed > 0 {
		line += fmt.Sprintf("; %d could not be read or removed", t.Failed)
	}
	return line
}

// cacheSizeText renders a size in GiB, as the limit is set, or small ones as they
// are.
func cacheSizeText(n uint64) string {
	if n < 1<<30 {
		return humanBytes(int(n))
	}
	return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
}

// shownCacheTrimText is text bound for the terminal: home-redacted and masked.
func shownCacheTrimText(s string) string { return termsafe.Sanitize(fsutil.RedactHome(s)) }

// ignoredGoingLine is what a prune row says of the ignored files outside the
// local tier that a removal took (gone) or takes with it, unarchived: how
// many and the first of them, or that they could not be listed and why. The
// fields are masked already (worktree.IgnoredState).
func ignoredGoingLine(s worktree.IgnoredState, gone bool) string {
	verb := "go"
	if gone {
		verb = "went"
	}
	if s.Unread {
		line := "its ignored files could not be listed"
		if s.Why != "" {
			line += " (" + s.Why + ")"
		}
		return line + ", and any " + verb + " with it, unarchived"
	}
	line := fmt.Sprintf("%d ignored path(s) outside its local tier %s with it, unarchived: %s", s.Count, verb, strings.Join(s.Paths, ", "))
	if more := s.Count - len(s.Paths); more > 0 {
		line += fmt.Sprintf(" and %d more", more)
	}
	return line
}

// renderDossier lays out a quiet candidate's dossier under its row, in the
// spec's order: dirty state first, so uncommitted work is the first thing
// read.
func renderDossier(w io.Writer, d worktree.Dossier) {
	dirty := "none (the tree is clean)"
	if n := d.Dirty.Modified + d.Dirty.Untracked; n > 0 {
		dirty = fmt.Sprintf("%d modified, %d untracked: %s", d.Dirty.Modified, d.Dirty.Untracked, strings.Join(d.Dirty.Paths, ", "))
		if more := n - len(d.Dirty.Paths); more > 0 {
			dirty += fmt.Sprintf(" and %d more", more)
		}
	}
	fmt.Fprintf(w, "      dirty: %s\n", dirty)
	if d.Ignored.Unread {
		fmt.Fprintf(w, "      ignored: could not be listed; any go with it, unarchived\n")
	} else if n := d.Ignored.Count; n > 0 {
		line := fmt.Sprintf("%d removed with it, unarchived: %s", n, strings.Join(d.Ignored.Paths, ", "))
		if more := n - len(d.Ignored.Paths); more > 0 {
			line += fmt.Sprintf(" and %d more", more)
		}
		fmt.Fprintf(w, "      ignored: %s\n", line)
	}
	fmt.Fprintf(w, "      commits: %d not on the default branch\n", d.Commits)
	for _, s := range d.Subjects {
		fmt.Fprintf(w, "        %s\n", s)
	}
	if more := d.Commits - len(d.Subjects); more > 0 {
		fmt.Fprintf(w, "        and %d more\n", more)
	}
	if d.Diff != "" {
		fmt.Fprintf(w, "      diff: %s\n", d.Diff)
	}
	if len(d.Records) > 0 {
		fmt.Fprintf(w, "      records: %s\n", strings.Join(d.Records, ", "))
	}
	fmt.Fprintf(w, "      last activity: %s\n", d.LastActivity)
	fmt.Fprintf(w, "      next: %s\n", d.Recommendation)
}

// registryUnreadNote is the one line `list --all` adds when the registry
// exists but could not be read or was refused. It names no path, since the
// reason may be a link the person did not lay.
const registryUnreadNote = "the repository registry could not be read, so every lane is shown under its root commit"

// registryLabels is the registry's name for each registered root commit, the
// label `list --all` shows a lane under (itd-2609091014076309's criterion 7),
// and the note to show when the registry could not be read. The labels only
// name rows, so a registry that is absent, cannot be read or is refused passes
// none and every lane stays under its root commit; its error never fails the
// listing. An absent registry is the ordinary state of a machine with no
// registered repository and gets no note. The registry's path label is passed
// through but never read: each worktree's own .git file says which checkout
// it belongs to.
func registryLabels() (map[string]worktree.Label, string) {
	reg, err := ahoy.RegistryLabels()
	if err != nil {
		return nil, registryUnreadNote
	}
	out := make(map[string]worktree.Label, len(reg))
	for sha, l := range reg {
		out[sha] = worktree.Label{Name: l.Name, Path: l.Path}
	}
	return out, ""
}

// joinNote adds note to the listing's note line, ahead of any forge note, so
// the text form still says both on one line.
func joinNote(note, existing string) string {
	switch {
	case note == "":
		return existing
	case existing == "":
		return note
	}
	return note + "; " + existing
}

// hereOrNone is the checkout the caller stands in, or "" outside one: --all
// reads the whole store from anywhere.
func hereOrNone() string {
	root, err := worktreeCheckout()
	if err != nil {
		return ""
	}
	return root
}

// renderWorktreeRows lays out one line a row: a judged row's state columns,
// or the reason it is not judged, then git's lock and prune reasons.
func renderWorktreeRows(w io.Writer, rows []worktree.Row) {
	f := summaryFrame(w, false)
	if len(rows) == 0 {
		fmt.Fprintln(w, "  (no worktrees)")
	}
	for _, r := range rows {
		branch := "-"
		if r.Branch != "" {
			branch = wholeField(f, r.Branch)
		}
		cols := []string{wholeField(f, r.Name), branch}
		if r.Reason == "" {
			merged := wholeField(f, r.Merged)
			if r.JudgedBy != "" {
				merged += " (" + wholeField(f, r.JudgedBy) + ")"
			}
			cols = append(cols, wholeField(f, r.State), merged)
		}
		cols = append(cols, wholeField(f, r.Where), wholeField(f, r.Path))
		line := "  " + strings.Join(cols, "  ")
		if r.Reason != "" {
			line += "; " + wholeField(f, r.Reason)
		}
		if r.Locked {
			line += "  locked"
			if r.LockReason != "" {
				line += ": " + wholeField(f, r.LockReason)
			}
		}
		if r.Prunable && r.PrunableReason != "" {
			line += "  prunable: " + wholeField(f, r.PrunableReason)
		}
		fmt.Fprintln(w, line)
	}
}

// renderAllLanes lays out --all: each lane under its label, its reason when
// it is not read, and its rows.
func renderAllLanes(w io.Writer, got worktree.AllListing) {
	f := summaryFrame(w, false)
	fmt.Fprintf(w, "store %s\n", wholeField(f, got.Store))
	if len(got.Lanes) == 0 {
		fmt.Fprintln(w, "  (no lanes)")
	}
	for _, l := range got.Lanes {
		head := wholeField(f, l.Label)
		if l.Label != l.Key {
			head += " (" + wholeField(f, l.Key) + ")"
		}
		if l.Reason != "" {
			fmt.Fprintf(w, "%s: %s\n", head, wholeField(f, l.Reason))
		} else {
			fmt.Fprintln(w, head)
		}
		if len(l.Worktrees) > 0 {
			renderWorktreeRows(w, l.Worktrees)
		}
	}
	if got.ForgeNote != "" {
		fmt.Fprintf(w, "note: %s\n", wholeField(f, got.ForgeNote))
	}
}
