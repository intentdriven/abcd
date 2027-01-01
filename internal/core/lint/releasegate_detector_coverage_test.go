package lint_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The release's brief and surface cross-check counts a checker that never
// answered as nothing found unless the script itself compares the answers with
// the manifest (iss-2612311744393573). These tests run the committed script
// through node and read what it returns or refuses.

// coverageHarness runs the detector over args. agent() answers under the name
// its prompt asks for, unless that name is in dead (no answer) or renamed.
const coverageHarness = `import { readFileSync } from 'node:fs'
const [scriptPath, argsPath, stubPath] = process.argv.slice(2)
const body = readFileSync(scriptPath, 'utf8').replace(/^export (const meta\b)/m, '$1')
const stub = JSON.parse(readFileSync(stubPath, 'utf8'))
const AsyncFunction = (async () => {}).constructor
const logs = []
const agent = async prompt => {
  const name = /Return item="([^"]*)"/.exec(prompt)[1]
  if ((stub.dead ?? []).includes(name)) return null
  return { item: stub.renamed?.[name] ?? name, discrepancies: [] }
}
const parallel = thunks => Promise.all(thunks.map(f => f()))
const run = new AsyncFunction('args', 'agent', 'parallel', 'log', body)
const out = { logs }
try {
  out.result = await run(JSON.parse(readFileSync(argsPath, 'utf8')), agent, parallel, m => logs.push(m))
} catch (e) {
  out.error = e.message
}
process.stdout.write(JSON.stringify(out))
`

type coverageRun struct {
	Error  string   `json:"error"`
	Logs   []string `json:"logs"`
	Result *struct {
		Count    *int `json:"count"`
		Checkers *struct {
			Expected int `json:"expected"`
			Returned int `json:"returned"`
		} `json:"checkers"`
		ByClass       map[string]int `json:"byClass"`
		Discrepancies []any          `json:"discrepancies"`

		Incomplete bool     `json:"incomplete"`
		Problems   []string `json:"problems"`
		Expected   int      `json:"expected"`
		Accepted   int      `json:"accepted"`
		Answers    []struct {
			Item          string `json:"item"`
			Discrepancies []any  `json:"discrepancies"`
		} `json:"answers"`
	} `json:"result"`
}

type coverageStub struct {
	Dead    []string          `json:"dead,omitempty"`
	Renamed map[string]string `json:"renamed,omitempty"`
}

// runCoverage runs the committed detector over the committed manifest with
// the extra invocation keys beside it.
func runCoverage(t *testing.T, extra map[string]any, stub coverageStub) coverageRun {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	var args map[string]any
	if err := json.Unmarshal([]byte(readRepoFile(t, root, releaseGateManifestRel)), &args); err != nil {
		t.Fatal(err)
	}
	for k, v := range extra {
		args[k] = v
	}
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	marshal := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node",
		write("harness.mjs", []byte(coverageHarness)),
		write("detector.js", []byte(readRepoFile(t, root, releaseGateDetectorRel))),
		write("args.json", marshal(args)),
		write("stub.json", marshal(stub)))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("run the detector through node: %v\n%s", err, stderr.String())
	}
	var got coverageRun
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("the harness did not print JSON: %v\n%s", err, stdout.String())
	}
	return got
}

// checkerNames is the manifest's checker names in the script's order: brief
// docs, then surfaces.
func checkerNames(t *testing.T) []string {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	var m struct {
		BriefDocs []string                `json:"briefDocs"`
		Surfaces  []struct{ Name string } `json:"surfaces"`
	}
	if err := json.Unmarshal([]byte(readRepoFile(t, root, releaseGateManifestRel)), &m); err != nil {
		t.Fatal(err)
	}
	names := slices.Clone(m.BriefDocs)
	for _, s := range m.Surfaces {
		names = append(names, s.Name)
	}
	return names
}

func cleanAnswers(names []string) []map[string]any {
	out := []map[string]any{}
	for _, n := range names {
		out = append(out, map[string]any{"item": n, "discrepancies": []any{}})
	}
	return out
}

func requireRefusal(t *testing.T, got coverageRun, wants ...string) {
	t.Helper()
	if got.Error == "" {
		t.Fatalf("want a refusal, got result %+v and logs %v", got.Result, got.Logs)
	}
	for _, w := range wants {
		if !strings.Contains(got.Error, w) {
			t.Errorf("the refusal does not say %q: %s", w, got.Error)
		}
	}
}

func TestReleaseGateDetectorRefusesIncompleteHandResults(t *testing.T) {
	requireNode(t)
	names := checkerNames(t)
	first, second, last := names[0], names[1], names[len(names)-1]
	cases := []struct {
		name    string
		results []map[string]any
		wants   []string
	}{
		{"one missing", cleanAnswers(names[1:]), []string{"missing: " + first}},
		{"one repeated", cleanAnswers(append(slices.Clone(names), second)), []string{"repeated: " + second}},
		{"one unknown", cleanAnswers(append(slices.Clone(names), "no-such-chapter.md")), []string{`unknown: "no-such-chapter.md"`}},
		{"none at all", cleanAnswers(nil), []string{"missing: " + first, last, " 0 returned"}},
		{"every fault at once", cleanAnswers(append(slices.Clone(names[2:]), last, "x.md", "y.md")),
			[]string{"missing: " + first + ", " + second, "repeated: " + last, `unknown: "x.md", "y.md"`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireRefusal(t, runCoverage(t, map[string]any{"results": tc.results}, coverageStub{}), tc.wants...)
		})
	}
}

// A started run with a dead checker, or one answering as another expected item,
// hands back the other answers and nothing a receipt is made from.
func TestReleaseGateDetectorHandsBackAnIncompleteRun(t *testing.T) {
	requireNode(t)
	names := checkerNames(t)
	first, last := names[0], names[len(names)-1]
	cases := []struct {
		name     string
		stub     coverageStub
		problem  string
		accepted int
	}{
		{"one dead", coverageStub{Dead: []string{first}}, "no answer from: " + first, len(names) - 1},
		{"all dead", coverageStub{Dead: names}, "no answer from: " + first, 0},
		{"answered as another item", coverageStub{Renamed: map[string]string{first: last}},
			"checker for " + first + ` answered as "` + last + `"`, len(names) - 1},
		{"answered as the end of another item", coverageStub{Renamed: map[string]string{first: path.Base(names[2])}},
			"checker for " + first + ` answered as "` + path.Base(names[2]) + `"`, len(names) - 1},
		{"answered as a path ending in another item", coverageStub{Renamed: map[string]string{first: "./" + names[2]}},
			"checker for " + first + ` answered as "./` + names[2] + `"`, len(names) - 1},
		{"answered with another item's name and words after it", coverageStub{Renamed: map[string]string{first: names[2] + " (chapter)"}},
			"checker for " + first + ` answered as "` + names[2] + ` (chapter)"`, len(names) - 1},
		{"answered with another item's name and words before it", coverageStub{Renamed: map[string]string{first: "brief: " + names[2]}},
			"checker for " + first + ` answered as "brief: ` + names[2] + `"`, len(names) - 1},
		{"answered with another item's name ending a sentence", coverageStub{Renamed: map[string]string{first: "read " + names[2] + "."}},
			"checker for " + first + ` answered as "read ` + names[2] + `."`, len(names) - 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runCoverage(t, nil, tc.stub)
			r := got.Result
			if got.Error != "" || r == nil || !r.Incomplete {
				t.Fatalf("want an incomplete result, got error %q and %+v", got.Error, r)
			}
			if r.Count != nil || r.Checkers != nil || r.ByClass != nil || r.Discrepancies != nil {
				t.Errorf("an incomplete result carries a receipt's keys: %+v", r)
			}
			if r.Expected != len(names) || r.Accepted != tc.accepted || len(r.Answers) != tc.accepted {
				t.Errorf("expected %d, accepted %d, %d answers; want %d, %d, %d",
					r.Expected, r.Accepted, len(r.Answers), len(names), tc.accepted, tc.accepted)
			}
			for _, a := range r.Answers {
				if a.Item == first || a.Discrepancies == nil {
					t.Errorf("answer kept wrongly: %+v", a)
				}
			}
			if !strings.Contains(strings.Join(r.Problems, "; "), tc.problem) {
				t.Errorf("problems %v do not say %q", r.Problems, tc.problem)
			}
		})
	}
}

// A name that is no expected item is a misspelling: the answer counts under the
// name of its position, and is logged.
func TestReleaseGateDetectorAcceptsAMisspelledNameByPosition(t *testing.T) {
	requireNode(t)
	names := checkerNames(t)
	// The second ends another expected name, and the third ends in one, neither
	// from a path boundary.
	for _, answered := range []string{"no-such-chapter.md", path.Base(names[2])[3:], "no-" + names[2],
		names[2] + ".bak", "brief: " + names[0], names[0] + " (chapter)"} {
		got := runCoverage(t, nil, coverageStub{Renamed: map[string]string{names[0]: answered}})
		if got.Error != "" || got.Result == nil || got.Result.Incomplete || got.Result.Checkers == nil {
			t.Fatalf("%q: want a complete result, got error %q and %+v", answered, got.Error, got.Result)
		}
		if got.Result.Checkers.Returned != len(names) {
			t.Errorf("%q: returned %d, want %d", answered, got.Result.Checkers.Returned, len(names))
		}
		if !strings.Contains(strings.Join(got.Logs, "\n"), "accepted by its position") {
			t.Errorf("%q: the acceptance is not logged: %v", answered, got.Logs)
		}
	}
}

func TestReleaseGateDetectorReportsAFullSet(t *testing.T) {
	requireNode(t)
	names := checkerNames(t)
	n := len(names)
	for name, extra := range map[string]map[string]any{
		"started":       nil,
		"started bound": {"concurrency": 4},
		"by hand":       {"results": cleanAnswers(names)},
	} {
		t.Run(name, func(t *testing.T) {
			got := runCoverage(t, extra, coverageStub{})
			if got.Error != "" || got.Result == nil {
				t.Fatalf("a full set is refused: %s", got.Error)
			}
			if got.Result.Checkers == nil || got.Result.Checkers.Expected != n || got.Result.Checkers.Returned != n {
				t.Errorf("checkers = %+v, want %d expected and returned", got.Result.Checkers, n)
			}
			if want := fmt.Sprintf("%d checkers expected, %d returned", n, n); !slices.Contains(got.Logs, want) {
				t.Errorf("no log line %q in %v", want, got.Logs)
			}
		})
	}
}
