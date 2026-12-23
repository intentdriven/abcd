package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// newUpdater is the seam through which `abcd update` reaches the network — a
// package var like newReleaseFetcher, so a test can prove the dispatch
// refuses BEFORE anything network-capable exists and that no other verb ever
// constructs it (the adr-38 seam extended to the update verb, spc-32 AC8).
var newUpdater = func() updater { return update.NewGitHubUpdater() }

// catalogueHold reads the host plugin catalogues abcd publishes to and says
// why a release is not offered yet, or nil when every one names it
// (iss-2612131157019899). A variable so tests stand in for the network.
var catalogueHold = update.CatalogueHold

// holdFor is the catalogue's hold on tag, with its remedy naming the next
// step for tgt's install shape, after done, what the run left undone ("" for
// a run that does nothing by its nature, as --check); nil when nothing holds.
// The way back by a named release is offered only to a shape abcd update
// swaps.
func holdFor(tag string, named bool, tgt ahoy.UpdateTarget, done string) *update.Hold {
	h := catalogueHold(tag, named)
	if h != nil {
		h.SetRemedy(update.NextStep(tgt), done, update.Plan(tgt) == nil)
	}
	return h
}

// levelHold is the hold over levelling the plugin copies by steps: read only
// when a step levels a copy from abcd's marketplace, by a host command or in
// words that send the person to the host's update, nil otherwise or when
// nothing holds.
func levelHold(steps []copies.Step, hold func() *update.Hold) *update.Hold {
	if hold == nil {
		return nil
	}
	for _, s := range steps {
		if s.PluginID == copies.MarketplaceID {
			return hold()
		}
	}
	return nil
}

// ahoyReleaseProvenance is the build-provenance check `ahoy install` hands
// core for promoting the plugin's cached release binary to the PATH copy
// (iss-2610120617515834): abcd update's own in-process check, so both verbs
// hold a release binary to one primitive. A variable only so tests can stand
// in for the network.
var ahoyReleaseProvenance ahoy.ProvenanceCheck = update.VerifyReleaseProvenance

// ahoyDownloadRelease is the checked fetch `ahoy install` makes on a yes to
// the question naming the abcd download (itd-2610240823055889): the release
// client is built only then, so a run that is not asked, or answers no,
// constructs nothing network-capable, and the bytes are held to the same
// checksums and build provenance abcd update holds a swap to. A variable so
// tests stand in for the network.
var ahoyDownloadRelease ahoy.DownloadRelease = func(tag string) (ahoy.DownloadedRelease, error) {
	r, err := update.NewGitHubUpdater().FetchVerified(tag, os.Stderr)
	if err != nil {
		return ahoy.DownloadedRelease{}, err
	}
	return ahoy.DownloadedRelease{Bytes: r.Bytes, SHA256: r.SHA256, Signer: r.Signer}, nil
}

// updater is what the verb asks of the release client: resolve a tag, compare
// the installed binary with it, then apply it. An interface so a test drives
// the swap path with no network, the way version.go's newReleaseFetcher hands
// back a vintage.ReleaseFetcher.
type updater interface {
	ResolveTag(requested string) (string, error)
	Check(target, tag string) (update.Report, bool, error)
	Apply(target, tag string, progress io.Writer) (update.Report, error)
}

func newUpdateCommand(asJSON *bool) *cobra.Command {
	var yes, check, verbose bool
	cmd := &cobra.Command{
		Use: "update [tag]",
		Long: "Fetches the named release (or resolves the latest, naming it before acting),\n" +
			"verifies the platform binary against the same release's checksums.txt and\n" +
			"against the SLSA build provenance the release workflow signed for it\n" +
			"(fetched from GitHub's attestations API and checked against the Sigstore\n" +
			"trusted root, pinned to intentdriven/abcd's release.yml on main and to\n" +
			"the commit the release tag names), and swaps the\n" +
			"PATH-installed copy atomically. A binary whose provenance cannot be\n" +
			"verified, offline included, is refused with the way to install it by hand;\n" +
			"nothing is swapped unverified. The verb is the only ask, but for a drive whose\n" +
			"yes named the check (abcd drain --drive): abcd otherwise never checks for or\n" +
			"applies updates on its own (adr-38). A drive runs from its own copy, so a\n" +
			"swap never stops one: after a swap the receipt names each drive still on the\n" +
			"version it replaced, with the command that starts it again. A plugin-root\n" +
			"binary, the dev shim, and package-manager installs are refused with the\n" +
			"command that owns them. The file being replaced must be provably abcd's:\n" +
			"the binary running the command, an install " + abcdhome.Display("path-entry") + " records, or\n" +
			"a digest a published release still names. Anything else is refused with a\n" +
			"remedy that reinstalls over it — never one that deletes it.\n\n" +
			"The release it installs or verifies is recorded as this machine's newest\n" +
			"(" + abcdhome.Display("release-mark") + "). A bare update whose latest release is older\n" +
			"than that is refused, since the newer one may have been withdrawn; naming\n" +
			"the older tag installs it and records it, which is the one way back.\n\n" +
			"A release is offered only once every host plugin catalogue abcd publishes\n" +
			"to, read from the release repository's default branch, names its plugin\n" +
			"archive and checksum; until then the run is held: it installs nothing,\n" +
			"says what it waits on, and exits 0. --check reports the same hold. A\n" +
			"named release older than the one installed, the way back, reads no\n" +
			"catalogue for the binary's swap and is never held. A bare run or --check\n" +
			"that reads the catalogue and finds it behind the latest release notes that\n" +
			"in " + abcdhome.Display("release-held") + ", and one that finds it is not removes\n" +
			"the note. For 24 hours after that reading, while the release held is the\n" +
			"newest installed or a later one and no plugin copy from abcd's marketplace\n" +
			"stands at it, a session's start, the board, ahoy and --version say the\n" +
			"copies behind wait for the catalogue, how long ago it was read and that\n" +
			"--check looks again, in place of giving this command as the step.\n\n" +
			"With --check it only asks: it fetches the latest release's tag once, says\n" +
			"whether this binary is behind and which command takes the update for this\n" +
			"install's shape, and swaps nothing.\n\n" +
			"A binary already at the release is reported up to date with no question;\n" +
			"at a terminal a bare update asks only when a swap would happen, naming\n" +
			"both versions. The plain receipt is one line and a grey line beneath;\n" +
			"--verbose adds the path, origin, digest and provenance signer, which\n" +
			"--json always carries.\n\n" +
			"With the binary at the release, each plugin copy the host recorded at an\n" +
			"older release is levelled by the host's own plugin update command for\n" +
			"that copy's scope, as the host's help shows it, run only on the person's\n" +
			"yes (asked at a terminal, or --yes), with the terminal attached and no yes\n" +
			"of abcd's own passed to the host; the host's record is then read again\n" +
			"and each copy drawn as it stands. Without a yes the command is printed.\n" +
			"For a copy from abcd's marketplace the host's own marketplace update runs\n" +
			"first, once, so the host reads the catalogue as it stands; if it fails,\n" +
			"that copy is left as it is and the receipt says why. Before a copy from\n" +
			"abcd's marketplace is levelled, by a host command or in words, for a binary\n" +
			"already at the release or for a named release, the plugin catalogue is\n" +
			"read: while it does not name the release, no host command runs and the\n" +
			"hold is drawn instead. The host's plugin update installs only the release\n" +
			"the catalogue names, so for a way back, or a named release the catalogue\n" +
			"has moved past, no host command is planned: each copy from abcd's\n" +
			"marketplace is drawn in words, staying where it is.\n" +
			"A project-scope copy is named with the command that removes it, never run.",
		Args: updateArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			wf := summaryFrame(cmd.ErrOrStderr(), false)
			// --check is the explicit release check (itd-2609212130136102,
			// which moved it here from `version --check`): one fetch of the
			// latest release, compared through the shared comparator. It
			// reports and swaps nothing, so it never constructs the updater and
			// takes no tag — the latest is what it asks about.
			if check {
				if len(args) > 0 {
					return &exitError{Code: 2, Msg: "update --check asks about the latest release and takes no tag; run `abcd update --check`"}
				}
				return runUpdateCheck(cmd, *asJSON, verbose)
			}
			res := updateResult{Verbose: verbose}
			in := ask.NewLines(cmd.InOrStdin())
			requested := ""
			if len(args) == 1 {
				requested = args[0]
			}
			// Dispatch first, network never: every refusal shape exits before
			// the updater exists.
			tgt := ahoy.ResolveUpdateTarget()
			if r := update.Plan(tgt); r != nil {
				res.Report = refusalReport(tgt, r)
				return refuseUpdate(cmd.OutOrStdout(), *asJSON, res)
			}

			// The plain output opens before the network is reached: the
			// title, the version installed when it is known on disk, and a
			// checking line the answer replaces (iss-2612041752017561).
			if !*asJSON {
				checking := "Checking for the latest release…"
				if requested != "" {
					checking = "Checking release " + termsafe.Sanitize(requested) + "…"
				}
				res.head = startUpdateHead(cmd.OutOrStdout(), updateStyleFor(cmd.OutOrStdout()), "", installedRelease(tgt.Path), checking)
				defer res.head.done()
			}
			u := newUpdater()
			tag, err := u.ResolveTag(requested)
			if err != nil {
				return err
			}
			// A latest release older than the newest-release mark is a
			// publisher withdrawal, or a fall back the person did not choose:
			// refused before anything is fetched. Naming the tag is the one way
			// to go back on purpose (iss-2609151847117977).
			if requested == "" {
				if mark, ok := ahoy.ReadReleaseMark(); ok && ahoy.ReleaseOlder(tag, mark) {
					dropWithdrawnHold(cmd.ErrOrStderr(), tag)
					res.Report = update.Report{
						Action:     update.ActionRefused,
						TargetPath: fsutil.RedactHome(tgt.Path),
						Refusal: &update.Refusal{
							Shape: "older-than-mark",
							Detail: "the latest release, " + tag + ", is older than " + mark +
								", the newest release this machine has installed or verified; the publisher may have withdrawn " + mark,
							Remedy: "to go back to " + tag + " on purpose, run `" + ahoy.LowerReleaseMarkCommand(tag) +
								"`, which installs it and records it as the newest release",
						},
					}
					return refuseUpdate(cmd.OutOrStdout(), *asJSON, res)
				}
			}
			// Compare before asking (iss-2611101258315374): a binary already
			// at the release, verified as Apply verifies it, or one abcd would
			// refuse to replace, is settled here, and there is nothing to ask.
			rep, settled, err := u.Check(tgt.Path, tag)
			if err != nil {
				return err
			}
			switch {
			case rep.Action == update.ActionCurrent:
				res.head.name(termsafe.Sanitize(rep.Tag))
			case !settled:
				res.head.name(installedVersion(rep))
			}
			// A release older than the one installed is a way back: its swap
			// reads no catalogue (dcn-2612131251364772), and the host's plugin
			// update cannot take a copy to it, since it installs only the
			// release the catalogue names, so no host step is planned
			// (dcn-2612131417099703).
			back := requested != "" && rep.OldVersion != "" && ahoy.ReleaseOlder(tag, rep.OldVersion)
			if !settled {
				// A release is offered only once every host plugin catalogue
				// abcd publishes to names it, a named one too: until then the
				// host's plugin update installs the previous release, and the
				// binary and the plugin would part. Held installs nothing and
				// exits 0, as an up-to-date run does (iss-2612131157019899).
				if !back {
					h := holdFor(tag, requested != "", tgt, "nothing was installed")
					if requested == "" {
						noteLatestHold(cmd.ErrOrStderr(), tag, h)
					}
					if h != nil {
						rep.Action, rep.Hold = update.ActionHeld, h
						res.Report = rep
						renderUpdateResult(cmd.OutOrStdout(), *asJSON, res)
						return nil
					}
				}
				// Name both versions before acting. On a TTY the bare form
				// asks; an explicit tag was already the user's own naming.
				if requested == "" && !yes && isTTY(os.Stdin) && isTTY(os.Stderr) {
					res.head.done()
					errw := cmd.ErrOrStderr()
					st := updateStyleFor(errw)
					if !in.Confirm(errw, fmt.Sprintf("%sUpdate %s to %s? [y/N] ", updateMargin,
						st.bold(wholeField(wf, installedVersion(rep))), st.bold(wholeField(wf, tag)))) {
						fmt.Fprintf(errw, "\n%sDeclined: nothing was changed.\n\n", updateMargin)
						return nil
					}
					fmt.Fprintln(errw)
				}
				res.head.done()
				progress := progressWriter(cmd.ErrOrStderr())
				rep, err = u.Apply(tgt.Path, tag, progress.writer())
				progress.clear()
				if err != nil {
					return err
				}
			}
			// The swap changed the bytes an owned-copy PATH entry hashes to, so
			// the provenance record (spc-35) is re-stamped with the digest the
			// release checksums just proved — otherwise the entry this verb
			// refreshed would classify foreign forever after. A no-op when no
			// record names this path (legacy installs, plugin-root refusals).
			if rep.Action == update.ActionSwapped || rep.Action == update.ActionCurrent {
				ahoy.RefreshPathEntryDigest(tgt.Path, rep.Digest)
				// The release this run installed or verified is recorded as the
				// newest: a bare update only raises the mark, and a tag the
				// person named records itself, lowering it on purpose
				// (iss-2609151847117977).
				if err := ahoy.RecordReleaseMark(tag, requested != ""); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "note: the newest-release mark could not be recorded (%s)\n",
						wholeField(wf, fsutil.RedactHome(err.Error())))
				}
			}
			res.Report = rep
			if rep.Action == update.ActionSwapped {
				res.Drives = updateDrivesOf(drivesOnReplaced(tgt.Path))
			}
			if rep.Refusal != nil {
				return refuseUpdate(cmd.OutOrStdout(), *asJSON, res)
			}
			// The plugin copies are levelled to the release the binary now
			// stands at (dcn-2612041806159538), each by the host's own command.
			// A binary already at the release (a drive's own update,
			// install.sh or ahoy install put it there) has not been held, and
			// a named release may be one the catalogue is ahead of, which the
			// host cannot take a copy to (dcn-2612131417099703), so for them
			// the catalogue is read, unnamed, before a copy from abcd's
			// marketplace is levelled, by a host command or in words, and
			// only then (levelHold); a bare swap was held already, and read
			// it moments ago. A way back plans no host step.
			if rep.Action == update.ActionSwapped || rep.Action == update.ActionCurrent {
				var hold func() *update.Hold
				if !back && (rep.Action == update.ActionCurrent || requested != "") {
					hold = func() *update.Hold {
						h := holdFor(tag, false, tgt, "no plugin copy was levelled")
						if requested == "" {
							noteLatestHold(cmd.ErrOrStderr(), tag, h)
						}
						return h
					}
				}
				res.Copies = levelForUpdate(cmd, in, tag, yes, *asJSON, res.head, hold, back)
			}
			renderUpdateResult(cmd.OutOrStdout(), *asJSON, res)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "skip the TTY confirmations: the swap to a freshly resolved tag, and levelling each plugin copy with the host's own update command")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "add the path, origin, digest and provenance signer to the plain receipt (--json always carries them)")
	cmd.Flags().BoolVar(&check, "check", false, "fetch the latest release once and compare it with this binary, swapping nothing (it reaches the network only when invoked; abcd never fetches implicitly — adr-38); names its source and the command that takes the update")
	cmd.MarkFlagsMutuallyExclusive("check", "yes")
	cmd.AddCommand(newUpdateNewsCommand(asJSON))
	return cmd
}

// updateArgs takes at most one positional, a release tag. With news, update
// is a parent, so a lowercase word that is not a release tag (every release
// tag starts with v and a digit) is a mistyped sub-verb: refused as an unknown
// command, a usage error, before the dispatch and before the updater exists,
// rather than fetched as a release of that name. The refusal keeps cobra's
// unknown-command shape, so a stale binary is named (staleusage.go).
func updateArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.MaximumNArgs(1)(cmd, args); err != nil {
		return err
	}
	if len(args) == 1 && verbShape.MatchString(args[0]) && !releaseTagStart.MatchString(args[0]) {
		return fmt.Errorf("unknown command %q for %q: its one positional is a release tag such as v0.7.0, and its one sub-verb is news",
			args[0], cmd.CommandPath())
	}
	return nil
}

// releaseTagStart is how every release tag begins.
var releaseTagStart = regexp.MustCompile(`^v[0-9]`)

// isTTY reports whether f is a terminal — the progress/confirmation gate.
// Piped and hooked invocations are silent except for the receipt. It delegates
// to the canonical check in internal/term, and is a package var so a test can
// stand a file in for a terminal (the repo's package-var seam pattern).
var isTTY = term.IsTerminal

// progressWriter is the download-progress gate: progress goes to stderr, and
// only when stderr is a terminal, as a line drawn in place and cleared once the
// download is over (iss-2612041752017561). The gate reads the stream the progress is
// written to, so a piped or hooked run, or a stderr redirected to a log, gets
// none, and stdout — the receipt's stream — never carries a progress byte
// whatever it is attached to. This is criterion 9's silence as the record
// reads it (iss-2609300015353414): the progress convention git and curl
// follow, keyed on the stream that would carry it.
func progressWriter(stderr io.Writer) *transientProgress {
	if f, ok := stderr.(*os.File); ok && isTTY(f) {
		return &transientProgress{f: f}
	}
	return nil
}

// refusalReport shapes the receipt for a dispatch refusal. The target path is
// redacted at construction: the refusal is a success-shaped envelope (text and
// --json) the CLI error-surface scrub never touches, so an unredacted
// target_path would sit beside the already-redacted refusal detail
// (iss-2608220142158516).
func refusalReport(tgt ahoy.UpdateTarget, r *update.Refusal) update.Report {
	return update.Report{Action: update.ActionRefused, TargetPath: fsutil.RedactHome(tgt.Path), Refusal: r}
}

// updateRefusal is the one --json document a refused update writes: the
// receipt, carrying the refusal's shape, detail and remedy, with the global
// --json refusal envelope's three fields (`"abcd": "error"`, the error, the
// exit code) around it. Run would otherwise write the envelope as a second
// document after the receipt, and a machine reader expecting one document
// would read the receipt and miss the refusal, or fail on the second value
// (iss-2609282105241960).
type updateRefusal struct {
	Abcd string `json:"abcd"`
	update.Report
	Error    string `json:"error"`
	ExitCode int    `json:"exit_code"`
}

// refuseUpdate renders a refusal receipt and returns the error that exits 1.
// In text mode the receipt goes to stdout and Run prints the error line on
// stderr, as before. Under --json the receipt IS the refusal envelope, so the
// returned error carries no message and Run adds no second document.
func refuseUpdate(w io.Writer, asJSON bool, res updateResult) error {
	msg := fmt.Sprintf("update refused (%s)", res.Report.Refusal.Shape)
	if !asJSON {
		renderUpdateResult(w, false, res)
		return errors.New(msg)
	}
	_ = renderRefused(w, true, updateRefusal{Abcd: "error", Report: res.Report, Error: msg, ExitCode: 1}, nil)
	return &exitError{Code: 1, Msg: ""}
}

// updateResult is everything one run of `abcd update` reports, and the one
// thing renderUpdateResult draws: the receipt (--json's document, unchanged),
// whether the plain form adds the receipt's details, and the head the run
// already wrote above it, if any. A caller that has more to report adds it
// here and draws it in renderUpdateResult, so the plain output keeps one
// author.
type updateResult struct {
	Report  update.Report
	Verbose bool
	// Copies is what the run did about the plugin copies; nil when every
	// plugin copy already stood at the release.
	Copies *updateCopies
	// head is the opening this run wrote (title, Current, checking line); nil
	// when none was written, and renderUpdateResult then writes the title.
	head *updateHead
	// Drives are the drives still running on the version a swap replaced
	// (iss-2612111527027414): each runs from its own copy and carries on.
	Drives []updateDrive
}

// updateDrive is a drive still on the version a swap replaced, as the receipt
// names it: its checkout masked as every path abcd prints, and the command
// that starts it again composed here (loop.DriveResumeCommand) from the
// record's end, profile and lane cap, never read from the record.
type updateDrive struct {
	PID      int    `json:"pid"`
	Checkout string `json:"checkout"`
	Resume   string `json:"resume"`
}

// updateDrivesOf is the receipt's form of each drive on record.
func updateDrivesOf(drives []runner.RunningDrive) []updateDrive {
	var out []updateDrive
	for _, d := range drives {
		out = append(out, updateDrive{PID: d.PID, Checkout: termsafe.SanitizeLine(fsutil.RedactHome(d.Checkout)),
			Resume: loop.DriveResumeCommand(d.Until, d.Profile, d.MaxLanes)})
	}
	return out
}

// updateDocument is update's --json receipt: the report's fields, unchanged,
// and copies when the run had plugin copies to level.
type updateDocument struct {
	update.Report
	Copies *updateCopies `json:"copies,omitempty"`
	// Drives are the drives still on the version the swap replaced.
	Drives []updateDrive `json:"drives_on_replaced,omitempty"`
}

// installedRelease is the release the file being updated holds, when that is
// known on disk before anything is fetched: the file is the binary running
// this command and this binary is a stamped release. Otherwise "", and the
// Current line waits for the check to name the file.
func installedRelease(target string) string {
	v := core.Version
	if !ahoy.ReleaseTagShape.MatchString(v) || target == "" {
		return ""
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	efi, err := os.Stat(exe)
	if err != nil {
		return ""
	}
	tfi, err := os.Stat(target)
	if err != nil || !os.SameFile(efi, tfi) {
		return ""
	}
	return termsafe.Sanitize(v)
}

// installedVersion names the binary a swap would replace: its release, or an
// unpublished build when no published release names its bytes.
func installedVersion(rep update.Report) string {
	if rep.OldVersion == "" {
		return "an unpublished build"
	}
	return termsafe.Sanitize(rep.OldVersion)
}

// renderUpdateResult prints the receipt in both modes. --json carries every
// field; the plain receipt is the short form (iss-2612041752017561): the title
// block, one line saying what happened and a grey line beneath, with the
// details --json carries added by --verbose. Tags and paths pass through
// termsafe on the text render: the tag is read off HTTP responses.
func renderUpdateResult(w io.Writer, asJSON bool, res updateResult) {
	rep := res.Report
	doc := updateDocument{Report: rep, Copies: res.Copies, Drives: res.Drives}
	_ = render(w, asJSON, doc, func(w io.Writer) {
		st := updateStyleFor(w)
		wf := summaryFrame(w, false)
		if res.head == nil {
			writeUpdateTitle(w, st, "")
		}
		res.head.done()
		switch rep.Action {
		case update.ActionSwapped:
			// A file abcd owned but could not date — its release objects are
			// gone from the forge — has no old version to print, and an empty
			// left-hand side would read as a broken receipt. It is named for
			// what it is (iss-2609012000222546), and --verbose adds its digest
			// and the ownership proof that allowed the swap.
			fmt.Fprintf(w, "%s%s Updated to %s\n", updateMargin, st.green("✓"), st.bold(wholeField(wf, rep.NewVersion)))
			updateSub(w, st, "from "+installedVersion(rep)+" · verified")
		case update.ActionCurrent:
			fmt.Fprintf(w, "%s%s Up to date: %s\n", updateMargin, st.green("✓"), st.bold(wholeField(wf, rep.Tag)))
			updateSub(w, st, "verified")
		case update.ActionRefused:
			// The shape and the remedy are abcd's own words, drawn as written:
			// a remedy that opens with "run" is not quoted. The detail can
			// carry outside text (a provenance check's error), so it is a
			// field drawn whole on its line, never wrapped by abcd: a row
			// wrapped at a word could open with blanks and the Run line's word.
			if rep.Refusal != nil {
				fmt.Fprintf(w, "%s%s Refused: %s\n", updateMargin, st.red("✗"), st.bold(termsafe.SanitizeLine(rep.Refusal.Shape)))
				fmt.Fprintln(w, updateIndent+st.grey(wholeField(wf, rep.Refusal.Detail)))
			}
		case update.ActionHeld:
			drawHold(w, st, wf, rep.Hold)
		}
		if len(rep.EnvIgnored) > 0 {
			fmt.Fprintln(w, updateIndent+st.grey("ignored from the environment: "+wholeField(wf, strings.Join(rep.EnvIgnored, ", "))))
		}
		if res.Verbose && rep.Action != update.ActionRefused {
			updateLabelled(w, st, "path", rep.TargetPath)
			updateLabelled(w, st, "origin", rep.Origin)
			if rep.OldDigest != "" {
				updateLabelled(w, st, "replaced", "sha256 "+rep.OldDigest+" (in no published release)")
				updateLabelled(w, st, "allowed", rep.Ownership.Prose())
			}
			if rep.Digest != "" {
				updateLabelled(w, st, "sha256", rep.Digest)
			}
			if rep.AttestedBy != "" {
				updateLabelled(w, st, "signed by", rep.AttestedBy)
			}
		}
		drawUpdateCopies(w, st, res.Copies)
		drawUpdateDrives(w, st, rep.NewVersion, res.Drives)
		if rep.Action == update.ActionRefused && rep.Refusal != nil {
			fmt.Fprintln(w)
			updatePlain(w, termsafe.SanitizeLine(rep.Refusal.Remedy))
		}
		if rep.Action == update.ActionHeld && rep.Hold != nil {
			fmt.Fprintln(w)
			updatePlain(w, termsafe.SanitizeLine(rep.Hold.Remedy))
		}
		if res.Copies != nil && res.Copies.Hold != nil {
			fmt.Fprintln(w)
			updatePlain(w, termsafe.SanitizeLine(res.Copies.Hold.Remedy))
		}
		fmt.Fprintln(w)
	})
}

// drawHold draws a held release: what is out and why it is not offered, then
// what it waits on in grey. The detail carries text read off the catalogue, so
// it is a field drawn whole on its line, as a refusal's detail is.
func drawHold(w io.Writer, st updateStyle, wf summary.Frame, h *update.Hold) {
	if h == nil {
		return
	}
	fmt.Fprintf(w, "%s%s Held: %s\n", updateMargin, st.amber("…"), st.bold(wholeField(wf, h.Summary)))
	fmt.Fprintln(w, updateIndent+st.grey(wholeField(wf, h.Detail)))
}

// drivesOnReplaced is every drive still running that started from the file at
// path, which a swap has just replaced (runner.RunningDrivesFrom). A seam.
var drivesOnReplaced = func(path string) []runner.RunningDrive {
	return runner.RunningDrivesFrom(dogfoodHome(), path)
}

// drawUpdateDrives names each drive still on the version a swap replaced, the
// checkout it works in and the command that starts it again on the release
// now installed, in grey: each carries on from its own copy, so nothing is
// refused and nothing needs doing now.
func drawUpdateDrives(w io.Writer, st updateStyle, release string, drives []updateDrive) {
	for _, d := range drives {
		updateSub(w, st, fmt.Sprintf("a drive in %s (process %d) still runs the version this replaced and carries on with it; to move it onto %s, stop it and type %s there",
			d.Checkout, d.PID, termsafe.SanitizeLine(release), d.Resume))
	}
}

// runUpdateCheck is `abcd update --check`. Under --json it is the version
// report with its check object, as it has been since the check moved here
// (itd-2609212130136102). The plain output is the short form
// (iss-2612041752017561), opened as the update itself opens: the title with
// the mode in grey, this binary's version, a checking line the answer
// replaces, then one line saying whether this binary is behind, the source
// beneath it, and, when it is, the command that takes the update; --verbose
// adds the install, vintage and staleness the version report carries.
func runUpdateCheck(cmd *cobra.Command, asJSON, verbose bool) error {
	if asJSON {
		return runVersion(cmd, true, true)
	}
	v := core.NewVersion()
	w := cmd.OutOrStdout()
	st := updateStyleFor(w)
	current := termsafe.Sanitize(v.Version)
	if current == "" || current == "dev" {
		current = "an unversioned (dev) build"
	}
	head := startUpdateHead(w, st, "check", current, "Checking for the latest release…")
	res := runReleaseCheck(cmd.ErrOrStderr(), v.Version)
	head.done()
	switch res.state {
	case checkCurrent:
		fmt.Fprintf(w, "%s%s Up to date: %s\n", updateMargin, st.green("✓"), st.bold(res.Latest))
	case checkBehind:
		fmt.Fprintf(w, "%s%s Update available: %s to %s\n", updateMargin, st.amber("↑"),
			st.bold(termsafe.Sanitize(v.Version)), st.bold(res.Latest))
	case checkDevBuild:
		fmt.Fprintf(w, "%s%s Latest: %s\n", updateMargin, st.amber("↑"), st.bold(res.Latest))
		updateSub(w, st, "this is an unversioned (dev) build, so there is nothing to compare")
	case checkHeld:
		drawHold(w, st, summaryFrame(w, false), res.Hold)
	default:
		fmt.Fprintf(w, "%s%s Latest release unknown\n", updateMargin, st.red("✗"))
		updateSub(w, st, strings.TrimPrefix(res.Verdict, "the latest release "))
	}
	updateSub(w, st, "from "+res.Source)
	// The plugin copies behind the latest release, each with the host's
	// command that levels it; --check runs none of them.
	if res.state == checkCurrent || res.state == checkBehind || res.state == checkDevBuild {
		if cwd, err := os.Getwd(); err == nil {
			inv, steps := checkLevel(cmd.ErrOrStderr(), cwd, res)
			// --json carries no command that removes a second copy, so a build
			// from source is offered none here.
			var gaps []copies.Gap
			if res.state != checkDevBuild {
				gaps = copies.Gaps(inv)
			}
			if len(steps) > 0 || len(gaps) > 0 {
				drawUpdateCopies(w, st, &updateCopies{Target: res.Latest, Steps: steps, Gaps: gaps, Hold: res.Hold})
			} else {
				drawUpdateCopies(w, st, agreeing(inv, res.Latest))
			}
		}
		if res.looked != "" {
			fmt.Fprintln(w, updateIndent+st.grey(wholeField(summaryFrame(w, false), res.looked)))
		}
	}
	if verbose {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		vin := ahoy.Vintage(cwd)
		updateLabelled(w, st, "running", v.Version)
		if vin.Mode != "" {
			updateLabelled(w, st, "install", vin.Mode)
		}
		updateLabelled(w, st, "vintage", vin.DisplayVintage())
		updateLabelled(w, st, "staleness", vin.Staleness())
	}
	if res.NextStep != "" {
		fmt.Fprintln(w)
		updatePlain(w, termsafe.SanitizeLine(res.NextStep))
	}
	if res.Hold != nil {
		fmt.Fprintln(w)
		updatePlain(w, termsafe.SanitizeLine(res.Hold.Remedy))
	}
	fmt.Fprintln(w)
	return nil
}
