package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// announceStore is the noun the checkout resolution names in its refusal.
const announceStore = "the announcement"

// announceAct is the core act the verb drives; a test stands in for it to
// reach a failure no real checkout produces.
var announceAct = claim.Announce

// announceOutput is the --json document of one announcement that went out.
type announceOutput struct {
	Kind      string `json:"kind"`
	Item      string `json:"item"`
	Sender    string `json:"sender"`
	Branch    string `json:"branch"`
	SentAt    string `json:"sent_at"`
	ExpiresAt string `json:"expires_at"`
	Commit    string `json:"commit"`
	Attempts  int    `json:"attempts"`
}

// newAnnounceCommand builds the `announce` verb — the front door onto
// claim.Announce (itd-2609151838312703, spc-2610150728396006): a session posts
// a short fixed-form announcement on the shared remote, which every other
// session, under any account, on any machine or in a hosted session, can read.
// The verb is an agent's, beside `reserve` (the product thinker's ruling of
// 2026-10-15, decision 21).
func newAnnounceCommand(asJSON *bool) *cobra.Command {
	var life time.Duration
	cmd := &cobra.Command{
		Use: "announce <kind> <item>",
		Long: "abcd announce <kind> <item> [--expires-in <duration>]\n\n" +
			"Post a short fixed-form announcement on the shared remote, so every other\n" +
			"session sees what this one is doing. The kind is one of " + strings.Join(claim.AnnouncementKinds, ", ") + ";\n" +
			"the item is the record it concerns (iss-N or itd-N) or a pull request (#N, or\n" +
			"the bare number, since a shell reads #N as a comment). --expires-in sets how\n" +
			"long it stands (default 30m, from 1m to 24h). An announcement carries no free text: a\n" +
			"question points at the item, and the conversation happens there.\n\n" +
			"The announcement is one commit that changes no file on your own status branch,\n" +
			"abcd/status/<your holder id> on the remote named origin (carrying on from\n" +
			"abcd-status/<your holder id> where an older release made only that), carrying the kind,\n" +
			"the item, you as sender (your holder id), this working copy, the time sent and\n" +
			"the expiry. The verb lists the status branches on origin (git ls-remote),\n" +
			"fetches each one named by a holder id or a lower-case GitHub username (the\n" +
			"names announcements had before the holder id, still read), with origin's default\n" +
			"branch, then makes one plain fast-forward push with the repository's hooks\n" +
			"running. A push that lost a race to another of your sessions is rebuilt on the\n" +
			"new tip and pushed again, up to three times; then it says \"not sent\" and why.\n" +
			"Nothing is ever forced.\n\n" +
			"A record must already be on origin's default branch, since an announcement is\n" +
			"public; a record the embargo store on this machine holds is refused, and so is\n" +
			"every announcement when that store cannot be checked. The sender is your holder\n" +
			"id, as reserve's holder is (`abcd reserve --holder` prints it), so no\n" +
			"announcement carries your GitHub login; the account is still worked out as\n" +
			"reserve's is: from user.email when it is a GitHub no-reply address, then\n" +
			"reservation.github_username in the machine configuration, then the session's\n" +
			"forge token, asked whose account it is. When git's identity is not a person's,\n" +
			"the token's account authors the announcement, and the identity git had is\n" +
			"shown nowhere.\n\n" +
			"abcd's own pushes announce first through this same code: abcd land, and a\n" +
			"build or drain lane's landing, post \"merging <item>\" and push only once it is\n" +
			"on origin. A push typed by hand with git push posts no announcement.\n\n" +
			"Exit 0 when the announcement reached origin; exit 2 on every refusal, when it\n" +
			"was not sent, and when a push was made but whether it landed cannot be told.\n" +
			"Nothing is pushed on a refusal except \"not sent\", which follows pushes origin\n" +
			"refused; the unknown outcome says a refused push may still have reached origin.",
		Args: func(_ *cobra.Command, args []string) error {
			switch {
			case len(args) < 2:
				return refused(2, refusal.UsageMissingArgument, "abcd announce: name a kind and an item (abcd announce <kind> <item>), the kind one of "+
					strings.Join(claim.AnnouncementKinds, ", ")+"; nothing was pushed")
			case len(args) > 2:
				return refused(2, refusal.UsageExtraArgument, "abcd announce: takes a kind and an item, and no free text; a question points at the item, "+
					"and the conversation happens there; nothing was pushed")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root, err := gitutil.CheckoutRoot(cwd, announceStore)
			if err != nil {
				return refused(2, refusal.AnnounceOutsideCheckout, "abcd announce: "+err.Error()+"; nothing was pushed")
			}
			res, err := announceAct(root, claim.AnnounceRequest{Kind: args[0], Item: args[1], For: life},
				claim.Options{Embargo: announceEmbargoCheck, ForgeUser: reserveForgeUser})
			if err != nil {
				return announceRefusal(err)
			}
			out := announceOutput{Kind: res.Kind, Item: res.Item, Sender: res.Sender, Branch: res.Branch,
				SentAt: rfc3339(res.SentAt), ExpiresAt: rfc3339(res.ExpiresAt), Commit: res.Commit, Attempts: res.Attempts}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) { renderAnnounce(w, out, res.ExpiresAt.Sub(res.SentAt)) })
		},
	}
	cmd.Flags().DurationVar(&life, "expires-in", 0, "how long the announcement stands, from 1m to 24h (default 30m)")
	return cmd
}

// announceRefusal maps a failed announcement to exit 2, as reserveRefusal
// does. A refusal already says what became of the push (nothing pushed, no
// announcement sent, or not sent and why), so it is passed through; any other
// failure is told what the core counted: nothing was pushed when no push was
// tried, and otherwise that the pushes were refused but one may still have
// reached origin, so the branch is looked at before announcing again.
func announceRefusal(err error) error {
	msg := "abcd announce: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
	var notPublic *claim.NotPublicError
	var notSent *claim.NotSentError
	var fetch *claim.FetchError
	switch {
	case errors.As(err, &notPublic):
		return refused(2, refusal.AnnounceNotPublic, msg)
	case errors.As(err, &notSent), errors.As(err, &fetch):
		return refused(2, refusal.AnnounceUnreachableOrigin, msg)
	case errors.Is(err, claim.ErrRefused):
		return refused(2, refusal.AnnounceInvalidRequest, msg)
	}
	var ae *claim.AnnounceError
	if errors.As(err, &ae) && ae.Pushes > 0 {
		branch := termsafe.Sanitize(ae.Branch)
		pushes := fmt.Sprintf("%d earlier pushes", ae.Pushes)
		if ae.Pushes == 1 {
			pushes = "1 earlier push"
		}
		return refused(2, refusal.AnnounceUnreachableOrigin, fmt.Sprintf("%s; not sent as far as git reported, but origin refused %s to %s "+
			"and a refused push may still have reached it: fetch origin and look at %s before announcing again", msg, pushes, branch, branch))
	}
	return refused(2, refusal.AnnounceUnreachableOrigin, msg+"; not sent, and nothing was pushed")
}

// announceEmbargoCheck is the embargo check an announcement is held to (C5),
// the one abcd's own pushes announce through too.
var announceEmbargoCheck claim.EmbargoCheck = embargo.AnnouncementCheck

// renderAnnounce is the text form: one line saying what went out, as whom, on
// which branch, and until when.
func renderAnnounce(w io.Writer, out announceOutput, life time.Duration) {
	fmt.Fprintf(w, "abcd announce: sent %q as %s on %s, standing until %s (%s)\n",
		out.Kind+" "+out.Item, out.Sender, out.Branch, out.ExpiresAt, life)
}
