package guard

import "github.com/intentdriven/abcd/internal/abcdhome"

// The person's tool registrations and waivers (itd-2611041815429986) are
// needs.json in abcd's home folder: which program abcd runs for a tool a
// repository lists, and which tool a repository may go without on this
// computer. Registering and waiving are the person's acts, refused to an agent
// through the registry's entries and under any other program name
// (personacts.go); a shell line that writes, moves or removes the file is
// refused here, as the facilitator's setting beside it is
// (facilitatorstore.go), and a file tool through NeedsStorePath. A read is not
// refused.

// needsStoreEntryID is the reserved id a shell write of the file is refused
// under.
const needsStoreEntryID = "needs-store-write"

// needsHomeFile is the file's name, directly in abcd's home folder. The needs
// package reads it; a test there holds the name together, since this package
// cannot import it.
const needsHomeFile = "needs.json"

// needsStoreReason and needsStoreSuccessor are what a refused write of the
// file says, on a shell line and through a file tool alike.
const needsStoreReason = "This writes, moves or removes the person's own tool registrations and waivers, which say which program abcd runs for a tool a repository lists and which tool a run may go without: a registration or a waiver an agent writes there is one no person made."

var needsStoreSuccessor = "Leave this one to the person: tell them which tool you need and why, and let them run `abcd needs register <tool> <path>` or `abcd needs waive <tool>` themselves, which record it in " + abcdhome.Display(needsHomeFile) + "."

// NeedsStorePath reports whether p is the person's registrations and waivers
// file, directly in abcd's home folder, with case folded since the volume may
// fold it.
func NeedsStorePath(p string) bool {
	return homeFilePath(p, needsHomeFile)
}

// NeedsStoreRefusal is what a file tool refused NeedsStorePath is told.
func NeedsStoreRefusal() string {
	return needsStoreReason + " " + needsStoreSuccessor
}

// needsStoreSignal refuses a line that writes, moves or removes the file
// (homeFileSignal).
func (r Registry) needsStoreSignal(command string, rc *readCtx, v verdicts) (payloadSignal, bool) {
	return homeFileSignal(command, rc, v, needsHomeFile, payloadSignal{
		id:        needsStoreEntryID,
		verdict:   VerdictBlock,
		family:    "needs",
		reason:    needsStoreReason,
		successor: needsStoreSuccessor,
	})
}
