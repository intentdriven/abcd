package fence

// Names another package owns, spelled here so that package can import this one.
// TestTheNamesHereAreTheirOwnersNames holds each to its owner's spelling.
const (
	localTier      = ".abcd/.work.local"
	privateList    = localTier + "/private-names.txt"
	credentialLeaf = "credentials.json"
	profiles       = "profiles"
	stageHomes     = "stage-homes"
)

// profileHeld are what a launch loads from its profile directory. They decide
// what the next launch runs, so no launch may write them.
var profileHeld = []string{"settings.json", "settings.local.json", "CLAUDE.md", "agents", "skills", "commands", "rules", "output-styles", "hooks"}

// Folders of abcd's home that this package gives launches a part of.
const (
	worktrees    = "worktrees"
	fences       = "fence"
	checks       = "checks"
	temps        = "t"
	providerKeys = "opencode"
)

// records is where an interview's declared records lie in a checkout.
const records = ".abcd/development/"

// homeReads are the files of abcd's home the approver and the hooks judge by:
// the machine's rules, and the checkouts it trusts. config.json is not one,
// since it says how the next launch runs.
var homeReads = []string{"rules.json", "trusted-roots"}

// homeStores are the credential stores below a person's home directory that are
// refused by name whatever is allowed.
var homeStores = []string{
	".ssh", ".gnupg", ".aws", ".config/gh", ".netrc", ".git-credentials", ".docker/config.json",
	".local/share/opencode/auth.json",
}

// keychains is the login keychain's folder below the home of a Mac.
const keychains = "Library/Keychains"

// tooWide are places that hold more than one launch's business. No path a
// caller gives may be one of them or lie around one.
var tooWide = []string{
	"/Users", "/home", "/Volumes", "/tmp", "/private/tmp", "/var/folders", "/private/var/folders", "/Library", "/dev",
	"/usr/local/var", "/opt/homebrew/var",
}

// systemKeychains is the Mac's own keychain folder, which no path may lie in.
const systemKeychains = "/Library/Keychains"

// systemReads are the system's own folders a launch may read on m, by name and
// never the folder around them: /Library holds the system's keychain, a var
// folder the data of services the person runs, and /dev the other terminals
// (dcn-2612160516266552). A system without a list of its own has none.
func systemReads(m machine) []string {
	if m.os != "darwin" {
		return nil
	}
	list := []string{
		"/usr/bin", "/usr/sbin", "/usr/lib", "/usr/libexec", "/usr/share", "/bin", "/sbin", "/System", "/Library/Developer",
		// git reads its settings through the link /etc, and Go its certificates.
		"/private/etc", "/etc", "/etc/ssl/cert.pem", "/private/var/db", "/private/var/select",
		"/dev/null", "/dev/zero", "/dev/random", "/dev/urandom", "/dev/fd", "/dev/stdin", "/dev/stdout", "/dev/stderr",
	}
	prefix := "/opt/homebrew"
	if m.arch == "amd64" {
		prefix = "/usr/local"
	}
	for _, leaf := range []string{"bin", "Cellar", "opt", "lib", "share", "etc"} {
		list = append(list, prefix+"/"+leaf)
	}
	return list
}
