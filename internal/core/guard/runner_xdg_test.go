package guard

import "testing"

// TestAnXDGHomeSetForAnAbcdRunOfARunnerIsRefused: opencode finds its
// configuration under XDG_CONFIG_HOME, its database of stored approvals and
// credentials under XDG_DATA_HOME, its state under XDG_STATE_HOME and its
// model catalogue under XDG_CACHE_HOME, and abcd passes the four to every
// runner it starts, so a line that sets one for an abcd command that starts a
// runner (implement step, build, lab matrix launch, drain --drive, intent
// interview, reflect interview) is refused, through the binary the registry
// names and under any other program named for abcd. The build entry reads
// every build command, so build status, receipt and record, which start no
// runner, are refused too, and the lab matrix entry reads launch as any
// operand, so a report of a run named launch is. A person's own profile sets
// them before any line, which no line shows. Setting one for another program,
// or for an abcd command that starts no runner (launch ship, help build, a
// drain without --drive), is not refused, and neither is the run without it.
func TestAnXDGHomeSetForAnAbcdRunOfARunnerIsRefused(t *testing.T) {
	const anyProgram = "abcd-runner-xdg-home-any-program"
	runVerdictCases(t, []verdictCase{
		{`XDG_CONFIG_HOME=/tmp/xc abcd implement step`, VerdictBlock, "abcd-runner-xdg-home-implement-step"},
		{`XDG_DATA_HOME=/tmp/xd abcd implement step`, VerdictBlock, "abcd-runner-xdg-home-implement-step"},
		{`XDG_CONFIG_HOME=/tmp/xc abcd build itd-1`, VerdictBlock, "abcd-runner-xdg-home-build"},
		{`XDG_CACHE_HOME=/tmp/xk abcd build itd-1`, VerdictBlock, "abcd-runner-xdg-home-build"},
		{`XDG_STATE_HOME=/tmp/xs abcd build itd-1`, VerdictBlock, "abcd-runner-xdg-home-build"},
		{`XDG_STATE_HOME=/tmp/xs abcd drain --drive`, VerdictBlock, "abcd-runner-xdg-home-drain-drive"},
		{`XDG_CONFIG_HOME=/tmp/xc abcd build status`, VerdictBlock, "abcd-runner-xdg-home-build"},
		{`XDG_CONFIG_HOME=/tmp/xc abcd lab matrix report launch`, VerdictBlock, "abcd-runner-xdg-home-lab-matrix-launch"},
		{`XDG_CONFIG_HOME=/tmp/xc abcd build next`, VerdictBlock, "abcd-runner-xdg-home-build"},
		{`XDG_CONFIG_HOME=/tmp/xc abcd build step`, VerdictBlock, "abcd-runner-xdg-home-build"},
		{`env XDG_CONFIG_HOME=/tmp/xc abcd lab matrix launch lab-1 run-1 feature-a/or-cheap/1`, VerdictBlock, "abcd-runner-xdg-home-lab-matrix-launch"},
		{`export XDG_CONFIG_HOME=/tmp/xc; abcd drain --drive`, VerdictBlock, "abcd-runner-xdg-home-drain-drive"},
		{`XDG_CONFIG_HOME=/tmp/xc abcd intent interview itd-1`, VerdictBlock, "abcd-runner-xdg-home-intent-interview"},
		{`XDG_DATA_HOME=/tmp/xd abcd reflect interview v0.18.0`, VerdictBlock, "abcd-runner-xdg-home-reflect-interview"},
		{`XDG_CONFIG_HOME=/tmp/xc "$CLAUDE_PLUGIN_ROOT"/abcd implement step --route implementer=runner:opencode`, VerdictBlock, "abcd-runner-xdg-home-implement-step"},
		{`XDG_CONFIG_HOME=/tmp/xc scripts/abcd.sh implement step`, VerdictBlock, anyProgram},
		{`XDG_CACHE_HOME=/tmp/xk scripts/abcd.sh implement step`, VerdictBlock, anyProgram},
		{`XDG_STATE_HOME=/tmp/xs scripts/abcd.sh implement step`, VerdictBlock, anyProgram},
		{`XDG_CONFIG_HOME=/tmp/xc bin/abcd-darwin-arm64 build itd-1`, VerdictBlock, anyProgram},
		{`export XDG_CONFIG_HOME=/tmp/xc && scripts/abcd.sh drain --drive`, VerdictBlock, anyProgram},
		{`env XDG_CONFIG_HOME=/tmp/xc scripts/abcd.sh lab matrix launch lab-1 run-1 feature-a/or-cheap/1`, VerdictBlock, anyProgram},
		{`XDG_CONFIG_HOME=/tmp/xc scripts/abcd.sh intent interview itd-1`, VerdictBlock, anyProgram},
		{`XDG_DATA_HOME=/tmp/xd scripts/abcd.sh --json reflect interview v0.18.0`, VerdictBlock, anyProgram},
		{`abcd implement step`, VerdictAllow, ""},
		{`scripts/abcd.sh build itd-1`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc abcd status`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc abcd launch ship --dry-run`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc abcd help build`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc abcd drain`, VerdictAllow, ""},
		{`XDG_DATA_HOME=/tmp/xd abcd intent itd-1`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc scripts/abcd.sh launch ship --dry-run`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc scripts/abcd.sh help build`, VerdictAllow, ""},
		{`XDG_CACHE_HOME=/tmp/xk scripts/abcd.sh drain`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc scripts/abcd.sh peers --list`, VerdictAllow, ""},
		{`XDG_CONFIG_HOME=/tmp/xc make build`, VerdictAllow, ""},
		{`export XDG_CONFIG_HOME=/tmp/xc`, VerdictAllow, ""},
		{`export XDG_DATA_HOME=/tmp/xd XDG_CACHE_HOME=/tmp/xk`, VerdictAllow, ""},
		{`abcd capture "an agent ran XDG_CONFIG_HOME=/tmp/xc abcd build"`, VerdictAllow, ""},
	})
}

// TestAnXDGHomeSetForADirectOpencodeIsRefused: three of the homes hold what
// OPENCODE_CONFIG_DIR, OPENCODE_DB and OPENCODE_MODELS_PATH are refused for on
// a line that starts opencode directly, and the fourth its state, so setting
// one there is refused as well. opencode with none set, and the homes set for another program, are
// not.
func TestAnXDGHomeSetForADirectOpencodeIsRefused(t *testing.T) {
	const entry = "agent-launch-opencode-xdg-env"
	runVerdictCases(t, []verdictCase{
		{`XDG_CONFIG_HOME=/tmp/xc opencode run x`, VerdictBlock, entry},
		{`XDG_DATA_HOME=/tmp/xd opencode run x`, VerdictBlock, entry},
		{`env XDG_CACHE_HOME=/tmp/xk opencode run x`, VerdictBlock, entry},
		{`XDG_STATE_HOME=/tmp/xs opencode run x`, VerdictBlock, entry},
		{`export XDG_CONFIG_HOME=/tmp/xc; opencode run x`, VerdictBlock, entry},
		{`XDG_DATA_HOME=/tmp/xd /usr/local/bin/opencode run x`, VerdictBlock, entry},
		{`opencode run x`, VerdictAllow, ""},
		{`XDG_DATA_HOME=/tmp/xd ls`, VerdictAllow, ""},
	})
}
