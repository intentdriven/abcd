package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// loadReader, loadSelf, loadArgsReader and the clock are the verb's seams onto
// the real machine; tests swap them so no test depends on the machine's actual
// load, and no wait sleeps.
var (
	loadReader     = machineload.Read
	loadSelf       = func() machineload.Self { return machineload.Self{} }
	loadArgsReader = machineload.ReadArgs
	loadNow        = time.Now
	loadSleep      = time.Sleep
	// loadJitter is the waiter's settle jitter; nil is the core's random one.
	loadJitter func() time.Duration
	// loadMark is the command form's mark; nil is the core's /bin/sleep.
	loadMark func() (func(), error)
	// loadReadHead reads a checkout's HEAD for a whole run's marker; nil is
	// the core's git read under its own bound.
	loadReadHead func(dir string) (string, error)
	// loadReadTree reads a preflight's checkout's HEAD and first differing
	// path at each look; nil is the core's isolated git read.
	loadReadTree func(dir string) (implement.TreeState, error)
	// loadRenew renews the caller's own reservations half through their
	// lease, run every loadRenewEvery while the waiter waits and while its
	// command runs; loadRenewRound, when set, is called after each round has
	// been said.
	loadRenew      = func(root string) ([]claim.Renewal, error) { return claim.RenewDue(root, claim.Options{}) }
	loadRenewEvery = 5 * time.Minute
	loadRenewRound func()
	// loadQuietEvery is how often a command hold's holder looks at its own
	// tree while its command runs (implement.HoldWatch).
	loadQuietEvery = implement.HoldWatchEvery
	// loadRenewRuns renews the due reservations of the runs the waiter's
	// checkout serves (loop.RenewRuns), in each round beside loadRenew.
	loadRenewRuns = func(root string) []loop.RunRenewal { return loop.RenewRuns(root, time.Now()) }
	// loadRenewStopWait bounds how long the waiter, its command exited, waits
	// for a renewal round in flight to finish and be said
	// (dcn-2610300422481486): a few seconds, enough for a round whose push has
	// returned to write the run record and say it, and far inside the plain
	// form's settle hold (implement.WaitSettle). A waiter that lingered on a
	// slow push, its only children git and gh, would read as queued, sort
	// ahead of every later waiter and hold every other gate on the machine
	// shut. A renewal pushed past the bound goes unsaid, and the next round,
	// any waiter's or step's, reads the fresh tip.
	loadRenewStopWait = 5 * time.Second
	// loadGoFlags reads the effective GOFLAGS a narrow command would run under, and
	// loadReexec replaces this process, keeping its pid and start time, with argv.
	loadGoFlags = effectiveGoFlags
	loadReexec  = func(argv []string) error {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		return syscall.Exec(exe, argv, os.Environ())
	}
)

// effectiveGoFlags is go's own answer to what GOFLAGS is for the command cmd, from
// the environment, GOENV's file or `go env -w` alike, from the same directory, a
// -C's included, asked of the program the command itself would start (gatedProgram).
func effectiveGoFlags(cmd []string) (string, error) {
	var prefix []string
	for i, a := range cmd[1:] {
		if a == "test" {
			prefix = append(prefix, leadingChdir(cmd[i+2:])...)
			break
		}
		prefix = append(prefix, a)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	bin, err := gatedProgram(cmd[0])
	if err != nil {
		return "", err
	}
	raw, err := exec.CommandContext(ctx, bin, append(prefix, "env", "GOFLAGS")...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

// leadingChdir is go test's own -C where it leads args, in either spelling.
func leadingChdir(args []string) []string {
	switch {
	case len(args) > 1 && args[0] == "-C":
		return args[:2]
	case len(args) > 0 && strings.HasPrefix(args[0], "-C="):
		return args[:1]
	}
	return nil
}

// narrowRefused says why a narrow command cannot be honoured under what it would
// run with, "" when it can: only an empty GOFLAGS is known to be harmless, since it
// can carry -race, -p or anything else into a run every reader of the table counts
// as narrow.
func narrowRefused(command []string) string {
	flags, err := loadGoFlags(command)
	if err != nil {
		return "go env GOFLAGS could not be read (" + termsafe.Sanitize(err.Error()) + ")"
	}
	if flags != "" {
		return "the effective GOFLAGS is " + strconv.Quote(termsafe.Sanitize(flags))
	}
	return ""
}

// fallBackToWhole makes a waiter that cannot honour its mark a whole run. The argv
// is what every reader of the table judges, so it is the argv that changes: the
// process replaces itself without the mark, keeping its pid and its start, so its
// place in the queue. Only a failure returns.
func fallBackToWhole(w io.Writer, why string) error {
	fmt.Fprintf(w, "abcd implement load --wait: %s, so this waits as a whole run, without %s\n", why, machineload.NarrowMark)
	err := loadReexec(withoutNarrow(os.Args))
	return &exitError{Code: 2, Msg: fmt.Sprintf("abcd implement load --wait: could not take %s off this waiter (%v); nothing ran, so run it again without it", machineload.NarrowMark, err)}
}

// narrowSequenceToken is the shape of a --narrow-sequence token: random hex one
// caller draws for its own sequence of runs, so no unrelated caller shares it.
var narrowSequenceToken = regexp.MustCompile(`^[0-9a-f]{16,64}$`)

// narrowSequenceFlag is the flag that goes only with the mark.
const narrowSequenceFlag = "--narrow-sequence"

// withoutNarrow is args without the mark, which only counts before `--`, and
// without --narrow-sequence, which goes only with the mark: a whole run takes
// no sequence, and the command refuses one without --narrow. An asking
// waiter's request id goes too, so the run that asks again writes a request of
// its own.
func withoutNarrow(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return append(out, args[i:]...)
		case a == machineload.NarrowMark, strings.HasPrefix(a, machineload.NarrowMark+"="),
			strings.HasPrefix(a, narrowSequenceFlag+"="), strings.HasPrefix(a, machineload.AskIDFlag+"="):
		case a == narrowSequenceFlag:
			i++ // its value is the next word
		default:
			out = append(out, a)
		}
	}
	return out
}

// askingArgv is args with --wait or --race-gate, before any `--`, replaced by
// the asking spelling of the same gate (machineload.AskFlag) and the id of the
// request about to be written (machineload.AskIDFlag).
func askingArgv(args []string, race bool, id string) []string {
	as := machineload.AskWait
	if race {
		as = machineload.AskRace
	}
	asks := []string{machineload.AskFlag + "=" + as, machineload.AskIDFlag + "=" + id}
	out := make([]string, 0, len(args)+len(asks))
	for i, a := range args {
		if a == "--" {
			return append(append(out, asks...), args[i:]...)
		}
		switch name, _, _ := strings.Cut(a, "="); name {
		case "--wait", "--race-gate", machineload.AskFlag, machineload.AskIDFlag:
		default:
			out = append(out, a)
		}
	}
	return append(out, asks...)
}

// newImplementLoadCommand builds `implement load`, the load check that runs once
// at the start of `make preflight` and of the eval harness
// (itd-2609231434459890). It formats implement.CheckLoad's result and holds no
// logic of its own. Given a site alone it exits 0 on every status and only
// warns; with neither the wait nor the race gate, a missing or unknown site, a
// timeout, the narrow mark or a command after `--` is refused.
func newImplementLoadCommand(asJSON *bool) *cobra.Command {
	var site string
	var wait, race, narrowMark bool
	var narrowSequence string
	var preflightState string
	var timeout time.Duration
	var gateDir, asking, askID string
	var askerPID int
	var forRace bool
	cmd := &cobra.Command{
		Use: "load --site preflight|eval-harness | --wait [--narrow | --before-the-wall <target>] [--unprotected] [--timeout <duration>] [-- <command>...] | --race-gate [--timeout <duration>] | --gate <dir>",
		Long: "Read the machine's load averages and process table once and warn when a program\n" +
			"outside the running work has used nearly all the CPU it could get for longer than\n" +
			"the stray limit, or when the one-minute load average is above the extreme limit.\n" +
			"What a program could get is its fair share: the online cores divided by the\n" +
			"one-minute load, and never more than one core. A lifetime CPU share of at least 0.9\n" +
			"of it makes a stray, so forty busy loops on 16 cores, each at 0.4 of a core, are all\n" +
			"strays, as one loop at a full core of an idle machine is. Your programs and other\n" +
			"accounts' are judged alike. `make preflight` runs it first, and the eval harness runs\n" +
			"it once at its start; it never runs once per test package. Without --wait or\n" +
			"--race-gate it never waits and never stops anything, and it exits 0 on every status: ok, warning, skipped\n" +
			"(in CI, where the line says why) and unchecked (a platform other than macOS and\n" +
			"Linux, or a read that failed).\n\n" +
			"Your own strays are named with their pid, process group, age and CPU share, with\n" +
			"commands to stop them that re-check each target first and never match by pattern;\n" +
			"names the private banned-names layer matches are masked. Other accounts' strays\n" +
			"appear only as a count and a total CPU share. The check's own parent chain is never\n" +
			"a stray. Inside an autonomous run (a run state with a joined session) a warning is\n" +
			"also written to the run log as a `load` event.\n\n" +
			"The limits are per machine, in `" + abcdhome.Display("load-limits") + "`, which the check reads and\n" +
			"never creates. `#` starts a comment; every other line is `<key> <value>`:\n\n" +
			"  stray-minutes 30   minutes at nearly all its share before a program is a stray (1 to 10080)\n" +
			"  extreme-load 64    the one-minute load above which the machine is overloaded\n\n" +
			"Either key may be omitted. The defaults are 30 minutes and four times the online\n" +
			"core count. The file must be a regular file you own that nobody else can write, at\n" +
			"most 4 KiB; a file that is not, or that holds an unknown key, a repeated key or a\n" +
			"value out of range, is reported loudly and every default is used.\n\n" +
			"With --wait it waits for capacity instead of warning, and it is the one waiter\n" +
			"concurrent sessions gate a preflight or a race run with, in place of a hand-written\n" +
			"loop; `make preflight` waits at it once, as one whole run (a records-only change\n" +
			"waits at no whole-run gate and holds no whole run's place). It blocks until the\n" +
			"one-minute load average is below the wait limit (`wait-load <load>` in the same\n" +
			"file; by default twice the online core count), no other `go test -race` run is\n" +
			"live, no other full `make preflight` is running and no other waiter is ahead of it in\n" +
			"the queue (one that started earlier, whatever its pid, or within two seconds of\n" +
			"it with the lower pid) or running its command, under any account: all of it is\n" +
			"read from the process table, which shows every account's processes: no file\n" +
			"another account can write is read; the gate reads only the process table (and,\n" +
			"for the wait limit, your own load-limits). A waiter is running its command when\n" +
			"it has a child other than its own errands: its reads of the table, the git and gh\n" +
			"that renew its reservations, and `go env GOCACHE` or `GOFLAGS`, told by its\n" +
			"arguments. A records-only\n" +
			"preflight, `preflight` its make's only goal, is told by the\n" +
			"`make preflight-records` directly beneath it, and a waiter whose only command it\n" +
			"is counts at no gate of whole runs either. At the gate of whole runs alone, the\n" +
			"waiting line sorts the waiters ahead into those queued and those running their\n" +
			"command. A waiter ahead of yours still delays\n" +
			"yours until it opens or reaches its own --timeout, whatever account it runs\n" +
			"under and whatever its own account's wait limit is, with one exception: a\n" +
			"waiter ahead with a higher pid, as after the process ids wrap, may run an abcd\n" +
			"built before this order, which waits on every lower pid and so on yours, so once\n" +
			"such waiters alone have kept yours shut for " + implement.WaitCrossedCap.String() + " on end, and a step more\n" +
			"for each such waiter ahead beyond the first, yours stops counting them.\n" +
			"\"Alone\" is judged as at one preflight at a time, the strictest setting: while a\n" +
			"preflight, a waiter running its command or a race run is live, the count waits. A\n" +
			"preflight whose own\n" +
			"waiter is queued\n" +
			"takes that waiter's place in the queue, and a waiter beneath a waiter running its\n" +
			"command (`--wait -- make preflight`) takes that ancestor's place, ahead of every\n" +
			"queued waiter. Once it finds all of that clear it waits\n" +
			"a random " + implement.WaitJitterMin.String() + " to " + implement.WaitJitterMax.String() + " and checks everything again, and opens only if the\n" +
			"re-check is clear too, so two starters in one quiet minute do not start together.\n" +
			"With a command it then shows itself as running it and looks once more " + implement.WaitOpenPause.String() + "\n" +
			"later, before starting it: across accounts, which share no hold, two waiters can\n" +
			"open in one moment, and each stands back from the other unless it started earlier\n" +
			"and has the lower pid too: it gives up its hold, re-draws its jitter and waits\n" +
			"again (at most " + strconv.Itoa(implement.WaitBackoffCap) + " times), while the other runs its command. So the later\n" +
			"start stands back whatever the pids, and the earlier one from a lower pid as well,\n" +
			"which an older abcd (v0.15.1 and earlier) lets run.\n" +
			"The load limit is twice the cores because a busy multi-session machine already\n" +
			"idles near one core-count of load, so a limit of the cores never opens; one\n" +
			"waiter at a time is kept by the process table, the hold below and that last\n" +
			"look, not by the load number; and one race run adds about a core-count, so admitting below twice\n" +
			"the cores bounds the peak near three times them, under the extreme limit.\n" +
			"A race run is a process executing go whose go command is `test` with -race, a\n" +
			"preflight a make whose goals name preflight, and a waiter an abcd running\n" +
			"`implement load --wait`, each read from its arguments, never from a pattern over a\n" +
			"command line, and the waiter's own process and ancestors are never one: a\n" +
			"hand-written `pgrep -f \"go test -race\"` matched its own shell and never opened.\n" +
			"It reads the machine every " + implement.WaitPollInterval.String() + " and, without --json, prints a waiting line\n" +
			"when it starts waiting, at each look whose conditions holding the gate shut\n" +
			"differ from its last line's, at the first look to find the gate shut after a\n" +
			"settle line, when the holder of the command hold goes quiet, and every " + implement.QuietSpan.String() + "\n" +
			"while those conditions stay the same; a settle line when it first finds the\n" +
			"machine free and at each free look after a waiting line; and a back-off line at\n" +
			"each back-off. It gives up after --timeout (" + implement.WaitDefaultTimeout.String() + " by default), exiting 1 and\n" +
			"naming what it was still waiting on. --json reports what it waited on and for\n" +
			"how long.\n\n" +
			"A waiter whose environment names a gate directory (" + runner.GateDirEnv + ") reads\n" +
			"neither the machine nor the hold, since inside a fence it would see the fence's\n" +
			"own processes and could write no hold: it takes --wait or --race-gate off its own\n" +
			"arguments, so it stands in no queue, asks through the directory, waits for the\n" +
			"answer, then runs its command. It keeps its own --preflight-state watch. A waiter\n" +
			"refused the write of its hold (no permission, or a read-only filesystem), and\n" +
			"named no directory, refuses and opens nothing.\n\n" +
			"--gate <dir> is the other end, which abcd itself starts for each request, outside\n" +
			"the fence, with the --wait, --race-gate or --narrow of the gate it serves: it\n" +
			"stands in that queue as itself, leaves out the processes of the launch it serves,\n" +
			"writes the answer in <dir>, and holds until its standard input closes. A request\n" +
			"from a command the launch's own open gate is running takes no place of its own. A\n" +
			"served run writes no whole-run marker, so the away mode's check does not count it.\n\n" +
			"With --race-gate in place of --wait it waits at the race gate, which `make\n" +
			"preflight` runs before its race stage. It takes no command after `--`: it gates\n" +
			"the race stage that follows it, and a race run of your own goes through\n" +
			"`--wait -- go test -race`. It is spelt without --wait because an\n" +
			"older abcd reads any `implement load --wait` as a waiter at its first gate, and\n" +
			"would count a preflight at its race gate as queued, not in its tests, so the two\n" +
			"are refused together. At one preflight at a time, the default, it opens at once\n" +
			"once the disk check below passes and memory (below) does not hold it, without\n" +
			"reading the load or the process table (read, inside a memory episode, only to ask\n" +
			"whether the waiter admitted last is its own ancestor), taking a hold or waiting a\n" +
			"jitter, so a\n" +
			"preflight's race stage follows its tests as before. Above one it is shut while\n" +
			"another `go test -race` run is live, a race waiter is ahead of it (by the same\n" +
			"rule) or running its command, the load is at the wait limit, memory holds it\n" +
			"(below), or the race gate's own hold is in force (each gate is shut only by its\n" +
			"own gate's hold). That keeps\n" +
			"race stages apart among the preflights whose checkouts have the race gate: as\n" +
			"many at a time within an account as `" + implement.RaceRunsKey + "` allows (below; one by\n" +
			"default), and one at a time across accounts all but a narrow window (a\n" +
			"race waiter gone before its race run shows, or, after a pid wrap, two waiters\n" +
			"whose start and pid disagree: one running v0.15.1, which counts a waiter ahead\n" +
			"only with the lower pid as well, or two of the start order whose whole-second\n" +
			"ages read a tie differently or the later of which stopped counting the earlier\n" +
			"past its " + implement.WaitCrossedCap.String() + " cap). An account at one opens its race gate at once\n" +
			"whatever another account set, and a checkout older than the gate runs its race\n" +
			"stage ungated, so set more than 1 only once no such checkout runs a preflight. A\n" +
			"first gate's waiter never queues behind a race waiter. A preflight whose race\n" +
			"waiter is queued runs nothing: at 1 it still takes its slot, and\n" +
			"above 1 it takes no slot until its race run starts, which the race gate keeps\n" +
			"to `" + implement.RaceRunsKey + "` at a time. A waiter that has opened stands back only from a waiter that\n" +
			"opened in the same moment at its own gate, never from one at the other gate.\n\n" +
			"How many preflights the first gate admits at once, each a whole run, is your\n" +
			"own machine's setting: `" + implement.PreflightSlotsKey + "` in `" + abcdhome.Display("config.json") + "`, or " + implement.PreflightSlotsEnv + " in the\n" +
			"environment, which wins, for a trial; a whole number from 1 to " + strconv.Itoa(implement.MaxPreflightSlots) + ", 1 by default,\n" +
			"and never read from a repository file, so a checkout cannot raise the machine's\n" +
			"load. At 1 both gates read as before the setting existed. Above 1 the\n" +
			"first gate opens while fewer than that many other preflights or gated commands\n" +
			"are running (a `--wait -- make preflight` counts once), a waiter queued ahead\n" +
			"still shuts it, and a live race run does not shut\n" +
			"it by itself; the load limit still does, and the race gate keeps race stages\n" +
			"apart, so one race stage may run beside that many unit stages. A value it\n" +
			"cannot use refuses the wait, naming where it was set. A `" + abcdhome.Display("config.json") + "`\n" +
			"that cannot be read for it (writable by others, not valid JSON, or a `load`\n" +
			"that is not an object) is read past instead: one preflight at a time applies,\n" +
			"and one line on stderr names the file, the cause and how to fix it; so does a\n" +
			"key under `load` that nothing reads.\n\n" +
			"How many race runs of your account the race gate admits at once is your own\n" +
			"machine's setting too: `" + implement.RaceRunsKey + "` in `" + abcdhome.Display("config.json") + "`, or " + implement.RaceRunsEnv + " in the\n" +
			"environment, which wins, for a trial; a whole number from 1 to " + strconv.Itoa(implement.MaxRaceRuns) + ", 1 by default,\n" +
			"never read from a repository file, read and refused as `" + implement.PreflightSlotsKey + "` is. It counts only\n" +
			"above one preflight at a time. At 1 the race gate reads as before the setting\n" +
			"existed. At 2 a race gate, or a `--wait -- go test -race` waiter, is shut on race\n" +
			"runs only while two race runs of your account are live (each counted once\n" +
			"however many go test processes it runs) or another account's race run is live;\n" +
			"the load, memory, a race waiter queued ahead and the race gate's hold still shut\n" +
			"it, and the hold keeps two openings of your account at least " + implement.WaitSettle.String() + " apart.\n" +
			"Each race stage's -p is then at most the cores divided among the live race runs\n" +
			"it joins as the stage starts (`go run ./cmd/test-parallelism -race`): the later of\n" +
			"two shares the cores, the first keeps its -p, and the load limit and the spacing\n" +
			"bound the pair. A waiting line held by your own race runs names the setting.\n\n" +
			"`make preflight` passes both of its waiters the state it recorded as it began,\n" +
			"with --preflight-state=\"<HEAD> clean\" (as scripts/preflight-receipt.sh state\n" +
			"prints it). A preflight's waiter, the race gate or the first gate's waiter for\n" +
			"the preflight's stages, then reads its checkout's HEAD and status at every look,\n" +
			"read-only through git's isolated environment (no hook runs, no global or system\n" +
			"config is read), and once HEAD has moved or the tree differs from it, gives\n" +
			"up its place at once: it exits 1 with a line starting `LOAD GATE: GAVE UP` that\n" +
			"names the old and new HEAD, or the first differing path, and says the run could\n" +
			"not mint a receipt. A run that began dirty is not watched, and a narrow run or\n" +
			"another command ignores the flag.\n\n" +
			"Both gates refuse, exiting 1 without waiting, while the volume holding the Go\n" +
			"build cache (`go env GOCACHE`) or the one holding the worktree store\n" +
			"(`" + abcdhome.Display("worktrees") + "`) has less free space than the disk floor: 4 GiB for each\n" +
			"preflight the first gate admits at once (`" + implement.PreflightSlotsKey + "`), and 8 GiB at least, so\n" +
			"8 GiB at the default and 16 GiB at four. The waiter reads the disk as it starts\n" +
			"and again just before it opens (the race gate at one preflight at a time reads\n" +
			"it as it starts and at each look while memory holds it), and refuses at any such\n" +
			"look. Before it refuses, a waiter whose low volume holds the Go build cache runs\n" +
			"the cache trim of each toolchain its checkout uses once (`go.mod` or `go.work` at\n" +
			"its root for Go, whose build cache is the one abcd trims), paced to once an hour\n" +
			"across the account as `abcd ahoy worktree trim-cache` is, says on stderr what each\n" +
			"trim freed or why it did not run, and refuses only if the volume is still low.\n" +
			"With less than five minutes of --timeout left it starts no trim, says so, and\n" +
			"refuses at once, since a trim cannot be stopped part way.\n" +
			"The refusal names\n" +
			"each low volume, its free space and the floor, and, when the cache's own volume\n" +
			"is low, the cache's size, `abcd ahoy worktree trim-cache`, which takes it down to\n" +
			"its size limit, and a command that deletes its build entries unused for two\n" +
			"days. A disk it cannot read, in whole or in part, is never refused: one line\n" +
			"on stderr says it was not checked, and why. The load check (`--site`) prints the\n" +
			"same finding as a warning and never fails for it.\n\n" +
			"Both gates also stay shut while the system reports memory pressure at or above\n" +
			"your floor: on macOS its own pressure level (kern.memorystatus_vm_pressure_level)\n" +
			"at `" + implement.MemoryFloorMacOSKey + "` (`warn`, the default, or `critical`), and on\n" +
			"Linux the share of the last ten seconds some task stalled waiting for memory (the\n" +
			"`some avg10` of /proc/pressure/memory, Linux 4.20 or later) at `" + implement.MemoryFloorLinuxKey + "`\n" +
			"(a whole percentage from 1 to 100, " + strconv.Itoa(implement.DefaultMemoryFloorLinux) + " by default), each in `" + abcdhome.Display("config.json") + "`\n" +
			"and never read from a repository file: a repository's key is named on stderr as\n" +
			"ignored. A value outside its set refuses the wait, naming the key. Memory waits\n" +
			"rather than refuses, since pressure falls as other work finishes: it is read at\n" +
			"every look and again just before the gate opens (and before the race gate at one\n" +
			"preflight at a time opens, which, once memory has held it, says it opened after\n" +
			"its wait, not at once), the waiting line names the level or the\n" +
			"stalled share and the floor, and a wait still shut at --timeout names memory. A\n" +
			"reading it cannot take (a kernel without the file, a read that fails, or another\n" +
			"platform at the race gate at one preflight at a time) shuts nothing: one line on\n" +
			"stderr says memory was not checked, and why. Any other gate on another platform\n" +
			"opens unchecked, reading no memory.\n" +
			"After any waiter of your account saw the pressure at the floor, for " + implement.WaitMemoryEpisode.String() + " the gates\n" +
			"admit one run per " + implement.WaitMemorySettle.String() + ", in queue order, reading memory again before each, so\n" +
			"the stage just admitted shows its own memory use before the next starts\n" +
			"(`" + abcdhome.Display(implement.WaitMemoryAdmitFileName) + "` records it; a record it cannot read or write\n" +
			"is named on stderr and holds nothing back). The load check (`--site`) prints a\n" +
			"reading at the floor as a warning, and one it cannot take as a memory check line on\n" +
			"stdout, and never fails for either.\n\n" +
			"Within one account the waiter that opens also takes a hold,\n" +
			"`" + abcdhome.Display(implement.WaitHoldFileName) + "` at the first gate and `" + abcdhome.Display(implement.WaitRaceHoldFileName) + "` at\n" +
			"the race gate, and every other waiter of that account at the same gate stays\n" +
			"shut while it is in force; a hold taken by the waiter's own ancestor does not\n" +
			"shut it.\n" +
			"Without a command the hold lasts " + implement.WaitSettle.String() + ", long enough for the load average to show\n" +
			"the work admitted. With a command after `--` (`abcd implement load --wait -- go\n" +
			"test -race ./...`) the waiter runs it once the gate opens and exits with its exit code,\n" +
			"or with 128+N, as a shell does, when signal N killed it;\n" +
			"the hold lasts until the command has started its own race run, the command exits,\n" +
			"or " + strconv.Itoa(int(implement.WaitCommandCap.Minutes())) + " minutes pass (above one preflight at a time, a command that is not a\n" +
			"race run holds it for " + implement.WaitSettle.String() + ", as the plain form does), and a hold whose waiter has\n" +
			"died, or whose pid now belongs to another process (a different start time), is\n" +
			"reclaimed by the next waiter. A SIGINT or SIGTERM to the waiter is passed on to\n" +
			"the command, and the waiter waits for it to exit, exits with its code and\n" +
			"releases a command hold (a settle hold lapses on its own). A\n" +
			"command that is a race run (go, then `test` with -race) is gated as one for both\n" +
			"gates: above one preflight at a time it stays shut while another race run is\n" +
			"live, judges and takes the race gate's hold as well as its own, and from the\n" +
			"moment it opens every race gate and every other such command counts it as a\n" +
			"race run, so a second one waits for the first. A command that is not a race run\n" +
			"takes the command hold only at one preflight at a time; above one its hold lasts\n" +
			implement.WaitSettle.String() + ", as without a command, and the process table counts it in its slot.\n" +
			"A command hold lasts until its command exits, starts its own race run or has run\n" +
			implement.WaitCommandCap.String() + ", so once\n" +
			"the holder's whole process tree has used no more than\n" +
			shareText(implement.QuietShare) + " of a core for " + implement.QuietSpan.String() + ", each waiter behind it says so in one more\n" +
			"`waiting for capacity:` line naming its pid, its checkout and how long it has held\n" +
			"the slot, and the holder says so on its own standard error while others queue,\n" +
			"unless its only command is a records-only preflight.\n" +
			"Little CPU is a fact, not a verdict: a slow run waiting on its subprocesses uses\n" +
			"little too. The hold stays in force and nothing is signalled; a tree with a\n" +
			"waiter of its own queued at a gate is not counted quiet; only your own\n" +
			"account's hold is said quiet. Every waiting line also names each holder ahead,\n" +
			"of any account, after `holding:`, with its age and its tree's CPU over the last\n" +
			implement.QuietSpan.String() + ", or `not yet measured` until this waiter has watched it that long, and\n" +
			"marks one `quiet:` in place of `using` once that CPU is no more than " + shareText(implement.QuietShare) + "\n" +
			"of a core and no waiter of its own is queued at a gate, whatever hold it is\n" +
			"under, so a stalled run above one preflight at a time, which no notice names,\n" +
			"still reads as one. The line is said again every " + implement.QuietSpan.String() + " while the gate\n" +
			"stays shut. A child that starts\n" +
			"and exits between two looks is never seen, so a tree of short children (git)\n" +
			"reads low, and counts as working: neither the notice nor the mark calls it\n" +
			"quiet; a waiter's own reads of the table and its renewals' git and gh in the\n" +
			"tree are not counted. A\n" +
			"symlinked " + abcdhome.Display() + ", or a home inside a git working tree that is not\n" +
			"your account's own, is refused. On a CI runner it opens at once.\n\n" +
			"While it waits, and while its command runs, in a checkout, the waiter keeps\n" +
			"your own reservations from lapsing: at once and then every five minutes it\n" +
			"renews each of your live\n" +
			"reservations that is half through its lease and whose latest commit this copy\n" +
			"pushed (never a release reservation, which its cut keeps), for its own term or\n" +
			"two hours, whichever is longer, and says each renewal on standard error. Your\n" +
			"own reservations it only renews: it reserves nothing new, takes nothing over and\n" +
			"revives none that has lapsed, so a lease shorter than ten minutes can still lapse between two rounds;\n" +
			"a renewal that fails, or a reservation whose latest commit this copy did not push (or pushed before it kept a note of it), is said once, and the wait goes on.\n" +
			"On the same rounds it renews, as implement step does, the due reservation of\n" +
			"each run in progress that lives in this checkout, or in another worktree of\n" +
			"the repository with a lane whose worktree is this checkout, reviving one that\n" +
			"has lapsed and logging each in the run record, but not a run parked at land,\n" +
			"which the drain renews; while another invocation holds the checkout's run\n" +
			"lock the round skips that checkout's runs, and the next round renews them. Each is said\n" +
			"on standard error, a failure once until what is said of it changes. The\n" +
			"renewal runs beside the gate, never in it, so\n" +
			"the gate's order and its open never wait on one; it stops when the waiter\n" +
			"exits, its command done or, without one, its gate open, waiting at most " + loadRenewStopWait.String() + "\n" +
			"for a round in flight to finish and be said, so a renewal still pushing then may go unsaid,\n" +
			"since a waiter lingering on a slow push reads as queued and holds every other gate shut.\n" +
			"Since it runs through git and gh, no waiter counts another's git or gh\n" +
			"child as its command: gate make or go, never git or gh itself.\n\n" +
			"A narrow run waits at a gate of its own. It is `--wait " + machineload.NarrowMark + " -- go test`: the mark asks for\n" +
			"the gate, and every waiter reads it and the command from the waiter's own words, so\n" +
			"without it the same command is a whole run. The command is go by that exact name, with no\n" +
			"shell between, one `-C <dir>` at most, before `test` or first after it, at most " + strconv.Itoa(machineload.MaxNarrowPackages) + " packages named outright\n" +
			"(no `...` and no bare word such as `all`), and no flag but -v, -short, -failfast, -json,\n" +
			"-trimpath, -run, -skip, -timeout, -tags and -count=1. Anything else is a whole run, -race, a `make` and a\n" +
			"shell included, so race runs stay apart as above. The effective GOFLAGS must be empty, as\n" +
			"`go env GOFLAGS` reads it when the wait starts and again as it opens; otherwise the waiter\n" +
			"says why on stderr and carries on as a whole run, with the same pid and start, without\n" +
			"the mark. The command runs with GOFLAGS=-p=1 and GOMAXPROCS=" + strconv.Itoa(implement.NarrowRunCores) + ", or a lower GOMAXPROCS of\n" +
			"your own. A narrow run takes no whole-run slot and no place in the whole-run queue, and a\n" +
			"whole run counts it through the load figure alone. It is shut by the load limit, memory,\n" +
			"your account's last narrow run for " + implement.WaitNarrowSettle.String() + " (`" + abcdhome.Display(implement.WaitNarrowHoldFileName) + "`, unless that run\n" +
			"was the one before it in a sequence under the same --narrow-sequence token), your account's\n" +
			"last whole run or race stage for " + implement.WaitSettle.String() + ", and its own room. That room is\n" +
			"`" + implement.NarrowRunsKey + "` in `" + abcdhome.Display("config.json") + "`, a whole number from 1 to " + strconv.Itoa(implement.MaxNarrowRuns) + ", by default half\n" +
			"the online cores divided by " + strconv.Itoa(implement.NarrowRunCores) + ". It follows your home as " + implement.PreflightSlotsKey + " does, is\n" +
			"never read from a repository file and has no environment variable of its own; once the load is within " + strconv.Itoa(implement.NarrowRunCores) + " of the online cores it is only what the whole runs in\n" +
			"their slots leave of the cores, at each slot's share, and one at the least. Narrow runs\n" +
			"running and those queued ahead count against it; another account's never take your last\n" +
			"place. Its jitter is " + implement.WaitNarrowJitterMin.String() + " to " + implement.WaitNarrowJitterMax.String() + ", and it takes no open look, so across accounts two\n" +
			"opening at once can pass the limit by one. So that it cannot starve a whole run, while a\n" +
			"whole-run waiter that started earlier has been queued " + implement.WaitNarrowYieldAfter.String() + " or more and a whole slot is free, it\n" +
			"stands aside, spending at most " + implement.WaitNarrowYieldCap.String() + " of a wait so. Waiters queued ahead that alone keep it shut stop\n" +
			"counting after " + implement.WaitNarrowQueueCap.String() + ". The time both caps have spent carries across retries of the same\n" +
			"narrow wait in the same lane (the same command, worktree and drive stage), until one of the\n" +
			"first try's timeouts has passed since the last gave up, in your account's own\n" +
			"`" + abcdhome.Display(implement.WaitNarrowCarryFileName) + "`; a try that opens clears it.\n\n" +
			"At the race gate --timeout counts only the time the race queue ahead is stalled.\n" +
			"A look at which a race run, a race waiter ahead or the race gate's hold keeps it shut\n" +
			"and that queue is progressing pauses the clock: a holder ahead that used more than\n" +
			shareText(implement.QuietShare) + " of a core over the last " + implement.QuietSpan.String() + ", or that the waiter has not yet\n" +
			"watched that long, a race run or waiter ahead starting or ending, or a settle hold.\n" +
			"The load, memory, waiters held by them and a quiet holder count against the timeout.\n" +
			"Each waiting line says whether the clock is paused or runs, and the\n" +
			"pause stops at " + strconv.Itoa(implement.WaitRaceCeilingFactor) + " times --timeout from the start, so nothing waits for ever.\n\n" +
			"While a release is being cut (a `rel-vX.Y.Z` reservation, read from origin's refs as\n" +
			"this checkout last fetched them, so with no network), a whole run of an account that\n" +
			"holds no release waits at the first gate while a run of another account marked as a\n" +
			"release's is queued or running at the gates on this computer, for " + strconv.Itoa(int(implement.WaitReleaseBound/time.Hour)) + " hours at most;\n" +
			"with none it starts and prints that none was found. Either line names the release, the\n" +
			"holder and when the reservation ends (an unreadable reservation names no holder).\n" +
			"The holder is the account, from any checkout of\n" +
			"it: each of its full runs, related to the release or not, marks itself in its own\n" +
			"arguments, which every gate reads, is never held by the release and does not queue\n" +
			"behind any waiter that carries no mark. A marked waiter whose account no longer holds\n" +
			"the release takes its mark off. A run queued before the reservation carries no mark,\n" +
			"and one already running its command keeps its mark until it ends. The mark is a word\n" +
			"any local account can write, and it is believed. The race gate, a waiter inside a turn\n" +
			"already won, a run already under way and a narrow run are not held, and a lapsed,\n" +
			"released or tagged release changes nothing.\n\n" +
			"A wait that gives up exits 1 and ends with a line starting `LOAD GATE TIMED OUT`,\n" +
			"naming how long it waited and that nothing ran, so a pipe that loses the exit\n" +
			"code still shows it; with --json that line is the last on stderr.",
		Args: func(cmd *cobra.Command, args []string) error {
			// The asking spelling of --wait and --race-gate, which only a waiter
			// named a gate directory takes (runLoadWait).
			if asking != "" {
				if wait || race || os.Getenv(runner.GateDirEnv) == "" || (asking != machineload.AskWait && asking != machineload.AskRace) {
					return &exitError{Code: 2, Msg: "abcd implement load: " + machineload.AskFlag + " is how a waiter named a gate directory spells its own gate, and is not typed (nothing waited for)"}
				}
				wait, race = asking == machineload.AskWait, asking == machineload.AskRace
			}
			if askID != "" && (asking == "" || !runner.IsGateID(askID)) {
				return &exitError{Code: 2, Msg: "abcd implement load: " + machineload.AskIDFlag + " names the request of a waiter named a gate directory, and is not typed (nothing waited for)"}
			}
			if len(args) == 0 {
				return nil
			}
			if race {
				// The race gate admits the race stage that follows it in the
				// preflight's own recipe; it never runs a command, so its
				// hold is always the settle hold.
				return &exitError{Code: 2, Msg: "abcd implement load: --race-gate takes no command: it gates the race stage that follows it, so a command to run goes after `--` with --wait (nothing waited for)"}
			}
			if !wait {
				return &exitError{Code: 2, Msg: "abcd implement load: a command to run is given only with --wait, after `--` (nothing checked)"}
			}
			if cmd.ArgsLenAtDash() != 0 {
				return &exitError{Code: 2, Msg: "abcd implement load: the command to run goes after `--`: abcd implement load --wait -- <command> (nothing waited for)"}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			forAsker := strings.TrimPrefix(machineload.ForAskerFlag, "--")
			forRaceRun := strings.TrimPrefix(machineload.ForRaceRunFlag, "--")
			for _, set := range []string{forAsker, forRaceRun} {
				if cmd.Flags().Changed(set) && !cmd.Flags().Changed("gate") {
					return &exitError{Code: 2, Msg: "abcd implement load: --" + set + " is set by abcd on the waiter it starts for a request, and is not typed (nothing waited for)"}
				}
			}
			if cmd.Flags().Changed("gate") {
				other := false
				cmd.Flags().Visit(func(f *pflag.Flag) {
					other = other || !slices.Contains([]string{"gate", "wait", "race-gate", "narrow", forAsker, forRaceRun, releaseRunFlag}, f.Name)
				})
				if other || (len(args) > 0 && !narrowMark) {
					return &exitError{Code: 2, Msg: "abcd implement load: --gate serves one request: it takes only the flags of the gate it serves, and a command only for a narrow run (nothing waited for)"}
				}
				return runLoadGate(cmd, gateDir)
			}
			if narrowMark && (!wait || race) {
				return &exitError{Code: 2, Msg: "abcd implement load: " + machineload.NarrowMark + " asks for the narrow gate, so it goes with --wait and no --race-gate (nothing waited for)"}
			}
			if narrowSequence != "" && !narrowMark {
				return &exitError{Code: 2, Msg: "abcd implement load: --narrow-sequence waives a narrow run's settle, so it goes with " + machineload.NarrowMark + " (nothing waited for)"}
			}
			if narrowSequence != "" && !narrowSequenceToken.MatchString(narrowSequence) {
				return &exitError{Code: 2, Msg: "abcd implement load: --narrow-sequence takes 16 to 64 lowercase hex characters, one token for one caller's sequence of runs (nothing waited for)"}
			}
			if wait && race {
				return &exitError{Code: 2, Msg: "abcd implement load: --race-gate waits on its own, so it takes no --wait: an older abcd reads any --wait as a waiter at its first gate (nothing waited for)"}
			}
			if cmd.Flags().Changed(beforeWallFlag) {
				if !wait || len(args) == 0 || narrowMark {
					return &exitError{Code: 2, Msg: "abcd implement load: --" + beforeWallFlag + " goes with --wait and a command after `--`, and no " + machineload.NarrowMark + " (nothing waited for)"}
				}
				if target, _ := cmd.Flags().GetString(beforeWallFlag); !makeTarget.MatchString(target) {
					return &exitError{Code: 2, Msg: "abcd implement load: --" + beforeWallFlag + " takes a bare make target name: letters, digits, - and _ (nothing waited for)"}
				}
			}
			if skip, _ := cmd.Flags().GetBool(unprotectedFlag); skip {
				if !wait || len(args) == 0 {
					return &exitError{Code: 2, Msg: "abcd implement load: --" + unprotectedFlag + " goes with --wait and a command after `--` (nothing waited for)"}
				}
				if target := selfGatedTarget(args); target != "" {
					return &exitError{Code: 2, Msg: "abcd implement load: make " + target + " has a rule that asks a gate of its own for the protection, so --" + unprotectedFlag + " here reaches nothing; hand it to that gate, as abcd's own `make preflight UNPROTECTED=1` does (nothing waited for)"}
				}
			}
			if wait || race {
				if cmd.Flags().Changed("site") {
					flag := "--wait"
					if race {
						flag = "--race-gate"
					}
					return &exitError{Code: 2, Msg: "abcd implement load: " + flag + " takes no --site; the site names where the warning runs (nothing waited for)"}
				}
				if timeout < 0 {
					return &exitError{Code: 2, Msg: "abcd implement load: --timeout must not be negative (nothing waited for)"}
				}
				return runLoadWait(cmd, *asJSON, timeout, race, narrowMark, asking != "", askID, narrowSequence, preflightState, args)
			}
			if cmd.Flags().Changed("timeout") {
				return &exitError{Code: 2, Msg: "abcd implement load: --timeout is for --wait or --race-gate (nothing checked)"}
			}
			if cmd.Flags().Changed("preflight-state") {
				return &exitError{Code: 2, Msg: "abcd implement load: --preflight-state is for --wait or --race-gate (nothing checked)"}
			}
			if !cmd.Flags().Changed("site") {
				// No value was given, so the refusal asks for one rather than
				// withholding one (iss-2611040712378570).
				return &exitError{Code: 2, Msg: fmt.Sprintf("abcd implement load: the load check needs --site, one of: %s; or wait with --wait or --race-gate (nothing checked)",
					strings.Join(implement.LoadSites(), ", "))}
			}
			if !slices.Contains(implement.LoadSites(), site) {
				return &exitError{Code: 2, Msg: fmt.Sprintf("abcd implement load: --site is not one of: %s (the value given is not repeated here; nothing checked)",
					strings.Join(implement.LoadSites(), ", "))}
			}
			req := implement.LoadRequest{Site: site, Read: loadReader, Self: loadSelf()}
			if cwd, err := os.Getwd(); err == nil {
				if root, err := gitutil.CheckoutRoot(cwd, "the run state"); err == nil {
					req.RepoRoot = root
				}
			}
			res := implement.CheckLoad(req)
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderLoad(w, res) })
		},
	}
	enumFlag(cmd.Flags(), &site, "site", "", "where the check runs: ", implement.LoadSites(), "")
	cmd.Flags().BoolVar(&wait, "wait", false, "wait at the first gate until the load, memory pressure, your account's hold and other go test -race runs, make preflights and waiters (any account) let it open, then run the command after -- if given; refuses while the disk is below its floor (the long help has the full rule)")
	cmd.Flags().BoolVar(&race, "race-gate", false, "wait at the race gate, before a race stage, instead of the first gate: open at once at one preflight at a time unless the disk is below the floor or memory pressure is at or above its floor, and above that shut by another go test -race run, a race waiter ahead, the load, memory pressure and the race gate's hold")
	cmd.Flags().StringVar(&preflightState, "preflight-state", "", "with --wait or --race-gate, the state `make preflight` recorded as it began (\"<HEAD> clean\"): a preflight's waiter gives up its place, exiting 1, once its checkout's HEAD moves or its tree stops matching it")
	cmd.Flags().BoolVar(&narrowMark, "narrow", false, "with --wait and a go test naming at most three packages, wait at the narrow gate instead of behind whole runs")
	cmd.Flags().StringVar(&narrowSequence, "narrow-sequence", "", "with --narrow, and refused without it, one caller's token of 16 to 64 lowercase hex characters for a sequence of runs taken one at a time: the hold the run before took under the same token does not shut this one, and the runs stand aside for overdue whole runs for "+implement.WaitNarrowYieldCap.String()+" in all; the load, memory and the narrow limit still decide each")
	cmd.Flags().DurationVar(&timeout, "timeout", implement.WaitDefaultTimeout, "with --wait or --race-gate, give up after this long and exit 1; at the race gate only time the race queue ahead is not progressing counts, up to "+strconv.Itoa(implement.WaitRaceCeilingFactor)+" times this in all")
	cmd.Flags().Bool(unprotectedFlag, false, "with --wait and a command, put no write protection of this gate's around it, and say so; a preflight's stages run as the command mint no receipt, while a gate the command starts itself protects and mints by its own flags")
	cmd.Flags().String(beforeWallFlag, "", "with --wait and a command, first run make on this `target` outside the write protection, in the same place at the gate; the command runs only if it passes")
	cmd.Flags().StringVar(&gateDir, "gate", "", "serve one request of a fenced command's gate, from the `dir` abcd made for it, holding the gate until standard input closes; abcd starts this itself")
	// Read from the process table by every other waiter, never by this one.
	cmd.Flags().IntVar(&askerPID, strings.TrimPrefix(machineload.ForAskerFlag, "--"), 0, "the waiter a served request's waiter stands in for; abcd sets it itself")
	_ = cmd.Flags().MarkHidden(strings.TrimPrefix(machineload.ForAskerFlag, "--"))
	cmd.Flags().BoolVar(&forRace, strings.TrimPrefix(machineload.ForRaceRunFlag, "--"), false, "a served request's waiter stands in for a race run; abcd sets it itself")
	_ = cmd.Flags().MarkHidden(strings.TrimPrefix(machineload.ForRaceRunFlag, "--"))
	cmd.Flags().StringVar(&asking, strings.TrimPrefix(machineload.AskFlag, "--"), "", "how a waiter named a gate directory spells its own gate; abcd sets it itself")
	_ = cmd.Flags().MarkHidden(strings.TrimPrefix(machineload.AskFlag, "--"))
	cmd.Flags().StringVar(&askID, strings.TrimPrefix(machineload.AskIDFlag, "--"), "", "the request a waiter named a gate directory writes; abcd sets it itself")
	_ = cmd.Flags().MarkHidden(strings.TrimPrefix(machineload.AskIDFlag, "--"))
	// Set by the waiter itself (markReleaseRun), so not offered in the help.
	cmd.Flags().String(releaseRunFlag, "", "the release this waiter is a run of, set by the waiter of the account cutting it")
	_ = cmd.Flags().MarkHidden(releaseRunFlag)
	cmd.AddCommand(newImplementLoadLimitCommand(asJSON))
	return cmd
}

// runLoadGate is `implement load --gate`: the waiter abcd starts outside a
// fence for one request (implement.ServeGate). It holds until its standard
// input closes, which abcd's end of it does when the asker's command is over,
// and with abcd itself.
func runLoadGate(cmd *cobra.Command, dir string) error {
	req := implement.WaitRequest{
		Read: loadReader, ReadArgs: loadArgsReader, Now: loadNow, Sleep: loadSleep, Jitter: loadJitter,
		Mark: loadMark, ReadHead: loadReadHead, ReadReleases: loadReleases,
	}
	// This waiter is the one in the queue, so a whole run of the account
	// cutting a release is marked here, and nowhere for a nested request. A
	// mark that comes off leaves the words it was started with, and the wait
	// starts again. An order that does not read is ServeGate's to say.
	if o, err := runner.ReadGateOrder(dir, os.Getppid()); err == nil && o.Release == 0 && o.Under == 0 && o.Gate != implement.GateNarrow && o.Own != "" {
		errOut := cmd.ErrOrStderr()
		// Releases that cannot be read are said here as well as in the answer:
		// the serving abcd keeps what this waiter says, and at the race gate
		// the answer may say nothing of them.
		told := false
		unread := func(err error) {
			if err != nil && !told {
				told = true
				fmt.Fprintln(errOut, "abcd implement load --gate: a reading of the releases being cut failed, so no release holds this run while they cannot be read, "+
					"and it carries no mark where the reading at its start failed: "+
					wholeField(summaryFrame(errOut, false), strings.Join(strings.Fields(fsutil.RedactHome(err.Error())), " ")))
			}
		}
		unread(markReleaseRun(errOut, o.Own))
		req.ReadReleases = func(root string, at time.Time) ([]implement.ReleaseCut, error) {
			cuts, err := loadReleases(root, at)
			unread(err)
			return cuts, err
		}
		if req.ReleaseMark = machineload.MarkedRelease(loadArgv()); req.ReleaseMark != "" {
			req.DropMark = func(time.Duration) {
				err := loadReexec(withoutWaiterFlags(loadArgv(), machineload.ReleaseRunFlag))
				fmt.Fprintf(errOut, "abcd implement load --gate: could not take release %s's mark off this waiter (%v); the wait goes on\n", req.ReleaseMark, err)
			}
		}
	}
	released := make(chan struct{})
	in := cmd.InOrStdin()
	go func() {
		defer close(released)
		_, _ = io.Copy(io.Discard, in)
	}()
	if err := implement.ServeGate(dir, req, released); err != nil {
		return &exitError{Code: 1, Msg: "abcd implement load --gate: " + fsutil.RedactHome(err.Error())}
	}
	return nil
}

// runLoadWait is `implement load --wait`: it formats implement.WaitLoad's
// result, and in the command form runs the command once the gate opens and
// releases the hold when it exits.
func runLoadWait(cmd *cobra.Command, asJSON bool, timeout time.Duration, race, marked, asking bool, askID, sequence, preflightState string, command []string) error {
	out := cmd.OutOrStdout()
	// A program the rule refuses is refused now, before go is asked for its
	// GOFLAGS and before a wait that can last hours; runGated looks it up again
	// when it starts the command.
	if len(command) > 0 {
		if _, err := gatedProgram(command[0]); errors.Is(err, tools.ErrInsideWorkingTree) {
			return &exitError{Code: 127, Msg: "abcd implement load " + waitFlag(race) + ": the command could not be started: " + err.Error()}
		}
	}
	// A stand-in home that is none is refused before the wait, too.
	if home := standInFor(command); home != "" {
		if err := implement.CheckTestHome(home); err != nil {
			return &exitError{Code: 2, Msg: "abcd implement load " + waitFlag(race) + ": " + err.Error() + " (nothing waited for, nothing ran)"}
		}
	}
	// The same judgement every other reader of this waiter's argv makes, so a mark
	// it cannot honour comes off the argv before it waits.
	narrow := marked && machineload.IsNarrowCommand(command)
	if marked && !narrow {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd implement load --wait: this command is not a narrow run, so %s marks nothing and it waits as a whole run\n", machineload.NarrowMark)
	}
	if narrow {
		if why := narrowRefused(command); why != "" {
			return fallBackToWhole(cmd.ErrOrStderr(), why)
		}
	}
	// Inside a fence this waiter only asks, so it takes itself out of every
	// queue before it does: the waiter outside stands there for its launch.
	// Its arguments then name the request it is about to write, which is how
	// that waiter's starter finds who wrote it.
	if (!asking || askID == "") && os.Getenv(runner.GateDirEnv) != "" {
		id, err := runner.NewGateID()
		if err == nil {
			err = loadReexec(askingArgv(os.Args, race, id))
		}
		return &exitError{Code: 2, Msg: fmt.Sprintf("abcd implement load %s: could not take that flag off this waiter (%v); nothing ran", waitFlag(race), err)}
	}
	req := implement.WaitRequest{
		Read: loadReader, ReadArgs: loadArgsReader, Self: loadSelf(),
		Now: loadNow, Sleep: loadSleep, Timeout: timeout, Command: len(command) > 0, Race: race, Jitter: loadJitter,
		Mark: loadMark, RaceCommand: machineload.IsRaceCommand(command),
		Narrow: narrow, Sequence: sequence, Words: command, ReadHead: loadReadHead,
		PreflightState: preflightState, ReadTree: loadReadTree, AskID: askID,
	}
	// The hold names the checkout it was taken in, so a waiter behind a
	// quiet holder can say where it runs.
	if cwd, err := os.Getwd(); err == nil {
		req.Dir = cwd
		if root, err := gitutil.CheckoutRoot(cwd, "the hold"); err == nil {
			req.Dir = root
			// Only a checkout has reservations to read. A whole run of the
			// account cutting a release marks itself before it waits
			// (implement_load_release.go). A waiter named a gate directory is
			// in no queue, so it marks nothing: the waiter outside does
			// (runLoadGate).
			req.ReadReleases = loadReleases
			if !narrow && os.Getenv(runner.GateDirEnv) == "" {
				_ = markReleaseRun(cmd.ErrOrStderr(), root)
				req.ReleaseMark = machineload.MarkedRelease(loadArgv())
			}
		}
	}
	if !asJSON {
		req.OnWait = func(r implement.WaitResult) {
			fmt.Fprintf(out, "waiting for capacity: %s%s\n", waitConditions(r), raceClockText(r, timeout))
		}
		req.OnQuiet = func(r implement.WaitResult) {
			fmt.Fprintf(out, "waiting for capacity: %s%s\n", waitConditions(r), raceClockText(r, timeout))
		}
		req.OnSettle = func(j time.Duration) {
			fmt.Fprintf(out, "load gate: the machine looks free; checking everything again in %s before opening, so two starters in one quiet minute do not start together\n",
				j.Round(time.Second))
		}
		req.OnBackoff = func(first []int, j time.Duration) {
			fmt.Fprintf(out, "load gate: %s in the same moment, ahead of this one by start or by pid; standing back, and checking again in %s\n",
				pidsText(first, "another waiter opened", "waiters opened"), j.Round(time.Second))
		}
	}
	flag := waitFlag(race)
	// The renewal goes on until the command exits, not only while the gate is
	// shut: an agent's preflight or go test runs for hours under the gate, and
	// nothing else renews a build's reservation meanwhile
	// (iss-2610261837062463). Every line the waiter itself says on standard
	// error goes through errOut too, so none is written beside a renewal's.
	errOut := sharedStderr(cmd.ErrOrStderr())
	// A waiter named a gate directory renews nothing: inside a fence it can
	// reach no remote, and whoever serves the directory renews its own holds.
	renew := func() func() {
		if os.Getenv(runner.GateDirEnv) != "" {
			return func() {}
		}
		return startHoldRenewal(errOut)
	}
	stopRenewal := renew()
	defer func() { stopRenewal() }()
	req.OnAsk = func() {
		fmt.Fprintf(errOut, "abcd implement load %s: asking the gate outside the fence, and waiting for its answer\n", flag)
	}
	// The marker's note is said at the look that could not write it, not when
	// the wait returns: a preflight can stay queued for hours.
	req.OnMarkNote = func(note string) { fmt.Fprintf(errOut, "abcd implement load %s: %s\n", flag, note) }
	drop := dropReleaseMark(errOut, req.ReleaseMark)
	req.DropMark = func(left time.Duration) {
		// A replaced process drops the renewal wherever it stands, and a push
		// not yet noted would read as not this copy's, so it is stopped first.
		// The stop waits five seconds at most (loadRenewStopWait). A round
		// whose push takes longer can still be cut off before its note: the
		// new process then reads that reservation as not this copy's and renews
		// it no further, so it lapses at the end of its lease.
		// Only a failed replacement comes back, and the wait goes on.
		stopRenewal()
		drop(left)
		stopRenewal = renew()
	}
	req.OnReleaseBound = func(r implement.WaitResult) {
		// On standard error under --json, so that stays one document.
		w := out
		if asJSON {
			w = errOut
		}
		fmt.Fprintln(w, releaseBoundText(r))
	}
	// The trim at the disk floor says each step as it goes, since walking a
	// large cache takes minutes.
	req.OnDiskTrim = func(line string) { fmt.Fprintf(errOut, "abcd implement load %s: %s\n", flag, line) }
	res, err := implement.WaitLoad(req)
	if err != nil {
		return &exitError{Code: 1, Msg: "abcd implement load " + flag + ": " + err.Error()}
	}
	if res.SlotsNote != "" {
		fmt.Fprintf(errOut, "abcd implement load %s: %s\n", flag, res.SlotsNote)
	}
	if res.DiskNote != "" {
		fmt.Fprintf(errOut, "abcd implement load %s: %s\n", flag, res.DiskNote)
	}
	if res.MemoryNote != "" {
		fmt.Fprintf(errOut, "abcd implement load %s: %s\n", flag, res.MemoryNote)
	}
	if res.ReleaseNote != "" {
		fmt.Fprintf(errOut, "abcd implement load %s: %s\n", flag, res.ReleaseNote)
	}
	// A timeout's closing line is the last the wait says, so a renewal's message
	// on a standard error sent to the same pipe cannot land after it.
	if res.Status == implement.WaitTimedOut || res.Status == implement.WaitGaveUp {
		stopRenewal()
	}
	// A wait can last hours, and go env -w can change what the command would read.
	if narrow && res.Status == implement.WaitOpen {
		if why := narrowRefused(command); why != "" {
			stopRenewal()
			if res.Asked && res.EndMark != nil {
				res.EndMark()
			}
			return fallBackToWhole(errOut, why)
		}
	}
	if err := render(out, asJSON, res, func(w io.Writer) { renderLoadWait(w, res) }); err != nil {
		return err
	}
	if res.Status == implement.WaitTimedOut {
		// Standard output stays one document under --json, so its closing line goes
		// to standard error there.
		if asJSON {
			fmt.Fprintln(errOut, timedOutLine(res))
		}
		return &exitError{Code: 1}
	}
	if res.Status == implement.WaitGaveUp {
		if asJSON {
			fmt.Fprintln(errOut, gaveUpLine(res))
		}
		return &exitError{Code: 1}
	}
	// Said on standard output beside the open line, and on standard error
	// under --json, so that stays one document.
	if asJSON {
		sayReleaseSlowed(errOut, res)
	} else {
		sayReleaseSlowed(out, res)
	}
	if len(command) == 0 {
		return nil
	}
	unmark := func() {}
	if res.Unmark != nil {
		unmark = res.Unmark
	}
	stopWatch := func() {}
	if !res.Asked && res.Hold != nil && res.Hold.Form == implement.HoldCommand {
		stopWatch = startQuietWatch(errOut, *res.Hold, res.HoldGates)
	}
	var env []string
	if narrow {
		env = implement.NarrowEnv(os.Environ())
	}
	var code int
	var runErr error
	if target, _ := cmd.Flags().GetString(beforeWallFlag); target != "" {
		code, runErr = runBeforeTheWall(cmd, target, env, errOut)
	}
	if runErr == nil && code == 0 {
		code, runErr = runGatedTest(cmd, command, env, errOut, unmark)
	}
	unmark()
	// The whole run's marker goes with its command, whatever the hold's form:
	// above one slot the hold is a settle hold, never released here.
	if res.EndMark != nil {
		res.EndMark()
	}
	if !res.Asked && res.Hold != nil && res.Hold.Form == implement.HoldCommand {
		home, _ := abcdhome.MachineHome()
		if err := implement.ReleaseWaitHold(home, *res.Hold); err != nil {
			fmt.Fprintf(errOut, "abcd implement load --wait: the hold %s could not be released (%v); it lapses once this process is gone\n",
				abcdhome.Display(implement.HoldFileName(res.Hold.Gate)), err)
		}
	}
	// The watch is stopped only after the hold is released: a look in flight
	// can take a slow ps run, and the slot is not kept for it.
	stopWatch()
	if runErr != nil {
		return &exitError{Code: 127, Msg: "abcd implement load --wait: the command could not be started: " + runErr.Error()}
	}
	if code != 0 {
		return &exitError{Code: code}
	}
	return nil
}

// startHoldRenewal renews the caller's own reservations while the waiter
// waits and while its command runs, so a reservation made by hand does not
// lapse while its preflight waits its turn (iss-2610170926295770): from the
// checkout the waiter runs in, at once and then every loadRenewEvery, it
// renews each of this person's live reservations that is half through its
// lease and whose latest commit this copy pushed (claim.RenewDue), and says
// each renewal on w. A renewal that fails, or a reservation left unrenewed,
// is said once until it succeeds, and the wait goes on.
//
// On the same rounds it renews the due reservation of each run the checkout
// serves (loop.RenewRuns; iss-2610261837062463, dcn-2610291352512058): a run
// in progress living in it, or in a sibling worktree with a lane whose
// worktree it is, so a build whose implementer holds its stage for hours,
// its go test and make preflight queued and running here, keeps its
// reservation with no step to renew it. Each run's renewal is said on w, and
// one that fails, or finds the reservation another's, is said once until
// what is said of it changes. Neither renews a hold a drive left to lapse
// (claim.LeaveToLapse): the kept hold of a run whose stop could not be applied,
// or of a lane a drive set aside, lapses at the lease that stood when it was
// left, whatever this waiter runs.
//
// It runs beside the gate, never in it: the gate's looks, its order and its
// open neither wait on a renewal nor read one. Stop starts no further round
// and waits, for at most loadRenewStopWait (a few seconds), for a round in
// flight to finish and be said (dcn-2610292238191496, dcn-2610300422481486);
// past that bound whatever the round says is dropped, a renewal it pushed
// included, rather than keep the waiter, read as queued, holding every other
// gate shut. Stop may be called more than once. Outside a checkout there is
// nothing to renew.
func startHoldRenewal(w io.Writer) (stop func()) {
	cwd, err := os.Getwd()
	if err != nil {
		return func() {}
	}
	root, err := gitutil.CheckoutRoot(cwd, "the reservations")
	if err != nil {
		return func() {}
	}
	var mu sync.Mutex
	stopped := false
	say := func(format string, a ...any) {
		mu.Lock()
		defer mu.Unlock()
		if !stopped {
			fmt.Fprintf(w, format, a...)
		}
	}
	// The seams are read here, once, so the goroutine reads no shared state.
	renew, renewRuns, every, round, stopWait := loadRenew, loadRenewRuns, loadRenewEvery, loadRenewRound, loadRenewStopWait
	done, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(every)
		defer tick.Stop()
		failed := map[string]bool{}
		runSaid := map[string]string{}
		// The round's own fault, said once while it stands: a sibling pass
		// holding the copy's renewal lock is not a view that could not be read.
		const (
			noFault = iota
			busy
			viewFailed
		)
		fault := noFault
		for {
			got, err := renew(root)
			now := noFault
			switch {
			case errors.Is(err, claim.ErrRenewalBusy):
				now = busy
			case err != nil:
				now = viewFailed
			}
			switch {
			case now == fault:
			case now == busy:
				say("abcd implement load --wait: renewed nothing this round, since %v; the wait goes on\n", err)
			case now == viewFailed:
				say("abcd implement load --wait: could not read the reservations to renew them (%v); the wait goes on\n", err)
			}
			fault = now
			for _, r := range got {
				switch {
				case r.Err != nil && !failed[r.Record]:
					say("abcd implement load --wait: could not renew your reservation on %s (%v); the wait goes on\n", r.Record, r.Err)
				case r.Err == nil:
					say("abcd implement load --wait: renewed your reservation on %s, half its lease having passed while this waits, until %s\n",
						r.Record, r.Until.UTC().Format(time.RFC3339))
				}
				failed[r.Record] = r.Err != nil
			}
			for _, r := range renewRuns(root) {
				note := termsafe.Sanitize(fsutil.RedactHome(r.Note))
				key := r.Root + "\x00" + r.RunID
				if r.Renewed || runSaid[key] != note {
					say("abcd implement load --wait: run %s: %s\n", termsafe.Sanitize(r.RunID), note)
				}
				runSaid[key] = note
				if r.Renewed {
					delete(runSaid, key)
				}
			}
			if round != nil {
				round()
			}
			select {
			case <-done:
				return
			case <-tick.C:
			}
			// A tick and the stop can be ready at once, and select picks
			// either: the stop wins, so no round starts after it.
			select {
			case <-done:
				return
			default:
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			wait := time.NewTimer(stopWait)
			defer wait.Stop()
			select {
			case <-finished:
			case <-wait.C:
			}
			mu.Lock()
			stopped = true
			mu.Unlock()
		})
	}
}

// startQuietWatch looks at the holder's own process tree every
// loadQuietEvery while its command runs (implement.HoldWatch), and says on w,
// once each time it goes quiet, when the tree has used little CPU for
// implement.QuietSpan while others queue at any gate it holds, so the command's owner
// sees it beside the command's output and can judge whether it is still
// working. It never stops the command: that is the owner's to do.
func startQuietWatch(w io.Writer, h implement.WaitHolder, gates []string) (stop func()) {
	if len(gates) == 0 {
		gates = []string{h.Gate}
	}
	hw := &implement.HoldWatch{Read: loadReader, ReadArgs: loadArgsReader, Now: loadNow,
		Self: machineload.Self{PID: h.PID, UID: uint32(os.Geteuid())}, Gates: gates}
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(loadQuietEvery)
		defer tick.Stop()
		said := false
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			quiet, waiting := hw.Look()
			tell := quiet > 0 && len(waiting) > 0
			if tell && !said {
				fmt.Fprintf(w, "abcd implement load --wait: this command (pid %d%s) has held the %s for %s using little CPU (under %s of a core for the last %s) while %s for it; if it is stuck, stop it by its own pid: the load gate never stops it\n",
					h.PID, inCheckout(termsafe.Sanitize(h.Dir)), slotName(h.Gate), loadNow().Sub(h.Opened).Round(time.Minute), shareText(implement.QuietShare),
					quiet.Round(time.Minute), pidsText(waiting, "another waiter queues", "waiters queue"))
			}
			said = tell
		}
	}()
	return func() {
		close(done)
		<-finished
	}
}

// slotName names the slot a hold at gate takes.
func slotName(gate string) string {
	if gate == implement.GateRace {
		return "race slot"
	}
	return "test slot"
}

// inCheckout is ", <dir>" after a pid, or nothing when dir is unknown.
func inCheckout(dir string) string {
	if dir == "" {
		return ""
	}
	return ", " + dir
}

// seconds is a count of seconds as a duration.
func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// shareText is a share of one core as a percentage.
func shareText(share float64) string {
	return strconv.FormatFloat(share*100, 'f', -1, 64) + "%"
}

// sharedStderr is the waiter's standard error as the gated command and the
// renewal's messages share it while the command runs. A file is passed to the
// command as it is, so the command writes to it directly, a terminal staying
// one. Any other writer is wrapped so each write holds a lock: the command's
// output is then copied into it by a goroutine of exec's, and a
// bytes.Buffer's own copy (ReadFrom) would drop every renewal message written
// while the command ran.
func sharedStderr(w io.Writer) io.Writer {
	if _, ok := w.(*os.File); ok {
		return w
	}
	return &lockedWriter{w: w}
}

// lockedWriter serializes the writes to w.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// gatedProgram is the program the gated command starts: name as given when it
// is a path, and otherwise the PATH lookup held to the in-checkout rule
// (tools.LookPath, from the working directory), so a program found by name
// inside the working tree the waiter runs from, or any tree around it, is
// refused with tools.ErrInsideWorkingTree and never run. The path it returns
// is what starts, so a make started this way names itself by that path.
func gatedProgram(name string) (string, error) {
	if strings.ContainsRune(name, os.PathSeparator) {
		return name, nil
	}
	return tools.LookPath(name, "")
}

// waitFlag is the waiter's flag as its messages name it.
func waitFlag(race bool) string {
	if race {
		return "--race-gate"
	}
	return "--wait"
}

// runGated runs the gated command with the verb's own streams, standard
// error as stderr gives it (sharedStderr), and returns its exit code; the error is a command that could not be started. A SIGINT or
// SIGTERM to the waiter is forwarded to the command, and the waiter goes on
// waiting for it: a waiter that died first would orphan the command, whose
// hold then reads as a dead holder's, and the next waiter would be admitted
// beside the orphan. A command killed by signal N returns 128+N, as a shell
// reports it, so a command stopped by SIGTERM never reads as one that failed
// with 1. started is called once the command has started, to stop the
// waiter's mark (implement.WaitResult.Unmark). The caller releases the hold
// once this returns.
func runGated(cmd *cobra.Command, command, env []string, stderr io.Writer, started func()) (int, error) {
	bin, err := gatedProgram(command[0])
	if err != nil {
		return 0, err
	}
	// A program that cannot be started is said as that before it is under a
	// wall, whose own program would start and then fail.
	if _, err := exec.LookPath(bin); err != nil {
		return 0, err
	}
	argv, env, protected, err := protectGated(cmd, append([]string{bin}, command[1:]...), env, stderr)
	if err != nil {
		return 0, err
	}
	return startGated(cmd, argv, env, protected, stderr, started)
}

// startGated starts argv on the gate's own streams, passes it the signals the
// gate gets, and gives its exit status, 128 and the signal for one that ended
// on a signal. protected says the write protection is around it.
func startGated(cmd *cobra.Command, argv, env []string, protected bool, stderr io.Writer, started func()) (int, error) {
	c := exec.Command(argv[0], argv[1:]...)
	c.Env = env
	// The command writes to the stream beneath a --json stdout's next-steps
	// wrapper (next_steps.go), so a terminal or a file reaches it directly, as
	// it did before the wrapper existed.
	c.Stdin, c.Stdout, c.Stderr = cmd.InOrStdin(), plainStdout(cmd.OutOrStdout()), stderr
	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigs)
	if err := c.Start(); err != nil {
		return 0, err
	}
	started()
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	var err error
wait:
	for {
		select {
		case sig := <-sigs:
			_ = c.Process.Signal(sig)
		case err = <-done:
			break wait
		}
	}
	if err != nil && protected {
		fmt.Fprintln(stderr, protectedFailureNote)
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exit):
		if code := exit.ExitCode(); code > 0 {
			return code, nil
		}
		if sig, ok := procgroup.Signalled(exit.ProcessState); ok {
			return 128 + int(sig), nil
		}
		return 1, nil
	default:
		return 0, err
	}
}

// renderLoadWait writes the waiter's closing line.
func renderLoadWait(w io.Writer, res implement.WaitResult) {
	waited := (time.Duration(res.WaitedS * float64(time.Second))).Round(time.Second)
	switch res.Status {
	case implement.WaitSkipped, implement.WaitUnchecked:
		fmt.Fprintf(w, "load gate open without waiting: %s\n", res.Reason)
	case implement.WaitTimedOut:
		// The last line, in words a pipe cannot lose: on 2026-11-04 builders'
		// `| tail` hid the exit code and they read this as still running.
		if res.Malformed != "" {
			fmt.Fprintf(w, "LOAD CHECK SETTINGS UNUSABLE: %s: %s; the wait limit took its default\n", implement.LimitsFileDisplay, res.Malformed)
		}
		fmt.Fprintln(w, timedOutLine(res))
		return
	case implement.WaitGaveUp:
		fmt.Fprintln(w, gaveUpLine(res))
		return
	case implement.WaitOpen:
		if res.Gate == implement.GateRace && res.Slots <= 1 {
			if len(res.WaitedOn) == 0 {
				fmt.Fprintf(w, "race gate open at once: %s\n", res.Reason)
			} else {
				fmt.Fprintf(w, "race gate open after %s: %s\n", waited, res.Reason)
			}
			break
		}
		hold := "the hold its own caller took stands"
		if h := res.Hold; h != nil {
			if h.Form == implement.HoldCommand {
				hold = fmt.Sprintf("held until the command starts its own race run or exits, at most %s", h.Until.Sub(h.Opened).Round(time.Second))
			} else {
				hold = fmt.Sprintf("held for %s", h.Until.Sub(h.Opened).Round(time.Second))
			}
		}
		gate, clear := "load gate", "no other go test -race run, make preflight or waiter ahead is live"
		switch {
		case res.Gate == implement.GateRace && res.RaceRunsLimit > 1:
			gate, clear = "race gate", fmt.Sprintf("fewer than %d go test -race runs of your account (%s) and none of another account's are live, and no race waiter is ahead", res.RaceRunsLimit, raceRunsSettingText(res))
		case res.Gate == implement.GateRace:
			gate, clear = "race gate", "no other go test -race run or race waiter ahead is live"
		case res.Gate == implement.GateNarrow:
			gate, clear = "narrow gate", fmt.Sprintf("fewer than %d narrow runs are running or queued ahead", res.NarrowRuns)
		case res.Slots > 1:
			clear = fmt.Sprintf("fewer than %d other preflights or gated commands are running (%s) and no waiter is queued ahead", res.Slots, slotsText(res))
		}
		fmt.Fprintf(w, "%s open after %s: load %.1f is below %s (%s), and %s; %s, so one waiter starts at a time\n",
			gate, waited, res.Load, num(res.WaitLoad), waitLimitText(res), clear, hold)
	}
	if res.Malformed != "" {
		fmt.Fprintf(w, "LOAD CHECK SETTINGS UNUSABLE: %s: %s; the wait limit took its default\n", implement.LimitsFileDisplay, res.Malformed)
	}
}

// The words a load or race gate's closing line opens with when it ends with
// nothing run: a wait that timed out, and a preflight's wait that gave up its
// place. The help text promises them, and a drive reads them in a preflight's
// output to tell a gate that gave up inside the preflight's recipe from a
// failing check (preflightRunError).
const (
	loadGateTimedOutMark = "LOAD GATE TIMED OUT"
	loadGateGaveUpMark   = "LOAD GATE: GAVE UP"
)

// timedOutLine is a timed-out wait's closing line. A race gate whose clock
// was paused says for how much of the wait.
func timedOutLine(res implement.WaitResult) string {
	waited := seconds(res.WaitedS).Round(time.Second)
	paused := ""
	if res.PausedS > 0 {
		paused = fmt.Sprintf(" (%s of it paused while the race queue ahead progressed)", seconds(res.PausedS).Round(time.Second))
	}
	on := waitConditions(res)
	if res.Asked && len(res.Still) == 0 {
		on = cmp.Or(res.Reason, "the gate outside the fence did not answer")
	}
	return fmt.Sprintf(loadGateTimedOutMark+" after %s%s: exit 1, nothing ran: %s", waited, paused, on)
}

// gaveUpLine is the closing line of a preflight's wait that gave up its place
// because its checkout changed since the run began.
func gaveUpLine(res implement.WaitResult) string {
	waited := seconds(res.WaitedS).Round(time.Second)
	return fmt.Sprintf(loadGateGaveUpMark+" after %s: %s, so this run could not mint a receipt; exit 1, nothing ran and its place in the queue is free", waited, res.GaveUp)
}

// raceClockText says, on a race gate's waiting line, whether its timeout's
// clock is paused because the race queue ahead is progressing, or runs, and
// how much of the timeout it has counted (implement.WaitResult.Progress and
// AtCeiling: a progressing queue at the ceiling no longer pauses it), so a
// person reading the log sees why the wait has not timed out. It says nothing
// at another gate or with no timeout.
func raceClockText(res implement.WaitResult, timeout time.Duration) string {
	if res.Gate != implement.GateRace || timeout <= 0 {
		return ""
	}
	counted := seconds(res.WaitedS - res.PausedS).Round(time.Second)
	paused := seconds(res.PausedS).Round(time.Second)
	if res.Progress {
		return fmt.Sprintf("; the race queue ahead is progressing, so the timeout's clock is paused: %s of the %s timeout counted, %s paused, %s at most in all",
			counted, timeout, paused, implement.WaitRaceCeilingFactor*timeout)
	}
	text := fmt.Sprintf("; nothing ahead is progressing, so the timeout's clock runs: %s of the %s timeout counted", counted, timeout)
	if res.AtCeiling {
		text = fmt.Sprintf("; the race queue ahead is progressing, but the wait has reached its %s ceiling, so the timeout's clock runs: %s of the %s timeout counted",
			implement.WaitRaceCeilingFactor*timeout, counted, timeout)
	}
	if paused > 0 {
		text += fmt.Sprintf(", %s paused before", paused)
	}
	return text
}

// runSlotsText is ", and the gate admits N at once (lowered for this run;
// ...)" when this run lowered the preflights' count, "" otherwise.
func runSlotsText(res implement.WaitResult) string {
	if res.SlotsSource != implement.SlotsRun {
		return ""
	}
	return ", and the gate admits " + slotsText(res)
}

// waitConditions names what holds the gate shut.
func waitConditions(res implement.WaitResult) string {
	var parts []string
	for _, c := range res.Still {
		switch c {
		case implement.WaitOnLoad:
			part := fmt.Sprintf("load %.1f is not below %s (%s)", res.Load, num(res.WaitLoad), waitLimitText(res))
			if len(res.UngatedTests) > 0 {
				part += ", with " + pidsText(res.UngatedTests, "a go test run outside the gate adding to it",
					"go test runs outside the gate adding to it")
			}
			parts = append(parts, part)
		case implement.WaitOnRaceRun:
			pids := make([]string, len(res.RaceRuns))
			for i, p := range res.RaceRuns {
				pids[i] = strconv.Itoa(p)
			}
			what := "a go test -race run is live (pid "
			if len(pids) > 1 {
				what = fmt.Sprintf("%d go test -race runs are live (pids ", len(pids))
			}
			part := what + strings.Join(pids, ", ") + ")"
			switch {
			case res.RaceRunsFull:
				part += fmt.Sprintf(", and your account's race runs fill the %d at once %s", res.RaceRunsLimit, raceRunsSettingText(res))
			case res.RaceRunsElsewhere:
				part += fmt.Sprintf(", and another account's race run counts whatever %s says", implement.RaceRunsKey)
			}
			parts = append(parts, part)
		case implement.WaitOnPreflight:
			parts = append(parts, pidsText(res.Preflights, "another make preflight is running", "make preflights are running")+runSlotsText(res))
		case implement.WaitOnWaiter:
			if res.Gate == implement.GateNarrow {
				limit := strconv.Itoa(res.NarrowRuns)
				if res.NarrowSource == implement.SlotsRun {
					limit += " (" + runLoweredText(implement.NarrowRunsKey) + ")"
				}
				parts = append(parts, fmt.Sprintf("the narrow runs' limit of %s is taken: %s", limit,
					pidsText(res.Waiters, "a narrow run is running or queued ahead", "narrow runs are running or queued ahead")))
				break
			}
			parts = append(parts, waitersText(res.Waiters, res.RunningWaiters)+runSlotsText(res))
		case implement.WaitOnWholeRun:
			parts = append(parts, pidsText(res.Overdue, "a whole run has waited past its turn with a slot free", "whole runs have waited past their turn with a slot free")+
				fmt.Sprintf(", so this narrow run stands aside, at most %s", implement.WaitNarrowYieldCap))
		case implement.WaitOnLock:
			if h := res.Holder; h != nil {
				part := fmt.Sprintf("another waiter holds the gate (pid %d, until %s at the latest)", h.PID, h.Until.Local().Format("15:04:05"))
				if q := res.Quiet; q != nil && q.PID == h.PID {
					part += fmt.Sprintf("; the holder (pid %d%s) has held the %s for %s using little CPU (under %s of a core for the last %s); if it is yours and stuck, stop it by its own pid",
						q.PID, inCheckout(q.Checkout), slotName(h.Gate), seconds(q.HeldS).Round(time.Minute), shareText(implement.QuietShare), seconds(q.QuietS).Round(time.Minute))
				}
				parts = append(parts, part)
			} else {
				parts = append(parts, "another waiter is taking the gate")
			}
		case implement.WaitOnRelease:
			parts = append(parts, releaseWaitText(res))
		case implement.WaitOnMemory:
			if m := res.Memory; m != nil {
				parts = append(parts, m.WaitText())
			} else {
				parts = append(parts, "memory pressure is at or above the floor")
			}
		case implement.WaitOnUnreadable:
			why := "the machine's load or process table could not be read"
			if res.Reason != "" {
				why += " (" + res.Reason + ")"
			}
			parts = append(parts, why)
		}
	}
	if len(parts) > 0 && len(res.Holders) > 0 {
		parts = append(parts, "holding: "+holdersText(res.Holders))
	}
	return strings.Join(parts, "; ")
}

// holdersText names each holder ahead with its age and its tree's CPU over
// the last span, or that this waiter has not watched it a span yet. A holder
// marked quiet (implement.GateHolder.Quiet) says so in place of `using`, so a
// stalled run reads as one whatever form its hold takes: above one slot a
// run that is not a race run holds its slot under the settle hold, and the
// quiet notice, which speaks of a command hold, never comes for it.
func holdersText(hs []implement.GateHolder) string {
	list := make([]string, len(hs))
	for i, h := range hs {
		cpu := "not yet measured"
		switch {
		case h.Measured && h.Quiet:
			cpu = fmt.Sprintf("quiet: %.0f%% of a core over the last %s", h.CPU*100, implement.QuietSpan)
		case h.Measured:
			cpu = fmt.Sprintf("using %.0f%% of a core over the last %s", h.CPU*100, implement.QuietSpan)
		}
		list[i] = fmt.Sprintf("pid %d for %s, %s", h.PID, seconds(h.AgeS).Round(time.Second), cpu)
	}
	return strings.Join(list, "; ")
}

// pidsText names pids after one or, for several, a count and many.
func pidsText(pids []int, one, many string) string {
	if len(pids) > 1 {
		return fmt.Sprintf("%d %s (%s)", len(pids), many, pidList(pids))
	}
	return one + " (" + pidList(pids) + ")"
}

// waitersText names the waiters ahead at a gate of whole runs, saying which
// are only queued and which, those in running, run their command: a queued run
// read as running hid where a wait's time went (iss-2612042056121798). The
// drive reads the lines for their count (loop.GateNoteForTest).
func waitersText(waiters, running []int) string {
	queued := slices.DeleteFunc(slices.Clone(waiters), func(p int) bool { return slices.Contains(running, p) })
	switch {
	case len(running) == 0:
		return pidsText(queued, "another waiter is ahead in the queue", "waiters are ahead in the queue")
	case len(queued) == 0:
		return pidsText(running, "another waiter is ahead, running its command", "waiters are ahead, running their commands")
	}
	what := "running its command"
	if len(running) > 1 {
		what = "running their commands"
	}
	return fmt.Sprintf("%d waiters are ahead: %d in the queue (%s), %d %s (%s)",
		len(waiters), len(queued), pidList(queued), len(running), what, pidList(running))
}

// pidList is "pid 5" or "pids 5, 7".
func pidList(pids []int) string {
	list := make([]string, len(pids))
	for i, p := range pids {
		list[i] = strconv.Itoa(p)
	}
	if len(pids) > 1 {
		return "pids " + strings.Join(list, ", ")
	}
	return "pid " + strings.Join(list, ", ")
}

// slotsText says how many preflights the first gate admits at once, and
// where that was set.
func slotsText(res implement.WaitResult) string {
	switch res.SlotsSource {
	case implement.SlotsRun:
		return fmt.Sprintf("%d at once (%s)", res.Slots, runLoweredText(implement.PreflightSlotsKey))
	case implement.SlotsEnv:
		return fmt.Sprintf("%d at once, set by %s", res.Slots, implement.PreflightSlotsEnv)
	case implement.SlotsMachine:
		return fmt.Sprintf("%d at once, set as %s in %s", res.Slots, implement.PreflightSlotsKey, abcdhome.Display("config.json"))
	}
	return fmt.Sprintf("%d at once", res.Slots)
}

// runLoweredText is the note a limit lowered for this run carries (abcd
// implement load limit), naming the command that puts the person's own value
// back, so a value a session left behind is found from the waiting line.
func runLoweredText(key string) string {
	return "lowered for this run; abcd implement load limit " + key + " --reset"
}

// raceRunsSettingText says where the race runs' count was set.
func raceRunsSettingText(res implement.WaitResult) string {
	if res.RaceRunsSource == implement.SlotsRun {
		return "(" + runLoweredText(implement.RaceRunsKey) + ")"
	}
	if res.RaceRunsSource == implement.SlotsEnv {
		return "set by " + implement.RaceRunsEnv
	}
	return fmt.Sprintf("set as %s in %s", implement.RaceRunsKey, abcdhome.Display("config.json"))
}

// waitLimitText says where the wait limit came from.
func waitLimitText(res implement.WaitResult) string {
	if res.LimitSource == implement.LimitsFile {
		return "set in " + implement.LimitsFileDisplay
	}
	return fmt.Sprintf("%d x %d online cores", machineload.DefaultWaitFactor, res.Cores)
}

// renderLoad writes the check's report.
func renderLoad(w io.Writer, res implement.LoadResult) {
	if res.Limits != nil && res.Limits.Malformed != "" {
		sep := ": "
		if strings.HasPrefix(res.Limits.Malformed, "line ") {
			sep = " "
		}
		fmt.Fprintf(w, "LOAD CHECK SETTINGS UNUSABLE: %s%s%s; using the defaults for every limit: %d min, load %s (%d x %s)\n",
			implement.LimitsFileDisplay, sep, res.Limits.Malformed, res.Limits.StrayMinutes,
			num(res.Limits.ExtremeLoad), machineload.DefaultExtremeFactor, coresText(res))
	}
	switch res.Status {
	case implement.LoadSkipped:
		fmt.Fprintf(w, "load check (%s): %s\n", res.Site, res.Reason)
	case implement.LoadOK:
		fmt.Fprintf(w, "load check (%s): nothing to warn about; load %.1f on %s\n", res.Site, res.Load.One, coresText(res))
	case implement.LoadUnchecked:
		if res.Load == nil {
			fmt.Fprintf(w, "LOAD CHECK UNAVAILABLE (%s): %s; carrying on without checking the machine's load\n", res.Site, res.Reason)
			break
		}
		fmt.Fprintf(w, "LOAD CHECK UNAVAILABLE (%s): %s; carrying on without checking for stray programs; load %.1f on %s\n",
			res.Site, res.Reason, res.Load.One, coresText(res))
	case implement.LoadWarning:
		renderLoadWarning(w, res)
	}
	fmt.Fprint(w, res.Disk.WarningText(res.Site))
	fmt.Fprint(w, res.Memory.WarningText(res.Site))
	if res.MemoryNote != "" {
		fmt.Fprintf(w, "memory check (%s): %s\n", res.Site, res.MemoryNote)
	}
	if res.RunLog.Error != "" {
		fmt.Fprintf(w, "could not write the load warning to the run log: %s; the warning above stands\n", res.RunLog.Error)
	}
}

// renderLoadWarning writes the warning block. It is a pure function of the facts
// a `load` event carries, so a logged event renders exactly what was printed.
func renderLoadWarning(w io.Writer, res implement.LoadResult) {
	stray := slices.Contains(res.Triggers, machineload.TriggerStray)
	extreme := slices.Contains(res.Triggers, machineload.TriggerExtreme)
	lim := res.Limits
	if lim == nil {
		lim = &implement.LoadLimits{}
	}
	strayLimit := fmt.Sprintf("%d min", lim.StrayMinutes)
	if lim.StrayFromFile {
		strayLimit += " (set in " + implement.LimitsFileDisplay + ")"
	}

	if stray {
		fmt.Fprintf(w, "LOAD WARNING (%s): programs that are not abcd's tests are keeping this machine busy.\n", res.Site)
	} else {
		fmt.Fprintf(w, "LOAD WARNING (%s): this machine's load is above the extreme limit.\n", res.Site)
	}
	if res.Reason != "" {
		fmt.Fprintf(w, "  Only the load was checked: %s.\n", res.Reason)
	}
	if len(res.OwnStrays) > 0 {
		fmt.Fprintf(w, "  Your programs at nearly all the CPU they can get, for over %s:\n", strayLimit)
		width := 0
		for _, s := range res.OwnStrays {
			width = max(width, len(s.Name))
		}
		for _, s := range res.OwnStrays {
			fmt.Fprintf(w, "    %-*s    pid %d  group %d  running %s  CPU %d%% of a core\n",
				width, s.Name, s.PID, s.PGID, ageText(s.AgeS), s.CPUPct)
		}
		if res.OwnStraysMore > 0 {
			fmt.Fprintf(w, "    and %d more\n", res.OwnStraysMore)
		}
		if res.NamesWithheld {
			fmt.Fprintln(w, "  Their names are withheld: the private banned-names layer could not be read.")
		}
	}
	if len(res.Remedy) > 0 {
		fmt.Fprintln(w, "  To stop them, if you did not mean to leave them running, check each target first:")
		for _, r := range res.Remedy {
			if r.Form == machineload.RemedyGroup {
				pids := make([]string, len(r.PIDs))
				for i, p := range r.PIDs {
					pids[i] = strconv.Itoa(p)
				}
				fmt.Fprintf(w, "    pgrep -g %d        lists only %s, then:  kill -- -%d\n", r.PGID, strings.Join(pids, " "), r.PGID)
				continue
			}
			why := ""
			switch r.Why {
			case machineload.WhyMixedGroup:
				why = "   (its group holds other programs)"
			case machineload.WhyCallersGroup:
				why = "   (its group is the one this check runs in)"
			}
			fmt.Fprintf(w, "    ps -o pid=,comm= -p %d   still shows it, then:  kill %d%s\n", r.PID, r.PID, why)
		}
		fmt.Fprintln(w, "  Never by pattern (pkill -f, killall): a pattern also matches other sessions' programs.")
	}
	if res.OtherStrays.Count > 0 {
		fmt.Fprintf(w, "  Other accounts: %d programs at nearly all the CPU they can get, for over %s, using about %.1f cores.\n",
			res.OtherStrays.Count, strayLimit, res.OtherStrays.Cores)
	}
	if res.Load != nil {
		// What one program can get at this load, said only when it is under a
		// core, so a stray at 40% of a core reads as the whole of its share.
		fair := machineload.FairShare(machineload.Snapshot{Load1: res.Load.One, HasLoad: true, Cores: res.Cores})
		share := ""
		if stray && fair < 1 {
			share = fmt.Sprintf("a program can get about %d%% of a core", int(math.Round(fair*100)))
		}
		if extreme {
			derivation := fmt.Sprintf("%d x %s", machineload.DefaultExtremeFactor, coresText(res))
			if lim.ExtremeFromFile {
				derivation = "set in " + implement.LimitsFileDisplay
			}
			fmt.Fprintf(w, "  Load %.1f over 1 min (%.1f over 5, %.1f over 15) is above the extreme limit of %s (%s).\n",
				res.Load.One, res.Load.Five, res.Load.Fifteen, num(lim.ExtremeLoad), derivation)
			if share != "" {
				fmt.Fprintf(w, "  At that load %s.\n", share)
			}
		} else if share != "" {
			fmt.Fprintf(w, "  Load %.1f on %s: %s.\n", res.Load.One, coresText(res), share)
		} else {
			fmt.Fprintf(w, "  Load %.1f on %s.\n", res.Load.One, coresText(res))
		}
	}
	if len(res.OwnStrays) > 0 {
		fmt.Fprintln(w, "abcd carries on; stopping them is your call.")
	} else {
		fmt.Fprintln(w, "abcd carries on.")
	}
}

// coresText names the core count and where it came from.
func coresText(res implement.LoadResult) string {
	if res.CoresSource == implement.CoresRuntime {
		return fmt.Sprintf("%d cores (the online count could not be read)", res.Cores)
	}
	return fmt.Sprintf("%d online cores", res.Cores)
}

// ageText renders an age as the warning prints it: days and hours, hours and
// minutes, or minutes.
func ageText(secs int64) string {
	d := time.Duration(secs) * time.Second
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd %02dh", int(d/(24*time.Hour)), int(d%(24*time.Hour)/time.Hour))
	case d >= time.Hour:
		return fmt.Sprintf("%dh %02dm", int(d/time.Hour), int(d%time.Hour/time.Minute))
	default:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	}
}

// num prints a limit without trailing zeros: 64, 80.5.
func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
