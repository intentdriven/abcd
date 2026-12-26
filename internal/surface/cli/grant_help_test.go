package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// grantCommands is every command whose help states one of the two grants of
// facilitator.mode auto: the embargo verbs and `guard settings`.
func grantCommands(t *testing.T) []*cobra.Command {
	t.Helper()
	root := NewRootCommand()
	var out []*cobra.Command
	for _, path := range [][]string{{"embargo"}, {"guard", "settings"}} {
		cmd, _, err := root.Find(path)
		if err != nil {
			t.Fatal(err)
		}
		out = append(append(out, cmd), cmd.Commands()...)
	}
	return out
}

// TestGrantHelpTextsNameNoRepository (dcn-2612251508296335): the help ships to
// every repository abcd manages, so no help stating a grant names one.
func TestGrantHelpTextsNameNoRepository(t *testing.T) {
	for _, cmd := range grantCommands(t) {
		text := cmd.Short + "\n" + cmd.Long
		for _, name := range []string{"intentdriven", "abcd's repository", "the abcd repository", "abcd's own repository"} {
			if strings.Contains(text, name) {
				t.Errorf("%s: the help names a repository: %q", cmd.CommandPath(), name)
			}
		}
	}
}

// TestGuardSettingsHelpLimitsTheGitHubSettingsException (ADR-44, the
// amendment of 2026-12-25): the help that states the exception states its
// limits.
func TestGuardSettingsHelpLimitsTheGitHubSettingsException(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"guard", "settings"})
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(cmd.Long), " ")
	for _, want := range []string{
		"grant's own steps in full first", "own settings only", "never an organisation's or an account's",
		"a change whose direction is unclear",
		"hinder the owner in anything, hold up a landing or a security repair, stop a scan or a vulnerability report", "takes access from someone", "counts as loosening",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("guard settings help does not say %q", want)
		}
	}
}

// TestEmbargoHelpLeavesPublishingToTheModeItIs: no help text may keep
// publishing for the person while the technical facilitator is on auto; under
// any other mode it is theirs.
func TestEmbargoHelpLeavesPublishingToTheModeItIs(t *testing.T) {
	for _, cmd := range grantCommands(t) {
		text := strings.Join(strings.Fields(cmd.Long), " ")
		if strings.Contains(text, "Publishing stays yours") {
			t.Errorf("%s: publishing is said to stay yours in either mode", cmd.CommandPath())
		}
		if cmd.Name() == "fixed" && !strings.Contains(text, "while the technical facilitator is not on auto, publishing stays yours") {
			t.Errorf("%s: the help does not say whose publishing is, and when", cmd.CommandPath())
		}
	}
}

// TestApproveShortHelpLeavesRoomForTheGrant: the short help of the two
// approve flags does not send a session to ask for a yes that auto grants.
func TestApproveShortHelpLeavesRoomForTheGrant(t *testing.T) {
	for _, key := range []string{"abcd embargo close --approve", "abcd embargo publish --approve"} {
		phrase := personFlagPhrases[key]
		if strings.Contains(phrase, "only on the person's yes") || !strings.Contains(phrase, "bar what auto grants") {
			t.Errorf("%s: %q does not leave room for what auto grants", key, phrase)
		}
	}
}
