// Command write-proof is the proof that the run it is part of cannot write the
// person's listed settings and folders (iss-2612241040255608). writewall holds
// what it tries and why that is safe where nothing refuses it.
//
// A preflight starts it inside its stages, so it judges the protection the load
// gate put around them, and never protects itself:
//
//	go run ./cmd/write-proof -record .abcd/.work.local/preflight-protection/<run>
//
// A forge's runner has no load gate, so there a test step's whole shell is
// started through it. It raises the runner's wall (writewall.ForRunner),
// becomes a second run of itself inside it, proves the wall from there and
// only then becomes the command. Where the wall cannot be raised or the proof
// does not pass, it fails and the command never starts:
//
//	go run ./cmd/write-proof -around -try-missing -- <command> [<argument>...]
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The exit status where no proof was reached: writewall.NotProved's.
const failed = int(writewall.NotProved)

func main() {
	record := flag.String("record", "", "the file the preflight receipt reads the verdict from; an earlier record there is deleted first, "+
		"and any other file there is left as it is and fails the run")
	around := flag.Bool("around", false, "on a forge's runner: raise the write protection, prove it from inside, then become the command after --")
	inside := flag.Bool("inside", false, "the second half of -around, which -around itself starts")
	tryMissing := flag.Bool("try-missing", false, "with -around: also make each listed file that is missing, as a try, and remove it; "+
		"only on a runner the forge throws away after the job ("+writewall.RunnerEnv+"="+writewall.HostedRunner+")")
	flag.Parse()
	switch {
	case *around:
		os.Exit(thisRunner().around(*tryMissing, flag.Args()))
	case *inside:
		os.Exit(thisRunner().inside(*tryMissing, flag.Args()))
	case *tryMissing || flag.NArg() > 0:
		fmt.Println("write proof: -try-missing and a command are -around's alone")
		os.Exit(failed)
	}
	head, err := gitutil.Run(".", "rev-parse", "HEAD")
	if err != nil {
		head = ""
	}
	homes, homesErr := writewall.Homes()
	os.Exit(writewall.ProofRun{
		// The list leaves off what meets a folder the gate let through, as the
		// gate's does.
		Request: writewall.ProofRequest(".", homes, homesErr, os.Getenv),
		Wall:    writewall.Here(),
		Skipped: os.Getenv(writewall.SkippedEnv) != "",
		Off:     writewall.Off,
		Record:  strings.TrimSpace(*record),
		Head:    head,
		Out:     os.Stdout,
	}.Run())
}

// runner is what the two halves of -around go by, for a test to stand in for.
type runner struct {
	wall      writewall.RunnerWall
	homes     func() ([]string, error)
	getenv    func(string) string
	self      func() (string, error)
	goFolders func() (map[string]string, error)
	checkout  func() (string, []string, error)
	lookPath  func(string) (string, error)
	// replace becomes the program at path, and returns only where it cannot.
	replace func(path string, argv []string) error
	prove   func(writewall.ProofRun) int
	out     io.Writer
}

func thisRunner() runner {
	return runner{
		wall:   writewall.ForRunner(),
		homes:  writewall.Homes,
		getenv: os.Getenv,
		self:   os.Executable,
		goFolders: func() (map[string]string, error) {
			return abcdhome.GoFolders("go", os.Environ())
		},
		checkout: func() (string, []string, error) { return writewall.CheckoutOf(".") },
		lookPath: exec.LookPath,
		replace: func(path string, argv []string) error {
			return syscall.Exec(path, argv, os.Environ())
		},
		prove: writewall.ProofRun.Run,
		out:   os.Stdout,
	}
}

// setup is what both halves build alike: what the step asked, and what it
// writes.
type setup struct {
	request        writewall.Request
	folders, files []string
}

func (r runner) fail(format string, a ...any) int {
	fmt.Fprintf(r.out, "write proof: FAILED: "+format+"\n", a...)
	return failed
}

// setup refuses a step that cannot be protected, and reads the rest.
func (r runner) setup(tryMissing bool, command []string) (setup, int) {
	var s setup
	switch {
	case len(command) == 0:
		return s, r.fail("no command is named after --")
	case tryMissing && r.getenv(writewall.RunnerEnv) != writewall.HostedRunner:
		return s, r.fail("-try-missing makes files under listed names, so it runs only where %s is %s", writewall.RunnerEnv, writewall.HostedRunner)
	case r.wall.Wall == nil:
		return s, r.fail("abcd has no write wall for a runner of this system")
	}
	checkout, gitFolders, err := r.checkout()
	if err != nil {
		return s, r.fail("which checkout this step works in could not be read: %v", err)
	}
	goFolders, err := r.goFolders()
	if err != nil {
		return s, r.fail("%v", err)
	}
	s.folders, s.files = writewall.RunnerWritable(r.getenv, goFolders, checkout, gitFolders)
	homes, homesErr := r.homes()
	there := writewall.HomesThere(homes)
	for _, home := range homes {
		if !slices.Contains(there, home) {
			fmt.Fprintf(r.out, "write proof: the home %s is not there, so nothing below it is tried\n", home)
		}
	}
	s.request = writewall.Request{Homes: there, HomesErr: homesErr, Checkout: checkout, GitFolders: gitFolders, Getenv: r.getenv}
	return s, 0
}

// around raises the wall and becomes the second half under it.
func (r runner) around(tryMissing bool, command []string) int {
	s, code := r.setup(tryMissing, command)
	if code != 0 {
		return code
	}
	self, err := r.self()
	if err != nil {
		return r.fail("this program could not be found again: %v", err)
	}
	if r.wall.WholeHomes {
		// A rule is put on what is there, so a cache not made yet is made now.
		for _, folder := range s.folders {
			if err := os.MkdirAll(folder, 0o755); err != nil {
				return r.fail("a folder this step writes could not be made: %v", err)
			}
		}
	}
	argv := []string{self, "-inside"}
	if tryMissing {
		argv = append(argv, "-try-missing")
	}
	argv = append(append(argv, "--"), command...)
	// Linux's wall goes around the calling thread, so nothing may come between
	// Wrap and the replacing start.
	wrapped, err := r.wall.Wall.Wrap(context.Background(), r.wall.Protection(s.request, slices.Concat(s.folders, s.files)), argv)
	if err != nil {
		return r.fail("the write protection could not be raised, so nothing is run: %v", err)
	}
	if err := r.replace(wrapped[0], wrapped); err != nil {
		return r.fail("the protected step could not be started: %v", err)
	}
	return 0
}

// inside proves the wall around this process and becomes the command.
func (r runner) inside(tryMissing bool, command []string) int {
	s, code := r.setup(tryMissing, command)
	if code != 0 {
		return code
	}
	note := ""
	if tryMissing {
		note = "; a listed file that is missing is made as a try and removed"
	}
	fmt.Fprintf(r.out, "write proof: under %s on this runner%s\n", r.wall.Name, note)
	if code := r.prove(writewall.ProofRun{
		Request:     s.request,
		Wall:        r.wall.Wall,
		WholeHomes:  r.wall.WholeHomes,
		Writable:    slices.Concat(s.folders, s.files),
		MakeMissing: tryMissing,
		Out:         r.out,
	}); code != 0 {
		return code
	}
	path, err := r.lookPath(command[0])
	if err != nil {
		return r.fail("%v", err)
	}
	if err := r.replace(path, command); err != nil {
		return r.fail("the step's command could not be started: %v", err)
	}
	return 0
}
