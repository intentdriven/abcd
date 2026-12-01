package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeAppFile(t *testing.T, root, body string) {
	t.Helper()
	dir := filepath.Join(root, ".abcd", "relay")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, AppFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestReadAppClientID: a local session reads its GitHub App's public client
// id from .abcd/relay/github-app.json, which repository setup writes; no file
// is no client id, and a file that is not exactly that is refused.
func TestReadAppClientID(t *testing.T) {
	root := t.TempDir()
	if id, err := ReadAppClientID(root); id != "" || err != nil {
		t.Fatalf("no file: %q %v, want none and no error", id, err)
	}
	writeAppFile(t, root, `{"client_id": "Iv23liExample01", "note": "written by abcd"}`)
	if id, err := ReadAppClientID(root); id != "Iv23liExample01" || err != nil {
		t.Fatalf("a client id: %q %v", id, err)
	}
	for _, bad := range []string{
		`not json`,
		`{"client_id": 7}`,
		`{"client_id": ""}`,
		`{"client_id": "has space"}`,
		`{"client_id": "` + strings.Repeat("a", 101) + `"}`,
		`{"client_id": "Iv1.ok", "client_secret": "never here"}`,
		// GitHub's App creation hands back these beside the client id;
		// a file pasted from it is refused whichever of them it keeps.
		`{"client_id": "Iv1.ok", "webhook_secret": "never here"}`,
		`{"client_id": "Iv1.ok", "pem": "never here"}`,
		`{"client_id": "Iv1.ok", "Client_Secret": "never here"}`,
		`{"client_id": "Iv1.ok", "private_key": "never here"}`,
		`{"client_id": "Iv1.ok", "token": "never here"}`,
		// A private key under a name that does not say so.
		`{"client_id": "Iv1.ok", "note": "-----BEGIN ` + `RSA PRIVATE KEY-----\nAAAA\n-----END RSA PRIVATE KEY-----"}`,
		// The same, escaped in the JSON and nested.
		`{"client_id": "Iv1.ok", "extra": {"k": ["-----BEGIN ` + `RSA PRIVATE\u0020KEY-----"]}}`,
		// A name that says it carries a secret, at any depth, escaped, or in
		// an object inside a list.
		`{"client_id": "Iv1.ok", "app": {"client_secret": "never here"}}`,
		`{"client_id": "Iv1.ok", "client\u005fsecret": "never here"}`,
		`{"client_id": "Iv1.ok", "list": [{"Password": "never here"}]}`,
		`{"client_id": "Iv1.ok", "api_key": "never here"}`,
		// A private key in a member repeated after it, which a map keeps only
		// the last value of.
		`{"client_id": "Iv1.ok", "note": "-----BEGIN ` + `RSA PRIVATE KEY-----", "note": "x"}`,
	} {
		writeAppFile(t, root, bad)
		if id, err := ReadAppClientID(root); err == nil {
			t.Errorf("%s: %q accepted", bad, id)
		}
	}
	// Values are not names: a nested container ends and the next member is
	// still judged by its name, and a word in a value is only a word.
	writeAppFile(t, root, `{"extra": {"list": ["a", {"b": 1}]}, "client_id": "Iv23liExample01", "note": "no secret is kept here"}`)
	if id, err := ReadAppClientID(root); id != "Iv23liExample01" || err != nil {
		t.Fatalf("values that only mention a secret: %q %v", id, err)
	}
	// The first offending member in the file is the one named.
	writeAppFile(t, root, `{"client_id": "Iv1.ok", "webhook_secret": "x", "client_secret": "y"}`)
	if _, err := ReadAppClientID(root); err == nil || !strings.Contains(err.Error(), `"webhook_secret"`) || strings.Contains(err.Error(), "client_secret") {
		t.Errorf("two secret members: %v, want the first, webhook_secret, named alone", err)
	}
	writeAppFile(t, root, `{"client_id": "`+strings.Repeat("a", 70<<10)+`"}`)
	if _, err := ReadAppClientID(root); err == nil {
		t.Error("an oversized file was read")
	}
	// A symlink is not followed out of the checkout.
	outside := filepath.Join(t.TempDir(), "app.json")
	if err := os.WriteFile(outside, []byte(`{"client_id": "Iv1.elsewhere"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, ".abcd", "relay", AppFile)
	_ = os.Remove(link)
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if id, err := ReadAppClientID(root); err == nil {
		t.Errorf("a symlink was followed: %q", id)
	}
}
