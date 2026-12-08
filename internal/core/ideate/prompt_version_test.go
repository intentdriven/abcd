package ideate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The protocol pin pairs the hash of what the command page tells the legs with
// the prompt_version that text was given (iss-2611211025072947), as the agent
// contract check pairs an agent prompt's body with its version
// (iss-2610111600065621). An edit to the protocol sections fails
// TestPageProtocolChangeRaisesPromptVersion until PromptVersion and the page's
// prompt_version are raised together and the new hash is pinned beside the new
// version. Pinning a new hash beside the version that already stands is the
// one move this check cannot see, so a review reads any change to these two
// lines against the version in the same diff.
const (
	pinnedProtocolVersion = "1.1.0"
	pinnedProtocolSHA256  = "58df504c911be44f14814fa09d639789b21d40e66a8f0dff77caf6121a5e05e9"
)

// protocolStart and protocolEnd bound the protocol sections: the origins the
// legs are checked against and the three legs themselves, which is what every
// leg is told. The record section after them is the payload's shape, which
// SchemaVersion guards.
const (
	protocolStart = "## Where the idea came from"
	protocolEnd   = "## Record the verdict"
)

// readPage reads the command page that states PromptVersion.
func readPage(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(PromptPage)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// protocolText cuts the protocol sections out of the page.
func protocolText(page string) (string, error) {
	page = strings.ReplaceAll(page, "\r\n", "\n")
	start := strings.Index(page, protocolStart)
	end := strings.Index(page, protocolEnd)
	if start < 0 || end < start {
		return "", fmt.Errorf("the page has no %q section before its %q section", protocolStart, protocolEnd)
	}
	return page[start:end], nil
}

// pageStatedVersion reads the prompt_version the page's payload example gives.
func pageStatedVersion(page string) (string, error) {
	m := regexp.MustCompile("(?s)```json\n(.*?)\n```").FindStringSubmatch(page)
	if m == nil {
		return "", fmt.Errorf("the page carries no JSON payload example")
	}
	var p Payload
	if err := json.NewDecoder(bytes.NewReader([]byte(m[1]))).Decode(&p); err != nil {
		return "", fmt.Errorf("the page's payload example does not decode: %w", err)
	}
	return p.PromptVersion, nil
}

// protocolDrift is the check: the page states the version the recorder
// expects, and its protocol text is the text pinned beside that version.
func protocolDrift(page, recorder, pinVersion, pinSHA string) error {
	stated, err := pageStatedVersion(page)
	if err != nil {
		return err
	}
	if stated != recorder {
		return fmt.Errorf("the page's payload example gives prompt_version %s and the recorder admits %s; "+
			"raise them together", stated, recorder)
	}
	text, err := protocolText(page)
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(text))
	got := hex.EncodeToString(sum[:])
	switch {
	case got != pinSHA && recorder == pinVersion:
		return fmt.Errorf("the page's protocol sections changed while prompt_version stands at %s; "+
			"raise PromptVersion and the page's prompt_version, then pin %s beside the new version", recorder, got)
	case recorder != pinVersion:
		return fmt.Errorf("prompt_version moved to %s but the protocol pin is still for %s; pin %s beside %s",
			recorder, pinVersion, got, recorder)
	}
	return nil
}

// TestPageProtocolChangeRaisesPromptVersion pins the page's protocol text to
// PromptVersion, and proves the check refuses each way the two can part.
func TestPageProtocolChangeRaisesPromptVersion(t *testing.T) {
	page := readPage(t)
	if err := protocolDrift(page, PromptVersion, pinnedProtocolVersion, pinnedProtocolSHA256); err != nil {
		t.Fatal(err)
	}

	// A leg's instruction edited with the version standing still.
	edited := strings.Replace(page, "### Leg 1 — Primary-source research", "### Leg 1 — Primary-source research\n\nA new rule for the researcher.", 1)
	if edited == page {
		t.Fatal("the page has no leg 1 heading to edit")
	}
	err := protocolDrift(edited, PromptVersion, pinnedProtocolVersion, pinnedProtocolSHA256)
	if err == nil || !strings.Contains(err.Error(), "stands at "+PromptVersion) {
		t.Errorf("a protocol edit at an unchanged version was not refused for it: %v", err)
	}

	// The version raised on both sides but the pin left behind.
	raised := strings.Replace(edited, `"prompt_version": "`+PromptVersion+`"`, `"prompt_version": "9.9.9"`, 1)
	err = protocolDrift(raised, "9.9.9", pinnedProtocolVersion, pinnedProtocolSHA256)
	if err == nil || !strings.Contains(err.Error(), "pin") {
		t.Errorf("a raised version with the pin left behind was not refused: %v", err)
	}

	// The page raised without the recorder.
	err = protocolDrift(raised, PromptVersion, pinnedProtocolVersion, pinnedProtocolSHA256)
	if err == nil || !strings.Contains(err.Error(), "9.9.9") {
		t.Errorf("a page at another version than the recorder was not refused: %v", err)
	}

	// An edit outside the protocol sections needs no raise.
	outside := strings.Replace(page, protocolEnd, protocolEnd+"\n\nA note on the record.", 1)
	if err := protocolDrift(outside, PromptVersion, pinnedProtocolVersion, pinnedProtocolSHA256); err != nil {
		t.Errorf("an edit outside the protocol sections was refused: %v", err)
	}
}

// TestExampleStatesThePromptVersion keeps the worked example the binary prints
// at the version the recorder admits.
func TestExampleStatesThePromptVersion(t *testing.T) {
	var p Payload
	if err := json.Unmarshal([]byte(Example), &p); err != nil {
		t.Fatal(err)
	}
	if p.PromptVersion != PromptVersion {
		t.Errorf("Example gives prompt_version %s, want %s", p.PromptVersion, PromptVersion)
	}
}

// TestRecordRefusesAnotherPromptVersionBeforeAMissingField is the case of
// 2026-11-20: a payload an older page composed lacks a field the current page
// added, and the refusal must be about the reviewers' instructions, not the
// field, or the host adds the field and records a verdict over reviews never
// given the current rules.
func TestRecordRefusesAnotherPromptVersionBeforeAMissingField(t *testing.T) {
	for _, other := range []string{"1.0.0", "9.0.0"} {
		t.Run(other, func(t *testing.T) {
			root := seedRepo(t)
			p := validPayload()
			p["prompt_version"] = other
			delete(p, "current_state")
			_, err := Record(root, "s", publicStore, encode(t, p), at)
			if err == nil {
				t.Fatalf("a verdict at prompt_version %s was accepted", other)
			}
			msg := err.Error()
			for _, want := range []string{other, PromptVersion, PromptPage, "instructions changed", "run the reviews again", "nothing was written"} {
				if !strings.Contains(msg, want) {
					t.Errorf("the refusal does not say %q: %v", want, msg)
				}
			}
			if strings.Contains(msg, "current_state") {
				t.Errorf("the refusal names the missing field before the version: %v", msg)
			}
			assertNothingWritten(t, root)
		})
	}
}

// TestCheckRefusesAnotherPromptVersion holds the dry check to the same gate.
func TestCheckRefusesAnotherPromptVersion(t *testing.T) {
	old := strings.Replace(Example, `"prompt_version": "`+PromptVersion+`"`, `"prompt_version": "1.0.0"`, 1)
	if old == Example {
		t.Fatal("Example does not state PromptVersion")
	}
	if err := Check(t.TempDir(), []byte(old)); err == nil || !strings.Contains(err.Error(), "1.0.0") {
		t.Errorf("Check did not refuse a verdict at prompt_version 1.0.0: %v", err)
	}
}

// TestRecordWritesThePromptVersion proves the recorded verdict says which
// version of the rules the run claims its reviewers followed.
func TestRecordWritesThePromptVersion(t *testing.T) {
	root := seedRepo(t)
	res, err := Record(root, "s", publicStore, encode(t, validPayload()), at)
	if err != nil {
		t.Fatal(err)
	}
	body := readFile(t, root, res.Path)
	if !strings.Contains(body, "prompt_version "+PromptVersion) {
		t.Errorf("the recorded verdict does not state prompt_version %s:\n%s", PromptVersion, body)
	}
}
