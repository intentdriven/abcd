package ahoy

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A person's yes covers what the plan and the questions told them first. Each
// test here runs setup through the plan from one starting state, answers every
// later question once yes and once no, and compares what was announced with
// what changed in the repository, the test's home and the folders beside it.
//
// Outside these runs, and so outside the comparison: what the install command
// writes around the run itself, which is the record of the answers, in
// .abcd/.work.local/interviews/ in the repository and in
// ~/.abcd.noindex/interviews/ for the answers that hold on the whole computer;
// and the throwaway folders made under the system's temporary folder and
// removed again. The tool-install question is left unanswered: its download
// is pinned by hash, so no stand-in can say yes to it.

// consentAsk is one question setup put.
type consentAsk struct{ id, text string }

// consentPrompter is a person at a terminal who proceeds with the plan and
// answers every later question yes, or every one no. sheet holds the answers
// written down before the run.
type consentPrompter struct {
	yes   bool
	sheet map[string]string
	plans []SetupPlan
	asked []consentAsk
}

func (p *consentPrompter) Plan(sp SetupPlan) (PlanChoice, bool) {
	p.plans = append(p.plans, sp)
	return PlanProceed, true
}

func (p *consentPrompter) SheetAnswer(id string) (string, bool) {
	v, ok := p.sheet[id]
	return v, ok
}

func (p *consentPrompter) Confirm(q string) bool {
	p.asked = append(p.asked, consentAsk{id: setupConfirmID(q), text: q})
	return p.yes
}

func (p *consentPrompter) Prompt(key string, _ []string, def string) string {
	p.asked = append(p.asked, consentAsk{id: key})
	if v, ok := p.sheet[key]; ok {
		if v == SetupLaterValue {
			return ""
		}
		return v
	}
	if key == SessionsPromptKey {
		if p.yes {
			return "both"
		}
		return "none"
	}
	return def
}

func (p *consentPrompter) AtTerminal() bool { return true }

// consentHost is one sandboxed computer and the repository setup runs in.
type consentHost struct {
	home, repo, stale, harness, plugin string
	opts                               InstallOptions
	sheet                              map[string]string
}

const consentVersionKey = `"setup_version"`

// newConsentHost is a computer with a verified copy of abcd to hand, a shell
// and an assistant setup can edit, a git identity, a store that knows another
// repository of the same origin, and a new repository.
func newConsentHost(t *testing.T) *consentHost {
	t.Helper()
	stale := filepath.Join(t.TempDir(), "usr-local-bin")
	home, plugin := setupUserScope(t, stale, gitOnlyDir(t))
	zshUser(t)
	h := &consentHost{home: home, plugin: plugin, stale: stale}
	h.harness = filepath.Dir(harnessFixture(t, harnessSettingsWith("")))
	writeFixture(t, home, ".gitconfig", "[user]\n\tname = Sam Person\n\temail = sam@person.example\n", 0o644)

	const origin = "https://github.com/owner/repo.git"
	writeFixture(t, home, abcdhome.Rel("history", "index.json"),
		`{"schema":1,"description":"test","repos":[{"root_commit":"1111111111111111111111111111111111111111",`+
			`"name":"earlier","github":"`+origin+`","path":"/nowhere","status":"active"}]}`+"\n", 0o600)
	for _, d := range []string{abcdhome.Path(home), abcdhome.Path(home, "history")} {
		if err := os.Chmod(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	r := gittest.NewRepo(t)
	r.Git("remote", "add", "origin", origin)
	r.Write("go.mod", "module example.com/x\n")
	r.Write("LICENSE", "MIT License\n\nCopyright\n")
	r.Commit("one")
	h.repo = r.Root()

	release := []byte("#!/bin/sh\necho abcd v9.9.9\n")
	sum := sha256.Sum256(release)
	t.Cleanup(swapDownloadTag(func(string) string { return "v9.9.9" }))
	h.opts = planOpts()
	h.opts.DownloadAbcd = func(string) (DownloadedRelease, error) {
		return DownloadedRelease{Bytes: release, SHA256: hex.EncodeToString(sum[:])}, nil
	}
	return h
}

// setUp runs setup once, before the run under test, at visibility.
func (h *consentHost) setUp(t *testing.T, visibility string, yes bool) {
	t.Helper()
	opts := h.opts
	if visibility != "" {
		opts.ValueOverrides = map[string]string{"visibility": visibility}
	}
	if _, err := Install(h.repo, opts, &consentPrompter{yes: yes}); err != nil {
		t.Fatal(err)
	}
}

// updated blanks the saved set-up's version, so the next run has work of the
// kind an update of abcd brings: the file checks are approved again.
func (h *consentHost) updated(t *testing.T) {
	t.Helper()
	path := filepath.Join(h.repo, ".abcd", "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(consentVersionKey + `: "[^"]*"`)
	if !re.Match(data) {
		t.Fatalf("no saved version to blank in %s", data)
	}
	writeFixture(t, h.repo, ".abcd/config.json", string(re.ReplaceAll(data, []byte(consentVersionKey+`: ""`))), 0o644)
}

func (h *consentHost) remove(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}

// publicBlock is a .gitignore as public visibility leaves it, with the line
// for all of .abcd/.
func publicBlock() string {
	return strings.Join(canonicalGitignoreBlock([]string{"/.abcd/", "/memory/"}), "\n") + "\n"
}

// trees is every tree a run can reach, each by the prefix its paths are named
// under.
func (h *consentHost) trees(t *testing.T) map[string]map[string]string {
	t.Helper()
	roots := map[string]string{
		"repo:": h.repo, "home:": h.home, "stale:": h.stale, "harness:": h.harness, "plugin:": h.plugin,
		"data:": os.Getenv("CLAUDE_PLUGIN_DATA"),
	}
	state := map[string]map[string]string{}
	for prefix, root := range roots {
		if root != "" {
			state[prefix] = treeState(t, root)
		}
	}
	return state
}

// announcement is what may tell a person of a change to a path before they
// agree to it: a line of the plan, or a question they say yes to, which names
// the change in its own words where words is set.
type announcement struct {
	path  string
	line  func(SetupPlan) bool
	asked []string
	words string
}

func consentAnnouncements(h *consentHost) []announcement {
	q := regexp.QuoteMeta
	ids := func(s ...string) []string { return s }
	stale := filepath.Join(h.stale, "abcd")
	return []announcement{
		// The one file with no line by choice: the note for AI assistants.
		{path: `^repo:AGENTS\.md$`, line: func(SetupPlan) bool { return true }},
		{path: `^repo:\.gitignore$`, line: hasItem(".gitignore"), asked: ids(IgnoreLineGapID)},
		{path: `^repo:\.gitattributes$`, line: hasItem("not pinned to LF")},
		{path: `^repo:\.githooks/pre-commit$`, line: hasItem("pre-commit hook")},
		{path: `^repo:\.githooks/pre-merge-commit$`, line: hasItem("pre-merge-commit hook")},
		{path: `^repo:\.githooks$`, line: anyLine(hasItem("pre-commit hook"), hasItem("pre-merge-commit hook"),
			hasItem("outbound commit-message gate"))},
		{path: `^repo:\.githooks/commit-msg$`, line: hasItem("outbound commit-message gate")},
		// A flag that changes a saved value has no line yet
		// (iss-2612230853148568): the person typed it.
		{path: `^repo:\.abcd/config\.json$`, line: anyLine(hasItem(".abcd/config.json"), hasItem("plugin upgrade"),
			hasItem("setup metadata absent"),
			hasDefault("visibility"), hasDefault("docs_target"),
			func(SetupPlan) bool { return h.opts.ValueOverrides != nil }), asked: ids(SessionsPromptKey)},
		{path: `^repo:\.abcd/rules\.json$`, line: hasItem(".abcd/rules.json")},
		{path: `^repo:\.abcd/docs-lint\.json$`, line: hasItem("public banned-names family"),
			asked: ids(IgnoreLineGapID), words: ".abcd/docs-lint.json"},
		{path: `^repo:\.abcd/\.work\.local/private-names\.txt$`, line: hasItem("private banlist stub")},
		{path: `^repo:\.abcd/\.work\.local$`, line: hasItem(".work.local")},
		{path: `^repo:\.abcd/development(/|$)`, line: hasItem(".abcd/development/")},
		{path: `^repo:\.abcd/work(/|$)`, line: hasItem(".abcd/work/")},
		{path: `^repo:\.abcd/config/artefact\.json$`, line: hasDefault(artefactKindKey)},
		{path: `^repo:\.abcd/config/oracle-routing\.json$`, line: hasDefault(OracleRoutingRepoGapID)},
		{path: `^repo:\.abcd/development/decisions/adrs/`, line: hasDefault(DrainRuleOfferGapID)},
		{path: `^repo:README\.md$`, line: anyLine(hasDefault(ReadmePromptKey), hasItem(planReadmeRewrite))},
		{path: `^repo:\.git/config$`, asked: ids(HooksArmGapID, "git_identity.establish")},
		{path: `^home:\.abcd\.noindex/history/(index\.json|\.index\.lock)$`,
			line: anyLine(hasItem("history/ not bootstrapped"), hasItem("history index")), asked: ids(lineageQuestionID)},
		{path: `^home:\.abcd\.noindex/history/[0-9a-f]+(/meta\.json)?$`, line: hasItem("history meta.json")},
		{path: `^home:\.abcd\.noindex/transcripts(/|$)`, line: anyLine(hasItem("history meta.json"), hasItem("history index"))},
		{path: `^home:(\.abcd\.noindex/path-entry|\.local/bin(/abcd)?|\.local)$`, line: hasItem("PATH"), asked: ids(DownloadQuestionID)},
		{path: `^data:path-entry$`, line: hasItem("PATH"), asked: ids(DownloadQuestionID)},
		{path: `^stale:abcd$`, line: hasItem(planRemoveEntryItem + displayPath(stale)),
			asked: ids(DownloadQuestionID), words: q(displayPath(stale))},
		{path: `^home:\.abcd\.noindex/oracle-routing\.json$`, line: hasDefault(OracleRoutingMachineGapID)},
		{path: `^home:\.abcd\.noindex/identity`, asked: ids(UnrecordedGapID)},
		{path: `^harness:`, asked: ids(StatusLineOfferGapID)},
		{path: `^home:\.abcd\.noindex/statusline`, asked: ids(StatusLineOfferGapID)},
		{path: `^home:\.abcd\.noindex/backups(/|$)`, asked: ids(StatusLineOfferGapID, ShellPathOfferGapID)},
		{path: `^home:(\.zshrc|\.abcd\.noindex/shell-path\.json)$`, asked: ids(ShellPathOfferGapID)},
	}
}

// wantAnnounced fails for each changed path that neither the plan nor a
// question answered yes told the person of.
func wantAnnounced(t *testing.T, h *consentHost, p *consentPrompter, changed []string) {
	t.Helper()
	var plan SetupPlan
	if len(p.plans) > 0 {
		plan = p.plans[0]
	}
	rows := consentAnnouncements(h)
	slices.Sort(changed)
	for _, path := range changed {
		told, known := false, false
		for _, row := range rows {
			if !regexp.MustCompile(row.path).MatchString(path) {
				continue
			}
			known = true
			told = row.line != nil && row.line(plan)
			for _, a := range p.asked {
				yes := p.yes || a.id == SessionsPromptKey
				if yes && slices.Contains(row.asked, a.id) && (row.words == "" || regexp.MustCompile(row.words).MatchString(a.text)) {
					told = true
				}
			}
			if told {
				break
			}
		}
		switch {
		case !known:
			t.Errorf("the run changed %s, which no row names", path)
		case !told:
			t.Errorf("the run changed %s, and nothing told the person before they agreed", path)
		}
	}
}

// wantListedHappened fails for each change the plan lists that the run did not
// make.
func wantListedHappened(t *testing.T, h *consentHost, p *consentPrompter, changed []string) {
	t.Helper()
	if len(p.plans) == 0 {
		return
	}
	plan := p.plans[0]
	happened := func(re string) bool {
		return slices.ContainsFunc(changed, regexp.MustCompile(re).MatchString)
	}
	stale := filepath.Join(h.stale, "abcd")
	for _, row := range []struct {
		listed func(SetupPlan) bool
		what   string
		path   string
	}{
		{hasItem(planIgnoreItem), "lines in .gitignore", `^repo:\.gitignore$`},
		{hasItem(publicFamilyTitle), "the banned-names file", `^repo:\.abcd/docs-lint\.json$`},
		{hasItem(privateStubTitle), "the private names file", `^repo:\.abcd/\.work\.local/private-names\.txt$`},
		{hasItem(guardHookTitle("pre-commit")), "the pre-commit hook", `^repo:\.githooks/pre-commit$`},
		{hasItem(planRemoveEntryItem + displayPath(stale)), "the removal of a dead link", `^stale:abcd$`},
		{hasItem("AGENTS.md marker block"), "abcd's block in AGENTS.md", `^repo:AGENTS\.md$`},
		{hasDefault("visibility"), "the visibility", `^repo:\.abcd/config\.json$`},
		{hasDefault("docs_target"), "the docs target", `^repo:\.abcd/config\.json$`},
		{hasDefault(emDashPromptKey), "the em dash rule", `^repo:\.abcd/docs-lint\.json$`},
		{hasDefault(artefactKindKey), "what the repository releases", `^repo:\.abcd/config/artefact\.json$`},
		{hasDefault(DrainRuleOfferGapID), "the drain rule", `^repo:\.abcd/development/decisions/adrs/`},
		{hasDefault(OracleRoutingRepoGapID), "the repository's routing table", `^repo:\.abcd/config/oracle-routing\.json$`},
		{hasDefault(OracleRoutingMachineGapID), "the computer's routing table", `^home:\.abcd\.noindex/oracle-routing\.json$`},
		{hasDefault(ReadmePromptKey), "the README parts", `^repo:README\.md$`},
	} {
		if row.listed(plan) && !happened(row.path) {
			t.Errorf("the plan lists %s, and the run made no such change", row.what)
		}
	}
}

// consentState is a starting state: prepare builds it on a new computer.
type consentState struct {
	name    string
	prepare func(t *testing.T, h *consentHost)
}

// consentYesDoes is, by state, a change the state is there to bring about on
// a yes, so that it cannot stop covering it unseen.
var consentYesDoes = map[string]string{
	"settings file missing":                   "repo:.abcd/docs-lint.json",
	"cold cache with a dead link":             "stale:abcd",
	"public with the full line, made private": "repo:.abcd/docs-lint.json",
}

// runConsentStates runs every state once with each later question answered yes
// and once no, and holds that each question of questions was put in both.
func runConsentStates(t *testing.T, states []consentState, questions []string) {
	t.Helper()
	put := map[bool]map[string]bool{true: {}, false: {}}
	for _, s := range states {
		for _, yes := range []bool{true, false} {
			name := s.name + "/no"
			if yes {
				name = s.name + "/yes"
			}
			t.Run(name, func(t *testing.T) {
				h := newConsentHost(t)
				s.prepare(t, h)
				p := &consentPrompter{yes: yes, sheet: h.sheet}
				before := h.trees(t)
				res, err := Install(h.repo, h.opts, p)
				if err != nil {
					t.Fatal(err)
				}
				var changed []string
				after := h.trees(t)
				for prefix := range before {
					changed = append(changed, changedPaths(prefix, before[prefix], after[prefix])...)
				}
				wantAnnounced(t, h, p, changed)
				wantListedHappened(t, h, p, changed)
				if want := consentYesDoes[s.name]; yes && want != "" && !slices.Contains(changed, want) {
					t.Errorf("a yes did not change %s in this state", want)
				}
				for _, a := range p.asked {
					put[yes][a.id] = true
				}
				if t.Failed() {
					var plan SetupPlan
					if len(p.plans) > 0 {
						plan = p.plans[0]
					}
					t.Logf("status %q changed %q\nplan:\n%s\ndefaults %+v\nasks %q\nasked %+v\nnotes %q",
						res.Status, changed, planItems(plan), plan.Defaults, plan.AsksYou, p.asked, res.Notes)
				}
			})
		}
	}
	for _, id := range questions {
		if !put[true][id] || !put[false][id] {
			t.Errorf("no state put the question %s with both answers", id)
		}
	}
}

// TestAYesCoversWhatWasSaidOnAFirstSetup is the comparison on repositories
// setup has not set up: a new one, one whose settings file is missing, and one
// on a computer with no verified copy and a dead link of abcd's own.
func TestAYesCoversWhatWasSaidOnAFirstSetup(t *testing.T) {
	runConsentStates(t, []consentState{
		{"fresh", func(*testing.T, *consentHost) {}},
		{"settings file missing", func(t *testing.T, h *consentHost) {
			writeFixture(t, h.repo, ".gitignore", publicBlock(), 0o644)
		}},
		{"cold cache with a dead link", func(t *testing.T, h *consentHost) {
			coldCache(t)
			// --bin-dir names where the download goes, so the dead link is
			// one abcd would remove rather than the entry it takes over.
			h.opts.BinDir = filepath.Join(h.home, ".local", "bin")
			linkStranded(t, filepath.Join(h.stale, "abcd"), h.plugin)
		}},
	}, []string{DownloadQuestionID, ShellPathOfferGapID, HooksArmGapID, StatusLineOfferGapID,
		IgnoreLineGapID, lineageQuestionID, UnrecordedGapID})
}

// TestAYesCoversWhatWasSaidOnAFirstSetupElsewhere is the comparison on other
// computers: a verified copy to hand, no plugin at all, and a personal ignore
// file that covers .abcd/.
func TestAYesCoversWhatWasSaidOnAFirstSetupElsewhere(t *testing.T) {
	personal := func(t *testing.T, h *consentHost) {
		writeFixture(t, h.home, ".gitconfig",
			"[user]\n\tname = Sam Person\n\temail = sam@person.example\n[core]\n\texcludesFile = "+
				filepath.ToSlash(filepath.Join(h.home, "ignore"))+"\n", 0o644)
		writeFixture(t, h.home, "ignore", "**/.abcd/\n", 0o644)
	}
	runConsentStates(t, []consentState{
		{"warm cache with a dead link", func(t *testing.T, h *consentHost) {
			linkStranded(t, filepath.Join(h.stale, "abcd"), h.plugin)
		}},
		{"no plugin to copy from", func(t *testing.T, h *consentHost) {
			t.Setenv("ABCD_PLUGIN_ROOT", "")
		}},
		{"a personal ignore file", personal},
		{"a personal ignore file, visibility left for later", func(t *testing.T, h *consentHost) {
			personal(t, h)
			h.sheet = map[string]string{"visibility": SetupLaterValue}
		}},
	}, []string{DownloadQuestionID})
}

// TestAYesCoversWhatWasSaidWhereAPublicProjectIsSetUpAgain is the comparison on
// a repository set up as public before, which stays public.
func TestAYesCoversWhatWasSaidWhereAPublicProjectIsSetUpAgain(t *testing.T) {
	runConsentStates(t, []consentState{
		{"public with the full line", func(t *testing.T, h *consentHost) {
			h.setUp(t, "public", false)
			h.updated(t)
		}},
	}, []string{HooksArmGapID, StatusLineOfferGapID})
}

// TestAYesCoversWhatWasSaidWhereAPublicProjectIsMadePrivate is the comparison
// where the same run takes a public project private.
func TestAYesCoversWhatWasSaidWhereAPublicProjectIsMadePrivate(t *testing.T) {
	private := map[string]string{"visibility": "private"}
	runConsentStates(t, []consentState{
		{"public with the full line, made private", func(t *testing.T, h *consentHost) {
			h.setUp(t, "public", false)
			h.updated(t)
			h.opts.ValueOverrides = private
		}},
		{"public without the full line, made private", func(t *testing.T, h *consentHost) {
			writeFixture(t, h.repo, ".abcd/development/notes.md", "# Notes\n", 0o644)
			r := gittest.OpenRepo(t, h.repo)
			r.Git("add", "-f", ".abcd/development/notes.md")
			r.Git("commit", "-m", "notes")
			h.setUp(t, "public", false)
			h.updated(t)
			h.opts.ValueOverrides = private
		}},
	}, []string{IgnoreLineGapID})
}

// TestAYesCoversWhatWasSaidOnALaterSetup is the comparison on the other
// repositories set up before: a private one, one whose settings file is
// broken, and a second run.
func TestAYesCoversWhatWasSaidOnALaterSetup(t *testing.T) {
	brokenAfter := func(visibility string) func(*testing.T, *consentHost) {
		return func(t *testing.T, h *consentHost) {
			h.setUp(t, visibility, false)
			h.remove(t, filepath.Join(h.home, ".local", "bin", "abcd"))
			_ = os.Remove(filepath.Join(h.repo, ".abcd", "docs-lint.json"))
			ignore, err := os.ReadFile(filepath.Join(h.repo, ".gitignore"))
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, h.repo, ".gitignore", string(ignore)+"\n# mine\n*.tmp\n", 0o644)
			writeFixture(t, h.repo, ".abcd/config.json", "{", 0o644)
		}
	}
	runConsentStates(t, []consentState{
		{"private", func(t *testing.T, h *consentHost) {
			h.setUp(t, "private", false)
			h.remove(t, filepath.Join(h.repo, ".abcd", "docs-lint.json"))
			h.updated(t)
		}},
		{"settings file broken, private", brokenAfter("private")},
		{"a second run", func(t *testing.T, h *consentHost) { h.setUp(t, "", true) }},
	}, []string{SessionsPromptKey})
}

// TestAYesCoversWhatWasSaidWhereAPublicSettingsFileBroke is the comparison on a
// public repository whose settings file is broken.
func TestAYesCoversWhatWasSaidWhereAPublicSettingsFileBroke(t *testing.T) {
	runConsentStates(t, []consentState{
		{"settings file broken, public", func(t *testing.T, h *consentHost) {
			h.setUp(t, "public", false)
			h.remove(t, filepath.Join(h.home, ".local", "bin", "abcd"))
			writeFixture(t, h.repo, ".abcd/config.json", "{", 0o644)
		}},
	}, nil)
}
