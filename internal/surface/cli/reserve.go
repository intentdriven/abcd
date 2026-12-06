package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// The reservation acts this binary makes consult the embargo check an
// announcement does (claim.checkEmbargo): the reserve verb names it, and the
// callers that build their own options, the implement loop's build and drain
// among them, get it registered here.
func init() { claim.RegisterEmbargoCheck(reserveEmbargoCheck) }

// reserveEmbargoCheck is the announcement's embargo check, with the store
// that could not be read named when one could not, so the person is told
// which store to settle.
func reserveEmbargoCheck(root, home, text string, records []string) (bool, error) {
	held, err := announceEmbargoCheck(root, home, text, records)
	var r *embargo.RefusalError
	if err != nil && errors.As(err, &r) && r.Store != "" {
		err = fmt.Errorf("%w; the store at %s", err, r.Store)
	}
	return held, err
}

// reserveStore is the noun the checkout resolution names in its refusal.
const reserveStore = "the reservation"

// reserveForgeUser is the forge's user endpoint the verb's acts may ask whose
// account the session's token is; nil means the real call. Tests replace it so
// none touches the network.
var reserveForgeUser func(root string) (login string, id int64, err error)

// The launch check of the release hold (iss-2610222014550692) reads the
// merges armed on the forge and this copy's release reservation through the
// reservation package, which the launch package cannot import; this front
// door, which holds both, registers the reading.
func init() {
	launch.ReadArmedMerges = func(root string) (launch.ArmedMerges, error) {
		a, err := claim.ArmedMergesForCut(root, claim.Options{})
		switch {
		case errors.Is(err, claim.ErrNotOnGitHub):
			return launch.ArmedMerges{}, launch.ErrNotOnForge
		case err != nil:
			return launch.ArmedMerges{}, errors.New(termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		out := launch.ArmedMerges{Base: a.Base, Release: a.Release, Lapsed: a.Lapsed}
		if a.Lapsed != "" {
			out.LapsedAt = a.LapsedAt.UTC().Format(time.RFC3339)
		}
		if len(a.Admitted) > 0 {
			out.Admitted = map[int]string{}
			for _, w := range a.Admitted {
				out.Admitted[w.Number] = w.Head
			}
		}
		if len(a.Kept) > 0 {
			out.Kept = map[int]bool{}
			for _, w := range a.Kept {
				out.Kept[w.Number] = true
			}
		}
		if len(a.Unverified) > 0 {
			out.Unverified = map[int]string{}
			for _, w := range a.Unverified {
				out.Unverified[w.Number] = termsafe.Sanitize(fsutil.RedactHome(a.UnverifiedWhy))
			}
		}
		for _, l := range a.Lost {
			out.Lost = append(out.Lost, termsafe.Sanitize(l.Line()))
		}
		for _, pr := range a.Armed {
			out.Armed = append(out.Armed, launch.ArmedMerge{Number: pr.Number, Head: pr.Head, HeadRef: pr.HeadRef, CrossRepository: pr.CrossRepository,
				Queued: pr.Queued, AutoMerge: pr.AutoMerge, Method: pr.Method})
		}
		return out, nil
	}
}

// reserveOutput is the --json document of one reservation act: what was done,
// to which record, for whom, from which copy (this or another, never a copy's
// key), over which files, until when, and what it replaced.
type reserveOutput struct {
	Act              claim.Act        `json:"act"`
	Record           string           `json:"record"`
	Holder           string           `json:"holder"`
	Copy             string           `json:"copy"`
	HeldFrom         string           `json:"held_from,omitempty"`
	Footprint        []string         `json:"footprint"`
	ClaimedAt        string           `json:"claimed_at"`
	EffectiveExpiry  string           `json:"effective_expiry"`
	Commit           string           `json:"commit"`
	Replaced         *reserveReplaced `json:"replaced,omitempty"`
	DerivedUnchecked string           `json:"derived_unchecked,omitempty"`
	ForkUnchecked    string           `json:"fork_unchecked,omitempty"`
	ForkAllowed      string           `json:"fork_allowed,omitempty"`
	// HandedBack is the hand-back tombstone a reservation was made over, its
	// record unchanged on origin's default branch since; note is the
	// sentence the text form prints for it.
	HandedBack *reserveHandedBack `json:"handed_back,omitempty"`
	// HandBackKept is the hand-back a plain release kept standing, the
	// released reservation having been made over it with its record unchanged
	// since; HandBackUnpublished why a release's tombstone marks no hand-back
	// it would otherwise have marked.
	HandBackKept        *reserveHandedBack `json:"hand_back_kept,omitempty"`
	HandBackUnpublished string             `json:"hand_back_unpublished,omitempty"`
	// OwnOverlap is each path the reservation shares with the person's own
	// from another copy, which it was made over; the text form warns of each
	// on stderr. GeneratedShared is each generated file it shares with
	// another record, which the text form names on a shared: line.
	// GeneratedUnread is why no generated file was recognised.
	OwnOverlap      []reserveOwnOverlap     `json:"own_overlap,omitempty"`
	GeneratedShared []reserveGeneratedShare `json:"generated_shared,omitempty"`
	GeneratedUnread string                  `json:"generated_unread,omitempty"`
	// Withdrew is each merge a release reserved anew withdrew from origin's
	// default branch, and Withdrawals every withdrawal the commit pushed
	// records (iss-2610222014550692); ForgeFailures each pull request the
	// forge refused a withdrawal or re-arm of, and ForgeUnchecked why the
	// armed merges could not be listed at all. Admitted is the pull request
	// --admit re-armed; Stranded each withdrawal the release carries that this
	// copy does not act on, and Unpaired each id the person declares with no
	// login beside it among them; Settles each release whose withdrawals the act re-armed
	// or skipped. The text form warns of every failure on stderr.
	Withdrew       []claim.Withdrawal   `json:"withdrew,omitempty"`
	Withdrawals    []claim.Withdrawal   `json:"withdrawals,omitempty"`
	ForgeFailures  []claim.ForgeFailure `json:"forge_failures,omitempty"`
	ForgeUnchecked string               `json:"forge_unchecked,omitempty"`
	Admitted       *claim.Withdrawal    `json:"admitted,omitempty"`
	Stranded       []claim.Withdrawal   `json:"stranded,omitempty"`
	Unpaired       []string             `json:"unpaired,omitempty"`
	Settles        []claim.Settle       `json:"settles,omitempty"`
	// DirectoryFootprint is each footprint path naming a directory git
	// tracks, with the tracked files beneath it (iss-2610230016544142): the
	// reservation is made all the same, and the text form warns of each on
	// stderr.
	DirectoryFootprint []reserveDirectory `json:"directory_footprint,omitempty"`
	// DroppedFootprint is each path the reservation this act replaced, this
	// person's own, held and its footprint leaves out
	// (iss-2610290507512835): none is held now, and the text form warns of
	// them on stderr.
	DroppedFootprint []string `json:"dropped_footprint,omitempty"`
	// Freeze is the freeze a release reservation noted in this copy's local
	// tier (iss-2612022218224985): origin's default branch when the release
	// was reserved afresh, kept by a renewal or a take-over in a copy that
	// holds it. `abcd launch ship` judges the cut's base against it.
	// FreezeKept reports that the note was already in this copy, kept from
	// the time it names rather than taken now. FreezeUnnoted is why this
	// copy holds none.
	Freeze        *release.Freeze `json:"freeze,omitempty"`
	FreezeKept    bool            `json:"freeze_kept,omitempty"`
	FreezeUnnoted string          `json:"freeze_unnoted,omitempty"`
	note          string
	warnings      []string
}

// noteReleaseFreeze notes the freeze of a release this act reserved afresh
// (release.NoteFreeze), keeping one already noted; keeps, without noting
// one, the freeze of a release this act renewed or took over; and clears it
// when the act released the reservation or found it released already
// (dcn-2612022305274369, dcn-2612030049145636). A take-over into a copy that
// holds no note takes none, so a cut resumed there is never judged against a
// later default branch than the one it was cut from. A renewal or a take-over
// that finds no note names both ways on, since a renewal after a take-over
// cannot tell this copy from the one that first reserved the release: that
// copy's note, copied here, or a release and a new reservation, which takes a
// new freeze and drops the old. A note that cannot be
// made never undoes the reservation, which is already pushed; the act says
// why instead.
func noteReleaseFreeze(root string, res claim.Result, out *reserveOutput) {
	tag, ok := strings.CutPrefix(res.Record, "rel-")
	if !ok {
		return
	}
	// The two warnings say what `abcd launch ship` does here: with no note it
	// cuts and says none is recorded; with a note it cannot read, its roll
	// refuses a freeze it cannot judge until --refreeze says why.
	unnoted := func(why string) {
		out.FreezeUnnoted = why
		out.warnings = append(out.warnings, "no freeze is noted for "+tag+" in this copy: "+why+
			"; `abcd launch ship` here judges the cut against none, and says so")
	}
	unreadable := func(why string) {
		out.FreezeUnnoted = why
		out.warnings = append(out.warnings, "the freeze noted for "+tag+" in this copy cannot be read: "+why+
			"; `abcd launch ship` here refuses to roll the cut (exit 2, nothing written) until --refreeze <reason> says why it "+
			"cuts without judging the freeze")
	}
	scrubbed := func(err error) string { return termsafe.Sanitize(fsutil.RedactHome(scrubPaths(err))) }
	switch res.Act {
	case claim.ActReserved:
		f, kept, err := release.NoteFreeze(root, tag, time.Now())
		if err != nil {
			// A note already here that cannot be read is replaced by a fresh
			// one, so one left after a failure is unreadable still.
			if _, _, rerr := release.ReadFreeze(root, tag); rerr != nil {
				unreadable(scrubbed(rerr) + ", and no fresh freeze could be taken over it: " + scrubbed(err))
				return
			}
			unnoted(scrubbed(err))
			return
		}
		out.Freeze, out.FreezeKept = &f, kept
	case claim.ActRenewed, claim.ActTakenOver:
		f, noted, err := release.ReadFreeze(root, tag)
		switch {
		case err != nil:
			unreadable(scrubbed(err))
		case !noted:
			// A take-over stamps this copy on the reservation, so a later
			// renewal here reads the same as one in the copy that reserved
			// the release first, and the reservation records no difference.
			// The words hold for both: the freeze may be in another copy.
			unnoted("a renewal or a take-over keeps the freeze the release was reserved with and takes none of its own, " +
				"and this copy holds no note (" + release.FreezeNotePath(tag) + "); when another copy first reserved the " +
				"release, the freeze is in that copy's note: copy that note here to judge the cut against it; " +
				"releasing it with `abcd reserve rel-" + tag + " --release` and reserving it again instead takes a new " +
				"freeze at the default branch as it then stands, and drops the old one")
		default:
			out.Freeze, out.FreezeKept = &f, true
		}
	case claim.ActReleased, claim.ActAlreadyReleased:
		if err := release.ForgetFreeze(root, tag); err != nil {
			out.warnings = append(out.warnings, "the freeze noted for "+tag+" was not cleared: "+
				termsafe.Sanitize(fsutil.RedactHome(scrubPaths(err)))+"; the next reservation of it keeps that freeze")
		}
	}
}

// reserveDirectory is a footprint path naming a directory: the tracked files
// beneath it on the branch it was read from (-1 when git could not count
// them).
type reserveDirectory struct {
	Path         string `json:"path"`
	TrackedFiles int    `json:"tracked_files"`
	On           string `json:"on"`
}

// reserveOwnOverlap is a path shared with one's own reservation from another
// copy.
type reserveOwnOverlap struct {
	Path            string `json:"path"`
	Record          string `json:"record"`
	EffectiveExpiry string `json:"effective_expiry"`
	// Copy names the copy the other reservation was made from, as the
	// warning does (iss-2610290507526253), and CopyUnread why the worktrees
	// could not be listed when that left it "your other copy".
	Copy       string `json:"copy"`
	CopyUnread string `json:"copy_unread,omitempty"`
}

// reserveGeneratedShare is a generated file shared with another record's
// reservation.
type reserveGeneratedShare struct {
	Path   string `json:"path"`
	Record string `json:"record"`
}

// reserveHandedBack is the hand-back a person's own reservation was made over.
type reserveHandedBack struct {
	Kind   string `json:"kind"`
	Holder string `json:"holder"`
	At     string `json:"at"`
}

// reserveReplaced is the reservation a take-over replaced.
type reserveReplaced struct {
	Holder          string `json:"holder,omitempty"`
	Copy            string `json:"copy,omitempty"`
	YourCopy        string `json:"your_copy,omitempty"`
	Commit          string `json:"commit"`
	EffectiveExpiry string `json:"effective_expiry"`
	Unreadable      string `json:"unreadable,omitempty"`
}

// newReserveCommand builds the `reserve` verb — the front door onto
// internal/core/claim (itd-2609091034175565, spc-2610031753359849): before an
// agent starts on an issue or an intent, it reserves the record on the shared
// remote as a branch nobody merges, so a second person, a second computer or a
// hosted session sees it before starting the same item, and a session
// cutting a release reserves the release, which holds every other session's
// merge (itd-2609151838312703 C7). The verb is an
// agent's (the product thinker's ruling of 2026-10-12): a person sees
// reservations through `abcd peers --list`, never by typing this.
func newReserveCommand(asJSON *bool) *cobra.Command {
	var (
		footprint []string
		takeOver  bool
		release   bool
		leaseFor  time.Duration
		holder    bool
		renew     bool
		admit     int
		sweep     *sweepFlags
	)
	cmd := &cobra.Command{
		Use: "reserve <record-id>",
		Long: "abcd reserve <record-id> --footprint <path> [--footprint <path>…] [--take-over] [--lease <duration>]\n" +
			"abcd reserve --renew <record-id> [--lease <duration>]\n" +
			"abcd reserve rel-vX.Y.Z --admit <pr>\n" +
			"abcd reserve <record-id> --release\n" +
			"abcd reserve --holder\n" +
			"abcd reserve --sweep [--apply] [--older-than <days>]\n\n" +
			"Reserve an issue or an intent on the shared remote before starting work on it, so\n" +
			"every other participant sees it is taken. The reservation is the branch\n" +
			"abcd/reserve/<record-id> on the remote named origin (one an older release wrote\n" +
			"as abcd-reserved/<record-id> is read too, and carried on): a chain of empty-tree commits\n" +
			"naming the record, the holder (your holder id, below), this working copy, the files\n" +
			"the work will change (--footprint, once per repository-relative path) and the\n" +
			"lease (--lease, from 1m to 24h; default 2h, or 24h for a release).\n\n" +
			"A session cutting a release reserves the release instead, rel-vX.Y.Z, with no\n" +
			"footprint: while it is live every other session's land step holds its merge.\n" +
			"It holds for 24h unless --lease names less, sits outside the per-person cap,\n" +
			"and ends when the tag vX.Y.Z is on origin or its holder releases it; running\n" +
			"the same command again from the same copy renews it.\n\n" +
			"A release reserved anew (not renewed from the same copy while live) also withdraws\n" +
			"every pull request into origin's default branch that has auto-merge on or sits in\n" +
			"the merge queue, but the release pull request from this checkout's branch,\n" +
			"through gh under your own identity (refused when gh acts as another account),\n" +
			"and records each on the reservation first, with the form it was armed in and its\n" +
			"head (withdrew in --json). A withdrawal the forge refuses is named and the\n" +
			"reservation stands (forge_failures); the launch check then refuses the cut while\n" +
			"that pull request is armed. One release is cut at a time: another release live\n" +
			"backs this one off. --admit <pr>, from the copy cutting the release, records one\n" +
			"withdrawn pull request admitted, then re-arms it in its recorded form, pinned to\n" +
			"its withdrawn head. --release from that copy pushes the tombstone, then re-arms\n" +
			"every other one the same way; once the tag is on origin, the next reservation\n" +
			"act or abcd peers of a copy of the same person does so (abcd status re-arms\n" +
			"nothing), and so does one five minutes after the lease lapsed with no tag, for\n" +
			"the cut's own person alone; a cut\n" +
			"still going on renews it by reserving again. One\n" +
			"whose head moved, that was closed or merged, or that can only be merged by hand\n" +
			"(no merge queue), is skipped and named for its owner; every state is recorded on\n" +
			"the tombstone (settles in --json), so no copy acts twice, a copy of another\n" +
			"person never re-arms (stranded in --json), and each id you declare with no\n" +
			"login beside it that names one of those is listed (unpaired in --json): writing\n" +
			"its account's login after it in " + abcdhome.Display("holder-ids") + " lets this copy settle\n" +
			"them. A person's withdrawals are read only from their own newest push to the\n" +
			"release's branch, as the forge's record of pushes shows it: commits others\n" +
			"pushed above it are counted and never read (not_read in settles), and when that\n" +
			"push cannot be found or placed nothing is acted on for that person (unplaced in\n" +
			"settles).\n\n" +
			"Every act fetches the reservations from origin, judges the tip, writes one\n" +
			"commit and makes one plain fast-forward push, with the repository's hooks\n" +
			"running: a reservation, a renewal by the same person and copy, a take-over of\n" +
			"a reservation lapsed past its expiry by five minutes, or a release (--release),\n" +
			"which pushes a tombstone. --take-over moves your own live reservation from\n" +
			"another copy to this one; it never moves another person's. A record already\n" +
			"resolved, won't-fixed, shipped or superseded on origin's default branch counts\n" +
			"as released whatever its reservation says, and so does a release whose tag is\n" +
			"on origin.\n\n" +
			"A new reservation or a take-over asks GitHub whether origin is a fork, and a\n" +
			"fork is refused unless reservation.fork_origin names it; when GitHub cannot say,\n" +
			"the act goes on and warns (not checked: whether origin is a fork, fork_unchecked\n" +
			"in --json). An issue a drain handed back carries the hand-back on its tombstone:\n" +
			"your own reservation over it is made, with a note (handed_back in --json), and a\n" +
			"plain --release of it keeps the hand-back standing until a person changes the\n" +
			"record on origin's default branch (hand_back_kept in --json), so no drain takes\n" +
			"the issue, nor takes over or renews your reservation over it. A release whose\n" +
			"tombstone cannot mark the hand-back is still made, plain, and says why\n" +
			"(hand_back_unpublished in --json).\n\n" +
			"A footprint sharing a path with another person's live reservation backs off\n" +
			"(exit 3). A file that origin's default branch, as last fetched, declares\n" +
			"linguist-generated in its root .gitattributes is shared, never an overlap, and\n" +
			"is named on a shared: line for whoever lands second to regenerate after\n" +
			"merging (generated_shared in --json); a directory never is. When that\n" +
			"declaration cannot be read nothing is shared, and the act says why\n" +
			"(generated_unread in --json). Your own reservation sharing a path with yours\n" +
			"from another copy is made, and warns on stderr, naming that copy (own_overlap\n" +
			"in --json). Name files, not directories: a directory holds off every\n" +
			"reservation of a file inside it. A footprint path naming a directory git\n" +
			"tracks is reserved all the same, and warns on stderr, naming it and how many\n" +
			"tracked files it covers on origin's default branch, or HEAD\n" +
			"(directory_footprint in --json). A path named twice is written once. A reserve\n" +
			"of a record you already hold writes its footprint in place of the one held,\n" +
			"and warns on stderr, naming each held path it leaves out (dropped_footprint in\n" +
			"--json): name them again to keep holding them.\n\n" +
			"--renew <record-id> renews your own reservation of an issue or an intent with the\n" +
			"footprint it already records, so none is named again, from the worktree that\n" +
			"took it or any other worktree of this checkout. A renewal from another worktree\n" +
			"keeps the reservation that worktree's (held_from in --json names it), so its own\n" +
			"renewals and release go on from there. The lease is --lease, or the default 2h.\n" +
			"A reservation another person holds, one held from another clone or computer,\n" +
			"and one absent or released back off (exit 3) with nothing pushed; a lapsed one\n" +
			"of yours is renewed. It takes no footprint, take-over, release or admission,\n" +
			"and no release subject, which is renewed by reserving it again.\n\n" +
			"A reservation, a renewal and a take-over consult the embargo store on this\n" +
			"machine before anything is pushed, as an announcement does: a record the store\n" +
			"holds, or a footprint naming something under embargo, is refused (exit 2) with\n" +
			"nothing pushed, and so is the act when a store cannot be read, naming that\n" +
			"store. A release does not consult it. A build's and a drain's reservations\n" +
			"consult it too.\n\n" +
			"The holder is named by your holder id: h_ and 32 random lower-case hex\n" +
			"characters, minted the first time one is needed into " + abcdhome.Display("holder-id") + "\n" +
			"(owner-only) and kept. No trailer and no branch name abcd pushes carries your\n" +
			"GitHub login. Each commit's author and committer fields carry your git\n" +
			"identity when it is a person's; when it is unset or a machine's, they carry the\n" +
			"GitHub account the token resolves to, by its login and no-reply address. Holds\n" +
			"already pushed under your login are not rewritten. A fresh\n" +
			"mint says so once on stderr: holds made under an earlier id of yours read as\n" +
			"someone else's until they lapse. ABCD_HOLDER_ID, when set, is your id instead,\n" +
			"read before the file and never written to it: set it to the id --holder prints\n" +
			"in a hosted or ephemeral session's own settings, whose home is not kept; set to\n" +
			"anything but one id, every act refuses. A holder-id file another account owns\n" +
			"or could write, or one that holds no id, is refused, never replaced. A\n" +
			"reservation under an id listed in\n" +
			abcdhome.Display("holder-ids") + " (one per line, # comments; the ids your other\n" +
			"machines and accounts print with --holder) is yours too, from another copy.\n" +
			"Write the GitHub login of the account an id is yours on after it, on its line\n" +
			"(h_<32 hex> <login>), and a release's commit naming that id counts only when\n" +
			"that account pushed it; an id with no login beside it is held to your own\n" +
			"login, as your other home under the same login pushes it, so abcd reads a\n" +
			"release end from it, and acts on its withdrawals, only when your own login\n" +
			"pushed the reservation that recorded them. The login is read on this machine\n" +
			"only and never pushed. A holder-ids file the guarded read refuses (another\n" +
			"account owns or could write it, it is not a regular file, it is too large or a\n" +
			"line is malformed) refuses every act; --holder, abcd peers and abcd status read\n" +
			"it as declaring no id, and each says so in one line on stderr naming the class\n" +
			"of the refusal, never its contents (holder_ids_refused in --json).\n\n" +
			"abcd still works out your GitHub username, which is never pushed, from the first\n" +
			"of these that names it: user.email, when it is a GitHub no-reply address;\n" +
			"reservation.github_username in the machine configuration (the repository's own\n" +
			"configuration is never read for it); and the account this session's own GitHub\n" +
			"token belongs to, which takes one call to GitHub's user endpoint, through gh. A\n" +
			"reservation made before the holder id names that username, and is still yours.\n" +
			"When git's identity is not a person's (unset, or a machine's), the token alone\n" +
			"names the account, that account authors the reservation commit, and the\n" +
			"identity git had is shown nowhere. The checkout must have its local tier\n" +
			"(.abcd/.work.local/), where this copy's key is kept. `abcd peers --list` lists\n" +
			"every reservation.\n\n" +
			"--holder prints the account an act from this checkout would reserve as and the\n" +
			"source that named it (git, config or token), then your holder id, where it\n" +
			"comes from, and any ids declared as yours, or its --json document. It may make that\n" +
			"one call to the user endpoint in two cases: git's identity is a person's but\n" +
			"carries neither a GitHub no-reply address nor a machine key; or git's identity\n" +
			"is not a person's (unset, or a machine's), when the machine key is skipped. It\n" +
			"takes no record id and no other flag, reserves and pushes nothing, and writes\n" +
			"only the holder id, when none is kept yet. It exits 0 when the account and the\n" +
			"holder id are known and 2 when not.\n\n" +
			"Exit 0 when the act reached origin (or a release was already made); exit 3 when\n" +
			"the record is held by someone else or by your other copy, so back off; exit 2\n" +
			"on every other refusal and failure. Nothing is pushed on a refusal, and a failed\n" +
			"push leaves no reservation and nothing in the checkout.\n\n" +
			"--sweep lists the spent reservation branches on origin and, with --apply, deletes\n" +
			"them, each with a lease on the exact tip it judged, so a branch re-reserved\n" +
			"meanwhile survives. A branch is spent when its tip has settled, its lease past\n" +
			"the five-minute margin included (a plain release, or a hand-back on a finished\n" +
			"record, at once, at the next sweep; any other tip only once untouched for\n" +
			"--older-than days, default 7, at least 1),\n" +
			"and either its record is resolved, won't-fixed, shipped or superseded\n" +
			"on origin's default branch, or every commit on it is a reservation or a plain\n" +
			"release, whether or not any is a release, since a lapsed lease already lets any\n" +
			"session take the record over. A hand-back on a record still open, a commit of\n" +
			"a kind the sweep cannot classify, a history it cannot read to its root, and an\n" +
			"unreadable tip keep the branch.\n" +
			"--sweep without --apply is the dry run --apply needs: --apply refuses with\n" +
			"dry-run/required, deleting nothing, unless that dry run of the same call ran in\n" +
			"this checkout within the last 30 minutes and judged the same branches spent at\n" +
			"the same tips as --apply's own fetch does; one dry run admits one --apply.\n" +
			"The reservations ruleset lets only its bypass actor delete these branches, so\n" +
			"the scheduled reservation-sweep workflow is what applies it; anyone else's\n" +
			"--apply is refused by origin. It takes no record id and no other flag; exit 0\n" +
			"when it ran (a branch that moved since it was judged is kept, not a failure),\n" +
			"exit 2 when it could not run or origin refused a deletion.",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := sweep.args(cmd, args); err != nil || sweep.on {
				return err
			}
			if holder {
				var with []string
				if len(args) > 0 {
					with = append(with, "record id")
				}
				for _, f := range []string{"footprint", "take-over", "lease", "release", "admit", "renew"} {
					if cmd.Flags().Changed(f) {
						with = append(with, "--"+f)
					}
				}
				if len(with) > 0 {
					return refused(2, refusal.UsageFlagConflict, "abcd reserve: --holder takes no "+strings.Join(with, ", ")+"; nothing was reserved")
				}
				return nil
			}
			switch len(args) {
			case 0:
				return refused(2, refusal.UsageMissingArgument, "abcd reserve: name the issue or intent to reserve (abcd reserve <record-id> --footprint <path>), or the release being cut (abcd reserve rel-vX.Y.Z); `abcd peers --list` lists the reservations; nothing was pushed")
			case 1:
				return nil
			}
			return refused(2, refusal.UsageExtraArgument, "abcd reserve: takes one record id, not "+fmt.Sprint(len(args))+"; nothing was pushed")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if sweep.on {
				return runReserveSweep(cmd, args, *asJSON, sweep)
			}
			if holder {
				return runReserveHolder(cmd.OutOrStdout(), cmd.ErrOrStderr(), *asJSON)
			}
			for _, lone := range []struct {
				flag string
				on   bool
				// lease is true for a flag that may name a --lease.
				lease bool
			}{{"--release", release, false}, {"--admit", cmd.Flags().Changed("admit"), false}, {"--renew", renew, true}} {
				if !lone.on {
					continue
				}
				var with []string
				for _, f := range []string{"footprint", "take-over", "lease", "release", "admit", "renew"} {
					if f == "lease" && lone.lease {
						continue
					}
					if "--"+f != lone.flag && cmd.Flags().Changed(f) {
						with = append(with, "--"+f)
					}
				}
				if len(with) > 0 {
					return refused(2, refusal.UsageFlagConflict, "abcd reserve: "+lone.flag+" takes no "+strings.Join(with, ", ")+"; nothing was pushed")
				}
			}
			if renew && strings.HasPrefix(args[0], "rel-") {
				return refused(2, refusal.ReserveInvalidRequest, "abcd reserve: --renew renews an issue or an intent; a release being cut is renewed by reserving it again (abcd reserve "+
					termsafe.Sanitize(args[0])+"); nothing was pushed")
			}
			if cmd.Flags().Changed("admit") && admit <= 0 {
				return refused(2, refusal.UsageInvalidFlagValue, fmt.Sprintf("abcd reserve: --admit takes a pull request number, not %d; nothing was pushed", admit))
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root, err := gitutil.CheckoutRoot(cwd, reserveStore)
			if err != nil {
				return refused(2, refusal.ReserveOutsideCheckout, "abcd reserve: "+err.Error()+"; nothing was pushed")
			}
			if msg := commaJoinedFootprint(root, footprint); msg != "" {
				return refused(2, refusal.UsageInvalidFlagValue, msg)
			}
			noteMachineHome(cmd.ErrOrStderr(), "abcd reserve")
			req := claim.Request{Record: args[0], Footprint: footprint, Lease: leaseFor,
				TakeOver: takeOver, Release: release, Admit: admit, WarnOwnOverlap: true}
			if renew {
				req = claim.Request{Record: args[0], Lease: leaseFor, Renew: true, AnyWorktree: true}
			}
			res, err := claim.Reserve(root, req, claim.Options{Embargo: reserveEmbargoCheck, ForgeUser: reserveForgeUser})
			if err != nil {
				return reserveRefusal(err)
			}
			out := reserveView(res)
			noteReleaseFreeze(root, res, &out)
			if err := render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) { renderReserve(w, out) }); err != nil {
				return err
			}
			if !*asJSON {
				for _, line := range out.warnings {
					fmt.Fprintf(cmd.ErrOrStderr(), "abcd reserve: warning: %s\n", line)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&footprint, "footprint", nil, "a repository-relative path the work will change; repeat once per path (never split on commas)")
	cmd.Flags().BoolVar(&takeOver, "take-over", false, "move your own live reservation from another copy to this one")
	cmd.Flags().DurationVar(&leaseFor, "lease", 0, "how long the reservation holds, from 1m to 24h (default 2h, or 24h for a release)")
	cmd.Flags().BoolVar(&release, "release", false, "release your reservation from this copy by pushing a tombstone")
	cmd.Flags().IntVar(&admit, "admit", 0, "on a release reservation, from the copy cutting it: re-arm this withdrawn pull request and record it admitted")
	cmd.Flags().BoolVar(&renew, "renew", false, "renew your own reservation with the footprint it records, from any worktree of this checkout")
	cmd.Flags().BoolVar(&holder, "holder", false, "say which GitHub account an act would reserve as, and from where, and your holder id; reserves nothing")
	sweep = addSweepFlags(cmd)
	return cmd
}

// holderIDScope is what the holder id does and does not keep out of what abcd
// pushes, the same words the help and the brief use.
const holderIDScope = "no trailer and no branch name abcd pushes carries your login; " +
	"each commit's author and committer carry your git identity when it is a person's, otherwise the token account's login and no-reply address, " +
	"and holds already pushed are not rewritten"

// reserveHolderOutput is `reserve --holder`'s document: the account and the
// source that named it, as before, with the holder id what abcd pushes names
// the person by, where it is kept, and the ids the person declares as theirs
// too. None of it is pushed.
type reserveHolderOutput struct {
	claim.Holder
	HolderID          string   `json:"holder_id"`
	HolderIDFrom      string   `json:"holder_id_from"`
	HolderIDFile      string   `json:"holder_id_file"`
	DeclaredHolderIDs []string `json:"declared_holder_ids"`
	DeclaredIDsFile   string   `json:"declared_holder_ids_file"`
	// HolderIDsRefused is the class of the refusal of the declared ids'
	// file when the guarded read refused it, so none of its ids is read
	// (claim.HolderIDsRefusedLine); absent when it was read or is absent.
	HolderIDsRefused string `json:"holder_ids_refused,omitempty"`
}

// runReserveHolder is `reserve --holder`: the account a reservation act from
// this checkout would be made as, the source that named it, and the holder id
// the act would push in its place. It writes only the holder id, minted when
// none is kept yet; when git's identity names no holder it may ask the
// forge's user endpoint once, as the act itself would.
func runReserveHolder(w, errw io.Writer, asJSON bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := gitutil.CheckoutRoot(cwd, reserveStore)
	if err != nil {
		return refused(2, refusal.ReserveOutsideCheckout, "abcd reserve: "+err.Error()+"; nothing was reserved")
	}
	noteMachineHome(errw, "abcd reserve")
	o := claim.Options{ForgeUser: reserveForgeUser}
	h, err := claim.ResolveHolder(root, o)
	if err != nil {
		return refused(2, refusal.ReserveUnknownHolder, "abcd reserve: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	self, err := claim.OwnSelf(h.Login, o)
	if err != nil {
		return refused(2, refusal.ReserveUnknownHolder, "abcd reserve: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	from, where := claim.HolderIDFile, "kept in "+claim.HolderIDFile
	if self.FromEnv {
		from, where = claim.HolderIDEnv, "from "+claim.HolderIDEnv
	}
	out := reserveHolderOutput{Holder: h, HolderID: self.ID, HolderIDFrom: from, HolderIDFile: claim.HolderIDFile,
		DeclaredHolderIDs: append([]string{}, self.Declared...), DeclaredIDsFile: claim.DeclaredHolderIDsFile, HolderIDsRefused: self.HolderIDsRefused}
	noteHolderIDsRefused(errw, "abcd reserve", self.HolderIDsRefused)
	return render(w, asJSON, out, func(w io.Writer) {
		fmt.Fprintf(w, "would reserve as %s (from %s)\n", h.Login, h.Source)
		fmt.Fprintf(w, "holder id: %s (%s); %s\n", self.ID, where, holderIDScope)
		if len(self.Declared) > 0 {
			fmt.Fprintf(w, "also yours: %s (declared in %s)\n", strings.Join(self.Declared, ", "), claim.DeclaredHolderIDsFile)
		}
	})
}

// reserveRefusal maps the core's two refusal classes to their exit codes: the
// back-off (the record is held) exits 3, as `implement claim`'s contention
// does, and every other refusal exits 2. Each message already says nothing
// was pushed or no reservation was made, and quotes git's reason with the home
// directory redacted.
func reserveRefusal(err error) error {
	msg := "abcd reserve: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
	var capErr *claim.CapError
	var notHeld *claim.NotHeld
	var fetch *claim.FetchError
	var push *claim.PushError
	switch {
	case errors.Is(err, claim.ErrBackOff):
		return refused(3, refusal.ReserveAlreadyHeld, msg)
	case errors.As(err, &capErr):
		return refused(2, refusal.ReserveExceededCap, msg)
	case errors.As(err, &notHeld):
		return refused(2, refusal.ReserveNotHeld, msg)
	case errors.As(err, &fetch), errors.As(err, &push):
		return refused(2, refusal.ReserveUnreachableOrigin, msg)
	case errors.Is(err, claim.ErrRefused):
		return refused(2, refusal.ReserveInvalidRequest, msg)
	}
	return refused(2, refusal.ReserveInvalidRequest, msg+"; no reservation was made")
}

// reserveView is a result as a surface shows it: times in RFC 3339 UTC, every
// value a writer chose sanitised for the terminal.
func reserveView(res claim.Result) reserveOutput {
	out := reserveOutput{Act: res.Act, Record: res.Record, Holder: res.Holder, Copy: res.Copy, HeldFrom: termsafe.Sanitize(res.HeldFrom),
		Footprint: make([]string, 0, len(res.Footprint)), ClaimedAt: rfc3339(res.ClaimedAt),
		EffectiveExpiry: rfc3339(res.ExpiresAt), Commit: res.Commit,
		DerivedUnchecked: termsafe.Sanitize(fsutil.RedactHome(res.DerivedUnchecked)),
		ForkUnchecked:    termsafe.Sanitize(fsutil.RedactHome(res.ForkUnchecked)),
		ForkAllowed:      termsafe.Sanitize(res.ForkAllowed)}
	for _, f := range res.Footprint {
		out.Footprint = append(out.Footprint, termsafe.Sanitize(f))
	}
	if r := res.Replaced; r != nil {
		out.Replaced = &reserveReplaced{Holder: r.Holder, Copy: r.Copy, YourCopy: termsafe.Sanitize(r.YourCopy), Commit: r.Commit,
			EffectiveExpiry: rfc3339(r.EffectiveExpiry), Unreadable: r.Unreadable}
	}
	if h := res.HandedBack; h != nil {
		out.HandedBack = &reserveHandedBack{Kind: termsafe.Sanitize(h.Kind), Holder: termsafe.Sanitize(h.Holder), At: rfc3339(h.At)}
		out.note = termsafe.Sanitize(h.Note(res.Record))
	}
	if h := res.HandBackKept; h != nil {
		out.HandBackKept = &reserveHandedBack{Kind: termsafe.Sanitize(h.Kind), Holder: termsafe.Sanitize(h.Holder), At: rfc3339(h.At)}
		out.note = termsafe.Sanitize(h.KeptNote(res.Record))
	}
	out.HandBackUnpublished = termsafe.Sanitize(fsutil.RedactHome(res.HandBackUnpublished))
	out.GeneratedUnread = termsafe.Sanitize(fsutil.RedactHome(res.GeneratedUnread))
	for _, o := range res.OwnOverlap {
		out.OwnOverlap = append(out.OwnOverlap, reserveOwnOverlap{Path: termsafe.Sanitize(o.Path), Record: termsafe.Sanitize(o.Record),
			EffectiveExpiry: rfc3339(o.Expiry), Copy: termsafe.Sanitize(o.Copy), CopyUnread: termsafe.Sanitize(o.CopyUnread)})
		out.warnings = append(out.warnings, o.Warning())
	}
	out.Withdrew, out.Withdrawals, out.Stranded, out.Unpaired = res.Withdrew, res.Withdrawals, res.Stranded, res.Unpaired
	out.Admitted, out.Settles = res.Admitted, res.Settles
	out.ForgeUnchecked = termsafe.Sanitize(fsutil.RedactHome(res.ForgeUnchecked))
	for _, f := range res.ForgeFailures {
		f.Reason = termsafe.Sanitize(fsutil.RedactHome(f.Reason))
		out.ForgeFailures = append(out.ForgeFailures, f)
		out.warnings = append(out.warnings, f.Line())
	}
	if out.ForgeUnchecked != "" {
		out.warnings = append(out.warnings, out.ForgeUnchecked)
	}
	for i, st := range out.Settles {
		st.Failed = termsafe.Sanitize(fsutil.RedactHome(st.Failed))
		for j, f := range st.Failures {
			st.Failures[j].Reason = termsafe.Sanitize(fsutil.RedactHome(f.Reason))
			out.warnings = append(out.warnings, st.Failures[j].Line())
		}
		if st.Failed != "" {
			out.warnings = append(out.warnings, st.Failed)
		}
		out.Settles[i] = st
	}
	for _, g := range res.GeneratedShared {
		out.GeneratedShared = append(out.GeneratedShared, reserveGeneratedShare{Path: termsafe.Sanitize(g.Path), Record: termsafe.Sanitize(g.Record)})
	}
	for _, d := range res.Directories {
		out.DirectoryFootprint = append(out.DirectoryFootprint, reserveDirectory{Path: termsafe.Sanitize(d.Path),
			TrackedFiles: d.Files, On: termsafe.Sanitize(d.On)})
		out.warnings = append(out.warnings, d.Warning())
	}
	for _, p := range res.Dropped {
		out.DroppedFootprint = append(out.DroppedFootprint, termsafe.Sanitize(p))
	}
	if len(res.Dropped) > 0 {
		out.warnings = append(out.warnings, claim.DroppedLine(res.Dropped))
	}
	return out
}

func rfc3339(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

// renderReserve is the text form: one line saying what was done, then the
// footprint, then what a take-over replaced, a skipped check and the hand-back
// the reservation was made over, each when there is one.
func renderReserve(w io.Writer, out reserveOutput) {
	switch out.Act {
	case claim.ActReserved:
		fmt.Fprintf(w, "abcd reserve: reserved %s for %s from this copy until %s\n", out.Record, out.Holder, out.EffectiveExpiry)
	case claim.ActRenewed:
		from := "this copy"
		if out.HeldFrom != "" {
			from = out.HeldFrom
		}
		fmt.Fprintf(w, "abcd reserve: renewed %s for %s from %s until %s\n", out.Record, out.Holder, from, out.EffectiveExpiry)
	case claim.ActTakenOver:
		fmt.Fprintf(w, "abcd reserve: took over %s for %s from this copy until %s\n", out.Record, out.Holder, out.EffectiveExpiry)
	case claim.ActReleased:
		fmt.Fprintf(w, "abcd reserve: released %s\n", out.Record)
	case claim.ActAlreadyReleased:
		fmt.Fprintf(w, "abcd reserve: %s was already released; nothing was pushed\n", out.Record)
	case claim.ActAdmitted:
		if a := out.Admitted; a != nil {
			fmt.Fprintf(w, "abcd reserve: admitted #%d into %s, re-armed (%s) at %s; renewed until %s\n", a.Number, out.Record, a.Form, shortCommit(a.Head), out.EffectiveExpiry)
		}
	}
	if len(out.Withdrew) > 0 {
		parts := make([]string, len(out.Withdrew))
		for i, wd := range out.Withdrew {
			parts[i] = fmt.Sprintf("#%d (%s at %s)", wd.Number, wd.Form, shortCommit(wd.Head))
		}
		fmt.Fprintf(w, "  withdrew: %s; each is re-armed when the release ends, or now with --admit <pr>\n", strings.Join(parts, ", "))
	}
	for _, st := range out.Settles {
		for _, wd := range st.Settled {
			fmt.Fprintf(w, "  %s\n", claim.SettledLine(st.Subject, wd))
		}
		for _, line := range st.Notes() {
			fmt.Fprintf(w, "  note: %s\n", line)
		}
	}
	if len(out.Stranded) > 0 {
		// A reserve act resolves the person's GitHub login or refuses before
		// it pushes anything, so the login is known whenever it strands one.
		fmt.Fprintf(w, "  note: %s\n", claim.StrandedNote(out.Record, out.Stranded, out.Holder, true, out.Act == claim.ActReleased))
		if l := claim.UnpairedLine(out.Unpaired); l != "" {
			fmt.Fprintf(w, "  note: %s\n", l)
		}
	}
	if len(out.Footprint) > 0 && out.Act != claim.ActAlreadyReleased {
		quoted := make([]string, len(out.Footprint))
		for i, f := range out.Footprint {
			quoted[i] = fmt.Sprintf("%q", f)
		}
		fmt.Fprintf(w, "  footprint: %s\n", strings.Join(quoted, ", "))
	}
	if r := out.Replaced; r != nil {
		switch {
		case r.Unreadable != "":
			fmt.Fprintf(w, "  replaced: the unreadable reservation %s (%s), held until %s\n", shortCommit(r.Commit), r.Unreadable, r.EffectiveExpiry)
		case r.Copy == claim.CopyAnother:
			fmt.Fprintf(w, "  replaced: %s, which held it until %s\n", r.YourCopy, r.EffectiveExpiry)
		default:
			fmt.Fprintf(w, "  replaced: %s's reservation, which lapsed at %s\n", r.Holder, r.EffectiveExpiry)
		}
	}
	if out.DerivedUnchecked != "" {
		fmt.Fprintf(w, "  not checked: whether %s is already finished on origin's default branch (%s)\n", out.Record, out.DerivedUnchecked)
	}
	if out.ForkUnchecked != "" {
		fmt.Fprintf(w, "  %s\n", claim.ForkUncheckedLine(out.ForkUnchecked))
	}
	if out.ForkAllowed != "" {
		fmt.Fprintf(w, "  %s\n", claim.ForkAllowedLine(out.ForkAllowed))
	}
	if out.note != "" {
		fmt.Fprintf(w, "  note: %s\n", out.note)
	}
	if out.HandBackUnpublished != "" {
		fmt.Fprintf(w, "  no hand-back: %s\n", out.HandBackUnpublished)
	}
	for _, g := range out.GeneratedShared {
		fmt.Fprintf(w, "  shared: %s\n", claim.GeneratedShare{Path: g.Path, Record: g.Record}.Line())
	}
	if out.GeneratedUnread != "" {
		fmt.Fprintf(w, "  %s\n", claim.GeneratedUnreadLine(out.GeneratedUnread))
	}
	if f := out.Freeze; f != nil {
		when := "noted now, at " + rfc3339(f.At)
		if out.FreezeKept {
			when = "kept, noted at " + rfc3339(f.At)
		}
		fmt.Fprintf(w, "  freeze: %s, %s, %s; `abcd launch ship` cuts from it and refuses a later default branch without --refreeze <reason>\n",
			shortCommit(f.Commit), strings.TrimPrefix(f.Branch, "refs/remotes/"), when)
	}
}

func shortCommit(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// noteMachineHome puts on stderr, prefixed by verb, the one line saying the
// process's HOME lies inside a git working tree and so is not read as this
// machine's layer (layered.MachineRoots), the home claim's readers are given.
// It writes nothing for any other home.
func noteMachineHome(w io.Writer, verb string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	if _, note := layered.MachineRoots(home); note != "" {
		fmt.Fprintln(w, verb+": "+termsafe.Sanitize(fsutil.RedactHome(note)))
	}
}

// commaJoinedFootprint refuses a --footprint value that joins two or more
// paths with commas and names no path in the checkout (iss-2611260633438543):
// the flag takes one path per use, so such a value would be stored as one
// path named with a comma that no overlap check ever matches. A path whose
// own name holds a comma, and exists, passes; a value that names one path and
// a stray comma is refused as well, since it would be stored with the comma.
// It returns the refusal's text, naming the repeated-flag form with each path
// quoted for the shell, or "" when every value is one path.
func commaJoinedFootprint(root string, footprint []string) string {
	for _, v := range footprint {
		if !strings.Contains(v, ",") {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(v))); err == nil {
			continue
		}
		var parts []string
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			return "abcd reserve: --footprint " + strconv.Quote(termsafe.Sanitize(v)) +
				" names no path, only commas; name each path with its own flag; nothing was pushed"
		}
		quoted := make([]string, len(parts))
		for i, part := range parts {
			quoted[i] = shellquote.Single(part)
		}
		return "abcd reserve: --footprint takes one path per use, and " + strconv.Quote(termsafe.Sanitize(v)) +
			" joins it with commas; name each path with its own flag: --footprint " +
			termsafe.Sanitize(strings.Join(quoted, " --footprint ")) + "; nothing was pushed"
	}
	return ""
}
