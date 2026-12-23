package landreview

import (
	"context"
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

// No folder name clears a secret-named file: only the base's declared list does.
func TestNoFolderClearsASecretNamedFile(t *testing.T) {
	for _, p := range []string{
		"testdata/server.pem", "internal/tls/testdata/certs/server.key", "spec/fixtures/ca.pem", "web/__fixtures__/dev.key",
		"testdata/.env", "testdata/id_rsa", "fixtures/prod.tfstate", "testdata/store.p12", "certs/server.pem", "mytestdata/server.key",
	} {
		if !secretName(p, nil) {
			t.Errorf("%s passes though only a declared path clears a secret name", p)
		}
	}
}

// Every further file named for what it holds is refused, and the public half
// of a key pair and the templates are not.
func TestFurtherSecretHolderNamesAreRefused(t *testing.T) {
	for _, p := range []string{
		"credentials", "home/.aws/credentials", "application_default_credentials.json", "gcloud/Application_Default_Credentials.json",
		"client_secret.json", "client_secret_123.apps.json", ".git-credentials", "home/.pypirc", ".dockercfg", "web/.htpasswd",
		"kubeconfig", ".kube/kubeconfig", "putty/key.ppk", "prod.env.local", "app.env.production", "id_rsa.bak", "id_rsa_work",
		"id_ed25519.old", "id_ed25519_x", "id_ecdsa.bak", "id_ecdsa_work", "id_dsa.bak", "ssh/ID_RSA_WORK",
	} {
		if !secretName(p, nil) {
			t.Errorf("%s is named like a secret holder but passes", p)
		}
	}
	for _, p := range []string{"id_rsa.pub", "id_ed25519.pub", "id_ecdsa.pub", "id_rsa_work.pub", "credentials.go", "app.env.example", "app.env.sample", "kubeconfig.go", "client_secrets.go"} {
		if secretName(p, nil) {
			t.Errorf("%s is refused as a secret holder", p)
		}
	}
}

// A backslash is a character of the name, in the declared test and in the base
// name alike: it is not a separator in either.
func TestABackslashIsLiteralInDeclaredPathsAndNames(t *testing.T) {
	if !secretName(`tools\certs\dev.pem`, []string{"tools/certs/dev.pem"}) {
		t.Error("a backslash path cleared a slash-declared path")
	}
	if !secretName(`samples\keys\a.key`, []string{"samples/keys/"}) {
		t.Error("a backslash path cleared a declared folder")
	}
	if secretName(`dir\id_rsa`, nil) {
		t.Error("a backslash was read as a separator in the base name")
	}
	if !secretName(`dir\x.pem`, nil) {
		t.Error("a pem with a backslash in its name passes")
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
// repository declared it, and is refused for the same key anywhere else, under
// a fixture folder included.
func TestAssembleSendsADeclaredFixtureAndRefusesTheRest(t *testing.T) {
	declared := `{"land_review":{"fixture_paths":["tools/certs/dev.pem"]}}`
	root, base, head := fixtureRepo(t, declared, map[string]string{
		"tools/certs/dev.pem": "test key words\n",
	}, false)
	if _, err := assemble(context.Background(), root, base, head, "tok"); err != nil {
		t.Errorf("a declared fixture refused: %v", err)
	}
	root, base, head = fixtureRepo(t, declared, map[string]string{"pkg/testdata/server.key": "words\n"}, false)
	if _, err := assemble(context.Background(), root, base, head, "tok"); err == nil || !strings.Contains(err.Error(), "server.key") {
		t.Errorf("a key under a fixture folder was not refused: %v", err)
	}
	root, base, head = fixtureRepo(t, declared, map[string]string{"tools/certs/prod.pem": "words\n"}, false)
	if _, err := assemble(context.Background(), root, base, head, "tok"); err == nil || !strings.Contains(err.Error(), "prod.pem") {
		t.Errorf("an undeclared key was not refused: %v", err)
	}
	// A list the change itself adds does not clear the change's own files.
	root, base, head = fixtureRepo(t, declared, map[string]string{"tools/certs/dev.pem": "words\n"}, true)
	if _, err := assemble(context.Background(), root, base, head, "tok"); err == nil || !strings.Contains(err.Error(), "dev.pem") {
		t.Errorf("a list added by the change cleared its own file: %v", err)
	}
}

// A file named secret or secrets with a data extension is refused by name; a
// source or prose file of that name is sent.
func TestSecretsDataFilesAreRefusedAndSourceFilesAreNot(t *testing.T) {
	for _, p := range []string{
		"config/secrets.yml", "secrets.yaml", "secrets.json", "deploy/secret.toml", "secret.ini", "secrets.env",
		"Secrets.TXT", "secret.properties", "secrets.prod.xml",
	} {
		if !secretName(p, nil) {
			t.Errorf("%s is not refused", p)
		}
	}
	for _, p := range []string{
		"secrets.go", "secret_test.py", "secret.ts", "docs/secrets.md", "mysecrets.yml", "secretsmanager.json",
	} {
		if secretName(p, nil) {
			t.Errorf("%s is refused", p)
		}
	}
}
