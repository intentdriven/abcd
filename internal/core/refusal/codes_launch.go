package refusal

// codes_launch.go — the code of launch pin, the move of the plugin
// marketplace entry to a published release archive (iss-2612040956085416).

// LaunchPinRefused is launch pin's structural refusal: the repository does not
// publish a plugin archive, the release cannot be named, the catalog already
// pins a later release, the served archive fails its checksum, or a fetch
// failed. Nothing was written.
const LaunchPinRefused Code = "launch/pin-refused"

func init() {
	register(Entry{
		Code:    LaunchPinRefused,
		Summary: "the marketplace entry was not moved: the release, the repository or the served archive does not allow it",
		Explanation: "launch pin moves the plugin marketplace entry to a release's archive once the\n" +
			"release serves it. It refuses when the declared artefact is not a plugin, the\n" +
			"version-location contract does not declare publishes_plugin_archive, no release\n" +
			"can be named (no dated CHANGELOG release, or a --tag that is not vX.Y.Z), the\n" +
			"catalog already pins a later release, the served archive fails the release's own\n" +
			"checksums.txt, or a fetch failed. The refusal names which. Nothing was written;\n" +
			"fix what it names and run it again.",
		Next:     "abcd launch pin --tag <vX.Y.Z>",
		RaisedBy: []string{"abcd launch pin"},
	})
}
