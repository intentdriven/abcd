package launch

// archive.go — the pinned plugin archive (adr-2609231048308186's decision; the
// 2026-09-23 ruling E1).
//
// A release publishes its plugin as ONE zip, `<plugin>-plugin-v<version>.zip`,
// and once the release serves it `abcd launch pin` moves the committed
// marketplace catalog to name that zip by address and by SHA-256. The harness
// downloads the zip and refuses it when the digest differs, so what an install
// or update receives is exactly the payload of the release the catalog names,
// stamped with its version — the thing itd-67 promised and a relative-path
// source into the unversioned working tree could never deliver.
//
// The digest is only checkable because the archive is REPRODUCIBLE: the ship
// renders it from its tree to report the digest, the release workflow renders it
// again from the tagged commit to publish it, and `launch pin` renders it from
// the tag once more and refuses a served archive with another digest.
// Everything that could make two honest renders differ is fixed
// here: entries are written in sorted order, uncompressed (a compressor's output
// may change between toolchain releases; stored bytes cannot), with one fixed
// timestamp and a mode normalised to 0644 or 0755.
//
// The catalog itself is LEFT OUT of the zip. It is the file that names the
// archive's digest, so an archive that carried it would have to contain its own
// hash.

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// archiveEpoch is the one timestamp every archive entry carries. It is the
// earliest instant a zip's DOS date field can represent, so no reader
// normalises it into something else.
var archiveEpoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// archiveSourceKind is the marketplace source type that names a zip by URL and
// digest.
const archiveSourceKind = "archive"

// sha256HexRe is a pin's digest: 64 hex characters, either case (the harness
// accepts both; this package writes lower case).
var sha256HexRe = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// githubRepoRe is the only repository address the download URL derives from:
// https://github.com/<owner>/<repo>, nothing after it.
var githubRepoRe = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9][A-Za-z0-9-]*)/([A-Za-z0-9._-]+)$`)

// ErrArchivePinMismatch reports that the committed catalog does not name the
// archive a render just produced — no pin at all, a pin for another release, or
// a digest the render does not reproduce. It is the release gate's refusal.
var ErrArchivePinMismatch = errors.New("the committed marketplace pin does not match the rendered plugin archive")

// ErrArchiveRepositoryMismatch reports that the archive's download address does
// not sit under the releasing repository's download path for the tag. The
// address derives from plugin.json's repository, which a rename, a transfer or
// a fork leaves naming another repository: the pin still matches the render,
// and every install 404s. It is the release gate's refusal, like
// ErrArchivePinMismatch.
var ErrArchiveRepositoryMismatch = errors.New("the plugin archive's address is not the releasing repository's release")

// publishesArchiveKey is the version-location contract's declaration that the
// repository's release workflow publishes the pinned plugin archive.
const publishesArchiveKey = "publishes_plugin_archive"

// githubRepositoryRe is a bare GitHub repository name, owner/name, as the
// forge hands it to a workflow in GITHUB_REPOSITORY.
var githubRepositoryRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// PluginArchive is one rendered, packed plugin release archive.
type PluginArchive struct {
	// Name is the release asset's file name, <plugin>-plugin-v<version>.zip.
	Name string `json:"name"`
	// Path is where the archive was written: the absolute working value a
	// caller removes or reads the archive through. It never reaches machine
	// output (iss-81); DisplayPath is what a report names.
	Path string `json:"-"`
	// DisplayPath is Path as a report names it (fsutil.RepoRelativePath): relative
	// to the repository when --out is inside it, the home redacted to "~"
	// otherwise (iss-2609261950077063).
	DisplayPath string `json:"path"`
	// SHA256 is the lower-case hex digest of the archive's bytes.
	SHA256 string `json:"sha256"`
	// Version is the release version stamped into the archived plugin manifest.
	Version string `json:"version"`
	// Files counts the archive's entries.
	Files int `json:"files"`
	// Bytes is the archive's size.
	Bytes int64 `json:"bytes"`
}

// ArchivePin is the marketplace source that names a release archive.
type ArchivePin struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// PluginArchiveName is the release asset name for one plugin at one version.
func PluginArchiveName(plugin, version string) string {
	return plugin + "-plugin-v" + version + ".zip"
}

// RenderPluginArchive renders the release payload through RenderPayload into
// req.Dest (a staging directory under the same rules as any render: outside the
// repository, empty or absent) and packs it into outDir as the release archive.
// It returns the archive and the render it was packed from.
//
// outDir must already exist; the archive is written there and nowhere else, and
// an archive of the same name already in outDir is refused rather than replaced.
func RenderPluginArchive(req PayloadRenderRequest, outDir string) (PluginArchive, PayloadRenderResult, error) {
	var a PluginArchive
	info, err := os.Stat(outDir)
	if err != nil {
		return a, PayloadRenderResult{}, fmt.Errorf("the archive output directory is not usable: %w", pathFreeError(err))
	}
	if !info.IsDir() {
		return a, PayloadRenderResult{}, errors.New("the archive output directory is not a directory")
	}
	res, err := RenderPayload(req)
	if err != nil {
		return a, res, err
	}
	name, err := pluginName(res.Dest)
	if err != nil {
		return a, res, err
	}
	a.Name = PluginArchiveName(name, req.Version)
	a.Version = req.Version
	a.Path = filepath.Join(outDir, a.Name)
	a.DisplayPath = fsutil.RepoRelativePath(req.RepoRoot, a.Path)
	if _, err := os.Lstat(a.Path); err == nil {
		return a, res, fmt.Errorf("%s already exists in the output directory — refusing to replace a release archive", a.Name)
	}
	a.SHA256, a.Files, a.Bytes, err = packPluginArchive(res.Dest, a.Path)
	if err != nil {
		_ = os.Remove(a.Path)
		return a, res, err
	}
	return a, res, nil
}

// validPluginName admits a plugin name that is safe inside a file name and a
// URL path segment.
func validPluginName(name string) bool { return pluginNameRe.MatchString(name) }

// pluginNameRe is a plugin name that is safe inside a file name and a URL path
// segment.
var pluginNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// packPluginArchive writes every regular file under payloadDir, except the
// marketplace catalog, into a reproducible zip at zipPath, and returns its
// digest, entry count and size.
func packPluginArchive(payloadDir, zipPath string) (string, int, int64, error) {
	var rels []string
	err := filepath.WalkDir(payloadDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(payloadDir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !d.Type().IsRegular() {
			// The render writes regular files only; anything else in its output
			// is not something it made, and packing it would ship it unexamined.
			return fmt.Errorf("the rendered payload holds a non-regular file %s", rel)
		}
		if rel == marketplaceFile {
			return nil
		}
		rels = append(rels, rel)
		return nil
	})
	if err != nil {
		return "", 0, 0, err
	}
	sort.Strings(rels)

	f, err := os.OpenFile(zipPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", 0, 0, err
	}
	hash := sha256.New()
	counter := &countingWriter{}
	zw := zip.NewWriter(io.MultiWriter(f, hash, counter))
	for _, rel := range rels {
		if err := addArchiveEntry(zw, payloadDir, rel); err != nil {
			_ = f.Close()
			return "", 0, 0, err
		}
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		return "", 0, 0, err
	}
	if err := f.Close(); err != nil {
		return "", 0, 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), len(rels), counter.n, nil
}

// addArchiveEntry stores one payload file with the fixed timestamp and a mode
// normalised to 0755 (any execute bit) or 0644.
func addArchiveEntry(zw *zip.Writer, payloadDir, rel string) error {
	abs := filepath.Join(payloadDir, filepath.FromSlash(rel))
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	hdr := &zip.FileHeader{Name: rel, Method: zip.Store, Modified: archiveEpoch}
	perm := fs.FileMode(0o644)
	if info.Mode().Perm()&0o111 != 0 {
		perm = 0o755
	}
	hdr.SetMode(perm)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// countingWriter counts the bytes the archive writer emits.
type countingWriter struct{ n int64 }

func (c *countingWriter) Write(p []byte) (int, error) {
	c.n += int64(len(p))
	return len(p), nil
}

// PrecheckPluginArchive makes the version-free refusals of the archive half of a
// ship: the plugin manifest names a plugin and a repository the release download
// address can be derived from. It performs zero writes.
func PrecheckPluginArchive(repoRoot string) error {
	_, _, err := archiveIdentity(repoRoot)
	return err
}

// DeclaresPluginArchive reports whether the repository's release publishes the
// pinned plugin archive: its version-location contract carries
// `"publishes_plugin_archive": true`. Nothing else counts. The contract alone
// says where the version lives, not that a release uploads an archive — a
// managed repository scaffolds workflows that upload none, and a catalog pinned
// there names an asset nothing publishes. An absent contract or key is false;
// a key that is not a boolean is refused rather than read as either answer.
func DeclaresPluginArchive(repoRoot string) (bool, error) {
	doc, err := loadRepoJSON(repoRoot, versionLocationRelPath)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("version-location.json not readable: %w", err)
	}
	return declaresPluginArchive(doc)
}

// declaresPluginArchive is DeclaresPluginArchive of a decoded contract.
func declaresPluginArchive(doc any) (bool, error) {
	obj, ok := doc.(map[string]any)
	if !ok {
		return false, errors.New("version-location.json is not a JSON object")
	}
	raw, present := obj[publishesArchiveKey]
	if !present {
		return false, nil
	}
	b, ok := raw.(bool)
	if !ok {
		return false, fmt.Errorf("version-location.json: %s must be true or false", publishesArchiveKey)
	}
	return b, nil
}

// ValidateGitHubRepository refuses a repository that is not a bare GitHub
// owner/name, the shape a workflow's GITHUB_REPOSITORY carries.
func ValidateGitHubRepository(repository string) error {
	if !githubRepositoryRe.MatchString(repository) || strings.HasSuffix(repository, "/.") || strings.HasSuffix(repository, "/..") {
		return fmt.Errorf("the repository %q is not a GitHub owner/name", repository)
	}
	return nil
}

// CheckArchiveRepository refuses, with ErrArchiveRepositoryMismatch, unless url
// sits under https://github.com/<repository>/releases/download/<tag>/ — the
// path the release workflow running in repository uploads tag's assets to.
// GitHub resolves owner and repository names case-insensitively, so the
// comparison is too. A repository that is not owner/name is a structural fault,
// not a mismatch.
func CheckArchiveRepository(url, repository, tag string) error {
	if err := ValidateGitHubRepository(repository); err != nil {
		return err
	}
	prefix := "https://github.com/" + repository + "/releases/download/" + tag + "/"
	if !strings.HasPrefix(strings.ToLower(url), strings.ToLower(prefix)) {
		return fmt.Errorf("%w: %s is not under %s — plugin.json's repository does not name the repository this release runs in",
			ErrArchiveRepositoryMismatch, url, prefix)
	}
	return nil
}

// ArchiveReleaseURL is the address the release workflow publishes version's
// archive at: <repository>/releases/download/v<version>/<archive name>.
func ArchiveReleaseURL(repoRoot, version string) (string, error) {
	if !IsStrictSemver(version) {
		return "", fmt.Errorf("the release version %q is not strict SemVer", version)
	}
	name, repo, err := archiveIdentity(repoRoot)
	if err != nil {
		return "", err
	}
	return repo + "/releases/download/v" + version + "/" + PluginArchiveName(name, version), nil
}

// ReleaseRepository is the https://github.com/<owner>/<repo> address the
// working tree's plugin manifest names: where the plugin's releases, and their
// assets, are published.
func ReleaseRepository(repoRoot string) (string, error) {
	_, repo, err := archiveIdentity(repoRoot)
	return repo, err
}

// archiveIdentity reads the plugin name and the repository address from the
// working tree's plugin manifest.
func archiveIdentity(repoRoot string) (name, repo string, err error) {
	name, err = pluginName(repoRoot)
	if err != nil {
		return "", "", err
	}
	doc, err := loadRepoJSON(repoRoot, pluginManifestFile)
	if err != nil {
		return "", "", fmt.Errorf("%s not readable: %w", pluginManifestFile, err)
	}
	obj, _ := doc.(map[string]any)
	repo, _ = obj["repository"].(string)
	m := githubRepoRe.FindStringSubmatch(repo)
	if m == nil || m[2] == "." || m[2] == ".." {
		return "", "", fmt.Errorf("%s: repository %q is not an https://github.com/<owner>/<repo> address, so no release download URL can be derived for the pinned archive", pluginManifestFile, repo)
	}
	return name, repo, nil
}

// ReadArchivePin returns the archive source the working tree's catalog names
// for the plugin. ok is false, with no error, when the plugin's listing carries
// any other source (the relative-path "./" included).
func ReadArchivePin(repoRoot string) (ArchivePin, bool, error) {
	_, entry, err := loadCatalogEntry(repoRoot)
	if err != nil {
		return ArchivePin{}, false, err
	}
	pin, ok := entryPin(entry)
	return pin, ok, nil
}

// entryPin is the archive a catalog listing pins, and false when its source is
// no pinned archive.
func entryPin(entry map[string]any) (ArchivePin, bool) {
	src, ok := entry["source"].(map[string]any)
	if !ok || src["source"] != archiveSourceKind {
		return ArchivePin{}, false
	}
	pin := ArchivePin{}
	pin.URL, _ = src["url"].(string)
	pin.SHA256, _ = src["sha256"].(string)
	return pin, true
}

// The files DeclaresPluginArchiveIn and, with CatalogFile, CataloguedRelease
// read, by their paths in the repository.
const (
	VersionLocationFile = versionLocationRelPath
	PluginManifestFile  = pluginManifestFile
)

// DeclaresPluginArchiveIn is DeclaresPluginArchive over the contract's own
// bytes, so a caller can judge it at a commit and not only in a working tree. A
// contract that does not read declares nothing.
func DeclaresPluginArchiveIn(contract []byte) bool {
	var doc any
	if json.Unmarshal(contract, &doc) != nil {
		return false
	}
	declared, err := declaresPluginArchive(doc)
	return err == nil && declared
}

// CataloguedRelease is the release whose archive the plugin catalog names for
// the manifest's plugin, read from the two files' own bytes, as
// DeclaresPluginArchiveIn reads the contract. ok is false when it names no
// release's archive or a file does not read. It answers which release is named,
// never that the pin is right: that is VerifyReleasePin's.
func CataloguedRelease(manifest, catalog []byte) (Semver, bool) {
	var plugin, doc any
	if json.Unmarshal(manifest, &plugin) != nil || json.Unmarshal(catalog, &doc) != nil {
		return Semver{}, false
	}
	name, err := manifestPluginName(plugin)
	if err != nil {
		return Semver{}, false
	}
	entry, err := catalogEntry(doc, name)
	if err != nil {
		return Semver{}, false
	}
	pin, ok := entryPin(entry)
	if !ok {
		return Semver{}, false
	}
	m := pinnedReleaseTagRe.FindStringSubmatch(pin.URL)
	if m == nil {
		return Semver{}, false
	}
	v, err := ParseReleaseTag(m[1])
	return v, err == nil
}

// WriteArchivePinForTest is writeArchivePin for a test in another package that
// needs a catalog already pinned; production code moves the pin only through
// PinRenderedArchive.
func WriteArchivePinForTest(repoRoot string, pin ArchivePin) error {
	return writeArchivePin(repoRoot, pin)
}

// writeArchivePin rewrites the plugin's catalog listing so its source is the
// pinned archive. Only the source changes; every other key of the listing and
// of the catalog is kept.
func writeArchivePin(repoRoot string, pin ArchivePin) error {
	if err := validatePin(pin); err != nil {
		return err
	}
	doc, entry, err := loadCatalogEntry(repoRoot)
	if err != nil {
		return err
	}
	entry["source"] = map[string]any{
		"source": archiveSourceKind,
		"url":    pin.URL,
		"sha256": strings.ToLower(pin.SHA256),
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	return fsutil.WriteFileAtomicPreserveModeInRoot(root, marketplaceFile, append(data, '\n'))
}

// validatePin refuses a pin the harness would refuse or a reader could misread.
func validatePin(pin ArchivePin) error {
	u, err := url.Parse(pin.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || !strings.HasSuffix(u.Path, ".zip") {
		return fmt.Errorf("archive pin URL %q is not an https URL of a .zip", pin.URL)
	}
	if !sha256HexRe.MatchString(pin.SHA256) {
		return fmt.Errorf("archive pin digest %q is not 64 hex characters", pin.SHA256)
	}
	return nil
}

// loadCatalogEntry decodes the working tree's catalog and returns it with the
// listing whose name is the plugin manifest's name, so a caller can edit that
// listing in place and marshal the whole document.
func loadCatalogEntry(repoRoot string) (any, map[string]any, error) {
	name, err := pluginName(repoRoot)
	if err != nil {
		return nil, nil, err
	}
	doc, err := loadRepoJSON(repoRoot, marketplaceFile)
	if err != nil {
		return nil, nil, fmt.Errorf("%s not readable: %w", marketplaceFile, err)
	}
	entry, err := catalogEntry(doc, name)
	if err != nil {
		return nil, nil, err
	}
	return doc, entry, nil
}

// catalogEntry is the listing named name in a decoded catalog.
func catalogEntry(doc any, name string) (map[string]any, error) {
	obj, _ := doc.(map[string]any)
	plugins, ok := obj["plugins"].([]any)
	if !ok {
		return nil, fmt.Errorf("%s declares no plugins array", marketplaceFile)
	}
	for _, item := range plugins {
		if entry, ok := item.(map[string]any); ok && entry["name"] == name {
			return entry, nil
		}
	}
	return nil, fmt.Errorf("%s lists no plugin named %q", marketplaceFile, name)
}

// pluginName reads the plugin name from the working tree's plugin manifest.
func pluginName(repoRoot string) (string, error) {
	doc, err := loadRepoJSON(repoRoot, pluginManifestFile)
	if err != nil {
		return "", fmt.Errorf("%s not readable: %w", pluginManifestFile, err)
	}
	return manifestPluginName(doc)
}

// manifestPluginName is the plugin name a decoded plugin manifest carries.
func manifestPluginName(doc any) (string, error) {
	obj, _ := doc.(map[string]any)
	name, _ := obj["name"].(string)
	if !validPluginName(name) {
		return "", fmt.Errorf("%s names no usable plugin name (%q)", pluginManifestFile, name)
	}
	return name, nil
}

// VerifyReleasePin is the release gate's judgement of the committed catalog.
// The ship leaves the catalog pinned to the PREVIOUS release's archive, and
// `launch pin` moves it to this one only once the archive is published
// (iss-2612040956085416), so the gate passes a pin naming previous — the
// release immediately before this one, as the caller reads it from the
// CHANGELOG — at exactly the address that release publishes its archive at.
// An older release is refused, so a hand edit cannot move the catalog back
// past the previous release. A pin naming this release must name its digest
// too (a first release, pinned by hand, or a catalog moved ahead of the
// release). Any other state — no archive pin, an older or a later release, an
// address outside this repository's releases, a digest the render does not
// reproduce — is ErrArchivePinMismatch, with both sides named. previous is
// empty when no release came before this one.
func VerifyReleasePin(repoRoot string, a PluginArchive, previous string) error {
	want, err := ArchiveReleaseURL(repoRoot, a.Version)
	if err != nil {
		return err
	}
	pin, ok, err := ReadArchivePin(repoRoot)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s does not source the plugin from a pinned archive; expected the previous release's archive or url %s sha256 %s",
			ErrArchivePinMismatch, marketplaceFile, want, a.SHA256)
	}
	if pin.URL != want {
		if previous != "" {
			prev, err := ParseSemver(previous)
			if err != nil {
				return err
			}
			this, err := ParseSemver(a.Version)
			if err != nil {
				return err
			}
			if pinned, ok := pinnedRelease(repoRoot, pin); ok && pinned == prev && CoreGreater(this, prev) {
				if !sha256HexRe.MatchString(pin.SHA256) {
					return fmt.Errorf("%w: the pin's sha256 %q is not 64 hex characters", ErrArchivePinMismatch, pin.SHA256)
				}
				return nil
			}
		}
		return fmt.Errorf("%w: the pin names %s, which is neither the previous release's archive (%s) nor the %s the release publishes",
			ErrArchivePinMismatch, pin.URL, orNone(previous), want)
	}
	if !strings.EqualFold(pin.SHA256, a.SHA256) {
		return fmt.Errorf("%w: the pin's sha256 is %s, the rendered archive's is %s", ErrArchivePinMismatch, pin.SHA256, a.SHA256)
	}
	return nil
}

// orNone names an empty previous release.
func orNone(v string) string {
	if v == "" {
		return "none"
	}
	return "v" + v
}

// pinnedReleaseTagRe reads the release tag out of a pin's download address.
var pinnedReleaseTagRe = regexp.MustCompile(`/releases/download/(v[0-9]+\.[0-9]+\.[0-9]+)/[^/]+$`)

// pinnedRelease is the release a pin names, and ok only when the pin's address
// is exactly the one this repository publishes that release's archive at.
func pinnedRelease(repoRoot string, pin ArchivePin) (Semver, bool) {
	m := pinnedReleaseTagRe.FindStringSubmatch(pin.URL)
	if m == nil {
		return Semver{}, false
	}
	v, err := ParseReleaseTag(m[1])
	if err != nil {
		return Semver{}, false
	}
	url, err := ArchiveReleaseURL(repoRoot, v.String())
	if err != nil || url != pin.URL {
		return Semver{}, false
	}
	return v, true
}

// ErrArchiveNotPublished reports that the release does not yet serve its
// plugin archive (or its checksums.txt), so the catalog must not name it.
var ErrArchiveNotPublished = errors.New("the release does not serve its plugin archive yet")

// PublishedPin is what moving the catalog to a published archive did.
type PublishedPin struct {
	Version  string     `json:"version"`
	Pin      ArchivePin `json:"pin"`
	Previous ArchivePin `json:"previous"`
	Bytes    int        `json:"bytes"`
	// Changed is false when the catalog already named exactly this archive.
	Changed bool `json:"changed"`
}

// ErrServedArchiveNotRendered reports that the release serves archive bytes
// that a reproducible render of the release's tagged tree does not produce.
// The served bytes are never pinned then, whatever the release's own
// checksums.txt says: the catalog's digest is the trust every install follows,
// so it is bound to the tagged tree, not to the release page.
var ErrServedArchiveNotRendered = errors.New("the served plugin archive is not the archive the tagged tree renders")

// PinRenderedArchive moves the catalog's plugin entry to a release's archive,
// and only once the release serves it (iss-2612040956085416). rendered is the
// archive the caller rendered reproducibly from the release's tagged tree, the
// same render the release gate makes; its version names the release. The
// release's checksums.txt and archive are fetched through fetch, and the move
// is refused unless the served bytes, the checksum the release publishes and
// the render's digest all agree; the digest written is the render's. An
// archive not yet served is ErrArchiveNotPublished, served bytes the render
// does not produce are ErrServedArchiveNotRendered, and either writes nothing;
// a pin already naming a later release is refused, so the entry never moves
// back.
func PinRenderedArchive(repoRoot string, rendered PluginArchive, fetch ReleaseAssetFetcher) (PublishedPin, error) {
	version := rendered.Version
	res := PublishedPin{Version: version}
	if !sha256HexRe.MatchString(rendered.SHA256) {
		return res, fmt.Errorf("the rendered archive's digest %q is not 64 hex characters", rendered.SHA256)
	}
	want, err := ArchiveReleaseURL(repoRoot, version)
	if err != nil {
		return res, err
	}
	this, err := ParseSemver(version)
	if err != nil {
		return res, err
	}
	name, err := pluginName(repoRoot)
	if err != nil {
		return res, err
	}
	prev, ok, err := ReadArchivePin(repoRoot)
	if err != nil {
		return res, err
	}
	if ok {
		res.Previous = prev
		if pinned, known := pinnedRelease(repoRoot, prev); known && CoreGreater(pinned, this) {
			return res, fmt.Errorf("%s already pins %s, a later release than %s; the entry never moves back",
				marketplaceFile, prev.URL, this.Tag())
		}
	}
	archive := PluginArchiveName(name, version)
	if rendered.Name != archive {
		return res, fmt.Errorf("the rendered archive is %s, not the %s the release publishes", rendered.Name, archive)
	}
	raw, url, found, err := fetch.FetchReleaseAsset(this.Tag(), checksumsAsset)
	if err != nil {
		return res, fmt.Errorf("fetching %s: %w", checksumsAsset, err)
	}
	if !found {
		return res, fmt.Errorf("%w: %s is not served (%s)", ErrArchiveNotPublished, checksumsAsset, url)
	}
	sums, err := parseChecksumManifest(raw)
	if err != nil {
		return res, err
	}
	sum, listed := sums[archive]
	if !listed {
		return res, fmt.Errorf("%w: %s's %s names no %s", ErrArchiveNotPublished, this.Tag(), checksumsAsset, archive)
	}
	data, url, found, err := fetch.FetchReleaseAsset(this.Tag(), archive)
	if err != nil {
		return res, fmt.Errorf("fetching %s: %w", archive, err)
	}
	if !found {
		return res, fmt.Errorf("%w: %s is not served (%s)", ErrArchiveNotPublished, archive, url)
	}
	digest := sha256.Sum256(data)
	got := hex.EncodeToString(digest[:])
	if !strings.EqualFold(got, sum) {
		return res, fmt.Errorf("%s fails its checksum: the release publishes %s, the served bytes are %s", archive, sum, got)
	}
	if !strings.EqualFold(got, rendered.SHA256) {
		return res, fmt.Errorf("%w: the release serves %s, a render of %s's tree is %s", ErrServedArchiveNotRendered, got, this.Tag(), strings.ToLower(rendered.SHA256))
	}
	got = strings.ToLower(rendered.SHA256)
	res.Pin = ArchivePin{URL: want, SHA256: got}
	res.Bytes = len(data)
	if ok && prev.URL == want && strings.EqualFold(prev.SHA256, got) {
		return res, nil
	}
	if err := writeArchivePin(repoRoot, res.Pin); err != nil {
		return res, err
	}
	res.Changed = true
	return res, nil
}

// DirtyPayloadFiles names the payload files whose working-tree bytes are not
// the committed ones: modified or staged tracked files, and untracked files the
// payload would carry.
//
// The ship renders the archive from the WORKING TREE and reports its address
// and digest, while the release workflow renders it again from the tagged
// COMMIT and publishes that render. A payload file that differs between the two
// makes the reported digest one the release never publishes, so the ship
// refuses such a tree before it writes anything.
//
// It reads the tree through DirtyTreeFiles, the dirty-tree gate's own reader,
// and keeps the payload's share: unlike that gate, this refusal has no
// --allow-dirty, because a digest no release render reproduces is wrong whoever
// allows it.
func DirtyPayloadFiles(repoRoot string, bundle Bundle) ([]string, error) {
	list, err := DirtyTreeFiles(repoRoot)
	if err != nil {
		return nil, err
	}
	dirty := make(map[string]struct{}, len(list))
	for _, p := range list {
		dirty[p] = struct{}{}
	}
	var out []string
	for _, f := range bundle.Included {
		if _, ok := dirty[f.LogicalPath]; ok {
			out = append(out, f.LogicalPath)
		}
	}
	return out, nil
}
