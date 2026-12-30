// Command check-tests runs one of make preflight's test stages from the
// repository's fixed check directory, replaying what Go's test cache holds for
// unchanged inputs, rerunning what is declared or found reading past it, and
// reporting how many it reused (internal/testreuse, itd-2611011325421304).
//
// Usage: check-tests [-fresh] [-cached-timeout <d>] [-protection-record <file>] [-budget <d>] [-lock-wait <d>] <stage> go test <flags> <packages>
//
// The recipe's go test command is written out after the stage, whole, so the
// recipe still says what the stage runs. It exits with go test's result, 2 for a
// recipe mistake and 3 when another check held the directory past -lock-wait or it
// was cancelled waiting, having run nothing. A stage that waited takes its -p and
// -timeout again from -budget, as cmd/test-parallelism prints them, since the
// recipe derived them before the wait, and a race stage goes back through the race
// gate, holding nothing, since another may have started meanwhile. It says the
// stage's checking time beside its reused line and, when make preflight names a
// clock (internal/testreuse's clock.go), notes it there apart from its waits. It is
// developer tooling, never part of a release.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/testreuse"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	wd, _ := os.Getwd()
	code := run(ctx, os.Args[1:], wd, checkHome(), os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// checkHome is the home the check directory lies under: the person's under a
// stage's, whose home is emptied before each preflight.
func checkHome() string {
	home, _ := abcdhome.MachineHome()
	return home
}

func run(ctx context.Context, args []string, wd, home string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check-tests", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fresh := fs.Bool("fresh", false, "reuse nothing, as a release cut does")
	cachedTimeout := fs.String("cached-timeout", "", "the -timeout of a line whose results are to be reused")
	proofRecord := fs.String("protection-record", "", "this run's record of the write proof; a run it calls proven, or partly proven, reuses only results of a run called the same")
	lockWait := fs.Duration("lock-wait", 4*time.Hour, "how long to wait for another check of this directory")
	budget := fs.Duration("budget", 0, "the stage's base package budget, to scale again after a wait")
	if err := fs.Parse(args); err != nil {
		return testreuse.ExitUsage
	}
	rest := fs.Args()
	if len(rest) < 3 || !slices.Equal(rest[1:3], []string{"go", "test"}) {
		fmt.Fprintln(stderr, "usage: check-tests [-fresh] [-cached-timeout <d>] [-protection-record <file>] [-budget <d>] [-lock-wait <d>] <stage> go test <flags> <packages>")
		return testreuse.ExitUsage
	}
	var afterWait func() (string, string, error)
	var raceGate func() error
	if *budget > 0 {
		afterWait = func() (string, string, error) {
			// The person's own counts, never the run-lowered ones the gate
			// admits by: a lower count would raise this stage's -p.
			slots, _, _, err := implement.PersonPreflightSlots(os.Getenv, home)
			if err != nil {
				slots = 1
			}
			p := implement.PreflightParallelism(os.Getenv, machineload.Read, slots)
			if rest[0] == "race" {
				// A race stage divides the cores among the live race runs
				// too, above one race run at a time (load.race_runs).
				raceRuns, _, err := implement.PersonRaceRuns(os.Getenv, home)
				if err != nil {
					raceRuns = 1
				}
				self := machineload.Self{PID: os.Getpid(), UID: uint32(os.Geteuid())}
				p = implement.PreflightRaceParallelism(os.Getenv, machineload.Read, machineload.ReadArgs, self, slots, raceRuns)
			}
			return strconv.Itoa(p), implement.PreflightTimeout(os.Getenv, machineload.Read, *budget).String(), nil
		}
		raceGate = func() error { return passRaceGate(ctx, wd, stdout, stderr) }
	}
	return testreuse.Run(ctx, testreuse.Config{
		Stage:         rest[0],
		Args:          rest[3:],
		Worktree:      wd,
		Home:          home,
		Stdout:        stdout,
		Stderr:        stderr,
		Fresh:         *fresh,
		CachedTimeout: *cachedTimeout,
		ProofRecord:   *proofRecord,
		LockWait:      *lockWait,
		AfterWait:     afterWait,
		RaceGate:      raceGate,
		Clock:         os.Getenv(testreuse.ClockEnv),
		Uid:           os.Geteuid(),
	})
}

// passRaceGate waits at abcd's race gate from the checkout wd, through the
// checkout's own abcd. go is found as the stage's go lines find it
// (testreuse): one PATH finds inside the checkout is not run.
func passRaceGate(ctx context.Context, wd string, stdout, stderr io.Writer) error {
	goBin, err := tools.LookPath("go", wd)
	if err != nil {
		return fmt.Errorf("the race gate: go was not run: %w", err)
	}
	args := []string{"run", "./cmd/abcd", "implement", "load", "--race-gate", "--timeout", "2h"}
	// The state make preflight recorded as it began (PreflightStateEnv), so
	// this race gate, like the recipe's, gives up once the checkout changed.
	if state := os.Getenv(implement.PreflightStateEnv); state != "" {
		args = append(args, "--preflight-state="+state)
	}
	gate := exec.CommandContext(ctx, goBin, args...)
	gate.Dir, gate.Stdout, gate.Stderr = wd, stdout, stderr
	if err := gate.Run(); err != nil {
		return fmt.Errorf("the race gate: %w", err)
	}
	return nil
}
