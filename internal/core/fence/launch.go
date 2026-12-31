package fence

// Kind is what a launch is for. It decides which of a Launch's fields count and
// what the launch is given for them.
type Kind string

const (
	// Lane is a role of a run in a lane's worktree.
	Lane Kind = "lane"
	// Judge is a drain's judge, in one directory abcd made for it.
	Judge Kind = "judge"
	// Interview is one turn of an interview, in the checkout itself.
	Interview Kind = "interview"
	// WallProof is the launch that proves a drive's walls.
	WallProof Kind = "wall proof"
	// LimitProbe is the launch that asks whether a limit has lifted.
	LimitProbe Kind = "limit probe"
	// LoginStatus asks the harness whether it is signed in.
	LoginStatus Kind = "login status"
	// BringBack is abcd's own command that writes a lane's commits to one file.
	BringBack Kind = "bring back"
)

// Launch is what the caller says about one launch. Every path is absolute and
// spelled as it is on disk, with no link in it, and every folder named is there
// already. A field its kind has no use for is refused and never passed over, so
// a caller that mixed two launches up is told.
type Launch struct {
	Kind Kind
	// Home is the person's home directory. Every kind needs it.
	Home string
	// Folder is where abcd keeps this launch's own files, its settings among
	// them, and no launch is given it: fence/<root-sha>/<run-id> under abcd's
	// home for a launch of a run, fence/checks/<name> for one that belongs to
	// none. Every kind needs it.
	Folder string
	// Temp is the launch's temporary folder, fence/t/<name>/t under abcd's
	// home. Every kind needs it.
	Temp string

	// RunsTests says the launch runs tests, which listen on this computer's
	// ports and connect to them: a lane's implementing or repairing role, or a
	// drive's preflight. Only a lane's launch may.
	RunsTests bool

	// Dir is the working directory.
	Dir string
	// Checkout is the checkout the launch's work belongs to, and MainCheckout
	// the repository's main one, the same where it is.
	Checkout, MainCheckout string
	// BriefDir and ReceiptDir hold the launch's brief and its receipt.
	BriefDir, ReceiptDir string
	// Declared are the records an interview may change, as slash paths below
	// Dir. A lane's declared paths are not set here: it may write its tree.
	Declared []string

	// GitDir is the git directory of the launch's own, git/<name>/.git in
	// Folder. A lane needs it.
	GitDir string
	// HooksDir is the folder git's core.hooksPath names, if any. One that is no
	// folder, which git takes for no hooks, is left out and said.
	HooksDir string
	// BundleDir is the folder BringBack writes to, beside GitDir.
	BundleDir string
	// Gate is the folder of the load gate the launch is served (gate.go), "" for
	// none.
	Gate string

	// Profile and StageHome are a drive's profile directory and the home its
	// stage's shell runs under.
	Profile, StageHome string
	// ConfigDir is the configuration folder abcd wrote for an opencode launch,
	// and SignInDir its one provider's sign-in folder, if it runs on that.
	ConfigDir, SignInDir string

	// Abcd is abcd's own executable, Harness the harness's files or folders
	// with its interpreter's, and Shell the shell the fence starts.
	Abcd    string
	Harness []string
	Shell   string
	// Go is the Go toolchain of a lane, if it has one.
	Go Go

	// Endpoint is the address of the model the launch talks to, a URL or a
	// host. Hosts are the ones the person added for this machine.
	Endpoint string
	Hosts    []string
	// Stores are credential stores kept elsewhere than by default, one moved by
	// an environment variable for instance. They only add to what is refused.
	Stores []string
}

// Go is what a lane's builds need, as the person's own environment has it and
// never as a file of the repository says.
type Go struct {
	// Root is the toolchain's folder, and ModCache the person's module cache,
	// left out and said where it is not there yet.
	Root, ModCache string
	// Proxy, SumDB, Private and NoProxy are GOPROXY, GOSUMDB, GOPRIVATE and
	// GONOPROXY.
	Proxy, SumDB, Private, NoProxy string
}
