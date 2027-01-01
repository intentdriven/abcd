package fence

import (
	"os"
	"runtime"
	"testing"
)

// TestNothingBelowTheVolumesFolderIsTheSystems: folders have second names below
// /System/Volumes, so nothing there counts as one every launch may read,
// however the name is spelled.
func TestNothingBelowTheVolumesFolderIsTheSystems(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("abcd fences on macOS alone")
	}
	if !ReadByEveryLaunch("/usr/share") {
		t.Fatal("/usr/share is not read by every launch")
	}
	tried := 0
	for _, p := range []string{
		"/System/Volumes/Data/private/etc/ssl/cert.pem",
		"/System/volumes/Data/private/etc/ssl/cert.pem",
		"/System/Volumes",
	} {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		tried++
		if ReadByEveryLaunch(p) {
			t.Errorf("%s counts as the system's own", p)
		}
	}
	if tried == 0 {
		t.Skip("no /System/Volumes here")
	}
}
