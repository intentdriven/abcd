---
name: lab
description: "Count this repository's labs by what moves each on, rows with --list: Writes nothing; refuses outside a git checkout."
block: people
---

# `/abcd:lab`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain lab`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Run a lab against a pinned snapshot of this repository. The lab's evidence lives
in the machine-scoped lab store (`~/.abcd.noindex/lab/<root-sha>/<lab-id>/`), its
knowledge enters the record only through capture, and **no lab verb writes into
the repository**. The procedure the verbs encode is the discipline record
`itd-2609251624540864` in `.abcd/development/intents/disciplines/`.

Pick the sub-verb from the user's input; with none, list the labs:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab --json
```

The payload's `labs` each carry `id`, `pin`, `question`, `created`, `home`
(tilde form), `probes` and `halted` (the gates holding the lab halted).
`discarded`, when there are any, is the labs experiments minted and never
started: each was cleared away, and no verb opens it. An
absent store is an empty list and is not created. In a terminal, bare `abcd
lab` counts the labs by what moves each on, and
`abcd lab --list` lists each lab's id, probe count, question and halting
gates, then the store; the pin is in the payload only.

**Mint** a lab for one question, pinned at HEAD or at `--pin <commit>`:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab mint --json "<question>"
```

It creates the lab home and its registry line, clones a standalone snapshot
detached at the pin (no hook fires, its remote is cut) and scaffolds
`INTENTION.md`, `findings.md`, `corrections.md` and `amendments.md`. Show the
user the `id`, the `home` and the `next` steps: write the hypothesis and STOP
conditions before anything mutates, and, in a lab of abcd's own repository,
build the work binary once from the pristine snapshot into `bin/abcd`.

**Preflight** the lab before any mutation:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab preflight --json <lab-id>
```

`checks` holds the harness-isolation group (`isolation.home`,
`isolation.snapshot`, `isolation.remotes`, `isolation.hooks`) and the dual-binary
group (`binary.work`, `binary.pinned`, `binary.test`), each with `ok` and
`detail`; the artefact is `state/preflight.md`. The dual-binary group holds a
lab of abcd's own repository only — its root commit is abcd's, or the pin
commit carries `cmd/abcd/main.go`: in any other repository no `bin/abcd` can be built
from the snapshot, so each binary check passes with `not_applicable` true and a
`detail` saying why. The same holds in a lab an experiment minted for its own run
(`driver` is `experiment` in the listing), abcd's own repository included: the
abcd the person runs drives it, and each run records that binary's sha256. Tell
the user a check was judged not applicable,
never that it passed on its merits. On any failure `passed` is false,
the exit is 1, and `finding` names the gate finding the halt recorded. Tell the
user which checks failed and why. **Do not adapt around a failed check** — no
retry under another shape, no weakened setting: the lab is halted until the
preflight passes again, and the finding stays.

**Record** a probe before running it:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab record --json <lab-id> <probe-name>
```

It scaffolds `state/probes/<probe-name>/` — `input`, `argv`, `exit`, `stdout`,
`stderr` and `record.md` naming the artefact observed. The verb runs nothing:
run the probe's command yourself and redirect its output into those files as
`fill` shows. A halted lab refuses (exit 1); a probe already recorded is refused
(exit 2) — a re-run is a new probe. A lab an experiment minted is refused too
(exit 2): nothing is recorded or run there by hand, here or through `lab matrix`
(its plan, its approval, `rerun`, `launch`, `copy`'s hand-back and `review`).
It can still be read: the listing, `lab matrix report` and a copy's hand-off. To
work by hand at its commit, mint a lab with the `--pin` the refusal gives.

**Sweep** the lab's retractions:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab sweep --json <lab-id>
```

Each `- retract: \`<literal>\`` line in `corrections.md` is searched for across the
lab's own documents; `corrections` lists each with `applied`, every
`instances` file and line, and `invalid` where it cannot be read. An unapplied
correction, or an invalid one (a literal under three characters, or an
unclosed backtick), fails the sweep (exit 1) and halts the lab with a gate
finding. `not_swept` lists every document the sweep
could not read (too large, binary, or not a regular file), by path; while any
correction is recorded, one such document fails the sweep too. Report every
instance and every document not swept; the fix is to remove the claim
everywhere it stands, and to make an unread document readable or move it out
of the lab home, then sweep again.

**Harvest** the lab:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab harvest --json <lab-id>
```

It writes `harvest/harvest.md` in sections of its own, graded grounded,
partial or blank as a lifeboat's are, citing each
finding's probe records. `candidates` are the product findings, each with the
`command` that files it as a capture found during the lab once `--remedy "<the
fix it proposes>"` is added to it (capture refuses a new issue without one).
**File nothing yourself**: Show the candidates and let the user decide, under a `Product` chip, and
note any without a `refutation`. When a finding cites no probe record or evidence, or one that is
missing or incomplete, `gaps` names it, the exit is 1 and nothing is written.

When the lab collected the decision adapter's shadow pairs, the harvest also
carries `agreement`. A judgement type is put in shadow by setting
`oracle.judgements.<type>` to `shadow:<provider>/<model>` in
`~/.abcd.noindex/config.json`. The host keeps deciding, and each answer the
adapter gives beside it is appended to `pairs.jsonl` in the newest lab home.
The adapter is the first candidate, a typed-decision model such as
`typesafe/jev-1.13`, unless the provider's block names the model in
`logprob_models`: then it is the second, a small text model whose options are
scored by the log-probability of their one-token labels. Each pair names the
`<provider>/<model>` that answered; the harvest counts by type, so compare the
two candidates in separate labs.
Two steps go through the router today, so theirs are the types whose pairs
are kept: the drain's judgement before a lane opens (`eligibility-residual`),
and embark's lesson ranking (`embark-lesson-ranking`), one pair per lesson once
the host's scores are handed back. Every other type stays on the host whatever
its route says (the drain and `embark lessons` each print a diagnostic for a
route set on such a type), and a lab with no pairs has no `agreement`.
For each type, `agreement` gives `pairs`, `compared` (the adapter answered),
`agreed`, `skipped` (the state was over the model's window, or the call
failed), `rate`, and the compared and agreed counts in four probability
`bands`, which the text prints on the line under the type's. It ends with the `note` line, naming the lab home and the count. Show
the user the rates and the note: a research note filed from it is the evidence
a ruling turns a type on with (`<provider>/<model>`, no `shadow:`), and turning
a type on is the user's decision, never yours.

**Plan a model matrix run** in a lab whose preflight passed:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix --json <lab-id> <declaration.json>
```

It shows the plan and writes nothing: `cells` (each cell's role, model and
`source`: host, openrouter, local or provider), `copies` (the pilot and the most
the run may make; a pilot is 3 to 5 copies a cell, and 1 or 2 are accepted only
with `repeats.quick_look` true and `repeats.max` the same figure), `cost` (the expected cost by source at the most copies,
reckoned only from each cell's declared `cost_per_copy`, a judge's being its
cost per answer, a reviewer's counted at an answer for each builder copy and a
seeded copy of each; a metered source with a
cell that declared none says `not estimated; bounded by your cap`), `spend_cap`
and where it came from, `load_cap` and `cores`, `time` (a bound when every cell
declares `minutes_per_copy`, a reviewer's being its minutes per answer, otherwise
known after the pilot), `judges` (each
with its `note`), `hidden_tests` (each code task's `folder`, its test `command`
word by word, and the `consent` line the person agrees to), and the `digest`
naming exactly this plan, with `approve_with`, the command that starts it.
Building it makes no network call and fetches no price. Show the person the
whole plan in plain words: the copies, what it may spend against the cap, the
load, the time and the judges, and each code task's hidden-tests folder and
command with its consent line, word for word. The digest covers them, and
recording the run is the person's own act.

**The person records the run**, once they have seen that plan and said yes to
it, with the digest it carried:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix --json <lab-id> <declaration.json> --approve <digest>
```

**Never run it for the user.** The shell guard refuses it to an agent, in
either form, as `abcd-lab-matrix-approve` (and under another program name as
`abcd-lab-matrix-approve-any-program`): give the person the `approve_with`
line and let them run it. Nor write the run's records by hand: a shell line or
a file tool writing into the lab's `state/matrix/` is refused as
`lab-matrix-store-write`, since launching and judging a cell read them back,
and so is a line that moves a folder above them away and a tree back to its
name. The guard reads the path by the store's own suffix
(`lab/<root-sha>/<lab-id>/state/matrix` below abcd's home folder), however the
line spells what comes before it (`~`, `$HOME`, a variable), and refuses a
write it cannot place on a line that names abcd's home folder and the store
or `state/matrix`, named however quotes or a backslash split the names, or by
a glob, a brace, a group, `$'…'`, `${…}`, a substitution or a backslash-newline
in a name where that folder sits (below `~`, `$HOME` or the account's home, or
in a relative word in a directory the line does not fix); `touch */*` from a
repository, or `ls /tmp/*/*`, names nothing. A relative word resolves in each
directory its command may run in, which one walk of the line works out: a cd
inside a `( … )` group or a substitution holds only there, one in a `{ …; }`
group holds after it, and a cd that fails leaves the shell where it was, so a relative cd after it starts from every directory the shell may stand in, where each cd went and where the shell stayed (`cd <home>; cd build 2>/dev/null; cd lab/…` reads `<home>/lab/…`), whatever leaves the cd untaken (`true ||`, a branch not taken, `&`, a pipe, `env cd`, `command -v cd`), though a climb above a component the line does not fix (`$ROOT/..`) is not followed from where the shell stayed, a cd an `&&` list joins to an earlier plain cd starts only where that cd took the shell, while one after a cd whose success does not say it moved (`! cd`, a cd reading a pipe, `env cd`, `command cd`, `nice cd`) starts from where the shell stayed too, and a loop's pass does not start again from where an earlier pass stayed; a case arm's pattern inside a group or a substitution closes no group, wherever the case stands at a command's start (after `then`, `!`, `time`, `{`, `do`, `else`, `&&`, `||`, `|`, `coproc` with or without its name, zsh's `repeat N`, or in an `always` block), with its `in` on the next line or with no arm (`case x in esac`); a `(` glued inside a word that the line does not close before a `;`, `&`, a newline or a redirection (`<`, `>`, `>>`, `>|`, `&>`, `<<`, `<<<`, with or without a descriptor; zsh's numeric range `<1-5>` is none) (`echo a(b ; …` or `false a(b >/dev/null || …`, which bash refuses and zsh under `noglob` reads as one word) leaves the rest of the line unfixed, with abcd's home folder among its directories where the line names it, so no cd after it is lost; and `cd $OLDPWD/…`, `cd ~-/…` or `cd ~1/…` (with `:h` modifiers or a `%/*` trim on `$OLDPWD`) starts from every directory the shell stood in on the line, the one the session started in among them and abcd's home folder where the line names it, and leaves the place unfixed. A climb from the session's directory in a cd (`cd $PWD:h:h:h`, `cd ${PWD:h}`, `cd $PWD/../..`, quoted or not) is followed from the directory the walk has the shell in, as it is in a write's target, so a relative cd after it reaches abcd's home folder from a worktree in the store; a trimmed one (`${PWD%/*}`) reaches every folder above that directory up to abcd's home folder, and leaves the place unfixed. The cd reader fails closed: only those exact, known forms are followed. On a line that names the shell's own directory (`PWD`, `OLDPWD`, `pwd`, `~+`, `~-`, `~N` or the directory stack), a cd operand whose value the walk does not fully resolve and can come from that directory (any modifier other than a run of `:h`, such as `:a`, `:A`, `:P`, `:q`, `:u` or `:l`; a nested `${${PWD:h}:h}`; a value the line set from a climb or from another such value, `w=$PWD:h:h:h; cd $w`), can lead to any directory: every folder from each directory the line stood in up to abcd's home folder, and that folder, with the rest of the operand joined to each, and the place is unfixed. So can an operand holding a command's output other than mktemp's, on such a line, where the operand climbs after the output (`cd "$(git rev-parse --show-toplevel)/../.."`), or where a command the line substitutes names a path from where the shell stands (`cd "$(realpath ../..)"`). A plain copy of the shell's directory used as it is (`old=$PWD; …; cd "$old"`, and `root=$(pwd)` or `root="$(pwd)"` with `cd "$root"`), and `cd "$(pwd)"` itself, is a directory the line stood in; any copy, made by `$PWD` or `$(pwd)`, is read so only where the operand uses it untransformed (a trimmed copy, `cd "${old%/*/*/*}"`, can lead to any folder above it, up to abcd's home folder), and any copy, or `$PWD` itself, only as the one operand of a cd: with a second operand (`cd "$root" ../../..`, `cd "$(pwd)" x`, `cd $PWD ../..`) none is a return, and the cd can lead anywhere. A line holding a `( … )` group reads no copy `$(pwd)` made, so `here=$(pwd); (cd /tmp/x && make); cd "$here" && tar -xf /tmp/a.tar` is refused, a known over-refusal. A tree placed on abcd's home folder itself (`cd <home>; cp -R /tmp/prep/lab .`, a `tar -x` run there, a source the line does not name) is a folder on the way to a lab's `state/matrix/` and is refused, while a copy, move or link whose sources are named and cannot be `lab` (`cd <home>; cp /tmp/p/config.json .`) is left alone. Only a command that creates, copies, moves, links or extracts a tree places one there; one that reads a file or changes its metadata alone (`chmod`, `chown`, `chgrp`, `touch`, `ls`, `stat`, `xattr` and the like) does not, so `cd <home> && chmod 700 .`, `chmod -R go-rwx .`, `chown -R "$USER" .` and `touch .` are left alone. The directory after a cd is known only where the cd, after its options, has exactly one operand that cannot split into two: a literal word, a quoted word, a word whose only unquoted expansions are plain names, names whose modifiers or operators keep them one word, or command substitutions (`cd $REPO`, `cd ${HOME}/src`, `cd $PWD/..`, `cd $PWD:h`, `cd ${REPO:-.}`, `cd ${PWD%/*}`, `cd $(git rev-parse --show-toplevel)`, read as its value or, empty, as a bare cd into the home directory), or a quoted expansion of one value (`cd "$d"`, `cd "$(mktemp -d)"`, `cd "${REPO:-.}"`, `cd "${0%/*}"`, `cd "$d:h"`). Any other cd leaves the directory unknown whatever its words spell, since zsh's `cd old new` swaps the first operand's text in the shell's directory for the second's: two or more words (a brace expansion makes them), any other unquoted expansion (`$@`, `$!`, arithmetic, a default that can glob, split or expand, `${d:-*}` or `${d:-$x}`, a subscript, `$d:s/a/b/`, zsh's `$=d`, an array's name or one of zsh's own arrays, `$path`, `$argv`), a plain name or substitution on a line that can turn on zsh's word splitting or `GLOB_SUBST` (`setopt shwordsplit`, `setopt globsubst`, `set -y`, `emulate`), a glob, a quoted expansion that yields one word per element or field (`"$@"`, `"${a[@]}"`, a subscript, zsh's `"${=d}"` or a `(…)` flag), a quoted name the line makes an array (`a=(…); cd "$a"`, `declare -a a`; a declaration with no array option, `export REPO=…`, makes none), an `eval` or zsh's `emulate … -c` whose text can hold a cd (an `eval` of one command's output alone, `eval "$(brew shellenv)"` or `eval $(ssh-agent -s)`, leaves the place unfixed instead, since a swap through that output is no line written by mistake), a `source` or a `.` whose file can, and a cd in a function's body. The text an `eval` or `emulate -c` runs is read by an allow-list: it holds no cd only where every word of it is plain, letters, digits and `_ - . / = : , + %`, and none is `cd`, `pushd`, `popd`, `chdir`, `eval`, `source`, `.`, `builtin`, `command`, `exec`, `emulate`, or a word that defines an alias, a trap, a builtin, a function or a named directory or sets an option (`alias`, `unalias`, `disable`, `enable`, `trap`, `autoload`, `zmodload`, `functions`, `hash`, `setopt`), so `eval alias x=cd; eval x ../..` leads anywhere; a quote, a backslash, a `$`, a backtick, a brace, a glob byte or a `~` in it, or a word the line does not fix, can spell a cd (`c\d`, `c""d`, `x=cd; $x`). The file a `source` runs is read where the line fixes it, under each directory the shell may stand in and in both shells' search orders, and is judged by an allow-list too. A file whose every command is a plain assignment (`NAME=value` or an `export` of one or of a name, whose value reads at most a parameter by its bare name, `$NAME` or `${NAME}`, with no zsh subscript or modifier after it and no other expansion, subscript or array; a `.env` file) may set any name but a parameter bash 3.2, bash 5 or zsh 5.9 reports as its own (measured from each shell) and `CDPATH`, `cdpath`, `HOME`, `PWD`, `OLDPWD`, `ENV`, `BASH_ENV`, `ZDOTDIR`, `NULLCMD`, `READNULLCMD`, `IFS`, `PS4`, `PROMPT_COMMAND`, and bash's `POSIXLY_CORRECT`, `GLOBIGNORE`, `EXECIGNORE`, `BASH_COMPAT` and `BASH_XTRACEFD`, which it does not report while unset, so `set -a; source ./.env; set +a; npm run build > build.log` is left alone; one that also sets `PATH` is read as setting it, as below. Any other file can change the directory unless every command in it is a `[`, `test`, `if` or `case` structure, a plain assignment, or an `export`, `unset`, `typeset`, `declare`, `local` or `readonly` (without `-i`) of a name a virtualenv's or conda's activate script sets (`VIRTUAL_ENV`, `VIRTUAL_ENV_PROMPT`, `PYTHONHOME`, `PS1`, `GSETTINGS_SCHEMA_DIR`, `XML_CATALOG_FILES`, a name opening with `_OLD_VIRTUAL_` or `CONDA_` or ending with `_CONDA_BACKUP`, and `PATH`, below), one of `echo`, `printf` without `-v`, `true`, `false`, `:`, `return` with a number, `hash -r` and `rehash`, `uname` or `cygpath` inside a substitution, or a call of `deactivate` after the file has defined it at its top level, outside any `if`, `case` or loop, with a redirection only to `/dev/null` or between descriptors; every function body the file defines is judged by the same rule, since the line can call it after the source, and `deactivate` is the only function it may define. Any other name (`HOME`, `CDPATH`, `histchars`, `NULLCMD`), any other command (`alias`, `trap`, `read`, `autoload`, `setopt`, `emulate`, `print`, `let`, a loop, another source), a command of redirections alone, a function of any other name, and, anywhere in the file's text, `[[`, `((`, `$((`, `$[`, zsh's `$~` or `${~`, a `${(…)` flag, `${!`, an expansion that assigns (`${n:=…}`), a subscript other than digits, `${n:` followed by anything but `-`, `+`, `?` or `=`, and a `printf` with any conversion but `%s`, `%b`, `%q` and `%%` (a numeric one, `%n` in any length, one an escape spells), a `*` width or precision, or an operand the file does not fix (each read as arithmetic, or storing a count, which can assign) leads anywhere. On the line, a function named `cd`, `pushd`, `popd`, `builtin`, `command` or for a listed command, and a `disable` or `enable`, in the line's own shell make every cd on the line lead anywhere, one written before them included (a function's body, a loop's next pass), and on a line that defines a function so do an `eval`, a `source` and a command word the line does not fix, which can define one; inside a `( … )` they end with it. So do a cd to a named directory (`cd ~name/…`), a cd whose relative operand both shells search where the line can set zsh's `CDABLE_VARS` (`setopt cdablevars`, `set -T`, the `options` array, an option word the line does not fix), a command of redirections alone where the line can set `NULLCMD` or `READNULLCMD`, and a source or an `eval` on a line holding an `alias` anywhere, since the file or the text is read through it. A file that sets `PATH` makes every later source on the line lead anywhere; it also changes which programs later commands run, which the guard does not judge, a known limit. So can a source where the line sets `PATH`, `path`, `HOME`, `FPATH` or `fpath` before it, in any spelling, an expansion that assigns among them (`: ${PATH::=…}`); where the file is there but is no regular file (a pipe, a folder, a path under `/dev` or `/proc`) or cannot be read in full; and where a command before it can name the file: a redirection, a copy, move or link, a command whose word can name it or a folder above it, a word the line does not fix, `print`, an archive, `find` or `xargs` (`git pull`, `npm ci` or `mkdir -p build` before it names none). A command that names none of the file's path can still rewrite it (`git stash pop`, `git checkout`), a known limit. A file that is not there runs nothing, so `source .venv/bin/activate && pip freeze > requirements.txt` and `cd proj && source .venv/bin/activate` are left alone. An activate script virtualenv or uv writes is read whole rather than by that list: a file that is one of the bash templates of virtualenv 20.38.0 to 21.17.5 or uv 0.4.0 to 0.13.15, filled as each tool fills it, cannot change the directory and sets `PATH`, so the same lines after one are allowed; a copy edited in any byte is judged by the list. After a virtualenv script they were allowed at v0.18.3 too. After a uv script they are allowed now: uv's test for `cygpath`, a command substitution run as a command word that v0.18.3 refused (`program-name-unknown`), is read as the `command` builtin it runs, in a stock script only, so a copy whose test runs another program is still refused. Before virtualenv 21.7.13 a folder with an apostrophe leaves the script's quotes unpaired, and a line that sources it is refused as unparsable, as at v0.18.3. Two sources on one line are refused when a relative write follows, whatever the files hold, since the first leaves where the shell stands unfixed for the second; and `python3 -m venv .venv && source .venv/bin/activate && pip install -r requirements.txt > pip.log` stays refused, since the file is one the line writes: make the virtualenv and activate it as two separate commands. A source inside a string a shell runs is judged the same way (`bash -c 'source .venv/bin/activate && pip freeze > requirements.txt'` is allowed, as at v0.18.3): a shell that is its command's whole program, with only plain options before the string and no startup file named on it or earlier on the line, is not read as a command that writes the file, but its own redirections are, so `bash -c 'source ./env.sh && touch stamp' > env.sh`, which empties the file before the string sources it, stays refused; a shell `xargs` or another wrapper runs, which can run the string again, or one handed a startup file is still counted as one that can write it. The file is judged as it stood when the line was checked: one a job started earlier replaces between the check and the run is not seen, a known limit. A line that can set `CDPATH` or `cdpath`, in any spelling or through a name it does not fix (a word that only prints the name, as `echo cdpath` does, sets nothing, and neither does an `eval` of one command's output alone on a line that defines no alias, so `eval "$(brew shellenv)"; cd build && cmake .. > c.log` is left alone), or a session whose environment holds one, makes a cd whose relative operand both shells search (not opening with `./`, `../` or `~`) lead anywhere. After it a relative write, a directory made or an archive unpacked where the shell stands is refused on any line, after a later cd too, since a cd that fails leaves the shell where it was; a path spelled in full is judged as written. A write the line makes through a program the guard does not read as a writer is not caught there, a known limit: the rule catches a mistake. A cd
whose operand the line does not fix, `cd -`, a popd with no pushd, `CDPATH`,
`eval`, `source`, `chdir`, `env -C` and more cds than the guard
follows leave the places after it unfixed; text a value places is judged as the same text written in that place, in a write's target, a redirection's, a cd's operand and the command word, whatever set the value (an assignment, a for list, `export`, `declare`, `typeset`, `readonly`, `local`, or `read` from a here-string): a pattern operand reads the same written or placed (`cd */`, `for d in */; do cd "$d"`, `d=* && cd "$d"`), a loop that writes in each folder it lists (`for d in */; do touch "$d/x"; done`) is judged as `touch */x` is, and a pattern of abcd's home folder placed in a cd (`v='.abcd.noinde[x]'; cd ~user; cd $v`) as the same cd written. A
loop's body is walked again from where its last pass ends, so a relative cd a
loop repeats leaves the body and what follows unfixed, and a relative name the
loop writes is judged in each directory its passes reach. The walk spends one budget for the whole line, 64 passes over loop bodies counted across every loop, a nested one and a string a command runs included, so nesting loops deeper adds no passes; once it is spent, or a pass reaches more directories than the walk follows, no body is walked again: the loop leaves its place unfixed with more directories than the walk follows, and each command in its body is judged in every directory the loop reached. A place holds at most 16 directories, none more than 64 folders deep (a cd that leads deeper is one more directory than the walk follows), and a plain word that names none of the store's folders is not read in each of them, so the time reading a line takes grows with its length, not with its square, its loops' 64 passes included, however many relative cds it repeats (`case $x in a) cd d;; esac` over and over) and however deep its `${…}`, `$( … )` and backticks nest. A function's body,
from its definition on, and text run later (a `trap`'s string, `eval`, a
shell's `-c`, a value run as the command word) are judged in every directory
the line names. A command that reads a value (`echo`, `printf`, `realpath`,
`ls -d`, `dirname`, `read`, `printf -v`, `xargs`, `mapfile`) carries it
wherever its output is used: in a substitution standing in a write target, a
cd operand, an assignment or a command word, on the left of a pipe, or into a
variable read later. A value placed in a redirection's target (`>`, `>>`,
`: >`, `exec 3>`) is a write target. So `for d in */*/; do (cd "$d" && make >
build.log); touch "$d/.built"; done`, bare, in `bash -c '…'` or in `$( … )`,
names nothing. A `..` after `~`, a variable or any component the line does not
fix, `~-` and `~N` leave the places after them unfixed, `~+` and `$PWD` (with zsh's `:h`, `$PWD:h`, the folder above it) are the
directory the walk has the shell in, in a cd as in a write, and a climb through abcd's home folder from a worktree in
it names it. On any other line, one that names abcd's home folder
through a worktree included, it refuses only a write it cannot place whose own
target spells `state` then `matrix`, or `state` then a name the line does not
fix; spell such a target as a full path the line fixes. A component carrying a value is read by the bytes it spells around the value, a value being all zsh reads after the `$`: every digit of a positional (`$10`), a subscript (`$a[1]`, `$argv[1]`, `$@[2]`) and a modifier (`$x:l`, `$x:h`, `$x:t`), and a bracket expression that holds a value (`sta[$x]e`) is a value too. It can be `state`, `matrix` or `lab` only where those bytes can (`st${x}e` and `$x:l` can be `state`; `$name.txt`, `test-$$.log` and `db-$(date +%F).sql` are none of them), where abcd's home folder sits it can be that folder whatever stands around the value (`.abcd.no$x.index`), two values alone, side by side or glued (`$A/$B`, `$out/${f##*/}`, `$DESTDIR$PREFIX/$NAME$EXT`), spell neither name (a glob beside a value, `$a*`, or a quoted `$'…'` spells bytes of its own), a value before a bare `*` (`"$BIN"/*`) spells no `state` then `matrix`, and a `/` inside `${…}`, `$( … )` or backticks divides no path (`${d%/}.log` and `$(basename "$d").log` are one name), so `echo "$x" > "$dir/$name.txt"`, `chmod +x "$BIN"/*` and `pg_dump db > "$BACKUP_DIR/db-$(date +%F).sql"` are left alone. A value the line itself sets to a plain name holding no `/` (`v=harvest;`, `for v in v1 v2; do`), or to a path of a file name's bytes and slashes with no `..` (`L=~/.abcd.noindex/lab/<sha>/<lab-id>;`), stands for exactly that name, as the name written in its place does, where every use of it follows an assignment the line is sure has run in the same shell (one standing as a command of its own, outside a pipe, either the first of a list before the use or joined to the use by `&&` alone) or stands in the body of a for over it. It holds across the whole ordinary command list (`;`, a newline, `&&`, `||`, `|`, `if`/`then`/`fi`, the bodies of `for` and `while`, a leading `cd …&&`), so `v=harvest; cp notes.md <lab>/$v/notes.md || echo failed`, `cd /tmp/site && for v in v1 v2; do cp out.html <lab>/$v/index.html; done` and `mkdir -p /tmp/o && name=draft && cp report.html <lab>/$name/report.html` are left alone; a value set to `state` or `matrix` anywhere on the line is still read as that name (`v=state; cp r.json <lab>/$v/matrix/…` is refused), and one the line may not have set where it is used (a prefix to one command, an assignment behind `||`, in a pipe, a branch, a loop's body, a group or the background, a use before it, a modifier, or a use inside a string another shell runs) is read as any value. This reader is an allow-list: it places a value only on a line where every construct is one it fully models, and a value stands for its text only where nothing else on the line could change it, so on a line holding a command word that is not a plain unquoted literal (a quote inside it, a value, a substitution or an escape: `e'v'al`, `$c`) or that can set a variable or run text in this shell (`eval`, `read` and its kin, `source`, `.`, `declare`, `typeset`, `local`, `export`, `readonly`, `integer`, `float`, `private`, `nameref`, `mapfile`, `readarray`, `let`, `unset`, `getopts`, `trap`, `fc`, `sched`, `emulate`, `alias`, `function`, `autoload`, `zmodload`, `builtin`, `command`, `exec`, `noglob`, `nocorrect`, `enable`, `disable`, `set` but for `set -e`, `-u`, `-x` and `-o pipefail`, `setopt`, `unsetopt`, `shopt`, `pushd`, `popd`, `dirs`, `case`, `select`, `coproc`, `repeat`, `foreach`, `!`, zsh's builtins that set a named variable, `printf` or `print` with `-v`, `wait` with `-p` and zsh's `stat` with `-A` or `-H`; after `time`, the command it times), or syntax that starts a subshell, a function or an assignment the reading does not follow (a `(` or `)` outside quotes and outside `$(…)`: a group, a function definition, a glob qualifier, `((…))`; a `{` or `}` standing as a word, or `{fd}>`; `$((…))` or `$[…]`; a `${…}` holding `=`, `(`, a backtick, `++` or `--`, or `${ …}`; a `$(…)` or backtick whose body assigns; a background job), and on a line holding any construct it does not fully model (a here-document whose delimiter is not one plain word, or whose body can expand, its delimiter unquoted and a `$`, a backtick or a backslash in its body (any other is read as input from nowhere); a `#` that begins a word, outside quotes or inside a `$(…)`, a backtick or a `${…}`; a carriage return; a backslash-newline; a `$'…'` or `$"…"` string; a quote of either kind inside a `${…}`; a `$(…)` or backtick whose body holds a quote, a `$(`, a backtick, a `#`, a `<<` or a newline), no value is placed and every one is read as any value. A here-string (`<<<`) is a redirection whose word is read as any other word is. A word handed to a command (`grep -n read notes.md`, `docker exec c ls`), `printf` and `print` without `-v`, `stat` without `-A` or `-H`, `time`, `wait` without `-p`, `hash`, a `(` inside quotes or inside a `$(…)`, a `$(…)` whose body assigns nothing and a brace expansion change no variable and count for nothing, so `for v in v1 v2; do printf 'copying %s\n' $v; cp out.html <lab>/$v/index.html; done` is left alone. A `git -C <dir>` whose subcommand only reads (`status`, `log`, `show`, `diff`, `rev-parse`, `ls-files`, `cat-file`, `archive` and the like), with no git option but `-C`, `--no-pager`, `-P` or `--no-optional-locks`, no option naming an output (`--output`, `--output-directory` or an abbreviation of one git accepts, `--outp`; archive's `-o`, alone or bundled with other letters, `-vo`; `--oneline` names none) or a command (`--exec…`) and no word the line does not fix, writes nothing for this rule, as the same command run in that directory does not, unless the line sets one of git's own variables (`GIT_…`): `git -C /tmp/r log > <lab>/harvest/head.txt` is judged by its redirect alone. Any other `git -C` is a write the guard does not place. Where a word otherwise names abcd's home folder and its lab store, though, a value whose expansion can write a `/` stands for any number of components: a component of values alone (`<home>/lab/$e/<sha>/<lab>/state/matrix/…`), a `${…}` whose word holds a `/` or a value (`${x:-state/matrix}`, `state${x:+/}matrix`, `${x/a/\/}`), a substitution, `$OLDPWD`, and, on a line holding one of those, a value glued to other bytes; only the trims `%`, `%%`, `#` and `##` add no `/` of their own. Such a write is refused. Only what the line writes is judged, and the names that make a line one naming abcd's home folder and the lab store are read from what a shell reads as words: a pattern byte inside quotes, a sed expression and the body of a here-document a listed reader such as `cat` takes as data name nothing, though a here-document's text counts as a target wherever its output can reach another command, so a line that edits a worktree's file with `sed -i ''` or writes a script that mentions `state/matrix` is judged by its targets alone; a quoted word that a later `sh -c`, `eval` or unquoted expansion reads as a pattern able to spell one of those folders still counts. A placed value that is a full path the line fixes is that path wherever the line uses it, and a folder named only by `mktemp -d`, on a line that sets no `TMPDIR`, is in the temporary folder, not below abcd's home. Ordinary lab work stays allowed: a cd into a lab's `state/src` and a write there, or a write to the lab's `report.md` or `findings.md`; what the rule keeps is the matrix run records under `state/matrix/`. Where the walk leaves a
place unfixed, a relative write there is judged as one the line does not fix,
and one into the directory itself as a tree placed in each directory the walk
names. Nor set `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` or
`XDG_CACHE_HOME` on the line that launches a cell: it is refused as
`abcd-runner-xdg-home-lab-matrix-launch`, which reads `launch` as any operand,
so `abcd lab matrix report` of a run named launch is refused under one too. The plan is built again and must carry that digest;
an approval naming another plan is refused with nothing written. The run then hands
off every pilot copy: `copies` lists each one's `key`, `state`, `clone` (its own
clone of the frozen commit under a random alias, outside every checkout) and
`brief` (what the copy is asked, naming no task id, cell, route, model or path
on this machine). A
clone bound for a provider passes the launch bundle's secret scan first, over
its checked-out tree and the frozen commit's own message, author and committer,
and a hit leaves the cell `refused`. A host cell's copy is `handed_off`: it is yours to
make, below. A runner cell's copy is `awaiting_runner`: it is launched with
`lab matrix launch`, below, and nothing stands in for its runner, so never make
it yourself. A code task whose declaration names `hidden_tests` (a folder
outside the checkout) and `test_command` (the command that runs them, word by
word, with no shell between) has its tests read from that folder and placed
outside every clone before any copy is handed off, kept by content in the
run's state. The folder is refused, with the run's record written and no copy
handed off, when it lies inside the checkout, any worktree of it or the clone
store, or holds one of them (compared in any letter case), when any part of
its path is a link, and when it holds a link, a git directory or anything but
regular files; a frozen commit that already holds a hidden test leaves every
copy of its task `refused`. Refused, exit 2, with nothing
written: a metered cell with no spending
cap (set one in the declaration's `spend_cap` or `matrix.spend_cap` in the
person's own machine configuration, never the repository's), a local cell with
no load cap or one at or above the cores, a route this machine's runners refuse,
an OpenRouter or local cell with no pin, and a stale approval.

**Make each host cell's copy and hand it back.** Show a copy's hand-off with:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix copy --json <lab-id> <run-id> <task>/<cell>/<repeat>
```

Hand its `brief` to a fresh sub-agent started in its `clone`, which the brief
calls the current directory, and working nowhere else,
telling it nothing more of the run. Hand the copy back with a receipt file,
`{"schema_version": 1, "outcome": "made"}` or `"failed"` with a `reason`, with
`harness_version`, `model_served`, `started_at`, `finished_at`,
`model_time_ms` and `gate_wait_ms` where known.
A made code copy whose task names its hidden tests carries no score: abcd runs
them itself as it takes the copy back, and a score in its receipt is refused.
That hand-back runs the whole hidden suite before it returns, for up to its
deadline of 30 minutes: give the command that long, or run it detached where
your harness ends a command sooner. A hand-back stopped before the run ends
writes nothing and is made again the same way.
Only for a code task that names none, run its hidden tests against the clone
yourself, through the load gate, outside the clone, and add
`"score": {"passed": <n>, "total": <n>}` from them:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix copy --json <lab-id> <run-id> <key> --receipt <file> --transcript <file> [--answer <file>] [--form doc-fidelity|consistency]
```

`--transcript` is the sub-agent's transcript, which the compliance check reads
for reads outside the clone (without it that rule is unexamined and the copy is
reported apart). A writing copy names its document with `--answer`; a check
copy its answer with `--answer` and `--form`. The copy is checked for
compliance first, and the trial (`status`, `reason`, `score`, `compliance`) is
written once. Where abcd runs a code copy's hidden tests, it reads the copy's
tree before the compliance check (the trial's `tree_digest`), then runs the
task's `test_command` in an export of that tree with the hidden tests added,
never in the clone, as one process group with an allowlisted environment
carrying no credential, its search path without the checkout's own folders or any
virtual environment's `bin`, so a `test_command` whose program is found only
there is refused when the run is planned, before any copy is paid for. The hidden
tests' export leaves out only `.git` and carries only a relative link that leads
down its own tree, so a copy holding any other link, as installed packages often
do, is `unexamined` and not scored. The group
is killed whole at its deadline of 30 minutes, or when
abcd receives an interrupt, a termination or a hangup during the run. Should
abcd be stopped in a way it cannot catch, the group ends itself: a shell that
leads it kills it whole 30 seconds past the deadline, or as soon as abcd is
gone. A process that leaves the group by its own act is beyond it. The score
is abcd's, not the host's word: the command's exit status gives passed or
failed (a score of one test), a run abcd did not see end leaves the copy
`unexamined` (a group ended before its command's end was seen among them),
and the trial's `hidden_tests` says `placed_and_run_by_abcd`.
What the tests printed is kept beside the trial with every place and
credential withheld. The run is not sandboxed: the copy's code runs as this
account, so say so to the person before they consent. Otherwise the trial says
the host, not abcd, ran the hidden tests, and its `unpinned` marks the score as
`self_reported`. Either way it marks the model served, the harness version and
the times as `self_reported` where the receipt gives them and `trial.calls` as
`not_reported`, since a host copy carries no call receipts. A writing copy's
document is kept only once its trial passes the secret screen. A check
copy's clone is deleted only once its trial is written. Refused, exit 2, with
nothing written: a runner cell's copy, a copy already handed back, a receipt,
score or answer that does not validate, and a trial the secret screen refuses.
A refusal raised once a check copy's findings are recorded, or a writing copy's
document is kept, says so instead.
Hand back every host copy you were handed, a failed one with its reason: a copy
never handed back is in no rate, and the report names it.

The hand-back of a code copy, and a launch, also answer `sized`: where each
code task's repeats past the pilot stand. Until every copy of the task handed
off holds its trial it is `awaiting_pilot`. The hand-back or launch that ends
the pilot sizes it once: each builder cell is handed off the copies the power
estimate asks of it, from the pilot's pass rates, to detect the declaration's
`repeats.min_difference`, never past `repeats.max`, and a metered cell only the
copies the spending cap's remainder covers at its `cost_per_copy`. Each cell
names its `needed` and the `repeats` it is sized to, and `held_by` says what
held it short; `handed` lists the new copies, which you make and hand back as
you did the pilot's, and a runner cell's wait for the next launch. A task with
no `min_difference`, or whose review is drawn already, is `not_sized` and stays
at the pilot. One `held` found another sizing or a review draw at work past the
wait and sized nothing; a sizing sizes, before it lets go, any pilot that ended
while it worked. A sizing that fails once the copy's trial is written exits 2,
saying so. `abcd lab matrix launch` sizes the run again whatever it launches,
even on a run with no runner cell, and a sizing cut short resumes there.

**Launch the runner cells' copies** once the product thinker has said yes to
the run, under a `Product` chip, telling them it may spend against the cap. Tell them too, before they say yes,
what the plan's `not_sandboxed` says: the runner and each copy's code run as
this account on this machine and are not sandboxed. The launch runs in the foreground
for as long as its copies take, which can be hours: when a host's command time
limit would cut it short, ask the technical facilitator, under a `Tech` chip
(while the facilitator is on auto, with the line `Only you: other-reserved, commands/lab.md asks for your own terminal` in the question),
to run it in a plain terminal.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix launch --json <lab-id> <run-id> [<task>/<cell>/<repeat>]
```

A launch starts agents, so it reads `runner.sandbox.off` in the person's own
`~/.abcd.noindex/config.json`. `false` asks for a fence, which abcd cannot give
yet: the launch exits 2 before any copy is claimed, every copy still awaiting its
runner, and names the switch. `true` runs the copies and judges unfenced, and the
launch says so once, on stderr. The switch is the person's own setting, never one
to write for them.

It launches every `awaiting_runner` copy, or with a key that copy alone. The
local models' copies are made one at a time, and beside them each remote
provider's, one at a time too, the remote ones together at most as many at once
as the run declares. Each copy's runner is started in its
clone, in the runners' cell mode, on the copy's blind brief, which sits with
its answer in the hand-off store outside the clone; nothing stands in for the
runner, and a provider down before the copy began is tried again on the same
pin. A copy whose launch something apart from its model refused or ended did
not run: its `status` is `not_started`, whatever its model had done, with the
`reason` (its program missing, its login or key refused, its route refusing it
at a spending cap, the run's own cap reached while it ran, its provider down, or
its harness refusing the read of its brief or the write of its receipt that abcd
asked for, and ending the session there). It is never scored and is not launched
again, and what it had spent still counts against the cap.
Where its model had begun, its cell is drawn unranked until that copy is made
again (see the report). The cap counts what each harness reports of its spend,
so set a spending limit on the run's key at the provider as well.
A copy that reached its time limit, changed nothing, or ended on any other
refusal, every refused shell call among them, is its cell's failure.
`copies` lists each copy's `key`, `state` (`launched`, `interrupted`, or
`refused` when the secret scan, run again first, refuses its clone; a copy left
`awaiting_runner` names why, as when the spending cap's remainder does not cover
it), `status` (its trial's, where one is written) and `reason`. A made code copy
whose task names its hidden tests is scored as its launch ends by abcd's own
run of them, as a host copy is; while that run is at work, or where it
reaches no outcome (it was stopped, or the command could not start), the copy
stays `launched` with no status, and once no launch is at work, handing it back with `lab matrix copy --receipt` and a receipt of
`{"schema_version": 1, "outcome": "made"}` runs them again. For a code task
that names none, a made copy is `launched` with no status: run its hidden
tests against its clone yourself, through the load gate, outside the clone,
and hand back its result alone with a receipt of `{"schema_version": 1,
"outcome": "made", "score": {"passed": <n>, "total": <n>}}`. An interrupt, a
termination or a hangup kills every runner at work with its process group and
leaves its copy `interrupted`: the run's error, never the copy's score, and it
is not launched again; a launch killed outright leaves its copies read as
`interrupted` once nothing holds the run, and leaves none of their harnesses
running: each runs in a process group that ends once abcd is gone. A process a
harness moved out of that group is the one thing such an end does not reach.
What the copies earlier launches made may spend counts against the cap until
their scores are handed back.

The run's spending is added up while its copies run. Once it reaches the
spending cap every metered copy at work is ended, no other is started, and the
local models' copies go on. `cap_reached` says the cap ended a copy or kept one
from starting. A copy or a judge on claude, which
reports its cost only at its end, is handed five times its `cost_per_copy` as its
own limit, never more than what is left of the cap, and all that is left where it
declares none; it holds that until it ends. One that ends without saying what it
cost (its time limit, a stop, or killed) counts as all it was handed, except one
ended at its time limit while its provider was down, before its model did
anything, which counts as nothing. One that
stops at its own limit did not reach the run's cap. A copy's builder works on the
search path its check runs on. Steps that report tokens at a
cost of zero count at the cell's `cost_per_copy`. In a run started by hand, a
model with no `cost_per_copy` whose harness reports no cost stops every later
metered copy. The step that crosses the cap is paid for before it is reported,
so a run can pass its cap by that much.

Refused, exit 2, with nothing launched: a host cell's copy, a refused cell's,
one already launched, a key the run did not hand off, and a cell whose route,
source or pin on this machine is not the one the run recorded. One launch per
run runs at a time: a second is refused at exit 3, naming who holds the run,
so wait for that one to end. A launch stopped part-way exits 2 and says what it
wrote.

A launch of the whole run (no key) then asks each runner judge cell the run
waits for, one at a time, in the runners' cell mode: a runner reviewer on each
request of a drawn review, a runner matcher on a check's matcher request, and a
runner proposer on a check's packet once the verdicts are locked. Each is handed
its request alone, in a folder of its own in the hand-off store it may read,
with only its answer to write, and is refused the checkout, the clone store,
the lab's state, every copy's hand-off folder and every other run's folder of
the hand-off store. A judge cell runs only on a runner whose tool grants abcd can
rely on (claude today): a reviewer, matcher or proposer declared on another
runner, opencode among them, is refused when the matrix is read, before
anything is planned or spent; builder cells run on any runner. Claude holds
no provider or local pin, and a matrix cell on OpenRouter or a local model must
hold one, so a runner judge names another provider your configuration lists,
its model unpinned; one on OpenRouter, a local model or a pinned one is refused
when the matrix is read, naming the cell. That provider's `base_url` is
Anthropic's own, `https://api.anthropic.com/v1`: the claude runner hands its CLI
the model's name and that block's key, stored with
`abcd ahoy credential <name>`, and the CLI sends both there, so a block at
another address is not started. Where the store holds no key for a cell's
route, the cell is given nothing of your shell's but a vendor's own key
(`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `OPENROUTER_API_KEY`) at that vendor's
own address. A block that names a key the store lacks, while your shell holds
`<PROVIDER>_API_KEY`, is refused: store that key with
`abcd ahoy credential <name>`, or point the store at the variable with
`abcd ahoy credential <name> --home external --env <VARIABLE>`. A claude
cell with no key is refused, and so is one while your claude settings, or your
organisation's, name a key, a token, a key helper or another address, since
claude takes those over the cell's: the refusal names the file and the setting,
to take out for the run. An organisation's are read in its settings files, in a
macOS device profile and in the copy claude keeps of what your organisation's
server last sent; what that server sends as the cell starts is not checked. An
opencode cell handed a key is refused where any configuration opencode reads
sets something on the block abcd did not write, naming the setting, on a block
named `gitlab`, `google-vertex` or `google-vertex-anthropic`, which opencode
signs in to by itself, and on one you are signed in to in opencode
(`opencode auth logout` signs out). An opencode cell is started only with a key
abcd hands it: where abcd holds none (a provider no block names, a block whose
key is in neither the store nor the shell, or a block with no key whose shell
variable is no vendor's), it is refused, saying how to store one, and never
started on whatever sign-in opencode holds in your home; only a model server on
this machine needs no key. Each such refusal comes before a copy is
claimed, so none is spent. An opencode copy is started without the task tool,
so it gives no work to a sub-agent, whose spending no spending cap could see.
It works as your opencode `default_agent`, or as `build` where you set none, so
what you deny that agent is denied to the copy. Where a rule of yours that
opencode reads last gives the task tool back (that agent's own permission,
`~/.opencode/opencode.json` or an organisation's configuration), the copy is
recorded as not started, saying so: take the rule out before the launch.
The judge's answer is validated as a host judge's is before anything is
recorded, and moves the judging on as a host answer does. `judges` lists each
one's `role`, `cell`, `task`, `label` (a reviewer's), `state` and `reason`:
`answered`; `failed`, when its runner failed, refused or answered something
that does not validate, which is recorded (under a fixed reason where the
secret screen refuses its own), never asked again and never handed to you; `not_started`, when something apart from its model kept it from
beginning (its provider down on every try, its program missing, its login
refused), asked again by the next launch; or `held`, when the spending cap's remainder does not cover its
declared `cost_per_copy`. Last, `bundled` lists each scored copy whose clone is
done with: `bundled` (its tree kept as a gzipped tar beside the run's clones,
then the clone deleted), `kept` with why, or `removed` where a link or file
sat at the clone's path and was removed as it is, never followed. A writing
copy's clone is bundled once it is scored, a code copy's once its task's review
is drawn (or once scored where the run pins no reviewer cell), and a copy not
scored keeps its clone. `lab matrix copy --receipt` and `lab matrix review`
bundle too, after their own step; a bundling that fails exits 2 saying what
was written, a stop while it packs (an interrupt, a termination, a hangup) exits
130 with what was packed kept and the rest whole, and the next launch bundles
again.

**Review a code task's copies**, once every copy of it handed to you is back:
the review is drawn once, so it is refused while one is out.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix review --json <lab-id> <run-id> <task>
```

A copy is reviewed only where every file it changed outside the `.abcd`
folder at the project's root can be shown: Go, Markdown, JSON, YAML and TOML
files, `go.sum`, `go.mod` and `Makefile`, each up to 1 MiB and in no folder
named `agents` or `evals`. Any other copy gets no request: `apart` lists it
with the reason, as the report does. What the frozen commit's ignore rules
name and the commit does not hold is no part of the change a reviewer is
shown; for a copy hidden tests score, the report says how many such paths its
reviewers were not shown.

`requests` gives each reviewer cell's blinded `request` about each copy under
an opaque `label`. Hand each `handed_off` request, and nothing else, to a fresh
sub-agent, and save its one JSON answer at `<dir>/<reviewer-cell>/<label>.json`;
a request `awaiting_runner` is answered by its own runner at the next `lab
matrix launch`, and never by you; asked again, the verb shows it `launched`
with a `reason` saying how it came out. Where abcd placed the task's hidden
tests, the draw also seeds a defect into each passing copy that changed two
files or more a review reads: one file's change is cut back in a fresh export
and abcd's run of the hidden tests must then fail it. That tree goes to the
reviewers under a label of its own, keeping its source copy's key, so the
report measures each reviewer's `recall_seeded`; a copy that cannot be seeded
is reviewed as it is, and a report with no seeded copy says so in its
`limitations`. Seeding runs the hidden tests once more for each try, so the
draw can take as long as scoring did. Every request passes the secret screen
before it is stored or handed out, and a refusal draws nothing. A run that pins
no reviewer cell draws no review. Then record
them, read as untrusted input and scored before anything is written:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix review --json <lab-id> <run-id> <task> --answers <dir>
```

**Draw a writing task's judging** from its made copies, once every copy of it
handed to you is back, with one good and one bad example the person gives and
how many judges' subsets to draw:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix judge --json <lab-id> <run-id> <task> --good <file> --bad <file> --judges <n>
```

The packet, written in the run's state with its key beside it, renders every
copy as inert text with every mention of where it ran, its alias, every task,
cell, route and model and every maker withheld, however it is spelt (split by
invisible characters or by separators between its letters, in look-alike
letters, or with its version after it), and names no run, task or path.
The packet and key pass the secret screen before they are written, and a
refusal draws nothing. It is what the person's judging session shows; hand the session's verdict file
back with `--verdicts <file>` (and `--host <login>` when the host judged too,
whose rankings are reported apart).

A copy an experiment's own check scores (`declared_check`) is exported without
what the frozen commit's ignore rules name and the commit does not hold, such as
the packages its model installed. Its reviewer is shown only what that export
carries; its pack holds all of the clone but `.git`, and a clone holding a link a
pack cannot carry is `kept` whole. A copy hidden tests score is exported whole.

**Judge a check task** in two phases, once every copy of it handed to you is
back:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix judge --json <lab-id> <run-id> <check-task>
```

It joins the copies' findings by their exact keys and shows the judging's
`stage`, its `copies` (a copy the compliance check set apart is in none),
`leftovers` (the findings no exact key joins) and the declaration's `matcher`
and `proposer` cells. With no matcher declared, the leftovers stay rows of their
own and the `packet` is drawn at once. With one, the verb first draws the
`matcher_request` about the leftovers alone (`awaiting_matcher`): hand it, and
nothing else, to a fresh sub-agent for a host matcher cell, save its one JSON
answer, `{"schema_version": 1, "same": [["<id>", "<id>"]]}`, and record it:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix judge --json <lab-id> <run-id> <check-task> --matcher <file>
```

The answer is refused whole, with nothing recorded, when it names a finding it
was not shown; once taken, its pairs are joined, a `sample` of pairs is drawn
for the person to label, in an order that says nothing of which pairs the
matcher joined, and the `packet` is drawn. A matcher or proposer cell marked
`awaiting_runner` is answered by its own runner at the next `lab matrix
launch`: until then the judging stops at `awaiting_matcher` or
`awaiting_proposer` with `waiting` saying so, and once it answers the judging
moves on as a host answer does (a runner proposer's verdicts are then taken by
`--table`, with no `--proposals`). One that failed stays failed, and `waiting`
says why. Never answer for it yourself, and tell the person it waits (on auto, a question to the technical facilitator about these verdicts carries the line `Only you: other-reserved, commands/lab.md keeps these verdicts yours`). Where `waiting` says
the draw of the packet was interrupted, run the verb with no flag: it draws the
packet from what the draw recorded. The packet shows each distinct finding under a `code`,
shuffled, with no model, cell, run or path named and no verdict proposed. Show
it to the person and record their verdict on every code, locked, with
`--verdicts <file>`: `{"schema_version": 1, "packet": "<packet_digest>",
"locked": true, "verdicts": [{"code": "<code>", "valid": true}]}`. The verdicts
lock once. Then build the second phase:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix judge --json <lab-id> <run-id> <check-task> --table [--proposals <file>] [--labels <file>]
```

`--proposals` is the proposer cell's verdicts on the same packet, from a fresh
sub-agent shown the packet alone: `{"schema_version": 1, "packet":
"<packet_digest>", "proposed": [{"code": "<code>", "valid": true, "reason":
"<one line>"}]}`. It is required when the declaration names a host proposer and
refused when it names none, and its reasons pass the secret screen before the
table is written. `--labels` is the person's labels on the sample,
`{"schema_version": 1, "labels": [{"a": "<id>", "b": "<id>", "same": true}]}`.
The table gives each finding's row, each model's `scores` (precision, unique
valid findings, recall) and the `overlap`; `matcher` gives its agreement, or
`not_estimable` saying why: no matcher declared, none asked, or fewer than ten
pairs labelled. Asked again with no flag, the verb shows the judging as it
stands. Refused, exit 2, with no record written: a task with a copy handed to you
and not back, a matcher, verdict, proposal or label file that does not
validate, a second matcher answer, verdict file or table, a table before the
verdicts are locked, an answer for a runner cell, and a matcher or proposer
the run's record does not pin. A run that cannot be read is refused as it is,
whatever the task. Nothing of a check is
filed or written where the release gates read.

**Read a recorded run's report**, which writes nothing:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix report --json <lab-id> <run-id>
```

`code` gives, per task, which kind of check scored it (`check`:
`hidden_tests`, or `declared_check` for an experiment's task scored by the
repository's own check; empty where the run names neither and holds no result),
then each builder cell's `pass_at_1` (passes of the attempts
that count, the rate and its 95% `interval`), `host_reported` (how many of
those rest on the host's own report of its hidden tests), `abcd_ran` (how many
abcd placed and ran itself, which no qualifier touches), `pass_hat_k`, the copies set
apart (`not_started`, the copies that did not run, `unexamined`, `excluded`, in
no rate), `reviews`
(`confirmed` findings on failing copies, `unconfirmed` flags on passing ones),
`costs` by unit with `per_pass` and what the figure is `comparable` with
(`lower_bound` where a metered copy did not report all it spent, so the total and
`per_pass` are at least what they say: tell the person so; `per_pass_pending`
where a copy may still pass, so no cost a passing build is given), and
`model_time_ms` apart from `gate_wait_ms`; and `comparisons`, each `ranked` only
at the repeats its power estimate asks for (`needed`, from the declaration's
`repeats.min_difference`), otherwise stating `min_detectable`, the smallest
difference it could have detected, in its `note`; `limitations` names the copies
that did not run by their repeats under each reason, and what they had spent is
in `costs` but not in `per_pass`. `limitations` also names the copies that failed with their model's last turn stopped at the harness's output cap, and those cut short for another reason: they still count as failures. `cut_short` lists the ones whose model had
begun, by `task`, `cell`, `repeats` and `reason`: such a cell is not ranked on
that task until its copy is made again (by `lab matrix rerun`, or a new
experiment), so its comparisons are not `ranked`, a writing model's rating is
`unranked`, and its rates stand over the copies that count. Say which copies
and why when you show it. `flagged` lists, by `task`, `cell`, `repeats` and
`files`, the copies of an experiment that edited a test, or a file or folder
the repository's own check rests on: each is counted as any other, and its
result may be its own edit's doing, so name them beside the rate. Two kinds of
change can decide that check and are not flagged: one to a file only another file
names, such as a script a Makefile runs, and a new file the check's program finds
by itself, such as a new test file or a set-up file its test runner loads. A run recorded before abcd told these copies
apart reads as it was scored: its records do not say whose failure one was, so
such a copy stays a failure there, and only a new run tells it apart. A
comparison resting on host-reported
results says so in its `note`, with `host_reported` set, and a limitation names
those copies. `writing` gives each model's
`ratings` (a regularised Bradley–Terry rating, its `interval` and whether it is
`separable`), `agreement` (alpha with an interval, or `not_estimable` saying
why; on the order of copies, nought is what judges ranking at random reach),
`good_enough` and each copy's length; with fewer than three judges,
`floor` says so and `rankings` holds each judge's ranking instead. `check` gives
the table the person's locked verdicts unlocked, null until then. `drift`, on a
re-run, lists every field that drifted from the first run with both values.
`unreturned` lists every copy handed off that holds no trial, by task, cell
and `state` (`not_handed_back`, `awaiting_runner`, `launching`,
`awaiting_score` for a launched code copy waiting for the result of its task's check,
`interrupted`, `refused`, or `never_handed_off` when the run's start stopped
before it), with its `repeats`; each code cell counts them too (`launched` for
the three launch states), and none is in any rate. Show the person the rows and read them `limitations` and `improvements` in
plain words: a comparison that is not ranked is not a result either way.

**Re-run a recorded run** from its own declaration, by its id in the lab or a
run's folder carried from elsewhere:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lab matrix rerun --json <lab-id> <run-id|run-folder>
```

It shows the plan as the first form does and writes nothing; the person records
the re-run, once they have seen that plan and said yes to it, with the digest it
carried (`--approve <digest>`), which the shell guard refuses to an agent as it
refuses the first form's. The re-run's record is written beside a copy of
the first run's records, its pilot copies are handed off as the first form's
are, and its report shows the drift. Refused, exit 2, with
nothing written: a run the lab never recorded, a folder holding no run's
records, a run whose frozen commit is not the lab's pin, a run whose records
the secret screen refuses, and a stale approval.

Exit codes: `0` done; `1` a gate refused, or a halted lab refused a probe or a
matrix verb; `2` the request was refused (no checkout, an unknown lab, a bad
name, question or pin, a matrix verb in a lab with no passing preflight), with
nothing written unless the message says what was (a matrix verb refused after
a write, such as a launch stopped part-way); `3` another launch holds the run,
and nothing was launched.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout. In a checkout the
person has listed in `~/.abcd.noindex/dogfood-roots`, or a worktree that
checkout records, `"${CLAUDE_PLUGIN_ROOT}/abcd" hook dogfood-binary` prints
the path of a build of the reviewed branch's tip, as the remote that line
declares last reported it, once it is ready: run that path in place of the
plugin-root binary, and the plugin-root binary while it prints nothing.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain lab` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd lab [flags]`
  - An example call is `abcd lab`.
  - What usually follows:
    - `abcd lab mint "<question>"`, to open a lab for a new question.
- `abcd lab harvest <lab-id> [flags]`
  - An example call is `abcd lab harvest lab-260901000000-0123abc`.
  - What usually follows:
    - `abcd capture "<text>" --remedy "<fix>"`, to file a capture candidate the harvest names.
- `abcd lab matrix <lab-id> <declaration.json> [flags]`
  - An example call is `abcd lab matrix lab-260901000000-0123abc matrix.json`.
  - What usually follows:
    - `abcd lab matrix report <lab-id> <run-id>`, once the matrix run is recorded.
- `abcd lab matrix copy <lab-id> <run-id> <task>/<cell>/<repeat> [flags]`
  - An example call is `abcd lab matrix copy lab-260901000000-0123abc mx-260901000000-0a1b feature-a/host-big/1`.
  - What usually follows:
    - `abcd lab matrix review <lab-id> <run-id> <task>`, once every copy of a code task is handed back.
- `abcd lab matrix judge <lab-id> <run-id> <task> [flags]`
  - An example call is `abcd lab matrix judge lab-260901000000-0123abc mx-260901000000-0a1b doc-a --good good.md --bad bad.md --judges 3`.
  - What usually follows:
    - `abcd lab matrix report <lab-id> <run-id>`, once the verdicts are recorded.
- `abcd lab matrix launch <lab-id> <run-id> [<task>/<cell>/<repeat>] [flags]`
  - An example call is `abcd lab matrix launch lab-260901000000-0123abc mx-260901000000-0a1b`.
  - What usually follows:
    - `abcd lab matrix copy <lab-id> <run-id> <task>/<cell>/<repeat> --receipt <file>`, once a made code copy's hidden tests have run.
    - `abcd lab matrix report <lab-id> <run-id>`, once every launched copy is handed back.
- `abcd lab matrix report <lab-id> <run-id> [flags]`
  - An example call is `abcd lab matrix report lab-260901000000-0123abc mx-260901000000-0a1b`.
  - What usually follows:
    - `abcd lab matrix rerun <lab-id> <run-id>`, to plan a re-run of the recorded run.
- `abcd lab matrix rerun <lab-id> <run-id|run-folder> [flags]`
  - An example call is `abcd lab matrix rerun lab-260901000000-0123abc mx-260901000000-0a1b`.
  - What usually follows:
    - `abcd lab matrix report <lab-id> <run-id>`, once the re-run is recorded.
- `abcd lab matrix review <lab-id> <run-id> <task> [flags]`
  - Reads `--answers`, the folder of the reviewers' answers, a folder per reviewer cell holding one JSON file per label.
  - An example call is `abcd lab matrix review lab-260901000000-0123abc mx-260901000000-0a1b feature-a`.
  - What usually follows:
    - `abcd lab matrix report <lab-id> <run-id>`, once the reviewers' answers are recorded.
- `abcd lab mint <question> [flags]`
  - An example call is `abcd lab mint "does the snapshot keep the checkout's hooks from firing?"`.
  - What usually follows:
    - `abcd lab preflight <lab-id>`, to run the lab's isolation checks before its first probe.
- `abcd lab preflight <lab-id> [flags]`
  - An example call is `abcd lab preflight lab-260901000000-0123abc`.
  - What usually follows:
    - `abcd lab record <lab-id> <probe>`, to scaffold the lab's first probe record.
- `abcd lab record <lab-id> <probe> [flags]`
  - An example call is `abcd lab record lab-260901000000-0123abc bare-status`.
  - What usually follows:
    - `abcd lab harvest <lab-id>`, once the probes are recorded.
- `abcd lab sweep <lab-id> [flags]`
  - An example call is `abcd lab sweep lab-260901000000-0123abc`.
  - What usually follows:
    - `abcd lab harvest <lab-id>`, once the sweep finds nothing retracted.
<!-- /generated -->

**User input:** $ARGUMENTS
