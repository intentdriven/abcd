package refusal

// codes_decide.go — the codes of the verbs that record a judgement: decide and
// ideate (spc-2610301431108175 step 3).

const (
	// decide's own refusals.
	DecideOutsideCheckout   Code = "decide/outside-checkout"
	DecideMissingSharedTier Code = "decide/missing-shared-tier"
	DecideInvalidText       Code = "decide/invalid-text"
	// decide accept's refusals (iss-2610040758569116).
	DecideUnknownADR   Code = "decide/unknown-adr"
	DecideNotProposed  Code = "decide/not-proposed"
	DecideNoAcceptor   Code = "decide/no-acceptor"
	DecideMalformedADR Code = "decide/malformed-adr"
	// decide --reviewed's refusals (spc-2610040741034208 step 6, D39).
	DecidePersonOnly      Code = "decide/person-only"
	DecideUnknownDecision Code = "decide/unknown-decision"
	DecideAlreadyReviewed Code = "decide/already-reviewed"

	// ideate's own refusals.
	IdeateOutsideCheckout   Code = "ideate/outside-checkout"
	IdeateInvalidVerdict    Code = "ideate/invalid-verdict"
	IdeateShallowCheckout   Code = "ideate/shallow-checkout"
	IdeateMissingRootCommit Code = "ideate/missing-root-commit"
)

func init() {
	register(
		Entry{
			Code:        DecideOutsideCheckout,
			Summary:     "the decision record is per-repository, and this call was made outside a checkout",
			Explanation: outsideCheckout,
			Next:        NoNext,
			RaisedBy:    []string{"abcd decide"},
		},
		Entry{
			Code:    DecideMissingSharedTier,
			Summary: "the repository has no shared working tier to keep the decision in",
			Explanation: "A decision is kept under .abcd/work/decisions/, and this repository has no\n" +
				".abcd/work/. `abcd ahoy install` lays the tiers out; nothing was recorded.",
			Next:     "abcd ahoy install",
			RaisedBy: []string{"abcd decide"},
		},
		Entry{
			Code:    DecideInvalidText,
			Summary: "the text or title has nothing to name a record by",
			Explanation: "A decision's or an ADR's file is named from its text, and the text given is\n" +
				"empty or holds no letter or digit, or the record could not be minted from it:\n" +
				"the refusal says which. Nothing was recorded.",
			Next:     `abcd decide "<text>"`,
			RaisedBy: []string{"abcd decide"},
		},
		Entry{
			Code:    DecideUnknownADR,
			Summary: "the id given is not an adr id, or names no record in the decision store",
			Explanation: "decide accept takes the id of one architecture decision record, adr-N or\n" +
				"adr-<yymmddHHMMSS><rrrr>, and the id given is neither, or no record under\n" +
				".abcd/development/decisions/adrs/ carries it. Nothing was written.",
			Next:     "abcd decide accept <adr-id>",
			RaisedBy: []string{"abcd decide accept"},
		},
		Entry{
			Code:    DecideNotProposed,
			Summary: "only a proposed decision record is accepted, and this one is not proposed",
			Explanation: "The record is already accepted, superseded or deprecated, so there is nothing\n" +
				"to accept, and accepting it again would overwrite the stamp that says who\n" +
				"accepted it and when. The refusal names the status it found. Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd decide accept"},
		},
		Entry{
			Code:    DecideNoAcceptor,
			Summary: "git has no author name here to stamp as the one accepting or reviewing the decision",
			Explanation: "decide accept stamps accepted_by, and decide --reviewed stamps reviewed_by, with\n" +
				"the checkout's git author name, the name a commit of the change would carry, and\n" +
				"none is set, or it is blank or carries a control character. Set user.name and run\n" +
				"it again. Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd decide", "abcd decide accept"},
		},
		Entry{
			Code:    DecideMalformedADR,
			Summary: "the decision record's frontmatter cannot be rewritten safely",
			Explanation: "The record has no frontmatter block, a key that appears twice, no status key,\n" +
				"an id that does not match its filename, or a proposed status already carrying an\n" +
				"accepted_by or accepted_at stamp. The refusal names which. Mend the record by\n" +
				"hand, then accept it. Nothing was written.",
			Next:     "abcd decide accept <adr-id>",
			RaisedBy: []string{"abcd decide accept"},
		},
		Entry{
			Code:    DecidePersonOnly,
			Summary: "marking a decision reviewed is a person's act, typed at a terminal, and a check of it failed",
			Explanation: "decide --reviewed writes its mark only when the away record does not hold (and\n" +
				"can be read), the process is no part of a run, no agent abcd launched and no agent\n" +
				"host's session, standard input and output are both a terminal, and the person\n" +
				"types the decision's id back when it is shown. The refusal names the check that\n" +
				"failed; back from away, `abcd mode back` ends the away record. No flag answers for\n" +
				"the person. Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd decide"},
		},
		Entry{
			Code:    DecideUnknownDecision,
			Summary: "the id given is not a decision id, or names no decision record the folder's reader reads",
			Explanation: "decide --reviewed takes the id of one decision, dcn-<digits>, and the id given\n" +
				"is not one, or no record under .abcd/work/decisions/ carries it, or the record\n" +
				"that does cannot be read as one: the refusal says which. `abcd decide` lists the\n" +
				"decisions. Nothing was written.",
			Next:     "abcd decide",
			RaisedBy: []string{"abcd decide"},
		},
		Entry{
			Code:    DecideAlreadyReviewed,
			Summary: "the decision is already marked reviewed, and a mark is never overwritten",
			Explanation: "The record carries a review mark, who marked it and when, and marking it again\n" +
				"would overwrite the stamp that says so. The refusal names the mark it found.\n" +
				"Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd decide"},
		},
		Entry{
			Code:        IdeateOutsideCheckout,
			Summary:     "a verdict is filed per repository, and this call was made outside a checkout",
			Explanation: outsideCheckout,
			Next:        NoNext,
			RaisedBy:    []string{"abcd ideate record"},
		},
		Entry{
			Code:    IdeateInvalidVerdict,
			Summary: "the verdict given cannot be read or recorded as it stands",
			Explanation: "The verdict file is unreadable, is not the verdict JSON the admission gauntlet\n" +
				"writes, or does not fit the idea named: the refusal names the first part that\n" +
				"is wrong. Nothing was written; --dry-run checks a verdict without writing.",
			Next:     "abcd explain ideate record",
			RaisedBy: []string{"abcd ideate record"},
		},
		Entry{
			Code:    IdeateShallowCheckout,
			Summary: "the checkout is shallow, so the root commit a verdict is filed under is missing",
			Explanation: "A verdict is filed under the repository's root commit, which a shallow clone\n" +
				"does not hold, or whether the clone is shallow could not be read. Fetch the full\n" +
				"history (git fetch --unshallow), then record. Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd ideate record"},
		},
		Entry{
			Code:    IdeateMissingRootCommit,
			Summary: "the repository has no root commit yet to file a verdict under",
			Explanation: "A verdict is filed under the repository's root commit, and the repository has\n" +
				"no commit yet, or its root commit could not be read. Commit first, then record.\n" +
				"Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd ideate record"},
		},
	)
}
