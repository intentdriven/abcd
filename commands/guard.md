---
name: guard
description: "Judge a command, fetching origin for merges or settings: Writes branch records, a question's mode, a sub-agent's facts; refuses a hazard or unknown sub-verb."
argument-hint: "[check [--command <command>] | probe <file>|- [--shell bash|zsh|sh] | question [<file>|-] [--ask] | settings | hook | approve --dir <dir> --base <commit> [--run-dir <dir>]... | allow --once --command <line>]"
block: agents
user-invocable: false
---

# `/abcd:guard` shell-hazard check

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain guard`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Decide whether a shell command is safe to run, using abcd's hazard registry —
the bundled hazard entries merged with this repo's `.abcd/guard.json`. The
check writes no abcd state: proving a delete (below) reads the reservations as
this checkout last fetched them and keeps nothing in its local tier, and for a
line holding a merge command or a GitHub settings change it fetches origin's
default branch to read `facilitator.mode` (below), which adds objects to the
repository and can move
its remote-tracking branch. The hook proves a delete the same way, keeping
nothing for it. The hook writes the record of a branch the
session creates (below), and refuses nothing for it; when it admits abcd's own
question where the badge shows, it also writes the waiting-on mode and the
marker saying a question is open (below), and when it judges a sub-agent's write
it keeps what it found (below).

## Bare — the registry in force

`"${CLAUDE_PLUGIN_ROOT}/abcd" guard` counts the hazards the registry in force
refuses and those it warns about, warns when the guard is switched off or the
repository's `.abcd/guard.json` layer was dropped, and names `abcd rules SHELL`,
which lists every rule. It writes nothing. `--help` prints the sub-verbs;
`--json` prints the same help.

## `check` — decide one command

Pass the candidate on **stdin**, inside a quoted-delimiter heredoc:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" guard check --json <<'ABCD_GUARD_EOF'
<the command line, verbatim, on one or more lines>
ABCD_GUARD_EOF
```

Never interpolate the candidate into `--command "…"`. The shell expands a
double-quoted argument before `abcd` ever starts, so a candidate containing
`$(…)` or a backtick would **execute at check time** — the exact moment the check
exists to prevent — and an embedded `"` would break the quoting outright. The
quoted delimiter (`<<'ABCD_GUARD_EOF'`, quotes included) switches expansion off,
so the candidate reaches the guard as written. Use `--command` only for a literal
you typed yourself.

A line that could do harm (a delete, a write outside one scratch folder, anything
naming the home folder) is judged here or by the repository's tests, never by
running it. To see what a shell does with a line, run `probe` (below) and no
sandbox of your own, with an `echo` or a `touch` of a marker file as the line's
only payload. Never write a driver that feeds a file of lines to a shell.

Then report the JSON to the user:

- `verdict` — `allow`, `warn`, or `block`.
- `entry_id`, `tier` — which hazard matched, and how severe it is.
- `why` — the plain-language reason, written for a non-expert.
- `successor` — the safer way on: a command to run instead, a change to the line or
  the script, or leaving the act to the person.
- `matches` — every entry the command tripped, blockers first.

Exit codes: `0` for allow and warn, `1` for a block, `2` when the guard could
not be evaluated at all (no command, or over 1 MiB on stdin; an unparsable
command line; a `.abcd/guard.json` that does not load, or an uncommitted edit
of it that weakens the registry; or a registry switched off with
`"disabled": true`). Treat `2` as a fault to report, never as a clearance.
Unparsable means an unterminated quote in **command text**, which no shell runs
either; a quote inside a here-document **body** is document text and is not one.
Grammar a shell does run gets a verdict instead: a trailing backslash is read as
bash reads it, and a here-document whose delimiter line never comes is a
**block** (`heredoc-unterminated`), because the rest of the input may be commands
the guard did not check. A function is read in two forms, `name() { … }` and
`function name { … }` with one plain name; the `function` keyword in any other
form (several names, an option, a quoted name or brace) is a **block**
(`function-form-unread`): write it in one of those forms, then run it. A call
of a function the line defines is read with the call's words in one shape
only: the function is one command on its own line (`f() { git "$@"; }`), its
program a fixed word that runs no other command (no shell, `eval`, `source`,
`env`, `nohup`, `time` or other wrapper), its arguments read only as `"$@"`,
`$@`, `"$1"`…`"$9"`, `$1`…`$9` or `${1}`…`${9}`, its name no wrapper or keyword,
and the call stands where a command starts on the line itself. The line is then
judged again with the call replaced by the command its words make. Any other
call, with words, of a function that reads its arguments is a **block**
(`function-form-unread`): a body of more than one command, a loop, an
assignment or a declaration, an argument read in any other form, a call after
a wrapper or inside a substitution, a line that defines an alias, or a line
whose readings run past a few thousand words. So is a line that changes what a
name runs where the guard does not see it: one that names one of zsh's
`functions[`, `aliases[`, `galiases[`, `saliases[` or `dis_functions[` tables
anywhere on the line, inside an expansion or a quote too, one running
`functions -c` or `functions -M`, one defining several names with one `()`
(`f x() { … }`), or one running a command through zsh's `-` modifier. A
function in a script the line runs is read as the script stands.

On a `block`, do not run the command. Tell the user the `why`, then follow the
`successor` — the refusal is the lesson, so pass it on in full. Where it leaves
the act to the person, do not run it yourself. For some generated scripts and the
start scripts of installed tools the advice cannot be followed: say so, and leave
the line to the person. On a `warn`, the command may run; surface the warning
first so the user can stop it.

The check reads the registry of the directory it runs in, and only that one.
Run it from the directory the command will run in: a command headed for another
repository can meet hazards that repository's `.abcd/guard.json` adds, and the
check run from here does not see them. The hook, given a per-call working
directory, reads both registries, so for such a command the two can answer
differently. A script the command runs is resolved the same way: the check
reads it relative to its own working directory, and the hook relative to the
per-call working directory when the host names an existing one, else the
session directory. The check also judges as if a person attends: it never
reports `host-held-shape`. In a sub-agent, or while the away mode holds, the hook
can refuse a line the check allows, and only the hook applies the main-checkout
rule below.

## `probe` — run lines in a sandbox to see what they do

The one way to try a shell line in a real shell. Write the lines to a file with
the editor tool, one command to a line, or pass them on stdin in a
quoted-delimiter heredoc:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" guard probe --json - <<'ABCD_PROBE_EOF'
echo {a,b}
x="p q"; set -- $x; echo $#
ABCD_PROBE_EOF
```

Every line is judged before any starts. A line that holds a delete's name
anywhere, quoted or echoed, or that the guard blocks or cannot read, refuses the
whole run: nothing runs, and each refused line is named with its reason. No
`facilitator.mode` is read: a line the repository's guard would block under
either setting is refused. So a merge command is judged as the person's to
approve and a change to a GitHub setting as under `auto`, and judging reads no
remote. Do not reword a line to get a delete past this; report the question as
unconfirmed.

Each line runs in its own `bash`, or `zsh` or `sh` with `--shell`, in one new
folder's `work` directory, so a file one line makes is there for the next. The
operating system holds these rules:

- **Read:** the system's own programs, libraries and settings, that folder, the
  null, zero and random devices and the line's own open files. Whether any other
  file exists, its name and its size can be looked up; its contents cannot.
- **Written:** that folder and the null device.
- **Started:** the system's shells and its named tools for files and text, such
  as `cat`, `ls`, `echo`, `touch`, `sed`, `awk`, `grep` and `find`. No
  interpreter such as `perl` or `ruby`, no process list, nothing you installed,
  no developer tool, and no program a line made or copied: run a script with
  `sh`. A line that asks whether a program that may not start is executable, a
  file an earlier line made executable included, is answered with no, unlike in
  a plain shell.
- **Closed:** the network and every terminal.

The environment holds `HOME`, `TMPDIR` and `TMPPREFIX` inside the folder,
`PATH` with the system's own folders, `LC_ALL=C`, `SHELL` and what the shell
sets itself, and nothing inherited. A line has ten seconds and a run sixty. An
input holds at most 64 lines of 4 KiB and 64 KiB in all, and 32 KiB of each output is kept. No
file a line writes grows past 64 MiB; the number of files and of processes is
not limited.

What stays in a line's process group ends with the line, and with abcd where
abcd is stopped or killed. A process a line moves to a group of its own, with
the shell's job control, is not reached: it stays confined and runs on. The
folder stays, so what a line made can be read.

Nothing runs where the sandbox cannot be proven first: on Linux, where abcd has
none, from inside a sandbox, or where an act it must refuse got through or
failed for another reason.

Whatever a repository's `.abcd/guard.json` says, its off switch included, the
probe refuses a line that holds a delete's name, a line the bundled entries block
by themselves and a line the guard cannot read. The file can add refusals of its
own. A refusal that rests on the repository's own entry, one the guard makes only
with that repository behind it, goes where the file takes it away. The probe
still starts no program outside its own list.

Report each line's `exit`, `stdout`, `stderr`, `timed_out`, `stopped` and
`not_run`, with `why` where a line could not be started, the `folder`, and
`refused` when lines were refused. Exit codes: `0` when the lines ran, whatever
each exited with, `1` when a line was refused or could not be started, or the
run was stopped, `2` when they could not be run. A line the run's sixty seconds
leave no time for is `not_run` with no `why` and does not change the code, so
read `not_run` too.

## `question` — check a draft question before it is asked

Check a question you have drafted for the host's question tool before you ask
it. The check is the hook's own decision, read-only: it writes no mode, no
open-question marker, no branch record and no log, so the status line is left
exactly as it was. Pass the draft on **stdin**, in the same quoted-delimiter
heredoc as `check`, or as a file path:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" guard question --json <<'ABCD_QUESTION_EOF'
{"questions": [ … the host question tool's input, verbatim … ]}
ABCD_QUESTION_EOF
```

Without `--ask` the draft is the host question tool's input, read exactly as
the hook reads it. With `--ask` it is abcd's structured question type (`id`,
`chip`, `material`, `ask`, `options`, `later`, `now`, `change_later`), read
strictly, its structural faults reported under the rule `structure`, and
composed into the host's input with the material first, the `Now:` and
`Change later:` lines next, the question last and the decide-later option
last. A line the draft does not carry is named as a finding, never invented.

Then read the JSON (`_type` `abcd/question-check/v1`):

- `hook` — what the hook would do with the draft in this checkout now:
  `admit`, `admit-with-rows-note`, `refuse`, `refuse-away` (the person is
  away; route the question with `abcd mode queue` or `abcd decide`),
  `admit-unchecked` (not abcd's question: no header in abcd's grammar,
  whatever the mode names, so nothing was checked) or `unchecked` (a store could not be read, so the
  hook lets the draft through on its loud status; abcd's draft is checked all
  the same).
- `findings` — every finding at once, each with its `tab`, `part`, `rule`,
  `value`, `limit`, `remedy`, for a word below the product thinker's floor the
  `plain` words to say instead, and whether it `refuses` (the rows limit alone
  never does).
- `by_rule` — the findings folded one entry per rule and tab, in the order the
  first of each appeared, with its first `value` and a `count`: the lines the
  hook's refusal names. The register rule can take two entries on one tab:
  its record numbers and commands, and its words below the floor, the entry
  marked `floor`.
- `rows` — each tab's rows at 80 columns, as `header_and_frame`,
  `question_text`, `options` and `total`, against `rows_limit`. Report these
  figures; never count rows by hand.
- `limits`, `limits_source`: the rows, label words and description sentences
  the draft was judged at, which are the ones the hook holds abcd's question
  to in this checkout, and where each came from (`bundled`,
  `.abcd/config.json` or `~/.abcd.noindex/config.json`). abcd's defaults hold
  until a file sets one: `.abcd/config.json` sets them under `question`
  (`rows`, `label_words`, `description_sentences`), within the bounds the
  asking rules state, and your own `~/.abcd.noindex/config.json` may set each
  lower and is refused where it sets one higher. Take the limits from here,
  never from either file; `rows_limit` is `limits.rows`.
- `refused` — present instead of `limits` while a limit is refused: the
  `key`, the `value`, the `bounds` and the `file`, and for a personal value
  that loosens the `limit` in force and the `limit_file` that set it, with
  `why` in the resolver's words. Fix that file; no draft is ready until then.
- `ready` — the input to ask, absent when the hook would refuse or a limit is
  refused: your draft as written, every key kept, or the composition of an
  `--ask` draft.
- `version` — the binary's version. The verdict holds for a hook of the same
  version.
- `depends_on_state`, `partial`, `unread` — whether a mode set or the person
  marked away before the ask could change the answer, and each store the check
  could not read with the rules it could not apply.
- `badge` — whether the status line shows abcd's badge here, the value the
  hook decides with: `true` where abcd manages the checkout and its local tier
  is present, so the mode is read and set; `false` otherwise, as in a fresh
  clone with no local tier. A tab for `unnamed` under `badge: true` was
  checked with no mode set.
- `addressee`, `addressee_changes` — whom each tab is for, and where an
  admitted chip would re-set the mode.
- `auto_facilitator`, `facilitator_mode_says`, `facilitator_mode_ref`,
  `facilitator_mode_note`, `decide_tabs` — whether the `auto-facilitator`
  rule had a tab to judge, whose setting an auto mode is, the ref the mode was
  read at, why it could not be looked up, and the tabs to decide rather than
  ask.

Without `--json` the verb prints what the hook would do, the limits, each
tab's rows, then one line per rule and tab, written by the renderer the
hook's refusal uses, so each line is the line the hook would refuse with,
and, where a tab is still to be asked, the refusal's closing line pointing at
this verb and the `abcd:question-drafter` agent. Where the `auto-facilitator`
rule refused, its route comes before that line: whose setting auto is and the
ref it was read at, the tabs to decide, the lines to correct and the tabs to
ask again.

Exit codes: `0` when the draft has no finding and every store was read,
whatever the hook would do with it; `1` on any finding, a tab over the rows
limit alone included; `2` when the draft is not JSON, is over 1 MiB or has
neither shape, when a question limit is refused, whatever the draft, and when
a store could not be read, a file of the question limits included, even with
no finding (the draft is then checked at abcd's defaults, as the hook checks
it, and `unread` names the file). Fix every finding and check again until it
exits `0`. A tab in `decide_tabs` is not fixed: decide the matter yourself,
log it with `abcd decide` and keep it out of the next draft. Then read `hook`:
ask the `ready` input where it is given, and where the person is away
(`refuse-away`, no `ready`) route the question with `abcd mode queue` or `abcd
decide`. A draft the hook would let through unchecked as not abcd's
(`admit-unchecked`) also exits `0`; head it with the question's number, such
as `Q1`, if it is abcd's question.

## `settings` — may an agent commit this settings change

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" guard settings --json
```

Run it before committing any change to the repository's `.abcd/config.json`.
It judges the staged file, or the working tree's when nothing is staged (both,
reporting the less strict, when the two differ, and the copy `HEAD` holds too
when the branch already committed one that differs from both), against the one the default branch held where this branch left it: the
merge-base of `HEAD` with origin's default branch, fetched at the time as the
merge gate fetches it. It reads `facilitator.mode` there too, never from a ref
this checkout holds, and origin that cannot be asked leaves the change the
person's. It changes no file, though its fetch moves origin's remote-tracking
ref as any fetch does. It reads history as stored, so no replace ref or graft
stands in for a commit or a blob, and a file past 256 KiB, or one naming a key
twice (which the settings loader refuses), is the person's, as is any change
in a shallow checkout, whose cut history moves the merge-base. Under `facilitator.mode` auto an agent may commit
the change when every change in it is stricter (dcn-2612111730178396,
dcn-2612112016461400): a check turned on (`outbound.forge`, `outbound.hook`,
`outbound.declare_mentions`) or a load limit lowered (`load.*`). A change that
loosens anything, touches a choice (`facilitator`, `oracle`, providers, keys,
`review`, whose reviewers are model classes, dogfood, trusted roots, `github`,
`repo`, `sessions`) or whose direction abcd cannot tell (a key it does not
know, such as `consistency.max_request_bytes`, whose lowering narrows what the
audit reads; a limit set or taken out; a key holding a dot) is the person's,
and so is every change while the mode is not auto: it exits 3
(`guard/settings-person`), and `changes` names each with its `direction` and
`why`. No change, or one an agent may commit (`agent_may_commit`), exits 0.
Take the person's changes out of the commit, or queue them for the person.

The check advises; it does not enforce. Nothing at land runs it, so an agent
that skips it is not stopped there (iss-2612112016576942). A ruleset and
GitHub's own settings are not judged here: `ahoy remote apply` stays the
person's, and so does every other change to them, with one exception: under
`facilitator.mode` auto, where the repository's own rules on origin's default
branch carry the person's grant, a session may make changes that only tighten
them. The GitHub settings rule below holds under a grant too, and refuses some
of those. It reads the grant's own steps in full first. Nothing a third party has
written moves a setting. The default branch's log
also shows who brought the grant in, and a grant somebody else brought in, or
one the log gives no clear answer for, is treated as absent. The log cannot separate what the person did from what an
agent did, because an agent's commits and landings carry the person's name, so
nothing here confirms the person. For that reason a grant reaches no further than
stricter changes that hinder no one. The exception covers the repository's own settings only,
never an organisation's or an account's, and a change whose direction is
unclear, or one that could hinder the owner in anything, hold up a landing or
a security repair, stop a scan or a vulnerability report, or that takes access
from someone, stays the person's.

## `hook` — the host adapter

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" guard hook
```

Reads a host pre-tool-use hook payload on stdin and applies the check's
decision before a shell command executes, adding the registry of a per-call
working directory's repository when the host names one (below). It is invoked by the plugin's hook manifest,
not by hand; a blocker returns the host's deny, exit 0 and one JSON object on
stdout whose reason carries the successor and the why, and a warn or an allow
lets the command run. The host shows that reason to you on one error line and
hands it to the agent. A notice the hook printed before it blocked, such as a
repository guard file that did not load, leads the reason, because the host
discards the hook's stderr when it exits 0.

Before it judges a shell command, the hook records the branches the command
creates, for the away mode's reading of which branches are the session's own
(`/abcd:mode`): `git worktree add -b|-B <b>`, `git switch
-c|-C|--create|--force-create <b>`, `git checkout -b|-B <b>`, `git branch <b>`
and `git branch -c|-C [<old>] <b>`, each only when no branch of that name
exists yet; a bare `git worktree add <path>`, recorded as the branch git names
after the folder, and `git worktree add <path> <branch>`; and `git branch
-m|-M [<old>] <new>`, which carries a record from the old name (the current
branch when only one name is given) to the new. It
records them whether or not the person is away, under the working copy's key in
the away store (`~/.abcd.noindex/away/<root-sha>/`), matched by whole name, in a
list of the hundred most recent. The recorder **refuses nothing**: a store it
cannot write leaves one stderr line and the command goes on to the check as
before, and a record made for a command that then fails names a branch that
does not exist, which the reading ignores.

On the host's question tool the hook checks abcd's own questions instead of
consulting the registry. A question is abcd's when a header is in abcd's
grammar: `Q` and the question's number, with an optional part letter and an
optional total (`Q1`, `Q1a`, `Q2/5`), or the older form with a role word first
(`Product Q2`, `Setup Q1/4`), which is still read. Any other question belongs
to another tool and runs unchecked, whatever `/abcd:mode` names, in a
repository abcd manages or not (where the mode names somebody it is still
marked open, with nothing else written, so the answer resets the mode; where
that marker cannot be written, one loud line says the question was not abcd's
and ran as normal, and that the mode was not marked for reset): the header is
what the hook checks a question by, so the pages that teach it are what keep
abcd's questions under the check. abcd's question is held to the field limits
of the asking rules wherever the hook runs, in a repository abcd manages or
not: the header, the number of questions and options, each label's words and
each meaning's sentences, the decide-later option, no bold and no recommended
mark, the `Now:` and `Change later:` lines, the thing quoted before the
question, the rows it takes, and no side preview (the host hides every
option's description while a preview shows, so the meaning goes in the
description). Three of those limits are the repository's to set:
`question.rows` (24 to 60, 32 by default), `question.label_words` (4 to 8, 5
by default) and `question.description_sentences` (2 to 4, 2 by default) in
`.abcd/config.json`, and a person's own `~/.abcd.noindex/config.json` may set
each only lower. The hook holds abcd's question to the limits in force there.
A value outside its bounds, not a whole number, under any other `question`
key, or set in the person's own file looser than the limit in force refuses
every abcd question, naming the file, the key, the value and the bounds and no
asking rule, until the file is fixed; a file the hook cannot read, such as a
symlinked `.abcd/config.json` or one that is not valid JSON, holds abcd's
question to abcd's defaults instead, with a loud `NOT CHECKED` line naming it.
A question that breaks any of them is refused with the host's deny, whose
reason is one head line, "Blocked by the abcd guard (question tool): N part(s)
of this question break abcd's asking rules; fix each and ask again." (where
the `auto-facilitator` rule is among them, the head line says instead that the
facilitator is on auto, where that was read, and what to do with each tab),
then one line per rule and tab naming the tab, the first part that broke the
rule, its value, the limit and the remedy, and how many more such lines the
rule drew on that tab (each further value named too, for the register rule),
so one retry fixes every part of the tabs still to be asked. Every rule on
every tab is named, and the head line counts every part. A refusal stays a few
lines however large the question, because the check reads at most four tabs
and four options, and a rule broken a thousand times on one tab, an em dash on
each of a thousand list lines, is still one line. Its last line, unless every
tab is to be decided, is "Check the next draft with `abcd guard question`
before asking it, or draft it through the abcd:question-drafter agent, which
does.", the words of the `question` section above. The rows limit is the
exception: a question whose only finding is that a tab runs past the rows
limit is shown, and the hook tells the agent afterwards which tab ran over, by
how much, and to check the next question with `abcd guard question` or draft
it through the `abcd:question-drafter` agent, which runs that check. In a
question refused for another part, a tab over the rows limit is not one of the
parts to fix and the head line does not count it: it follows them, under a
line saying the rows limit does not refuse on its own and that the question
would have been shown. The hook refuses and never rewrites the question.

A number header names no person, so the agent sets `/abcd:mode` to the person
the question is for, `product-thinker` or `facilitator`, before asking it, and
the product thinker's register rule (no record number, no command, no code
name, and no word below their knowledge floor that the question does not
introduce) follows
that mode: a `Q1` tab naming a command, or a checkout, is refused while the mode
names the product thinker; while it names the facilitator this rule passes it,
and on auto the tab also needs its `Only you:` line. The words
are the list the floor's page carries
(`.abcd/development/brief/glossary/interview/knowledge-floor.md` under the
plugin root), each a finding naming the plain words to use; a whole word
counts, in the singular, the plural or a form the list names (`merged`), and
one joined to another by a hyphen (`auto-merge`) counts too, while one inside a
longer word (`emerged`) does not. A word the same tab's question text
introduces in one sentence before its first use ("A checksum is a fingerprint
saying two copies are identical.") passes on that tab; a sentence that uses
the word it names ("The merge is the last step.") introduces nothing, and a
short form (`CI`) is introduced on its own or in the word's sentence, never by
its long form ("A PR is a pull request."). A sentence opening on a term the
word starts ("A push notification is ...") introduces that term alone. A tab headed in
the older form is judged by its own role word, so in one call a `Product Q2`
tab is held to the product thinker's register beside a `Q1` tab asked while
the mode names the facilitator. In a repository
abcd manages, abcd's question is never refused because the mode reads
`managed`. An admitted
question with a number header sets nothing, leaving the mode the agent set; one
with an older-form header sets `/abcd:mode` from its role word: `Product` to
`product-thinker`, `Tech` and `Setup` to `facilitator`, a role naming the other
person re-setting the mode. A call that mixes the two forms sets the
product thinker when any of its tabs is theirs, by its role word or by the mode
in force, so the status line never names only the facilitator while the
product thinker owes an answer too. An admitted question is marked open in
`.abcd/.work.local/question_open`, and the answer resets the state to
`managed`: the plugin's hook on the question tool's result resets it when the
answer comes back, and the next human message resets it on a host that does
not run that hook. A refused question asked while the mode names somebody is
marked open under that mode too, with no mode set, so the next human message
resets a mode the agent set before a question it then abandoned. Where the state cannot be read, the hook still judges
abcd's question at the limits in force, the register rule of a number header
aside, since that rule follows the mode: one that breaks a rule is refused,
and any other runs with no mode set and nothing marked open, under one loud
line saying the mode store could not be read. Where the state cannot
be written or the question cannot be marked open, such as a local tier that is
not writable, the question runs with a loud `NOT CHECKED` warning. A questions field the hook cannot read is the same case: the question runs, and the hook
warns loudly. So is a payload the hook cannot decode at all: where it names the
question tool the warning says the question runs, and where no tool name can be
read the warning names no tool. One exception is refused instead: an object of
the input that carries a key twice, or a key the check reads (`questions`,
`header`, `question`, `options`, `label`, `description`, `preview`) under
another case, is denied, naming the key and saying to drop it, as `abcd guard
question` exits 2 on it, since the check would judge one value while the host
could show the other; under a state naming somebody it is marked open like any
refusal.

While `facilitator.mode` resolves to auto in a repository abcd manages, a tab
for the technical facilitator (a `Tech` header, or a number header while the
mode points at them) is refused under `auto-facilitator` unless its question
text holds a line `Only you: <class>, <reason>` with a reason of at least
three words. The class is an act reserved to the person, `asked-for`, or
`critical`, whose reason names the harm in that word. A `Setup` or `Product`
tab is not judged, and neither is one under any other header. Choosing a header
so that a technical question goes unjudged breaks the rule on technical
questions: whom the question is for decides, whatever its chip says. The check
sees the line's form only, never whether its
class or reason is true: a false class breaks the rule. A refusal lists which
tabs are for you to decide and gives the ref the mode came from. If nothing
then remains to ask while the mode still names the facilitator, you are also
told to run `abcd mode managed`.

While the away mode holds (`/abcd:mode autonomous`), the hook refuses every
question on the host's question tool whose payload it can decode, before any
of the checks above, abcd's or another tool's, whatever its chip, with one
reason, and sets no mode and marks nothing open; a payload it cannot decode
runs with the loud warning above, away or not. The reason routes the question by the act it asks about: an act
only the person may approve (an embargo `--approve` digest or triage verdict,
the drain's hand-back, the remote-configuration apply verb, a release sign-off,
arming or merging a pull request while the technical facilitator is not on
auto (the agent pushes its finished, gated work and opens the pull request, and
the person arms it), publishing or posting outward, a new dependency, a secret, a credential or an
App, a website step, a destructive act, spending, or any other act a command
page or a brief invariant names as the person's) is queued with
`/abcd:mode queue "<step>"`, and every other question is decided and recorded
with `/abcd:decide`. With `facilitator.mode` on auto, as the default
branch's committed `.abcd/config.json` and the machine layer resolve it, the
list drops the landing line and says that auto grants landing the agent's own
finished work (push, open, arm and merge) once the landing gates pass: the
review receipts and a passing preflight. It drops the embargo triage verdict
and the drain's hand-back too, and says auto grants both: the triage verdict
is recorded with `--by technical-facilitator` and a hand-back's question
answered with `/abcd:decide` (dcn-2612111730178396). The verdict on a report
from outside the project is not granted, and a report whose author is not known
counts as outside: it stays the person's, and the same line says so
(adr-2612241302351648). It drops the embargo close's `--approve`
digest as well, and says auto grants two acts on a private advisory:
publishing one once a published release holds its fix, and closing one whose
verdict is `not-a-vulnerability`, each only with every step
`commands/embargo.md` gives for it, under Publish or Close there
(dcn-2612251306097571). Neither is granted where a step would mean opening a
report from outside the project. It grants no other publication or outward
message. Its publishing line leaves out a release that a standing permission
recorded in the repository's own rules on its default branch covers: the route
grants none, and step 2a of [`/abcd:launch`](launch.md) says how one is read.
The list is chosen from this copy's last
fetch, while the guard and `abcd land` judge the mode as origin's default
branch holds it, and the grant line says so: where they refuse a landing,
their reading stands and the step is queued. Nothing detects the act: the
agent classifies its own question from the reason's list. An away record that
cannot be read safely reads as not away, and the hook says so on stderr, with
the warning status only where it would otherwise admit the question silently.

A session the person is talking to is the exception: for 15 minutes after a
prompt they typed in it, its questions are checked as when they are present
([the person talking while away](mode.md)), by the hook for the session its
payload names and by `abcd guard question` for the session the host's
environment names (`CLAUDE_CODE_SESSION_ID`), each read from that session's
start copy; with no session named, no window is read and the question stays
refused. Anything running as this account can write the session's state or run
the prompt hook by hand, so the window holds against other accounts and stale
state, not against this account's own agent; nothing enforces more.

Anything the adapter cannot turn into a decision — an unreadable payload, a tool
call that is neither a shell command, a question nor a file write, a registry
that does not load or is switched off, a git that does not answer — allows the
command and warns loudly; on a drive's stage it is denied instead. A guard
that cannot answer never stops a session, and is never silently absent. The
hook's first git calls run under a five-second deadline: for a shell command,
the lookups of the checkout holding the session directory and the one holding
the call's `workdir`, and for a question, the lookup of the checkout holding
the session directory. git answers them in milliseconds, and every later git
call reads the same configuration, so a git that has not answered by then is
killed and the hook says on stderr that git did not answer within the
deadline, naming the directory and the usual cause: a repository configuration
that includes a file which never finishes reading, such as a named pipe. The
call then runs on the loud exit 1, as any call the guard cannot judge does,
except a shell command inside a stage, which is refused, as every unchecked
shell command there is. The plugin's hook manifest gives the hook no timeout
of its own, so this deadline is what bounds the wait on a configuration git
cannot read; a git that hangs later in the check, on a call not yet bound, is
bounded only by the host's default timeout for the hook, after which the host
lets the call run. A command line is never in that
set: one the guard cannot split is a **block** (`command-unparsable`), because a
line the guard misreads may be one bash runs, and letting it through would pass
every hazard in it; a trailing backslash and an unterminated here-document are
decided too. A here-document body is read as data, even when the line that
opened it ends in `&&`, and the command substitutions an unquoted delimiter lets
the shell run in it are read as commands. A substitution still open where that
line ends holds the body back until the line after it closes, and its own
lines are read as commands, as the shell runs them.

The hook judges only what the host hands it, and the plugin's hook manifest
hands it the shell tool, the question tool and the host's file-writing tools
(`Write`, `Edit`, `MultiEdit`, `NotebookEdit`) and nothing else. A file one of
those tools writes is not held to the registry. It is **denied**, wherever it
stands, when it is one of the stop's files or the setting naming where a stop is
read, `~/.abcd.noindex/config.json`, the person's tool registrations,
`~/.abcd.noindex/needs.json`, or a working copy's
`.abcd/.work.local/checklist.live.json`, `checklist.last-good.json`,
`checklist.json`, `checklist.untold.json` or `checklist.dropped-heads.json`
(only abcd's checklist verbs and
session start write those); on a drive's stage, when it lies outside
what the stage may write; when the guard cannot read its path to the end; and
when it is a record, under a record family's folder (`.abcd/work/issues/`,
`.abcd/work/decisions/`, `.abcd/development/intents/`, `.abcd/development/specs/`
or `.abcd/development/decisions/adrs/`), new or tracked, in a main checkout,
whatever the count of live sessions there: only an agent writes through these
tools, and an agent writes records only in a linked worktree, so the deny names
`abcd ahoy worktree add <name>` (iss-2612111035265445), though the planning
interviewer's edit of the record it was launched on is let through; and when it lands in a
main checkout two or more live sessions started in, with the refusal the record
verbs give, naming the worktree store (iss-2610280051498465). A file git tracks
in a main checkout of a repository abcd manages is denied too (below). A working copy's
drop tips, `.abcd/.work.local/checklist.dropped-heads.json`, are denied
wherever they stand too, and of abcd's verbs only `abcd checklist add` and
`abcd checklist set` write that file.
The file's working tree is found by walking up to its `.git`, and git is asked
only whether a main checkout tracks the file, so otherwise a linked worktree, an
untracked or ignored file in a checkout one session or none works in, a path in
no checkout, and the rest of a checkout's own local tier (`.abcd/.work.local/`,
which git ignores) are written silently. A file call
naming no path, a relative path with no absolute session directory, or a count
that cannot be made, lets the write run and warns loudly, except on a drive's
stage, where it is denied.

An agent's **change to a main checkout is refused** (`main-checkout`, a blocker
no allow passes). It covers the main checkout of a repository abcd manages (its
root holds `.abcd/`), a clone of one included, for every agent session and every
sub-agent, whoever else is or is not working there. Agents work in a worktree of
their own, so the refusal names `abcd ahoy worktree add <name>` (in a source
checkout of abcd, its own script) and says that the person can make the change
in their own terminal.

The changes refused are:

- a write to or removal of a file git tracks, by a redirection, a writer the
  guard lists, or `Write`, `Edit`, `MultiEdit` or `NotebookEdit` (removing a
  link is judged on the link, not on what it points to);
- a git command that moves history or the branch or rewrites tracked files
  there: `commit`, `merge`, `rebase`, `cherry-pick`, `revert`, `am`, `reset` to
  another commit or with `--hard`, `checkout` and `switch` to anything but the
  branch already out, `restore` (but `--staged` alone), `rm`, `mv`, `apply` (but
  `--cached`, which writes the index alone, `--check`, `--stat`, `--numstat`
  and `--summary` without `--apply`, which apply nothing, and a patch applied
  from a folder of the local tier, where git applies only what lies below
  that folder), `stash` (but the
  forms that change no file, `list`, `show` and `create` among them), `bisect`,
  a rename of the branch, and `update-ref` and `symbolic-ref` of `HEAD` or that
  branch;
- `gh pr checkout`.

Left alone: reading; `fetch`; a fast-forward of the default branch from its own
upstream (`pull`, and `merge` or `rebase` onto it); `git worktree` and abcd's
worktree verbs; abcd's other verbs, `ahoy install` among them, whose writes the
command line does not name (the record verbs keep their own refusal); staging,
`push`, tags and new branches; untracked and ignored paths, a new file included,
and writes under `.abcd/.work.local/` (a git command run from a folder there
acts on the checkout like any other; a repository made there, by an earlier
command or a bare one included, is its own, and so is one the line first makes
by `git init`, naming no folder or one the line spells out, or by a
`git clone` that `&&` joins to what follows. A repository there that holds
`.abcd/` is a main checkout of its own. Where the line makes one another way,
a copy or a script, make it in one call and use it in the next); a command aimed at another tree with
`-C`, `env -C` or a full path; a repository with no commit yet or without `.abcd/`; a linked
worktree; and a lab's snapshot. A person's own terminal is never judged, since
the hook runs only for an agent's calls. No declaration exempts an agent's
session. The rule lets one edit through: the planning interviewer `abcd intent
interview` starts may change, with the file tools, the intent record it was
launched on. `disabled` in `.abcd/guard.json` switches the shell half off, which
the hook then says on each command; the file tools stay refused. Where abcd
cannot tell the default branch (no `origin/HEAD` recorded, and a branch of
another name), no pull counts as a fast-forward of it; make a branch with
`git branch <name>` and its worktree with
`abcd ahoy worktree add <name> --branch <name>`. Where git cannot answer in
full (it runs out of time or fails, or its list of files runs past the cap),
nothing is refused on this ground, and the hook says the check was not made;
on a drive's stage the call is denied instead.

Work an agent already has in a main checkout moves to a worktree without loss.
`abcd ahoy worktree add <name>` cuts a new branch from the default branch;
`git -C <path> merge <branch>` brings over the commits the main checkout holds;
`git stash create` names the uncommitted changes to tracked files without
touching them, and `git -C <path> stash apply <that name>` puts them in the
worktree; untracked files are copied with `cp`. The main checkout keeps what it
had, for the person to clear. `stash create` takes every uncommitted change to
tracked files there, a person's or another session's included. Where it prints
nothing there is nothing to apply: `stash apply` given no name takes the newest
entry of the list every worktree shares, so never hand it an empty one.

This is a mistake filter. Where the line does not fix the folder a command runs
in or the path it writes (a `cd` not chained with `&&`, a variable, a git
directory named by `--git-dir` or `GIT_DIR`), the guard does not refuse on this
ground, and a program that writes files the line does not name (a formatter, a
generator, a build, an interpreter) passes, as does a commit such a program
makes.

A **sub-agent's write is held** until that sub-agent has read the conventions
file at its checkout root, `AGENTS.md` or else `CLAUDE.md`, in a repository abcd
manages whose rules are on. A write is a call of one of those file-writing tools,
or a shell line naming `git commit`, `merge`, `rebase`, `cherry-pick`, `revert`,
`am`, `pull` or `push`, in a conditional, a loop or a function body too; a git
command run through a wrapper (`time`, `env`, `sudo`, `sh -c`, a script, an alias)
is not seen. The refusal names the file, where abcd looked for it and
the way out: one call of its own that names the file and writes nothing (the
host's reading tool, `cat AGENTS.md`, or a search for it), and then the same
write again. A read in the same shell line as the held command is not counted,
and one sent in the same turn may not be. Never work around a hold by writing
through another tool: read the file. A call that names a build lane's own brief
stands for the reading. The session's own calls, abcd's cold-reading agents and
a drive's stage are never held, and a write that cannot be judged is not held:
where its transcript shows no reading, the sub-agent's stop keeps a line saying
so, and `history staged` lists it.

A call through any other
tool never reaches the guard: a command a tool from another extension runs is
neither checked nor warned about. That is the guard's standing scope, not a
degradation, and the `guard:` line of `abcd ahoy` does not report it.

A host whose shell tool takes a per-call working directory passes it beside the
command as `tool_input.workdir`. The adapter resolves it against the session
directory. When it names an existing directory in another repository, the
command is checked against that repository's registry as well as the session's,
and the stricter verdict wins. So a workdir can add a hazard and can never take
one away. A workdir is not a `cd`: the one host that has the field fails the
call when the directory is missing, so no failed-cd hazard exists. A workdir that
no directory could be named by is refused with the host's deny and the
reason: a value that is not a string, holds a NUL byte, a control character or
invalid UTF-8, is over 4096 bytes, or is relative when the session directory is
not absolute.

A shell call whose input names a key more than once, or names `command` or
`workdir` under another case (`Command`, `WORKDIR`), is refused with the host's
deny whatever the command, before the command is read. The refusal names the
key; send the call again naming each key once, in lower case. The keys are
judged before the input is decoded. A shell call whose input does not decode at
all, an input that is not an object or a field the guard reads (`command`, a
file path) holding a value of the wrong type, is refused too. The question
tool's input is held to the same key rule.

## `approve` — answering a headless agent's permission prompts

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" guard approve --dir=<the agent's working tree> --base=<the commit the run started on> [--run-dir=<the run's own directory>]...
```

You never run this yourself. When abcd starts an agent through its claude
runner without a terminal (a build lane's implementer or reviewer routed to a
runner, or an interview's role), and the role's contract grants the shell, the
launch carries the guard: the runner names `approve` as the harness's permission
prompt tool and starts this verb as the launch's one MCP server, on stdio, all
on that launch's command line. Nothing is written to the person's host settings,
interactive sessions are unchanged, and this adds no sandbox. On that launch the
shell is no longer granted without a prompt, so every shell command the harness
would ask a person about is put to the guard instead.

Each prompt is judged against the registry of the working tree `--dir` names,
read afresh each time, and that registry is in force only where it is at least
as strong as the one at `--base`: the lane's base for a build or a drain, the
working tree's `HEAD` when an interview launched. A new entry or a stricter tier
takes effect; any weakening since the base, of a warn as much as a blocker,
committed during the run or not, leaves no registry in force, and every command
is refused (`registry-not-in-force`). A shell launch that names no base is not
started.

A shell command is approved only when the guard reads it whole and clears it:

- no registry entry and no reading signal fired, a **warn included**, since
  nobody is there to see the warning;
- the check left no note, such as a script the command runs that does not
  exist (`check-note`);
- the repository's registry is loaded, switched on and in force as above;
- every program the line runs is named by the line, not by a variable, a
  substitution or a glob (`program-name-unread`); `[`, `[[` and `test` are the
  test commands they name, not globs, so `[ -f x ] && rm x` and
  `if [ -f a ]; then …; fi` are judged by their words;
- every operand bash evaluates as arithmetic is a written number
  (`arithmetic-operand-unfixed`). Bash evaluates a name it meets in arithmetic
  as arithmetic in turn, so a value the line does not fix can hold an index
  that runs a command. Refused are a name, a quote or an expansion inside
  `(( … ))`, `$(( … ))`, `$[ … ]` and a `for ((…))` header; the number
  comparisons of `[[ … ]]` (`-eq`, `-lt` and the rest) and its `-v`; `let`
  and an integer or name-reference declaration (`declare -i`, `local -n`); an
  array index that is not a number, in an assignment, an expansion or a
  compound assignment; a substring offset or length that is not a number;
  `${!name}`; and a variable name that is not written in the line, handed to
  `read`, `unset`, `printf -v`, `wait -p`, `test -v` or a declaration. The scan
  reads the whole text, quotes and here-documents included, so a script that
  only quotes such a construct is refused too. `[ "$n" -gt 0 ]` and `test`
  compare numbers without evaluating them, and stay approved;
- no text that bash reads as something other than what it shows
  (`arithmetic-operand-unfixed` too): an alias, or alias expansion turned on
  (`shopt -s expand_aliases`, `set -o posix`, `POSIXLY_CORRECT`); a `$'…'`
  string that writes a byte by its code (`\x28`, `\050`); and a builtin
  named above spelled with a quote or a backslash in its name (`"let"`,
  `\let`). A backslash-newline is joined before any of this is read, as bash
  joins it. These checks read the text as written, so they catch what an agent
  types by mistake, not every way a line can be built to hide a command: the
  approver is a mistake filter like the rest of the guard, and the boundary
  for a launched agent is the OS sandbox, not the approver;
- no code reaches an interpreter that the guard does not read
  (`inline-code-unread`): inline code for `python -c`, `node -e` or `-p`,
  `perl -e`, `ruby -e`, `php -r`, `osascript`, `lua` or `Rscript -e`,
  `deno eval` or `pwsh -Command`; code on the standard input (a pipe, a
  here-document, a here-string or a redirected file) of one of those, or of
  `ex`, when no script file is named; an `awk` program that calls `system(`,
  pipes to or from a command, or is a variable; a `sed` script with the `e`
  command or the `e` flag of `s`; `tar`'s options that run a program
  (`--checkpoint-action`, `--to-command`, `--use-compress-program`, `-I` and
  the like); a `vim` or `ex` command (`-c`, `--cmd`, `+`) holding a `!`.
  The words after a script's name, or after python's `-m` module, are the
  script's, so `node app.js -p 3000` and `python3 -m pytest -c pytest.ini` are
  approved; a word is taken for the script only where it cannot be the value
  of the flag before it (`node --title app.js -e …` is still refused);
- every write the guard's write model reads, and every removal, names its
  target in full (`path-not-fixed`). The write model is a list of known
  writers, so a program outside it writes without being read. The targets are
  read from the guard's own parse of the line: redirections, the writers its
  write model lists (`tee`, `cp`, `mv`, `install`, `ln`, `link`, `dd`,
  `curl -o`, `wget -O`, `sed -i` (and `gsed -i`) and a sed script's `w`,
  `perl -i`, `ruby -i`, `gawk -i inplace`, `yq -i`, `sponge`, `patch`,
  `git checkout`/`restore`/`clone`, `tar -x`, `unzip`, `rsync`'s destination,
  `go build -o`, `sort -o`, `ditto`'s destination, `split`'s prefix, `uniq`'s
  output file, `bsdtar` and `gtar` (as `tar`), `gcp`, `gmv`, `gln` and the other
  g-prefixed ports (as the program they port), `cpio -p` and `-i`, `pax -r`,
  `7z x` and `7z e` (a tree), and what a command `find -exec` or `-execdir` runs writes, with
  each `{}` a name the line does not fix), and the operands of
  `touch`, `mkdir`, `chmod`, `chown`, `truncate`, `rm`, `rmdir`, `unlink`,
  `mv`'s sources and the paths a link is made to: `ln`'s and `link`'s operands
  and the sources of `cp -l`, `cp --link`, `cp -s`, `cp --symbolic-link`,
  `install -l` and `rsync --link-dest`. A target held in a variable, a
  substitution's output or a glob, or a relative name after a change of
  directory the line leaves unknown, is refused. A glob removal whose fixed
  directory is inside the working tree, followed through symlinks to where it
  leads, is the exception when no earlier part of the line writes or removes a
  file (which could make that directory a link first, as `ln`, `cp -s` or
  `cp -l` do): it is approved unless a protected name could match the glob, either one its literal text aims at
  (`build/.git*`, `.env*`), read with the shell's default that a name starting
  with a dot is matched only by a pattern that spells the dot, or one already
  standing in that directory, or a protected path below it (`tools/*` where
  `core.hooksPath` is `tools/hooks`). So `rm -rf build/*` and `rm -f build/*.o`
  are approved, while `rm -rf linkd/*`, where `linkd` is a symlink to a
  directory outside the tree, and `ln -s ~/Library l && rm -rf l/*` are
  refused (`path-not-fixed`). So is a glob with a wildcard in a directory part
  (`rm -rf build/*/*`, `rm -f build/*/x.o`) or one that ends in `/`
  (`rm -rf build/*/`): it lists directories the line never names, any of which
  may be a symlink out of the tree. So is any command where an unquoted `(`
  stands in a word, whatever the command and whatever follows the `(`
  (`rm -rf build/l(:A)`, `rm -f x(.)`, `sed x(.) -i`, `echo hi(:A)`,
  `ls x(/)`): zsh reads it as glob qualifiers or modifiers, which can change
  the path the word names (`build/l(:A)` is where the symlink `build/l`
  leads), and the words after it are not read as the command's own. bash
  refuses such a line, and every approved command runs under bash (below), so
  this refusal is a second layer. A quoted or escaped `(` is text, so
  `rm -f 'a(b)'` stays approved, and so do a function definition's `()`
  (`f() { … }`), the `((` of an arithmetic for-loop
  (`for ((;;)); do …; done`; a header holding a name is refused as arithmetic,
  above) and the `(` before a case pattern
  (`case a in (a) …;; esac`), which bash needs and which name no path. A
  relative name after a `cd` the line spells out and joins with `&&` is read
  in that directory;
- no write or removal reaches a protected path (`protected-path`), judged with
  its existing directories resolved through symlinks and its case folded where
  the filesystem folds it: the git common directory (its hooks and config
  included), each directory `core.hooksPath` names, each checkout's `.git`, the
  home directory's shell start-up files, `~/.gitconfig` and `~/.config/git`,
  the host's settings (`~/.claude`, `~/.claude.json`, a checkout's `.claude/`),
  `.mcp.json`, `.abcd/guard.json`, abcd's own folder in the home directory
  (`~/.abcd.noindex/`: its `trusted-roots`, `rules.json`, `config.json` and
  the rest of the layer, though the run's own worktree kept under
  `~/.abcd.noindex/worktrees/` stays writable), and the names the host
  protects in any working tree (`.husky/`, `.vscode/`, `.envrc`, `.npmrc` and
  the like). A removal of a directory holding one counts, and so does a write
  that places a whole tree above one: `cp`, `mv`, `install` and `ln` land each
  source under its own last name when the destination is a directory (named by
  `-t`, one of several sources, or a directory standing there now), so
  `cp -R x/.git ./` writes `.git`; a destination spelled with a trailing slash
  that does not exist yet becomes the source's tree itself, so both readings
  are judged; a source spelled as a glob lands under each name the glob
  matches; a directory's contents copied (`cp -R src/. dir/`, `rsync -a src/
  dir/`, `ditto src dir`), an archive unpacked (`tar -x`, `unzip -d`), a patch
  applied with no file named, a source the line does not spell out, or one
  `xargs` supplies can write any path below the directory it lands in, so
  `rsync -a src/ ./` at the root of a working tree reaches its `.git`, and a
  patch applied there with no file named (`patch -p1 < x.diff`) is not
  approved unattended; and an
  archive whose members keep their absolute or parent paths (`tar -P`,
  `--absolute-names`, `unzip -:`) can write anywhere. patch opens every file
  inside its `-d` directory, the patched file, its `-o` output, its `-r`
  reject file and the backups a `-B` prefix names among them, and macOS's
  `install -M` writes its log file; `tar --cd` names tar's directory. The options are read as
  GNU getopt reads them (a clustered `-Rt dir`, an abbreviated `--t dir` or
  `--no-t`), and where macOS's command reads them otherwise (`cp -S` and
  `install -S` take no value there, and every word after the first operand
  is an operand there, so `cp f -t d x .abcd/` copies `x` into `.abcd/`)
  both readings are judged; an option letter or long option name the line does
  not fix may name the destination itself (`-t` with a directory glued on), so
  the destination is not placed, while a value the line does not fix glued to
  an option that takes one (`-m"$MODE"`, `--suffix=.$EXT`) names none. A write through
  a link the same line makes (`ln -s`, `cp -s`, macOS's `install -l`, or a move or copy of a link) is
  judged where the link leads, and so is one through a link inside a directory
  the line moved or copied first, made on the line or standing there now; in a
  stage, a write below a tree whose contents the line does not fix (from
  `rsync`, `ditto`, an archive, a clone or a source `xargs` supplies) is not
  placed, since any name in it may be a link, and the refusal says to run the
  write as a separate command, which then follows the links standing there; a
  removal of a single name directly below such a tree removes that name and is
  judged as it is. A listing, a test or a dry run (`unzip -l`,
  `tar -t`, `patch --dry-run`) writes nothing. A line that only names one of
  them, to read it, is not a write;
- no removal reaches outside the working tree (`removal-outside-tree`): a
  removal (`rm`, `rmdir`, `unlink`, `mv`'s sources, a `find` that deletes, an
  `rsync --delete`) whose target lies outside the launched working tree, the
  run's own directories (the brief's and the receipt's, which the runner
  passes as `--run-dir`) and the temporary directory (`$TMPDIR`, `/tmp`) is
  refused, so `rm -rf ~/Documents/x` and `rm ~/.ssh/id_ed25519` are. A write
  outside the working tree is judged by the protected paths alone; the OS
  sandbox for launched agents (spc-2610161751056096) is what bounds those;
- no `git config` with `--global`, `--system` or `--file` writes, sets a key
  that starts a program (`core.hooksPath`, `core.fsmonitor`, `core.pager`,
  `core.sshCommand`, an alias, a filter or diff driver, a credential helper,
  the signing keys and the like) or `core.worktree`, which moves the working
  tree git writes to another directory, or opens the editor, and no git
  command sets such a key for itself with `-c`, `--config-env` or `GIT_CONFIG_*`,
  except `-c core.pager=<command>` or `-c core.sshCommand=<command>` with a
  command the line spells out, which is judged as the command git runs and
  approved when it is clean, unless an earlier part of the line writes or
  removes a file (`git -c core.pager=cat log` is approved), and no internal
  command of git's, named with `--` inside it (`git submodule--helper`,
  `git web--browse`), runs at all, since the approver does not read git's
  internal commands and some of them run a command line or a configured
  program (`git-config-write`). Reading configuration, and
  setting an ordinary key in the repository's own file, is approved;
- no git command runs against a second git directory the approver finds
  inside the working tree, from the forms it reads below (`git-dir-not-own`):
  git takes its configuration, and the programs it names, from the git
  directory it runs against, so a command whose git directory, so read,
  stands inside the working tree and is not the working tree's own is
  refused, naming that directory. The directory is read as git finds it:
  from where `-C` and a `cd` the line fixes leave git, by git's walk upward
  (a `.git` there, or a bare repository, whose `HEAD` may be a symlink), or
  as `--git-dir`, `GIT_DIR` (set on the command or exported earlier in the
  line), `GIT_COMMON_DIR` or `--bare` names it, `--bare` read where git
  stands when it reads it; a git file, or a worktree's `commondir`, is
  followed to where it points, even from outside the working tree; `git
  init --separate-git-dir` aimed inside the working tree is refused too, and
  so is a local path among the operands of `push`, `fetch`, `pull`,
  `ls-remote`, `clone` or `submodule`, or given to `--repo` or `archive
  --remote`, that holds such a git directory (`git push ./nested HEAD` is
  refused). A repository these commands take from the configuration, such
  as a remote's URL, is not read. A change of directory by `env -C` or
  `--chdir`, `sudo -D` or `--chdir`, or `unshare -w` or `--wd` before git is
  read the way `-C` is, written whole, abbreviated (`env --chd`) or in a
  cluster (`env -iC`); one wrapper given two of them, and `sudo -i` or
  `--login`, which runs git from the target user's home directory, are
  refused. A wrapper the approver steps through to find the command it runs
  is judged from a short list whose options the approver classifies as
  leaving the directory alone or changing it (`env`, `sudo`, `unshare`,
  `nice`, `nohup`, `timeout`, `time`, `command`, `exec`, `stdbuf`,
  `ionice`); a git command behind any other wrapper it steps through
  (`xargs`, which may add git's options from its input, among them), or
  behind an option the list does not classify (`sudo -R`, `sudo -s`,
  `unshare -R`, or an abbreviation of an option that leaves the directory
  alone), is refused (`timeout 5 git log` is judged as `git log` is). Git
  standing behind any other program, as a word naming git (`git`, or a
  fixed path ending in `git`) whose next word starts with `-`, is one the
  line does not spell out, or is a subcommand git 2.52 documents, is
  refused too, since the line does not say where that program runs it
  (`echo git status` is refused; `grep git notes` is left alone). The
  words after a git command the approver reaches are that command's own
  arguments and are judged with it, so a value naming git among them is
  not read again (`git -C vendor/git status`, `git log --grep git`),
  except the command `git submodule foreach` (or `git
  submodule--helper foreach`, the command it runs) or `git bisect run` is
  given to run, which is read as git standing behind it. Still not
  read: git behind such a program followed by a word git does not
  document, such as an alias, a `git-<name>` command of its own or a
  subcommand a git release after 2.52 adds, and git that a program starts
  by a name the line does not spell, such as a script that runs git.
  A plain subdirectory, a submodule (whose `.git` file points into the
  working tree's own git directory) and a git directory outside the working
  tree that points nowhere inside it are left to the other rules; a
  directory the line does not spell out is refused, and so is a git command
  run after a `cd` the line leaves unknown. After an earlier command of the
  line writes, which may make a repository where none stood, a git command
  that runs in a directory inside the working tree other than its root, or
  names a git directory inside it other than its own, is refused (`touch
  notes && git -C sub log` is refused; `touch notes && git log` is
  approved); an earlier git command counts as such a write unless it is one
  known to leave the working tree alone (`status`, `log`, `diff`, `show` and
  other readers, and `branch` or `remote` with no arguments), so `git switch
  other && cd sub && git log` is refused. A line that runs its commands out
  of text order, a loop, a function or a command run in the background
  with `&`, and writes or changes directory anywhere has every git command
  in it refused (`for i in 1 2; do git status; cd sub; done` and `git
  status & cd sub` are refused);
- nothing removes, moves or recursively changes (`chmod -R`, `chown -R`) a
  path that is, or may be, the root, a top-level directory, the home directory
  or a directory directly in it, the working tree or a directory above it, or
  another checkout of the repository (the main one, or another registered
  worktree); no `find` or bfs deletes from home or above, or from a starting
point no line fixes, a deleting find read as the guard reads one (`-delete`,
bfs's `-rm`, or a clause running rm, rmdir or unlink, behind a wrapper or
not), and one whose words the reading does not all place refused;
  and no `rsync --delete` writes into such a directory
  (`critical-path-removal`);
- the call does not ask to run outside the host's sandbox
  (`dangerouslyDisableSandbox`, refused as `sandbox-off`).

An approved call runs with the command judged and its description, and nothing
else it carried, from the working tree it was judged for and under bash: the
approval hands the command back as
`cd -- '<dir>' && /bin/bash --noprofile --norc -p -c '<command>'`, the
directory and the command each quoted as one literal word. The host keeps the
shell's directory from one call to the next, and the approver judges every
command as run from `--dir`; and the host runs the text in the person's login
shell, which may be zsh, while the guard reads every command in bash's grammar.
So the login shell only changes directory and, when that succeeds, starts
/bin/bash with its profile, rc and environment start-up files ignored (-p):
`--noprofile` and `--norc` skip the profile and rc files, and `-p` makes bash
ignore `BASH_ENV`, functions exported as `BASH_FUNC_*` and `SHELLOPTS` from
the environment. bash runs the command: what the guard judged is what runs.
The bash call is not an `exec`, so text the host joins after it (its own
`&& pwd -P >| <file>` record of the shell's working directory) still runs.
bash gives no zsh-only construct its zsh meaning:
glob qualifiers, `(:A)` modifiers and `{ … } always { … }` are syntax errors to
it, and it runs nothing of a line holding one. When the directory cannot be entered no
part of the command runs, a part after `||` or `;` included; a command that
ends in a here-document or a comment, or spans several lines, runs unchanged;
and its exit status is the call's. The text handed back is read again with the
guard's own parse, and the call is approved only when that text is exactly the
change of directory joined by `&&` to that one bash call, with the whole command
as its last word and nothing else (`tree-group-broken` otherwise). Nothing in
the command can end that word early, so a `}` or a `fi` with nothing open is
bash's syntax error inside the working tree, not a refusal. A change of
directory inside the command still holds for the rest of it, and a relative
name after a `cd` the line spells out and joins with `&&` is read in that
directory. Anything else is refused with the guard's reason and what to
run instead, which the harness hands the agent so it can rewrite the command. A
prompt for any tool but the shell is refused (`prompt-not-shell`), since nobody
is there to approve it, and so is a shell prompt whose input carries no
command string the guard can read (`prompt-input-unread`) or whose command
holds a NUL byte, which no shell passes on as written (`command-holds-nul`). A role whose contract grants no shell keeps its launch
as it was, with every prompt refused unasked. The opencode runner has no
per-launch prompt answerer, so its launches keep the permissions opencode's own
configuration sets, beside access to the folders their own brief and receipt
sit in. A script the line runs is read for the registry's hazards
as everywhere, but the checks above read the line itself, not the script's own
writes, and a command that writes into a directory (`tar -x`, `unzip -d`,
`cp -r`) is judged by that directory and, for the writers the protected-path
rule above names, by every protected path below it, not by the names of the
files that land inside it, which the guard does not read. A git command that
writes the working tree from a patch or from the object store (`git apply`,
`git am`, a stash applied, a hard reset, a merge, cherry-pick, revert, rebase
or pull, a branch switched to, `git checkout-index`, `git read-tree -u`) is
not judged by the files it writes; in a stage it counts as placing a tree of
contents the line does not fix over the working tree, as `git checkout -- P`
and `git restore P` do over each path they name, so a later write below it on
the same line, which may pass through a link it made, is not placed. A git
subcommand's options are read as git reads them: a long option by its whole
name or by a prefix that names no other (`--unsafe` is `--unsafe-paths`,
`--dir=` is `--directory=`), a negation as `--no-<name>`, short options in
clusters (`-mu` is `-m -u`), and a value glued on or as the next word. A
branch made at HEAD with no start point, `git restore --staged` without
`--worktree`, `git reset` with no option but `--soft`, `--mixed`, `-q`, `-p`
or `-N`, `git read-tree` without `-u`, `git apply` with `--cached`, or with
`--check` or `--stat` and no `--apply`, the stash commands that list or show,
`git submodule status` or `summary`, and `git bisect log`, `visualize` or
`view` write no file, each only while every option it is given is one that
leaves the files alone: any other voids it (`git checkout -f -b topic`
restores deleted files, so it counts as placing the tree), and so does a word
the line does not fix. In a stage, `git apply` and `git am` are judged as a
tree landing at the working tree's root, as `patch` is, or in the directory a
fixed `--directory` names. With `--unsafe-paths` either may write anywhere, so
it is not approved unattended, and the refusal says to drop it; nor is one
with a `--directory` the line does not fix. The files git's own options name
are judged as any write is: the `--output` of a command that shows a diff or
a log, `git format-patch -o`, `git archive -o`, `git bundle create`, `git
read-tree --index-output`, `git apply --build-fake-ancestor`, `git
interpret-trailers --in-place`, `git merge-file`, the directory `git init`
makes, and where `git mv` moves its sources, read as `mv` is; `git rm` removes
the files it names. In a stage, a path `git rm`, `git checkout` or `git
restore` takes as a pathspec git matches itself (one opening with `:`, such as
`:/Makefile`, or holding a wildcard) can name any file, so it is not placed.
In a stage, a subcommand git does not document is the
`git-<name>` program git finds on PATH, which git 2.52 runs before any alias
of that name, and is judged as any program is (`git lfs pull` is approved),
when that program lies outside the working tree, the run's own directories
and the temporary directory, and the configuration git reads (`git config
--get alias.<name>`, under the stage's home) defines no alias of that name.
Otherwise it may be an alias for any command, so it is not approved, and the
refusal says which of these it met. That read has five seconds, as the hook's
first git calls do; a git that has not answered by then is refused, saying so. A git command run with `XDG_CONFIG_HOME`
set, which moves the configuration its aliases come from, is refused as one
with `GIT_CONFIG_GLOBAL` set is.

What the approver does not cover, plainly. The file tools the role is granted
on the launch (`--allowedTools`: reading, editing and writing files) write
without asking the approver, so the protected paths above bound only the shell.
The abcd binary that answers the prompts is not among the paths it protects.
Bounding those writes is the OS sandbox for launched agents
(spc-2610161751056096), not the approver.

## Branch deletes and worktree removals — proved, or refused

In a repository, a delete of a branch or a worktree runs only when the guard can
prove the target safe (iss-2610241239492159). That covers `git push --delete`
and a `:<branch>` refspec, `git branch -D` (and `-d` with `--force`) and
`git worktree remove`. A refspec whose source is an object id of all zeros is
read as a `:<branch>` one. Their registry entries are warnings, and a delete
proven safe still carries that warning; `check` and `hook` refuse every one
whose target they cannot prove (`git-delete-unproven`), which outside a git
checkout is every one.

A target is safe when every check holds, and each check refuses when it cannot
answer:

- **Merged** into origin's default branch as last fetched. Any one of three
  things shows it. The default branch already has the tip. Or, for a branch on
  origin, a pull request merged with that tip as its head. Or the worktree
  store's own judgement finds the branch rebased or squashed onto the default
  branch. That last one goes by content. A matching patch id only picks the
  commit to try: the branch's change is replayed on that commit's parent, and it
  counts only when the result is exactly that commit's tree. A squash's commit
  meets one more test. From each earlier state in turn it must already hold the
  net change from that state to the tip, the states being the branch's own
  commits the default branch lacks and the default branch's commits it began at
  or merged. So an addition the default branch took, without the branch's later
  removal of it, keeps the branch. Where taking a change back leaves that commit
  as it is, what was taken back need not be on the default branch at all, and
  can go with the branch: work the branch added and itself took back again, and
  work it merged from another branch and did not keep (a merge that kept only
  its own side). Where it touches lines the default branch has since changed in
  its own way, the replay conflicts and the branch is kept, although everything
  it ends with has landed. The replay takes git 2.40 or later.
  Content also needs the whole history and one best common ancestor, so it
  proves nothing in a shallow repository (cloned or fetched with a depth) or
  where the two branches have several. A refusal here says which of five things
  happened. No check showed the tip merged. Time ran out (put one target in
  each delete, or leave it). A commit there has the same patch id, but this git is
  too old to replay the change (make the delete with a newer one, from
  2.40, or leave it). The
  repository is shallow, so a rebase or squash cannot be checked (run
  `git fetch --unshallow` and try again, or keep it). Or the check could not be
  finished, at a limit or a read that failed (keep it).
- **Origin is one repository, matched to the forge by name**, for a branch on
  origin, checked before anything else about it. Origin has one fetch address,
  and every push address names the same repository; the forge is asked for
  that repository by host, owner and name, and its answer must name every one
  of origin's fetch and push addresses. Every later question to the forge
  names that repository. An origin that pushes to a fork (a `pushurl` or
  `pushInsteadOf` naming another repository), or that is reached through an
  ssh host alias the forge does not answer to (`git@work:owner/name`), is
  refused with that reason, whatever the branch's state. The proof holds only
  where origin's fetch and push addresses, as git resolves them, name the one
  repository by an address the forge answers to; elsewhere the person deletes
  the branch on the forge, or lets the one line through with `allow` below.
- **No open pull request** from the branch and none that has it as its base,
  asked of the forge, for a branch on origin: a branch another pull request is
  stacked on is still needed, as `abcd sweep` judges it. A question the forge
  does not answer, answers unreadably or answers with as many pull requests as
  were asked for (100) refuses the delete. A local
  `git branch -D` is judged offline against `origin/<default>` as last
  fetched; only a delete that touches origin asks the network, and a tip origin
  holds that this checkout has not fetched is refused until it is.
- **In no worktree**: a branch checked out anywhere is refused.
- **No live reservation**: a branch in abcd's own folder, `abcd/` (a
  reservation under `abcd/reserve/`, a status branch under `abcd/status/`, the
  spot-check's store `abcd/spotcheck`), or under the names an older release
  wrote (`abcd-reserved/`, `abcd-status/`, `abcd-spotcheck`), is never
  deleted by hand (`abcd reserve --sweep --apply` clears the spent ones), and a
  worktree a live reservation, a running loop or a process holds is refused, as
  is every worktree removal in a checkout that has never fetched the
  reservations (`abcd peers` fetches them).
- **For a worktree, clean**: nothing staged, unstaged, untracked or ignored, not
  locked, not the main working tree, and on a branch (a detached HEAD is
  refused).
- **For a worktree, no flagged file**: no file in it is marked skip-worktree or
  assume-unchanged, since no status lists an edit to one and `git worktree
  remove` would delete it. A file a sparse checkout leaves off the disk holds no
  edit and does not count. The refusal names the first of the files and counts
  the rest: `git ls-files -v` in that worktree marks each `S` or with a
  lower-case letter. Clear each flag with its own command (`git update-index
  --no-skip-worktree -- '<file>'`, `git update-index --no-assume-unchanged --
  '<file>'`), then copy what is worth keeping, from every file `git status`
  shows, to a place outside the worktree. Once all those copies are made, put
  each file back with `git --literal-pathspecs restore -- '<file>'`: without
  that option git reads the name as a pattern and can restore another file. Do
  not commit one only to get past this: it may be flagged so that it is never
  committed, and a new commit leaves the branch unmerged. Where
  `core.ignoreStat` is set, git marks the files it writes itself, and the
  refusal says how to clear those together. A listing that cannot be read
  refuses the removal.
- **For a worktree, no submodule's work**: no submodule is checked out in it,
  and its git directory holds no `modules` folder, where git keeps the
  repository of a submodule checked out there once. No status here lists a
  submodule's uncommitted files, and `git worktree remove --force`, the only
  form git accepts for such a worktree, deletes them and any commit held only in
  that repository. A submodule never checked out holds nothing. abcd does not
  remove such a worktree. The refusal asks for a whole copy of the worktree's
  folder, and of that `modules` folder where there is one, outside both, since a
  list of branches misses a commit that a reflog, an older stash entry or a
  nested submodule's repository holds; a person then removes the worktree from
  their own terminal.

A line whose targets the guard cannot read (a variable, a glob, a name git
resolves from its history such as `@{-1}`, a `{}` placeholder or a delete
`xargs` hands its operands, a `git branch` name starting `refs/`, a `cd` or a
`GIT_` variable before the delete, an option it does not know) is refused too,
and so is a push that deletes as a side effect, with `--prune` or `--mirror`
and not a dry run, since the line names none of the branches it deletes
(`--mirror` is also refused outright, under history below). A
pushed delete of a tag or another non-branch ref (`:refs/tags/v1`) is outside
the proof and keeps its warning. The refusal names the check that failed and
what settles it: merge the branch, close the pull request or change its base,
fetch, remove the worktree first, clear a file's flag, or leave a worktree with
a submodule to a person.

### Recursive deletes of tracked paths

A recursive `rm` of paths git tracks gets the same proof (iss-2611281623098395):
`rm` with `-r`, `-R` or `--recursive` (or a prefix of it), alone or among other
letters (`-rf`, `-fr`, `-Rfv`) and wherever rm reads an option, run by any path
or as zsh's `=rm`, directly, behind a launcher or in a `-c` string, a `find`
whose `-exec`, `-execdir`, `-ok` or `-okdir` runs one, and a `find` that deletes
what it finds (`-delete`, or bfs's `-rm`, each counted only as the find's own
primary, outside every clause, each clause read as ending at the earliest word
any of the finds ends it at, BSD's `;x` among them, and an `-ok` or `-okdir`
read to `;` and at the `{} +` where BSD find also ends it), `find` or bfs run by any path or as zsh's `=find`, whose starting points are proven as
an `-exec rm -rf {} +` in their place would have them proven. In a repository, `check` and `hook` refuse each
tree it removes that they cannot prove safe (`rm-tracked-unproven`), and the
person's `allow` below lets one such line through as it does a branch delete. No
remote or forge is asked. A tree is safe when:

- **Nothing stands there**, or it is **in no checkout**, or it **holds nothing
  git tracks**: build output, the scratch and local tiers, an untracked or
  ignored directory. Deleting those is not this proof's concern.
- **For a tree holding a tracked path, git lists nothing under it that is not
  committed**: no edit, no staged change, no untracked file and no ignored file.
  So `rm -rf .abcd` is refused while the local tier stands under it, and a
  tracked directory holding ignored output is refused until that output goes by
  its own path. A tree is also refused while it holds a tracked file git is
  told not to look at (skip-worktree or assume-unchanged), whose edits git does
  not list. Where the filesystem folds case, the tree is read whatever case the
  operand spells it in.

A tree in git's own store (`.git`, or anything under it) is never safe, nor is
one that holds a working tree: the checkout the command runs in or the one the
tree is in (`rm -rf ..` from the repository root), a linked worktree of either,
which `git worktree remove` removes under the proof above, or a working tree of
another repository git records in it (a submodule or an added embedded
repository) that is checked out, whose own changes git does not read from the
outer checkout.

Nor is abcd's worktree store (`~/.abcd.noindex/worktrees`) ever safe, a folder
that holds it, or a repository's folder directly in it, unless that folder is
empty. These are judged by path alone, wherever the line is run. To clear the
store or a repository's folder in it, remove each worktree in the repository
that owns it, with `git worktree remove` or `abcd ahoy worktree prune` after
its dry run; where no worktree is left, delete what stands in the folder by its
own path, then the empty folder. Where a folder only holds the store, name what
is to go inside it, path by path. The proof does not search a folder that lies
in no checkout for clones or for another repository's worktrees, so list what
it holds before deleting it.

Each operand is proven as the absolute path it names, `~/` read as the home
folder, and a `..` is taken from where a symbolic link before it leads, as the
kernel walks the path. An operand or starting point ending in a slash (`link/`,
`link/.`, a pattern's `*/`) is proven as where a symbolic link at its end
leads, since rm and every find walk through it there. A pattern's match with
more of the path after it (`intern*/link/b`) is followed as the walk goes, each
folder it passes through taken where a symbolic link there leads, and a pattern
in a folder the walk passes through after it is refused; on a line where `ln` makes
a link before the delete, such a path, and a find's `-H`, is refused, since the
link is not there when the line is judged. On such a line a delete is also
refused when a path `ln` names (its target, its destination or the folder it
makes links in) is the delete's path or a folder along it, when the delete's
path is not there yet, when it holds a pattern (a variable past its start
reads as one), or when a word `ln` is given is one no line fixes. A glob, or a word whose end a variable prints
(`build/$name`), is proven as every entry where it stands that it can match,
the unfixed part matching anything and each bracket expression (`[!.]`,
`[[:alpha:]]`) any one character; that is the shell's expansion or more, up to
4096 matches for one pattern. An operand a
variable or substitution opens (`"$tmp"`, `"$HOME/x"`) is not read, since
nothing on the line says where it points; the `rm-unguarded-variable-path`
entry below already refuses its empty-value shape. Options a variable or
substitution prints (`rm $FLAGS x`, `rm -r$(…) x`) may recurse, so the rm's
other operands are proven. An rm or a find behind a program the reading does not take
for a wrapper (`caffeinate`, `gtimeout`, `arch`) is read all the same; only a
program that takes `rm` as a word of its own (`git rm`, `echo`, `grep`) is
passed over. A find holding a recursive rm is read as an allowlist: every word
must be placed by its table, or the line is refused naming the word. A word is
a leading option (GNU's `-H`, `-L`, `-P`, `-O<n>`, `-D`; BSD's `-E`, `-X`,
`-d`, `-s`, `-x`, and `-f`, alone or ending a cluster such as `-xf`, which
names the next word a starting point, a word opening `-f` after them refused
as BSD's `-f` with a starting point glued on; bfs's `-j<n>` and `-S`), a
primary read with exactly the values it takes (`-fprintf` takes two; `-depth`
and bfs's `-exit` take a number after them, `-exit` one of nine digits at most),
an operator, a starting point
(every bare word outside a clause, wherever it stands, `-` and a `)` no `(`
opened among them, and a `,` before the expression), or a word of an `-exec`, `-execdir`, `-ok` or
`-okdir` clause. Each clause ends the strictest way GNU find, BSD find and bfs
end it: an `-exec` or `-execdir` at `;` or at a `+` straight after `{}`, an
`-ok` or `-okdir` at `;` alone. Every clause is judged, its rm read under the
wrappers it runs under, and a string any program but rm and those that take rm
as a word of their own is handed (a shell's `-c`, whichever shell, or `env -S`
in any spelling) is read for a recursive rm or a find that deletes.
A line whose trees the reading cannot fix is refused: operands `xargs`
supplies or that feed a find, a find reading its starting points from a file
(`-files0-from`), a find that follows symbolic links out of the trees it
starts in (`-L` or `-follow`, or `-H` where a starting point is a link), a value glued after the `f` of a find's leading options
(`-f<path>`, `-xf<path>`), a word a find's table does not place, a word in a
clause opening with `;`, or with `+` straight after `{}`, that is not the one
ending it, a globbed value of a primary, which the shell may expand into more
starting points, and a word no line fixes or a pattern in a clause, each in a
find that runs a recursive rm in any clause or deletes what it finds, or with an
rm reading as recursive (or a string holding one), a `-delete` or a `-rm` after it in the clause (a
pattern being an unquoted `*`, `?` or bracket expression something closes, a lone
`[` or `]` being itself, or zsh's or extglob's `^`, `#`, `a~b`, parentheses or
`|`), since either may end the clause, an empty word as a path, an `-exec` rm operand other than `{}`, an
rm a clause runs under xargs, a program no line fixes given a recursive option
in a clause, a clause nothing ends in a find that runs a recursive rm, a clause running
another find that has a clause or deletes what it finds, an option rm's reading does not know,
another account's
`~user`, a pattern that steps out of a match with `..` (`*/../src`), a word
that may be a pattern this reading does not match (zsh's `^`, `#` and `a~b`, a
qualifier's or extglob's parentheses, `|`) where it is globbed or nothing
stands at it as written, a find whose `-exec` hands a recursive rm on in a
string, directly or behind a wrapper, or runs rm under a wrapper that changes directory or that the
reading cannot follow, and a relative operand where the directory may have
moved: a `cd`, `pushd` or `popd` anywhere on the line, before or after the rm,
a wrapper before it that changes directory (`env -C`, `sudo -D` or `-i`,
`unshare -w`) or that the reading cannot follow, and, for a shell string
(`sh -c '…'`), the same of each command that runs the string, or a find's
`-execdir`. The refusal names what moved it. A script the line runs is not
read for a recursive `rm`; the registry's own rm entries still read it.

### `allow` — the person's one-shot way past

When the person decides a refused delete is safe anyway, they run, themselves,
in their own terminal, `abcd guard allow --once --command '<the exact command>'`.
That lets the one exact line (byte for byte) through the hook once, within ten
minutes, and lets past nothing else: a line any other hazard blocks stays
blocked, and the allow is left unused. The hook admits the line with a note
saying the person allowed it and when (exit 0, so no second judge re-reads it
with the allow already used). `guard check` never uses an allow, and
neither does the approver for a headless agent.

**Never run `allow` yourself.** The guard refuses it when an agent runs it,
whatever the program is called: `abcd …` and, in a source checkout,
`go run ./cmd/abcd …` as `abcd-guard-allow`, and a cross-compiled or renamed build or a wrapper script as
`abcd-guard-allow-any-program`. It also refuses a shell write into its store. Tell the person the exact command and why it is safe, and let
them decide.

**Nor `abcd implement stop` or `abcd ahoy shared-folder`.** Setting or lifting a stop, and choosing the folder a
stop is read from, are the person's acts: refused as `abcd-implement-stop` and `abcd-ahoy-shared-folder`, and under
other program names as `abcd-implement-stop-any-program` and `abcd-ahoy-shared-folder-any-program`. Writes, moves and
removals of the stop's files are refused as `implement-stop-store-write`, since removing a stop is lifting it
(`commands/implement.md`).

**Nor `abcd needs add`, `register` or `waive`.** Adding a tool to a repository's list, registering where one lives on
this computer and waiving one are the person's acts: refused as `abcd-needs-add`, `abcd-needs-register` and
`abcd-needs-waive`, and under other program names as `abcd-needs-add-any-program`, `abcd-needs-register-any-program`
and `abcd-needs-waive-any-program`. A shell line or a file tool that writes, moves or removes the registrations
file `~/.abcd.noindex/needs.json` is refused as `needs-store-write`; reading it is not. The bare `abcd needs` is
not refused (`commands/needs.md`).

**Nor the spend ledger.** What a build's connected review books against a provider account is kept in
`~/.abcd.noindex/spend/`, and that review is held to the person's spending limits by it; no other call or launch is
refused on them. A shell line or a file tool that writes, moves or removes the
folder or a file in it is refused as `spend-store-write`; reading it is not. Tell the person which account looks wrong.

**What those three store rules read as a write.** The settings file, the needs store and the spend ledger are judged
by the write model above, so each also refuses a link made to one or to abcd's home folder (`link`, `ln`, `cp -l`,
`cp -s`, `install -l`, `rsync --link-dest`), and a whole tree copied or unpacked into abcd's home folder, into the
folder that holds it (`tar -x -C ~`, `rsync -a src/ ~/`) or anywhere (`tar -xP`), by `rsync`, `tar`, `bsdtar`,
`gtar`, `unzip`, `cp -R src/.`, `cpio -p`, `cpio -i`, `pax -rw`, `7z x -o` or `ditto`, unless its top names are a glob
that cannot lead to the file or the `spend` folder. A source moved, copied or linked into a folder lands under its own
name: one spelled with a value (`mv "$f" ~/`, `"report-$DATE.pdf"`) is matched by the text around the value, a glob
of its own (`cp "$B"/*`) by the names the shell expands it to, and `ditto` of a file that is there by its name.
`pax -rwl` links its file operands but the last, and `cpio -l` the names a fixed echo or printf pipes in, and with
other input the directory it runs in; `pax -s` and `7z -spf` leave the landing place unknown, so the tree lands
anywhere for the three files. This holds whether or not the archive holds them. Not refused: `link`, `cp -l` and
`cp -s` between ordinary files, and a tree copied or unpacked into a folder of its own (`~/proj`, a folder under abcd's
`worktrees/`).

**Nor `abcd experiment`.** Starting a model comparison, or going back to one, is the person's act: a run spends their
money and their machine's time and runs code the models wrote. The bare command, and any word after it but `report`, is
refused as `abcd-experiment-start`, and under other names that carry abcd's as `abcd-experiment-start-any-program`, as
`experiment resume` is under any program name. A help flag does not change that: read the help with
`abcd explain experiment` or `abcd help experiment`, which are not refused. Nor is `abcd experiment report`; a write
below a run's records is, as `lab-matrix-store-write` (`commands/experiment.md`).

**Nor setting the facilitator's mode.** It is the person's act, done by hand today, since no abcd verb sets it
yet: a run of the verb itd-2611252049031692 plans, under abcd's name with `auto` or `human`, is refused as `abcd-facilitator-auto` and
`abcd-facilitator-human`, and under other program names as `abcd-facilitator-auto-any-program` and
`abcd-facilitator-human-any-program`. A shell line or a file tool that writes, moves or removes
`~/.abcd.noindex/config.json` is refused as `facilitator-store-write`. Each says how the person sets
`facilitator.mode` by hand (`commands/land.md`).

**Nor approving a lab matrix plan.** `abcd lab matrix <lab-id> <declaration.json> --approve <digest>`, and
`abcd lab matrix rerun … --approve <digest>`, record a run of the plan whose digest they carry, and that is the
person's act: refused as `abcd-lab-matrix-approve`, and under other program names as
`abcd-lab-matrix-approve-any-program`. A shell line or a file tool that writes into a lab's `state/matrix/`
under `~/.abcd.noindex/lab/`, where the approved runs are recorded, is refused as `lab-matrix-store-write`,
and so is a line that moves or removes a folder above those records and then moves, copies or links a tree
to its name, or moves one away by a source the line does not fix (a variable, a glob across folders, find's
`-exec mv` started where the line does not say, xargs) and then places a tree at any of those names (a glob of
one name in a folder the line fixes takes away only the entries it can match there, and a find started at a
path the line fixes only what is at or below it), and a write the line does not fix on a line that names
abcd's home folder and the lab store or `state/matrix`, or that changes directory into the lab store or below
it. On any other line, a line that names abcd's home folder through a worktree included, a write the line does
not fix is refused only where its own target spells `state` then `matrix`, or `state` then a name the line does
not fix, which can be `matrix` (`mkdir -p "$D/state/matrix/r1"`, `mkdir -p state/matrix/r1` after a cd the line
does not fix, `mkdir -p build/state/$run` after a cd into a worktree); `cp src/state/matrix.py "$BUILD/"` is
left alone. A component carrying a value is read by the bytes it spells around the value, a value being all zsh reads after the `$`: every digit of a positional (`$10`), a subscript (`$a[1]`, `$argv[1]`, `$@[2]`) and a modifier (`$x:l`, `$x:h`, `$x:t`), and a bracket expression that holds a value (`sta[$x]e`) is a value too. It can be `state`, `matrix` or `lab` only where those bytes can (`st${x}e` and `$x:l` can be `state`; `$name.txt`, `test-$$.log` and `db-$(date +%F).sql` are none of them), where abcd's home folder sits it can be that folder whatever stands around the value (`.abcd.no$x.index`), two values alone, side by side or glued (`$A/$B`, `$out/${f##*/}`, `$DESTDIR$PREFIX/$NAME$EXT`), spell neither name (a glob beside a value, `$a*`, or a quoted `$'…'` spells bytes of its own), a value before a bare `*` (`"$BIN"/*`) spells no `state` then `matrix`, and a `/` inside `${…}`, `$( … )` or backticks divides no path (`${d%/}.log` and `$(basename "$d").log` are one name), so `echo "$x" > "$dir/$name.txt"`, `chmod +x "$BIN"/*` and `pg_dump db > "$BACKUP_DIR/db-$(date +%F).sql"` are left alone. A value the line itself sets to a plain name holding no `/` (`v=harvest;`, `for v in v1 v2; do`), or to a path of a file name's bytes and slashes with no `..` (`L=~/.abcd.noindex/lab/<sha>/<lab-id>;`), stands for exactly that name, as the name written in its place does, where every use of it follows an assignment the line is sure has run in the same shell (one standing as a command of its own, outside a pipe, either the first of a list before the use or joined to the use by `&&` alone) or stands in the body of a for over it. It holds across the whole ordinary command list (`;`, a newline, `&&`, `||`, `|`, `if`/`then`/`fi`, the bodies of `for` and `while`, a leading `cd …&&`), so `v=harvest; cp notes.md <lab>/$v/notes.md || echo failed`, `cd /tmp/site && for v in v1 v2; do cp out.html <lab>/$v/index.html; done` and `mkdir -p /tmp/o && name=draft && cp report.html <lab>/$name/report.html` are left alone; a value set to `state` or `matrix` anywhere on the line is still read as that name (`v=state; cp r.json <lab>/$v/matrix/…` is refused), and one the line may not have set where it is used (a prefix to one command, an assignment behind `||`, in a pipe, a branch, a loop's body, a group or the background, a use before it, a modifier, or a use inside a string another shell runs) is read as any value. This reader is an allow-list: it places a value only on a line where every construct is one it fully models, and a value stands for its text only where nothing else on the line could change it, so on a line holding a command word that is not a plain unquoted literal (a quote inside it, a value, a substitution or an escape: `e'v'al`, `$c`) or that can set a variable or run text in this shell (`eval`, `read` and its kin, `source`, `.`, `declare`, `typeset`, `local`, `export`, `readonly`, `integer`, `float`, `private`, `nameref`, `mapfile`, `readarray`, `let`, `unset`, `getopts`, `trap`, `fc`, `sched`, `emulate`, `alias`, `function`, `autoload`, `zmodload`, `builtin`, `command`, `exec`, `noglob`, `nocorrect`, `enable`, `disable`, `set` but for `set -e`, `-u`, `-x` and `-o pipefail`, `setopt`, `unsetopt`, `shopt`, `pushd`, `popd`, `dirs`, `case`, `select`, `coproc`, `repeat`, `foreach`, `!`, zsh's builtins that set a named variable, `printf` or `print` with `-v`, `wait` with `-p` and zsh's `stat` with `-A` or `-H`; after `time`, the command it times), or syntax that starts a subshell, a function or an assignment the reading does not follow (a `(` or `)` outside quotes and outside `$(…)`: a group, a function definition, a glob qualifier, `((…))`; a `{` or `}` standing as a word, or `{fd}>`; `$((…))` or `$[…]`; a `${…}` holding `=`, `(`, a backtick, `++` or `--`, or `${ …}`; a `$(…)` or backtick whose body assigns; a background job), and on a line holding any construct it does not fully model (a here-document whose delimiter is not one plain word, or whose body can expand, its delimiter unquoted and a `$`, a backtick or a backslash in its body (any other is read as input from nowhere); a `#` that begins a word, outside quotes or inside a `$(…)`, a backtick or a `${…}`; a carriage return; a backslash-newline; a `$'…'` or `$"…"` string; a quote of either kind inside a `${…}`; a `$(…)` or backtick whose body holds a quote, a `$(`, a backtick, a `#`, a `<<` or a newline), no value is placed and every one is read as any value. A here-string (`<<<`) is a redirection whose word is read as any other word is. A word handed to a command (`grep -n read notes.md`, `docker exec c ls`), `printf` and `print` without `-v`, `stat` without `-A` or `-H`, `time`, `wait` without `-p`, `hash`, a `(` inside quotes or inside a `$(…)`, a `$(…)` whose body assigns nothing and a brace expansion change no variable and count for nothing, so `for v in v1 v2; do printf 'copying %s\n' $v; cp out.html <lab>/$v/index.html; done` is left alone. A `git -C <dir>` whose subcommand only reads (`status`, `log`, `show`, `diff`, `rev-parse`, `ls-files`, `cat-file`, `archive` and the like), with no git option but `-C`, `--no-pager`, `-P` or `--no-optional-locks`, no option naming an output (`--output`, `--output-directory` or an abbreviation of one git accepts, `--outp`; archive's `-o`, alone or bundled with other letters, `-vo`; `--oneline` names none) or a command (`--exec…`) and no word the line does not fix, writes nothing for this rule, as the same command run in that directory does not, unless the line sets one of git's own variables (`GIT_…`): `git -C /tmp/r log > <lab>/harvest/head.txt` is judged by its redirect alone. Any other `git -C` is a write the guard does not place. Where a word otherwise names abcd's home folder and its lab store, though, a value whose expansion can write a `/` stands for any number of components: a component of values alone (`<home>/lab/$e/<sha>/<lab>/state/matrix/…`), a `${…}` whose word holds a `/` or a value (`${x:-state/matrix}`, `state${x:+/}matrix`, `${x/a/\/}`), a substitution, `$OLDPWD`, and, on a line holding one of those, a value glued to other bytes; only the trims `%`, `%%`, `#` and `##` add no `/` of their own. Such a write is refused. Only what the line writes is judged, and the names that make a line one naming abcd's home folder and the lab store are read from what a shell reads as words: a pattern byte inside quotes, a sed expression and the body of a here-document a listed reader such as `cat` takes as data name nothing, though a here-document's text counts as a target wherever its output can reach another command, so a line that edits a worktree's file with `sed -i ''` or writes a script that mentions `state/matrix` is judged by its targets alone; a quoted word that a later `sh -c`, `eval` or unquoted expansion reads as a pattern able to spell one of those folders still counts. A placed value that is a full path the line fixes is that path wherever the line uses it, and a folder named only by `mktemp -d`, on a line that sets no `TMPDIR`, is in the temporary folder, not below abcd's home. Ordinary lab work stays allowed: a cd into a lab's `state/src` and a write there, or a write to the lab's `report.md` or `findings.md`; what the rule keeps is the matrix run records under `state/matrix/`. A target refused for not being fixed is spelled out as a full path the line fixes instead. The
line is read as the shell reads its words, per component and per place: a component is abcd's home folder
where it is that name once quotes, backslashes and a backslash-newline are dropped (`~/.abcd.no''index`), or
where it carries pattern or expansion syntax (a glob, a brace, `$'…'`, `$"…"`, a group, `${…}`, `$( … )`,
backticks, a backslash-newline) and sits where the home folder sits: directly under `~`, `~user`, `$HOME` or
`${HOME}`, under an absolute prefix that is or can be the account's home, or in a relative word resolved in a
directory the line does not fix (`~/.abcd.*`, `~/.abcd.noinde{x,x}`, `/Users/*/.abcd.noindex`). A relative word
resolves in each directory its command may run in, which one walk of the line works out, so `touch */*` or
`sed -i '' s/a/b/ internal/*/*` from a repository, and `ls /tmp/*/*`, name nothing. The walk reads the line's own
text, a `-c` string's or a substitution's commands standing where they are written, and gives each command the
directories it may run in and whether the line fixes them. A cd inside a `( … )` group or a substitution holds
only there, so what follows the group runs where the line stood before it; one in a `{ …; }` group holds after
it; a cd that fails leaves the shell where it was, so a command after it may run in either, and a relative cd after it starts from every directory the shell may stand in, where each cd went and where the shell stayed (`cd <home>; cd build 2>/dev/null; cd lab/…` reads `<home>/lab/…`), whatever leaves the cd untaken (`true ||`, a branch not taken, `&`, a pipe, `env cd`, `command -v cd`), though a climb above a component the line does not fix (`$ROOT/..`) is not followed from where the shell stayed, a cd an `&&` list joins to an earlier plain cd starts only where that cd took the shell, while one after a cd whose success does not say it moved (`! cd`, a cd reading a pipe, `env cd`, `command cd`, `nice cd`) starts from where the shell stayed too, and a loop's pass does not start again from where an earlier pass stayed; a case arm's pattern inside a group or a substitution closes no group, wherever the case stands at a command's start (after `then`, `!`, `time`, `{`, `do`, `else`, `&&`, `||`, `|`, `coproc` with or without its name, zsh's `repeat N`, or in an `always` block), with its `in` on the next line or with no arm (`case x in esac`); a `(` glued inside a word that the line does not close before a `;`, `&`, a newline or a redirection (`<`, `>`, `>>`, `>|`, `&>`, `<<`, `<<<`, with or without a descriptor; zsh's numeric range `<1-5>` is none) (`echo a(b ; …` or `false a(b >/dev/null || …`, which bash refuses and zsh under `noglob` reads as one word) leaves the rest of the line unfixed, with abcd's home folder among its directories where the line names it, so no cd after it is lost; and `cd $OLDPWD/…`, `cd ~-/…` or `cd ~1/…` (with `:h` modifiers or a `%/*` trim on `$OLDPWD`) starts from every directory the shell stood in on the line, the one the session started in among them and abcd's home folder where the line names it, and leaves the place unfixed. A climb from the session's directory in a cd (`cd $PWD:h:h:h`, `cd ${PWD:h}`, `cd $PWD/../..`, quoted or not) is followed from the directory the walk has the shell in, as it is in a write's target, so a relative cd after it reaches abcd's home folder from a worktree in the store; a trimmed one (`${PWD%/*}`) reaches every folder above that directory up to abcd's home folder, and leaves the place unfixed. The cd reader fails closed: only those exact, known forms are followed. On a line that names the shell's own directory (`PWD`, `OLDPWD`, `pwd`, `~+`, `~-`, `~N` or the directory stack), a cd operand whose value the walk does not fully resolve and can come from that directory (any modifier other than a run of `:h`, such as `:a`, `:A`, `:P`, `:q`, `:u` or `:l`; a nested `${${PWD:h}:h}`; a value the line set from a climb or from another such value, `w=$PWD:h:h:h; cd $w`), can lead to any directory: every folder from each directory the line stood in up to abcd's home folder, and that folder, with the rest of the operand joined to each, and the place is unfixed. So can an operand holding a command's output other than mktemp's, on such a line, where the operand climbs after the output (`cd "$(git rev-parse --show-toplevel)/../.."`), or where a command the line substitutes names a path from where the shell stands (`cd "$(realpath ../..)"`). A plain copy of the shell's directory used as it is (`old=$PWD; …; cd "$old"`, and `root=$(pwd)` or `root="$(pwd)"` with `cd "$root"`), and `cd "$(pwd)"` itself, is a directory the line stood in; any copy, made by `$PWD` or `$(pwd)`, is read so only where the operand uses it untransformed (a trimmed copy, `cd "${old%/*/*/*}"`, can lead to any folder above it, up to abcd's home folder), and any copy, or `$PWD` itself, only as the one operand of a cd: with a second operand (`cd "$root" ../../..`, `cd "$(pwd)" x`, `cd $PWD ../..`) none is a return, and the cd can lead anywhere. A line holding a `( … )` group reads no copy `$(pwd)` made, so `here=$(pwd); (cd /tmp/x && make); cd "$here" && tar -xf /tmp/a.tar` is refused, a known over-refusal. A tree placed on abcd's home folder itself (`cd <home>; cp -R /tmp/prep/lab .`, a `tar -x` run there, a source the line does not name) is a folder on the way to a lab's `state/matrix/` and is refused, while a copy, move or link whose sources are named and cannot be `lab` (`cd <home>; cp /tmp/p/config.json .`) is left alone. Only a command that creates, copies, moves, links or extracts a tree places one there; one that reads a file or changes its metadata alone (`chmod`, `chown`, `chgrp`, `touch`, `ls`, `stat`, `xattr` and the like) does not, so `cd <home> && chmod 700 .`, `chmod -R go-rwx .`, `chown -R "$USER" .` and `touch .` are left alone. The directory after a cd is known only where the cd, after its options, has exactly one operand that cannot split into two: a literal word, a quoted word, a word whose only unquoted expansions are plain names, names whose modifiers or operators keep them one word, or command substitutions (`cd $REPO`, `cd ${HOME}/src`, `cd $PWD/..`, `cd $PWD:h`, `cd ${REPO:-.}`, `cd ${PWD%/*}`, `cd $(git rev-parse --show-toplevel)`, read as its value or, empty, as a bare cd into the home directory), or a quoted expansion of one value (`cd "$d"`, `cd "$(mktemp -d)"`, `cd "${REPO:-.}"`, `cd "${0%/*}"`, `cd "$d:h"`). Any other cd leaves the directory unknown whatever its words spell, since zsh's `cd old new` swaps the first operand's text in the shell's directory for the second's: two or more words (a brace expansion makes them), any other unquoted expansion (`$@`, `$!`, arithmetic, a default that can glob, split or expand, `${d:-*}` or `${d:-$x}`, a subscript, `$d:s/a/b/`, zsh's `$=d`, an array's name or one of zsh's own arrays, `$path`, `$argv`), a plain name or substitution on a line that can turn on zsh's word splitting or `GLOB_SUBST` (`setopt shwordsplit`, `setopt globsubst`, `set -y`, `emulate`), a glob, a quoted expansion that yields one word per element or field (`"$@"`, `"${a[@]}"`, a subscript, zsh's `"${=d}"` or a `(…)` flag), a quoted name the line makes an array (`a=(…); cd "$a"`, `declare -a a`; a declaration with no array option, `export REPO=…`, makes none), an `eval` or zsh's `emulate … -c` whose text can hold a cd (an `eval` of one command's output alone, `eval "$(brew shellenv)"` or `eval $(ssh-agent -s)`, leaves the place unfixed instead, since a swap through that output is no line written by mistake), a `source` or a `.` whose file can, and a cd in a function's body. The text an `eval` or `emulate -c` runs is read by an allow-list: it holds no cd only where every word of it is plain, letters, digits and `_ - . / = : , + %`, and none is `cd`, `pushd`, `popd`, `chdir`, `eval`, `source`, `.`, `builtin`, `command`, `exec`, `emulate`, or a word that defines an alias, a trap, a builtin, a function or a named directory or sets an option (`alias`, `unalias`, `disable`, `enable`, `trap`, `autoload`, `zmodload`, `functions`, `hash`, `setopt`), so `eval alias x=cd; eval x ../..` leads anywhere; a quote, a backslash, a `$`, a backtick, a brace, a glob byte or a `~` in it, or a word the line does not fix, can spell a cd (`c\d`, `c""d`, `x=cd; $x`). The file a `source` runs is read where the line fixes it, under each directory the shell may stand in and in both shells' search orders, and is judged by an allow-list too. A file whose every command is a plain assignment (`NAME=value` or an `export` of one or of a name, whose value reads at most a parameter by its bare name, `$NAME` or `${NAME}`, with no zsh subscript or modifier after it and no other expansion, subscript or array; a `.env` file) may set any name but a parameter bash 3.2, bash 5 or zsh 5.9 reports as its own (measured from each shell) and `CDPATH`, `cdpath`, `HOME`, `PWD`, `OLDPWD`, `ENV`, `BASH_ENV`, `ZDOTDIR`, `NULLCMD`, `READNULLCMD`, `IFS`, `PS4`, `PROMPT_COMMAND`, and bash's `POSIXLY_CORRECT`, `GLOBIGNORE`, `EXECIGNORE`, `BASH_COMPAT` and `BASH_XTRACEFD`, which it does not report while unset, so `set -a; source ./.env; set +a; npm run build > build.log` is left alone; one that also sets `PATH` is read as setting it, as below. Any other file can change the directory unless every command in it is a `[`, `test`, `if` or `case` structure, a plain assignment, or an `export`, `unset`, `typeset`, `declare`, `local` or `readonly` (without `-i`) of a name a virtualenv's or conda's activate script sets (`VIRTUAL_ENV`, `VIRTUAL_ENV_PROMPT`, `PYTHONHOME`, `PS1`, `GSETTINGS_SCHEMA_DIR`, `XML_CATALOG_FILES`, a name opening with `_OLD_VIRTUAL_` or `CONDA_` or ending with `_CONDA_BACKUP`, and `PATH`, below), one of `echo`, `printf` without `-v`, `true`, `false`, `:`, `return` with a number, `hash -r` and `rehash`, `uname` or `cygpath` inside a substitution, or a call of `deactivate` after the file has defined it at its top level, outside any `if`, `case` or loop, with a redirection only to `/dev/null` or between descriptors; every function body the file defines is judged by the same rule, since the line can call it after the source, and `deactivate` is the only function it may define. Any other name (`HOME`, `CDPATH`, `histchars`, `NULLCMD`), any other command (`alias`, `trap`, `read`, `autoload`, `setopt`, `emulate`, `print`, `let`, a loop, another source), a command of redirections alone, a function of any other name, and, anywhere in the file's text, `[[`, `((`, `$((`, `$[`, zsh's `$~` or `${~`, a `${(…)` flag, `${!`, an expansion that assigns (`${n:=…}`), a subscript other than digits, `${n:` followed by anything but `-`, `+`, `?` or `=`, and a `printf` with any conversion but `%s`, `%b`, `%q` and `%%` (a numeric one, `%n` in any length, one an escape spells), a `*` width or precision, or an operand the file does not fix (each read as arithmetic, or storing a count, which can assign) leads anywhere. On the line, a function named `cd`, `pushd`, `popd`, `builtin`, `command` or for a listed command, and a `disable` or `enable`, in the line's own shell make every cd on the line lead anywhere, one written before them included (a function's body, a loop's next pass), and on a line that defines a function so do an `eval`, a `source` and a command word the line does not fix, which can define one; inside a `( … )` they end with it. So do a cd to a named directory (`cd ~name/…`), a cd whose relative operand both shells search where the line can set zsh's `CDABLE_VARS` (`setopt cdablevars`, `set -T`, the `options` array, an option word the line does not fix), a command of redirections alone where the line can set `NULLCMD` or `READNULLCMD`, and a source or an `eval` on a line holding an `alias` anywhere, since the file or the text is read through it. A file that sets `PATH` makes every later source on the line lead anywhere; it also changes which programs later commands run, which the guard does not judge, a known limit. So can a source where the line sets `PATH`, `path`, `HOME`, `FPATH` or `fpath` before it, in any spelling, an expansion that assigns among them (`: ${PATH::=…}`); where the file is there but is no regular file (a pipe, a folder, a path under `/dev` or `/proc`) or cannot be read in full; and where a command before it can name the file: a redirection, a copy, move or link, a command whose word can name it or a folder above it, a word the line does not fix, `print`, an archive, `find` or `xargs` (`git pull`, `npm ci` or `mkdir -p build` before it names none). A command that names none of the file's path can still rewrite it (`git stash pop`, `git checkout`), a known limit. A file that is not there runs nothing, so `source .venv/bin/activate && pip freeze > requirements.txt` and `cd proj && source .venv/bin/activate` are left alone. An activate script virtualenv or uv writes is read whole rather than by that list: a file that is one of the bash templates of virtualenv 20.38.0 to 21.17.5 or uv 0.4.0 to 0.13.15, filled as each tool fills it, cannot change the directory and sets `PATH`, so the same lines after one are allowed; a copy edited in any byte is judged by the list. After a virtualenv script they were allowed at v0.18.3 too. After a uv script they are allowed now: uv's test for `cygpath`, a command substitution run as a command word that v0.18.3 refused (`program-name-unknown`), is read as the `command` builtin it runs, in a stock script only, so a copy whose test runs another program is still refused. Before virtualenv 21.7.13 a folder with an apostrophe leaves the script's quotes unpaired, and a line that sources it is refused as unparsable, as at v0.18.3. Two sources on one line are refused when a relative write follows, whatever the files hold, since the first leaves where the shell stands unfixed for the second; and `python3 -m venv .venv && source .venv/bin/activate && pip install -r requirements.txt > pip.log` stays refused, since the file is one the line writes: make the virtualenv and activate it as two separate commands. A source inside a string a shell runs is judged the same way (`bash -c 'source .venv/bin/activate && pip freeze > requirements.txt'` is allowed, as at v0.18.3): a shell that is its command's whole program, with only plain options before the string and no startup file named on it or earlier on the line, is not read as a command that writes the file, but its own redirections are, so `bash -c 'source ./env.sh && touch stamp' > env.sh`, which empties the file before the string sources it, stays refused; a shell `xargs` or another wrapper runs, which can run the string again, or one handed a startup file is still counted as one that can write it. The file is judged as it stood when the line was checked: one a job started earlier replaces between the check and the run is not seen, a known limit. A line that can set `CDPATH` or `cdpath`, in any spelling or through a name it does not fix (a word that only prints the name, as `echo cdpath` does, sets nothing, and neither does an `eval` of one command's output alone on a line that defines no alias, so `eval "$(brew shellenv)"; cd build && cmake .. > c.log` is left alone), or a session whose environment holds one, makes a cd whose relative operand both shells search (not opening with `./`, `../` or `~`) lead anywhere. After it a relative write, a directory made or an archive unpacked where the shell stands is refused on any line, after a later cd too, since a cd that fails leaves the shell where it was; a path spelled in full is judged as written. A write the line makes through a program the guard does not read as a writer is not caught there, a known limit: the rule catches a mistake. A cd whose operand
the line does not fix (a variable, `cd -`, `~-`, `~N`, a popd with no pushd before it, a cd searched through
`CDPATH`), an `eval` or a `source`, zsh's `chdir`, `env -C` and more cds than the guard follows
leave the places after it unfixed; text a value places is judged as the same text written in that place, in a write's target, a redirection's, a cd's operand and the command word, whatever set the value (an assignment, a for list, `export`, `declare`, `typeset`, `readonly`, `local`, or `read` from a here-string): a pattern operand reads the same written or placed (`cd */`, `for d in */; do cd "$d"`, `d=* && cd "$d"`), a loop that writes in each folder it lists (`for d in */; do touch "$d/x"; done`) is judged as `touch */x` is, and a pattern of abcd's home folder placed in a cd (`v='.abcd.noinde[x]'; cd ~user; cd $v`) as the same cd written. A loop's body (zsh's `repeat 3 cd ..` or
`for i (1 2) cd ..` included) is walked again from where its last pass ends, so a relative cd a loop repeats (`cd ..` from a worktree in the store reaches abcd's
home folder) leaves the body and what follows unfixed, and a relative name it writes is judged in each directory
its passes reach. The walk spends one budget for the whole line, 64 passes over loop bodies counted across every loop, a nested one and a string a command runs included, so nesting loops deeper adds no passes; once it is spent, or a pass reaches more directories than the walk follows, no body is walked again: the loop leaves its place unfixed with more directories than the walk follows, and each command in its body is judged in every directory the loop reached. A place holds at most 16 directories, none more than 64 folders deep (a cd that leads deeper is one more directory than the walk follows), and a plain word that names none of the store's folders is not read in each of them, so the time reading a line takes grows with its length, not with its square, its loops' 64 passes included, however many relative cds it repeats (`case $x in a) cd d;; esac` over and over) and however deep its `${…}`, `$( … )` and backticks nest. A function's body, from its definition on, and text run later (a `trap`'s string, `eval`, a
shell's `-c`, a value run as the command word) are judged in every directory the line names. A command that
reads a value (`echo`, `printf`, `realpath`, `ls -d`, `dirname`, `basename`, `read`, `printf -v`, `xargs`,
`mapfile`) carries it wherever its output is used: in a substitution standing in a write target, a cd operand, an
assignment or a command word, on the left of a pipe, or into a variable read later; output that goes only to the
terminal or a fixed file moves nothing. A value placed in a redirection's target (`>`, `>>`, `: >`, `exec 3>`)
is a write target. So `for d in */*/; do (cd "$d" && make > build.log); touch "$d/.built"; done`, `cd "$ROOT" &&
for d in */; do (cd "$d" && make > build.log); done` or `d=* && cd "$d" && touch keep`, bare, in `bash -c '…'` or
in `$( … )`, from a repository or `/tmp` names nothing. A `..` after `~`, `~user`, a variable or any
other component the line does not fix climbs from a directory the line does not fix and never cancels that
component (`../${x:-.}/../…`), `~+`, `~0`, `$PWD` and `${PWD}` are the directory the walk has the shell in, in a cd as in a write (and `$PWD:h` the folder above it, as `$PWD/..` is), `~-` and `~N`
directories the line does not fix, and a relative climb through abcd's home folder from inside it
(`../../../lab/…` or `$PWD/../../../lab/…` from a worktree in the store) names it; zsh's `#` and `^` leave a name
unfixed, and `tar --directory=<word>` is read as `tar -C <word>`. A bare `$X` standing for a
whole path stays a word the line does not fix, and the place below a component that can be the home is read
the same way for `lab`, `state` and `matrix`. One glob rule reads both the line and each word: a pattern can match a name that
starts with a dot, since bash's `dotglob` or zsh's `GLOB_DOTS` lifts the shell's own rule. A glob where the home folder sits is read even on an ordinary
line (`ls ~/*/* > "$OUT"` is refused). Where the walk leaves a place unfixed, a relative write there is judged in each directory the
walk names and as a target the line does not fix, and a write into the directory itself (an archive
unpacked, a tree synced into `./`) as a tree placed in each of them, and a cd in a group leaves what follows
the group where the line stood (`cd <lab>/state && (cd /tmp && ls) && mkdir matrix`, or `… && tar -xf
/tmp/a.tar`, is refused). A path is read by the
store's own suffix below abcd's home folder (`lab/<root-sha>/<lab-id>/state/matrix`) wherever a word, a
redirect target or a cd operand spells it, whatever comes before (`~`, `$HOME`, `${HOME}`, `~user`, a quoted
or unknown variable), and a cd whose operand the line does not fix keeps that text, so a relative cd after it
joins it (`cd $HOME/.abcd.noindex; cd lab` spells the store as one cd does); on a line that names abcd's home
folder, a relative cd after an unfixed one also joins that folder. Such a word stays one the line does not
fix, so a write to a folder on the way it names is refused. A tree placed in a folder on the way is judged by
whether its top name can be the next folder (`state`, then `matrix`); a name carrying syntax beyond a plain
glob (`st(a)te`, `^a*`, `a*~ab*`, a variable) can be any name. A pattern group glued to a word
(`/tmp/p/(state|x)`, `st(a)te`) is read as zsh reads it, one word the line does not fix with the words after
the group still the command's own, so a read with one (`ls <lab>/state/matrix/*(N)`) is not refused.
Printing the plan, launching a cell of a recorded run, reading its report and reading the records are left
alone (`commands/lab.md`).

**Nor an XDG home set for a runner.** opencode keeps its configuration under `XDG_CONFIG_HOME`, its
stored approvals and credentials under `XDG_DATA_HOME`, its state under `XDG_STATE_HOME` and its model
catalogue under `XDG_CACHE_HOME`, and abcd passes the four to every runner it starts, so a line that sets one for an abcd command that starts a
runner is refused, one id per command: `abcd-runner-xdg-home-implement-step`, `abcd-runner-xdg-home-build`
(every `abcd build` command, `build status`, `receipt` and `record` among them, which start no runner),
`abcd-runner-xdg-home-lab-matrix-launch` (`launch` read as any operand of `abcd lab matrix`, so a report of
a run named launch too),
`abcd-runner-xdg-home-drain-drive` (`abcd drain --drive`), `abcd-runner-xdg-home-intent-interview` and
`abcd-runner-xdg-home-reflect-interview`; and under another program named for abcd as
`abcd-runner-xdg-home-any-program`. Another command (`abcd launch ship`, `abcd help build`, a plain
`abcd drain`), the run without them and the person's own profile are left alone (dcn-2612100943315087).

**Nor `abcd update` with a release tag.** Choosing a release by its tag is the person's act: refused as
`abcd-update-tag`, and under another program name that carries abcd's (`scripts/abcd.sh`, a cross-compiled
build, a `go run` of a file or an unnamed package after the line enters a directory named for abcd, or that
names one with `-C` or in the file's path) as
`abcd-update-tag-any-program`. A word the line does not fix counts as a tag, as the verb too, so
`abcd "$V" README.md` is refused; so do the words `xargs` and `find -exec` supply (`xargs abcd update`), there
and as the words of the two acts above. A
program named by a variable alone (`"$PM" update "$PKG"`) can be abcd and is refused as
`program-name-unknown`: spell the program, or open the line with its value (`PM=npm; "$PM" update "$PKG"`)
or a loop over fixed words, and each value is read as the program it names. A program another name is fixed for (`"$DIR/deploy.sh" update v1.2.3`) is left
alone. Behind a launcher the guard does not step through (`gtimeout`, `watch`, `mise exec`, `fd -x`, an
unquoted `parallel`) the update only warns (`unrecognised-launcher`) where the line spells it through the
binary with a tag or `{}`, and is not reached through a wrapper script or where neither stands. `abcd update`
with no tag, its flags and `abcd update news` are not refused (`commands/update.md`).

The allow is recorded under `~/.abcd.noindex/guard-allow/<root-commit>/`, one
file per line, and read only when this account owns it and no one else can
write it or its folders, as the rules loader reads `~/.abcd.noindex/rules.json`.
It is removed as it is used. The folder's `log.jsonl` records each exact line,
when it was allowed and when it was used, and never who.

The trust model is a careless agent, not a hostile one, as for the guard's
other hazards. What it does not cover, plainly: a file tool writing into the
store is not a shell command, so the shell guard does not see it; an
allow is keyed on the line, not the directory, so a relative worktree path
allowed in one directory of the repository is honoured from another; and a
local branch pushed to origin but not yet merged is refused like any other
unmerged branch.

## History is not rewritten

Every commit stays as it was made, so the guard refuses what rewrites history
or removes the means of recovering from a rewrite. It reads each of these as a
command, so a commit message or a search naming one passes:

- `git filter-repo` and `git filter-branch`, any arguments;
- `git update-ref`, every form: none of them only reads, and whether the ref
  already exists cannot be told from the line;
- `git replace` that stands one object in for another (`-l` and `-d` pass);
- `git reflog expire`, `delete` and `drop`, `git gc --prune`, and `git prune`
  (its `--dry-run` passes);
- a force push by these routes: `--force` and its relatives, a `+` refspec,
  `git push --mirror`, `git send-pack --force`, `--mirror`, `--stdin` or a `+`
  ref, `git fast-import --force`, `gh repo sync --force`, and through the forge's
  API a PATCH of a ref with `force` set to anything but `false`, `0`, `null` or
  nothing, a value the line does not fix or `--input`, or a GraphQL `updateRef` with `force`, in the query or in a field
  beside it.

A program git runs for a subcommand is read as that subcommand, wherever it
lives: `git-push` in git's exec-path is `git push`, and `command -v` or `man` of
one runs nothing and passes. A setting on the line is read as what it does:
`git -c remote.origin.mirror=true push` is `git push --mirror`, and so with a
`+` in `remote.<name>.push` and with `gc.pruneExpire` on a gc.

Each refusal asks for a new commit instead: a revert, or a fix on top. A rebase
or an amend is not on the list: on a commit not yet pushed it is ordinary work,
and once the commit is pushed, the force push it would need is what is refused.

## A workflow run is not cancelled

A cancelled job reruns from its start, so a release cut whose long job is
cancelled loses that job's whole round, and a job that looks stuck is usually
inside its measured time (iss-2612022221042267). The guard reads no network,
and nothing on a command line says whose run an id is or how long its jobs have
run, so it refuses every cancel of a workflow run made through `gh`, whoever's
run it is. A cancel sent by another HTTP client (`curl`, a script's own
request) or through a `gh` alias is not read. Through `gh`, it refuses:

- `gh run cancel`, in every form (`gh-run-cancel`);
- a `gh api` call to `actions/runs/<id>/cancel` or `…/force-cancel`, a host in
  front or not, whatever its method (`gh-api-run-cancel`);
- a `POST`, or a method the line does not fix, to a path whose end the line
  does not fix (`"$EP"`, `"repos/$R/actions/runs/$ID"`), which can still be one
  (`gh-api-run-cancel-unread`), and a call to such a path that writes no method
  and carries `--input` or a field other than a GraphQL `query`, which gh sends
  as a `POST` (`gh-api-run-cancel-unread-field`).

A path the line fixes only in part is read by where its fixed segments stand,
since a variable can write any number of segments: those before the first
variable must be able to begin `repos/<owner>/<repo>/actions/runs`, and those
after the last must be able to end `runs/<id>/cancel`. A route word between two
variables rules nothing out, as an owner or repository can be named like one:
`"repos/acme/pages/$P/cancel"` and `"repos/$REPO/pulls/$N/cancel"` are refused,
while `"repos/owner/repo/pulls/$N/cancel"` and `"repos/$R/pulls/1/cancel"` pass.
A field beside a method the line writes (`-X GET`, `-XPATCH`) is sent with that
method and passes; a written `POST` is refused as above. A field keyed `query`
is read as a GraphQL query and left to the merge rules, so one sent with no
method to a path the line does not end is not read as a cancel
(dcn-2612030017439523 records why).

Reading a run, rerunning one and listing a workflow's runs pass. The refusal
names no measured times, since abcd keeps none: it says how to measure the job
(its elapsed time from `gh run view <id> --json jobs`, the same job's median and
maximum over the workflow's recent successful runs, and the `timeout-minutes`
in the workflow, which ends it anyway) and leaves the cancel to the person, told
those numbers. It is not allowable once. dcn-2612022305576019 records why.

## Registry and overrides

The bundled hazards ship inside the binary. A repo overrides them in one file in
the repository, `.abcd/guard.json`: add an entry key to change one field (for
example `{"tier": "warn"}`) or to declare a new hazard, and set
`{"disabled": true}` to switch the guard off entirely.

There is no flag, environment variable, or prompt that turns the guard off for a
session — the file is the only route, so the change lands in a diff someone
reviews. Two things follow, and both must be said plainly if a user asks. An
edit that weakens the guard — `"disabled": true`, or a blocker retiered or its
pattern changed — takes effect only once it is **committed**: until `HEAD`
carries it, the edit is refused, the committed registry stays in force, the hook
says so on every command, and the check exits `2` naming the edit. `HEAD`'s
file is read as git stores it, with no replace ref, graft file or commit-graph
in force. An edit that
only adds or tightens a hazard takes effect at once. And a repo whose guard is
switched off is an unguarded session: every command it lets through carries an
UNGUARDED warning naming the file, so the state cannot pass unnoticed.

**Never write `.abcd/guard.json` on your own initiative.** Disabling or
retiering a hazard is the user's decision to make and to review.

The rules loader's `SHELL` domain is generated from the registry this guard
enforces, one rule per entry, then one rule each for the scripts the guard reads,
the variable-built `-c` script it refuses, the delete it cannot prove safe,
the recursive `rm` of tracked paths it cannot prove safe and the shapes the
host's own command checker cannot read (`host-unreadable-shape`), and
`abcd rules shell` lists them all. When a prompt is about shell work only part of it is sent: a line saying
a guard judges each command, and the rules of the entries that only warn, since a
warned command still runs. What it refuses, a delete it cannot prove safe included,
reaches the agent at the refusal. An
entry a repo adds in `.abcd/guard.json` joins the list too, its rule marked
`(repo)`; a guard file this guard refuses is named on stderr and left out. An
entry's `why` and `successor` are each at most 1,024 bytes, and a longer one refuses
the file. With the guard switched off, nothing refuses and every rule is steering, each
opening `Hazard (guard off)`. That is more than one turn holds, so a prompt sends a line
saying the guard is off and `abcd rules shell` lists the rest.

### What this guard is

The guard is a **mistake filter, not a security boundary**. It catches a hazard
typed by accident or reached through an ordinary wrapper — the cases that
actually cost people work. It does not withstand an author trying to get a
command past it, and it does not claim to: the set of programs that launch
another program is open-ended, so no list shipped inside the binary can
enumerate it, and a repository extends that set with one line in a Makefile.

Say this plainly if a user asks whether the guard makes a session safe. It does
not. Anything that needs an enforced boundary needs a control at the **execution
layer** — a sandbox, a permission system, a restricted shell — with this guard
in front of it to teach, never in place of it.

### What an allow does and does not mean

An allow means **no registry entry matched**. It is never a statement that a
command is safe.

A hazard behind a launcher the guard does not recognise is no longer silent: it
is a **warn** naming the entry it matched, because the guard cannot tell whether
that program runs the rest of the line. Report it like any other warn — the
command may run, and the user decides.

An unquoted glob (`*`, `?`, `[…]`) at a position an entry constrains is read as
the pattern it is: bash expands it against the working directory before the
command runs, so a spelling the pattern *can* produce (`git pus? --force`,
`git push --forc?`) is treated as produced and blocks. A bracket expression is
read exactly only where it is one plain set (`--for[c]e`); a class
(`[[:lower:]]`), a set that opens with `!`, `^` or `]` or holds `-`, `[` or a
backslash, and a pattern with a `]` after the set closes (a second set among
them) can produce any run of characters,
since the guard sees the line with its backslashes taken out, so
`r[[:lower:]] -rf /` blocks and `git clea[!n] -fd` warns. A glob anywhere else
(`ls *`, `git add *.md`) changes nothing, and a quoted one is literal.

A long flag of `git push` or `git commit` written short of its full name is read
the way git reads it: git accepts any prefix no other option of the subcommand
shares, so `git push --force-w` is `--force-with-lease` and `git commit
--no-veri` is `--no-verify`, and both block. A prefix only blocked options share
(`--forc`) blocks too, although git refuses it as ambiguous.

A command or process substitution (`$(…)`, a backtick pair, `<(…)`, `>(…)`),
unquoted or inside double quotes, runs its own command, which is checked like
any other, and the words
written after it still belong to the command it sits in: `rm $(true) -rf *` is
read as `rm -rf *`, and `git push >(cat) --force` as a force push. What a
command substitution prints is not in the command line, so a word holding one is
an unknown word, and it fails closed in every role it could play, read every
way it can be read at once: written with a leading dash (`--$(…)`, `-r"$(…)"`)
it is every flag it could still become — one that stands alone, one that takes
the next word as its value, a shell's `-c` — wherever it stands, before the
command as well as after it (`sudo -$(…) root <hazard>`, `git -$(…) /tmp push
--force`, `bash -$(…) '<hazard>'` all block); after a value flag (`git -C $(pwd)
push`) it is that flag's value, never the word after it; as an operand it counts
as one. In command position it is any program its known text still allows:
`$(echo git) push --force`, `"$(which git)" push --force` and `sudo $(echo git)
push --force` block, and so does an unknown name followed by a shell's `-c`
string, a wrapper's options or an alias, because the name can be the shell, the
wrapper or git. Where the only entries that fire are ones the unknown name can
be, the block is reported as `program-name-unknown`, with the entries the line
reads as among its matches, and its way past is to spell the program's name where
the command runs. A program name with a leading `=` names the program after it,
as zsh expands `=name` to that program's path (a `zsh -c` string runs with that
expansion on), so `zsh -c '=pkill -f make'` is read as `pkill -f make`. A
program name nothing fixes can be `pkill` or `killall`, so an unknown name
followed by any operand (`"$(which python3)" script.py`, `$(date) x`) blocks —
an accepted over-block, answered the same way. So is a here-document whose
delimiter is a substitution (`cat <<$(echo EOF)`): the guard does not run it to
learn the delimiter, so no line ends the document and it blocks as
`heredoc-unterminated`; write the delimiter out.
A command with more than eight substitutions where its program name could be is
a **block** (`substitution-unread`), because the guard stops following them.
Text written beside one in the same word is also read as bash leaves it when the
output is empty, so a flag glued to one is still the flag. A word that is wholly
a substitution is read as an operand, not as a flag: that is how a commit
message or a branch name is spelled every day (`git commit -m "$(cat msg)"`), so
`git push $(printf -- --force)` is not seen. A parameter expansion (`$VAR`,
`$1`, `$@`, `${VAR:-git}`, `${X:-$(…)}`) prints a value the line does not
hold, so it is read by the same rule: `--$VAR` is every long flag, `-$F` every
short one, and `$GIT` or `${GIT:-git}` as the program is any program its known
text allows; a single-quoted or escaped `$` is text. A word that is wholly a
variable is read as an operand, as a wholly-substituted one is, so `git push
origin "$branch"` stays allowed and `git push $X origin main` is not seen. A
string handed to a shell carries its variables for that shell to expand
(`sh -c "git push --$X …"` is read as that shell reads it), and the string's
own quotes apply to the value, so `'--$X'` inside it is a flag too. A variable
the line itself assigns before it uses it is read with that value in place, as
well as by the rule above: a pid list a search printed (`p=$(pgrep make); kill
$p`, `pgrep make | while read p; do kill $p; done`, `for p in $(pgrep make)`)
is a kill by name, a stream path (`f=<(curl …); bash "$f"`) is a shell reading
a stream, text a string runs (`X='…'; eval "$X"`, `sh -c "$X"`, `bash -c "… $X
…"`) is judged as the command it holds, and `P=pkill; $P make` is a `pkill`;
each is a **block** under the entry that names it. A string that runs a value
the line set from output the guard did not read — a command substitution
(`X=$(curl …); eval "$X"`) or a `read` — is a **block** as uninspectable. A
variable the line did not set is not read as what an earlier command carried
into it: as a shell's or `source`'s script it is not a stream (`bash
"$script"`), and as the program's name it is not `pkill` or `killall`, whose
entries name only the program and an operand, nor a bare interpreter inside a
string, so `"$GO" build ./...`, `$EDITOR notes.md`, `eval "$cmd"` and the
successor `kill "$pid"` stay allowed; so does a value the line set from a
source of none of these kinds (`pid=$(cat run.pid); kill "$pid"`, `GO=go;
"$GO" build`). Which assignment reaches which use is read by order alone, so a
name the line assigns more than once is read with each of its values. A variable standing as the program with
another variable as its first operand (`exec "$BIN" "$@"`) can be `git clean`
and warns, as a substitution there does. Inside double quotes a `${…}` ends at
its own `}`, and a `"` in it opens a nested string rather than closing the
outer one, so `echo "${MSG:-"don't"}"` is one word and runs. A
here-document body is data,
but where its delimiter is unquoted (`<<EOF`, not `<<'EOF'`, `<<"EOF"` or
`<<\EOF`) the shell runs the command substitutions in it, and each is read as a
command; such a body is read by the lines bash compares with the delimiter, so a
line ending in an odd number of backslashes joins the next one before the
compare, and `x\` followed by `EOF` does not end the document. Between
backticks bash drops a backslash before `$`, a backtick or a backslash before it
reads the command, and directly inside double quotes one before a `"` too, so a
backtick's text is read after that pass: an escaped `\$(…)` or an escaped
backtick pair there is the substitution bash runs, in a word or in an unquoted
here-document body inside the backticks. A `"$(cat <<'EOF' … EOF)"` whose
document the shell does not change, or its backtick spelling with no backslash
between the backticks, is also read as that document's text, joined to any text
written beside it in the same word, where it is a payload, so `sh -c` or `eval`
handed one reads the document as the command it runs. Unquoted, the same
substitution runs the words its document splits into on blanks and newlines, the
first and last joined to whatever is written against the substitution in its
word (`$(…)x`, or a second such substitution), and those words are read as bash
builds them: as the command in command position, as operands after it, and at
every payload layer the guard follows, so a document whose own text is
`$(cat <<'F' … F)` is read too. Text written in the word is not split, as bash
does not split it, and an assignment's value is not split either. On a command
line where any other command names IFS (`IFS=x;`, `export IFS=x`, or an
assignment target that holds an expansion anywhere in the line's text, such as
`export ${I}FS=x`, `(( ${a}${b} = 1 ))` or `printf -v "$x" 1`, since bash sets the
variable the target's value names), an unquoted
fixed output is a **block** (`ifs-split-unread`): the guard splits on the default
IFS only, and refuses rather than work out which assignment reaches which
expansion. A prefix assignment (`IFS=x $(…)`) does not reach its own command's
expansion, and is read as the default split. The words are never
read again as a command line, as bash never reads them, so a `;` or a `$(` in
them stays a word. The guard follows two execute-a-string layers, an `sh -c` or
`eval` inside another; a payload nested deeper is a **block**
(`execute-string-uninspectable`) whatever it holds, because the guard has
stopped reading it. A substitution nested more than
eight double-quoted substitutions deep, or one holding a case command, is a
**block** (`substitution-unread`), because the guard has stopped reading it and
its command runs all the same. An arithmetic expansion `$(( … ))` is read as an
expression, not as commands; a command substitution inside it is followed. An
ANSI-C string ends at its closing quote, found before any escape is decoded, so
`$'\c'` is closed and the command after it is read; and it ends at its first
NUL byte (`$'\x00'`, `$'\0'`), as bash ends it, so `$'\x00'git` is `git`.

A shell reading its script from a pipe, a here-document or a here-string
(`curl … | sh`, `bash <<'EOF'`) is a **block** (`interpreter-reads-stream`):
what it runs is text the guard read as data. So is a shell handed the stdin
device behind a pipe (`curl … | bash /dev/stdin`, `/dev/fd/0`), and a shell or
`source` handed a process substitution as its script (`bash <(curl …)`, `bash <
<(curl …)`, `source <(curl …)`, zsh's `source =(…)`, `bash --init-file <(…) -i
-c true`), and a script the same line downloads to a file and then runs as a
shell's script or standard input, a `source` or `.` operand, or a path
(`curl -o i.sh … && bash i.sh`, `curl … > i.sh; source i.sh`, `wget …/i.sh &&
sh i.sh`, `curl -O …/i.sh && ./i.sh`): the file is one curl's `-o` or `-O`,
wget's `-O` or saved name, a `tee` a fetch feeds or a redirection of what a
fetch printed writes, matched by the name the line writes it under, and a
name the line does not fix can be any file. The shell's options before the
script are read as the script reading below reads them, so `bash -login
<(curl …)` and `zsh -oerrexit <(curl …)` block too. Download it in one
command, read it, and run it in the next. A command
line longer than 64 KiB is a **block** (`command-too-long`), because the guard
does not read it.

A script file a shell runs is **read and judged** before the command is: a
shell's script operand (`bash build.sh`; not under `-n` or `-o noexec`, a
syntax check that runs none of it, unless `-i` makes the shell interactive,
which ignores the option; each shell's options are read as that shell reads
them, so bash's `-login` is `--login` before its first single-letter option
and letters after one, zsh's and ksh's `-oerrexit` is one option, a lone `-`
ends the options as `--` does, and so do zsh's lone `+` and its `-b`, while a name that is
more than one shell, `sh` among them, is read every way it can be and any
script one of the ways runs is judged; the same reading finds a `-c` string
behind options that take a value, `bash -co errexit '…'`), a `source` or `.` operand (searched on
`PATH` and then in the working directory when it has no slash, as bash does,
while zsh's `source` looks in the working directory first and its `.` only on
`PATH`; a `PATH=` prefix
on the `source` itself is the `PATH` searched, a relative or empty entry resolving
against the working directory, and an entry of that prefix the line does not fix
is a **block**, `script-unread`; zsh ties its `path` array to `PATH`, so a
`path=(dir)` or `path=dir` the line sets is the `PATH` zsh searches and the one
a child of that zsh is handed, while in bash and the other shells `path` is an
ordinary variable; where the guard cannot tell which shell runs the line —
anything but a `zsh -c` string, another shell's string, or a file a named shell
runs — it reads the line both ways from the command that assigns `path` or
sources a bare name on, and judges each file either shell would run), the file a
redirection makes a shell's standard input when it has no `-c` string and no
script (`bash < s.sh`, `bash -s < s.sh`, `exec 3< s.sh; bash <&3`), and the
startup files the line selects — `BASH_ENV=f`, `ENV=f` on an interactive shell
(`-i`), `--rcfile f` and `--init-file f`, the zsh startup files under an
assigned `ZDOTDIR` or `HOME` (`.zshenv`, and `.zprofile`, `.zshrc`, `.zlogin`
for a login or interactive zsh), and a login or interactive bash's under an
assigned `HOME` (`.bash_profile`, else `.bash_login`, else `.profile`, and
`.bashrc`), the files a login bash or zsh reads as it exits (`.bash_logout`,
`.zlogout`), and the other shells' profile (`.profile`, yash's `.yash_profile`)
and rc file (`.kshrc`, `.mkshrc`, `.yashrc`) under an assigned `HOME`. An
assignment counts as a prefix, through `env`, or made earlier on the line,
exported or not, since a variable the environment exports stays exported when
the line assigns it (`FPATH=dir; zsh -c 'autoload f; f'` loads `dir/f`), unless
the line takes the export away (`export -n`, `typeset +x`). A function file `autoload` (or `functions -u`, `typeset -fu`)
loads is read too: an operand with a slash is that file, and a name is searched
in the `FPATH` or `fpath` the line sets, where the first directory holding it
(as `dir.zwc`, `dir/name.zwc` or `dir/name`) is the file read; a compiled
`.zwc` file is a **block**, and so is a name or a directory searched before the
file is found that the line does not fix (`script-unread`). A line that leaves
`FPATH` as the account set it loads the account's own functions, unseen. An
`fpath` element that is the array itself (`fpath=(~/.zfunc $fpath)`,
`"${fpath[@]}"`, `$FPATH`) is its value before the assignment, and where the
line set none, and for `fpath+=(dir)`, that is the account's own directories:
the search passes over them, the fixed directories around them are read, and
a name only the account's directories hold stays unseen. A path run directly (`./deploy.sh`) has its first 8 KiB read only to
classify it: a shell-family shebang, or no shebang and no NUL byte, makes it a
shell script, read the same way where the guard can open it and it is no larger
than 256 KiB; anything else is allowed unread, as every program is. A
relative path resolves against the working directory, and against a `cd` or
`pushd` earlier on the line only when its target exists and the script is
chained after it with `&&`; after any other `cd` the path is not resolved, and
the script is allowed unread, as an operand held in a variable or a substitution
is. bash and zsh read some `cd` and `pushd` forms differently, and the reader
does not know which shell runs the line, so it reads the scripts after such a
`cd` in the directory each reading enters, and blocks on a hazard in any of
them. With bash's `-e` or `-@`, bash enters the operand; with `pushd -n`, bash
stays put; with a second operand or more, an older bash enters the first and
a newer one refuses the `cd`, so the first is read as entered. zsh reads a second
operand, or an option word it does not take (`-e`, `-@`, `-n`, or any word
with a letter other than `L`, `P`, `q` and `s`, which bash refuses), as its
substitution form: it replaces the first occurrence of the first word in the
current directory's path with the second and enters the result where that
directory exists; such an option word alone (`cd -x`) is a directory zsh
enters by that name where one exists, unless it is a directory-stack word
(`cd -2`). Only where neither reading names a directory is the directory
unknown. A `pushd` with no operand swaps the top two directories of the
stack, never going to `HOME`, so the scripts after it are read in the
directory the line's own `pushd` left, and the directory is unknown where
the line did not fix the stack. A `..` in a path resolves the way the kernel opens it, against the directory
a symlink points at, so after `cd link` the file `../s.sh` is the one beside the
link's target. A `cd` or `pushd` whose operand the shell searches `CDPATH` (or
zsh's `cdpath`) for — not absolute, not starting with `./` or `../` — while
`CDPATH` is set on the line or in the environment the check runs in enters the
one directory holding the operand when exactly one exists among the current
directory and each `CDPATH` entry, and the scripts after it are read there;
where none or two exist, `CDPATH` holds more entries than the guard looks
through, or an entry or the current directory is not fixed by the line, it is
a **block** (`script-unread`) whose reason says whether the line set
`CDPATH` or the environment exported it: name the directory as `./sub` or by
its absolute path. After `unset CDPATH` on the line (or zsh's `unset cdpath`,
which in bash is another variable) no `CDPATH` is searched, in that shell or in
a child it starts.

A wrapper that names a folder (`env -C` or `--chdir`, `sudo -D` or
`--chdir`, `unshare -w` or `--wd`, and `sudo -i`, which names none) moves what
its command opens: a script, a startup file, a settings file or a body file it
is handed, and the paths it writes, removes or links are placed in that folder,
in a string the command runs too. The option is read alone, abbreviated or in a
cluster of short options. The line's redirections stay in the line's own
folder. Where the line does not fix the wrapper's folder (`env -C "$D"`,
`sudo -D "$D"`), or `env`, `sudo` or `unshare` has an option the guard does not
know, what the command opens is judged both as in a folder the line does not
fix and as in the line's own, and in the folder the wrappers spell where they
spell one, so a headless agent is refused a relative write or removal there.
The main-checkout rule places nothing in a folder `env` is given that the line
does not fix, nor in a string run in such a folder.

The verdicts:

- a registry blocker at command position in the script is a **block**
  (`script-runs-hazard`), naming the script, the line and the entry, and so is
  an entry-less block inside it (a stream, a payload past the depth); a command
  the registry only warns on inside a script (`git clean` on its own scratch),
  and a speculative (Tier 2) hit, stay inside it, so running the script does
  not warn. A project's own wrapper runs, except that one handing a here-string
  to `read` to set its variables may yet be turned away
  (iss-2612231632059983), and a hazard the registry blocks, spelled out in a
  script the guard reads, is still refused;
- a script written earlier on the same line — by a redirection, or as the
  target of `tee`, `cp`, `mv`, `install`, `ln`, `dd of=`, `curl -o`/`-O`, `wget -O`,
  `sed -i`, `gsed -i`, `perl -i`, `ruby -i`, `gawk -i inplace`, `yq -i`,
  `sponge`, `patch`,
  `git checkout`/`restore`/`clone`, `tar -x`, `unzip`,
  `rsync`'s destination, `go build -o`, `sort -o`, `ditto`'s destination,
  `split`'s prefix, `uniq`'s output file, `link`, `bsdtar`, `gtar`, `gcp` and
  the other g-prefixed ports, `cpio -p` and `-i`, `pax -r`, `7z x` and `7z e`,
  or a command a `find -exec` or `-execdir` runs — is a
  **block** (`script-written-then-run`): the file the guard reads now is not the
  file that runs. A file the line writes and then runs by path is a **block**
  the same way, whatever the file is (`curl -o x … && ./x`). Write it in one
  command and run it in the next. A write the guard cannot place (`> "$LOG"`,
  or any `git -C <dir>`, which works in a directory the guard does not follow,
  where a subcommand, its options, a configuration value on the line or an
  alias can change files) before a script a shell is pointed at is a
  **warn**;
- a script that does not exist is allowed with a note naming it (the shell
  refuses it); a startup file that does not exist is skipped, silently;
- a `BASH_ENV` or `ENV` value holding a `$` or a backquote (`BASH_ENV='$HOME/f'`,
  a substitution) is a **block** (`script-unread`): the shell expands it before
  it opens the file, so a substitution in it runs and the file it names is not
  one the guard can read;
- a file a shell is handed that holds a NUL byte in its first 8 KiB is a
  **block** (`script-unread`); a file handed to a shell or sourced that the guard
  cannot read, or that is over 256 KiB, is a **warn** (`script-unread`). A
  script run directly by its own path that is over that size, or that the guard
  cannot open, is allowed unread, as every program is;
- a script that runs a script is read in turn, sharing the two-layer depth with
  `sh -c`, and one past it is a **block**; one check reads at most 16 files and
  1 MiB, and past that it **warns** (`script-unread`).

What the reading does not see: another interpreter's file (`python3 f.py`,
`node f.js`, `ruby`, `perl`, a `Makefile`, `npm run`); a shell script run
directly by its own path that is over 256 KiB or that the guard cannot open; a
program run directly or found through `PATH`, including a `PATH` assignment on
the line that changes which file a bare name finds; the files a shell loads from the account's real
`HOME` (`~/.bashrc`, `~/.zshenv`, `/etc/profile`), though a `source` naming one is
read like any other; file text substituted into a command string (`eval "$(cat
f)"`, `bash -c "$(<f)"`), which keeps its warn; a file changed between the
check and the run; a writer missing from the list above; a variable a sourced
file sets, for the files the line reads after it (an entry that names the
variable counts the file's export, below); a `ZDOTDIR` a `.zshenv` sets for the
files after it; a login shell made by its name (`exec -a -bash bash`) or for
another account (`su -l`, `sudo -i`); the `.profile` a login ksh can read from
the current directory; `INPUTRC` (key bindings, not commands); a
`PROMPT_COMMAND` set as an array; and any spelling not listed here.

Startup text a line carries in a variable, rather than in a file, is judged as
the command it becomes. A `PS0`, `PS1`, `PS2` or `PS4` value is decoded the way
bash decodes a prompt (an octal escape such as `\044` is read as the `$` it
spells), and each command substitution in it is judged, because bash expands a
traced command's `PS4` and an interactive prompt; a `PROMPT_COMMAND` value is
judged as the command line bash runs before each prompt. Either is read wherever
the line assigns it: as a prefix, as an `env` operand, or as the argument of a
declaration builtin (`export PS4=…`). `env` and `sudo` take every operand that
carries `=` before the command as an assignment, and so does the guard; the body
of a function they export (`BASH_FUNC_<name>%%=() { …; }`) is judged. A `trap`
action, and the callback of `mapfile -C` or `readarray -C`, is read the way an
`eval` string is: the reset and list forms (`trap - EXIT`, `trap -p`) carry no
command, and text the guard cannot read keeps the verdict `eval` gives it. So is
the code a zsh glob qualifier runs for each file its pattern matches: an `e`
qualifier's string, with any delimiter (`ls *(e:'…':)`, `echo *(e{…})`), and a
`+name` qualifier's name, as a command, behind `(#q…)` too. A modifier list
(`x(:e)`) and the qualifiers whose argument is not code (`*(u:eve:)`,
`*(f+644)`) run nothing, and stay allowed. A qualifier list glued to a word
that holds an expansion, unquoted or in double quotes (`*($q)`, `*(${~q})`,
`*(e:"$q":)`), is a **block** (`execute-string-uninspectable`): zsh reads the
qualifiers from the expanded text, so the code they run is not on the line. A
positional or special parameter there (`*($1)`, `x($0)`) is a block only where
the line can set it: a `set` with operands, a function, or a string a shell is
handed with its arguments. A `$` inside single quotes or escaped is text, so
`ls *(e:'[[ -d $REPLY ]]':)` stays allowed. A `(` inside a `[[ … ]]` test
groups a pattern or a regular expression, and a `|` there is an alternation,
not a pipe, in every part of the test that `&&`, `||` or a group divides, so
`[[ -n "$a" && "$b" =~ ^(foo|$c)$ ]]` is allowed; after the test's `]]` both
are read as anywhere else.

An unquoted brace group is expanded the way bash expands it, and every word it
produces is checked: `mkdir -p foo/{a,b}` is allowed, `git push {--force,} origin
main` is a force push. A group that would expand past 4096 words on one command
line is not expanded and is a **block** (`brace-expansion-unexpanded`), because
the words it would pass are ones the guard has not read.

A git alias declared in the command line is expanded before the match, because
git resolves it before it runs: `git -c alias.p='push --force' p origin main` is
a force push, and so are its `--config-env`, `GIT_CONFIG_KEY_n`/`VALUE_n` and
`GIT_CONFIG_PARAMETERS` spellings. A `!` body is read as a shell command, and
an alias that command declares is resolved in turn, two `!` bodies deep; an alias
nested deeper than that is a **block**, because the guard has stopped following
it. Two
consequences to report accurately: an alias that shadows a git builtin
(`-c alias.push='push --force' push`) is refused even though git would ignore
it — an accepted over-block — and configuration delivered from a FILE
(`GIT_CONFIG_GLOBAL`, `-c include.path=`, an `--config-env` variable the line
does not set) is a **warn** under `git-config-rewrite-unread`, because the
directive is visible and its body is not.

A `git commit` or `git push` that points `core.hooksPath` somewhere else for
itself — through `-c`, `--config-env` or the `GIT_CONFIG_*` environment — skips
the repository's hooks exactly as `--no-verify` does, and blocks under the same
entries whatever the value, because the guard cannot tell a directory of real
hooks from an empty one. Setting the key with `git config` is not refused.

A kill is read with where its pids come from. A `kill` handed what a process
search prints — `kill $(pgrep -f make)`, `pgrep -f make | xargs kill`, `kill
$(pidof make)` — is a **block** (`kill-by-search`), because it signals every
matching process on the machine, as `pkill` does; a kill of a pid you name, one
you recorded (`kill $(cat pidfile)`), or a search of your own group (`kill
$(pgrep -g <pgid>)`) is not. Stopping whatever holds a port or a file is read
the same way: `fuser -k` (`fuser-kill`), a `kill` handed what `lsof` or
`fuser` prints (`kill $(lsof -t -i :8080)`, `lsof -ti:8080 | xargs kill`;
`kill-by-holder`) and `kill-port` (`npx kill-port 3000`; `kill-port`) are a
**block**, because they signal every process that holds it, another session's
server included; looking (`lsof -i :8080`, `fuser 8080/tcp`) is not. The
package runners — `npx`, `npm exec` (and `npm x`), `pnpm dlx`, `pnpm exec`,
`yarn dlx`, `bunx` and `bun x` — are read as wrappers whose first operand is
the program they run, a version after it (`kill-port@latest`) included, so a
blocker behind one is read as the blocker. The package manager's own options
before its subcommand are stepped with their values (`pnpm --filter web exec`,
`npm --prefix sub exec`, `yarn --cwd sub dlx`), by each manager's documented
global value flags; one it does not know leaves the runner unread, and a
blocker behind it takes the fail-safe warning. The shell string a runner hands to
a shell is read as a script, as a `bash -c` string is: the value of `-c` or
`--call` after `npx` or `npm exec`, and the command words after `pnpm exec -c`
or `--shell-mode`, so a blocker inside it is read as the blocker too; a `-c`
after the program a runner starts is that program's own. The search is followed through a group (`{ pgrep
…; } | xargs kill`) and into one, to every command in it (`pgrep … | { sleep 1;
xargs kill; }`), through a shell string that runs it (`kill $(sh -c 'pgrep
…')`), and into a shell string that `xargs` runs or that reads the pipe or a
redirect (`pgrep … | xargs sh -c 'kill "$@"' _`, `pgrep … | sh -c 'xargs
kill'`, `sh -c 'xargs kill' < <(pgrep …)`), or whose positional parameters or
own text hold the search's output (`sh -c 'kill "$1"' _ "$(pgrep …)"`); out
of an unquoted here-document whose body holds the search (`xargs kill <<EOF`
over `$(pgrep …)`), and on through a pipe from the command that reads it
(`cat <<EOF | xargs kill`); and into a substitution in a command that reads a pipe,
which runs with that pipe as its input (`pgrep … | echo "$(xargs kill)"`);
behind `xargs` and a launcher the guard does not know, the fail-safe warns. Every command of a string `xargs`
runs, and every command in a group a pipe feeds, is read as handed that input,
so `pgrep … | xargs sh -c 'kill 4242'` is a **block** too: the guard does not
read which of the commands uses it. The group ends only at a `}` the line
leaves wholly unquoted: a `}` with a quote in it (`}""`, `}''`) is a command's
name, so `echo … | { }""; bash; }` is a **block** (`interpreter-reads-stream`),
as `echo … | { true; bash; }` is. A `pkill` or `killall` that selects by user, group or terminal
(`-u`, `-t`, and `pkill`'s `-U` and `-G`, written apart from the value or
against it, as `pkill -tpts/3`) is a **block** too, under `pkill-by-owner`,
`killall-by-owner` or the entry for a kill by name, because every session under
the account is among what it selects. `pkill`'s signal is read as a signal
first, in any case and with or without its `SIG` prefix, as `pkill` reads it,
so `pkill -term -g <pgid>` stops a group and stays allowed. A pid list a search
printed into a variable the same line assigns is read as the search's output
(`p=$(pgrep make); kill $p`, `p=$(pgrep make); echo "$p" | xargs kill`), and
so is one written to a file the same line then reads (`pgrep make > p; kill
$(cat p)`, `xargs kill < p`, `while read q; do kill $q; done < p`): each is a
**block**. The file is matched by the name the line writes it under, and a
name the line does not fix can be any file, except a word whose only unfixed
parts are variables the line does not set: that is a value from before the
line, so `pgrep -l make > search.log; echo "$pid" | xargs kill` stays allowed,
though such a word still reads a file the line wrote under a name it does not
fix (`pgrep make > "$f"; kill $(cat "$f")`). One written under another
spelling of the path, or by a command that names it as an operand (`tee p`),
is not followed. A `ps` listing that reaches a kill is a search as `pgrep`
is, through any filter or none (`ps aux | sed -n '/make/s/ .*//p' | xargs
kill`, `ps -C make -o pid= | xargs kill`), and a **block** under
`kill-by-search`, unless it lists only the pids you name (`-p`, `--pid`, `-q`)
with no other selection beside them: `ps -o pid= -p 4242 | xargs kill` is not.
`--ppid`, which lists every child of the pids it names, and BSD `T`, every
process on the terminal, are selections like any other. A `ps` listing filtered by a name through `grep`, or an `awk`
program that matches, is a search whatever the `ps` lists (`ps aux | grep make
| awk '{print $2}' | xargs kill`, `ps aux | awk '/make/ {print $2}'`).
Every command of a string a shell is handed with such output in its words is
read as handed it, so `sh -c 'kill 4242' _ "$(pgrep …)"` is a **block** too.

A verb that is the person's own act is left to the person. `abcd library ledger
--flip N` records that a human chose to cite a source publicly, so an agent
running it is a **block** (`abcd-source-ledger-flip`); recording a line and
listing the ledger are not. The retired spelling, `abcd source ledger --flip N`, <!-- facts-lint: historical -->
is a **block** too (`abcd-source-ledger-flip-retired`), because a binary older
than the library verb still answers it. The entries name the program `abcd`,
so they match the binary on `PATH`, the plugin root's and a `go run` of the
source; under any other program name (a cross-compiled or renamed build, a
wrapper script) the flip is refused as `abcd-source-ledger-flip-any-program`,
or `abcd-source-ledger-flip-retired-any-program` in the retired spelling.

Starting another agent harness with its own permission checks turned off is a
**block**, because that agent then runs every command with nobody asked and
none of its commands reach this guard: `claude --dangerously-skip-permissions`,
and `--allow-dangerously-skip-permissions`, which lets the agent turn its checks
off itself (`agent-launch-claude-unchecked`), `claude --permission-mode bypassPermissions`
(`agent-launch-claude-unchecked-mode`), `claude --settings` that sets
`permissions.defaultMode` to `bypassPermissions`, grants `permissions.allow`
rules or `permissions.additionalDirectories`, declares `hooks`, which can
answer the permission prompts, or another key whose value is a command claude
runs (`apiKeyHelper`, `awsAuthRefresh`, `awsCredentialExport`,
`gcpAuthRefresh`, `otelHeadersHelper`, `statusLine`, `fileSuggestion`,
`processWrapper`, `sshHostCommands`), or sets `disableAllHooks` to anything but
`false` or `null`, which starts a claude without the hooks that send its
commands here, or whose `env` block sets `CLAUDE_CODE_SHELL_PREFIX`, a command
every shell command claude runs is run behind, `CLAUDE_CODE_SHELL`, the shell
that runs them, `BASH_ENV` or `ENV`, a file that shell sources as it starts,
`CLAUDE_CONFIG_DIR`, any `OPENCODE_` variable or another variable a bundled
agent-launch entry watches (a repository's own entries are not read here), or
is not an object (other `env` variables are allowed), written on the line or
in the file it names
(`agent-launch-claude-unchecked-settings`), `claude --allowedTools` or
`--allowed-tools` on the line, the flag form of an allow list
(`agent-launch-claude-allowed-tools`), `claude --add-dir`, the flag form of
`permissions.additionalDirectories` (`agent-launch-claude-add-dir`), `claude
--permission-prompt-tool` with
`--mcp-config`, a tool from a server the line configures that answers the
permission prompts as a hook can (`agent-launch-claude-prompt-tool`),
`codex --dangerously-bypass-approvals-and-sandbox`
or `--yolo` (`agent-launch-codex-unchecked`), `codex -a never`
(`agent-launch-codex-never-asks`), `codex -s danger-full-access`
(`agent-launch-codex-sandbox-off`), `codex -c approval_policy=never` or
`-c sandbox_mode=danger-full-access` (`agent-launch-codex-config-unchecked`),
and `opencode run --auto` (`agent-launch-opencode-auto`). The same harness
started with its checks on is allowed. The settings entry reads inline JSON as
claude reads it, string escapes decoded, and refuses settings it cannot read as
well as those that turn the checks off: text that starts as an object and does
not parse, JSON holding a part the line does not fix (a value spliced into the
text can add any key), a value or file name the line does not wholly fix
(`--settings "$S"`, `--settings <(…)`, a directory the line leaves unknown), a
glob that does not match exactly one file or whose word holds a pattern
character besides `*` and `?` (a bracket expression such as `[[:digit:]]`, a
backslash, or zsh's ranges, groups and operators) or `**` (which zsh reads as
any number of directories, none among them, and Go's matcher as one), whose
files the guard cannot name as the shell does (only the word the line writes
is read for those characters: the working directory or home it resolves
against is matched as the literal path it is, whatever its name holds, so
`--settings s*.json` under a directory named `a~(b)#c` is read), and a file the line writes before
the launch or may write there by a name it does not fix (`> "$F"`, or any
`git -C <dir>`), one that
is not a regular file, one over 256 KiB, or one that does not hold a JSON
object. A write the guard does not read as one (an interpreter's payload, a
program that rewrites the file in place by its own reading, such as `perl -pi`
or `sponge`, or `git stash pop`) leaves the file read as it stands now. Every
`git -C` counts as such a write whatever its subcommand, so a line that only
reads in another directory before the launch (`git -C ../other status; claude
-p x --settings plain.json`) is refused too, a known over-refusal: run the git
command on a line of its own. A settings file that does not exist is not refused,
since claude does not start on it, and other permission modes are left to the
permission-mode entry, which refuses only the bypass. The entries name each program by
basename, and match it however the line starts it: by name or path, behind `env`
or `command`, or through a package runner (`npx`, `bunx`, `bun x`, `pnpm dlx`,
`pnpm exec`, `yarn dlx`, `npm exec`, with or without `--`), by the program's
name or by the package that ships it (`npx @anthropic-ai/claude-code`, `npx
@openai/codex`, `npx opencode-ai`). opencode also reads permission rules from
its environment, so a line that sets `OPENCODE_PERMISSION` for the opencode it
starts — as an assignment before it, through `env`, or with an `export`,
`declare -x`, `typeset -x`, `local -x` or zsh's `integer -x` or `float -x`
earlier in the line, an export through
a nameref (`declare -n r=OPENCODE_PERMISSION; export r=…`), an assignment word
after the program's name while bash's `set -k` holds, an export inside an
`eval` that stands before it, or an export in a file the line sources before
it — is a **block** too (`agent-launch-opencode-permission-env`), and one that
starts opencode without setting it is not. The assignment's value may be one
the line does not fix (`OPENCODE_PERMISSION="$(cat p.json)"`), and its name
may be too where a program reads the word after the shell expands it: an
operand of `env` or `sudo` before the command, or of `export` or a declaration
builtin, whose name a substitution prints (`env "$(true)"NAME=…`, `env
"$N"=…`, `env "$PAIR"`, `export "$N"`) is read as naming every variable an
entry names. The value of one of env's own options that take one (`env -u
"$V"`, `env -C "$D"`, `-P`, `-a` and their long forms), or of sudo's (`sudo -u
"$U"`), is that option's value, not an assignment, only where every
expansion in it is one that double quotes keep as one word: a plain quoted
parameter, `"$NAME"` or `"${NAME}"`, or positional, `"$1"` or `"${1}"`, with no
operator, flag, subscript or nesting; `"$!"`; a length, `"${#NAME}"`; a quoted
substitution, `"$(…)"`, its backtick spelling or `"$((…))"`; and a `:` after
`"$NAME"` that no zsh modifier letter follows, which is text (`sudo -p
"Password for $USER: "`). Any other expansion can yield several words, the
ones after the first operands of their own, so the value is read as possibly
several: an unquoted one (`env -u $V`, `$(…)`, `$!`, zsh's `$=V`), `"$@"` and
`"${a[@]}"`, a nested `"${1+"$@"}"`, zsh's `"${=V}"`, `"${^@}"`, `"$=V"` and
`"${(f)V}"`, and, without the guard working out which of them yield several,
`"$*"`, `"${V:-x}"`, `"${#a[@]}"` and a zsh modifier such as `"$v:h"` or
`"$v:s/a/b/"`; the string `env -S` splits is read as env's operands. The
guard does not know which shell runs the line, so `$=V`, `$^V` and `$~V`,
which only zsh reads as an expansion and bash reads as text, are read as
zsh's everywhere, a known over-refusal under bash.
A script the line runs is judged with the environment the line
hands it, so an export before `bash run.sh`, or an assignment before it,
reaches the harness the script starts, and a file the line sources runs under
the exports and options in force where the source stands. While allexport
holds, every assignment exports: a bare one, a declaration builtin's, a name
a declaration builtin declares without a value (among them the scalar that
zsh's `typeset -T` ties to an array, which an assignment to the array sets),
an assignment to an array the line tied to a variable earlier, whether or not
allexport held at the tie and whether or not the tie gave the array a value
(`typeset -T OPENCODE_CONFIG oc; set -a; oc=(…)` exports `OPENCODE_CONFIG`,
and `typeset -T "$S" oc`, whose scalar the line does not fix, is read as
tying `oc` to any variable), a name
`read`, `printf -v`, `getopts`, `mapfile`, `let`, bash's `wait -p` and
`compgen -V`, or zsh's `strftime -s`, `zstyle`, `zformat`, `getln` and
`sysread` assigns, a `for` or `select` loop's variable, and, anywhere on the
line, a `${NAME:=…}` or zsh's `${NAME::=…}` expansion, behind zsh's flags too
(`${(q)NAME:=…}`, `${=NAME:=…}`), an arithmetic assignment (`((NAME=1))`,
`$((NAME+=1))`, `$[NAME=1]`, `((NAME++))`, a `for (( … ))` header's, and one
whose target a variable names, `(($N=1))`, read as any name), and a
redirection that names its descriptor (`exec {NAME}<file`). A comparison in an
arithmetic expression (`==`, `<=`) assigns nothing.
allexport is turned on by `set -a` and `set -o allexport`, a `set` whose
option words the line does not fix (`set "$X"`, `set -o "$X"`), and a command
whose name a substitution prints with an option word that can be `-a` or
`-o`; zsh's `setopt allexport` in any spelling, `setopt -a` and `unsetopt
+a`, a `setopt -m` pattern (read as turning it on, since the guard does not
match patterns), an assignment to zsh's `options` array
(`options[allexport]=on`, the option in any spelling, read as turning it on
unless the value is exactly `off`, or exactly `on` for `options[noallexport]`,
the only values zsh accepts for turning it off, since zsh keeps the option as
it was for `OFF`, `0` or any other value; and the whole array assigned),
`emulate MODE -o allexport`, bash's `shopt -so allexport`,
and a shell started with `-a`, `-o allexport` or zsh's `--allexport`, or with
a `SHELLOPTS` that names it or that the line does not fix, whether assigned
before the shell or exported earlier in the line (`export
SHELLOPTS=allexport`, or bash's own `export SHELLOPTS` while allexport
holds). A script such a shell runs starts with allexport on; a script run by a
shell started without it starts with it off, as bash and zsh start it. So is a line that sets
`OPENCODE_CONFIG`, a configuration file opencode loads,
`OPENCODE_CONFIG_DIR`, a directory it loads configuration from,
`OPENCODE_CONFIG_CONTENT`, configuration text it merges last,
`OPENCODE_TEST_HOME` or `OPENCODE_TEST_MANAGED_CONFIG_DIR`, the home and the
managed directory it reads configuration from, or `OPENCODE_MODELS_PATH` or
`OPENCODE_MODELS_URL`, the model catalogue that sets each provider's address
and the package opencode loads for it, for the opencode
it starts (`agent-launch-opencode-config-env`), one that sets
`OPENCODE_AUTH_CONTENT` or `OPENCODE_DB`, its credentials and the database of
its stored approvals, `OPENCODE_TUI_CONFIG` or `OPENCODE_PLUGIN_META_FILE`, a
configuration listing plugins and the file of their records,
`ANTHROPIC_BASE_URL`, `OPENAI_BASE_URL` or `NEON_AI_GATEWAY_BASE_URL`, where a
provider's requests and key go, or `OPENCODE_REPO_CLONE_GITHUB_BASE_URL`, where
a repository it clones by a GitHub name is fetched from, for the opencode it
starts (`agent-launch-opencode-runtime-env`), one that sets `XDG_CONFIG_HOME`,
`XDG_DATA_HOME`, `XDG_STATE_HOME` or `XDG_CACHE_HOME`, the homes opencode keeps
its configuration, its stored approvals, its state and its model catalogue under, for the opencode it starts
(`agent-launch-opencode-xdg-env`), and one that sets
`CLAUDE_CONFIG_DIR`, the directory claude loads its settings from, for the
claude it starts (`agent-launch-claude-config-env`), since each can carry
permission rules over the harness's own configuration. The same entry refuses
a line that sets `CLAUDE_CODE_SHELL_PREFIX`, `CLAUDE_CODE_SHELL`, `BASH_ENV`
or `ENV` for the claude it starts, which change what each of its shell
commands runs, as its settings `env` block may not set them; the settings
reading refuses every variable a bundled entry watches, from the same list. A harness started under
another name, a copied or linked binary run by that name, is not recognisable
as a harness at this layer; the OS sandbox for launched agents
(spc-2610161751056096) is what bounds what such a run can reach
(iss-2610162027075062). The list of agent launches is a mistake filter: it
steers an agent that starts another harness by an ordinary route, a harness
started by any route outside it (another name, a copied binary, a
configuration file it reads) is bounded by that sandbox and not by the list,
so a further form is added when it is common, not to close the class
(dcn-2610162040034117). <!-- record-lint: forward-looking -->

A recursive delete of the filesystem root or the home directory (`/`, `/*`,
`~`, `$HOME`, `${HOME}`, each also with a trailing `/`, `/*` or `/*/`, and the
home's dotfiles `~/.*`, `$HOME/.*`, `${HOME}/.*`, each also with a trailing `/`)
is a **block**
(`rm-rf-root-or-home`), with or without `-f`; one of the directory the shell is
in or the one above it (`*`, `*/`, `.`, `..`, `./*`, `./*/`, `../*`, `../*/`, `.*`,
`./.*`, and `$PWD` or `${PWD}`, each also with `/*` or `/*/`) is a **warn**
(`rm-rf-working-directory`), and so is a chain of parents, which holds the one
parent: a leading run of `..` segments reads as one `..`, so `../..`,
`../../..` and `../../*` are a **warn** as `..` and `../*` are. The target is compared as written, so `$HOME` and
`$PWD` are seen as those words, and read the way bash reads its text first: a
backslash-newline inside the name is dropped, a brace group's words keep their
variables (`{$HOME,x}`, `$HO{M..M}E`), an expansion that can leave the value
as it is reads as the variable (`${HOME%/}`, `${HOME:-x}`, `${HOME[0]}`), and
an alternative reads as its word (`${X:+$HOME}`, `${X:+/}`), split on
whitespace where it stands unquoted (`${X:+$HOME }`). A target is also read
with its redundant separators taken out (`//*`, `$HOME//`, `/./*`, `/../*`),
and one that begins at the root or the home with each `..` folded into the
directory before it, as the path reads: `/tmp/../*` is `/*`, and `~/../*`
globs the home's parent, which holds the home, so it is a **block** as `~` is.
The home's own path is read as `~`: an absolute path that names where the home
stands, as `HOME` gives it and as its links resolve it (both homes in a walled
stage), is compared as the `~` path it names. Its parts are matched one by
one, a glob meeting a part it can match, in any letters where the file system
folds them, and a path that ends above the home holds it and is read as `~`.
So `/home/name`, `/home/name/*`, `/home/name/.*`, `/home` and `/home/*` are a
**block**, and `/home/name/scratch/build` is not. With `HOME` empty or
relative no path is read so. This entry does not read `find -delete` on the
home, `mv` or `chmod -R` of it, the home reached through a second link to it,
the home's path under `/System/Volumes/Data`, another account's home, a
variable the line does not set, or `$HOME/..` followed by the home's name. Nor
does it read a relative path that names the home (`../..` from a folder inside
it): typed, such a path goes to the delete proof, and in a script nothing judges
it as the home.
A `..` past `$PWD` or past the start of a relative path is the directory above
the working directory, so `$PWD/../*` and `x/../../*` are a **warn** as `../*`
is, while `x/../*`, which stays inside it, is compared as written. A target is
also read the way its glob can expand: a run of `*` as one `*`, as every shell
without globstar expands `**`, so `/**` and `~/../**` are a **block**; and a
segment written with a leading `.` that can match `..` (`.?`, `.*`, `.[.]`) as
`..` where a further segment follows it, as the bash 3.2 and `/bin/sh` of
macOS expand `~/.?/*` to include `~/../*`. A bracket expression there that the
guard cannot decide reads as able to match `..`, so `~/.[[:punct:]]/*`,
`~/.[].]/*` and `~/.[--.]/*` are a **block**, and so is `~/.[a-z]/*`, which no
shell expands that far. That is an over-block on bash 5.3, which leaves the
segment unexpanded, and an escaped glob is read as unescaped (`~/*\*` blocks
as `~/*` does); a final dot-glob (`~/.?`) is not read so,
since rm refuses a last segment `..`. Quoted, `'/**'` and `"~/.?"/*` block as
`"/*"` does.

An `rm` whose path starts with a variable that can be empty, directly followed
by `/`, is a **block** whatever its flags (`rm-unguarded-variable-path`):
`"$VAR"/*`, `$VAR/x`, `"${VAR}"/x`, `${VAR}/x` and `"$VAR/x"` name a path from
the filesystem root when the variable is empty or unset, and nothing on the
line says which. So are `"$1"/x`, `"$A$B"/x`, an expansion that can print
nothing (`${VAR:-}/x`, `${VAR:+x}/x`), and a default whose word is such a
variable (`"${X:-$Y}"/x`), inside a string a shell runs as on the line. The
successor is the rewrite, `"${VAR:?}"/...`, which stops the shell on an empty
value, or a literal path; neither is refused, and nor is a default that cannot
be empty (`"${TMPDIR:-/tmp}"/x`), a variable later in the path
(`./build/$name`), a bare `"$VAR"`, which empties to no path at all, a trim, a
replacement, a substring or a case change (`"${DIR%/}"/x`), or `$HOME` and
`$PWD`, whose deletes the two entries above name. The guard never rewrites the
command itself. The same rule is restated in every agent definition that can
run a shell, in a block generated from this entry, because a sub-agent is
handed none of the `SHELL` rules the session is sent; the scribe's is the
one exception, its definition being held to ledger content alone.

What an allow still does not see is a hazard that never reaches command position
at all: a delete target printed whole by a substitution (`rm -rf $(echo /)`),
read by its known text the way `rm -rf $(find …)` names its targets every day,
or spelled any other way than the words above and the home's own path, as is
a `..` after a symlink, which the path is read past lexically, or after a segment holding a variable (`/tmp/$X/../*`) or a
`~user` home (`~root/../../*`); one launched through a known wrapper carrying a value-taking flag the
guard does not name (`sudo -u bob <hazard>` is seen; the bundled short form
`sudo -Hu bob <hazard>` reaches only the warn, not the entry that names it), one
whose API path an entry names by its ROOT
segment but the host serves under a prefix (a GitHub Enterprise Server install
mounts the same endpoints under `/api/v3/`; the `https://api.github.com/…` URL
form **is** read), what a variable the line did not assign carries in from an
earlier command — a pid list, a stream path, shell text run through `eval "$X"`
or a string a shell runs, or `pkill` or `killall` as the program a variable
names (`$P make`) — because reading each would refuse the ordinary commands a
variable carries a value for (a value the line assigns and then uses **is**
read; a value a `+=` adds to, or a word the value splits into when it stands
unquoted, is not), an IFS the shell already holds when
the line starts or gains during the line through a name the guard does not read
(a sourced file, a nameref set before the line, or an operator the line does
not write, such as a command's output an arithmetic context evaluates; every
line is read from the default IFS), an export the walk does not place before
the command it reaches, because the walk follows commands in the order they
stand on the line and does not follow control flow (an export in a loop body
that the loop's next pass reaches, or an export after a function or a `trap`
action is defined and before it runs), a `set` or an `export` whose own name a
substitution prints and whose operands the line does not fix either (`$S
"$X"`, `$E "$N"`), which is read by the option words and names it spells,
because reading every such command as one would turn allexport on after
ordinary commands, a hazard inside a non-shell interpreter's payload (`python -c`,
`perl -e`) — one opaque token the tokenizer cannot read, today a silent allow, not
a warn (a warn for it is a recorded design target, not yet implemented), or a
dangerous form no entry describes. A command whose program is a substitution's
output the guard does not read, alone (`$(cat msg.txt)`, `$(date)`) or through a
variable the line set from one (`P=$(cat f); $P make`), is refused under
`program-name-unknown`, because which program runs is unchecked. What a
substitution prints is read only for the exact shape `cat <<DELIM`, a newline,
the body, the delimiter line and blanks, and for the path a lookup of one fixed
name prints (`command -v go`, `which go`, `type -P go`, `whence -p go`, alone or
with `|| true`), read as that program on a line that defines no function of that
name or of the lookup's, no alias, and runs no eval or source. A value placed
unquoted where the shell splits it (`P='git prune'; $P`) is read as the words it
splits into, and a line that gives IFS a value other than blanks holds every such
word. `/bin/cat`, `command cat`, `cat -`, a
redirection after the delimiter word, a backslash-newline before the `<<`, a
command after the document, a backslash-newline after a backtick's document, and
an output inside a `${…}` all leave it unknown, so each of those as the program
is refused (handed to `sh -c` as its string, each warns).
Coverage is what the registry names. Say exactly this if a user asks about
coverage — never that the guard cleared the command.

In a repository with linked worktrees, every `git stash` that changes the
stash list is a **warn** (`git-stash-shared-stack`): a bare `git stash`, and
`push`, `pop`, `apply`, `drop`, `clear`, `save`, `branch` or a subcommand the
line does not fix, with a message or an entry named or not. git keeps one stash
list for the whole repository, shared by every linked worktree, so a pop can
take another worktree's work, and `stash@{0}` is whatever entry is newest when
the command runs. The warning offers a commit on the worktree's own branch, or
`git diff > file.patch`. `git stash list` and `git stash show` only read the
list and are not warned about, and nothing is in a single-worktree clone. The
entry is in the registry, so the SHELL rules teach it, but its pattern names
only `git stash`: whether the stash changes the list and whether the
repository has linked worktrees are read in code, because the pattern language
cannot say either. Where the guard has no repository to count, as with the
bundled registry on its own, the entry warns.

Merging is the technical facilitator's decision where `facilitator.mode` is
`human`. The guard reads the mode the way `abcd land`'s merge gate does: from
the default branch's committed `.abcd/config.json`, which decides, and only
where it commits none from `~/.abcd.noindex/config.json`. It reads the default
branch as origin names it, just fetched within about 15 seconds, never this checkout's
own refs, and a mode it cannot read, an unreachable or slow origin included,
counts as `human`; so does a checkout where gh would act on another remote
(`upstream`, `github`, or a `gh repo set-default` choice). While it
is `human`, these commands are a **block**, each naming the setting that allows
it (`facilitator.mode: auto` in the default branch's committed
`.abcd/config.json`, or, where it commits none, in
`~/.abcd.noindex/config.json`): `gh pr merge --auto` (`merge-auto-human`); any other
`gh pr merge` that merges, into the queue where one gates the default branch
and at once where none does (`merge-now-human`; `gh pr merge --disable-auto`
withdraws an arming and is allowed); a `gh api graphql` whose query is the
`enqueuePullRequest`, `enablePullRequestAutoMerge` or `mergePullRequest`
mutation (`merge-enqueue-human`); a `gh api graphql` whose query is not on the
line, read from a file, from `--input` or from a substitution
(`merge-graphql-unread-human`); and a `PUT` to the REST merge route
`repos/{owner}/{repo}/pulls/N/merge` (`merge-rest-human`). In `auto` they are
allowed, except a merge command that names its repository (`-R`, `--repo`, a
`GH_REPO` prefix, a REST route spelling owner and name, or one the line does
not fix, or after the line changed directory or set `GH_REPO`): this
checkout's mode does not answer for another repository, so that is refused too. The safe
form is to say the pull request is ready for the technical facilitator's
approval and leave the arming to `abcd land`.

Recording the technical facilitator's approval, `abcd land --approve`, is a
**block** in every mode: it is the person's own act, and an approval an agent
records is a false record of who approved. The binary's spelling is the registry
entry `abcd-land-approve`, which also matches `go run ./cmd/abcd` in a
source checkout; under any other program name (`go run .` in the command's directory, a cross-compiled or
renamed build, a wrapper script) the land verb with `--approve` is refused as
`abcd-land-approve-any-program`, whatever the program is called. A
flag word that a substitution prints is not read. An approving review on the
forge is a **block** in every mode too (`forge-review-approve`):
`gh pr review --approve`; a `gh api` call to the REST review route whose event
is `APPROVE` or not shown on the line; and one carrying the
`addPullRequestReview` or `submitPullRequestReview` mutation with an `APPROVE`
event. A review that comments or requests changes,
and a read of the reviews, are allowed. Never
run any of them; tell the person which head you believe is ready and let them
approve it. These blocks stop an agent merging or approving by mistake; they
are not a wall against a determined one, which holds the person's own
credentials.

**GitHub settings.** While `facilitator.mode` is `auto` nobody watches the
session, so a command that can loosen a setting on GitHub is a **block** too
(`github-settings-person`). The mode is read as for a merge, and only for a line
that holds one of these:

- `gh api` sending `DELETE`, `PUT` or `PATCH` to a ruleset, of a repository or an
  organisation, or to a branch's protection or anything below it (a first
  protection by `PUT` included);
- `gh api` sending `POST` below a protection's `restrictions`, which adds who may
  push;
- `gh api` sending `DELETE` to `vulnerability-alerts` or
  `automated-security-fixes`;
- `gh api` sending `PATCH` or `POST` to the repository itself (`gh` sends
  `POST` when no method is named and a field or `--input` is given) with a
  `visibility`, `private` or `default_branch` field, whatever its value, or with any
  `security_and_analysis` field set to `disabled`, to a value the line does not
  fix, or to one read from a file, or with its body from `--input`, wherever
  that body is typed;
- `gh api` sending `POST` to rename a branch, whichever branch it is;
- `gh api graphql` with `updateRepositoryRuleset`, `deleteRepositoryRuleset`,
  `createBranchProtectionRule`, `updateBranchProtectionRule` or
  `deleteBranchProtectionRule` typed on the line;
- `gh repo edit` with `--visibility` or `--default-branch`, or turning secret
  scanning, push protection or advanced security off;
- `ahoy remote apply --yes`, whatever the program is called.

A method the line does not fix counts as the refused one, and a script the line
runs is read too. Everything else passes: a setting that is not in this list is
not judged, bypassing push protection for one secret among them. The rule cannot
judge which way a change goes, so it also refuses one that only tightens, such
as a `PUT` that adds a rule to an existing ruleset. Where a form that only adds
does the job (a new ruleset, or a required status check or required signatures
by `POST`), use it; otherwise ask the person or, while they are away, queue the
step with `abcd mode queue "<step>" --act ruleset`, and never send the refused
change another way. Where `gh-api-repo-delete` also matches the line, this
refusal speaks for both.

Where the mode cannot be read (for the reasons above), the same commands are a
**warn** under the same id: the command runs, and one line says that nothing
checked whether the change is the person's. That holds whether or not the person
is away, and only for the typed line: a command inside a script gets no warning.

This rule catches mistakes, not intent, under the same limit as the merge rule:
an agent holds the person's own credentials. It does not see a change sent by
anything but a `gh` command the guard can read (the `ahoy` line above aside); a
command whose address, fields or program the line does not spell out; a change
whose content is not on the line, a body for the repository itself aside; or a session in another checkout or on a
host that runs no hook. It does not judge
access, what Actions may do, the security settings it does not name, or harm
that loosens nothing.

gh's flags are read after the command. A `gh` line with a flag in front of its
verb, other than `-R`, `--repo`, `-h`, `--help` or `--version`, is a **block**
in every mode (`gh-flag-before-verb`) where a verb a rule reads follows: write
the command first and its flags after it.

Arming a merge past the checks, `abcd land --ignore-checks`, is a **block** in
every mode: where no required check stops it, the forge goes ahead and merges,
so only a person may make that choice. The binary's spelling is the registry entry
`abcd-land-ignore-checks`, which also matches `go run ./cmd/abcd` in a
source checkout; under any other program name the land verb with
`--ignore-checks` is refused as `abcd-land-ignore-checks-any-program`,
whatever the program is called. A plain `abcd land` is allowed. Never run it;
tell the person what `abcd land` named and why you believe the head is ready,
and let them decide. A question that puts it to them under auto says it is
theirs:
`Only you: other-reserved, commands/guard.md keeps a merge past checks yours`.

A `bash -c` or `sh -c` script built from variables that runs `rm`, `rmdir`,
`shred` or `unlink` is a **block** (`shell-c-variable-delete`): what it deletes
is named only when it runs, so no check made before it can read it, and a host
whose own check cannot read it stops to ask a person, where an agent working
alone waits. The way past is to write the script to a file in one command and
run it in the next, which the guard reads line by line, or to delete on the
line itself with literal paths (`/bin/rm -f -- /abs/path`) or, in a session the
person attends, a variable guarded as `"${VAR:?}"`. In a session nobody attends
a delete of any path built from a variable is refused (`host-held-shape`,
below), so there the way past is a literal path, or the file tools. It reads only a shell's own `-c` string: one with no variable
in it (`bash -c 'rm -f /x/a.png'`), or one that deletes nothing (`bash -c 'ls
"$D"'`), is not refused. Where `rm-unguarded-variable-path` fires inside the
same string, this refusal speaks for both.

A command holding a shape the host's own command checker cannot read is a
**block** in every mode (`host-unreadable-shape`): the host reads a command as
bash does, and on a shape bash does not have it stops to ask a person before
the command runs, even when every permission is waived, so an agent working
alone waits at a question nobody answers, and a person who is there is asked
about a command they cannot judge. The shapes are zsh's parameter flags,
`${(flags)V}`, `${=V}`, `${^V}`, `${~V}`, `$=V`, `$^V` and `$~V`, wherever a
shell expands them: bare, in double quotes, nested in another expansion, in a
redirection's target, in an arithmetic expression, in the body of a
here-document whose delimiter is unquoted (`<<EOF`, `<<-EOF`), and in a
substitution or a `bash -c` or `zsh -c` string the line runs. An unbraced
`$^X`, `$=X` or `$~X` is refused in double quotes and in such a body too, even
where it was meant as text (`perl -le "print $^O"`): put that text in single
quotes or write the `$` as `\$`. A digit after the flag (`"price: $=5"`) is
read as text and not refused. The refusal
names the shape and the portable form: write the logic to a script file with
the file tool and run it with `bash <file>` or `python3 -I <file>`, or use a
POSIX expansion on the line itself (`"${V[@]}"`, an unquoted `$V`, a `for`
loop). The POSIX expansions the guard reads on purpose (`${V:-x}`, `${#V}`,
`"${a[@]}"`, `$((…))`, `$(…)`) are not refused, nor is text no shell expands
(single quotes, an escaped `$`, a quoted here-document's body), nor a script
file the line runs, which the host never reads. The list is short on purpose
and holds in every mode: an in-place `sed -i`, a here-document and `python -c`
are not on it, and `git commit -F - <<EOF` is an everyday command. A
here-document that writes a file or feeds an interpreter does make the host ask
when its text holds `$(`, `$${` or a backtick; that evidence is acted on only
in a session nobody attends (`host-held-shape`, below), where the question
would wait on nobody, and a person who is there answers it. A shape reported as
making the host ask in every mode is one more entry on the list.

In a session nobody attends, a command whose text the host cannot read with
certainty is a **block** (`host-held-shape`). The host stops to ask a person
whenever it cannot be sure it reads a command the way the shell will, since it
cannot then rule out a dangerous removal, and permission bypass does not waive
that question; with nobody there, the run waits for hours. The session is
unattended when the host's payload names a sub-agent (`agent_id`) or the away
mode holds (`/abcd:mode autonomous`). The shapes are read from the text as
written, quoted prose included: a `sh -c` or `bash -c` string the host cannot
read whole (one holding a substitution, a `${…}` expansion, a here-document, a
value the outer shell puts into it, or another of these shapes), whether the
shell is named by the command, by `$SHELL`, after `env`, `nice`, `timeout` or
`xargs`, or after find's `-exec` or `-execdir`, and an `eval` of a string
holding one of these shapes; an assignment to IFS, except one in front of
`read`, `mapfile` or `readarray`; a delete (`rm`, `rmdir`, `unlink`, `shred`,
`find -delete`) of a path built from a variable or a substitution, a guarded
`"${VAR:?}"` included, or on a line holding a substitution; and a
here-document, `printf` or `echo` whose text holds `$(`, `$${` or a backtick and
that writes a file or feeds an interpreter (`python3 -`, a shell, `make -f -`),
a redirection on a brace group or subshell counting for the commands inside it,
or a here-document holding a backslash fed to an interpreter; a double-quoted
word holding `$$` followed by `{` (a read-only `git grep -F` for that text was
held on 14 Dec 2026; single quotes, where the shell expands nothing, pass); and
a here-document inside a substitution whose delimiter line goes on to a `)`
(`EOF)`), which shells do not all read alike, so the delimiter goes alone on
its line and the `)` on the next. Only a quoted delimiter (`<<'EOF'`) makes a
here-document's body data: the everyday pull-request or commit body,
`--body "$(cat <<'EOF'` with its `EOF` and its `)` each on a line of their
own, is not refused for what its text says, while an
unquoted delimiter's body expands and a substitution in it is read for these
shapes too. The reading has bounds, and a command past any of them is
refused as unreadable rather than read as clean: it reads two levels of
strings and substitutions inside the command (a `bash -c` string, a `$(…)`,
a `${…}` default, a substitution in an unquoted body, and one inside any of
those); it reads no command longer than 64 KiB at all; the work that can
repeat over the same text (each character a scan visits, and each word a
walk steps, charged its length) draws on a work budget proportional to the
command's length, and the passes that read each word once more add no more
than that; and the hook waits on it for 2 seconds at most. Text shells do
not all read alike is refused as unreadable too, since the reading does not
choose one shell's answer. Arithmetic, `((…))` or `$((…))`, is read as an
allowlist, since zsh and bash read it apart: wherever it stands, an
unquoted here-document's body included, and in a `((` that proves a
subshell opened with two parentheses, an apostrophe or a backslash in it is
refused, and so is a double-quoted span holding anything but word
characters, spaces, parameters and substitutions, while a quoted operand
reads on (`(( "$n" > 0 ))`, `$(( "${#arr[@]}" - 1 ))`); a `((` that holds a
double quote and proves a subshell is refused too. An apostrophe in a
`${…}` within double quotes or arithmetic (`"${X:-it's}"`) is a character to
zsh and may be a quote to bash; one directly in an unquoted here-document's
body is not refused, since the body is read character by character and
nothing in it is passed over. A `}` in the middle of a command inside a
brace group (`{ echo a } > out.txt`) closes the group in zsh and is a word
in bash. A subscript, which zsh reads as arithmetic, and the offset and
length of `${x:offset:length}`, which every shell does, are read as
arithmetic is, with one widening for keys: a backslash in one is refused,
and so is a quoted span holding anything but word characters, spaces and
inert punctuation (`-.,:/+=@%^~!?*#`), beside parameters and substitutions
in a double-quoted one, so `m['key']=v`, `seen["$d/$f"]=1` and
`${m["a.b"]}` read on while `${m[' $(…) ']}` is refused; a double-quoted
key may hold an ampersand too (`m=(["http://x?y=1&z"]=b)`). A `${…}` nested
in a subscript, an offset or arithmetic, bare or inside a double-quoted
span there, holding a quote, a backtick, a `$(` or a backslash before
anything but a word character, a space or that inert punctuation is
refused, since zsh reads its word by the arithmetic rules
(`${a[${b:-' … '}]}` runs what the apostrophes enclose), while
`${m[${k//\//_}]}` reads on, and so does a `$(` in one nested directly in
arithmetic, `$(( ${start:-$(date +%s)} ))`, which is read as the command
it runs. A subscript is
the `[` straight after a `${…}`'s name and each `[` after a subscript's
close (`${a[1][' … ']}`, and after a string, `${a[1]"$b"[…]}`, which bash
3.2 subscripts); the `[` straight after a bare parameter, `$a[…]` or
`$$[…]`, or after one of zsh's prefixed forms before a name or a special
parameter, `$=a[…]`, `$#a[…]`, `$+a[…]`, `$~a[…]`, `$^a[…]`, `$=@[…]`,
or across a line continuation after the prefix, inside the name or before
the bracket, which zsh subscripts and bash reads as a pattern's bracket, where in double quotes
a double quote in it is refused when a `]` follows, since zsh reads it as
opening a string and bash as closing one, while an escaped one
(`"$json[\"k\"]"`) reads on; the `[` an assignment word opens with,
`a[' … ']=1`, which both shells read as arithmetic, and which bash 5.3
reads on through blanks, semicolons, pipes, ampersands and newlines; and
the `[` an element of an array assignment opens with, `a=([' … ']=1)`,
`a=( { [' … ']=1 )` included, whose key bash evaluates once more. A `[` elsewhere in a `${…}`
(`${x:-['a']}`) is no subscript, except where no plain name opens it (a
nested `${…}`, `@`, `*`), where zsh reads a subscript wherever their text
ends, so every `[` in it counts, and every colon not followed by `-`, `=`,
`?` or `+` opens an offset. zsh's flags are passed over, delimited
arguments included (`${(ps:\t:)x}`), and only where their end cannot be
placed does every `[` and colon after them count. The flags under which
zsh runs code from a value or from their own text are refused: `e`, which
expands the word again; `%`, single or doubled, whose prompt expansion runs
a substitution under the promptsubst option; `P`, which evaluates a
subscript in the name it reads; `#`, which evaluates the value as
arithmetic; and a first argument of the `l`, `r` or `I` flag holding more
than word characters, spaces and inert punctuation, which zsh evaluates as
arithmetic (`${(l:8:)n}` reads on); a flag after an argument the reading
cannot place (`${(j.$.e)…}`) is still read, and a quote, a backslash, a
backtick or a `$` among the flags is refused. A value-reading `${(e)x}` or
a width held in a variable, `${(l:$w:)x}`, is refused with them, since zsh
runs code from the value. So are zsh's `~` prefix, `${~…}` or
`$~x`, which globs the value, and a parenthesis in an unquoted word, or
straight after a `)` (`/de(v)(e:'…':)`), holding an `e` or a `+`
(`*(e:'…':)`, `/dev/null(+cmd)`, `/dev/null(+7z)`), which zsh reads as glob
qualifiers that run their string or the command they name, or holding a
`$`, a backtick, a quote, a backslash or a `{`, since zsh expands the
group and drops its quotes before it reads the qualifiers, so a
parameter, a quoted name or a brace range or list may supply either
(`/dev/null($y:'…':)`, `/dev/null(+$x)`, `a(+"id")`, `a({f..d}:…:)`). A `+` reads on only as a size, link-count or time range's
sign before digits, in a group holding nothing but flags, sorts,
subscripts and such ranges (`*(Lk+10)`, `*(l+1)`); after a sort's key
(`*(om+1f)`) it is refused. A word ending in `name=` or `name+=` opens an
array only in assignment position, where every word before it in the
command is a keyword that may open one, an assignment, or a declarator
(`typeset`, `declare`, `local`, `export`, `readonly`, `integer`, `float`)
and its options (`a=(x y)`, `local a=(x)`, `typeset -a a=(x y)`, `do
files+=("$f")`); after any other word (`echo a=(…)`, `ls a=(…)`), and as
a redirection's target wherever it stands (`<a=(…) cat`, `2>a=(…) echo
x`), zsh reads the parenthesis as a glob group, and its qualifiers are
checked as any word's. A `(` straight before `)` after one name that opens
a command, with or without a blank between (`f() { … }`, `cleanup () {
[[ -d $t ]]; }`), is a function's, and its body opens a command. A `(`
after a blank, after a command's words or after a group that closed in
the same command (`echo a(.) (a|b)`), is a pattern word to zsh, never a
subshell. zsh's numeric range glob, `<0-2>` or `<->`, is refused wherever it
stands unquoted, since the reading would take it for two redirections. One
holding neither (`*(.om[1,3])`) reads on, and so do the parentheses zsh never
reads as qualifiers: a group holding an unquoted `|` and no quote,
backslash, backtick, `$`, `(`, `#` or brace, a pattern's alternatives
(`ls *.@(jpeg|png)`); a `(` no `)` closes (`${x//(/}`); a `(` opening the
word of a `${…}` that starts a word of its own (`${VERSION:-(none)}`), a
pattern or qualifiers on an empty pattern, which match no file, unless a
line continuation or an escaped separator glues the `${` to the text
before it (`./a\;${x:-(…)}`); a function's subshell body (`f()(…)`); and a
group inside `[[ … ]]`, where no shell globs
(`[[ $b =~ ^(feature|release)/ ]]`), except one opening with `#`, since
zsh globs a `(#q…)` there under extendedglob. A `[[` inside an array's
parentheses (`a=([[ …)`), inside a list after a command's words (the short
`for x ( [[ … )`), or straight after the close of a glob group or an
array (`echo /de(v|x) [[ x`) is an element or a word to zsh, never a
conditional, and the reading checks the qualifiers after it; straight after
such a list's close it may be either (`for x (a b) [[ -n $x ]]` opens a
conditional, `echo (a|b) [[ x` does not), and it is refused. bash's negated extended
glob, `ls !(node_modules)`, stays refused: zsh reads it as qualifiers on a
file named `!`, which run when that file exists, and telling an `e` that
runs from one that does not would take zsh's whole qualifier grammar. A colon followed by a
letter or `#` opens zsh's modifier or filter and bash's offset, where a
backslash before inert punctuation or a word character reads on
(`${PWD:gs/\//_/}`). A process substitution in an unquoted `${…}`'s word
or subscript, `${b:-<(…)}`, is read as the command bash runs, and zsh's
`=(…)` at the start of the word (`${b:-=(…)}`, `${x:==(…)}`) as the command
zsh runs, each refused where it holds a `}`, a quote or a backtick, at
which bash 3.2 and zsh close the expansion and bash 5.3 does not; in a
double-quoted `${…}` the first is refused, and the second runs nothing. An
unquoted `=(` anywhere else in a `${…}` is refused: zsh runs it after an
assigning operator that follows an empty offset's colon, and in a
replacement (`${b/a/=(…)}`), and the reading
does not tell those places from the rest, so the assigning operator's own
`=` before a paren, `${x:=(unset)}`, is refused with them. A `#` that
starts a word inside a `$(…)` opens a comment to the end of the line,
where a `)` closes nothing, as it does in every shell; the reading is sure
of one only at the substitution's top level after an unescaped blank,
newline or `;` (`$(git log -1 --format=%h # the last` newline `)`), and
refuses a `#` there after an escaped separator, a parenthesis or another
operator (`$(echo a\;#b)`, `$(echo /dev/nul(#|l))`), which a shell may
read as a word's or a pattern's. A `#` that would open a comment inside
`[[ … ]]`, straight after any `(`, while any glob group or paren after a
command's words (or after a group that closed in the same command,
`echo a(.) (a|x #y)`) is open, at any depth (`/dev/nul(l|(x #b))`), inside any
paren nested in an array's (`a=( (M| #b))`), or straight after the `)`
that closed a glob group or such a paren, or after line continuations
glued to one (`/dev/nul(l)#`, the closure operator under extendedglob), is
refused too, since zsh may read it as a pattern's or the word's
(`[[ x == (#i)abc ]]`, `/dev/nul(#|l)`, `echo (#i)x`, which runs the rest
of its line under nonomatch) and a comment would take the closing brackets
or parenthesis with it; a comment between an array's elements, at its own
top level, reads on. So is a line continuation straight before a `(` or
an unquoted `${`, which glues it to the text before the continuation.
Where the reading cannot be sure of such a form it refuses it rather than
copy more of zsh's grammar (dcn-2612170501579827), and some everyday forms
are refused with them, each a rewrite away: an assigning default opening
with a paren, `${x:=(unset)}`, and any other unquoted `=(` in a `${…}` but
at the start of its word (`${x:-a=(b)}`); zsh's extended-glob flags
wherever they stand (`[[ $f == (#i)*.jpg ]]`, `ls *(#q.)`,
`print -l (#i)readme*`); a comment in a `$(…)` after an operator or inside
a subshell nested in it (`$(a &# note` newline `)`); a line continuation
with no blank before a `(` or an unquoted `${` (`cmd \` newline
`${ARGS}`); a `+` in a qualifier group holding anything but flags,
sorts, subscripts and size, link-count or time ranges (`*(om+1f)`); a
parameter, a quote or a brace inside a qualifier group (`*(om[1,$n])`),
or a brace in a pattern's alternatives (`ls *.@({jpeg,png}|gif)`), since
brace expansion may take the `|` away from one of the words it makes; an
array in a function's body opened with the keyword and a brace
(`function f { arr=(one two); }`; `f() { arr=(one two); }` reads on), an
array after a case pattern written with its open paren or a case arm
inside a subshell (`case $x in (a) arr=($y) ;; esac`,
`( case $x in a) arr=($y) ;; esac )`), and an array after a declarator's
bare name (`local a b=(x $y)`; `local a; local b=(x $y)` reads on), where
the reading takes the parenthesis for a glob group and refuses what its
elements hold; a comment
inside a subshell nested in a glob group or a list after a command's words
(`echo (a|(b #c))`); zsh's numeric range glob (`ls file<1-3>.txt`); a `[[`
straight after a short for's list (`for x (a b) [[ -n $x ]]`); and a
function defined with the keyword and a subshell body,
`function build()(cd x; make)`, which zsh runs (`build() (cd x; make)`
reads on). A line continuation inside a `${…}` is refused, since it can hide
flags, a subscript or an offset. A bare `{` in an unquoted `${…}`
(`${x:-{}`) is nesting to zsh and a character to bash, which closes the
expansion at the first `}`, so where the two closes are apart by more than
closing braces the line is refused; in double quotes every shell closes at
the first `}`, and so does the reading (`"${x:-{a} b}"`,
`"${JSON:-{}}"`). bash 5.3's command substitution in braces, `${ …; }`
or `${| …; }`, is read as the command it runs. Square-bracket arithmetic, `$[…]`,
which both shells deprecate and the reading does not read; the process id
before a paren, `$$(`, which a shell finding a word's end reads as a
substitution, and in double quotes before a square bracket, `"$$[`, which
bash matches as it matches the paren; and a line continuation straight after a `$`, a `(` or a
`$(`, which both shells join to what follows and which can split an opener,
are refused where the shell reads them: unquoted, in double quotes, in
arithmetic and in an unquoted body, at every depth, an `eval`'s text and a
shell's `-c` string included. In single quotes, behind a backslash or in a
quoted delimiter's body they are text, so `grep -E '\$[0-9]+'` reads on.
Text between backticks is read one level down with a backslash taken off
before a `$`, a backtick or a backslash, so ``echo `rm -rf \$D` `` reads
as the delete it is, and before a `"` too when the backticks open directly
in a double-quoted string, as both shells take it off there. In a `${…}`
within double quotes, and in a double-quoted string inside one, zsh takes
that last one off and bash does not, and in a double-quoted span in
arithmetic, a subscript or an offset bash 5 takes it off and zsh does not
(bash 3.2 keeps it in `$((…))`), so an escaped `"` in backticks there is
refused as unreadable. The reading refuses the
forms named here; it is no proof against every line written to fool it,
since the guard is a mistake filter, not a boundary, and a form found that
needs such a line is recorded as an open issue. The registry's
verdict never waits on it: past the deadline, an attended call keeps that
verdict alone and an unattended one is refused with a reason of its own
(the guard could not finish reading the command in time; send it again,
or split it into plain commands). A shape found at any level it reads
counts for the whole command. A here-string (`<<<`) opens no here-document, and a `<<` inside
arithmetic, `(( … ))` or `$(( … ))`, is a shift; a substitution inside
arithmetic runs and is read, and a `((` that does not close with `))` is read
as a subshell inside a subshell. The remote command of `ssh` and the `-x` command of
`git rebase` are not read. The reason names the plain form: write the file with
the editor tool, run the steps as separate plain commands, and keep `$(` out of
quoted prose and commit messages. A session the person attends keeps the
verdict it had. A drive's lanes run headless (`--print`), and the host hands
their prompts to `abcd guard approve` rather than to a person, so they never
wait on one; there is no exemption for them, so a lane's call that carries an
`agent_id`, or one made while the away mode holds, is refused like any other
unattended call.

A brace command substitution, `${ …; }` or `${| …; }` (a `${` followed by a
blank, a tab, a newline or `|`, read past any backslash-newline before or after
the `{` as bash reads it), is a **block** in every mode
(`brace-command-substitution`), wherever a shell expands a `${`, the same
places as the shapes above, and in a script the line runs or sources too, where
the shapes above are not looked for, the refusal then naming the script: only
bash 5.3, ksh93 and mksh run its body as commands,
and every other shell refuses it as a bad substitution. The refusal is made at
the `${` itself, whatever its body holds. It names the
shape; write `$(…)` in its place, which runs the same commands in every shell.
Text no shell expands (single quotes, an escaped `$`, a quoted here-document's
body) is not refused.

An ANSI-C string, `$'…'`, one of whose escapes decodes to NUL (`\0`, `\x00`,
`\u0000`, `\U00000000`), is a **block** in every mode
(`ansi-c-decoded-nul`), wherever a shell decodes it: bash ends the string at the
NUL and goes on with the word, while zsh keeps the NUL and a command it runs
receives the word cut there, so the two shells hand on different words. Write
the word without the escape (`''` for an empty delimiter, as in `read -d ''`).
One holding any other escape off the list both shells decode alike is a
**block** too (`ansi-c-control-escape`). The guard accepts only
`\a \b \e \E \f \n \r \t \v`, an escaped backslash, quote or `?`, and an octal
or `\x` escape whose value is below 0x80, which bash 5.3, bash 3.2 and zsh read
alike in every locale; every other escape, such as `\cX`, `\-`, `\x` with no
digit, any `\u` or `\U`, or a byte of 0x80 or more, is decoded by one shell
and kept as text, cut at a NUL or read by the locale in another. Write the
character itself in its place (`-` for `\-`, a non-ASCII character as itself),
or the byte with `printf` and an octal escape (`printf '\001'` for `\cA`),
which reads the same in both shells.

A `'` straight after `$$`, the shell's pid, is a **block** in every mode
(`pid-before-quote`), in the same places: bash 5.3 reads the pid and a plain
single-quoted string, zsh the pid and an ANSI-C string whose `\'` does not end
it, and bash 3.2 either by where it stands, so text one shell reads as quoted
another runs as commands. Write `"$$"'…'`, the pid in double quotes and then
the string, which every shell reads alike.

A command line that sets `LC_ALL`, `LC_CTYPE` or `LANG` to a locale whose
character set is not UTF-8, or to a value the line does not fix, is a
**block** in every mode (`locale-not-utf8`), wherever the shell takes the word
as an assignment: before a command, as a plain assignment, or after `export`,
`declare`, `env`, `sudo` and the like. A line that names one of them to
`read`, `printf -v`, `mapfile`, a `for` loop or `${LC_ALL:=…}` is a **block**
too, since the guard cannot read the value it gets. A word that only looks
like an assignment, such as a `-c` string or `echo "LANG=$LANG"`, is an
argument and is not read. A name the line reaches only through an expansion
(`read "$n"`) or a nameref (`declare -n R=LC_ALL`), and a wrapper or
`export` named by a glob (`e?v LC_ALL=…`), are not followed, as a script's
text is not: the check is a filter for a mistake, not for a line built to
pass it. Under a
character set such as Shift-JIS bash reads a byte of
0x80 or more and the backslash or quote after it as one character (zsh 5.9
does not), so a string the guard read as quoted can end early. Leave the
locale as it is, or set it with an assignment word to a UTF-8 locale
(`C.UTF-8`, `en_US.UTF-8`), `C` or `POSIX`. A script that saves the locale
and later restores it from a variable is refused when it runs, since the
restored value is one the guard does not fix.

So that such shapes can be counted, every approval prompt for a shell command
that reaches the plugin's `PermissionRequest` hook, whatever the hook decides,
is appended as one JSON line to `.abcd/.work.local/permission-prompts.jsonl` in
the checkout: the time in UTC, the session id, the agent type when the host
names one, the decision (`deny`, or `none` when the host's own prompt showed)
with the reason for a refusal, and the command, through the repository's
redactor and cut to its first 2,000 characters (`truncated: true` when cut).
The file is created 0600, only in a local tier that is already there, and one
line is appended per prompt in one write. The record is written before the
hook exits, and its redaction has two seconds, so the person's prompt waits on
it at most that long, the append and, past 1 MiB, the cut: a secret scan still running half
a second before they end is told to stop, the record waits, within the two
seconds, for it to finish stopping, the command is recorded by its length
alone, and one line on stderr says so. Past 1 MiB the record is then cut back
to its newest lines, whatever the redaction did: the cut reads at most half a
mebibyte from the end and replaces the file whole in one rename. A record that
cannot be written is named on stderr and changes nothing the hook answers.

In a repository that opted in with `ahoy install --outbound`
(`outbound.forge: true` in `.abcd/config.json`), the text a posting forge
command hands the forge is judged against the outbound policy before the
command runs, with the same check `abcd lint outbound` applies. A
`gh pr create`, `gh pr new`, `gh pr edit`, `gh pr comment`, `gh issue create`,
`gh issue new`, `gh issue edit` or `gh issue comment` whose title or body
carries a live agent-session URL or a tool attribution footer is a **block**
(`forge-text-outbound`). The refusal names which text it was (the title, the
body or the body file), the kind of finding and its line, never the text, and
teaches the safe form: remove the session URL, and
replace a tool footer with the repository's own disclosure trailer
(`Assisted-by: <Vendor>:<model-version>`). It reads `--title`/`-t`,
`--body`/`-b` and `--body-file`/`-F` in every spelling (`--body x`,
`--body=x`, `-b x`, `-bx`, `-b=x`, and each behind gh's boolean shorthands, `-db x`),
with `-R`/`--repo` and its repository read wherever they stand (`gh -R o/r pr create`),
a value written out in full on the line, and
a `"$(cat <<'EOF' … EOF)"` body, read as the document it prints. A body file is
read through the guard's guarded read, from the directory the command runs in:
regular files only, no symlinked leaf (a symlink to a file is followed first),
at most 256 KiB, opened without waiting, so a named pipe can never hang the
check. A body file it cannot read is a **warn** (`forge-text-unread`), and the
command runs: one that does not exist, is a pipe, a directory or a file this
account may not read, is over 256 KiB, sits relative to a directory the line
leaves unknown, or is written earlier on the same line (the file the guard could
read is not the one gh will post). So is a `.abcd/config/pii.json` that does not
load, a line handing the forge more than sixteen texts, and a gh line whose
words can be read more ways than the guard follows. A warn never stops a
command, and it never passes one in silence.

A pull request's own text is held to two more checks before it is posted,
each of which the hosted checks would otherwise make only after the push. A
`gh pr create`, `gh pr new` or `gh pr edit` whose body or body file carries no
`Assisted-by:` line in one of the three accepted forms
(`Assisted-by: <Vendor>:<model-version>`, `Assisted-by: None`, or the
`Assisted-by: abcd:<version>` label abcd writes) is a **block**
(`forge-text-disclosure`). So is one carrying a `Co-authored-by:` line, a
tool's "Generated with" footer, or an `abcd:` label in a form abcd never writes.
The body is judged as the attribution gate's body arm judges it: fenced blocks
are stripped first, since the forge renders them as examples, carriage returns
are dropped, and the line must stand alone, so a trailer in the middle of a
sentence does not count. A title, a comment and an issue are not held to it. In
a repository that also sets `outbound.declare_mentions: true`, a pull request
whose title and body name an issue id (`iss-N`) without a `Resolves: iss-N` or
`Refs: iss-N` line declaring it is a **block** too (`forge-text-mention`): the
rule CI's issue-resolution gate applies to the pull request (RS004), read from
both halves together, since a title has no room for a trailer. Neither check
judges a body the line does not fix or the guard could not read, and the mention
check judges nothing when a body is hidden from it (a variable body, a body on
standard input): the hidden part may hold the declaration. A title hidden from
it (a variable, a command substitution) beside a body it read whole turns the
block into a **warn** under the same code, naming each undeclared id and the
`Refs:` or `Resolves:` line to add, and the command runs: a title is one line,
so it is unlikely to be the declaration, but it is not known not to be. Of
two titles on one command the check reads the last, the one gh posts. A pull request's body holding an HTML comment outside a fenced
block is a **warn** (`forge-text-comment`), naming its line: the rendered page
hides it, and every gate reads it whole.

It does not see: a body or a path the line does not fix (`--body "$BODY"`,
`--body-file "$F"`, a substitution other than the `cat` document above), a body
on standard input (`--body-file -`), a flag spelled by a substitution
(`--$(echo body)`), text typed into an editor or a browser (`--editor`, `--web`), text gh takes from the
commits (`--fill`) or a template (`--template`), a posting command inside a
script the line runs, and every other posting path: `gh api`, `gh pr review`,
`gh release`, `gh pr merge --body`, `gh pr close --comment`,
`gh issue close --comment`, and any forge client but gh. The re-read
after posting stays the control for those.

Nothing changes in a repository that did not opt in. The opt-in is read from
the working tree on each check, and `outbound.declare_mentions` counts only
beside `outbound.forge`: RS004 is a rule a repository adopts, so `ahoy install`
never sets it. `--outbound` is one switch for this check and
the commit-message hook together, so to turn it off remove both
`outbound.forge` and `outbound.hook` from `.abcd/config.json` (or set both to
`false`): a later `ahoy install` leaves both off as they are, but completes a
repository that keeps only one of them on.

A candidate too long to read is refused (exit 2), not answered on the part that
fitted.

To check whether the guard is actually armed in this repo, run
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy` and read its `guard:` line: it reports
whether the hook is installed, whether the binary is reachable, and whether the
registry loads.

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

Whichever rung fires, the candidate still goes in on stdin via the
quoted-delimiter heredoc shown above.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain guard` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd guard [flags]`
  - An example call is `abcd guard`.
  - What usually follows:
    - `abcd guard check --command '<line>'`, to judge one shell command before running it.
- `abcd guard allow --once --command <line> [flags]`
  - An example call is `abcd guard allow --once --command 'git branch -D feat/done'`.
  - Nothing usually follows: the allowance is used by the next matching call through the hook; nothing usually follows.
- `abcd guard approve --dir <working-tree> --base <commit> [--run-dir <dir>]... [flags]`
  - An example call is `abcd guard approve --dir /work/example-repo --base 0123456789abcdef0123456789abcdef01234567`.
  - Nothing usually follows: it answers prompts until its input ends; nothing usually follows.
- `abcd guard check [flags]`
  - An example call is `abcd guard check --command 'git push --force origin main'`.
  - What usually follows:
    - `abcd guard allow --once --command '<line>'`, only when the person says yes, and run by them, to let through one unproven delete they have judged safe.
- `abcd guard hook [flags]`
  - An example call is `abcd guard hook < payload.json`.
  - Nothing usually follows: the host calls it on each tool call and reads its answer; nothing follows it.
- `abcd guard probe <file>|- [flags]`
  - An example call is `abcd guard probe lines.txt`.
  - Nothing usually follows: it prints what each line did; no abcd command follows it.
- `abcd guard question [<file>|-] [flags]`
  - An example call is `abcd guard question draft.json`.
  - Nothing usually follows: a clean draft is handed to the host's question tool; no abcd command follows it.
- `abcd guard settings [flags]`
  - An example call is `abcd guard settings`.
  - Nothing usually follows: an agent commits the change only when the check exits 0; otherwise it is the person's, and no abcd command follows.
<!-- /generated -->

**User input:** $ARGUMENTS
