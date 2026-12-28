package checklist_test

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// secret_named_test.go — where a write sets several files aside, the sentence
// about a secret names the file that holds it (iss-2612241040232726).

func TestTheSecretSentenceNamesTheFileThatHoldsIt(t *testing.T) {
	for name, secret := range map[string]string{"in the list": liveRel, "in the copy": mirrorRel} {
		t.Run(name, func(t *testing.T) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, sample()); err != nil {
				t.Fatal(err)
			}
			bad := sample()
			bad.Items[1].Title = "paste " + token()
			other := mirrorRel
			if secret == mirrorRel {
				other = liveRel
			}
			plant(t, abs(root, secret), marshal(t, bad))
			plant(t, abs(root, other), []byte("{not a list"))

			var beside checklist.Beside
			if _, err := checklist.UpdateKept(root, func(checklist.Result) (checklist.Checklist, error) {
				return sample(), nil
			}, &beside); err != nil {
				t.Fatal(err)
			}
			aside := append([]string{beside.Replaced}, beside.Aside...)
			if len(aside) != 2 {
				t.Fatalf("set aside: %+v", beside)
			}
			said := beside.SecretHeld()
			entries, err := os.ReadDir(abs(root, checklist.TierRelPath))
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, e := range entries {
				rel := checklist.TierRelPath + "/" + e.Name()
				if !strings.HasPrefix(e.Name(), "checklist.unreadable-") {
					continue
				}
				holds := strings.Contains(string(readFile(t, abs(root, rel))), token())
				if holds {
					found++
				}
				if named := strings.Contains(said, "A secret is why "+rel+" was set aside"); named != holds {
					t.Errorf("%s holds the secret: %t, named: %t in %q", rel, holds, named, said)
				}
			}
			if found != 1 {
				t.Fatalf("%d set-aside files hold the secret", found)
			}
			if strings.Contains(said, token()) {
				t.Error("the sentence repeats the secret")
			}
		})
	}
}
