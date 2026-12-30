package cli

import (
	"slices"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// The fence's settings are read from the machine's file alone: no command takes
// a flag for one.
func TestNoFlagSetsTheFenceSettings(t *testing.T) {
	banned := []string{"sandbox", "sandbox-off", "sandbox-backend", "sandbox-hosts", "off", "backend", "hosts"}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, set := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
			set.VisitAll(func(f *pflag.Flag) {
				if slices.Contains(banned, f.Name) {
					t.Errorf("%s takes --%s", c.CommandPath(), f.Name)
				}
			})
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(NewRootCommand())
}
