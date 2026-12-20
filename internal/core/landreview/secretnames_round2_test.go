package landreview

import "testing"

// More files named for what they hold are refused.
func TestRoundTwoSecretHolderNamesAreRefused(t *testing.T) {
	for _, p := range []string{
		"service_account.json", "gcp/service_account_prod.json", "serviceAccountKey.json", "keys/serviceAccountKey-prod.json",
		"serviceaccount.json", "ServiceAccount-x.json",
		"etc/ssh/ssh_host_rsa_key", "ssh_host_ed25519_key", "deploy_key", "keys/signing_key",
		"AuthKey_ABC123.p8", "apple/key.p8",
		"kubeconfig", "kubeconfig-prod", ".kube/kubeconfig.yaml",
		"credentials.json", "credentials.csv", "aws/credentials.ini", "accessKeys.csv", "AccessKeys.CSV",
		".env-local", ".env_prod", ".env-production", ".vault-token", "home/.vault-token", ".yarnrc.yml",
		".env.pub", "infra/terraform.tfstate.pub", "prod.tfstate.pub", "app.env.pub",
	} {
		if !secretName(p, nil) {
			t.Errorf("%s is named like a secret holder but passes", p)
		}
	}
}

// A source file named like a secret holder is sent, and so are the public
// halves the allowance names.
func TestRoundTwoSourceFilesAndPublicHalvesPass(t *testing.T) {
	for _, p := range []string{
		"vitest.env.ts", "web/app.env.js", "config.env.py", "id_rsa_test.go", "id_ed25519_x.rs", "id_ecdsa.md",
		"credentials.go", "credentials.ts", "kubeconfig_test.go", "kubeconfig.md", "kubeconfig.py",
		"id_rsa.pub", "id_rsa_work.pub", "id_ed25519.pub", "server.key.pub", "server.pem.pub",
	} {
		if secretName(p, nil) {
			t.Errorf("%s is refused", p)
		}
	}
	// Every other pattern still refuses a name with a source extension.
	for _, p := range []string{".env.go", ".env.local.ts", "terraform.tfstate.go", "x.tfstate.md", "dev.env", "id_rsa", "ssh_host_rsa_key"} {
		if !secretName(p, nil) {
			t.Errorf("%s passes though only some patterns give way to a source extension", p)
		}
	}
}
