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
				"its key is not stored or cannot be read; the --out path already exists; the\n" +
				"material is over the cap; or the secret scanner cannot run. Nothing was sent and\n" +
				"no return was written. Fix what it names and run it again.",
			Next:     NoNext,
			RaisedBy: []string{"abcd land review"},
		},
	)
}
