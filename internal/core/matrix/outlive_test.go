//go:build unix

package matrix

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// Nothing a run started outlives it (spc-2612160118357936 step 4): abcd killed
// outright, which it cannot catch, leaves neither a harness nor what the
// harness started, whichever of the run's work it was in the middle of.

// The helper process's environment: what it is in the middle of when it is
// killed, and the folder it and its harness write their process ids in.
const (
	outliveWhatEnv = "ABCD_TEST_OUTLIVE"
	outliveDirEnv  = "ABCD_TEST_OUTLIVE_DIR"
)

// atWork is a harness that leaves a child in the background and works until it
// is killed, each having written its process id in dir.
func atWork(dir string) string {
	return "#!/bin/sh\n/bin/sleep 300 &\necho $! > '" + dir + "/child'\necho $$ > '" + dir + "/harness'\nexec /bin/sleep 300\n"
}

// claudeCell is a judge's dispatch through the runners' real cell mode: a
// reviewer routed to claude on the person's own layer, and on PATH a fake claude
// that runs script.
func claudeCell(t *testing.T, home, script string) cellDispatch {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("ANTHROPIC_API_KEY", "stand-in")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	machine := abcdhome.Path(home, "config.json")
	if err := os.MkdirAll(filepath.Dir(machine), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(machine, []byte(`{"roles":{"ruthless-reviewer":{"runner":"claude"}},"runner":{"claude":{}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := runner.Load(layered.Roots{Repo: t.TempDir(), Home: home})
	if err != nil {
		t.Fatal(err)
	}
	return dispatchOn(c)
}

// TestOutliveHelperProcess is the abcd the next test kills, not a test of its
// own: it launches a run and is killed in the middle of what it was asked for.
func TestOutliveHelperProcess(t *testing.T) {
	dir := os.Getenv(outliveDirEnv)
	if dir == "" {
		t.Skip("run only as TestAbcdKilledOutrightLeavesNothingRunning's abcd")
	}
	var l *copyLauncher
	var run string
	switch os.Getenv(outliveWhatEnv) {
	case "a try":
		r, home, m, rec, _ := checkLab(t)
		awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}, KindCode)
		l, run = testLauncher(r, home, m, launchCell(t, home, atWork(dir))), rec.RunID
	case "a review":
		r, home, m, rec := seedLab(t)
		if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
			t.Fatal(err)
		}
		judge := claudeCell(t, home, atWork(dir))
		none := &reviewerCell{}
		l, run = testLauncher(r, home, m, func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			if req.Role != loopRole[RoleReviewer] {
				return none.dispatch(ctx, req, check)
			}
			return judge(ctx, req, check)
		}), rec.RunID
	case "the model server":
		r, home, m, rec := localLab(t, 1)
		awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: "local-a", Repeat: 1}, KindCode)
		script := strings.TrimPrefix(atWork(dir), "#!/bin/sh\n")
		l, run = testLauncher(r, home, m, (&fakeCell{entered: make(chan struct{}, 1), release: make(chan struct{})}).dispatch), rec.RunID
		l.server = func(CellPin) (*serverSpec, error) { return &serverSpec{argv: []string{"/bin/sh", "-c", script}}, nil }
	case "a reading":
		r, home, m, rec := laneLab(t, 1, 1, func(d string) string {
			return strings.Replace(d, `"concurrency": 1`, `"concurrency": 1, "experiment": {"limit_minutes": 60, "metrics": ["gpu_use"]}`, 1)
		})
		script := strings.TrimPrefix(atWork(dir), "#!/bin/sh\n")
		l, run = testLauncher(r, home, m, held(time.Hour)), rec.RunID
		l.gauges = func(tool machineload.Tool, _ func() machineload.Server) map[Metric]machineload.Gauge {
			return map[Metric]machineload.Gauge{MetricGPUUse: func(ctx context.Context) (machineload.Value, error) {
				_, err := tool(ctx, "/bin/sh", "-c", script)
				return machineload.Value{}, err
			}}
		}
	}
	_, err := l.launch(context.Background(), run, nil, nil)
	t.Fatalf("the launch ended before it was killed: %v", err)
}

// TestAbcdKilledOutrightLeavesNothingRunning: abcd killed with SIGKILL in the
// middle of a try, of a review, of a reading of the machine, and while a local
// model's server runs, leaves neither the program it started nor that program's child alive.
func TestAbcdKilledOutrightLeavesNothingRunning(t *testing.T) {
	for _, what := range []string{"a try", "a review", "the model server", "a reading"} {
		t.Run(what, func(t *testing.T) {
			dir := t.TempDir()
			log, err := os.Create(filepath.Join(dir, "log"))
			if err != nil {
				t.Fatal(err)
			}
			defer log.Close()
			// A launch killed outright leaves its run's folders closed to listing.
			tmp := t.TempDir()
			t.Cleanup(func() {
				_ = filepath.WalkDir(tmp, func(p string, e fs.DirEntry, _ error) error {
					if e != nil && e.IsDir() {
						_ = os.Chmod(p, 0o700)
					}
					return nil
				})
			})
			abcd := exec.Command(os.Args[0], "-test.run=^TestOutliveHelperProcess$", "-test.count=1")
			abcd.Env = append(os.Environ(), outliveWhatEnv+"="+what, outliveDirEnv+"="+dir, "TMPDIR="+tmp)
			abcd.Stdout, abcd.Stderr = log, log
			if err := abcd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = abcd.Process.Kill(); _ = abcd.Wait() })
			defer func() {
				if t.Failed() {
					said, _ := os.ReadFile(log.Name())
					t.Logf("the abcd it killed said:\n%s", said)
				}
			}()
			harness, child := readPid(t, filepath.Join(dir, "harness")), readPid(t, filepath.Join(dir, "child"))
			group, err := syscall.Getpgid(child)
			if err != nil || group == syscall.Getpgrp() {
				t.Fatalf("the harness's child is in group %d (%v), want one of the launch's own", group, err)
			}
			// A failing run leaves nothing of its own behind either.
			t.Cleanup(func() {
				if g, err := syscall.Getpgid(child); err == nil && g == group {
					_ = syscall.Kill(-group, syscall.SIGKILL)
				}
			})
			if err := abcd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = abcd.Wait()
			if !pidGone(harness) || !pidGone(child) {
				t.Errorf("abcd was killed in the middle of %s, and its harness (gone: %v) or the harness's child (gone: %v) lives on",
					what, !alive(harness), !alive(child))
			}
		})
	}
}

// runGroups is every process group the run records, by the work it was started
// for, and those of them with no end.
func runGroups(t *testing.T, r *gittest.Repo, m lab.Minted, run string) (all, open map[string][]groupRecord) {
	t.Helper()
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	all, open = map[string][]groupRecord{}, map[string][]groupRecord{}
	root := run + "/groups"
	var walk func(rel string)
	walk = func(rel string) {
		names, err := proc.ListState(rel)
		if errors.Is(err, fs.ErrNotExist) && rel == root {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			name, began := strings.CutSuffix(n, "."+groupBegan+".json")
			if !began {
				if !strings.HasSuffix(n, ".json") {
					walk(rel + "/" + n)
				}
				continue
			}
			raw, err := proc.ReadState(rel + "/" + n)
			if err != nil {
				t.Fatal(err)
			}
			var g groupRecord
			if err := jsonstrict.Decode(raw, &g); err != nil || g.Run != run || g.Leader <= 1 || g.StartedAt.IsZero() {
				t.Errorf("the group record %s/%s reads as %+v (%v)", rel, n, g, err)
			}
			what := strings.TrimPrefix(rel, root+"/")
			all[what] = append(all[what], g)
			if !slices.Contains(names, name+"."+groupEnded+".json") {
				open[what] = append(open[what], g)
			}
		}
	}
	walk(root)
	return all, open
}

// TestEachGroupIsOnTheRunsRecordsWhileItLives: while a local copy is at work the
// run's records name the leader of its harness's group and of its server's, each
// with the moment it started, as groups with no end; once the launch has ended
// every group it started has one, written by two lanes at once.
func TestEachGroupIsOnTheRunsRecordsWhileItLives(t *testing.T) {
	r, home, m, rec := laneLab(t, 1, 1)
	dir := t.TempDir()
	opened := filepath.Join(dir, "go")
	// Each copy's harness waits for the test to have read the records.
	script := fakeOpenCode(t.TempDir(), string(madeReceipt), openCodeStream(t), 0)
	script = strings.Replace(script, "#!/bin/sh\n", "#!/bin/sh\necho $$ >> '"+dir+"/harness'\nwhile [ ! -e '"+opened+"' ]; do /bin/sleep 0.05; done\n", 1)
	l := testLauncher(r, home, m, launchCell(t, home, script))
	l.server = func(pin CellPin) (*serverSpec, error) {
		return &serverSpec{argv: []string{"/bin/sh", "-c", "echo $$ > '" + dir + "/server'; exec /bin/sleep 300"}}, nil
	}
	type ended struct {
		res LaunchResult
		err error
	}
	done := make(chan ended, 1)
	began := time.Now()
	go func() {
		res, err := l.launch(context.Background(), rec.RunID, nil, nil)
		done <- ended{res, err}
	}()
	server := readPid(t, filepath.Join(dir, "server"))
	local := "copies/feature-a/local-a/1"
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		// One local copy and one remote one are at work at a concurrency of one.
		if raw, err := os.ReadFile(filepath.Join(dir, "harness")); err == nil && strings.Count(string(raw), "\n") == 2 {
			break
		}
	}
	_, open := runGroups(t, r, m, rec.RunID)
	raw, err := os.ReadFile(filepath.Join(dir, "harness"))
	if err != nil {
		t.Fatal(err)
	}
	leaders := map[int]bool{}
	for what, gs := range open {
		for _, g := range gs {
			leaders[g.Leader] = true
			if !alive(g.Leader) || g.StartedAt.Before(began) || g.StartedAt.After(time.Now()) {
				t.Errorf("%s is recorded under the leader %d, alive %v, started %s", what, g.Leader, alive(g.Leader), g.StartedAt)
			}
		}
	}
	for _, pid := range append(strings.Fields(string(raw)), strconv.Itoa(server)) {
		n, _ := strconv.Atoi(pid)
		if g, err := syscall.Getpgid(n); err != nil || !leaders[g] {
			t.Errorf("the process %s at work is in group %d (%v), which no open record names: %+v", pid, g, err, open)
		}
	}
	if len(open[local]) != 1 || len(open["servers/local-a"]) != 1 {
		t.Errorf("the open groups are %+v; want one for %s and one for its server", open, local)
	}
	if err := os.WriteFile(opened, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	all, open := runGroups(t, r, m, rec.RunID)
	if len(open) != 0 {
		t.Errorf("groups with no end once the launch ended: %+v", open)
	}
	for _, pin := range rec.Cells {
		if len(all["copies/feature-a/"+pin.Cell+"/1"]) == 0 {
			t.Errorf("no group of cell %s's copy is on record: %+v", pin.Cell, all)
		}
	}
}
