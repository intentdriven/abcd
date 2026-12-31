package runner

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex_profile.go is abcd's Codex profile: the folder Codex gets as
// CODEX_HOME, holding abcd's config.toml and what Codex itself leaves there,
// the person's sign-in among it. abcd writes the config.toml and checks the
// whole folder before every launch; it never reads, copies or forwards the
// sign-in.

// codexBaseline is the config.toml of abcd's reviewer.
//
//go:embed codex_baseline.toml
var codexBaseline []byte

// codexBaselineSum is the fingerprint a probe log names: a changed baseline
// takes every version's admission with it.
func codexBaselineSum() string {
	sum := sha256.Sum256(codexBaseline)
	return hex.EncodeToString(sum[:])
}

// The folders of abcd's home that are Codex's. The guard spells the first two
// for itself (a test holds them together).
const (
	codexLeaf         = "codex"
	codexProfilesLeaf = "profiles"
	codexLaunchesLeaf = "launches"
	codexLocksLeaf    = "locks"
)

// The files of a profile abcd names.
const (
	codexConfigName = "config.toml"
	codexSignInName = "auth.json"
)

// maxCodexProfileEntries bounds the walk of a profile.
const maxCodexProfileEntries = 256

// codexLoadable are the names Codex loads something from, refused in a profile
// whatever a probe log lists. A second *.config.toml is one more.
var codexLoadable = []string{"agents", "agents.md", "agents.override.md", "hooks", "hooks.json", "managed_config.toml", "mcp",
	"plugins", "prompts", "requirements.toml", "rules", "skills"}

// loadsFrom reports whether Codex loads something from an entry of this name,
// case folded since the volume may fold it.
func loadsFrom(name string) bool {
	folded := strings.ToLower(name)
	return slices.Contains(codexLoadable, folded) || folded != codexConfigName && strings.HasSuffix(folded, ".config.toml")
}

// codexProfileDir is the profile's folder below home.
func codexProfileDir(home, name string) string {
	return abcdhome.Path(home, codexLeaf, codexProfilesLeaf, name)
}

// codexProfileShown is how a refusal names it.
func codexProfileShown(name string) string {
	return abcdhome.Display(codexLeaf, codexProfilesLeaf, name)
}

// codexSignIn is the one command that signs the profile in, the person's to
// run.
func codexSignIn(name string) string { return "CODEX_HOME=" + codexProfileShown(name) + " codex login" }

// codexProbeCommand is how a version is admitted and the profile name
// rendered. The script takes DefaultCodexProfile where it is given no name, so
// any other is named to it.
func codexProbeCommand(name string) string {
	script := "scripts/probe-codex.sh"
	if name != DefaultCodexProfile {
		script += " --profile " + shellquote.Single(name)
	}
	return script + ", in a source checkout of abcd"
}

// ownFolder holds dir to a real folder of this account that nobody else can
// write.
func ownFolder(dir, shown string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("%s could not be read", shown)
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s is a link or a file, not a folder of its own", shown)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
		return fmt.Errorf("%s belongs to another account", shown)
	}
	if fsutil.WritableByOthers(fi) {
		return fmt.Errorf("%s is one group or other can write; chmod go-w it", shown)
	}
	return nil
}

// checkCodexProfile holds the profile to the baseline and to the closed list of
// Codex's own files that the version's probe log names: config.toml byte for
// byte, nothing Codex loads from, nothing unlisted, no link, each listed entry
// of the type the list records, and a sign-in. A listed folder is Codex's own
// and is not walked.
func checkCodexProfile(home, name, version string, listed []CodexProfileEntry) error {
	return walkCodexProfile(home, name, version, listed, true)
}

// checkCodexProfileBare is what of that needs no version: the folder, the
// config.toml, the sign-in, no link and nothing Codex loads from. It stands
// before any start of codex.
func checkCodexProfileBare(home, name string) error {
	return walkCodexProfile(home, name, "", codexExpectedEntries, false)
}

// walkCodexProfile holds the profile to the rules above; closed also refuses an
// entry that is not listed or not of its listed type.
func walkCodexProfile(home, name, version string, listed []CodexProfileEntry, closed bool) error {
	shown := codexProfileShown(name)
	scope, err := fsutil.OpenHomeDeclarationScope(home, abcdhome.Rel(codexLeaf, codexProfilesLeaf))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("there is no codex profile %s: make it with %s", shown, codexProbeCommand(name))
	}
	if err != nil {
		return err
	}
	scope.Close()
	dir := codexProfileDir(home, name)
	if _, err := os.Lstat(dir); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("there is no codex profile %s: make it with %s", shown, codexProbeCommand(name))
	}
	if err := ownFolder(dir, shown); err != nil {
		return err
	}
	types := map[string]string{}
	for _, e := range listed {
		types[e.Path] = e.Type
	}
	configured, seen := false, 0
	var walk func(rel string) error
	walk = func(rel string) error {
		entries, err := os.ReadDir(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("%s/%s could not be read", shown, termsafe.SanitizeLine(rel))
		}
		for _, e := range entries {
			if seen++; seen > maxCodexProfileEntries {
				return fmt.Errorf("%s holds more than %d entries", shown, maxCodexProfileEntries)
			}
			at := path.Join(rel, e.Name())
			named := shown + "/" + termsafe.SanitizeLine(at)
			fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(at)))
			if err != nil {
				return fmt.Errorf("%s could not be read", named)
			}
			switch kind := types[at]; {
			case loadsFrom(e.Name()):
				return fmt.Errorf("%s is something codex loads from, which a reviewer's profile holds none of", named)
			case fi.Mode()&os.ModeSymlink != 0:
				return fmt.Errorf("%s is a link", named)
			case at == codexConfigName:
				if err := checkCodexConfig(filepath.Join(dir, at), fi, named, name); err != nil {
					return err
				}
				configured = true
			case kind == entryFile && fi.Mode().IsRegular(), kind == entryDir && fi.IsDir():
			case kind != "" && closed:
				return fmt.Errorf("%s is not the %s codex %s leaves there", named, kind, version)
			case fi.IsDir() && slices.ContainsFunc(listed, func(l CodexProfileEntry) bool { return strings.HasPrefix(l.Path, at+"/") }):
				if err := walk(at); err != nil {
					return err
				}
			case closed:
				return fmt.Errorf("%s is not on the list of the files codex %s leaves in a profile", named, version)
			}
		}
		return nil
	}
	if err := walk(""); err != nil {
		return err
	}
	if !configured {
		return fmt.Errorf("%s/%s is missing: write it with %s", shown, codexConfigName, codexProbeCommand(name))
	}
	if _, err := os.Lstat(filepath.Join(dir, codexSignInName)); err != nil {
		return fmt.Errorf("the codex profile %s holds no sign-in: sign in once, in your own terminal, with `%s`", shown, codexSignIn(name))
	}
	return nil
}

// checkCodexConfig holds the config.toml of the profile name to abcd's
// baseline, byte for byte.
func checkCodexConfig(at string, fi os.FileInfo, shown, name string) error {
	refusal := fmt.Errorf("%s is not the config.toml abcd writes: write it again with %s", shown, codexProbeCommand(name))
	if !fi.Mode().IsRegular() || fi.Size() != int64(len(codexBaseline)) {
		return refusal
	}
	data, err := os.ReadFile(at)
	if err != nil || !bytes.Equal(data, codexBaseline) {
		return refusal
	}
	return nil
}

// renderCodexProfile makes the profile where there is none and writes the
// baseline into it, abcd's own file in its own folder.
func renderCodexProfile(home, name string) (string, error) {
	rel := abcdhome.Rel(codexLeaf, codexProfilesLeaf, name)
	root, err := fsutil.EnsureHomeScope(home, rel, abcdhome.DirMode)
	if err != nil {
		return "", err
	}
	root.Close()
	dir := codexProfileDir(home, name)
	if err := ownFolder(dir, codexProfileShown(name)); err != nil {
		return "", err
	}
	return dir, fsutil.WriteFileAtomic(filepath.Join(dir, codexConfigName), codexBaseline, 0o600)
}
