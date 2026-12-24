package landreview

import "testing"

// A shell or interpreted file named like a credentials or environment holder
// is refused whole; compiled source and prose of that name is sent.
func TestInterpretedCredentialAndEnvFilesAreRefused(t *testing.T) {
	for _, p := range []string{
		"credentials.py", "credentials.rb", "credentials.php", "credentials.js", "credentials.sh",
		"prod.env.sh", "local.env.py", "web/app.env.js", "config.env.py", "ops/id_rsa_deploy.sh", "kubeconfig.sh",
	} {
		if !secretName(p, nil) {
			t.Errorf("%s passes", p)
		}
	}
	for _, p := range []string{
		"credentials.go", "credentials.ts", "credentials.md", "vitest.env.ts", "id_rsa_test.go", "kubeconfig.py", "kubeconfig_test.go",
	} {
		if secretName(p, nil) {
			t.Errorf("%s is refused", p)
		}
	}
}
