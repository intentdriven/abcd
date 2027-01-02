package landreview

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// folder_test.go is the folder a review by hand reads: the project with the
// change in it and the request of each role (itd-2612090324132384).

// folderSetup is a codexSetup whose base holds before, and whose branch holds
// what change then makes of it.
func folderSetup(t *testing.T, before map[string]string, change func(root string)) *codexSetup {
	t.Helper()
	return folderSetupOn(t, before, nil, change)
}

// folderSetupOn is folderSetup with base, where it is not nil, doing more to the
// base once before's files are in it.
func folderSetupOn(t *testing.T, before map[string]string, base, change func(root string)) *codexSetup {
	t.Helper()
	s := newCodexSetup(t, nil)
	gitAt(t, s.root, "checkout", "-q", "--detach", s.base)
	writeFiles(t, s.root, before)
	gitAt(t, s.root, "add", "-A", "-f")
	if base != nil {
		base(s.root)
	}
	gitAt(t, s.root, "commit", "-q", "--allow-empty", "-m", "more of the base")
	s.base = gitAt(t, s.root, "rev-parse", "HEAD")
	gitAt(t, s.root, "update-ref", "refs/remotes/origin/main", s.base)
	gitAt(t, s.root, "checkout", "-q", "-B", "feat/x")
	change(s.root)
	gitAt(t, s.root, "add", "-A", "-f")
	gitAt(t, s.root, "commit", "-q", "-m", "change")
	s.head = gitAt(t, s.root, "rev-parse", "HEAD")
	codextest.Answered(t, s.record, s.ship())
	return s
}

// folderAt asks for the folder in a new place outside every checkout.
func (s *codexSetup) folderAt(t *testing.T) (string, Result, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "review")
	res, err := Run(context.Background(), Options{Cwd: s.root, Provider: "folder", Out: dir,
		FirstByteWait: DefaultFirstByteWait})
	return dir, res, err
}

func (s *codexSetup) folder(t *testing.T) (string, Result) {
	t.Helper()
	dir, res, err := s.folderAt(t)
	if err != nil {
		t.Fatal(err)
	}
	return dir, res
}

// laid is every file below dir by its path, each held to be a plain file only
// its owner reads.
func laid(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %v, want a plain file of 0600", p, info.Mode())
		}
		rel, err := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = mustRead(t, p)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func holdsFiles(t *testing.T, got, want map[string]string) {
	t.Helper()
	for path, body := range want {
		if got[path] != body {
			t.Errorf("%s = %q, want %q", path, got[path], body)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("the folder holds %s, which it should not", path)
		}
	}
}

// resolved is path with every link in it followed, as the folder is named.
func resolved(t *testing.T, path string) string {
	t.Helper()
	out, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// pageBody is the reviewer's page in the repository, without its frontmatter.
func pageBody(t *testing.T, agent string) string {
	t.Helper()
	_, body, found := strings.Cut(mustRead(t, filepath.Join("..", "..", "..", "agents", agent+".md"))[4:], "\n---\n")
	if !found {
		t.Fatalf("%s has no frontmatter", agent)
	}
	return strings.TrimSpace(body)
}

func TestTheFolderIsTheProjectWithTheChangeInIt(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside.txt")
	s := folderSetup(t, map[string]string{
		"mod.txt":            "before\n",
		"gone.txt":           "removed by the change\n",
		"old/moved.txt":      "one\ntwo\nthree\nfour\n",
		"keep/untouched.txt": "as the base has it\n",
		"was/inside.txt":     "a folder's file\n",
		"run.sh":             "#!/bin/sh\n",
		"AGENTS.md":          "the project's rules\n",
	}, func(root string) {
		for _, gone := range []string{"gone.txt", "old/moved.txt", "was/inside.txt", "was", "old"} {
			if err := os.Remove(filepath.Join(root, filepath.FromSlash(gone))); err != nil {
				t.Fatal(err)
			}
		}
		writeFiles(t, root, map[string]string{"mod.txt": "after\n", "new/moved.txt": "one\ntwo\nthree\nfour\n",
			"added/deep.txt": "added by the change\n", "was": "now a file\n"})
		if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(root, "run.sh"), 0o700); err != nil {
			t.Fatal(err)
		}
	})
	dir, res := s.folder(t)

	holdsFiles(t, laid(t, filepath.Join(dir, "project")), map[string]string{
		".gitignore": ".abcd/.work.local/\n", "a.txt": "a\n", "AGENTS.md": "the project's rules\n",
		"mod.txt": "after\n", "new/moved.txt": "one\ntwo\nthree\nfour\n", "added/deep.txt": "added by the change\n",
		"keep/untouched.txt": "as the base has it\n", "was": "now a file\n", "link": outside, "run.sh": "#!/bin/sh\n",
	})
	top, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range top {
		names = append(names, e.Name())
	}
	if want := []string{"project", "task-code.md", "task-security.md"}; !slices.Equal(names, want) {
		t.Errorf("the folder holds %q at its top, want %q", names, want)
	}
	if len(res.Folder) != 64 || res.Path != resolved(t, dir) || res.Head != s.head || res.Base != s.base || res.Project != s.base {
		t.Errorf("result = %+v", res)
	}
	for role, c := range map[string]struct{ agent, verdicts string }{
		"code":     {"ruthless-reviewer", "`**SHIP** " + s.head + "` or `**FIX FIRST** " + s.head + "`"},
		"security": {"security-reviewer", "`**APPROVE** " + s.head + "`, `**BLOCK** " + s.head + "` or `**NEEDS-INPUT** " + s.head + "`"},
	} {
		task := mustRead(t, filepath.Join(dir, "task-"+role+".md"))
		holds(t, task, pageBody(t, c.agent), c.verdicts, "Folder read: "+res.Folder, "folder `project`", s.base, s.head,
			"DECLINED "+s.head, "THE SECTION TO FILL IN", "COMMIT MESSAGES", "-before\n+after\n",
			"rename from old/moved.txt", "What was read in file gone.txt: (deleted)")
		if strings.Contains(task, "TOUCHED FILES, TEXT AT THE HEAD ===\n=== ") || strings.Contains(task, " FILE added/deep.txt ===") {
			t.Errorf("the %s task prints the files the folder holds:\n%s", role, task)
		}
	}
	if len(codextest.Calls(s.record)) != 0 {
		t.Errorf("codex was started: %q", codextest.Calls(s.record))
	}
}

// The digest is of what the folder holds: the same change gives the same one,
// and another change another.
func TestTheFolderDigestIsOfWhatItHolds(t *testing.T) {
	s := folderSetup(t, map[string]string{"mod.txt": "before\n"}, func(root string) {
		writeFiles(t, root, map[string]string{"mod.txt": "after\n"})
	})
	_, first := s.folder(t)
	_, again := s.folder(t)
	if first.Folder == "" || first.Folder != again.Folder {
		t.Fatalf("one change gave %q and %q", first.Folder, again.Folder)
	}
	writeFiles(t, s.root, map[string]string{"mod.txt": "later\n"})
	gitAt(t, s.root, "commit", "-q", "-a", "-m", "later")
	if _, later := s.folder(t); later.Folder == first.Folder || later.Folder == "" {
		t.Errorf("another change gave %q", later.Folder)
	}
}

// folderBytes is the names and the bytes of every file below dir, as one text.
func folderBytes(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	for path, body := range laid(t, dir) {
		b.WriteString(path + "\n" + body + "\n")
	}
	return b.String()
}

// No byte of the head reaches the folder unscreened: a changed file, a large
// one, a file added under a name that holds a secret, and a link's target.
func TestTheFolderHoldsNoUnscreenedByteOfTheHead(t *testing.T) {
	secret := "sk-or-v1-" + testsecret.SyntheticHex(2701010100, 64)
	named := "sk-or-v1-" + testsecret.SyntheticHex(2701010101, 64)
	linked := "sk-or-v1-" + testsecret.SyntheticHex(2701010102, 64)
	big := numberedLines(30000)
	s := folderSetup(t, map[string]string{"mod.txt": "before\n", "big.txt": text(big), "renamed.txt": "a\nb\nc\nd\n"},
		func(root string) {
			if err := os.Remove(filepath.Join(root, "renamed.txt")); err != nil {
				t.Fatal(err)
			}
			writeFiles(t, root, map[string]string{
				"mod.txt":                 "the key is " + secret + "\n",
				"big.txt":                 text(withLine(big, 20000, "key "+secret)),
				"notes/" + named + ".txt": "plain text of a file\n",
				"to/" + named + ".txt":    "a\nb\nc\nd\ne\n",
			})
			if err := os.Symlink(linked, filepath.Join(root, "link")); err != nil {
				t.Fatal(err)
			}
		})
	dir, res := s.folder(t)
	all := folderBytes(t, dir)
	for _, value := range []string{secret, named, linked} {
		if strings.Contains(all, value) {
			t.Errorf("the folder holds a value of the head unmasked")
		}
	}
	got := laid(t, filepath.Join(dir, "project"))
	if want := len(text(big)); len(got["big.txt"]) < want/2 || !strings.Contains(got["big.txt"], big[29999]) {
		t.Errorf("the large file is not whole: %d bytes of about %d", len(got["big.txt"]), want)
	}
	if !strings.Contains(got["mod.txt"], "the key is ") {
		t.Errorf("mod.txt = %q", got["mod.txt"])
	}
	// The files under a name that holds a secret, and the file one of them
	// was renamed from, are not there at all.
	for path := range got {
		if strings.HasPrefix(path, "notes/") || strings.HasPrefix(path, "to/") || path == "renamed.txt" {
			t.Errorf("the folder holds %s", path)
		}
	}
	if len(res.LeftOut) != 2 || res.Redacted < 3 {
		t.Errorf("left out %q, redacted %d", res.LeftOut, res.Redacted)
	}
	task := mustRead(t, filepath.Join(dir, "task-code.md"))
	holds(t, task, "LEFT OUT OF THE PROJECT FOLDER", "MASKED IN THE PROJECT FOLDER", "mod.txt 1\n", "big.txt 1\n")
	for _, left := range res.LeftOut {
		holds(t, task, left)
	}
}

// A value one file's scan reports, standing in another file whose own scan does
// not know it, refuses the folder: nothing is written.
func TestTheFolderSeeksEveryReportedValueInEveryFile(t *testing.T) {
	value := "pw-" + testsecret.Synthetic(2701010103, 24)
	lines := numberedLines(200)
	opens := withLine(lines, 1, value)
	holder := withLine(lines, 151, "it says "+value+" here")
	s := folderSetup(t, map[string]string{"opens.txt": text(opens), "holder.txt": text(holder)}, func(root string) {
		writeFiles(t, root, map[string]string{"opens.txt": text(withLine(opens, 101, "changed")),
			"holder.txt": text(withLine(holder, 21, "changed too"))})
	})
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return standingAugmenter{value} }))
	dir, _, err := s.folderAt(t)
	r := codexRefused(t, err)
	if r.Code != 1 || !r.Home {
		t.Errorf("refusal = %d home=%v %q", r.Code, r.Home, r.Msg)
	}
	holds(t, r.Msg, "still stands", "nothing was sent")
	if strings.Contains(r.Msg, value) {
		t.Error("the refusal quotes the value")
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder was left: %v", err)
	}
}

func TestTheFolderRefusals(t *testing.T) {
	key := "-----BEGIN " + "PRIVATE KEY-----\n" + testsecret.Synthetic(2701010104, 64) + "\n"
	other := func(t *testing.T) string {
		root := t.TempDir()
		gitAt(t, root, "init", "-q")
		return root
	}
	for name, c := range map[string]struct {
		o     func(t *testing.T, s *codexSetup, o *Options)
		after string
		code  int
		want  []string
	}{
		"no folder named": {o: func(_ *testing.T, _ *codexSetup, o *Options) { o.Out = "" }, want: []string{"--out"}},
		"inside the checkout": {o: func(_ *testing.T, s *codexSetup, o *Options) { o.Out = filepath.Join(s.root, "review") },
			want: []string{"outside every checkout"}},
		"inside the local tier": {o: func(t *testing.T, s *codexSetup, o *Options) {
			tier := filepath.Join(s.root, ".abcd", ".work.local", "scratch")
			if err := os.MkdirAll(tier, 0o700); err != nil {
				t.Fatal(err)
			}
			o.Out = filepath.Join(tier, "review")
		}, want: []string{"outside every checkout"}},
		"inside another repository": {o: func(t *testing.T, _ *codexSetup, o *Options) { o.Out = filepath.Join(other(t), "review") },
			want: []string{"outside every checkout"}},
		"a link into a checkout": {o: func(t *testing.T, s *codexSetup, o *Options) {
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(s.root, link); err != nil {
				t.Fatal(err)
			}
			o.Out = filepath.Join(link, "review")
		}, want: []string{"outside every checkout"}},
		"a folder already there": {o: func(t *testing.T, _ *codexSetup, o *Options) { o.Out = t.TempDir() },
			want: []string{"already exists"}},
		"no parent": {o: func(t *testing.T, _ *codexSetup, o *Options) { o.Out = filepath.Join(t.TempDir(), "a", "review") },
			want: []string{"cannot be made"}},
		"a role":    {o: func(_ *testing.T, _ *codexSetup, o *Options) { o.Role = RoleSecurity }, want: []string{"--role"}},
		"an effort": {o: func(_ *testing.T, _ *codexSetup, o *Options) { o.Effort = "high" }, want: []string{"--effort"}},
		"a model":   {o: func(_ *testing.T, _ *codexSetup, o *Options) { o.Model = "x" }, want: []string{"--model"}},
		"a provider block of the name": {o: func(t *testing.T, s *codexSetup, _ *Options) {
			s.configure(t, []string{codexRemote}, `,"oracle":{"api":{"folder":{"api":"vertex","base_url":`+
				`"https://example.com/v1/projects/p/locations/global","key":"k","models":["gemini-2.5-flash"]}}}`)
		}, want: []string{"provider block is named folder"}},
		"a private key":  {after: key, code: 1, want: []string{"private key"}},
		"a private name": {after: "zorbelfex\n", o: func(t *testing.T, s *codexSetup, _ *Options) { privateNames(t, s.root) }, code: 1, want: []string{"private names"}},
		"a binary file":  {after: binary, code: 1, want: []string{"binary"}},
	} {
		t.Run(name, func(t *testing.T) {
			after := c.after
			if after == "" {
				after = "the change's line\n"
			}
			s := newCodexSetup(t, map[string]string{"b.txt": after})
			o := Options{Cwd: s.root, Provider: "folder", Out: filepath.Join(t.TempDir(), "review"),
				FirstByteWait: DefaultFirstByteWait}
			if c.o != nil {
				c.o(t, s, &o)
			}
			before, beforeErr := os.ReadDir(o.Out)
			_, err := Run(context.Background(), o)
			r := codexRefused(t, err)
			code := c.code
			if code == 0 {
				code = 2
			}
			if r.Code != code {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
			holds(t, r.Msg, c.want[len(c.want)-1])
			if o.Out == "" {
				return
			}
			now, nowErr := os.ReadDir(o.Out)
			if os.IsNotExist(beforeErr) != os.IsNotExist(nowErr) || len(now) != len(before) {
				t.Errorf("something was written at %s", o.Out)
			}
		})
	}
}

// land review codex --project reads the folder the folder command writes, under
// the same request, and its return names the folder's digest.
func TestCodexReadsTheSameFolderUnderTheSameRequest(t *testing.T) {
	for role, c := range map[string]struct{ passing, other string }{
		RoleCode:     {"SHIP", "APPROVE"},
		RoleSecurity: {"APPROVE", "SHIP"},
	} {
		t.Run(role, func(t *testing.T) {
			s := folderSetup(t, map[string]string{"gone.txt": "g\n"}, func(root string) {
				if err := os.Remove(filepath.Join(root, "gone.txt")); err != nil {
					t.Fatal(err)
				}
				writeFiles(t, root, map[string]string{"b.txt": "the change's line\n"})
			})
			answer := func(word string) string {
				return "No finding.\n\n### Files read\nb.txt: holds the line the change adds\n\n### Verdict\n\n**" +
					word + "** " + s.head + "\n"
			}
			dir, made := s.folder(t)
			seen := s.keepWork(t)
			codextest.Answered(t, s.record, answer(c.passing))
			res, err := s.run(Options{Project: true, Role: role})
			if err != nil {
				t.Fatal(err)
			}
			if res.Folder != made.Folder || res.Verdict != c.passing {
				t.Errorf("result = folder %q verdict %q, want %q %q", res.Folder, res.Verdict, made.Folder, c.passing)
			}
			holdsFiles(t, laid(t, filepath.Join(seen, "project")), laid(t, filepath.Join(dir, "project")))
			asked := markerToken.ReplaceAllString(codextest.Recorded(s.record, "stdin"), "TOKEN")
			task := markerToken.ReplaceAllString(mustRead(t, filepath.Join(dir, "task-"+role+".md")), "TOKEN")
			if asked != task {
				t.Errorf("codex was asked\n%s\nand the task file reads\n%s", asked, task)
			}
			header := mustRead(t, res.Path)
			holds(t, header, "Folder read: "+made.Folder+"\n", "with the change in it", s.base)
			if strings.Contains(header, "before the change, at commit") {
				t.Errorf("the return says the folder is the project before the change:\n%s", header)
			}
			holds(t, s.ledger(), `"project":"`+s.base+`"`, "could read the project at commit "+s.base)

			// The other page's words are no verdict of this role.
			codextest.Answered(t, s.record, answer(c.other))
			_, err = s.run(Options{Project: true, Role: role})
			if r := codexRefused(t, err); r.Code != 1 || !strings.Contains(r.Msg, "**"+c.passing+"** <head>") {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
		})
	}
}

// A file that was binary before the change is whole in the folder as the head
// has it, and the run goes on.
func TestAFileThatWasBinaryBeforeIsWholeInTheFolder(t *testing.T) {
	s := folderSetup(t, map[string]string{"data.bin": "a\x00b\n"}, func(root string) {
		writeFiles(t, root, map[string]string{"data.bin": "the new text\n", "b.txt": "the change's line\n"})
	})
	dir, res := s.folder(t)
	if got := laid(t, filepath.Join(dir, "project"))["data.bin"]; got != "the new text\n" || len(res.LeftOut) != 0 {
		t.Errorf("data.bin = %q, left out %q", got, res.LeftOut)
	}
	if _, err := s.run(Options{Project: true}); err != nil {
		t.Errorf("codex: %v", err)
	}
}

// A submodule of the base is not in the folder, and the run goes on.
func TestASubmoduleOfTheBaseIsNotInTheFolder(t *testing.T) {
	s := newCodexSetup(t, nil)
	s.rebase(t, func() { submoduleAt(t, s.root, "vendor/other") })
	dir, _ := s.folder(t)
	holdsFiles(t, laid(t, filepath.Join(dir, "project")),
		map[string]string{".gitignore": ".abcd/.work.local/\n", "a.txt": "a\n", "b.txt": "the change's line\n"})
	if _, err := os.Lstat(filepath.Join(dir, "project", "vendor")); !os.IsNotExist(err) {
		t.Errorf("the folder holds the submodule's folder: %v", err)
	}
	if _, err := s.run(Options{Project: true}); err != nil {
		t.Errorf("codex: %v", err)
	}
}

// A write that fails once the folder is made leaves nothing of it.
func TestAFolderThatCannotBeLaidIsRemoved(t *testing.T) {
	s := newCodexSetup(t, nil)
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(resolved(t, t.TempDir()), "review")
	bin, reached := t.TempDir(), filepath.Join(t.TempDir(), "reached")
	// git gives no file once the folder to lay them in is there.
	script := "#!/bin/sh\nfor a in \"$@\"; do if [ \"$a\" = --batch ] && [ -d '" + dir + "/project' ]; then echo > '" +
		reached + "'; exit 1; fi; done\nexec '" + git + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err = Run(context.Background(), Options{Cwd: s.root, Provider: "folder", Out: dir, FirstByteWait: DefaultFirstByteWait})
	r := codexRefused(t, err)
	if r.Code != 1 {
		t.Errorf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "was not kept")
	if _, err := os.Lstat(reached); err != nil {
		t.Errorf("the folder was never laid: %v", err)
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder was left: %v", err)
	}
}

// The digest is of the base's files too: one change over two bases that differ
// in a file it leaves alone gives two digests.
func TestTheFolderDigestTellsTheBasesFilesApart(t *testing.T) {
	digest := func(untouched string) string {
		s := folderSetup(t, map[string]string{"mod.txt": "before\n", "untouched.txt": untouched}, func(root string) {
			writeFiles(t, root, map[string]string{"mod.txt": "after\n"})
		})
		_, res := s.folder(t)
		return res.Folder
	}
	first, same, other := digest("one way\n"), digest("one way\n"), digest("another way\n")
	if first == "" || first != same || first == other {
		t.Errorf("digests = %q and %q over the same base, %q over another", first, same, other)
	}
}
