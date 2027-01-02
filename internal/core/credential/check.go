package credential

// check.go is what a setup asks before it uses a value: every refusal the
// write has that does not wait on the verification call. CheckHome is for a
// front door to run ahead of its key question; Walk runs the whole set ahead of
// verifying, so no one pays to verify a credential that is then dropped.

import (
	"errors"
	"fmt"
	"slices"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

var (
	errNoHome     = errors.New("credential: the home directory is unresolved, so there is nowhere to keep the credential")
	errABCDInTree = errors.New("credential: " + abcdhome.Display() + " lies inside a git working tree, where a commit could carry the credential, so the abcd home is refused and nothing was written; choose the keychain or an external home")
)

// heldElsewhere is the refusal of a second home for a name.
func heldElsewhere(name, held string) error {
	return fmt.Errorf("credential: %s is already held in the %s home, and abcd never replaces a stored secret; remove it there by hand to choose another home", name, held)
}

// CheckHome refuses, before a value is asked for, a credential that where
// could not keep for name under home, on what stands there now: a missing
// home, a folder or lock that takes no write or that readers reject, the abcd
// home inside a working tree, a platform with no keychain tool, and a name
// another home holds. It creates and writes nothing.
func CheckHome(home, name, where string) error {
	if !nameRe.MatchString(name) {
		return errors.New("credential: the name is not a plain credential name")
	}
	if home == "" {
		return errNoHome
	}
	if !slices.Contains(Homes(), where) {
		return fmt.Errorf("credential: home %q is not one of external, abcd, keychain", boundHome(where))
	}
	locks := []string{indexLockFileName}
	if where == HomeABCD {
		locks = append(locks, storeLockFileName)
	}
	if err := fsutil.HomeScopeWritable(home, abcdhome.Rel(), locks...); err != nil {
		return fmt.Errorf("credential: nothing was written: %w", err)
	}
	switch where {
	case HomeABCD:
		if workingTreeAbove(home, abcdhome.Rel()) != "" {
			return errABCDInTree
		}
	case HomeKeychain:
		if _, err := locateKeychain(); err != nil {
			return err
		}
	}
	held, err := Where(home, name)
	if err != nil {
		return err
	}
	if held != "" && held != where {
		return heldElsewhere(name, held)
	}
	return nil
}

// CheckFits refuses a value c's home is too small for: the macOS keychain
// takes less than any other home (macKeychainLineMax). A value the keychain
// already holds under name is not refused, since the write records it and
// writes no item. A machine with no keychain tool is CheckHome's to refuse, so
// that the refusal of a setup does not turn on the tool before the home has
// been looked at.
func CheckFits(name string, c Choice) error {
	if c.Home != HomeKeychain {
		return nil
	}
	t, err := locateKeychain()
	if err != nil || t.kind != keychainMacOS {
		return nil
	}
	_, tooLong := macKeychainAdd(name, c.Value, c.Replace)
	if tooLong == nil {
		return nil
	}
	if stored, err := keychainLookup(name); err == nil && stored == c.Value {
		return nil
	}
	return tooLong
}

// checkWrite is what is left of the write's refusals once the value is in
// hand: a value too long for its home, a keychain item holding another value
// for a name no home claims, and an index entry the index would refuse. held
// is where the name is held now.
func checkWrite(home, name, value, held string, c Choice) error {
	entry := indexEntry{Home: c.Home}
	switch c.Home {
	case HomeABCD:
		return nil
	case HomeExternal:
		entry.Pointer = c.Pointer
	case HomeKeychain:
		if err := CheckFits(name, c); err != nil {
			return err
		}
		if held == "" && !c.Replace {
			switch stored, err := keychainLookup(name); {
			case err == nil && stored != value:
				return keychainHoldsAnother(name)
			case err != nil && !errors.Is(err, ErrNotSet):
				return err
			}
		}
	}
	idx, err := readIndex(home)
	if err != nil {
		return err
	}
	_, err = indexWith(idx, name, entry)
	return err
}

// keychainHoldsAnother is the refusal of an item a name already has.
func keychainHoldsAnother(name string) error {
	return fmt.Errorf("credential: the keychain already holds a value for %s, and abcd never replaces a stored secret; remove that item by hand to store a new one", name)
}

// SwapAbsentKeychainForTest makes this machine one with no keychain tool, for
// a package that cannot reach the fake, and returns the restore. Tests only,
// never called in production code, and never safe from a parallel test.
func SwapAbsentKeychainForTest() (restore func()) {
	prev := locateKeychain
	locateKeychain = func() (keychainTool, error) { return keychainTool{}, errKeychainAbsent }
	return func() { locateKeychain = prev }
}

// SwapEmptyKeychainForTest puts a keychain that holds nothing and keeps
// nothing in place of the platform's, so a front door's tests run alike on a
// machine with no keychain tool and never read the person's own. It returns
// the restore. Tests only; never called in production code, and never safe to
// call from a parallel test.
func SwapEmptyKeychainForTest() (restore func()) {
	prev := locateKeychain
	// The Secret Service kind reads exit 1 with no output as no item.
	locateKeychain = func() (keychainTool, error) {
		return keychainTool{kind: keychainSecretService, path: "/usr/bin/false"}, nil
	}
	return func() { locateKeychain = prev }
}
