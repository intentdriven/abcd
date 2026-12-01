package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
)

// AppFile is the file, under BlueprintDir, naming the team's GitHub App's
// public client id: `{"client_id": "…"}`. Repository setup writes it; a local
// session (`abcd session start`) reads it, and offers GitHub's device flow,
// which needs the client id and no secret (adr-2610161400542916). It holds
// nothing secret: whenever it is read, a file with a member, at any depth,
// whose name says it carries a secret, or with a private key anywhere, is
// refused, so no step goes on with what GitHub hands back when an App is
// created (client_secret, webhook_secret, pem) left beside the client id.
const AppFile = "github-app.json"

// maxAppFile bounds the file's size.
const maxAppFile = 64 << 10

// secretMemberRe matches, case-insensitively, a member name that says it
// carries a secret.
var secretMemberRe = regexp.MustCompile(`(?i)secret|pem|private|key|token|passw|credential`)

// privateKeyMarker ends the opening line of a PEM-encoded private key.
const privateKeyMarker = "PRIVATE KEY-----"

// refuseAppSecrets walks every token of the app file in order and refuses the
// first member, at any depth, whose name says it carries a secret, and the
// first string anywhere that carries a PEM private key. The decoder hands
// back names and strings with their escapes decoded, so an escape cannot hide
// either, and a walk sees a repeated member every time it appears, where
// decoding into a map would keep only its last value.
func refuseAppSecrets(name string, raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	// Each open container, and whether it is an object whose next token is a
	// member name.
	type open struct{ object, wantName bool }
	var stack []open
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s is not a JSON object", name)
		}
		switch t := tok.(type) {
		case json.Delim:
			if t == '{' || t == '[' {
				stack = append(stack, open{object: t == '{', wantName: t == '{'})
				continue
			}
			stack = stack[:len(stack)-1]
		case string:
			if n := len(stack); n > 0 && stack[n-1].wantName {
				if secretMemberRe.MatchString(t) {
					return fmt.Errorf("%s holds a member named %q, and a secret never belongs in the repository; keep only client_id", name, t)
				}
				stack[n-1].wantName = false
				continue
			}
			if strings.Contains(t, privateKeyMarker) {
				return fmt.Errorf("%s holds a private key, which never belongs in the repository; keep only client_id", name)
			}
		}
		// A value has ended; in an object the next token names a member.
		if n := len(stack); n > 0 && stack[n-1].object {
			stack[n-1].wantName = true
		}
	}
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
	if err := refuseAppSecrets(name, raw); err != nil {
		return "", err
	}
	var id string
	if err := json.Unmarshal(app["client_id"], &id); err != nil || !ValidClientID(id) {
		return "", fmt.Errorf("%s names no client_id a GitHub App could have", name)
	}
	return id, nil
}
