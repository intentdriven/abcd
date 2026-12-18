package experiment

import (
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// A model's levels are the ones its route takes on its runner, least first: an
// OpenRouter model the efforts, a Claude model the efforts to its top, and a
// route abcd knows no control for none.
func TestAModelsLevelsAreThoseItsRouteTakes(t *testing.T) {
	_, h := pricedMachine(t)
	for _, c := range []struct {
		name string
		m    ModelAnswer
		want []string
	}{
		{"openrouter", ModelAnswer{Runner: "opencode", Model: "openrouter/vendor/model"}, []string{"low", "medium", "high", "xhigh", "max"}},
		{"claude", ModelAnswer{Runner: "claude", Model: "anthropic/claude-opus-5-5"}, []string{"low", "medium", "high", "xhigh", "max"}},
		{"no control", ModelAnswer{Runner: "opencode", Model: "nowhere/none"}, nil},
		{"no runner", ModelAnswer{Model: "openrouter/vendor/model"}, nil},
	} {
		if got := h.Levels(c.m); !slices.Equal(got, c.want) {
			t.Errorf("%s: the levels are %v, want %v", c.name, got, c.want)
		}
	}
}

// Each model starts on the level its role asks (the reviewer high, a builder
// medium) where its route takes it; a model with a switch alone starts on; one
// that lacks that level starts on the nearest; one with none starts on none.
func TestAModelStartsOnTheLevelItsRoleAsksOrTheNearest(t *testing.T) {
	efforts := []string{"low", "medium", "high", "xhigh", "max"}
	for _, c := range []struct {
		name   string
		levels []string
		role   matrix.Role
		want   string
	}{
		{"reviewer", efforts, matrix.RoleReviewer, "high"},
		{"builder", efforts, matrix.RoleBuilder, "medium"},
		{"switch only", []string{"off", "on"}, matrix.RoleBuilder, "on"},
		{"switch only reviewer", []string{"off", "on"}, matrix.RoleReviewer, "on"},
		{"nearest", []string{"low", "max"}, matrix.RoleBuilder, "low"},
		{"nearest above", []string{"xhigh", "max"}, matrix.RoleReviewer, "xhigh"},
		{"off alone", []string{"off"}, matrix.RoleBuilder, "off"},
		{"none", nil, matrix.RoleBuilder, ""},
	} {
		if got := StartLevel(c.levels, c.role); got != c.want {
			t.Errorf("%s: starts on %q, want %q", c.name, got, c.want)
		}
	}
}
