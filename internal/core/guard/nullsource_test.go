package guard

import (
	"reflect"
	"strings"
	"testing"
)

// The object id of zeros only, in git's two lengths.
var (
	zeros40 = strings.Repeat("0", 40)
	zeros64 = strings.Repeat("0", 64)
)

// TestGuardReadsAZeroSourceAsAnEmptyOne pins the rule: git reads a refspec
// whose source is an object id of zeros only as it reads one with no source,
// a delete of the destination. So each line here gets, for both lengths, the
// verdict, the entry, the message and the proof targets of the same line
// with nothing before the colon: from the bundled entries alone, in a
// repository with no prover, and in one whose prover is asked.
func TestGuardReadsAZeroSourceAsAnEmptyOne(t *testing.T) {
	dir := t.TempDir()
	lines := []string{
		"git push origin {src}:x",
		"git push origin {src}:feat/x",
		"git push origin {src}:refs/heads/feat/x",
		"git push origin {src}:heads/x",
		"git push origin {src}:refs/tags/v1",
		"git push origin {src}:tags/v1",
		"git push origin +{src}:x",
		"git push origin +{src}:refs/tags/v1",
		`git push origin "{src}:x"`,
		"git push origin '{src}':x",
		`git push origin {src}":x"`,
		"git push origin main {src}:x",
		"git push origin {src}:a {src}:b",
		"git push origin {src}:a :b",
		"git -C sub push origin {src}:x",
		"git push --no-verify -q origin {src}:x",
		"git push --porcelain --atomic origin {src}:x",
		"git push -o ci.skip origin {src}:x",
		"git push --repo=origin origin {src}:x",
		"git push origin -- {src}:x",
		"git push --dry-run origin {src}:x",
		"git push --prune origin {src}:x",
		"git -c remote.origin.push={src}:x push origin",
		"sh -c 'git push origin {src}:x'",
		`git push origin {src}:"$B"`,
		"git push origin {src}:refs/heads/$B",
		"cd /tmp && git push origin {src}:x",
	}
	type reading struct {
		d     Decision
		asked []DeleteTarget
	}
	read := func(t *testing.T, line string) []reading {
		t.Helper()
		proven := &recordingProver{proof: DeleteProof{Safe: true}}
		unproven := &recordingProver{proof: DeleteProof{Failed: "it is not merged"}}
		registries := []Registry{
			Defaults(),
			deleteRegistry(t, dir, nil),
			deleteRegistry(t, dir, proven),
			deleteRegistry(t, dir, unproven),
		}
		out := make([]reading, len(registries))
		for i, r := range registries {
			d, err := r.Check(line)
			if err != nil {
				t.Fatalf("%q: %v", line, err)
			}
			out[i].d = d
		}
		out[2].asked, out[3].asked = proven.asked, unproven.asked
		return out
	}
	for _, line := range lines {
		want := read(t, strings.ReplaceAll(line, "{src}", ""))
		if want[0].d.Verdict == VerdictAllow {
			t.Fatalf("%q: the empty-source line is allowed, so the comparison says nothing", line)
		}
		for _, src := range []string{zeros40, zeros64} {
			spelled := strings.ReplaceAll(line, "{src}", src)
			for i, got := range read(t, spelled) {
				w := want[i]
				if got.d.Verdict != w.d.Verdict || got.d.EntryID != w.d.EntryID || got.d.Message != w.d.Message {
					t.Errorf("%q, registry %d: %q under %q, want %q under %q as for an empty source",
						spelled, i, got.d.Verdict, got.d.EntryID, w.d.Verdict, w.d.EntryID)
				}
				if !reflect.DeepEqual(got.asked, w.asked) {
					t.Errorf("%q, registry %d: asked %+v, want %+v", spelled, i, got.asked, w.asked)
				}
			}
		}
	}
}

// TestGuardLeavesASourceThatIsNotAllZeros pins the rule's edges: only a
// source that is exactly 40 or 64 zeros deletes. Each of these lines is
// allowed and gives the proof nothing to judge.
func TestGuardLeavesASourceThatIsNotAllZeros(t *testing.T) {
	dir := t.TempDir()
	lines := []string{
		"git push origin 9f2c41d07be35a6c80e1f4b2a7d39c559f2c41d0:refs/heads/x",
		"git push origin 9f2c000000000000000000000000000000000000:x",
		"git push origin 000000000000000000000000000000000000c41d:x",
		"git push origin HEAD:x",
		"git push origin " + zeros40[1:] + "1:x",
		"git push origin " + zeros40 + "1:x",
		"git push origin " + zeros40[1:] + ":x",
		"git push origin " + zeros40 + "0:x",
		"git push origin " + zeros64[1:] + ":x",
		"git push origin " + zeros64 + "0:x",
		"git push origin HEAD:" + zeros40,
		"git push origin main:refs/heads/" + zeros40,
		"git push origin " + zeros40,
		"git push origin " + zeros40 + ":",
		`git push origin "$(x)"` + zeros40 + ":x",
		"git fetch origin " + zeros40 + ":x",
		"git commit -m '" + zeros40 + ":x'",
		"git commit -m 'push " + zeros40 + ":x deletes x'",
	}
	for _, line := range lines {
		p := &recordingProver{proof: DeleteProof{Failed: "it is not merged"}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictAllow {
			t.Errorf("%q: %q under %q, want an allow", line, d.Verdict, d.EntryID)
		}
		if len(p.asked) != 0 {
			t.Errorf("%q: asked %+v, want nothing", line, p.asked)
		}
	}
}

// TestTheDeleteRuleTextNamesTheZeroSource pins that the rule's own words,
// the entry's and the delete lesson's, say which sources delete.
func TestTheDeleteRuleTextNamesTheZeroSource(t *testing.T) {
	d := Defaults()
	off := d
	off.Disabled = true
	for name, text := range map[string]string{
		"the entry's why":            d.Entries["git-push-delete-refspec"].Why,
		"the delete lesson":          d.DeleteLesson(),
		"the lesson under guard off": off.DeleteLesson(),
	} {
		if !strings.Contains(text, "all zeros") {
			t.Errorf("%s does not name a source of all zeros: %s", name, text)
		}
	}
}
