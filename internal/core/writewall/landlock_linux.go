//go:build linux && (amd64 || arm64)

package writewall

// Linux's wall on a runner: Landlock (landlock(7); the kernel's
// userspace-api/landlock page), through the standard library's system calls.

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// The three system calls, numbered alike on amd64 and arm64.
const (
	sysLandlockCreateRuleset = 444
	sysLandlockAddRule       = 445
	sysLandlockRestrictSelf  = 446
)

const (
	landlockCreateRulesetVersion = 1
	landlockRulePathBeneath      = 1
	prSetNoNewPrivs              = 38
	// openPath is O_PATH, which the syscall package does not name.
	openPath = 0x200000
)

// The rights of the file system that write, as the kernel's headers number
// them. Reading and running are not handled, so nothing about them changes.
const (
	rightWriteFile  = 1 << 1
	rightRemoveDir  = 1 << 4
	rightRemoveFile = 1 << 5
	rightMakeChar   = 1 << 6
	rightMakeDir    = 1 << 7
	rightMakeReg    = 1 << 8
	rightMakeSock   = 1 << 9
	rightMakeFifo   = 1 << 10
	rightMakeBlock  = 1 << 11
	rightMakeSym    = 1 << 12
	// rightRefer (version 2) lets a file be moved or linked between two folders
	// that both grant it; without it none could be.
	rightRefer    = 1 << 13
	rightTruncate = 1 << 14

	// fileRights are those a rule on a file may hold; any other there is an
	// invalid rule.
	fileRights = rightWriteFile | rightTruncate
	allRights  = fileRights | rightRemoveDir | rightRemoveFile | rightMakeChar | rightMakeDir |
		rightMakeReg | rightMakeSock | rightMakeFifo | rightMakeBlock | rightMakeSym | rightRefer
)

// rulesetAttr is struct landlock_ruleset_attr as far as the file system's
// rights, the size every version takes.
type rulesetAttr struct{ handledAccessFS uint64 }

// pathBeneathAttr is struct landlock_path_beneath_attr. The kernel's is packed,
// and reads the twelve bytes these two fields take.
type pathBeneathAttr struct {
	allowedAccess uint64
	parentFD      int32
}

type landlock struct{}

func landlockWall() Wall { return landlock{} }

// Wrap puts the calling thread under p and gives argv back unchanged: the
// caller starts it by replacing this process (syscall.Exec), from the same
// goroutine. The kernel restricts the calling thread and what it starts, and a
// Go program has several threads, so the goroutine is locked to this one before
// the restriction and never unlocked; execve from it ends every other thread,
// and the new program, with all it starts, is under the restriction. Nothing
// may be started as a child between Wrap and that exec.
func (landlock) Wrap(_ context.Context, p Protection, argv []string) ([]string, error) {
	abi, _, errno := syscall.Syscall(sysLandlockCreateRuleset, 0, 0, landlockCreateRulesetVersion)
	if err := landlockABI(int(abi), errno); err != nil {
		return nil, err
	}
	folders, files, err := grants("/", p)
	if err != nil {
		return nil, fmt.Errorf("the write protection's rules could not be listed: %w", err)
	}
	attr := rulesetAttr{handledAccessFS: allRights}
	ruleset, _, errno := syscall.Syscall(sysLandlockCreateRuleset, uintptr(unsafe.Pointer(&attr)), unsafe.Sizeof(attr), 0)
	if errno != 0 {
		return nil, fmt.Errorf("the write protection's rules could not be made: %w", errno)
	}
	// The kernel makes the ruleset's file descriptor close on exec.
	defer syscall.Close(int(ruleset))
	for _, set := range []struct {
		paths  []string
		rights uint64
	}{{folders, allRights}, {files, fileRights}} {
		for _, path := range set.paths {
			if err := addRule(int(ruleset), path, set.rights); err != nil {
				return nil, fmt.Errorf("the write protection's rule for %s could not be added: %w", path, err)
			}
		}
	}
	runtime.LockOSThread()
	// Without it an unprivileged process may not restrict itself.
	if _, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, prSetNoNewPrivs, 1, 0, 0, 0, 0); errno != 0 {
		return nil, fmt.Errorf("no_new_privs could not be set: %w", errno)
	}
	if _, _, errno := syscall.Syscall(sysLandlockRestrictSelf, ruleset, 0, 0); errno != 0 {
		return nil, fmt.Errorf("the write protection could not be put on: %w", errno)
	}
	return argv, nil
}

// addRule grants rights at path and below it. A path gone since it was listed
// gets no rule, which leaves it refused.
func addRule(ruleset int, path string, rights uint64) error {
	fd, err := syscall.Open(path, openPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, syscall.ENOENT) {
		return nil
	}
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	attr := pathBeneathAttr{allowedAccess: rights, parentFD: int32(fd)}
	if _, _, errno := syscall.Syscall6(sysLandlockAddRule, uintptr(ruleset), landlockRulePathBeneath,
		uintptr(unsafe.Pointer(&attr)), 0, 0, 0); errno != 0 {
		return errno
	}
	return nil
}
