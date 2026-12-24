package refusal

// codes_launch.go — the codes of launch pin, the move of the plugin
// marketplace entry to a published release archive (iss-2612040956085416),
// and of launch receipts write, the writer of a cut's semantic-gate receipts
// (iss-2612130843500460).

const (
	LaunchPinRefused      Code = "launch/pin-refused"
	LaunchOutsideCheckout Code = "launch/outside-checkout"
	LaunchInvalidReturn   Code = "launch/invalid-return"
	LaunchReceiptsRefused Code = "launch/receipts-refused"
)

// launchReceiptsWrite is the command that raises the receipt writer's codes.
const launchReceiptsWrite = "abcd launch receipts write"

func init() {
	register(
		Entry{
			Code:    LaunchPinRefused,
			Summary: "the marketplace entry was not moved: the release, the repository or the served archive does not allow it",
			Explanation: "launch pin moves the plugin marketplace entry to a release's archive once the\n" +
				"release serves it. It refuses when the declared artefact is not a plugin, the\n" +
				"version-location contract does not declare publishes_plugin_archive, no release\n" +
				"can be named (no dated CHANGELOG release, or a --tag that is not vX.Y.Z), the\n" +
				"checkout holds no tag for the release or its commit is not shown to be on\n" +
				"HEAD's first-parent line, the catalog already pins a later release, the served\n" +
				"archive fails the release's own checksums.txt, or a fetch failed. The refusal\n" +
				"names which. Nothing was written; fix what it names and run it again. A tag on\n" +
				"the first-parent line of neither the default branch nor a maintenance branch\n" +
				"must not be pinned: anyone who can push tags may have placed it.",
			Next:     "abcd launch pin --tag <tag>",
			RaisedBy: []string{"abcd launch pin"},
		},
		Entry{
			Code:        LaunchOutsideCheckout,
			Summary:     "a release's receipts belong to one repository, and this call was made outside a checkout",
			Explanation: outsideCheckout,
			Next:        NoNext,
			RaisedBy:    []string{launchReceiptsWrite},
		},
		Entry{
			Code:    LaunchInvalidReturn,
			Summary: "a reviewer's return was not named as <gate>=<file>, or its file could not be read",
			Explanation: "Each required gate's return is given once with --return-json <gate>=<file>, and\n" +
				"the file is read as a regular file within the size a return may carry; standard\n" +
				"input is never read, so a practice run and the real write read the same bytes.\n" +
				"The refusal names the return it could not take. Nothing was written; name each\n" +
				"gate's return file once and run it again.",
			Next:     NoNext,
			RaisedBy: []string{launchReceiptsWrite},
		},
		Entry{
			Code:    LaunchReceiptsRefused,
			Summary: "the receipts could not be composed or kept from the returns and the repository as they stand",
			Explanation: "The writer composes each required gate's receipt for HEAD from its reviewer's\n" +
				"return with the functions the release gate judges with. It refuses a return that\n" +
				"is not the return's strict shape (a floating judge model among them), a return\n" +
				"missing or one the release workflow does not require, a HEAD that is no untagged\n" +
				"roll, a --read or --fix that is not a commit on HEAD's first-parent line, a\n" +
				"repository it cannot read, and a receipt it cannot keep. The refusal names which.\n" +
				"Nothing was kept; fix what it names and run it again.",
			Next:     NoNext,
			RaisedBy: []string{launchReceiptsWrite},
		},
	)
}
