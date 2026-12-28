package refusal

// codes_landreview.go — the code of `abcd land review <provider>`
// (iss-2612181439175637).

const (
	LandReviewRefused Code = "land/review-refused"
)

func init() {
	register(
		Entry{
			Code:    LandReviewRefused,
			Summary: "the review was refused before anything was sent to the provider, and the message says why",
			Explanation: "The review was refused before anything was sent, and the message names which of\n" +
				"these it was: the call was made outside a checkout, at a detached HEAD, on the\n" +
				"default branch or in a repository that tracks none, with uncommitted changes, or\n" +
				"with nothing beyond the default branch to review; the provider is unknown on this\n" +
				"machine or declared by the repository, the model is not one its block lists, or\n" +
				"its key is not stored or cannot be read; the --out path already exists, or\n" +
				"--first-byte-wait is outside its bounds; a file of the change cannot be sent as\n" +
				"text, or is named like one that holds a secret; the material is over the cap or\n" +
				"holds the run's section marker; a scan setting on disk is not what the branch's\n" +
				"base commit holds, or a folder above one is a symbolic link; the secret scanner\n" +
				"cannot run; it finds what looks like part of a private key, so only a local\n" +
				"reviewer can take the branch;\n" +
				"it finds what masking cannot clear, or a secret in a part that is not sent; the\n" +
				"private names list or the embargo check refuses the change or cannot run; the\n" +
				"record of the call cannot be written; or the run was stopped. Nothing was sent\n" +
				"and no return was written. Fix what it names and run it again.",
			Next:     NoNext,
			RaisedBy: []string{"abcd land review"},
		},
	)
}
