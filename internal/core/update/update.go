// Package update implements the core of `abcd update` (itd-130 / spc-32): a
// user-invoked fetch/verify/swap for the PATH-installed binary. It is adr-38
// tier 2 — the verb's documented meaning IS the fetch; nothing here runs
// implicitly — and it completes a chosen update (tier 3): the tag is named
// before anything is replaced, the asset is verified against the same
// release's checksums.txt AND against the SLSA build provenance release.yml
// signed for it (provenance.go), and the swap is atomic in the target's
// directory.
// The transport is pinned: no proxy, no CA overrides from the environment,
// redirects only onto the release origin's own hosts, every hop re-checked
// under the urlguard policy. Transport-agnostic (adr-23): everything returns
// a structured Report; the CLI renders it.
package update

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/minio/selfupdate"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/urlguard"
)

// Action is the outcome class a Report carries.
type Action string

const (
	ActionSwapped Action = "swapped"
	ActionCurrent Action = "already-current"
	ActionRefused Action = "refused"
	// ActionHeld: the release is out, but a host plugin catalogue abcd publishes
	// to does not name it yet, so nothing was installed (iss-2612131157019899).
	ActionHeld Action = "held"
)

// UpdatedFormat is the one wording of the line a binary swap announces itself
// with when it completes: hooks/bootstrap.sh's success notice leads with it,
// and the session check uses it for the one swap whose output nobody sees (the
// ruling CJ1b, dcn-2609300000000011). `abcd update`'s plain receipt says the
// same, both versions, in the CLI's short form ("Updated to <new>" over "from
// <old>", iss-2612041752017561). The
// bootstrap is POSIX sh and cannot import it, so
// TestBootstrapUpdateLineIsTheSharedWording holds the script's printf literal
// to this constant.
const UpdatedFormat = "abcd updated from %s to %s"

// UpdatedLine renders UpdatedFormat. The caller sanitises both tags: they are
// read off an HTTP response or a record on disk.
func UpdatedLine(from, to string) string {
	return fmt.Sprintf(UpdatedFormat, from, to)
}

// Refusal is a named no: the shape that refused, why, and the remedy. Every
// refusal is loud and names its way out (the itd-130 dispatch contract).
type Refusal struct {
	Shape  string `json:"shape"`
	Detail string `json:"detail"`
	Remedy string `json:"remedy"`
}

// Ownership names the proof that the file about to be replaced is abcd's own.
// There are three, and only the first depends on anything a forge still serves
// — which is why the other two exist (iss-2609012000222546): release objects
// are deletable, and an ownership proof that rests on them stops proving the
// day they are deleted, stranding an install with no way forward.
type Ownership string

const (
	// OwnedByManifest: the file's digest appears in a published release's
	// checksums.txt. The strongest proof and the only one that also dates the
	// file, so it is tried first — but it dies with the release object.
	OwnedByManifest Ownership = "release-manifest"
	// OwnedByRunningExecutable: the file IS the executable this process is
	// running from. Nothing else can be: the code asking the question was
	// loaded out of those very bytes, so the file is abcd by construction and
	// no forge object is consulted to know it.
	OwnedByRunningExecutable Ownership = "running-executable"
	// OwnedByPathEntry: ~/.abcd.noindex/path-entry records this exact file as the copy
	// abcd installed, and the bytes still hash to what was recorded. Local,
	// written at install time by every install route, and equally independent
	// of what the forge still serves.
	OwnedByPathEntry Ownership = "path-entry-record"
)

// Prose renders the ownership proof as the half-sentence the receipt prints.
// The words live in the core beside the enum, so the CLI never invents its own
// account of why abcd was allowed to replace the file.
func (o Ownership) Prose() string {
	switch o {
	case OwnedByManifest:
		return "its digest is published in a release's checksums.txt"
	case OwnedByRunningExecutable:
		return "it is the binary running this command, so it is abcd by construction"
	case OwnedByPathEntry:
		return abcdhome.Display("path-entry") + " records it as this machine's abcd install"
	default:
		return string(o)
	}
}

// Report is the update receipt: origin, tag, digest, and what happened. It
// prints in both TTY and piped modes — silence is only ever about progress.
type Report struct {
	Origin     string    `json:"origin,omitempty"`
	Tag        string    `json:"tag,omitempty"`
	Asset      string    `json:"asset,omitempty"`
	Digest     string    `json:"digest,omitempty"`
	TargetPath string    `json:"target_path,omitempty"`
	OldVersion string    `json:"old_version,omitempty"`
	OldDigest  string    `json:"old_digest,omitempty"`
	NewVersion string    `json:"new_version,omitempty"`
	Ownership  Ownership `json:"ownership,omitempty"`
	// AttestedBy is the signer identity of the build provenance the swapped
	// binary verified against: the release workflow's certificate SAN.
	AttestedBy string   `json:"attested_by,omitempty"`
	Action     Action   `json:"action"`
	EnvIgnored []string `json:"env_ignored,omitempty"`
	Refusal    *Refusal `json:"refusal,omitempty"`
	// Hold is why an update was held: set only with ActionHeld.
	Hold *Hold `json:"hold,omitempty"`
}

// RemedyPluginUpdate is the way out of every refusal whose cause is a binary
// the plugin install owns: the plugin-root refusal here, and the stale-binary
// note the CLI appends to an unknown command (iss-2608230943088357). One
// string, so the two surfaces cannot drift apart.
const RemedyPluginUpdate = "take a plugin update in the host (e.g. /plugin update abcd)"

// remedyReinstallOverIt is the way out of the unprovenanced-file refusal, and
// it deliberately does not begin with "remove it". The refusal it answers is
// the last thing a user with one abcd sees: deleting the file first destroys
// the only tool that could fetch a replacement, which is exactly the dead end
// iss-2609012000222546 reports. So the remedy names the reinstall route, says
// it overwrites the entry in place, and states outright that the verb cannot
// run once the file is gone.
const remedyReinstallOverIt = "reinstall OVER it rather than removing it — `abcd update` cannot run once this file is gone: " +
	"re-run the install one-liner from the README (" + releaseOrigin + "#install), which overwrites the entry in place and " +
	"records it as this machine's abcd, or run `abcd ahoy install` from a plugin session"

// brewCellarPrefixes are the resolved locations a Homebrew-installed binary
// lives under. A PREFIX test on the resolved path, never a substring match
// (the 2026-08-20 decision-log entry): a plain copy at /usr/local/bin/abcd
// resolves to itself and does not match; a brew install resolves into Cellar.
var brewCellarPrefixes = []string{
	"/opt/homebrew/Cellar/",
	"/usr/local/Cellar/",
	"/home/linuxbrew/.linuxbrew/Cellar/",
}

// osExecutable is os.Executable behind a package var, so a test can pin the
// running executable at a fixture path — the same seam ahoy keeps for the same
// reason. The shipping code never assigns it.
var osExecutable = os.Executable

// caseFoldingFS is the package's view of fsutil.CaseFoldingFS, held as a var so a
// test can provoke the case-folding branch of the Cellar-prefix match on a
// case-sensitive host — the seam launch and lifeboat use for the same reason.
var caseFoldingFS = fsutil.CaseFoldingFS

// Plan maps the resolved PATH target onto the spc-32 dispatch table: only a
// regular file outside a package manager's tree proceeds; every other shape
// is a refusal naming the mechanism that owns it.
func Plan(t ahoy.UpdateTarget) *Refusal {
	// A package-manager install is checked on the RESOLVED path first: a brew
	// install is a symlink into Cellar/, which classifies as a foreign symlink,
	// so the brew remedy has to win before the generic foreign refusal.
	// The refusal detail is a rendered success-adjacent envelope, not an error
	// value the CLI scrub ever sees, so the developer-identity home root in these
	// paths is redacted to ~ at the point it enters the string (a stock install
	// puts the target under ~/.local/bin or a ~-rooted plugin root).
	targetPath := fsutil.RedactHome(t.Path)
	resolvedPath := fsutil.RedactHome(t.ResolvedPath)
	// The prefix match folds case on a case-folding filesystem: macOS/APFS may
	// echo a case-variant Cellar path, which byte-exact would fall through to the
	// generic foreign-binary refusal and hand the operator the wrong remedy. The
	// fold routes through the canonical fsutil.FoldPath key so a case-sensitive
	// host keeps byte-exact semantics (iss-2608270908349399).
	fold := caseFoldingFS()
	for _, p := range brewCellarPrefixes {
		if t.ResolvedPath != "" && strings.HasPrefix(fsutil.FoldPath(t.ResolvedPath, fold), fsutil.FoldPath(p, fold)) {
			return &Refusal{
				Shape:  "package-manager",
				Detail: "the binary resolves into " + resolvedPath + ", which Homebrew owns; a self-update there would fight the package manager",
				Remedy: "run `brew upgrade abcd`",
			}
		}
	}
	switch t.Kind {
	case ahoy.UpdateTargetPluginRoot:
		return &Refusal{
			Shape:  string(t.Kind),
			Detail: "the binary at " + targetPath + " belongs to the plugin install; abcd update never touches a plugin root; take a plugin update in the host",
			Remedy: RemedyPluginUpdate,
		}
	case ahoy.UpdateTargetDevShim:
		return &Refusal{
			Shape:  string(t.Kind),
			Detail: "the entry at " + targetPath + " is the track-latest dev shim: it rebuilds abcd from the source tip on every call, so a release binary would be a downgrade of intent",
			Remedy: "switch modes first: `abcd ahoy install` re-pins the entry",
		}
	case ahoy.UpdateTargetDangling:
		return &Refusal{
			Shape:  string(t.Kind),
			Detail: "the entry at " + targetPath + " is an abcd-owned link whose binary is gone (a plugin update strands it)",
			Remedy: "run `abcd ahoy install` — it replaces the entry with a verified copy of the current release, and names the command to run first when no verified copy is available",
		}
	case ahoy.UpdateTargetSuperseded:
		return &Refusal{
			Shape:  string(t.Kind),
			Detail: "the entry at " + targetPath + " is abcd's own pin, but it points into a superseded plugin vintage (" + filepath.Dir(resolvedPath) + "), so the binary answering is an older release than the plugin now holds",
			Remedy: "run `abcd ahoy install` — it replaces the pin with the current release",
		}
	case ahoy.UpdateTargetForeign:
		// Say what was examined (iss-2608230943260391): "not owned" alone cannot
		// tell a reader whether the objection is the link, where it leads, or
		// the missing provenance record, and a reader who has just seen `abcd
		// version` print "dev" expects the dev-shim shape instead. Every
		// negative is about the ENTRY, the one thing the classifier examined:
		// where a link leads is named as a fact about the entry, because the
		// target itself may well be a regular file (iss-2609260057117838).
		detail := "the entry at " + targetPath
		if resolvedPath != "" && resolvedPath != targetPath {
			detail += ", which resolves to " + resolvedPath + ","
		}
		detail += " is not something abcd owns: it is not abcd's dev shim, not a link into a plugin install, not itself a regular file abcd can verify, and no provenance record abcd wrote names it; abcd never clobbers a binary it does not own." +
			" A version of \"dev\" from `abcd --version` is a build label (any locally built binary carries it), not the dev-shim install shape"
		if t.LaterOwned != "" {
			detail += "; a working abcd install sits shadowed behind it at " + fsutil.RedactHome(t.LaterOwned)
		}
		return &Refusal{Shape: string(t.Kind), Detail: detail, Remedy: "remove or rename the occupant, or see `abcd ahoy` for the install's health"}
	case ahoy.UpdateTargetFile:
		// The one shape abcd may swap: a regular file whose provenance Apply then
		// verifies against the release checksums. Proceed.
		return nil
	case ahoy.UpdateTargetAbsent:
		return &Refusal{
			Shape:  string(t.Kind),
			Detail: "no abcd was found on PATH, so there is nothing to update",
			Remedy: "install first: `abcd ahoy install` from a plugin session, or the install one-liner in the README",
		}
	default:
		// A mutating verb fails closed on an unrecognised target kind rather than
		// falling through to fetch-and-swap (unrecognized-input-never-writes).
		return &Refusal{
			Shape:  "unclassified-target",
			Detail: "the entry at " + targetPath + " is an unrecognised install shape (" + string(t.Kind) + "), and abcd update only replaces a target it can classify",
			Remedy: "see `abcd ahoy` for the install's health",
		}
	}
}

// NextStep renders the one line naming how the classified install is brought
// forward — the answer `abcd update` itself would give. The swappable shape is
// pointed at the verb; every other shape is pointed at the mechanism that owns
// its binary, taken verbatim from Plan's refusal so the remedy text lives in
// exactly one place. This is the canonical "what do I run next" primitive:
// `update --check` and every schema-too-new refusal render through it
// (itd-130 / iss-2609012111168872).
func NextStep(t ahoy.UpdateTarget) string {
	if r := Plan(t); r != nil {
		return r.Remedy
	}
	return "run `abcd update`"
}

// resolveTarget is the disk-only classification NextStepHere consults — a
// package var so a test can pin an install shape without a PATH fixture.
var resolveTarget = ahoy.ResolveUpdateTarget

// NextStepHere classifies the install that answers to `abcd` on this machine
// and renders NextStep for it. Disk only: the walk reads PATH and the plugin
// root and touches no network (adr-38), so it is safe inside an error path.
func NextStepHere() string {
	return NextStep(resolveTarget())
}

// TooNew is the canonical schema-too-new refusal: an artefact stamped with a
// schema this binary does not know yet. The frame is stable ("<what> schema
// vN; this abcd knows up to vM — update abcd: ...") and the tail names the
// command for this install shape, so the message ends in something the user
// can type rather than the verbless "upgrade" it used to end in.
func TooNew(what string, got, want int) error {
	return fmt.Errorf("%s schema v%d; this abcd knows up to v%d — update abcd: %s", what, got, want, NextStepHere())
}

// scrubbedEnv are the transport-override variables the updater refuses to
// honour: one config surface must never supply both the payload and the
// manifest it is verified against (the seam hooks/bootstrap.sh scrubs).
var scrubbedEnv = []string{
	"HTTPS_PROXY", "HTTP_PROXY", "ALL_PROXY",
	"https_proxy", "http_proxy", "all_proxy",
	"SSL_CERT_FILE", "SSL_CERT_DIR",
}

// tagShape is the accepted release-tag alphabet; a tag travels into a URL
// path, so anything path-shaped refuses before any request is built. It is
// ahoy's, which holds the session check's unseen-update tags to the same shape.
var tagShape = ahoy.ReleaseTagShape

const (
	maxChecksumsBytes = 1 << 20 // 1 MiB: checksums.txt is a few hundred bytes
	maxAtomBytes      = 1 << 20 // 1 MiB: the releases atom feed
	maxAssetBytes     = core.MaxReleaseBinaryBytes
	fetchTimeout      = 5 * time.Minute
)

// Updater fetches and applies releases from one pinned origin.
type Updater struct {
	origin      string                 // e.g. https://github.com/intentdriven/abcd — no trailing slash
	assetName   string                 // abcd-<goos>-<arch>
	dl          *urlguard.Download     // the one download rule, tools' too
	catalogue   *urlguard.Download     // the catalogue read's own hosts (catalogue.go)
	latest      vintage.ReleaseFetcher // nil: bare ResolveTag("") refuses
	envIgnored  []string               // proxy/CA overrides scrubbed at construction, for the receipt
	provenanceN int                    // how many recent releases to walk to prove a target file
	// provenance verifies the downloaded asset's build provenance before the
	// swap. nil refuses every swap: there is no unverified path.
	provenance provenanceVerifier
}

// releaseOrigin is the one place releases come from — the same origin
// `update --check` and hooks/bootstrap.sh resolve against, deliberately.
const releaseOrigin = core.ReleaseOrigin

// NewGitHubUpdater builds the updater as it ships: the pinned origin, the
// full urlguard policy, and GitHub's own asset hosts as the only other hosts
// a download may reach.
func NewGitHubUpdater() *Updater {
	u := newUpdater(releaseOrigin, urlguard.BlockedIP, "abcd-"+runtime.GOOS+"-"+runtime.GOARCH, false, vintage.NewGitHubReleaseFetcher())
	u.allowAssetHosts()
	return u
}

// assetHosts are the hosts GitHub redirects a release download to.
var assetHosts = []string{"objects.githubusercontent.com", "release-assets.githubusercontent.com"}

func (u *Updater) allowAssetHosts() {
	for _, h := range assetHosts {
		u.dl.AllowHost(h)
	}
}

// newUpdater is the test-reachable constructor: explicit origin, address
// policy (nil allows everything — loopback test servers), asset name, and
// scheme policy, mirroring the vintage fetcher's seam.
//
// It scrubs the transport-override environment BEFORE it builds the client and
// its root pool, and before the caller performs any fetch. crypto/x509 reads
// SSL_CERT_FILE/SSL_CERT_DIR once per process (a sync.Once behind the system
// pool), so a scrub that ran after the first handshake would be too late — the
// exact ordering hooks/bootstrap.sh documents scrubbing "before any fetch".
// The root pool is then built explicitly from the scrubbed environment and
// pinned onto the client, so the pool this updater trusts never depends on a
// variable an attacker set.
func newUpdater(origin string, blocked func(net.IP) bool, assetName string, allowHTTP bool, latest vintage.ReleaseFetcher) *Updater {
	ignored := scrubEnv()
	// Load the root pool now, from the already-scrubbed environment, and pin it
	// explicitly so verification does not depend on the process-global lazy
	// load. A nil pool (SystemCertPool error) falls back to the platform
	// default, which is still env-free because the scrub already ran.
	var rootCAs *x509.CertPool
	if pool, err := x509.SystemCertPool(); err == nil {
		rootCAs = pool
	}
	u := buildUpdater(origin, blocked, assetName, allowHTTP, latest, ignored, rootCAs)
	u.provenance = newGitHubAttestations(u)
	return u
}

// buildUpdater assembles an updater around a client that honours no transport
// override: its proxy is nil by construction and its root pool is the one
// handed in, which the caller loaded with the CA overrides out of the
// environment. ignored names the overrides that were set, for the receipt.
func buildUpdater(origin string, blocked func(net.IP) bool, assetName string, allowHTTP bool, latest vintage.ReleaseFetcher,
	ignored []string, rootCAs *x509.CertPool) *Updater {
	var hosts []string
	if parsed, _ := url.Parse(origin); parsed != nil {
		hosts = append(hosts, parsed.Host)
	}
	u := &Updater{
		origin:      strings.TrimRight(origin, "/"),
		assetName:   assetName,
		dl:          urlguard.NewDownload(blocked, allowHTTP, fetchTimeout, rootCAs, hosts...),
		latest:      latest,
		envIgnored:  ignored,
		provenanceN: 12,
	}
	catalogueDownload(u, origin)
	return u
}

// ResolveTag validates an explicit tag, or resolves `releases/latest` when
// none is given — the one discovery this verb performs, and only because the
// user typed the verb (adr-38 tier 2).
func (u *Updater) ResolveTag(requested string) (string, error) {
	if requested != "" {
		if !tagShape.MatchString(requested) {
			return "", fmt.Errorf("%q is not a release tag", requested)
		}
		return requested, nil
	}
	if u.latest == nil {
		return "", errors.New("no release resolver is configured; name a tag explicitly")
	}
	tag, err := u.latest.LatestTag()
	if err != nil {
		return "", fmt.Errorf("could not resolve the latest release: %w", err)
	}
	if !tagShape.MatchString(tag) {
		return "", fmt.Errorf("the resolved tag %q is not a release tag", tag)
	}
	return tag, nil
}

// Apply completes the chosen update: prove the target file is abcd's, download
// the tag's asset, verify it against the release's own manifest, and swap
// atomically. It never leaves a partial file: verification happens before
// anything at the target path is touched.
//
// Ownership is proven by whichever of the three proofs answers first (see
// Ownership). The published-digest proof is tried first because it also DATES
// the file — the old version is derived from the release whose manifest matches
// the on-disk bytes, never read from the running binary, which may not be the
// file being replaced. It is not, however, the only proof, and must not be:
// release objects are deletable, and when the 2026-08-30 cleanup removed every
// manifest older than v0.6.9 this refused every install it had previously
// vouched for and sent the user to delete their only abcd
// (iss-2609012000222546). The two local proofs cannot be revoked from off the
// machine; a file they carry has no derivable version, so the receipt names it
// an unpublished build and reports its digest.
func (u *Updater) Apply(target, tag string, progress io.Writer) (Report, error) {
	rep, settled, wantHex, err := u.check(target, tag)
	if err != nil || settled {
		return rep, err
	}
	return u.swap(target, tag, wantHex, rep, progress)
}

// Check decides everything Apply decides before it downloads: whether the file
// at target is already tag's verified build, and if not, whether abcd may
// replace it. settled is true when the report is final, the file already
// current (every check Apply holds a current file to, the build provenance
// included) or refused; a caller then has nothing to ask and nothing to swap.
// When settled is false a swap would happen, and the report carries what it
// would replace (OldVersion, or OldDigest for an unpublished build) and the
// ownership proof, so the caller can name both versions before asking
// (iss-2611101258315374). It fetches only the release manifests the
// comparison and the ownership proof read; Apply runs it again at the swap, so
// nothing between a question and its answer is trusted.
func (u *Updater) Check(target, tag string) (Report, bool, error) {
	rep, settled, _, err := u.check(target, tag)
	return rep, settled, err
}

// check is Check, also returning the digest tag's manifest names for this
// platform's asset, which the swap holds the download to.
func (u *Updater) check(target, tag string) (Report, bool, string, error) {
	// TargetPath is rendered in the receipt (text and --json) and relayed by the
	// plugin into agent chat, so the home root is redacted to ~ — the report is a
	// success envelope the CLI error scrub never touches.
	rep := Report{Origin: u.origin, Tag: tag, Asset: u.assetName, TargetPath: fsutil.RedactHome(target)}
	rep.EnvIgnored = u.envIgnored

	sums, found, err := u.fetchChecksums(tag)
	if err != nil {
		return rep, false, "", fmt.Errorf("fetching %s checksums: %w", tag, err)
	}
	if !found {
		return rep, false, "", fmt.Errorf("release %s has no checksums.txt at %s", tag, u.origin)
	}
	wantHex, ok := sums[u.assetName]
	if !ok {
		return rep, false, "", fmt.Errorf("release %s publishes no %s", tag, u.assetName)
	}

	targetHex, err := fileSHA256(target)
	if err != nil {
		return rep, false, "", fmt.Errorf("reading %s: %w", target, err)
	}
	if targetHex == wantHex {
		// A matching file is called current at tag only once its bytes verify
		// as tag's build: the manifest it matched sits on the release page
		// with the binary, and a page re-uploaded with an older release's
		// genuine build would otherwise call that build current at the newer
		// tag, and the CLI would record the newer tag as installed.
		sum, err := hex.DecodeString(wantHex)
		if err != nil {
			return rep, false, "", fmt.Errorf("release %s carries a malformed digest for %s", tag, u.assetName)
		}
		current, err := readMatching(target, sum)
		if err != nil {
			return rep, false, "", fmt.Errorf("reading %s: %w", target, err)
		}
		signer, rr := u.verifyRelease(tag, current)
		if rr != nil {
			rep.Action = ActionRefused
			rep.Refusal = &Refusal{
				Shape:  rr.shape,
				Detail: "the file at " + fsutil.RedactHome(target) + " matches the release's checksums.txt for " + u.assetName + ", but its build provenance could not be verified as " + tag + "'s, so it is not reported current: " + rr.err.Error(),
				Remedy: u.remedyInstallByHand(tag, target),
			}
			if rr.shape == shapeNotThisRelease {
				rep.Refusal.Detail = "the file at " + fsutil.RedactHome(target) + " matches the release's checksums.txt for " + u.assetName + " and verifies as built by the release workflow, but " + rr.err.Error() + ", so it is not reported current at " + tag
				rep.Refusal.Remedy = remedyNotThisRelease
			}
			return rep, true, wantHex, nil
		}
		rep.AttestedBy = signer
		rep.Action = ActionCurrent
		rep.Digest = wantHex
		rep.OldVersion = tag
		rep.NewVersion = tag
		rep.Ownership = OwnedByManifest
		return rep, true, wantHex, nil
	}

	oldVer, proven, err := u.deriveTargetVersion(targetHex, tag, sums)
	if err != nil {
		return rep, false, "", err
	}
	switch {
	case proven:
		rep.Ownership = OwnedByManifest
		rep.OldVersion = oldVer
	case runsFromTarget(target):
		// The file IS the executable this process runs from, so it is abcd by
		// construction: these bytes are the ones that loaded the code asking
		// the question, and a foreign binary cannot be them. Provenance had one
		// job left — dating the file — and the manifests that would have done
		// it are gone, so the receipt reports an unpublished build by digest
		// and the swap proceeds.
		rep.Ownership = OwnedByRunningExecutable
		rep.OldDigest = targetHex
	case ahoy.IsOwnedPathCopy(target):
		// The verb was invoked from elsewhere (a plugin-root binary, a source
		// checkout) and is acting on the PATH copy: abcd's own install record
		// names this file and its bytes still match, which is an ownership
		// claim abcd wrote itself and no release deletion can revoke.
		rep.Ownership = OwnedByPathEntry
		rep.OldDigest = targetHex
	default:
		rep.Action = ActionRefused
		rep.Refusal = &Refusal{
			Shape: "unprovenanced-file",
			Detail: "the file at " + fsutil.RedactHome(target) + " matches no published release of abcd (digest " + targetHex +
				"), is not the binary running this command, and no " + abcdhome.Display("path-entry") + " record vouches for it, so abcd will not replace it",
			Remedy: remedyReinstallOverIt,
		}
		return rep, true, wantHex, nil
	}
	return rep, false, wantHex, nil
}

// swap downloads tag's asset, verifies it, and swaps it into place over
// target, which Check has already proven abcd may replace; rep is Check's
// report, carrying that proof, and wantHex the digest tag's manifest names.
func (u *Updater) swap(target, tag, wantHex string, rep Report, progress io.Writer) (Report, error) {
	sum, err := hex.DecodeString(wantHex)
	if err != nil {
		return rep, fmt.Errorf("release %s carries a malformed digest for %s", tag, u.assetName)
	}
	body, size, err := u.get(u.assetURL(tag, u.assetName), maxAssetBytes)
	if err != nil {
		return rep, fmt.Errorf("downloading %s %s: %w", tag, u.assetName, err)
	}
	defer body.Close()
	reader := io.Reader(body)
	if progress != nil {
		reader = &progressReader{r: body, total: size, out: progress, label: u.assetName + " " + tag}
	}
	// The whole body is read and verified before any file is created, so a
	// truncated or tampered download stages nothing.
	newBytes, err := io.ReadAll(reader)
	if err != nil {
		return rep, fmt.Errorf("downloading %s %s: %w", tag, u.assetName, err)
	}
	if got := sha256.Sum256(newBytes); !bytes.Equal(got[:], sum) {
		return rep, fmt.Errorf("verifying %s against the release manifest: the download's sha256 is %x, the manifest names %x", u.assetName, got, sum)
	}
	// The manifest came from the same page as the binary, so it proves only
	// that the download arrived intact. Who BUILT these bytes is proven by the
	// build provenance release.yml signed, which a release-page edit cannot
	// forge (iss-2609231050273096). Any failure refuses before anything is
	// staged: there is no unverified swap.
	signer, rr := u.verifyRelease(tag, newBytes)
	if rr != nil {
		rep.Action = ActionRefused
		rep.Refusal = &Refusal{
			Shape:  rr.shape,
			Detail: "the release's " + u.assetName + " matches its checksums.txt, but its build provenance could not be verified, so nothing was swapped: " + rr.err.Error(),
			Remedy: u.remedyInstallByHand(tag, target),
		}
		if rr.shape == shapeNotThisRelease {
			rep.Refusal.Detail = "the release's " + u.assetName + " matches its checksums.txt and verifies as built by the release workflow, but " + rr.err.Error() + ", so nothing was swapped"
			rep.Refusal.Remedy = remedyNotThisRelease
		}
		return rep, nil
	}
	rep.AttestedBy = signer
	staged, err := stageVerified(target, newBytes)
	if err != nil {
		return rep, fmt.Errorf("staging %s beside %s: %w", u.assetName, target, err)
	}
	// selfupdate's commit moves the target aside, renames the staged file into
	// place and restores the target on failure — the atomic swap plus the
	// Windows rename dance, in the one implementation the interview signed off.
	if err := selfupdate.CommitBinary(selfupdate.Options{TargetPath: target}); err != nil {
		if rerr := selfupdate.RollbackError(err); rerr != nil {
			// The one failure that keeps the staged file: the target is
			// gone from its name and the staged file is the verified
			// release, so it is named for recovery rather than deleted.
			return rep, fmt.Errorf("swap failed AND rollback failed — the binary at %s may be broken; the verified release is staged at %s: %v (rollback: %v)", target, staged, err, rerr)
		}
		// The target is back in place (or never moved), so the staged
		// file is the only thing this failure leaves: unlink it.
		_ = os.Remove(staged)
		return rep, fmt.Errorf("swapping %s into place: %w", u.assetName, err)
	}
	// The progress line is left open: the caller ends it, and the CLI clears
	// it, since a finished download is not worth a line of the receipt.
	rep.Action = ActionSwapped
	rep.NewVersion = tag
	rep.Digest = wantHex
	return rep, nil
}

// shapeNotThisRelease is the refusal for bytes that verify as built by the
// release workflow but do not claim the release requested.
const shapeNotThisRelease = "not-this-release"

// releaseRefusal is why bytes that match a release's checksums.txt are not
// that release's build: the Refusal shape of the check that failed, and what
// it said.
type releaseRefusal struct {
	shape string
	err   error
}

// verifyRelease holds bytes that match tag's checksums.txt to the two checks
// that do not read their trust from the release page, and returns the
// provenance's signer. The build provenance binds the bytes to the commit tag
// names, and the release the bytes' own build metadata claims binds them to
// tag itself. Every
// path that takes a release binary (Apply's swap, Apply's current file and
// FetchVerified) goes through it, so the binding is made in one place.
func (u *Updater) verifyRelease(tag string, b []byte) (string, *releaseRefusal) {
	sum := sha256.Sum256(b)
	signer, err := u.verifyProvenance(tag, sum[:])
	if err != nil {
		return "", &releaseRefusal{shape: "unverified-provenance", err: err}
	}
	if err := checkReleaseClaim(b, tag); err != nil {
		return "", &releaseRefusal{shape: shapeNotThisRelease, err: err}
	}
	return signer, nil
}

// verifyProvenance runs the configured provenance check; an updater without
// one refuses.
func (u *Updater) verifyProvenance(tag string, digest []byte) (string, error) {
	if u.provenance == nil {
		return "", errors.New("no provenance check is configured")
	}
	return u.provenance.verify(tag, digest)
}

// remedyInstallByHand names the way to take the release without this verb:
// fetch the asset, verify the same provenance with gh, and copy it OVER the
// target (never remove it first, which strands the install).
func (u *Updater) remedyInstallByHand(tag, target string) string {
	p := releasePolicy
	if g, ok := u.provenance.(*githubAttestations); ok {
		p = g.policy
	}
	return "retry once GitHub's attestations API and the Sigstore TUF repository are reachable, or install by hand: download " +
		u.assetName + " from " + u.assetURL(tag, u.assetName) + " (" + u.origin + "/releases/tag/" + tag + "), check it with `gh attestation verify " +
		u.assetName + " --repo " + p.repo + " --cert-identity " + p.signerSAN() + " --source-ref " + p.ref + " --deny-self-hosted-runners --source-digest $(gh api repos/" + p.repo + "/commits/" + tag + " -H 'Accept: application/vnd.github.sha')`, which also holds it to the commit " + tag + " names, and only then copy it over " +
		fsutil.RedactHome(target)
}

// stagingWriter wraps the staging file's writer: the identity as it ships, a
// test seam through which a write can be made to fail partway.
var stagingWriter = func(w io.Writer) io.Writer { return w }

// stagingChmod sets the staged file's mode on its open descriptor, a test seam
// through which that can be made to fail.
var stagingChmod = (*os.File).Chmod

// stageVerified writes the verified bytes to the staging file beside target,
// at the name selfupdate's commit renames into place, and flushes them to disk
// before the swap. It returns the staging path. On failure the file is gone.
//
// Whatever stands at the staging name is unlinked first (a leftover from a
// crashed run, or a symlink planted there), and the file is then created
// fresh: O_EXCL is what makes the open safe on every platform, because it
// refuses any entry at the name, a symlink included, so the bytes can never be
// written through a link into a file elsewhere and the entry the swap renames
// into place is the regular file this open created. O_NOFOLLOW adds nothing
// past O_EXCL and is kept as a second statement of the same intent.
//
// The mode is then set on the open descriptor, never by name, because the umask
// narrows the mode the open asks for (stagedMode).
func stageVerified(target string, b []byte) (string, error) {
	staged := StagedPath(target)
	mode, err := stagedMode(target)
	if err != nil {
		return "", err
	}
	if err := os.Remove(staged); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("clearing the staging name %s: %w", staged, err)
	}
	fp, err := os.OpenFile(staged, os.O_CREATE|os.O_EXCL|os.O_WRONLY|syscall.O_NOFOLLOW, 0o755)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(stagingWriter(fp), bytes.NewReader(b))
	if err == nil {
		err = stagingChmod(fp, mode)
	}
	if err == nil {
		err = fsutil.Flush(fp)
	}
	if cerr := fp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		// The file exists from the open on, so every failure after it
		// unlinks it: a half-written staging file is never left beside the
		// target (spc-32 criterion 7).
		_ = os.Remove(staged)
		return "", err
	}
	return staged, nil
}

// stagedMode is the mode the staged program is given: the read and execute bits
// of the program at target, so a private one stays private, and the owner's
// write bit. It never carries a group or other write bit, nor a set-id bit.
// With no program there it is 0755.
func stagedMode(target string) (fs.FileMode, error) {
	info, err := os.Stat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return 0o755, nil
	}
	if err != nil {
		return 0, fmt.Errorf("reading the mode of the program to replace: %w", err)
	}
	return info.Mode().Perm()&0o555 | 0o200, nil
}

// runsFromTarget reports whether target is the very file this process was
// executed from. It is the one ownership proof that cannot be revoked by
// anything outside this machine: the bytes at target are the bytes that were
// loaded to run this code, so the file is abcd, and no foreign binary can be
// standing there.
//
// The comparison is os.SameFile, never a string compare: os.Stat follows
// symlinks, so one inode spelled two ways — /usr/local/bin/abcd and the
// ~/.local/bin/abcd a link points at — still matches, where a path compare
// would miss it and refuse the very install this exists to rescue. Anything
// that fails to stat reports false: the refusing side, where the install
// record still gets its turn.
func runsFromTarget(target string) bool {
	exe, err := osExecutable()
	if err != nil || exe == "" || target == "" {
		return false
	}
	efi, err := os.Stat(exe)
	if err != nil {
		return false
	}
	tfi, err := os.Stat(target)
	if err != nil {
		return false
	}
	return os.SameFile(efi, tfi)
}

// deriveTargetVersion establishes that the on-disk target is a published abcd
// binary and returns the release it belongs to. It checks the install tag's
// own manifest first (the target may be another platform's asset of the same
// cut), then walks recent releases newest-first (spc-32) up to provenanceN,
// so a machine one-liner-installed at an OLD release is still proven and its
// old version reported correctly — never the running binary's version. A 404
// on the release list is "nothing to prove against" (not proven); a transport
// failure is a real error surfaced loudly. Not proven is no longer the end of
// the road: Apply falls through to the two local proofs, which is why a
// deleted release now costs the receipt a version rather than costing the user
// their install.
func (u *Updater) deriveTargetVersion(targetHex, installTag string, installSums map[string]string) (string, bool, error) {
	for _, h := range installSums {
		if h == targetHex {
			return installTag, true, nil
		}
	}
	tags, err := u.recentTags(u.provenanceN)
	if err != nil {
		return "", false, fmt.Errorf("resolving recent releases to establish provenance: %w", err)
	}
	for _, tg := range tags {
		if tg == installTag {
			continue
		}
		sums, found, err := u.fetchChecksums(tg)
		if err != nil {
			return "", false, fmt.Errorf("fetching %s checksums to establish provenance: %w", tg, err)
		}
		if !found {
			continue
		}
		for _, h := range sums {
			if h == targetHex {
				return tg, true, nil
			}
		}
	}
	return "", false, nil
}

// tagFromReleaseHref extracts <tag> from a /releases/tag/<tag> atom link.
var tagFromReleaseHref = regexp.MustCompile(`/releases/tag/([^/?#"]+)`)

// recentTags reads the release list off the origin's atom feed, newest-first.
// A missing feed (404) is an empty list, not an error — provenance simply
// cannot be established by discovery then.
func (u *Updater) recentTags(limit int) ([]string, error) {
	body, _, err := u.get(u.origin+"/releases.atom", maxAtomBytes)
	if err != nil {
		var nf *notFoundError
		if errors.As(err, &nf) {
			return nil, nil
		}
		return nil, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, maxAtomBytes))
	if err != nil {
		return nil, err
	}
	var feed struct {
		Entries []struct {
			Links []struct {
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, fmt.Errorf("parsing the release feed: %w", err)
	}
	var tags []string
	for _, e := range feed.Entries {
		for _, l := range e.Links {
			if m := tagFromReleaseHref.FindStringSubmatch(l.Href); m != nil && tagShape.MatchString(m[1]) {
				tags = append(tags, m[1])
				break
			}
		}
		if len(tags) >= limit {
			break
		}
	}
	return tags, nil
}

// scrubEnv unsets every transport-override variable, returning the names
// that were set so the receipt says what was ignored (loud, never silent).
func scrubEnv() []string {
	var ignored []string
	for _, name := range scrubbedEnv {
		if _, set := os.LookupEnv(name); set {
			ignored = append(ignored, name)
			os.Unsetenv(name)
		}
	}
	return ignored
}

// setOverrides names the transport-override variables that are set, leaving
// every one of them in place.
func setOverrides() []string {
	var set []string
	for _, name := range scrubbedEnv {
		if _, ok := os.LookupEnv(name); ok {
			set = append(set, name)
		}
	}
	return set
}

func (u *Updater) assetURL(tag, name string) string {
	return u.origin + "/releases/download/" + url.PathEscape(tag) + "/" + url.PathEscape(name)
}

// fetchChecksums downloads a release's manifest. A missing release (404) is
// found=false, not an error: provenance treats it as "cannot prove", while a
// transport failure is a real error the caller surfaces loudly.
func (u *Updater) fetchChecksums(tag string) (map[string]string, bool, error) {
	body, _, err := u.get(u.assetURL(tag, "checksums.txt"), maxChecksumsBytes)
	if err != nil {
		var nf *notFoundError
		if errors.As(err, &nf) {
			return nil, false, nil
		}
		return nil, false, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, maxChecksumsBytes))
	if err != nil {
		return nil, false, err
	}
	sums, err := parseChecksums(raw)
	if err != nil {
		return nil, false, err
	}
	return sums, true, nil
}

type notFoundError struct{ url string }

func (e *notFoundError) Error() string { return "not found: " + e.url }

// get performs one bounded GET under the pinned transport.
func (u *Updater) get(rawURL string, limit int64) (io.ReadCloser, int64, error) {
	return getVia(u.dl, rawURL, limit, nil)
}

// getVia performs one bounded GET through dl, with extra request headers (the
// attestations API's Accept).
func getVia(dl *urlguard.Download, rawURL string, limit int64, headers map[string]string) (io.ReadCloser, int64, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, 0, err
	}
	if err := dl.Admit(parsed); err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "abcd-update")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := dl.Client.Do(req)
	if err != nil {
		return nil, 0, &NoVerdictError{Err: err}
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, 0, &notFoundError{url: rawURL}
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, 0, &NoVerdictError{Err: fmt.Errorf("GET %s: %s", rawURL, resp.Status)}
	}
	if resp.ContentLength > limit {
		resp.Body.Close()
		return nil, 0, fmt.Errorf("GET %s: %d bytes exceeds the %d-byte bound", rawURL, resp.ContentLength, limit)
	}
	return struct {
		io.Reader
		io.Closer
	}{faultReader{io.LimitReader(resp.Body, limit)}, resp.Body}, resp.ContentLength, nil
}

// parseChecksums reads a sha256sum-format manifest ("<64 hex>  <name>", one
// per line, `*` binary markers tolerated). A malformed manifest is an error:
// silently matching nothing would read as "not provenanced" and refuse for
// the wrong reason.
func parseChecksums(raw []byte) (map[string]string, error) {
	sums := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != 64 {
			return nil, fmt.Errorf("malformed checksums line: %q", line)
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			return nil, fmt.Errorf("malformed digest in checksums line: %q", line)
		}
		sums[strings.TrimPrefix(fields[1], "*")] = strings.ToLower(fields[0])
	}
	if len(sums) == 0 {
		return nil, errors.New("the checksums manifest names no assets")
	}
	return sums, nil
}

// checkReleaseClaim is ahoy.CheckReleaseClaim behind a seam: the package's
// fixtures stand for release binaries with bytes that carry no Go build
// metadata, so TestMain stands in a check they pass and the binding's own
// tests put the real one back.
var checkReleaseClaim = ahoy.CheckReleaseClaim

// remedyNotThisRelease is the way on when a release page carries a build that
// does not claim the release: nothing local is wrong, and the binary in place
// is kept.
const remedyNotThisRelease = "nothing on this machine needs changing: keep the abcd you have, which this command left as it was, until the release is corrected"

// readMatching reads the file at path, up to maxAssetBytes, and returns its
// bytes only while they still hash to want.
func readMatching(path string, want []byte) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxAssetBytes {
		return nil, fmt.Errorf("it is larger than %d bytes", maxAssetBytes)
	}
	if got := sha256.Sum256(data); !bytes.Equal(got[:], want) {
		return nil, errors.New("it changed while it was being checked")
	}
	return data, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// progressReader reports download progress on a TTY. Hand-rolled on purpose:
// a percentage line is not worth a dependency.
type progressReader struct {
	r     io.Reader
	total int64
	done  int64
	last  int
	out   io.Writer
	label string
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if p.total > 0 {
		pct := int(p.done * 100 / p.total)
		if pct != p.last {
			p.last = pct
			fmt.Fprintf(p.out, "\r  downloading %s: %3d%%", p.label, pct)
		}
	}
	return n, err
}
