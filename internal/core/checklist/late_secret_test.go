package checklist_test

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// late_secret_test.go — a secret that shows only when the write looks again at
// a file the read could not use (iss-2612241040232726).

func TestASecretFoundAtTheSecondLookIsSaid(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	bad := sample()
	bad.Items[1].Title = "paste " + token()
	away := true
	restore := checklist.SwapOwnerForTest(func(fi os.FileInfo) (uint32, error) {
		if away && fi.Name() == "checklist.last-good.json" {
			return uint32(os.Getuid()) + 1, nil
		}
		return fsutil.InfoOwnerUID(fi)
	})
	defer restore()
	var beside checklist.Beside
	_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		plant(t, abs(root, mirrorRel), marshal(t, bad))
		away = false
		return res.Checklist, nil
	}, &beside)
	if err != nil {
		t.Fatal(err)
	}
	if said := beside.SecretHeld(); !strings.Contains(said, "still holds the secret") {
		t.Errorf("the write says %q of %v", said, setAside(t, root))
	}
}
