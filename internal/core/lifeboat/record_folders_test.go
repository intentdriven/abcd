package lifeboat

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	corereflect "github.com/intentdriven/abcd/internal/core/reflect"
)

// blocked puts something at a record folder's path that keeps it from being
// read. A nil act leaves the folder absent.
var blockedFolder = map[string]func(t *testing.T, dir string){
	"plain file": func(t *testing.T, dir string) { mustWrite(t, dir, []byte("not a folder\n")) },
	"link out of the repository": func(t *testing.T, dir string) {
		if err := os.Symlink(t.TempDir(), dir); err != nil {
			t.Skip("no symbolic links here:", err)
		}
	},
	"dangling link": func(t *testing.T, dir string) {
		if err := os.Symlink("gone", dir); err != nil {
			t.Skip("no symbolic links here:", err)
		}
	},
	"mode 000": func(t *testing.T, dir string) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		if _, err := os.ReadDir(dir); err == nil {
			t.Skip("this account reads a folder of mode 000")
		}
	},
	"absent": nil,
}

// Every folder the pack takes records from is named among the omissions when
// it stands there unread, and passes without a word when it does not exist.
func TestPackNamesARecordFolderItCannotList(t *testing.T) {
	// Each group is blocked at once and planned once; the intents root holds
	// one of the others, so it has a group to itself.
	groups := [][]string{
		{
			nativeADRDir, "docs/adr", nativeIssuesDir + "/open",
			nativeIntentsDir + "/planned", nativeSpecsDir + "/closed",
			nativeDecisionsDir, nativePrinciplesDir, nativeBriefDir,
			corereflect.RetrospectivesRelDir,
		},
		{nativeIntentsDir},
	}
	for _, rels := range groups {
		for name, block := range blockedFolder {
			t.Run(rels[0]+"/"+name, func(t *testing.T) {
				source := embarkableSourceFixture(t)
				for _, rel := range rels {
					dir := filepath.Join(source, filepath.FromSlash(rel))
					if err := os.RemoveAll(dir); err != nil {
						t.Fatal(err)
					}
					if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
						t.Fatal(err)
					}
					if block != nil {
						block(t, dir)
					}
				}
				t.Setenv("HOME", t.TempDir())
				lb, err := Plan(source)
				if err != nil {
					t.Fatalf("Plan: %v", err)
				}
				for _, rel := range rels {
					named := 0
					for _, o := range lb.Omissions {
						if o.Path == rel {
							named++
						}
					}
					want := 1
					// docs/adr is a conventional name, which a repository
					// may give a file.
					if block == nil || rel == "docs/adr" && name == "plain file" {
						want = 0
					}
					if named != want {
						t.Errorf("%s named %d times, want %d", rel, named, want)
					}
				}
			})
		}
	}
}

// A file beside the intent buckets is not a folder, and a release folder or
// the frozen log that stands there unread is named by its record.
func TestPackNamesAnUnreadRecordFileOnly(t *testing.T) {
	source := embarkableSourceFixture(t)
	mustWrite(t, filepath.Join(source, filepath.FromSlash(nativeIntentsDir), "README.md"), []byte("# Intents\n"))
	outside := t.TempDir()
	frozen := filepath.Join(source, filepath.FromSlash(nativeFrozenLog))
	release := filepath.Join(source, filepath.FromSlash(corereflect.RetrospectivesRelDir), "v9.9.9")
	for _, link := range []string{frozen, release} {
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(link); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, link); err != nil {
			t.Skip("no symbolic links here:", err)
		}
	}
	t.Setenv("HOME", t.TempDir())
	lb, err := Plan(source)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	var named []string
	for _, o := range lb.Omissions {
		named = append(named, o.Path)
	}
	for _, want := range []string{nativeFrozenLog, corereflect.RetrospectivesRelDir + "/v9.9.9/" + retrospectiveLeaf} {
		if !slices.Contains(named, want) {
			t.Errorf("omissions name %v, not %s", named, want)
		}
	}
	if slices.Contains(named, nativeIntentsDir+"/README.md") {
		t.Errorf("a file of the intents root is named as unread: %v", named)
	}
}

// A listing that stops at its cap is declared for intents as it is for
// principles.
func TestPlanDeclaresAPartlyListedIntentBucket(t *testing.T) {
	repo := t.TempDir()
	rel := nativeIntentsDir + "/planned"
	for _, n := range []string{"itd-1-a", "itd-2-b", "itd-3-c"} {
		mustWrite(t, filepath.Join(repo, filepath.FromSlash(rel), n+".md"), []byte("# x\n"))
	}
	ctx, err := newSourceContext(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer ctx.Close()
	ctx.listCap = 2
	pb := newPlanBuilder()
	planRescueSpine(ctx, pb)
	if len(pb.omissions) != 1 || pb.omissions[0].Path != rel {
		t.Errorf("omissions = %+v, want one naming %s", pb.omissions, rel)
	}
}
