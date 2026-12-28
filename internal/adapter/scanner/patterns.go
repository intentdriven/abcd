package scanner

import (
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Pattern is one compiled secret regex plus its metadata. Skip is the RE2
// lookaround replacement: when non-nil it is called with the full match and,
// when it returns true, the match is discarded (mirrors the negative lookaheads
// the Python patterns used, which RE2 cannot express).
type Pattern struct {
	Name     string
	Kind     string
	Label    string
	Re       *regexp.Regexp
	Severity Severity
	Skip     func(match string) bool // nil == no skip
	// SkipAt is the context-aware form of Skip: it receives the whole line and
	// the match's half-open byte span, so a pattern can reject a match by what
	// SURROUNDS it — the thing RE2 cannot express and Skip cannot see. The
	// network patterns need it to tell a host from a filename (".work.local/")
	// and a quad from a longer dotted run ("1.2.3.4.5.6"). nil == no skip.
	SkipAt     func(line string, start, end int) bool
	Suggestion string
}

// awsExample is the canonical AWS-docs example key, widely used as a test
// placeholder; it must never be flagged (ported neg-lookahead).
const awsExample = "AKIAIOSFODNN7EXAMPLE"

// rpRedactedPlaceholder is the sanitised RepoPrompt sessionKey value; a match
// carrying it is already redacted and must not be re-flagged.
const rpRedactedPlaceholder = "<RP-SESSION-UUID-REDACTED>"

// kindPEMPrivateKey is the one bundled secret kind whose finding is a BLOCK
// rather than a token: Redact consumes the body lines after it (pem.go) and
// masks its span whole (maskedWhole).
const kindPEMPrivateKey = "token:pem_private_key"

// openAILegacyKeyBody is the legacy OpenAI key's shape after its leading
// boundary (gitleaks' openai-api-key rule, second alternative).
const openAILegacyKeyBody = `sk-[A-Za-z0-9]{20}T3BlbkFJ[A-Za-z0-9]{20}`

var (
	openAILegacyKeyRe      = regexp.MustCompile(`\b` + openAILegacyKeyBody)
	openAILegacyKeyWholeRe = regexp.MustCompile(`^` + openAILegacyKeyBody + `$`)
)

// openAILegacyKeyWhole reports whether a plain sk- match is exactly a legacy
// OpenAI key, which the legacy rule already reports by its own kind. A longer
// run that merely opens like one is not skipped: the legacy rule covers only
// its first 51 bytes, and the plain rule's span is what masks the rest.
func openAILegacyKeyWhole(m string) bool { return openAILegacyKeyWholeRe.MatchString(m) }

// skAfterWord reports whether a plain sk- match is the tail of a word
// ending in "sk", which only the glued sweep can see: the bounded pattern's
// leading \b already refuses any word character before it. The sweep drops
// that anchor, so task-<commit sha>, disk-<serial>, a desk-<id> path segment
// and a word glued straight onto a run read as a key, and every redactor masked
// them.
//
// The skip needs the whole alphanumeric run before the match, back to the
// nearest '_' or non-word byte, to be shaped like a word — lowercase letters,
// an uppercase first letter at most, no more than maxSKWordLen of them — and
// not merely a lowercase letter right before it. A key glued behind another
// token is recovered at the junction with that token, whose tail is a random
// run; one that happens to end in a lowercase letter would otherwise drop the
// key and leave its body raw beside a masked neighbour. The glue a key is
// pasted behind ('_', a digit, an uppercase letter: my_, v2, X) is never
// word-shaped, so it is still reported, while a page name's my_task-<sha> is
// the word "task" after its '_'.
func skAfterWord(line string, start, _ int) bool {
	i := start
	for i > 0 && start-i <= maxSKWordLen && line[i-1] != '_' && isWordByte(line[i-1]) {
		i--
	}
	scanMeter.charge(stageSkipAt, start-i+1)
	if i == start || start-i > maxSKWordLen {
		return false
	}
	for k := i; k < start; k++ {
		c := line[k]
		if c >= 'a' && c <= 'z' || k == i && c >= 'A' && c <= 'Z' {
			continue
		}
		return false
	}
	return line[start-1] >= 'a' && line[start-1] <= 'z'
}

// maxSKWordLen bounds the word skAfterWord accepts before a plain sk-
// match: a longer run is not read as a word, and the walk back stops there.
const maxSKWordLen = 64

// pemPrivateKeyPattern assembles the bundled pem_private_key regex from named
// pieces: the two armour markers (the five-dash RFC 7468 / OpenSSH / PGP form,
// and the four-dash RFC 4716 form an SSH2 private key carries), the separator a
// one-line rendering puts between body chunks, a body chunk long enough to be
// key material, and the short final padding chunk a real body ends on.
//
// The separator is a blank or a tab, the literal \n or \r escape of a JSON or
// YAML dump — escaped once or twice, since a string serialised inside another
// string doubles its backslashes — the quote-and-comma run between the
// elements of a JSON array that holds one body line per element, with its
// quotes escaped where that array was itself serialised into a string
// (iss-2609251553082721), or the <br> element or newline entity an HTML
// rendering joins lines with. The armour markers are pem.go's pemBegin and
// pemEnd, so the pattern and the block consumer open on the same headers.
//
// The three alternatives are ordered so a CLOSED block wins: only there is a
// short final chunk safe unconditionally, because the END marker after it is
// the evidence that it belongs to the key. In an open block the short chunk is
// judged on ITSELF (iss-2609020127210042 residual (a)): it is the key's tail
// where it carries a byte a word cannot — the '=' pad, a digit, '+' or '/' —
// or where it ends the line. Judging it on what follows let prose after a
// pasted key keep the tail ("… QQQ= and then prose" stored "QQQ="); judging it
// on its alphabet takes that tail and still leaves "and" to the sentence. What
// remains is a letters-only tail with prose after it, which only an entropy
// rule could tell from a word (iss-96).
func pemPrivateKeyPattern() string {
	const (
		begin = pemBegin
		end   = pemEnd
		sep   = `(?:[ \t,"']|\\{1,3}["']|\\{1,2}[nr]|<br\s*/?>|&#(?:1[03]|x0?[aAdD]);)`
		chunk = `[A-Za-z0-9+/=]{16,}`
		short = `[A-Za-z0-9+/=]{1,15}`
		// A short chunk that is not a word: letters around at least one
		// non-letter base64 byte. The chunk loop before it has already taken
		// every run of sixteen or more, so what reaches here is a short run.
		tail = `[A-Za-z]{0,14}[0-9+/=][A-Za-z0-9+/=]{0,14}`
	)
	body := sep + `*` + chunk + `(?:` + sep + `+` + chunk + `)*`
	closed := body + `(?:` + sep + `+` + short + `)?` + sep + `*` + end
	open := body + `(?:` + sep + `+(?:` + tail + `|` + short + `$))?`
	empty := sep + `*` + end
	return begin + `(?:` + closed + `|` + open + `|` + empty + `)?`
}

// DefaultPatterns returns the bundled secret pattern set (spec §2.2), ported
// verbatim from scripts/abcd/defaults/pii.json, plus the network-identifier set
// from network.go. Every secret pattern is non-sanitisable and hard_fail but
// one: the plain sk- rule warns, its shape being too generic to fail a gate on
// (it is still redacted wherever a finding is). This
// set is the built-in baseline the merged config layers on top of (the Go
// analogue of the bundled defaults/pii.json).
//
// The set is built once. Each caller gets a slice of its own, so it may change
// an entry's fields; the regexps are shared.
func DefaultPatterns() []Pattern {
	return slices.Clone(bundledPatterns())
}

var bundledPatterns = sync.OnceValue(buildDefaultPatterns)

func buildDefaultPatterns() []Pattern {
	p := []Pattern{
		{
			Name: "rp_session_key", Kind: "rp_session_key",
			Label: "RepoPrompt sessionKey UUID",
			// Match the whole key/value; the negative lookahead on the value is
			// ported as a Skip that discards the already-redacted placeholder.
			Re:         regexp.MustCompile(`"sessionKey"\s*:\s*"([^"]+)"`),
			Severity:   SeverityHardFail,
			Skip:       func(m string) bool { return strings.Contains(m, rpRedactedPlaceholder) },
			Suggestion: "RP local-workspace session token — remove or redact to placeholder",
		},
		{
			// No trailing \b (same reasoning as google_api_key below, other axis):
			// the charset is pure word chars but EXCLUDES '_'. Since '_' is itself a
			// word char, a secret immediately followed by '_' (token=ghp_..._old, a
			// JSON key, a concatenation) has no ASCII word boundary after the last
			// alnum, and RE2 cannot shorten to reach one (every interior position is
			// word/word), so a trailing \b silently drops the whole match and the
			// hard_fail secret survives. The leading \b + the ghp_ prefix + the
			// {36,} minimum still bound the match; greedy matching redacts the full
			// token.
			Name: "github_pat", Kind: "token:github_pat", Label: "GitHub PAT (ghp_)",
			Re: regexp.MustCompile(`\bghp_[A-Za-z0-9]{36,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE — never commit credentials",
		},
		{
			Name: "github_server_token", Kind: "token:github_server", Label: "GitHub server token (ghs_)",
			Re: regexp.MustCompile(`\bghs_[A-Za-z0-9]{36,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "github_oauth", Kind: "token:github_oauth", Label: "GitHub OAuth (gho_)",
			Re: regexp.MustCompile(`\bgho_[A-Za-z0-9]{36,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "github_user_token", Kind: "token:github_user", Label: "GitHub user token (ghu_)",
			Re: regexp.MustCompile(`\bghu_[A-Za-z0-9]{36,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "github_refresh", Kind: "token:github_refresh", Label: "GitHub refresh token (ghr_)",
			Re: regexp.MustCompile(`\bghr_[A-Za-z0-9]{36,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// Fine-grained PAT, GitHub's default token type since 2022:
			// github_pat_ + 22 alnum + '_' + 59 alnum. The classic ghp_ pattern
			// above cannot match this prefix, so it needs its own entry.
			Name: "github_pat_finegrained", Kind: "token:github_pat_finegrained",
			Label:      "GitHub fine-grained PAT (github_pat_)",
			Re:         regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9]{22}_[A-Za-z0-9]{59}`),
			Severity:   SeverityHardFail,
			Suggestion: "DELETE AND ROTATE — never commit credentials",
		},
		{
			// PEM private-key block. The scanner is line-oriented and the BEGIN
			// line is single-line and self-identifying, so the header is what
			// flags the block (RSA/EC/DSA/OPENSSH/PGP/ENCRYPTED/plain). The match
			// then reaches over a body that shares the header's LINE — base64
			// chunks separated by blanks or the literal \n and \r escapes of a
			// JSON or YAML dump — through an END marker on that line when there
			// is one, so Redact masks the body bytes a one-line key carries and
			// not just the header before them. EVERY chunk the body claims must
			// be long enough to be key material: a chunk rule that took any
			// word-run once a body had opened ate the sentence a paste was
			// embedded in ("… and it was rotated on Tuesday" went with the key).
			// A SHORT final chunk — a real body's padding line — is taken only
			// where the evidence for it is there: an END marker closes the block,
			// or the chunk ends the line. Body lines of their own belong to the
			// block consumer (pem.go); the span is masked whole (maskedWhole).
			Name: "pem_private_key", Kind: kindPEMPrivateKey,
			Label:      "PEM private key",
			Re:         regexp.MustCompile(pemPrivateKeyPattern()),
			Severity:   SeverityHardFail,
			Suggestion: "DELETE AND ROTATE — private key material must never be committed",
		},
		{
			Name: "anthropic_key", Kind: "token:anthropic", Label: "Anthropic API key (sk-ant-)",
			Re: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{40,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "openai_project_key", Kind: "token:openai_project", Label: "OpenAI project key (sk-proj-)",
			Re: regexp.MustCompile(`\bsk-proj-[A-Za-z0-9_-]{40,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "openai_service_account", Kind: "token:openai_svcacct", Label: "OpenAI service account key (sk-svcacct-)",
			Re: regexp.MustCompile(`\bsk-svcacct-[A-Za-z0-9_-]{40,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// OpenAI's admin key, the third prefix gitleaks' openai-api-key rule
			// names beside proj and svcacct (cmd/generate/config/rules/openai.go),
			// shaped as the two rules above (iss-2610040452174484).
			Name: "openai_admin_key", Kind: "token:openai_admin", Label: "OpenAI admin key (sk-admin-)",
			Re: regexp.MustCompile(`\bsk-admin-[A-Za-z0-9_-]{40,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// OpenRouter's key: sk-or-v1- and 64 lower-case hex (iss-2610040202190813).
			// GitHub secret scanning carries it as the partner pattern
			// openrouter_api_key. The body is a floor, not a fixed width: a longer
			// hex run is taken whole, so its tail is masked to its end rather than
			// left raw after the 64th character. The plain sk- rule below cannot
			// reach it: "or" is followed by '-', which its alphanumeric run
			// excludes. No trailing \b, as for every token rule here: a key
			// followed by '_' keeps no boundary.
			Name: "openrouter_key", Kind: "token:openrouter", Label: "OpenRouter API key (sk-or-v1-)",
			Re: regexp.MustCompile(`\bsk-or-v1-[a-f0-9]{64,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// OpenAI's legacy user key: sk-, 20 alphanumerics, T3BlbkFJ (the base64
			// of "OpenAI") and 20 more. The body is gitleaks' openai-api-key rule,
			// its second alternative (cmd/generate/config/rules/openai.go). Its end
			// is not: gitleaks closes the rule with a terminator class (a quote, a
			// backtick, whitespace, ';', an escaped newline or the end of input),
			// where this rule, as every token rule here, carries no trailing
			// boundary at all, so a key followed by '_' or a letter is still
			// caught (trailing_boundary_test.go).
			Name: "openai_legacy_key", Kind: "token:openai_legacy", Label: "OpenAI legacy API key (sk-...T3BlbkFJ...)",
			Re: openAILegacyKeyRe, Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// A plain sk- key: the shape older OpenAI keys and many OpenAI-compatible
			// services issue — sk- and a long alphanumeric run (DeepSeek 32 hex,
			// Moonshot 48, LiteLLM's virtual keys). gitleaks deliberately has no
			// generic sk- rule, so this one WARNS rather than hard-fails: a
			// hash-like string in a committed file cannot fail a gate on it, while
			// every store-before-commit redactor masks every finding whatever its
			// severity (Redact), and the sweeps and backstops that guard a write
			// treat a token: kind as a secret whatever its severity (IsTokenKind),
			// as the guided connect does when it refuses one as a typed name. A
			// repository that wants it to block raises it by this name in
			// .abcd/config/pii.json. The 32-character floor keeps a model id such as
			// sk-tuned/7b out. A key the more specific rules above name is theirs:
			// sk-ant-, sk-proj-, sk-svcacct-, sk-admin- and sk-or-v1- break the
			// run with a '-' before it starts, and a legacy key, all
			// alphanumerics, is skipped here so it is reported once, as
			// token:openai_legacy. A match that is the tail of a word ending in
			// "sk" is skipped (skAfterWord).
			Name: "sk_key_generic", Kind: "token:sk_generic", Label: "API key (plain sk-)",
			Re:         regexp.MustCompile(`\bsk-[A-Za-z0-9]{32,}`),
			Severity:   SeverityWarn,
			Skip:       openAILegacyKeyWhole,
			SkipAt:     skAfterWord,
			Suggestion: "Review — a plain sk- key from an OpenAI-compatible service; if it is one, DELETE AND ROTATE",
		},
		{
			Name: "aws_access_key", Kind: "token:aws_access_key", Label: "AWS access key ID",
			// The prefix set is the documented AWS access-key-ID family, not the
			// single long-term AKIA literal (gh-358): the canonical gitleaks
			// aws-access-token form
			// `(A3T[A-Z0-9]|AKIA|ASIA|ABIA|ACCA)[A-Z0-9]{16}`. ASIA (temporary STS
			// key), ABIA (STS service bearer token), ACCA (context-specific
			// credential) and the legacy A3T access key are all shape-identical
			// credential material that must block exactly as AKIA does. The
			// RESOURCE-identifier prefixes (AROA role, AIDA user, AGPA group, AIPA
			// instance profile, ANPA/ANVA policy, APKA public key, ASCA certificate)
			// are DELIBERATELY excluded: they are non-secret identifiers that appear
			// openly in ARNs and policy documents, so matching them would be a false
			// positive. The neg-lookahead excluding the docs example is ported as a Skip.
			Re:         regexp.MustCompile(`\b(?:A3T[0-9A-Z]|AKIA|ASIA|ABIA|ACCA)[0-9A-Z]{16}`),
			Severity:   SeverityHardFail,
			Skip:       func(m string) bool { return m == awsExample },
			Suggestion: "DELETE AND ROTATE — also rotate corresponding secret in IAM",
		},
		{
			// No trailing \b: the charset [A-Za-z0-9-] excludes '_' (a word char), so
			// a token followed by '_' had the same miss as the ghp_ family above; and
			// the mixed '-' also has the google_api_key axis. No token pattern in this
			// set relies on a trailing \b — the leading \b + prefix + minimum length
			// bound the match, greedy matching redacts the full token.
			Name: "slack_token", Kind: "token:slack", Label: "Slack token (xox*)",
			Re: regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "google_api_key", Kind: "token:google_api", Label: "Google API key (AIza)",
			// No trailing \b: the class includes '-' and the length is FIXED at 35, so
			// a key whose 35th char is '-' (a valid Google key char) has no shorter
			// match to fall back on and the ASCII \b — which needs a word char on its
			// left — can never be satisfied, silently missing a hard_fail secret. The
			// leading \b plus the AIza prefix and fixed length still bound the match.
			Re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			Name: "stripe_live_key", Kind: "token:stripe_live", Label: "Stripe live key (sk_live_)",
			Re: regexp.MustCompile(`\bsk_live_[A-Za-z0-9]{20,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE — production credential",
		},
		{
			Name: "stripe_test_key", Kind: "token:stripe_test", Label: "Stripe test key (sk_test_)",
			Re: regexp.MustCompile(`\bsk_test_[A-Za-z0-9]{20,}`), Severity: SeverityHardFail,
			Suggestion: "Review — test keys are lower risk but still shouldn't be committed",
		},
		// The prefix-anchored vendor tokens below follow the shapes gitleaks'
		// rules give them (cmd/generate/config/rules/), each with the same two
		// departures every token rule here makes: no trailing boundary, so a
		// token followed by '_' or a letter is still caught
		// (trailing_boundary_test.go), and an open-ended final run where the
		// shape allows one, so a longer run is masked to its end rather than
		// left raw past a fixed width.
		{
			// npm access token: npm_ and 36 alphanumerics (30 random and a
			// six-character checksum).
			Name: "npm_token", Kind: "token:npm", Label: "npm access token (npm_)",
			Re: regexp.MustCompile(`\bnpm_[A-Za-z0-9]{36,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// GitLab personal access token: glpat- and 20 of [\w-], or the
			// routable form, a longer run closed by '.', a two-character
			// version and a seven-character checksum, which the optional group
			// takes so the whole token is masked.
			Name: "gitlab_pat", Kind: "token:gitlab_pat", Label: "GitLab personal access token (glpat-)",
			Re:       regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}(?:\.[0-9a-z]{9})?`),
			Severity: SeverityHardFail, Suggestion: "DELETE AND ROTATE",
		},
		{
			// GitLab's other prefix-anchored tokens, by gitleaks' gitlab rules:
			// deploy (gldt-), runner authentication (glrt-, with the routable
			// suffix glpat- carries), feed (glft-), SCIM (glsoat-) and feature
			// flag client (glffct-) tokens, 20 of [\w-]; incoming mail (glimt-,
			// 25); Kubernetes agent (glagent-, 50); OAuth application secret
			// (gloas-, 64); pipeline trigger (glptt-, 40 hex); CI/CD job (glcbt-,
			// up to five alphanumerics, '_' and 20 of [\w-]); and the runner
			// registration token (GR1348941 and 20 of [\w-]).
			Name: "gitlab_token", Kind: "token:gitlab", Label: "GitLab token (gldt-, glrt-, glft-, glptt-, gloas-, …)",
			Re: regexp.MustCompile(`\b(?:glrt-[A-Za-z0-9_-]{20,}(?:\.[0-9a-z]{9})?` +
				`|gl(?:dt|ft|soat|ffct)-[A-Za-z0-9_-]{20,}` +
				`|glimt-[A-Za-z0-9_-]{25,}|glagent-[A-Za-z0-9_-]{50,}|gloas-[A-Za-z0-9_-]{64,}` +
				`|glptt-[0-9a-f]{40,}|glcbt-[A-Za-z0-9]{1,5}_[A-Za-z0-9_-]{20,}` +
				`|GR1348941[A-Za-z0-9_-]{20,})`),
			Severity: SeverityHardFail, Suggestion: "DELETE AND ROTATE",
		},
		{
			// Hugging Face access token: hf_ and 34 letters.
			Name: "huggingface_token", Kind: "token:huggingface", Label: "Hugging Face token (hf_)",
			Re: regexp.MustCompile(`\bhf_[A-Za-z]{34,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// DigitalOcean personal access (dop_v1_), OAuth access (doo_v1_)
			// and refresh (dor_v1_) tokens: the prefix and 64 lower-case hex.
			Name: "digitalocean_token", Kind: "token:digitalocean", Label: "DigitalOcean token (dop_v1_, doo_v1_, dor_v1_)",
			Re: regexp.MustCompile(`\bdo[opr]_v1_[a-f0-9]{64,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// HashiCorp Vault service token (hvs., 90 or more of [\w-]) and
			// batch token (hvb., 138 or more).
			Name: "vault_token", Kind: "token:vault", Label: "HashiCorp Vault token (hvs., hvb.)",
			Re:       regexp.MustCompile(`\b(?:hvs\.[A-Za-z0-9_-]{90,}|hvb\.[A-Za-z0-9_-]{138,})`),
			Severity: SeverityHardFail, Suggestion: "DELETE AND ROTATE — revoke it in Vault",
		},
		{
			// Shopify admin API access (shpat_), custom app access (shpca_),
			// private app (shppa_) tokens and the shared secret (shpss_): the
			// prefix and 32 hex.
			Name: "shopify_token", Kind: "token:shopify", Label: "Shopify token (shpat_, shpca_, shppa_, shpss_)",
			Re: regexp.MustCompile(`\bshp(?:at|ca|pa|ss)_[a-fA-F0-9]{32,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// PyPI API token: pypi- and a base64url macaroon whose opening
			// bytes encode its location, so every upload token opens on the
			// same characters: AgEIcHlwaS5vcmc for pypi.org, and
			// AgENdGVzdC5weXBpLm9yZw for test.pypi.org.
			Name: "pypi_token", Kind: "token:pypi", Label: "PyPI API token (pypi-)",
			Re:         regexp.MustCompile(`\bpypi-(?:AgEIcHlwaS5vcmc|AgENdGVzdC5weXBpLm9yZw)[A-Za-z0-9_-]{50,}`),
			Severity:   SeverityHardFail,
			Suggestion: "DELETE AND ROTATE — revoke it on PyPI",
		},
		{
			// SendGrid API key: SG., a 22-character key id, '.', and a
			// 43-character secret, both base64url.
			Name: "sendgrid_key", Kind: "token:sendgrid", Label: "SendGrid API key (SG.)",
			Re: regexp.MustCompile(`\bSG\.[A-Za-z0-9_-]{22}\.[A-Za-z0-9_-]{43,}`), Severity: SeverityHardFail,
			Suggestion: "DELETE AND ROTATE",
		},
		{
			// Slack incoming webhook: the URL is the credential. The workspace
			// (T…) and channel (B…) ids are upper-case alphanumerics and the
			// secret is 24 alphanumerics; a workflow webhook carries the
			// workspace and app (A…) ids and a numeric id before its 24. The
			// host is matched case-insensitively, as every resolver reads it;
			// the path keeps the case Slack issues it in.
			Name: "slack_webhook", Kind: "token:slack_webhook", Label: "Slack webhook URL",
			Re: regexp.MustCompile(`\b(?i:hooks\.slack\.com)/` +
				`(?:services/T[A-Z0-9]{8,}/B[A-Z0-9]{8,}|workflows/T[A-Z0-9]{8,}/A[A-Z0-9]{8,}/[0-9]{8,})` +
				`/[A-Za-z0-9]{24,}`),
			Severity: SeverityHardFail, Suggestion: "DELETE AND ROTATE — regenerate the webhook in Slack",
		},
		{
			Name: "jwt_shaped", Kind: "token:jwt_shaped", Label: "JWT-shaped token",
			Re:         regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`),
			Severity:   SeverityHardFail,
			Suggestion: "Review — may be benign sample or real bearer token",
		},
	}
	// Network identifiers are part of the baseline, not a bolt-on: folding them
	// in here is what makes every consumer (launch dry-run, lifeboat pack,
	// history Stage-1 redaction) inherit the same detection from one definition.
	// The harness-leak class (harnessleak.go) is folded in on the same reasoning:
	// a session URL and a tool's attribution footer are content that must not
	// leave the machine, and defining them anywhere else would give the
	// store-before-commit paths a weaker notion of a leak than the surfaces that
	// judge committed text.
	p = append(p, NetworkPatterns()...)
	return append(p, HarnessLeakPatterns()...)
}

// defaultPatternFloors captures the built-in severity floor per bundled pattern
// name (used to clamp a config override that tries to downgrade one).
func defaultPatternFloors() map[string]Severity {
	floors := map[string]Severity{}
	for _, p := range DefaultPatterns() {
		floors[p.Name] = p.Severity
	}
	return floors
}
