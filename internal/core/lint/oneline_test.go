package lint

import (
	"strings"
	"testing"
)

// TestConfigRefusalsStayOnOneLine: a config refusal quotes the config's own
// values (an id, a pattern), and every front door prints it, so a line break
// or an escape in a committed value never reaches the refusal raw, whether the
// load refuses it or the engine does when it compiles the pattern.
func TestConfigRefusalsStayOnOneLine(t *testing.T) {
	const forged = "\nabcd: forged line\x1b[2J"
	t.Run("the load", func(t *testing.T) {
		_, err := parseConfig([]byte(`{"roots":["docs"],"banned_tokens":[{"id":"names/x` +
			`\nabcd: forged line","pattern":"(?i)x","severity":"blocker","message":"m"}]}`))
		assertOneLine(t, err)
	})
	t.Run("a banned token's pattern", func(t *testing.T) {
		_, err := compileTokens([]BannedToken{{ID: "names/x", Pattern: "[" + forged, Severity: "blocker", Message: "m"}})
		assertOneLine(t, err)
	})
	t.Run("a banned token's allow context", func(t *testing.T) {
		_, err := compileTokens([]BannedToken{{ID: "names/x", Pattern: "x", AllowContext: []string{"[" + forged}, Severity: "blocker", Message: "m"}})
		assertOneLine(t, err)
	})
}

func assertOneLine(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("the config was accepted; want a refusal")
	}
	if strings.ContainsAny(err.Error(), "\n\r\x1b") {
		t.Errorf("the refusal carries a config value's control characters raw: %q", err.Error())
	}
}
