---
name: needs
description: "Read the repository's tool list and what this computer registered or waived for it: Writes nothing bare; refuses a list or registrations file it cannot read."
argument-hint: "[add <tool> --why <reason> | register <tool> <path> | waive <tool>]"
block: people
---

# `/abcd:needs`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain needs`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

A repository's list of the outside tools it needs, and where each one lives on
this computer. The list, `.abcd/needs.json`, is committed with the repository and
holds a tool's name, why it is needed and, for Go, the file that declares its
version. It never says where a copy lives: only a person says that, once per
computer, and abcd never takes a location from the repository, an issue or an
agent, nor from a copy it finds on the PATH.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" needs          # the list, and what this computer registered or waived
"${CLAUDE_PLUGIN_ROOT}/abcd" needs --json   # the same as JSON
```

Bare, it reads the list and `~/.abcd.noindex/needs.json` and writes nothing. The
only program it runs is git, to find the checkout and its first commit, and it
makes no network request. A reason is the repository's text and is
shown as data. It checks no fingerprint: a registered copy is named as it was
registered.

## The person's acts

**Adding, registering and waiving are the person's to type; never run them for
them.** Each refuses, with exit 2 and nothing written, when standard input or
output is not a terminal (a pipe, a routine, CI and an agent's shell have none),
and the shell guard refuses each to an agent under any program name
(`abcd-needs-add`, `abcd-needs-register`, `abcd-needs-waive`). A shell line or a
host file tool that writes, moves or removes `~/.abcd.noindex/needs.json` is
refused too (`needs-store-write`); reading it is not. Those checks catch a
mistake; they are not a wall, and prove nothing about who typed the line. Tell
the person which tool is missing and why, and give them the line to type:

- `abcd needs add <tool> --why <reason>` puts a tool on the list. For Go the
  version file is `go.mod`, or `go.work` with `--version-file`, at the
  repository's root. `--path <path>` registers the copy as well, and is needed
  only when this computer has not registered the tool already: a copy registered
  once serves every repository that lists it. The list is a file in the working
  tree, committed as any change is.
- `abcd needs register <tool> <path>` records where the tool lives on this
  computer: the path typed, the file it resolves to and that file's SHA-256.
  Registering Go records `go` at the path and the `gofmt` beside it, each with its
  own fingerprint. Before anything is written it shows, for each program, the
  path, where each link on the way points, the file's owner and when its contents
  and its metadata last changed, all read from the file itself and none from the
  list, an issue or an agent, and asks; only a yes records it.
- `abcd needs waive <tool>` passes a tool for this repository on this computer,
  recorded against the repository's first commit as its commits store it, which
  a replace ref or a graft cannot move, so a command needing it may fail mid-run.
  No repository configuration and no flag can set a waiver. A shallow checkout,
  whose first commit is not known, and a history that holds more than one first
  commit get none, and the bare verb applies none there.

## What a registration refuses

A copy is refused, naming why, when its path is relative, when its last part is
not the tool's name, when it lies inside the repository, any of its checkouts or
the worktree store, when it is reached through a folder others can write, or when
it, or a folder above it, is owned by an account other than this one or root. A
link and what it points at are held to the same rule. A package manager's prefix
owned by an account of its own, as some Linux installs are, cannot be registered,
only waived. Registering never downloads anything.

A refusal names the path typed, or a folder above it, and no other path: a link's
target or a folder it passes through may be one a repository chose, so it is
described and never printed.

A name is a lowercase program name and never a shell, `git`, `abcd`, `node` or a
command a runner starts; `go` and `make` may be listed. A reason is at most 160
characters of letters, digits, spaces and plain punctuation, with no path
separator, `~`, `$`, backtick or quote, so it can describe a place in words but
never carry a path to type.

The registrations file is read only when it is a regular file this account owns
that no one else can write, as `~/.abcd.noindex/rules.json` is; any other fails
loudly, and no file in a repository can supply a location. All of this is a
filter against mistakes, not a boundary: a program running on the person's own
account can edit their PATH, their home folder or that file.

## Exit codes

`abcd needs`: 0, or 2 when the list or the registrations file cannot be read.
`add` and `register`: 0 when done, 1 when the person did not confirm, 2 on a
refusal. `waive`: 0, or 2 on a refusal. A refusal writes nothing.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain needs` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd needs [flags]`
  - An example call is `abcd needs`.
  - What usually follows:
    - `abcd needs add <tool> --why <reason>`, only when the person says yes, and typed by them, to put a tool the repository needs on its list.
    - `abcd needs register <tool> <path>`, only when the person says yes, and typed by them, to say where a listed tool lives on this computer.
- `abcd needs add <tool> --why <reason> [--path <path>] [--version-file <file>] [flags]`
  - An example call is `abcd needs add jq --why 'reads the release manifests' --path /opt/homebrew/bin/jq`.
  - What usually follows:
    - `abcd needs`, to see the list and what this computer holds for each tool.
- `abcd needs register <tool> <path> [flags]`
  - An example call is `abcd needs register go /usr/local/go/bin/go`.
  - What usually follows:
    - `abcd needs`, to see the list and what this computer holds for each tool.
- `abcd needs waive <tool> [flags]`
  - An example call is `abcd needs waive golangci-lint`.
  - What usually follows:
    - `abcd needs`, to see the list and what this computer holds for each tool.
<!-- /generated -->
