package refusal

// codes_needs.go — the codes of `abcd needs` and its three person's acts
// (itd-2611041815429986, spc-2611042207343783 step 2).

const (
	NeedsPersonOnly        Code = "needs/person-only"
	NeedsOutsideCheckout   Code = "needs/outside-checkout"
	NeedsListRefused       Code = "needs/list-refused"
	NeedsHomeRefused       Code = "needs/home-refused"
	NeedsInvalidEntry      Code = "needs/invalid-entry"
	NeedsAlreadyListed     Code = "needs/already-listed"
	NeedsNotRegistered     Code = "needs/not-registered"
	NeedsRefusedCopy       Code = "needs/refused-copy"
	NeedsMissingRootCommit Code = "needs/missing-root-commit"
)

// needsActs are the three person's acts.
var needsActs = []string{"abcd needs add", "abcd needs register", "abcd needs waive"}

func init() {
	register(
		Entry{
			Code:    NeedsPersonOnly,
			Summary: "adding, registering or waiving a tool is the person's own act, typed at a terminal",
			Explanation: "The call's standard input or output is not a terminal, as a pipe's, a routine's,\n" +
				"CI's and an agent's shell's are not, so nothing was read or written. Tell the\n" +
				"person which tool is missing and why, and let them type the command themselves.\n" +
				"The check catches a mistake; it is not a wall, and proves nothing about who typed.",
			Next:     NoNext,
			RaisedBy: needsActs,
		},
		Entry{
			Code:        NeedsOutsideCheckout,
			Summary:     "the tool list and a waiver belong to one repository, and this call was made outside a checkout",
			Explanation: outsideCheckout,
			Next:        NoNext,
			RaisedBy:    []string{"abcd needs add", "abcd needs waive"},
		},
		Entry{
			Code:    NeedsListRefused,
			Summary: "the repository's tool list could not be read or written as a tool list",
			Explanation: ".abcd/needs.json is read only as a regular file of one strict JSON document: a\n" +
				"schema_version of 1 and tools of a name, a reason and, for Go, a version file, and\n" +
				"nothing else. A link, a file over the cap or a document outside that grammar is\n" +
				"refused, in abcd's own words and never the file's. The list was left as it was.",
			Next:     NoNext,
			RaisedBy: []string{"abcd needs", "abcd needs add"},
		},
		Entry{
			Code:    NeedsHomeRefused,
			Summary: "this computer's registrations file, or the home that holds it, could not be read or written",
			Explanation: "needs.json in your abcd home is read only as a regular file this account owns that\n" +
				"no one else can write, within its cap, behind no symlinked folder, as the machine's\n" +
				"rules.json is, and only when it holds registrations and waivers of the shape the\n" +
				"person's acts write. Any other file fails loudly, and nothing was written. Fix or\n" +
				"move the file aside by hand. A home directory the environment does not name is\n" +
				"refused the same way.",
			Next:     NoNext,
			RaisedBy: append([]string{"abcd needs"}, needsActs...),
		},
		Entry{
			Code:    NeedsInvalidEntry,
			Summary: "a tool's name, reason or version file is outside the list's grammar",
			Explanation: "A name is a lowercase program name of letters, digits and . _ + -, and never a\n" +
				"shell, git, abcd, node or a command a runner starts. A reason is at most 160\n" +
				"characters of letters, digits, spaces and plain punctuation, with no path\n" +
				"separator, ~, $, backtick or quote. Go's version file is go.mod or go.work at the\n" +
				"repository's root, and no other tool names one. Nothing was written.",
			Next:     NoNext,
			RaisedBy: needsActs,
		},
		Entry{
			Code:    NeedsAlreadyListed,
			Summary: "the tool is already on this repository's list",
			Explanation: "A tool is listed once. To record where it lives on this computer, register it;\n" +
				"bare `abcd needs` shows what the list holds. Nothing was written.",
			Next:     "abcd needs",
			RaisedBy: []string{"abcd needs add"},
		},
		Entry{
			Code:    NeedsNotRegistered,
			Summary: "the tool is not registered on this computer, and no path was typed",
			Explanation: "Adding a tool with no path needs a registration this computer already holds.\n" +
				"Give the path with --path, typed by the person, or register the tool first.\n" +
				"abcd never takes a location from a copy it finds on the PATH. Nothing was written.",
			Next:     "abcd needs register <tool> <path>",
			RaisedBy: []string{"abcd needs add"},
		},
		Entry{
			Code:    NeedsRefusedCopy,
			Summary: "the copy typed was refused by the judge every registered program passes",
			Explanation: "A copy is refused when its path is relative, its last part is not the tool's\n" +
				"name, it lies inside the repository, a checkout of it or the worktree store, it is\n" +
				"reached through a folder others can write, or it or a folder above it is owned by\n" +
				"an account other than this one or root; a link and what it points at alike. A\n" +
				"copy under a prefix another account owns can only be waived. The refusal names\n" +
				"the path typed, or a folder above it, and no other. Nothing was registered.",
			Next:     NoNext,
			RaisedBy: []string{"abcd needs add", "abcd needs register"},
		},
		Entry{
			Code:    NeedsMissingRootCommit,
			Summary: "this repository's first commit is not known here, and a waiver is recorded against it",
			Explanation: "A waiver names the repository by its one first commit, read as its commits\n" +
				"store it, and none could be read: the checkout is shallow, the history holds more\n" +
				"than one first commit (it merged an unrelated history), the repository has no\n" +
				"commit yet, or git did not answer. A shallow checkout gets no waiver; fetch the\n" +
				"whole history first. Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd needs waive"},
		},
	)
}
