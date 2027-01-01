//go:build darwin || linux

package srt

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestALaunchThatRunsTestsNeedsACheckThatWasToldSo: a check that was not told
// tests would run tried nothing such a launch goes through, so its wrap is
// refused.
func TestALaunchThatRunsTestsNeedsACheckThatWasToldSo(t *testing.T) {
	for _, told := range []bool{false, true} {
		y := newStandIn(t, TestedVersion)
		a := &Adapter{Home: y.home}
		if _, err := a.Check(context.Background(), runner.Admit, fence.Policy{RunsTests: told}); err != nil {
			t.Fatal(err)
		}
		q := wrapFolders(t, y)
		q.RunsTests = true
		_, err := a.Wrap(q, []string{"/usr/bin/true"}, nil)
		if !told && (err == nil || !strings.Contains(err.Error(), "was not told")) {
			t.Errorf("after a check not told of tests, the wrap says: %v", err)
		}
		if told && err != nil {
			t.Errorf("after a check told of tests: %v", err)
		}
	}
}

// TestTheProfileRefusesBothServiceLookups: the two rules on looking up a
// service, those of Launch Services and those that answer for the keychain,
// stand in every launch's profile.
func TestTheProfileRefusesBothServiceLookups(t *testing.T) {
	lines := profileFor(fence.Policy{})
	for _, rule := range []string{
		`(deny mach-lookup (global-name "com.apple.coreservices.launchservicesd") (global-name-prefix "com.apple.lsd."))`,
		`(deny mach-lookup (global-name "com.apple.SecurityServer") (global-name "com.apple.securityd.xpc"))`,
	} {
		if !slices.Contains(lines, rule) {
			t.Errorf("the profile lacks %s", rule)
		}
	}
}
