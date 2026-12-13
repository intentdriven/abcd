# `/abcd:needs` — The Tools a Repository Needs, and Where They Live Here

`/abcd:needs` keeps a repository's list of the outside tools it needs and this
computer's record of where each one lives (itd-2611041815429986,
spc-2611042207343783, under the trust rule adr-2611041815445203). The list,
`.abcd/needs.json`, is committed with the repository and holds a tool's name, why
it is needed and, for Go, the file that declares its version, and no path,
checksum or version of its own. Where a copy lives is the person's word alone,
recorded per computer in `~/.abcd.noindex/needs.json`, apart from the
installed-tools record `~/.abcd.noindex/tools.json` keeps. It is a person's verb,
listed in the set-up group.

## Sub-verbs

> _Machine-checked (`surface_coverage`, spc-27): each row records the verb's
> adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a
> non-assessment verb) and its existence (`shipped` / `staged`). The existence
> fact is verified against the committed command-tree snapshot in both
> directions. The bucket cell is checked for membership of the closed adr-40
> vocabulary only: the snapshot carries no bucket field, so a bucket that is
> wrong but legal passes, and that cell stays a review-grain claim._

| Verb | Bucket | Status |
|---|---|---|
| `add` | — | shipped |
| `register` | — | shipped |
| `waive` | — | shipped |

## Bare

Bare, it reads the list in the working tree and the registrations file, and for
each listed tool says why it is needed, where this computer registered it, or that
it is waived for this repository, or that it is not registered and the command a
person types to register it. It writes nothing. The only program it runs is
git, to find the checkout and its first commit, and it makes no network
request. It checks no fingerprint. A reason is the repository's text
and is shown as data, quoted.

## The person's acts

Adding a tool to the list, registering where one lives and waiving one are the
person's acts. Each refuses a caller whose standard input or output is not a
terminal, before it reads or writes anything, as the drain rule's offer does, and
each joins the shell guard's person acts beside the landing's approval: refused
through the registry's entries `abcd-needs-add`, `abcd-needs-register` and
`abcd-needs-waive`, and under any other program name as the three
`-any-program` ids. Neither check can prove who is typing: a pipe is refused and a
pseudo-terminal is not. They filter mistakes under adr-42, and claim no boundary.
The terminal test is a filter, not a wall: an agent that opens a pseudo-terminal
passes it, so what holds an agent off the registrations is the guard's refusal of
these spellings and of any write of the registrations file, itself a mistake
filter under adr-42.

**Adding** writes the list's three fields and nothing else. Go's version file is
`go.mod` or `go.work` at the repository's root, `go.mod` by default when it is
there. A path given with the add registers the copy as registering does; without
one the add needs a registration this computer already holds, since a copy
registered once serves every repository that lists the tool. A name already
listed is refused.

**Registering** records, for each program, the path the person typed, the file it
resolves to and that file's SHA-256. Go records `go` and the `gofmt` beside it,
each with its own fingerprint; any other tool records its one file. Before
anything is written the person is shown, for each program, the path, each step its
links pass through, the file's owner and when its contents and its metadata last
changed, read from one open descriptor of the file and from no list, issue or
agent text, and asked; only a yes records it. The files are judged and
fingerprinted again before the write, and a file that changed after it was shown
is refused.

Every copy passes the judge extracted from the runner's admit rule, with its
ancestor, owner and file-name checks. The trees it may lie in none of are the
repository the act runs from, its main checkout and every linked worktree, read
from the files git keeps without running git, and the worktree store. A copy
under a prefix another account owns, as a Linuxbrew prefix with its own uid is, is
refused as a foreign owner and can only be waived. A refusal is printed naming
the path typed, or a folder above it, and no other path, since a link's target or
a folder on the way may be one a repository chose.

**Waiving** records one tool for one repository, named by its first commit, on
this computer. The first commit is read as the commits store it, so no
`refs/replace` entry, graft line or commit-graph moves the name a waiver is
written or read under. No repository configuration and no flag sets one. A
shallow checkout, whose first commit is not known, and a history that holds more
than one first commit, none of which names the repository alone, get none: waiving
there is refused, and the bare verb applies no waiver there.

## The registrations file

`~/.abcd.noindex/needs.json` is read under the ownership test `rules.json` is: a
regular file this account owns that no one else can write, within 256 KiB, behind
no symlinked folder. Any other file fails loudly, and no file in a repository can
supply a location. It is written atomically through the same walk that judges its
folder, at the account's own mode. It is the person's to write, as the
facilitator's setting beside it is: a shell line that writes, moves or removes it
is refused as `needs-store-write`, by its path, by a relative name in the home
folder, by a glob there that can match it or by removing the folder, and so is a
host file tool's write of it, by any spelling the volume resolves
([`17-guard.md`](17-guard.md)). Reading it is not refused.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd needs`

Sub-verbs: `abcd needs add`, `abcd needs register`, `abcd needs waive`.

Flags: none.

### `abcd needs add`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--path` | string |
| `--version-file` | string |
| `--why` | string |

### `abcd needs register`

Sub-verbs: none.

Flags: none.

### `abcd needs waive`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
