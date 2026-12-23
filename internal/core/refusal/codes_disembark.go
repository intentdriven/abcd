package refusal

// codes_disembark.go — the codes of `abcd disembark` (iss-2611040555097951).

const (
	DisembarkLaterWork  Code = "disembark/later-work"
	DisembarkMovedAside Code = "disembark/moved-aside"
)

func init() {
	register(
		Entry{
			Code:    DisembarkMovedAside,
			Summary: "no lifeboat stands at the destination, and one moved aside stands beside it",
			Explanation: "A pack replaces a lifeboat by moving it aside under the destination's name\n" +
				"with .abcd-prev- after it. A pack stopped at that moment leaves nothing at the\n" +
				"destination. Nothing was packed: rename the folder the refusal names back to\n" +
				"the destination, or pass --replace to pack anew and leave it where it is.",
			Next:     "abcd disembark pack <repo> <dest> --replace",
			RaisedBy: []string{"abcd disembark pack"},
		},
		Entry{
			Code:    DisembarkLaterWork,
			Summary: "packing over that lifeboat would remove what packing cannot make again",
			Explanation: "A pack replaces the whole lifeboat folder, and the one at the destination holds\n" +
				"a press release, principles, a review, graveyard lessons, a file or folder of\n" +
				"your own, or files of another repository's lifeboat: the refusal names each.\n" +
				"Nothing was packed. Pack to another folder to keep them; --replace removes\n" +
				"them and reports each one.",
			Next:     "abcd disembark pack <repo> <other-folder>",
			RaisedBy: []string{"abcd disembark pack"},
		},
	)
}
