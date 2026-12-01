package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
)

// AppFile is the file, under BlueprintDir, naming the team's GitHub App's
// public client id: `{"client_id": "…"}`. Repository setup writes it; a local
// session (`abcd session start`) reads it, and offers GitHub's device flow,
// which needs the client id and no secret (adr-2610161400542916). It holds
// nothing secret: a file with a member whose name says it carries a secret, or
// with a private key under any name, is refused, so what GitHub hands back
// when an App is created (client_secret, webhook_secret, pem) is never
// committed beside the client id.
const AppFile = "github-app.json"

// maxAppFile bounds the file's size.
const maxAppFile = 64 << 10

// secretMemberRe matches, case-insensitively, a member name that says it
// carries a secret.
var secretMemberRe = regexp.MustCompile(`(?i)secret|pem|private|token|password|credential`)

// privateKeyMarker ends the opening line of a PEM-encoded private key.
const privateKeyMarker = "PRIVATE KEY-----"

// holdsPrivateKey reports whether any string inside the decoded value v, at
// any depth, carries a PEM private key. The decoded strings are judged, so an
// escape in the file's JSON cannot hide the marker.
func holdsPrivateKey(v any) bool {
	switch t := v.(type) {
	case string:
		return strings.Contains(t, privateKeyMarker)
	case []any:
		for _, e := range t {
			if holdsPrivateKey(e) {
				return true
			}
		}
	case map[string]any:
		for _, e := range t {
			if holdsPrivateKey(e) {
				return true
			}
		}
	}
	return false
}

// clientIDRe is the shape the page and the relay take for a client id.
var clientIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)

// ValidClientID reports whether s is a client id the relay passes on.
func ValidClientID(s string) bool { return clientIDRe.MatchString(s) }

// ReadAppClientID reads the client id AppFile names in the checkout at root.
// No file is no client id and no error. The file is read through the
// checkout's root, so a symlink cannot lead it elsewhere.
func ReadAppClientID(root string) (string, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer r.Close()
	name := path.Join(BlueprintDir, AppFile)
	info, err := r.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", name)
	}
	f, err := r.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxAppFile+1))
	if err != nil {
		return "", err
	}
	if len(raw) > maxAppFile {
		return "", fmt.Errorf("%s is larger than %d bytes", name, maxAppFile)
	}
	var app map[string]json.RawMessage
	if err := json.Unmarshal(raw, &app); err != nil {
		return "", fmt.Errorf("%s is not a JSON object", name)
	}
	members := make([]string, 0, len(app))
	for k := range app {
		members = append(members, k)
	}
	sort.Strings(members)
	for _, k := range members {
		if secretMemberRe.MatchString(k) {
			return "", fmt.Errorf("%s holds a member named %q, and a secret never belongs in the repository; keep only client_id", name, k)
		}
		var v any
		if err := json.Unmarshal(app[k], &v); err != nil {
			return "", fmt.Errorf("%s is not a JSON object", name)
		}
		if holdsPrivateKey(v) {
			return "", fmt.Errorf("%s holds a private key in %q, which never belongs in the repository; keep only client_id", name, k)
		}
	}
	var id string
	if err := json.Unmarshal(app["client_id"], &id); err != nil || !ValidClientID(id) {
		return "", fmt.Errorf("%s names no client_id a GitHub App could have", name)
	}
	return id, nil
}
