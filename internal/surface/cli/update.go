package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// newUpdater is the seam through which `abcd update` reaches the network — a
// package var like newReleaseFetcher, so a test can prove the dispatch
// refuses BEFORE anything network-capable exists and that no other verb ever
// constructs it (the adr-38 seam extended to the update verb, spc-32 AC8).
var newUpdater = func() updater { return update.NewGitHubUpdater() }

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

// updater is what the verb asks of the release client: resolve a tag, then
// apply it. An interface so a test drives the swap path with no network, the
// way version.go's newReleaseFetcher hands back a vintage.ReleaseFetcher.
type updater interface {
	ResolveTag(requested string) (string, error)
	Apply(target, tag string, progress io.Writer) (update.Report, error)
}

func newUpdateCommand(asJSON *bool) *cobra.Command {
	var yes, check bool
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
			"applies updates on its own (adr-38). A plugin-root\n" +
			"binary, the dev shim, and package-manager installs are refused with the\n" +
			"command that owns them. The file being replaced must be provably abcd's:\n" +
			"the binary running the command, an install " + abcdhome.Display("path-entry") + " records, or\n" +
			"a digest a published release still names. Anything else is refused with a\n" +
			"remedy that reinstalls over it — never one that deletes it.\n\n" +
			"The release it installs or verifies is recorded as this machine's newest\n" +
			"(" + abcdhome.Display("release-mark") + "). A bare update whose latest release is older\n" +
			"than that is refused, since the newer one may have been withdrawn; naming\n" +
			"the older tag installs it and records it, which is the one way back.\n\n" +
			"With --check it only asks: it fetches the latest release's tag once, says\n" +
			"whether this binary is behind and which command takes the update for this\n" +
			"install's shape, and swaps nothing.",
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
				return runVersion(cmd, *asJSON, true)
			}
			requested := ""
			if len(args) == 1 {
				requested = args[0]
			}
			// Dispatch first, network never: every refusal shape exits before
			// the updater exists.
			tgt := ahoy.ResolveUpdateTarget()
			if r := update.Plan(tgt); r != nil {
				return refuseUpdate(cmd.OutOrStdout(), *asJSON, refusalReport(tgt, r))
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
					return refuseUpdate(cmd.OutOrStdout(), *asJSON, update.Report{
						Action:     update.ActionRefused,
						TargetPath: fsutil.RedactHome(tgt.Path),
						Refusal: &update.Refusal{
							Shape: "older-than-mark",
							Detail: "the latest release, " + tag + ", is older than " + mark +
								", the newest release this machine has installed or verified; the publisher may have withdrawn " + mark,
							Remedy: "to go back to " + tag + " on purpose, run `" + ahoy.LowerReleaseMarkCommand(tag) +
								"`, which installs it and records it as the newest release",
						},
					})
				}
			}
			// Name the tag before acting. On a TTY the bare form asks; an
			// explicit tag was already the user's own naming.
			if requested == "" && !yes && isTTY(os.Stdin) && isTTY(os.Stderr) {
				fmt.Fprintf(cmd.ErrOrStderr(), "resolved latest release: %s — proceed? [y/N] ", wholeField(wf, tag))
				line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
					fmt.Fprintln(cmd.ErrOrStderr(), "declined — nothing was fetched.")
					return nil
				}
			}
			rep, err := u.Apply(tgt.Path, tag, progressWriter(cmd.ErrOrStderr()))
			if err != nil {
				return err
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
			if rep.Refusal != nil {
				return refuseUpdate(cmd.OutOrStdout(), *asJSON, rep)
			}
			renderUpdateReport(cmd.OutOrStdout(), *asJSON, rep)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "skip the TTY confirmation of a freshly resolved tag")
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
// only when stderr is a terminal. The gate reads the stream the progress is
// written to, so a piped or hooked run, or a stderr redirected to a log, gets
// none, and stdout — the receipt's stream — never carries a progress byte
// whatever it is attached to. This is criterion 9's silence as the record
// reads it (iss-2609300015353414): the progress convention git and curl
// follow, keyed on the stream that would carry it.
func progressWriter(stderr io.Writer) io.Writer {
	if f, ok := stderr.(*os.File); ok && isTTY(f) {
		return f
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
func refuseUpdate(w io.Writer, asJSON bool, rep update.Report) error {
	msg := fmt.Sprintf("update refused (%s)", rep.Refusal.Shape)
	if !asJSON {
		renderUpdateReport(w, false, rep)
		return errors.New(msg)
	}
	_ = renderRefused(w, true, updateRefusal{Abcd: "error", Report: rep, Error: msg, ExitCode: 1}, nil)
	return &exitError{Code: 1, Msg: ""}
}

// renderUpdateReport prints the receipt in both modes. Tags and paths pass
// through termsafe on the text render: the tag is read off HTTP responses.
func renderUpdateReport(w io.Writer, asJSON bool, rep update.Report) {
	_ = render(w, asJSON, rep, func(w io.Writer) {
		wf := summaryFrame(w, false)
		switch rep.Action {
		case update.ActionSwapped:
			// A file abcd owned but could not date — its release objects are
			// gone from the forge — has no old version to print, and an empty
			// left-hand side would read as a broken receipt. It is named for
			// what it is, and the digest and the ownership proof that allowed
			// the swap follow on their own line (iss-2609012000222546).
			old := termsafe.Sanitize(rep.OldVersion)
			if rep.OldVersion == "" {
				old = "an unpublished build"
			}
			// The first line is the one wording every swap prints when it
			// completes (update.UpdatedFormat, the ruling CJ1b); the bootstrap's
			// success notice leads with the same line.
			fmt.Fprintln(w, wholeField(wf, update.UpdatedLine(old, termsafe.Sanitize(rep.NewVersion))))
			fmt.Fprintf(w, "  path:     %s\n", wholeField(wf, rep.TargetPath))
			fmt.Fprintf(w, "  origin:   %s\n", wholeField(wf, rep.Origin))
			if rep.OldDigest != "" {
				fmt.Fprintf(w, "  replaced: sha256 %s — in no published release; %s\n", wholeField(wf, rep.OldDigest), termsafe.SanitizeLine(rep.Ownership.Prose()))
			}
			fmt.Fprintf(w, "  verified: sha256 %s (release checksums.txt)\n", wholeField(wf, rep.Digest))
			if rep.AttestedBy != "" {
				fmt.Fprintf(w, "  attested: SLSA build provenance signed by %s\n", wholeField(wf, rep.AttestedBy))
			}
		case update.ActionCurrent:
			fmt.Fprintf(w, "already current: %s is %s (verified against the release checksums)\n", wholeField(wf, rep.TargetPath), wholeField(wf, rep.Tag))
		case update.ActionRefused:
			// The shape and the remedy are abcd's own words, drawn as written:
			// a remedy that opens with "run" is not quoted. The detail can
			// carry outside text (a provenance check's error) and is a field.
			if rep.Refusal != nil {
				fmt.Fprintf(w, "refused (%s): %s\n", termsafe.SanitizeLine(rep.Refusal.Shape), wholeField(wf, rep.Refusal.Detail))
				fmt.Fprintf(w, "  remedy: %s\n", termsafe.SanitizeLine(rep.Refusal.Remedy))
			}
		}
		if len(rep.EnvIgnored) > 0 {
			fmt.Fprintf(w, "  ignored from the environment: %s\n", wholeField(wf, strings.Join(rep.EnvIgnored, ", ")))
		}
	})
}
