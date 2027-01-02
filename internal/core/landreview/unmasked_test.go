package landreview

import (
	"context"
	"strings"
	"testing"
)

// No path the run leaves out or refuses is shown unmasked (folder.go,
// bundle.go).

// byLine is a scan setting that finds a name only where the section to fill in
// has it, never in the name looked at alone.
const byLine = `{"patterns":{"by-line":{"regex":"read in file (zzid-[0-9]{8})","kind":"pattern",` +
	`"label":"by line","severity":"hard_fail"}}}` + "\n"

func TestAPathMaskedOnlyByItsLineIsShownNowhere(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{".abcd/config/pii.json": byLine}, func(root string) {
		writeFiles(t, root, map[string]string{"zzid-12345678.txt": "a new line\n"})
	})
	p.turns(p.passes("SHIP"))
	res, err := Run(context.Background(), p.options(t, RoleCode))
	if res.Path == "" {
		t.Fatal(err)
	}
	if len(res.LeftOut) != 1 || strings.Contains(res.LeftOut[0], "zzid-") {
		t.Errorf("left out %q", res.LeftOut)
	}
	_, section, _ := strings.Cut(p.sent(t, 0).material(t), "LEFT OUT OF THE PROJECT FOLDER ===\n")
	section, _, _ = strings.Cut(section, "===")
	if section == "" || strings.Contains(section, "zzid-") {
		t.Errorf("the request's section: %q", section)
	}
	for line := range strings.SplitSeq(mustRead(t, res.Path), "\n") {
		if strings.HasPrefix(line, "Left out") && strings.Contains(line, "zzid-") {
			t.Errorf("the return: %s", line)
		}
	}
}

// The list is held to real paths, and its refusal shows masked ones.
func TestTheListComparesRealPathsAndShowsMaskedOnes(t *testing.T) {
	key := masking()
	setup := func(t *testing.T) *providerSetup {
		return newProviderSetupOn(t, map[string]string{"docs/old.txt": "old\n"}, func(root string) {
			writeFiles(t, root, map[string]string{"dir-" + key + "/new.txt": "a new line\n"})
		})
	}
	list := func(extra string) string {
		return listed(`"diff","commit_messages","path:a.txt","path:.gitignore","path:b.txt","path:docs/**"` + extra)
	}
	t.Run("refused", func(t *testing.T) {
		p := setup(t)
		p.bundles(t, list(""))
		p.turns(p.passes("SHIP"))
		_, err := Run(context.Background(), p.options(t, RoleCode))
		if err == nil || !strings.Contains(err.Error(), "does not let") || strings.Contains(err.Error(), key) {
			t.Fatalf("%v", err)
		}
	})
	t.Run("allowed", func(t *testing.T) {
		p := setup(t)
		p.bundles(t, list(`,"path:dir-`+key[:8]+`*/new.txt"`))
		p.turns(p.passes("SHIP"))
		res, err := Run(context.Background(), p.options(t, RoleCode))
		if res.Path == "" {
			t.Fatal(err)
		}
	})
}
