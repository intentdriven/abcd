package refusal

// codes_disembark.go — the codes of `abcd disembark` (iss-2611040555097951).

const (
	DisembarkLaterWork Code = "disembark/later-work"
)

func init() {
	register(
		Entry{
			Code:    DisembarkLaterWork,
			Summary: "packing over that lifeboat would remove what packing cannot make again",
			Explanation: "A pack replaces the whole lifeboat folder, and the one at the destination holds\n" +
				"a press release, principles, a review, graveyard lessons, or a file or folder\n" +
				"of your own: the refusal names each. Nothing was packed. Pack to another\n" +
				"folder to keep them; --replace removes them and reports each one.",
			Next:     "abcd disembark pack <repo> <other-folder>",
			RaisedBy: []string{"abcd disembark pack"},
		},
	)
}
