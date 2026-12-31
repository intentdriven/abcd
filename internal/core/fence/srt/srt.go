// Package srt is the adapter of the fence seam for Anthropic's sandbox-runtime
// (spc-2610161751056096 "The fence is a seam"). It writes the runtime's
// settings from a fence.Policy, raises each fence through the runtime's library
// with abcd's own rules added, and reads the refusals back. What is peculiar to
// the runtime is handled here and nowhere else.
package srt

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	// Name is the backend's name in runner.sandbox.backend.
	Name = "srt"
	// TestedVersion is the version of the runtime abcd's fenced lane ran
	// against. Another is admitted with a warning, and the trial decides.
	TestedVersion = "0.0.84"
	// packageName is what the runtime's package calls itself.
	packageName = "@anthropic-ai/sandbox-runtime"
	// InstallSpec is what npm installs to give a machine the tested runtime.
	InstallSpec = packageName + "@" + TestedVersion
	// offSwitch ends every refusal of the fence's programs.
	offSwitch = "; install " + packageName + " " + TestedVersion + ", or run without a fence with runner.sandbox.off"
)

// socketBound is the longest path the runtime's own temporary folder may have:
// what the system allows a socket's path, less the name the runtime adds and one
// byte kept back.
func socketBound() int {
	if runtime.GOOS == "darwin" {
		return 81
	}
	return 72
}

// Adapter is the fence.Fence of the runtime. It is not for concurrent Check.
type Adapter struct {
	// Home is the home directory of the person the launches are for.
	Home string
	// Run is the run the launches belong to, "" for none.
	Run string
	// Guards are the folders of the repository: a program that lies in one is
	// never run.
	Guards []string
	// Writable are the folders any launch of the person's may write, those of
	// the launch at hand and of every other. A program that lies in one, or
	// around one, is never run.
	Writable []string

	// admit is the runner's rule and passed what it admitted, both kept from
	// the last Check, where it passed. Each wrap finds the programs again and
	// refuses any it did not pass.
	admit  fence.Admit
	passed *programs
	// forTests says the last Check was told that launches to come run tests,
	// so it tried what only such a launch goes through.
	forTests bool
	// listeners, where set, replaces the command that reads this computer's
	// ports.
	listeners []string
	// written is called on each file between its writing and its reading back.
	written func(path string)
}

// reader is the command that lists this computer's ports.
func (a *Adapter) reader() []string {
	if a.listeners != nil {
		return a.listeners
	}
	// nettop shows every account's sockets, and answers a caller netstat does
	// not.
	return []string{"/usr/bin/nettop", "-L", "1", "-x", "-n"}
}

// programs are what one fence is raised with.
type programs struct {
	// command is the runtime's own program, node its interpreter, library the
	// entry abcd's script loads.
	command, node, library, version string
	// stamp sums up every file the interpreter loads, so a change since the
	// check can be told.
	stamp string
	// owners are the other accounts that own a part.
	owners []fence.Owner
}

// find admits the runtime, its interpreter and its package with the runner's
// rule, and holds all of them outside the repository and outside what a launch
// may write: a.Writable and launch.
func (a *Adapter) find(admit fence.Admit, launch []string) (programs, error) {
	var p programs
	refuse := func(err error) (programs, error) {
		return programs{}, fmt.Errorf("fence: %w", err)
	}
	if admit == nil {
		return refuse(errors.New("no rule to admit the runtime by"))
	}
	var err error
	if p.command, err = admit(Name, a.Guards...); err != nil {
		return refuse(err)
	}
	if p.node, err = admit("node", a.Guards...); err != nil {
		return refuse(err)
	}
	seen, err := a.newLook(launch)
	if err != nil {
		return refuse(err)
	}
	if err := seen.program(Name, p.command); err != nil {
		return refuse(err)
	}
	if err := seen.program("node", p.node); err != nil {
		return refuse(err)
	}
	// The command is dist/cli.js of its package.
	dist := filepath.Dir(p.command)
	root := filepath.Dir(dist)
	manifest := filepath.Join(root, "package.json")
	raw, err := fsutil.ReadGuarded(manifest, 1<<20)
	var pkg struct{ Name, Version string }
	if err == nil {
		err = json.Unmarshal(raw, &pkg)
	}
	if err != nil || pkg.Name != packageName || pkg.Version == "" || strings.ContainsFunc(pkg.Version, func(r rune) bool { return r < ' ' || r > '~' }) {
		return refuse(fmt.Errorf("%s is not the program of the package %s", p.command, packageName))
	}
	p.version, p.library = pkg.Version, filepath.Join(dist, "index.js")

	// What the interpreter loads is held to the rule the programs are: the
	// package, every package it names, wherever Node would find it, and every
	// file and folder in each.
	loaded, packages, err := dependencies(root, dist)
	if err != nil {
		return refuse(err)
	}
	for _, part := range append([]string{root, dist, manifest, p.library}, loaded...) {
		if _, err := seen.rule.Admit(part); err != nil {
			return refuse(partRefused(part, err))
		}
		fi, err := os.Stat(part)
		if err != nil {
			return refuse(partRefused(part, err))
		}
		if err := seen.outOfReach(realPath(part), fi.IsDir()); err != nil {
			return refuse(err)
		}
		seen.note(part, fi)
	}
	if err := seen.trees(append([]string{root}, packages...)); err != nil {
		return refuse(err)
	}
	p.stamp, p.owners = seen.summed(), seen.owners
	return p, nil
}

// packageBound is how many packages dependencies follows before it gives up,
// which refuses the runtime.
const packageBound = 500

// dependencies are the folders Node loads from for the package at root: each
// package it names, and each one those name, and every node_modules folder
// looked into on the way, where one could put a package of the same name. An
// install lays a dependency inside the package or in a folder above it. extra
// are folders of the package whose own node_modules is looked into too.
// packages are the dependencies' own folders, a part of found.
func dependencies(root string, extra ...string) (found, packages []string, err error) {
	seen := map[string]bool{}
	take := func(dir string) {
		if !seen[dir] {
			seen[dir] = true
			found = append(found, dir)
		}
	}
	for _, dir := range extra {
		if at := filepath.Join(dir, "node_modules"); exists(at) {
			take(at)
		}
	}
	queue := []string{root}
	for i := 0; i < len(queue); i++ {
		from := queue[i]
		raw, err := fsutil.ReadGuarded(filepath.Join(from, "package.json"), 1<<20)
		var pkg struct {
			Dependencies         map[string]string
			OptionalDependencies map[string]string
			PeerDependencies     map[string]string
		}
		if err == nil {
			err = json.Unmarshal(raw, &pkg)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("the package's folder %s cannot be read: %w", from, err)
		}
		// A dependency must be there; an optional one or a peer need not.
		names := map[string]bool{}
		for _, more := range []map[string]string{pkg.OptionalDependencies, pkg.PeerDependencies} {
			for name := range more {
				names[name] = false
			}
		}
		for name := range pkg.Dependencies {
			if _, optional := pkg.OptionalDependencies[name]; !optional {
				names[name] = true
			}
		}
		for _, name := range slices.Sorted(maps.Keys(names)) {
			if !filepath.IsLocal(name) {
				return nil, nil, fmt.Errorf("the package %s names a dependency %q that is no package name", from, name)
			}
			at := ""
			for dir := from; at == ""; dir = filepath.Dir(dir) {
				if modules := filepath.Join(dir, "node_modules"); filepath.Base(dir) != "node_modules" && exists(modules) {
					take(modules)
					if there := filepath.Join(modules, name); exists(there) {
						at = there
					}
				}
				if dir == filepath.Dir(dir) {
					break
				}
			}
			if at == "" {
				if names[name] {
					return nil, nil, fmt.Errorf("the dependency %s of the package %s is not there", name, from)
				}
				continue
			}
			real, err := filepath.EvalSymlinks(at)
			if err != nil {
				return nil, nil, fmt.Errorf("the dependency %s of the package %s cannot be examined: %w", name, from, err)
			}
			take(at)
			packages = append(packages, at)
			if !seen["read "+real] {
				seen["read "+real] = true
				if len(queue) >= packageBound {
					return nil, nil, errors.New("the package names more dependencies than are looked through")
				}
				queue = append(queue, real)
			}
		}
	}
	return found, packages, nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}
