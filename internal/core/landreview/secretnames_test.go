package landreview

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// A file that holds a secret by its name is refused wherever it sits.
func TestMoreSecretHolderNamesAreRefused(t *testing.T) {
	for _, p := range []string{
		"prod.env", "conf/staging.ENV", ".envrc", "home/.ssh/id_ecdsa", "id_dsa", ".netrc", ".npmrc", "x/.pgpass",
		"store.jks", "app.keystore", "infra/prod.tfvars", "infra/terraform.tfstate", "infra/terraform.tfstate.backup",
		"service-account.json", "gcp/service-account-prod.json", "Service-Account.JSON",
	} {
		if !secretName(p, nil) {
			t.Errorf("%s is named like a secret holder but passes", p)
		}
	}
	for _, p := range []string{"README.md", "env.go", "environment.json", "service.json", "keys.go", ".env.example", "a/.env.sample"} {
		if secretName(p, nil) {
			t.Errorf("%s is refused as a secret holder", p)
		}
	}
}

// A test key under a test-fixture folder passes by that folder's convention,
// for the two key spellings only; no other holder passes by it.
func TestAFixtureFolderPassesATestKeyOnly(t *testing.T) {
	for _, p := range []string{"testdata/server.pem", "internal/tls/testdata/certs/server.key", "spec/fixtures/ca.pem", "web/__fixtures__/dev.key"} {
		if secretName(p, nil) {
			t.Errorf("%s is a fixture and should pass", p)
		}
	}
	for _, p := range []string{"testdata/.env", "testdata/id_rsa", "fixtures/prod.tfstate", "testdata/store.p12", "certs/server.pem", "testdata-old/server.pem", "mytestdata/server.key"} {
		if !secretName(p, nil) {
			t.Errorf("%s passes though no fixture convention covers it", p)
		}
	}
}

// A path the repository's own declared list names passes, by exact path or by
// a folder ending in a slash; nothing else does.
func TestADeclaredFixturePathPasses(t *testing.T) {
	declared := []string{"tools/certs/dev.pem", "samples/keys/"}
	for _, p := range []string{"tools/certs/dev.pem", "samples/keys/a.key", "samples/keys/deep/b.pem"} {
		if secretName(p, declared) {
			t.Errorf("%s is declared and should pass", p)
		}
	}
	for _, p := range []string{"tools/certs/prod.pem", "samples/keysx/a.key", "other/tools/certs/dev.pem"} {
		if !secretName(p, declared) {
			t.Errorf("%s is not declared but passes", p)
		}
	}
}

func fixtureRepo(t *testing.T, config string, files map[string]string, configAtHeadOnly bool) (root, base, head string) {
	t.Helper()
	root = t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = gittest.Env(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("a.txt", "a\n")
	if config != "" && !configAtHeadOnly {
		write(".abcd/config.json", config)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	base = git("rev-parse", "HEAD")
	for n, s := range files {
		write(n, s)
	}
	if config != "" && configAtHeadOnly {
		write(".abcd/config.json", config)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "change")
	head = git("rev-parse", "HEAD")
	return root, base, head
}

// The review of a change touching a fixture key goes through where the
// repository declared it, or where a fixture folder holds it, and is refused
// for the same key anywhere else.
func TestAssembleSendsADeclaredOrFolderFixtureAndRefusesTheRest(t *testing.T) {
	declared := `{"land_review":{"fixture_paths":["tools/certs/dev.pem"]}}`
	root, base, head := fixtureRepo(t, declared, map[string]string{
		"tools/certs/dev.pem":     "test key words\n",
		"pkg/testdata/server.key": "test key words\n",
	}, false)
	if _, err := assemble(root, base, head, "tok"); err != nil {
		t.Errorf("declared and folder fixtures refused: %v", err)
	}
	root, base, head = fixtureRepo(t, declared, map[string]string{"tools/certs/prod.pem": "words\n"}, false)
	if _, err := assemble(root, base, head, "tok"); err == nil || !strings.Contains(err.Error(), "prod.pem") {
		t.Errorf("an undeclared key was not refused: %v", err)
	}
	// A list the change itself adds does not clear the change's own files.
	root, base, head = fixtureRepo(t, declared, map[string]string{"tools/certs/dev.pem": "words\n"}, true)
	if _, err := assemble(root, base, head, "tok"); err == nil || !strings.Contains(err.Error(), "dev.pem") {
		t.Errorf("a list added by the change cleared its own file: %v", err)
	}
}
