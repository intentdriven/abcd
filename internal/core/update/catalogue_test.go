package update

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// catalogueOrigin serves the two things the catalogue check reads: the plugin
// catalogue on the default branch, at /raw/HEAD/<path>, and each release's
// checksums.txt. A nil catalogue is a 404.
type catalogueOrigin struct {
	srv       *httptest.Server
	catalogue []byte
	sums      map[string]string // tag -> checksums.txt
}

func newCatalogueOrigin(t *testing.T) *catalogueOrigin {
	t.Helper()
	o := &catalogueOrigin{sums: map[string]string{}}
	o.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/raw/HEAD/.claude-plugin/marketplace.json" && o.catalogue != nil {
			_, _ = w.Write(o.catalogue)
			return
		}
		var tag string
		if n, _ := fmt.Sscanf(r.URL.Path, "/releases/download/%s", &tag); n == 1 {
			tag, name, _ := strings.Cut(tag, "/")
			if s, ok := o.sums[tag]; ok && name == "checksums.txt" {
				_, _ = w.Write([]byte(s))
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(o.srv.Close)
	return o
}

const (
	sumV19 = "1111111111111111111111111111111111111111111111111111111111111111"
	sumV18 = "2222222222222222222222222222222222222222222222222222222222222222"
)

// pin writes a catalogue whose abcd entry names tag's archive with sum.
func (o *catalogueOrigin) pin(tag, sum string) {
	o.catalogue = []byte(fmt.Sprintf(`{"name":"abcd-marketplace","plugins":[{"name":"abcd","source":{"source":"archive","url":%q,"sha256":%q}}]}`,
		o.srv.URL+"/releases/download/"+tag+"/abcd-plugin-"+tag+".zip", sum))
}

func (o *catalogueOrigin) release(tag, sum string) {
	o.sums[tag] = sum + "  abcd-plugin-" + tag + ".zip\n" + sumV18 + "  abcd-darwin-arm64\n"
}

func catalogueUpdater(o *catalogueOrigin) *Updater {
	return newUpdater(o.srv.URL, nil, testAssetName, true, nil)
}

// TestCatalogueNamingTheReleaseHoldsNothing: the catalogue's entry names the
// release's own archive with the digest its checksums.txt publishes, so the
// release is offered.
func TestCatalogueNamingTheReleaseHoldsNothing(t *testing.T) {
	o := newCatalogueOrigin(t)
	o.release("v0.19.0", sumV19)
	o.pin("v0.19.0", sumV19)
	if h := catalogueUpdater(o).CatalogueHold("v0.19.0", false); h != nil {
		t.Fatalf("a catalogue naming the release held it: %+v", h)
	}
}

// TestCatalogueNamingAnOlderReleaseHolds is iss-2612131157019899: the release
// is out, its catalogue still names the previous one, and the update is held,
// naming the release the catalogue still names.
func TestCatalogueNamingAnOlderReleaseHolds(t *testing.T) {
	o := newCatalogueOrigin(t)
	o.release("v0.19.0", sumV19)
	o.pin("v0.18.3", sumV18)
	h := catalogueUpdater(o).CatalogueHold("v0.19.0", false)
	if h == nil {
		t.Fatal("a catalogue still naming v0.18.3 offered v0.19.0")
	}
	if h.Shape != HoldCatalogueBehind || h.Names != "v0.18.3" {
		t.Errorf("hold = %+v, want shape %s naming v0.18.3", h, HoldCatalogueBehind)
	}
	if !strings.Contains(h.Summary, "v0.19.0 is out") || !strings.Contains(h.Detail, "still names v0.18.3") {
		t.Errorf("the hold does not say the release is out and what the catalogue still names: %+v", h)
	}
	if !strings.Contains(h.Remedy, "abcd update") {
		t.Errorf("the remedy names no way on: %q", h.Remedy)
	}
}

// TestCatalogueUnreadableHoldsFailingClosed: a catalogue that cannot be read
// is never taken as naming the release.
func TestCatalogueUnreadableHoldsFailingClosed(t *testing.T) {
	for name, body := range map[string][]byte{"missing": nil, "not json": []byte("<html>"), "no abcd entry": []byte(`{"plugins":[]}`)} {
		t.Run(name, func(t *testing.T) {
			o := newCatalogueOrigin(t)
			o.release("v0.19.0", sumV19)
			o.catalogue = body
			h := catalogueUpdater(o).CatalogueHold("v0.19.0", false)
			if h == nil {
				t.Fatal("an unreadable catalogue offered the release")
			}
			if h.Shape != HoldCatalogueUnreadable || !strings.Contains(h.Summary, "could not be read") {
				t.Errorf("hold = %+v, want %s saying the catalogue could not be read", h, HoldCatalogueUnreadable)
			}
		})
	}
}

// TestCatalogueDigestMismatchHolds: the entry names the release's archive, but
// with a digest the release's checksums.txt does not publish for it.
func TestCatalogueDigestMismatchHolds(t *testing.T) {
	o := newCatalogueOrigin(t)
	o.release("v0.19.0", sumV19)
	o.pin("v0.19.0", sumV18)
	h := catalogueUpdater(o).CatalogueHold("v0.19.0", false)
	if h == nil || h.Shape != HoldCatalogueMismatch {
		t.Fatalf("hold = %+v, want %s", h, HoldCatalogueMismatch)
	}
	if !strings.Contains(h.Detail, sumV18) || !strings.Contains(h.Detail, sumV19) {
		t.Errorf("the mismatch names neither digest: %q", h.Detail)
	}
}

// TestCatalogueUnreadableChecksumsHolds: the digest cannot be compared when
// the release's checksums.txt cannot be read, so the update is held.
func TestCatalogueUnreadableChecksumsHolds(t *testing.T) {
	o := newCatalogueOrigin(t)
	o.sums["v0.19.0"] = "not a manifest"
	o.pin("v0.19.0", sumV19)
	if h := catalogueUpdater(o).CatalogueHold("v0.19.0", false); h == nil || h.Shape != HoldCatalogueUnreadable {
		t.Fatalf("hold = %+v, want %s", h, HoldCatalogueUnreadable)
	}
}

// TestCatalogueAheadOfANamedReleaseHoldsNothing: naming an older release is
// the one way back (ahoy.LowerReleaseMarkCommand), and a catalogue that has
// moved past it is not a catalogue still to be repointed. A bare update to a
// release the catalogue does not name is held.
func TestCatalogueAheadOfANamedReleaseHoldsNothing(t *testing.T) {
	o := newCatalogueOrigin(t)
	o.release("v0.18.3", sumV18)
	o.pin("v0.19.0", sumV19)
	if h := catalogueUpdater(o).CatalogueHold("v0.18.3", true); h != nil {
		t.Errorf("a named release the catalogue has moved past was held: %+v", h)
	}
	if h := catalogueUpdater(o).CatalogueHold("v0.18.3", false); h == nil {
		t.Error("a bare update to a release its catalogue does not name was offered")
	}
}

// TestCatalogueWithNoPublishedDigestHolds: the catalogue's digest is compared
// with the one the release publishes, and a release that publishes none for
// the archive (no checksums.txt, or one that does not list it) proves
// nothing, so the update is held, failing closed.
func TestCatalogueWithNoPublishedDigestHolds(t *testing.T) {
	for name, sums := range map[string]string{
		"no checksums.txt":   "",
		"archive not listed": sumV18 + "  abcd-darwin-arm64\n",
	} {
		t.Run(name, func(t *testing.T) {
			o := newCatalogueOrigin(t)
			if sums != "" {
				o.sums["v0.19.0"] = sums
			}
			o.pin("v0.19.0", sumV19)
			h := catalogueUpdater(o).CatalogueHold("v0.19.0", false)
			if h == nil || h.Shape != HoldCatalogueUnreadable || !strings.Contains(h.Detail, "abcd-plugin-v0.19.0.zip") {
				t.Fatalf("hold = %+v, want %s naming the archive", h, HoldCatalogueUnreadable)
			}
		})
	}
}

// TestHoldRemedyNamesTheWayOn: the remedy is the wait and the install's own
// next step, after what the run left undone when it says so; a behind hold
// says why the catalogue lags, and an unreadable one names the way back.
func TestHoldRemedyNamesTheWayOn(t *testing.T) {
	behind := &Hold{Shape: HoldCatalogueBehind, Wait: "once x names v0.19.0"}
	behind.SetRemedy("take a plugin update in the host", "nothing was installed", false)
	if want := "nothing was installed; the catalogue is repointed on its own pull request after a release publishes; once x names v0.19.0, take a plugin update in the host"; behind.Remedy != want {
		t.Errorf("remedy = %q, want %q", behind.Remedy, want)
	}
	behind.SetRemedy("run `abcd update`", "", true)
	if strings.HasPrefix(behind.Remedy, "nothing") || !strings.HasSuffix(behind.Remedy, "once x names v0.19.0, run `abcd update`") {
		t.Errorf("remedy with nothing undone = %q", behind.Remedy)
	}
	unread := &Hold{Shape: HoldCatalogueUnreadable, Wait: "once the catalogue can be read"}
	unread.SetRemedy("run `abcd update`", "", true)
	if !strings.Contains(unread.Remedy, "once the catalogue can be read, run `abcd update`") ||
		!strings.Contains(unread.Remedy, "`abcd update <tag>`") {
		t.Errorf("unreadable remedy = %q, want the wait and the way back", unread.Remedy)
	}
	// An install shape abcd update refuses (a plugin root, a Homebrew
	// install) is not told to name a tag to it.
	unread.SetRemedy("take a plugin update in the host", "", false)
	if strings.Contains(unread.Remedy, "abcd update <tag>") || !strings.Contains(unread.Remedy, "once the catalogue can be read, take a plugin update in the host") {
		t.Errorf("unreadable remedy for a shape update refuses = %q", unread.Remedy)
	}
}
