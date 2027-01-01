package cli

// redaction_notice_test.go: a verb that writes a record through the redactor
// says that it replaced words and where to look, in the text and in the JSON,
// and never says what it replaced.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/scribe"
)

// replacedPath is a made-up home path the scanner replaces by its shape alone;
// replacedName must then appear in no output.
const (
	replacedPath = "/Users/alice/bin/prove.sh"
	replacedName = "alice"
)

// redactingCase builds a fresh checkout and returns the arguments of one call
// whose record holds replacedPath.
type redactingCase struct {
	name  string
	setup func(t *testing.T) []string
}

func redactingFile(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// replaceInFile rewrites the first old in the file at p to new.
func replaceInFile(t *testing.T, p, old, new string) {
	t.Helper()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("fixture: %s holds no %q:\n%s", p, old, raw)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(raw), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func redactingCases() []redactingCase {
	return []redactingCase{
		{"decide", func(t *testing.T) []string {
			decisionsRepo(t)
			return []string{"decide", "The proof script stays at " + replacedPath}
		}},
		{"decide --adr", func(t *testing.T) []string {
			decisionsRepo(t)
			return []string{"decide", "--adr", "The proof script stays at " + replacedPath}
		}},
		{"intent create", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			intentTestRepo(t)
			return []string{"intent", "A person runs the proof script at " + replacedPath + " before a release"}
		}},
		{"capture promote", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			repo := intentTestRepo(t)
			var got struct {
				ID   string `json:"id"`
				Path string `json:"path"`
			}
			if err := json.Unmarshal(runCLI(t, "capture", "The proof script is slow", "--severity", "minor",
				"--category", "bug", "--remedy", "cache the result", "--json"), &got); err != nil {
				t.Fatal(err)
			}
			// A record written by hand can hold what capture would have replaced.
			replaceInFile(t, filepath.Join(repo, filepath.FromSlash(got.Path)), "The proof script is slow", "The script "+replacedPath+" is slow")
			return []string{"capture", "promote", got.ID, "--grounds", "pursued: we expect the intent to settle it"}
		}},
		{"intent audit ingest", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			_, verdict := conditionedRepo(t)
			replaceInFile(t, verdict, "the stub is parked", "the stub is parked by "+replacedPath)
			return []string{"intent", "audit", "ingest", "--verdict-json", verdict}
		}},
		{"intent consistency ingest", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			repo := consistencyCLIRepo(t)
			var em consistencyEmitted
			if err := json.Unmarshal(runCLI(t, "intent", "consistency", "--json"), &em); err != nil {
				t.Fatal(err)
			}
			findings := consistencyFindingsFile(t, repo, em)
			replaceInFile(t, findings, "One says exactly one spec for life", "Run "+replacedPath+": one says exactly one spec for life")
			return []string{"intent", "consistency", "ingest", "--findings-json", findings}
		}},
		{"reflect write", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			r := reflectRepo(t)
			t.Chdir(r.Root())
			answers := writeAnswers(t, strings.Replace(fullAnswers, "from the tag tree", "from "+replacedPath, 1))
			return []string{"reflect", "write", "v0.2.0", "--answers", answers, "--proceed"}
		}},
		{"library ingest", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			repo := t.TempDir()
			gitInitAt(t, repo)
			t.Chdir(repo)
			src := redactingFile(t, "article.txt", "Rotate tokens every 24 hours.")
			pages := redactingFile(t, "pages.json",
				`[{"type":"topic","domain":"auth","slug":"tokens","body":"# Rotation\nRun `+replacedPath+` daily."}]`)
			return []string{"library", "ingest", src, "--pages-json", pages}
		}},
		{"library ask --file-back", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			repo, _ := memoryStoreFixture(t)
			src, pages := ingestOperands(t, repo)
			if out, err := runCLIErr(t, "library", "ingest", src, "--pages-json", pages); err != nil {
				t.Fatalf("seeding ingest: %v\n%s", err, out)
			}
			page := redactingFile(t, "answer.json",
				`{"type":"topic","domain":"auth","slug":"answer","body":"# Answer\nRun `+replacedPath+` daily."}`)
			return []string{"library", "ask", "what does the auth rotation page say", "--file-back", "--page-json", page}
		}},
		{"reading ingest", func(t *testing.T) []string {
			t.Setenv("HOME", t.TempDir())
			src := repoRootFromTest(t)
			repo := readingRepo(t)
			t.Chdir(repo)
			doc := parkDetectionRun(t, src, repo)
			doc["items"].([]any)[0].(map[string]any)["tension"] = "the record names " + replacedPath
			return []string{"reading", "ingest", "--reading-json", writePayloadFile(t, doc)}
		}},
		{"scribe ingest", func(t *testing.T) []string {
			_, item := scribeRepo(t)
			ground := "the constraint is real and binds " + replacedPath + " as shipped"
			disp := redactingFile(t, "dispositions.md", item+": accepted — "+ground+".\n")
			var stdout, stderr bytes.Buffer
			if code := Run([]string{"scribe", "assemble", "--run", "rdg-2609250000000001", "--dispositions", disp, "--json"},
				&stdout, &stderr); code != 0 {
				t.Fatalf("assemble exited %d: %s", code, stderr.String())
			}
			var asm scribe.AssembleResult
			if err := json.Unmarshal(stdout.Bytes(), &asm); err != nil {
				t.Fatal(err)
			}
			out := writePayloadFile(t, map[string]any{
				"_type": scribe.OutputType, "run": "rdg-2609250000000001", "context_sha256": asm.ContextSHA256,
				"dispositions": []map[string]any{{"item": item, "state": "accepted", "grounds": ground}},
			})
			return []string{"scribe", "ingest", "--scribe-json", out, "--dispositions", disp}
		}},
	}
}

func TestEveryRedactingWriterSaysItReplacedWords(t *testing.T) {
	for _, tc := range redactingCases() {
		t.Run(tc.name+"/text", func(t *testing.T) {
			out := string(runCLI(t, tc.setup(t)...))
			if !strings.Contains(out, "span(s) before writing") || !strings.Contains(out, "see where words were replaced") {
				t.Errorf("the text form does not say words were replaced, or where to look:\n%s", out)
			}
			if strings.Contains(out, replacedName) {
				t.Errorf("the text form says what was replaced:\n%s", out)
			}
		})
		t.Run(tc.name+"/json", func(t *testing.T) {
			out := runCLI(t, append(tc.setup(t), "--json")...)
			var got struct {
				Redacted int `json:"redacted"`
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatalf("not JSON: %v\n%s", err, out)
			}
			if got.Redacted == 0 {
				t.Errorf("the JSON form reports no replaced span:\n%s", out)
			}
			// A consistency ingest's rows hand the payload's own findings back to
			// the caller that sent them, so they are left out of this look.
			var said map[string]any
			if err := json.Unmarshal(out, &said); err != nil {
				t.Fatal(err)
			}
			delete(said, "rows")
			rest, err := json.Marshal(said)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(rest, []byte(replacedName)) {
				t.Errorf("the JSON form says what was replaced:\n%s", out)
			}
		})
	}
}
