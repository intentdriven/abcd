package refusal

// codes_landreview.go — the code of `abcd land review <provider>`
// (iss-2612181439175637).

const (
	LandReviewRefused Code = "land-review/refused"
)

func init() {
	register(
		Entry{
			Code:    LandReviewRefused,
			Summary: "the review was refused before anything was sent to the provider, and the message says why",
			Explanation: "The call named a provider, a model or a return path the machine's\n" +
				"configuration does not hold, the branch had nothing to review, a credential the\n" +
				"provider needs could not be read, or the change carried a file whose text may not\n" +
				"be sent. The message names which. Nothing was sent and no return was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd land review"},
		},
	)
}
