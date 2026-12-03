package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repoRoot is the module root as this test's working directory reaches it.
var repoRoot = filepath.Join("..", "..")

// suiteLegs is how many shards ci.yml's matrix and release.yml's jobs run; lint's
// TestMacOSSuiteShardsCoverTheModule holds the workflows to their own count.
const suiteLegs = 5

// moduleLister lists the module's packages as the job does, once per test.
func modulePackages(t *testing.T) []string {
	t.Helper()
	pkgs, err := goList(repoRoot)
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	if len(pkgs) < 50 {
		t.Fatalf("go list named %d packages; the module holds far more, so the listing lost its shape", len(pkgs))
	}
	return pkgs
}

// packagesOf is each shard's packages, in shard order.
func packagesOf(shards []shard) [][]string {
	out := make([][]string, len(shards))
	for i, s := range shards {
		out[i] = s.pkgs
	}
	return out
}

// sameShards reports whether two assignments are the same, part for part.
func sameShards(a, b []shard) bool {
	return slices.EqualFunc(a, b, func(x, y shard) bool { return x.part == y.part && slices.Equal(x.pkgs, y.pkgs) })
}

// checkPartition fails unless shards hold every package exactly once, with no
// shard empty: a package in no shard is tested nowhere and nothing says so, and
// an empty shard's `go test` would test the working directory instead. The one
// exception is ownLegPackage where it is split: then it is in exactly as many
// shards as it has parts, alone in each, each holding a different part, so its
// parts together are the whole of it. A part on any other shard would narrow every
// package beside it that opts in to internal/testshard.
func checkPartition(t *testing.T, pkgs []string, shards []shard) {
	t.Helper()
	own := modulePath + ownLegPackage
	seen := map[string]int{}
	var parts []string
	for i, s := range shards {
		if len(s.pkgs) == 0 {
			t.Errorf("shard %d of %d is empty", i+1, len(shards))
		}
		if s.part != "" {
			if !slices.Equal(s.pkgs, []string{own}) {
				t.Errorf("shard %d of %d holds part %s and the packages %q; a part goes to %s alone", i+1, len(shards), s.part, s.pkgs, own)
			}
			parts = append(parts, s.part)
		}
		for _, p := range s.pkgs {
			seen[p]++
		}
	}
	for _, p := range pkgs {
		want := 1
		if p == own && len(parts) > 0 {
			want = len(parts)
		}
		if seen[p] != want {
			t.Errorf("%s is in %d shards; want %d", p, seen[p], want)
		}
	}
	for p := range seen {
		if !slices.Contains(pkgs, p) {
			t.Errorf("%s is in a shard but not in the module", p)
		}
	}
	if len(parts) > 0 {
		var want []string
		for i := 1; i <= len(parts); i++ {
			want = append(want, fmt.Sprintf("%d/%d", i, len(parts)))
		}
		if !slices.Equal(parts, want) {
			t.Errorf("the shards hold the parts %q; want %q, each once and in order", parts, want)
		}
	}
}

// TestShardsPartitionTheModule: over the module as `go list ./...` names it, at
// every count a workflow could carry, the shards' union is the module's packages
// and no package is in two, ownLegPackage's parts aside.
func TestShardsPartitionTheModule(t *testing.T) {
	pkgs := modulePackages(t)
	for of := 1; of <= 6; of++ {
		t.Run(fmt.Sprintf("of=%d", of), func(t *testing.T) {
			shards := assign(pkgs, of)
			if len(shards) != of {
				t.Fatalf("assign gave %d shards; want %d", len(shards), of)
			}
			checkPartition(t, pkgs, shards)
		})
	}
}

// TestAPackageAddedLaterLandsInExactlyOneShard is why the assignment reads the
// module rather than a list someone keeps: a package the weight table has never
// heard of is still tested, once.
func TestAPackageAddedLaterLandsInExactlyOneShard(t *testing.T) {
	const added = modulePath + "internal/core/addedafterthetablewaswritten"
	pkgs := append(modulePackages(t), added)
	checkPartition(t, pkgs, assign(pkgs, suiteLegs))
}

// TestAssignmentIsDeterministic: every shard computes the assignment on its own
// runner, so all of them must reach the same one, whatever order they read the
// module in. A second reading naming one package twice changes nothing either.
func TestAssignmentIsDeterministic(t *testing.T) {
	pkgs := modulePackages(t)
	want := assign(pkgs, suiteLegs)
	r := rand.New(rand.NewSource(1))
	for range 20 {
		mixed := slices.Clone(pkgs)
		r.Shuffle(len(mixed), func(i, j int) { mixed[i], mixed[j] = mixed[j], mixed[i] })
		mixed = append(mixed, mixed[0])
		if got := assign(mixed, suiteLegs); !sameShards(got, want) {
			t.Fatalf("a reordered reading of the module changed the assignment:\n got %v\nwant %v", got, want)
		}
	}
}

// TestLargePackagesSpreadAcrossShards: the packages that decide how long a shard
// runs sit apart, and the measured load of the shards that share comes out level,
// the first shard's head start counted. The bound is a tenth over the mean, so a
// table edit that piles packages up fails here rather than on a slow runner.
func TestLargePackagesSpreadAcrossShards(t *testing.T) {
	pkgs := modulePackages(t)
	shards := assign(pkgs, suiteLegs)
	shared := packagesOf(shards[:suiteLegs-ownLegParts])
	shardOf := func(rel string) int {
		for i, s := range shared {
			if slices.Contains(s, modulePath+rel) {
				return i
			}
		}
		t.Fatalf("%s is in no shard that shares", rel)
		return -1
	}
	// The two heaviest that share go to two different runners.
	if a, b := shardOf("internal/surface/cli"), shardOf("internal/core/claim"); a == b {
		t.Errorf("surface/cli and claim are both in shard %d; want two different ones", a+1)
	}
	loads := make([]int, len(shared))
	loads[0] = firstShardHead
	total := firstShardHead
	for i, s := range shared {
		for _, p := range s {
			loads[i] += weightOf(p)
			total += weightOf(p)
		}
	}
	if m := slices.Max(loads); m*10*len(shared) > total*11 {
		t.Errorf("the shards' loads are %v; the heaviest is more than a tenth over the mean of %d", loads, total/len(shared))
	}
}

// busySlots is how many of the macOS runner's three test slots a shard that shares
// keeps busy: its race step took 1.10 times its packages' seconds over three, the
// median of the six nightly runs the weights come from. A part of ownLegPackage
// runs the package's three test processes over its share, so it takes the
// package's seconds over its parts.
const busySlots = 2.7

// shardTestMinutes is the most a shard's tests may be expected to take: the
// 50 minutes a shard has (iss-2612021244212147) less its set-up, about 2.6
// minutes of checkout, setup-go and the compiling the weights do not count,
// rounded up.
const shardTestMinutes = 47

// TestNoShardIsExpectedToRunPastItsBudget: by the recorded weights, no shard of
// the suite is the long pole. Each part of ownLegPackage takes the package's
// seconds over its parts, and each shard that shares takes its load over
// busySlots. It reads no CI run: it recomputes the plan from the weights table and
// from the packages go list names now, dealt as assign deals them. So it fails
// when a package is added or grows a weight, or the deal changes, so that the
// plan no longer fits the recorded measurements, and when a refreshed weight does
// not fit. A runner that grows slower, or a package whose tests grow, it cannot
// see until its weight is refreshed from the runs.
func TestNoShardIsExpectedToRunPastItsBudget(t *testing.T) {
	pkgs := modulePackages(t)
	shards := assign(pkgs, suiteLegs)
	for i, s := range shards {
		var minutes float64
		if s.part != "" {
			minutes = float64(weightOf(s.pkgs[0])) / ownLegParts / 60
		} else {
			load := 0
			if i == 0 {
				load = firstShardHead
			}
			for _, p := range s.pkgs {
				load += weightOf(p)
			}
			minutes = float64(load) / busySlots / 60
		}
		if minutes > shardTestMinutes {
			t.Errorf("shard %d of %d (part %q, %d packages) is expected to test for %.1f minutes; want %d at most",
				i+1, suiteLegs, s.part, len(s.pkgs), minutes, shardTestMinutes)
		}
	}
}

// TestTheLoopPackageIsSplitAcrossShardsOfItsOwn: the last shards hold
// internal/core/implement/loop and nothing else, one part of its tests each, as
// many parts as ownLegParts where the suite has a shard left for the rest of the
// module and one fewer than the shards where it has not, and no other shard holds
// it. It is never in the first shard, which also runs the build, vet and the
// plain-only guards. One part is the whole package, which needs no part.
func TestTheLoopPackageIsSplitAcrossShardsOfItsOwn(t *testing.T) {
	pkgs := modulePackages(t)
	own := modulePath + ownLegPackage
	if !slices.Contains(pkgs, own) {
		t.Fatalf("go list does not name %s; a renamed package would lose its shards with nothing said", own)
	}
	if ownLegParts < 2 {
		t.Fatalf("ownLegParts is %d; the package's tests are split across at least two shards", ownLegParts)
	}
	for of := 2; of <= 6; of++ {
		t.Run(fmt.Sprintf("of=%d", of), func(t *testing.T) {
			shards := assign(pkgs, of)
			parts := min(ownLegParts, of-1)
			for i, s := range shards {
				holds := slices.Contains(s.pkgs, own)
				if i < of-parts {
					if holds || s.part != "" {
						t.Errorf("shard %d of %d holds %s (part %q); want it only in the last %d", i+1, of, own, s.part, parts)
					}
					continue
				}
				if !slices.Equal(s.pkgs, []string{own}) {
					t.Errorf("shard %d of %d holds %q; want %s alone", i+1, of, s.pkgs, own)
				}
				want := ""
				if parts > 1 {
					want = fmt.Sprintf("%d/%d", i-(of-parts)+1, parts)
				}
				if s.part != want {
					t.Errorf("shard %d of %d holds part %q; want %q", i+1, of, s.part, want)
				}
			}
			checkPartition(t, pkgs, shards)
		})
	}
	t.Run("one shard holds everything", func(t *testing.T) {
		shards := assign(pkgs, 1)
		if !slices.Contains(shards[0].pkgs, own) || shards[0].part != "" {
			t.Errorf("the only shard holds %s=%v with part %q; want all of it", own, slices.Contains(shards[0].pkgs, own), shards[0].part)
		}
		checkPartition(t, pkgs, shards)
	})
	t.Run("a module without it keeps every shard in use", func(t *testing.T) {
		rest := slices.DeleteFunc(slices.Clone(pkgs), func(p string) bool { return p == own })
		shards := assign(rest, suiteLegs)
		for i, s := range shards {
			if s.part != "" {
				t.Errorf("shard %d holds part %q of a package the module does not have", i+1, s.part)
			}
		}
		checkPartition(t, rest, shards)
	})
	t.Run("nothing left to deal to the other shards is refused", func(t *testing.T) {
		for _, of := range []string{"2", fmt.Sprint(suiteLegs)} {
			for _, part := range []bool{false, true} {
				var out, errw bytes.Buffer
				list := func() ([]string, error) { return []string{own}, nil }
				args := []string{"-shard", of, "-of", of}
				if part {
					args = append(args, "-part")
				}
				if code := run(args, list, &out, &errw); code != 2 {
					t.Errorf("%q: exit %d; want 2, since the first shard would test nothing", args, code)
				}
				if out.Len() != 0 {
					t.Errorf("%q: printed %q on standard output", args, out.String())
				}
			}
		}
	})
}

// TestEveryShardStartsWithItsHeaviestPackage: go test starts packages in the
// order its arguments name them, so a shard names its slowest first and they
// start with the step rather than behind every faster package
// (iss-2609281715083637).
func TestEveryShardStartsWithItsHeaviestPackage(t *testing.T) {
	for i, shard := range packagesOf(assign(modulePackages(t), suiteLegs)) {
		for j := 1; j < len(shard); j++ {
			if weightOf(shard[j-1]) < weightOf(shard[j]) {
				t.Errorf("shard %d names %s before the heavier %s", i+1, shard[j-1], shard[j])
			}
		}
	}
}

// TestEveryWeightedPackageIsInTheModule: a renamed or removed package would
// leave its measured weight behind and fall back to the default under its new
// name, unbalancing the shards with nothing said.
func TestEveryWeightedPackageIsInTheModule(t *testing.T) {
	pkgs := modulePackages(t)
	if len(weights) == 0 {
		t.Fatal("the weight table is empty")
	}
	for rel := range weights {
		if !slices.Contains(pkgs, modulePath+rel) {
			t.Errorf("the weight table names %s, which go list does not", rel)
		}
	}
}

// TestRunPrintsTheNamedShard: the shards the command prints, one call each, are
// assign's, one import path per line, and the union is the input; with -part it
// prints the shard's part, the one line the step hands internal/testshard, and
// nothing for a shard of whole packages.
func TestRunPrintsTheNamedShard(t *testing.T) {
	pkgs := modulePackages(t)
	list := func() ([]string, error) { return pkgs, nil }
	var got []shard
	for n := 1; n <= suiteLegs; n++ {
		var out, errw bytes.Buffer
		if code := run([]string{"-shard", fmt.Sprint(n), "-of", fmt.Sprint(suiteLegs)}, list, &out, &errw); code != 0 {
			t.Fatalf("shard %d exited %d: %s", n, code, errw.String())
		}
		if !strings.Contains(errw.String(), fmt.Sprintf("shard %d of %d", n, suiteLegs)) {
			t.Errorf("shard %d's standard error does not name it: %q", n, errw.String())
		}
		var partOut, partErr bytes.Buffer
		if code := run([]string{"-shard", fmt.Sprint(n), "-of", fmt.Sprint(suiteLegs), "-part"}, list, &partOut, &partErr); code != 0 {
			t.Fatalf("shard %d -part exited %d: %s", n, code, partErr.String())
		}
		part := strings.TrimSuffix(partOut.String(), "\n")
		if strings.Contains(part, "\n") {
			t.Errorf("shard %d -part printed %q; want one line at most", n, partOut.String())
		}
		if part != "" && !strings.Contains(errw.String(), "part "+strings.Replace(part, "/", " of ", 1)) {
			t.Errorf("shard %d's standard error does not name its part %s: %q", n, part, errw.String())
		}
		got = append(got, shard{pkgs: strings.Fields(out.String()), part: part})
	}
	checkPartition(t, pkgs, got)
	if want := assign(pkgs, suiteLegs); !sameShards(got, want) {
		t.Errorf("the command printed %v; assign gives %v", got, want)
	}
}

// TestRunRefusesLoudly: everything that could leave a shard with nothing to
// test, or a package with no shard, exits 2 and prints nothing a step could
// pass to go test.
func TestRunRefusesLoudly(t *testing.T) {
	some := func() ([]string, error) { return []string{modulePath + "a", modulePath + "b"}, nil }
	for _, c := range []struct {
		name string
		args []string
		list func() ([]string, error)
		say  string
	}{
		{"no flags", nil, some, "-shard"},
		{"no count", []string{"-shard", "1"}, some, "-of"},
		{"no shard", []string{"-of", "3"}, some, "-shard"},
		{"shard zero", []string{"-shard", "0", "-of", "2"}, some, "from 1 to 2"},
		{"shard past the count", []string{"-shard", "3", "-of", "2"}, some, "from 1 to 2"},
		{"not a number", []string{"-shard", "one", "-of", "2"}, some, "shard"},
		{"an empty value, a matrix context that read as nothing", []string{"-shard", "", "-of", ""}, some, "shard"},
		{"a stray argument", []string{"-shard", "1", "-of", "2", "./..."}, some, "./..."},
		{"a value for -part", []string{"-shard", "1", "-of", "2", "-part=2/3"}, some, "part"},
		{"more shards than packages", []string{"-shard", "1", "-of", "3"}, some, "2 packages"},
		{"more shards than packages, asked for the part", []string{"-shard", "1", "-of", "3", "-part"}, some, "2 packages"},
		{"go list failed", []string{"-shard", "1", "-of", "2"}, func() ([]string, error) { return nil, errors.New("boom") }, "boom"},
		{"go list named nothing", []string{"-shard", "1", "-of", "2"}, func() ([]string, error) { return nil, nil }, "no packages"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errw bytes.Buffer
			if code := run(c.args, c.list, &out, &errw); code != 2 {
				t.Errorf("exit %d; want 2", code)
			}
			if out.Len() != 0 {
				t.Errorf("printed %q on standard output; a refusal prints nothing a step could test", out.String())
			}
			if !strings.Contains(errw.String(), c.say) {
				t.Errorf("standard error %q does not mention %q", errw.String(), c.say)
			}
		})
	}
}

// TestGoListReadsPackagesAsTheRaceStepBuildsThem: the list is read under the build
// configuration the shard's go test -race compiles, so the two name the same
// packages: one whose files all need the race build is listed, and one whose files
// all exclude it is not.
func TestGoListReadsPackagesAsTheRaceStepBuildsThem(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":             "module probe\n\ngo 1.24\n",
		"plain/p.go":         "package plain\n",
		"raced/r.go":         "//go:build race\n\npackage raced\n",
		"unraced/u.go":       "//go:build !race\n\npackage unraced\n",
		"testonly/t_test.go": "//go:build race\n\npackage testonly\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := goList(dir)
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	if want := []string{"probe/plain", "probe/raced", "probe/testonly"}; !slices.Equal(got, want) {
		t.Errorf("goList = %q; want %q, the packages go test -race ./... builds", got, want)
	}
}
