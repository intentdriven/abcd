package fence

import (
	"runtime"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// Names another package owns, spelled here so that package can import this one.
// TestTheNamesHereAreTheirOwnersNames holds each to its owner's spelling.
const (
	localTier   = ".abcd/.work.local"
	privateList = localTier + "/private-names.txt"
	profiles    = "profiles"
	stageHomes  = "stage-homes"
)

// profileHeld are what a launch loads from its profile directory. They decide
// what the next launch runs, so no launch may write them.
var profileHeld = []string{"settings.json", "settings.local.json", "CLAUDE.md", "agents", "skills", "commands", "rules", "output-styles", "hooks"}

// Folders of abcd's home that this package gives launches a part of.
const (
	worktrees    = "worktrees"
	fences       = gitutil.FenceFolder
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
	// A harness's own sign-in and the settings that can hold a key. ~/.claude
	// whole is none, since a harness can be installed in it.
	".claude/.credentials.json", ".claude.json", ".config/opencode",
}

// gitRedirects are the names in a git directory that can send git to other
// settings or to other objects, or make it run a command. No launch may write
// one, there or not, in any git directory it may write a part of.
var gitRedirects = []string{"commondir", "gitdir", "config", "config.worktree", "hooks", "info", "modules", "objects/info"}

// keychains is the login keychain's folder below the home of a Mac.
const keychains = "Library/Keychains"

// tooWide are places that hold more than one launch's business. No path a
// caller gives may be one of them or lie around one.
var tooWide = []string{
	"/Users", "/home", "/Volumes", "/tmp", "/private/tmp", "/var/folders", "/private/var/folders", "/Library", "/dev",
	"/usr/local/var", "/opt/homebrew/var",
	// The disk's own root, under which every other folder has a second name.
	"/System/Volumes",
}

// systemKeychains is the Mac's own keychain folder, which no path may lie in.
const systemKeychains = "/Library/Keychains"

// systemReads are the system's own folders a launch may read on m, by name and
// never the folder around them: /Library holds the system's keychain, a var
// folder the data of services the person runs, and /dev the other terminals
// (dcn-2612160516266552). Of the folders that hold settings and state beside
// what tools open, the files themselves are named (dcn-2612161108289509). A
// system without a list of its own has none.
func systemReads(m machine) []string {
	if m.os != "darwin" {
		return nil
	}
	list := []string{
		"/usr/bin", "/usr/sbin", "/usr/lib", "/usr/libexec", "/usr/share", "/bin", "/sbin", "/System", "/Library/Developer",
		"/private/var/select", "/private/var/db/timezone", "/private/var/db/xcode_select_link",
		"/dev/null", "/dev/zero", "/dev/random", "/dev/urandom", "/dev/fd", "/dev/stdin", "/dev/stdout", "/dev/stderr",
		// Links, through which git finds its settings and every program the time.
		"/etc", "/var",
	}
	add := func(dir string, names ...string) {
		for _, n := range names {
			list = append(list, dir+"/"+n)
		}
	}
	add("/private/etc", "gitconfig", "gitattributes", "ssl/cert.pem", "ssl/openssl.cnf", "localtime", "hosts", "resolv.conf", "services", "protocols",
		"profile", "bashrc", "zshenv", "zprofile", "zshrc", "paths", "paths.d")
	prefix := "/opt/homebrew"
	if m.arch == "amd64" {
		prefix = "/usr/local"
	}
	add(prefix, "bin", "Cellar", "opt", "lib", "share",
		"etc/gitconfig", "etc/gitattributes", "etc/openssl@3/openssl.cnf", "etc/openssl@3/cert.pem", "etc/ca-certificates/cert.pem")
	return list
}

// SystemReadsForTest are the system's folders and files a launch may read on this
// machine, or nil for a system no list is written for.
func SystemReadsForTest() []string {
	return list(systemReads(machine{os: runtime.GOOS, arch: runtime.GOARCH}))
}
