# `/abcd:guard` — Shell-Hazard Guard

A destructive shell command typed by accident costs a person hours: a force
push that erases a colleague's commits, an `rm -rf` with an unlucky glob, a
`git clean` over uncommitted work. `/abcd:guard` catches those before they run
and says what to run instead. It writes nothing but the fetch of origin's
default branch it makes to read `facilitator.mode` for a line holding a merge
command or a GitHub settings change, the facts it keeps about a
sub-agent whose write it judges, the record of a branch an agent creates, the one-shot allow a person records in their home folder with
the guard's allow verb and, where the badge
shows and the mode store reads, the waiting-on mode an admitted older-form chip sets and the marker saying a question is open, written for abcd's question it admits and, while the mode names somebody, for abcd's question it refuses and for another tool's question (all below),
and it costs nothing to have on: an unrecognised command passes through
untouched. Its probe, which runs lines in a sandbox to see what they do, writes
only the folders it makes under the temporary folder ("Trying lines to see what
they do").

Two things use it. A person or a script asks it about one command line. A
compatible agent harness asks it about every command the agent is about to run,
through a pre-tool-use hook. For a command run in the directory it is asked
from, both get the same answer from the same registry, so what a person is
taught and what an agent is stopped by cannot drift apart. The places they
part are a host's per-call working directory ("Where the command runs"), a
repository guard file that will not load ("Fail-open-loud") and a person's
one-shot allow, which only the hook uses ("A delete it cannot prove safe").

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
| `check` | gate | shipped |
| `question` | gate | shipped |
| `probe` | — | shipped |
| `settings` | gate | shipped |
| `hook` | — | shipped |
| `approve` | — | shipped |
| `allow` | — | shipped |

The check takes the candidate as the value of its command flag or on stdin, and
stdin is the one to prefer for a command line you did not type: the shell
expands a double-quoted flag value before the guard starts, so a command
substitution inside it runs at check time, the one moment the check exists to
prevent. It takes no positional argument. The hook adapter reads a host hook
payload and maps the same decision onto the host's block/allow protocol; it is
wired from `hooks/hooks.json` rather than typed.

The settings check judges the `.abcd/config.json` about to be committed (the
staged file, or the working tree's when nothing is staged) against the one the
default branch held where the branch left it, the merge-base with origin's
default branch fetched at the time, key by key, judging both copies when the
staged and the working one differ, and the copy the branch already committed
when it differs from both, reporting the less strict; a shallow checkout's
change is the person's; it reads
history as stored and changes no file, beyond what its fetch moves
(dcn-2612111730178396, dcn-2612112016461400). It reads the facilitator's mode
as the merge gate does, from that fetch, never from a ref the checkout holds,
and the caller cannot name another base. Under `facilitator.mode` auto an agent
may commit the change when every change is stricter: a check turned on or a
load limit lowered. A change that loosens anything, touches a choice (the
reviewers' model classes among them) or whose direction cannot be told is the
person's, and so is every change off auto: exit 3 (`guard/settings-person`),
naming each change and why. The direction table (`internal/core/settingsdir`)
can only hand a change back, never wave an unknown key through, and a key
holding a dot is refused as unreadable. The check advises and does not
enforce: nothing at land runs it (iss-2612112016576942). Rulesets and GitHub's
own settings are not judged: they stay the person's, with one exception. Under
auto, where the repository's own rules on origin's default branch carry the
person's grant, a session may make changes that only tighten them; the grant is
the person's to make or widen (dcn-2612251508296335). The guard's GitHub
settings rule holds under a grant too, and refuses some changes that only
tighten. Two safeguards hold
whatever a grant says: nothing a third party wrote moves a setting, and a grant
the log shows another brought in is none. The log cannot separate what the person did from what an
agent did, so it confirms nobody, and a grant covers only stricter changes that
hinder no one.

Bare `abcd guard` renders the registry in force: how many hazards it refuses
and how many it warns about, a warning when the guard is switched off or the
repository's own layer was dropped, and `abcd rules SHELL` to list them. Guard
health lives where every other install-state question is answered, on
`abcd ahoy`.

## What a person gets back

Three verdicts, and they are the same decision reported two ways:

| Verdict | Asked by a person or a script | Asked by the host hook |
|---|---|---|
| allow | exit 0 | exit 0, silent |
| warn | exit 0, warning rendered | exit 1, warning on stderr |
| block | exit 1, why + successor rendered | exit 0, the host's deny on stdout, why + successor as its reason |

A block names the entry, says in plain language what the command could destroy,
and gives a safer way on: a command to run instead, a change to the line or the
script, or leaving the act to the person. That successor is what makes the guard
worth having rather than merely obstructive. For some generated scripts and the
start scripts of installed tools the advice cannot be followed
(iss-2612232037319399, iss-2612232058019949).

The exit codes and the hook's stdout are the contract, and the asymmetry in them
is deliberate. On the hook, only the host's deny stops anything: exit 0 and one
JSON object on stdout, `hookSpecificOutput` carrying `hookEventName`
`PreToolUse`, `permissionDecision` `deny` and a `permissionDecisionReason` that
holds the block's text, each line through `termsafe.Sanitize`. The host shows the
reason to the person on one error line, without the hook's command echoed before
it, and hands it to the agent. Because the host discards stderr on exit 0, a line
the hook wrote before it blocked (the notice that the repo's guard file did not
load, a refused repository root) leads the reason rather than vanishing. A warn
exits 1 because a pre-tool-use hook that exits 0 has its stderr discarded, so a
warn returning 0 would run as if allowed with nobody told (iss-231). An allow
prints nothing on stdout, where the host reads a decision. A guard that cannot answer at all — a registry with
nothing left to check against, a registry switched off, a git that does not
answer within the hook's git deadline — exits 1 on the hook and
lets the command run, and exits 2 on the check so that a script never reads
silence as clearance. On a drive's walled stage the hook fails closed instead:
A call it cannot judge is refused with the host's deny (`unchecked on a drive's
stage`), and a line the approver's reading finds starting a further agent or
reaching the login its run was given is refused (`stage-further-agent`,
`stage-walled-login`). A command line the guard cannot split is the exception on
the hook: it is blocked (`command-unparsable`), not let through, because a line
the guard misreads may be one bash runs, and a pass would carry every hazard in
it past the guard. On the check it exits 2, like the rest.

The question check answers for a draft question rather than a command line
(itd-2610230756259215), and its exit rule is stricter than the check's,
because a warned command is meant to run while a draft is asked about only to
learn whether it is ready. It exits 0 when the draft has no finding at all and
every store it read was read, whatever the hook would do with it, its report
naming a refusal while the person is away or a pass unchecked as not abcd's;
1 on any finding, a tab over the rows limit alone included, though the hook
shows such a question; and 2 when the draft is not JSON, is over the hook's
1 MiB bound or has neither input shape, when a question limit the
repository or the person set is refused, whatever the draft
(itd-2610301914350541), and when a store the decision needed could not be
read, a file of the question limits included, the result then being partial
even with no finding, so a check that could not run in full never reads as
clean. "The question gate" below says what it reads and reports.

The check also answers in JSON when asked, and that is the form the plugin page
uses: a verdict, and with it the entry that fired, its tier, why the command is
dangerous, and the safe successor. A `matches` list names every entry the same
line tripped, the one that fired included, so a command hazardous in two ways
reports both rather than only the first; the rendered form says the same thing
on an `also matched:` line. In either output form the hook answers the host
by its exit code, its message on stderr, and on stdout only the host's deny
above, the question's context object below, or the note that a person's
one-shot allow let a delete it could not prove through ("A delete it cannot
prove safe").

## Trying lines to see what they do

Judging a line says what the guard makes of it, not what a shell does with it,
and an agent that needs the second has one route: the guard's probe
(iss-2612170710530084). It exists because a driver an agent wrote for itself fed
a file of lines to a real shell and one of them deleted part of the person's
home folder.

The lines are handed over in a file, or on stdin, one command to a line. Every
line is judged before any starts, and one refused line means nothing runs. A
line is refused when it holds a delete, read far more strictly than the registry
reads a command: a delete's name anywhere in it, quoted or echoed, is enough.
It is also refused when the bundled entries or the repository's block it, or
when the guard cannot read it. The repository's mode is not read. Where a rule
turns on `facilitator.mode`, the line is judged under both settings and either
block refuses it: a merge command as the person's to approve, and a change to a
GitHub setting as while the mode is `auto`. No delete is proven for a probe
either, so judging a line asks nothing outside. So the probe starts no line the
registry blocks in either mode, whatever the guard's hook made of the probe's
own command line.

What a repository's guard file can change is bounded. Whatever it says, its off
switch included, a line that holds a delete's name, a line the bundled entries
block by themselves and a line the guard cannot read are refused. The file can
add refusals of its own. A refusal that rests on the repository's own entry, one
the guard makes only with that repository behind it, goes where the file takes
it away. The probe still starts no program outside its own list.

Each line then runs in its own fresh shell, `bash` unless `zsh` or `sh` is
named, under rules the operating system holds that refuse everything but:

- reading the system's own programs, libraries and settings, one new folder made
  for the run, the null, zero and random devices and the line's own open files;
- writing that folder, and the null device;
- starting the system's shells and its tools for files and text, each named in
  the rules, and signalling processes that stay under the same rules;
- reading the few values about the machine that a shell and those tools ask for.

So no home folder is read or listed, none is written, no other temporary folder
or mounted disk is reached, no terminal is opened, and the network is closed.
The names and sizes of files elsewhere can still be looked up, which running a
program needs. Programs are named one by one, and nothing else starts. Named are
the system's shells and its tools for files and text, which a trial line is made
of; `awk` is among them, and like the shells it runs what a line writes in its
language. No perl, ruby or python is named, no process list, nothing a person
installed or a developer uses, and nothing a line made or copied into the folder,
so a script is run by naming the shell that reads it.

The environment is the run's own: a home and a temporary folder inside the new
folder, the system's own program folders as the search path, the plain locale
and the shell's name, with nothing inherited. A line has ten seconds and a run
sixty; an input holds at most 64 lines of 4 KiB and 64 KiB in all, 32 KiB of each output of a
line is kept, and no file a line writes grows past 64 MiB. The number of files
and of processes is not limited. The folder stays after the run, so what a line
made can be read.

A line's processes run in a group that abcd's supervisor leads. What stays in it
ends with the line, and with abcd: a signal that stops abcd ends the group, and
the supervisor ends it where abcd is killed. A process a line moves to a group
of its own, with a shell's job control, is beyond that. The command does not
forbid it; such a process outlives the run and stays confined. A line is not
run, and says why, where no supervisor can be started for it, where its command
cannot be started, or where abcd itself runs under a fixed file-size limit below
the line's.

The rules are the wall's (`core/writewall`), a second shape beside the one the
load gate uses: that one refuses a fixed list and lets the rest through, which
is right for a test run and not for a line nobody has read a shell run. They are
tried before anything else is, each act in two forms. A write inside the folder,
a read of it, its listing and a connection the trial lets through must succeed.
A write, a read, a listing of each home and a connection outside must each be
refused by the system as not permitted, since a tool that only fails shows
nothing. Where that cannot be shown nothing runs. That is every run on Linux,
where abcd has no sandbox, and every run started inside a sandbox, since macOS
starts none within another and what the outer one refuses is not known.

The probe exits 0 when the lines ran, whatever each of them exited with, 1 when
a line was refused or could not be started, or the run was stopped, and 2 when
it could not run them. A line the run's sixty seconds leave no time for is
reported as `not_run` with no `why`, and does not change the exit code. It stops mistakes and is no boundary against someone
writing lines to get past it.

## Steered first, corrected at the command

The same registry drives a second plane. The rules loader bundles a `SHELL` domain
generated from the registry: one rule per entry, carrying the command it matches,
whether the guard refuses or warns, the why and the safe successor, recalled by the
commands the registry names (`rm`, `git push`, `pkill`, …) and by shell work in
general. A prompt about shell-heavy work sends one line saying a guard judges each
command, and the rules of the entries that only warn, since a warned command still
runs. A delete entry warns only once its target is proven safe and is refused otherwise,
so it is not sent: the refusal gives the proof's reason, the warning gives the entry's
own words, and only a repository's rewording of one goes ahead of time, since no refusal
shows it. Where a bracket or a full turn shortens the domain, the line about the guard goes alone, with the command for the rest, or the command goes alone where a full turn has no room for the line. What it refuses is corrected at the refusal, which carries the why and
the safe form, reaches sub-agents the prompt hook never does, and comes before the
host's own permission prompt, so no person is asked (itd-2611041636196213, which
narrows itd-103). Every rule stays listed by the rules verb, and a host without hook
support reads them there. In the 30 days to 4 Nov 2026 the guard refused 478 of about
145,000 shell commands, and in main sessions the latest prompt had named the command
in only 11 of 110; if main-session refusals more than double on comparable work, the
most refused hazards go back into what is sent. An entry added to the registry is
listed and enforced from the same release, with no second edit. A hazard the guard reads in code rather
than from the registry, such as `interpreter-reads-stream` (a shell
handed its script through a pipe, as in `cat x | sh`) or `forge-text-outbound`
(a posting `gh pr` or `gh issue` command whose title or body carries a live
agent-session URL or a tool attribution footer, in a repository that opted into
the forge-text check, iss-2610142210511831), its two pull-request checks,
`forge-text-disclosure` (a `gh pr create`, `new` or `edit` whose body carries no
`Assisted-by:` line in an accepted form, judged as the attribution gate's body
arm judges it, iss-2609061525437969) and `forge-text-mention` (a pull request
whose title and body name an issue id no `Resolves:` or `Refs:` line declares,
RS004 before the push, in a repository that also sets
`outbound.declare_mentions`, iss-2610261152125261; a warn instead when the
title is hidden from the line and the body was read whole,
iss-2612152303037818), the warn
`forge-text-comment` (an HTML comment in a pull request's body, which the
rendered page hides and every gate reads, iss-2612052215175468), and the merge rule below
(all but its `abcd-land-approve` and `abcd-land-ignore-checks` entries), are enforced but not listed; the scripts the guard reads, the variable-built `bash -c` or `sh -c`
script that deletes, which the guard refuses as `shell-c-variable-delete`
(iss-2610161612200864), and a shape the host's own command checker cannot read,
which it refuses as `host-unreadable-shape` (iss-2612010917136757, below), are
listed by three of the five rules the generator adds after the entries', the
other two being the delete it cannot prove safe and the recursive `rm` of
tracked paths it cannot prove safe (`rm-tracked-unproven`); the last four are written beside the code that reads them and the first with the generator. The registry listed is the one the guard
enforces in the repository: an entry the repository adds in its
`.abcd/guard.json` is rendered by the same generator as the bundled ones, its
rule marked `(repo)` after its entry id, and a guard file the guard refuses is
named on stderr and never listed. An entry's why and successor are each at most
1,024 bytes, since both are shown word for word. Under a committed
`"disabled": true` the guard refuses nothing, so every rule is steering, each opening
`Hazard (guard off)` under a first line saying the guard is off, in place of the line
saying a guard judges each command. That is more than one turn holds, so the hook
sends the first line and the command for the rest. How the domain is recalled, overridden and
silenced is the rules loader's
([`05-internals/03-configuration.md`](../05-internals/03-configuration.md)).

## Shapes the host cannot read

The host reads a shell command as bash does before it runs it, and on a shape
bash does not have it stops to ask a person whether to run the command, even
when every permission is waived ("the shell may read this command differently
than it was parsed"). A pre-tool-use hook's allow does not clear that question;
only its deny prevents the call. So an agent working alone, a sub-agent
included, waits at a question nobody answers, and a person who is there is
asked about a command they cannot judge (iss-2612010917136757: a review
agent's `args=(${=cmd}); args=("${(@)args[2,-1]}")` stopped a run on
1 Dec 2026). The guard runs before that check, so it refuses such a shape first,
in every mode, as `host-unreadable-shape`, an entry-less verdict listed by its
own rule. The refusal names the shape and the portable form: the logic in a
script file written with the file tool and run with `bash <file>` or
`python3 -I <file>`, or a POSIX expansion on the line itself.

The shapes are one list in the code, each with the command that shows it, so a
newly reported shape is one entry and one test. It holds zsh's parameter flags:
`${(flags)V}`, `${=V}`, `${^V}`, `${~V}`, `$=V`, `$^V` and `$~V`. The
tokenizer asks of each parameter expansion it reads where a shell expands it:
bare, in double quotes, nested in another expansion, in a redirection's
target, in an arithmetic expression (the expansion and the bare command), in
the body of a here-document whose delimiter is unquoted, and in the commands of
a substitution or of a `bash -c` or `zsh -c` string. An unbraced `$^X`, `$=X`
or `$~X` in double quotes or in such a body is refused even where it was meant
as text (`perl -le "print $^O"`); the rewrite is single quotes or a `\$`. A
digit after the flag (`$=5`) is read as text. It never asks of text no
shell expands (single quotes, an escaped `$`, a quoted here-document's body, a
comment), and a script file the line runs is not asked about, since the host
never reads it and writing the logic to one is the way past. The POSIX
expansions the guard reads on purpose for its own checks (`${V:-x}`, `${#V}`,
`"${a[@]}"`, `$((…))`, `$(…)`) are not on the list. The list is short on
purpose: an in-place `sed -i`, a here-document and `python -c` are not on it,
because there is no evidence yet that the host's checker asks about them, and
`git commit -F - <<EOF` is an everyday command. Where another refusal also fires on the line, that refusal
speaks and this one is listed beside it.

The same list holds one shape refused on grounds of its own, under its own
reserved id, `brace-command-substitution`: a brace command substitution,
`${ …; }` or `${| …; }`, a `${` followed by a blank, a tab, a newline or `|`,
read as bash reads it, past any backslash-newline before or after the `{`.
Only bash 5.3, ksh93 and mksh run its body as commands, and every other shell
refuses it as a bad substitution, so refusing it refuses no expansion any other
shell reads; `$(…)` runs the same commands in every shell, and the refusal
names it as the form to write instead. The refusal is made at the `${` itself
and reads none of the body. It is looked for where the other shapes are, in
every mode, and in the text of a script the line runs or sources as well, where
the other shapes are not looked for (the host never reads that text), the
refusal naming the script as the guard's other script refusals do. Where a
command holds both, it is the one a script's reading finds. The teaching
plane's rule for `host-unreadable-shape` does not list it.

The list holds a second shape refused on grounds of its own, under its own
reserved id, `ansi-c-decoded-nul`: an ANSI-C string, `$'…'`, one of whose
escapes decodes to NUL (`\0`, `\x00`, `\u0000`, `\U00000000`),
wherever a shell decodes it, in a word, a substitution, a `-c` string or a
parameter's default. bash ends the string at the NUL and goes on with the word
after the closing quote, while zsh keeps the NUL and a command it runs receives
the word cut there, so the two shells hand on different words. A NUL that ends
its word is refused too, since a parameter assigned it holds the NUL in zsh
alone. The refusal names the portable form, the word without the escape (`''`
for an empty delimiter, as in `read -d ''`); text no shell decodes is not
refused.
A third, under `ansi-c-control-escape`, is an ANSI-C string holding any
escape off the list bash and zsh decode alike, in the same places. The guard
accepts only an escape it has measured as read alike by bash 5.3, bash 3.2 and
zsh 5.9 in every locale: `\a \b \e \E \f \n \r \t \v`, an escaped backslash,
quote or `?`, and an octal escape or `\x` with one or two hex digits whose
value is below 0x80. Every other escape is refused rather than listed, since
the shells part on many (dcn-2612111827590586, corrected by
dcn-2612111956572203, widening dcn-2612100107381500 and dcn-2612100008022246):
bash decodes `\cX` where zsh keeps `cX`, zsh decodes an unknown escape such as
`\-` where bash keeps the backslash, zsh reads `\x` with no digit as a NUL,
bash 3.2 keeps every `\u` and `\U` as text, and a byte of 0x80 or more reads
by the locale. An escape off the list that decodes a NUL in bash (`\u0`) is
refused as a NUL, except `\c@`, refused here. The refusal names the character
itself where the escape stands for one (`-` for `\-`, a non-ASCII character
as itself), or `printf` with an octal escape for a control byte
(`printf '\001'` for `\cA`), which reads the same in both shells.
A fourth, under `pid-before-quote`, is a `'` straight after a `$$` (the
`$`s paired from the first unescaped one, past backslash-newline joins), in
the same places. The shells read it apart: bash 5.3 reads the pid and a plain
single-quoted string, zsh 5.9 the pid and an ANSI-C string whose `\'` does not
end it, and bash 3.2 the first at the top level and the second inside `$(…)`
and `${…}`, so no one reading is safe (dcn-2612112130439811, correcting
dcn-2612111956572203). The refusal names `"$$"'…'`, which every shell reads
alike. A `$$` before any other byte is the pid and opens nothing.

A line that sets `LC_ALL`, `LC_CTYPE` or `LANG` other than by an assignment
word to a UTF-8 locale, `C`, `POSIX` or the empty value is refused under
`locale-not-utf8`. An assignment word is read wherever the shell takes one:
before the command (every word before the walk's first arrival, past
`function NAME {` and `coproc` as past the keywords), among the operands of
`export`, `declare`, `typeset`, `local`, `readonly`, `let`, `env` or a
wrapper such as `sudo`, or anywhere after a command the line does not fix; a
word elsewhere that only looks like one (a `-c` string, `echo "LANG=$LANG"`)
is an argument. A name handed to `read`, `mapfile`, `printf -v` or zsh's
`print -v` (in an option cluster too), a `for` or `select` loop, `${NAME:=w}`
or a command the line does not fix is found by the guard's own list of what
a line assigns, and refused, since the guard cannot read its value. A name
reached only through an expansion (`read "$n"`) or a nameref
(`declare -n R=LC_ALL`), and a wrapper or declarer named by a glob
(`e?v LC_ALL=…`, `expor? LANG=…`), are not followed, as a script's text is
not: that is a line built to pass, outside the mistake-filter bound (adr-42).
Under a multibyte set
such as Shift-JIS bash reads a byte of 0x80 or more and the backslash or
quote after it as one character (zsh 5.9 does not), so a string the guard
reads as quoted, since it reads every line as UTF-8, can end early in bash.
The stated cost: a script that saves the locale and restores it from a
variable is refused when it runs (dcn-2612112130439811).

What still reaches a person is recorded so it can be counted. The plugin's
`PermissionRequest` hook appends one JSON line per approval prompt for a shell
command it sees, whatever it decides, to `.abcd/.work.local/permission-prompts.jsonl`
in the checkout (schema `abcd/permission-prompts/v1`): `at` in UTC,
`session`, `agent_type` when the host names one, `decision` (`deny`, or `none`
when the host's own prompt showed), `reason` on a refusal (`away` or
`unattended`), and `command`, through the repository's redactor, the one the
store-before-commit records use, and cut to its first 2,000 characters, with
`truncated` set when cut. The file is created 0600, only in a local tier that
is a plain directory already there, and each line lands in one append. The
redaction has a budget of two seconds, so the person's prompt never waits on
it: the repository's augmenter, still running half a second before the budget
ends, is told to stop, and the record waits, within the budget, for it to
finish stopping; the command is then recorded by its length alone, and one
line on stderr says so. After the line is written, a record past 1 MiB is cut
back to its newest lines whatever the redaction did, a cut bounded by the half
mebibyte it reads from the end and rewrites whole through one rename. Writing it never changes
the hook's answer: it is written after the answer, and a failure is one line
on stderr.

## The merge rule

Who merges is decided by `facilitator.mode`
([`38-land.md`](38-land.md), itd-2610150602547271). `abcd land` and the build
loop ask one merge gate before arming anything; the guard holds the same line
on the commands themselves, so a path that never asks the gate is still
stopped. The guard reads the mode as the gate does: the default
branch's committed `.abcd/config.json`, which decides, and only where it
commits none `~/.abcd.noindex/config.json` (adr-2611262044127943), never the
working tree's copy. It reads the default
branch as origin names it and only after fetching it, never from the refs this
checkout holds, which an agent can move (`git remote set-head`,
`git update-ref`), within about 15 seconds. A mode that cannot be read, an origin
that cannot be reached or does not answer in time included, counts as `human`,
and so does a checkout where the forge client would act on another remote than
origin (one named `upstream` or `github`, which gh prefers, or one
`gh repo set-default` chose). Origin's URL is taken as the checkout's
configuration names it. The guard cannot import that resolver (it sits above
the guard), so each front door that loads a repository's registry hands the mode
in; a registry with no mode handed in judges no merge command.

While the mode is `human`, these commands are refused, each naming the setting
that allows it:

- `gh pr merge --auto`, under `merge-auto-human`;
- any other `gh pr merge` that merges, into the merge queue where one gates the
  default branch and at once where none does, under `merge-now-human`
  (`gh pr merge --disable-auto` withdraws an arming and is allowed);
- a `gh api graphql` call whose query is the `enqueuePullRequest`,
  `enablePullRequestAutoMerge` or `mergePullRequest` mutation, under
  `merge-enqueue-human`;
- a `gh api graphql` call whose query is not on the line (read from a file
  with `query=@…`, from the file gh's input option names, or printed by a
  substitution), which could
  be one of those mutations, under `merge-graphql-unread-human`;
- a `PUT` to the REST merge route, `repos/{owner}/{repo}/pulls/N/merge`
  (a method word the line does not fix counts as `PUT`, and a route word it
  fixes only in part counts as the route where it could be), under
  `merge-rest-human`. Only the endpoint word is read as the route; a call
  whose endpoint the line does not fix at all is also read as GraphQL.

In `auto` all of them are allowed, and the merge gate decides what abcd arms,
except a merge command that names its repository (gh's repository flag in
either spelling, a `GH_REPO` prefix, or a REST route spelling owner and name rather than gh's
placeholders, or one the line does not fix), or that runs after the line
changed directory or set `GH_REPO`: the mode read is this checkout's, which does not answer for
another repository, so such a command is refused under the same id, with no
setting offered, since none here would allow it.

The technical facilitator's approval act, the land verb's approval of a head
([`38-land.md`](38-land.md)), is refused to an agent in every mode: the merge
gate counts that record as an approval of the head, so an agent that writes it
records a false approval. Run through the binary it is refused by the registry
entry `abcd-land-approve`, which the `SHELL` domain lists. Under any other
program name it is refused in code as `abcd-land-approve-any-program`: the
guard reads the words the program is handed (the land verb and its approval
flag, in either order, as the command parser reads them),
not what the program is called, so `go run .`, a cross-compiled build, a
wrapper script and a renamed copy are all refused (`go run ./cmd/abcd` is read
as abcd, and the entry refuses it). A flag word a
substitution prints is not read.

The land verb's flag for merging while a check is unfinished, has failed or
cannot be read ([`38-land.md`](38-land.md)) is refused to an agent in every mode
too. Where no required check stops it, the forge goes ahead and merges, so only a
person may make that choice. Run through the binary it is
refused by the registry entry `abcd-land-ignore-checks`, which the `SHELL`
domain lists, and under any other program name in code as
`abcd-land-ignore-checks-any-program`, the words read as for the approval act.

The person's other acts are refused under any
program name the same way: allowing one delete (`abcd-guard-allow-any-program`),
flipping a sources ledger line (`abcd-source-ledger-flip-any-program`, and
`abcd-source-ledger-flip-retired-any-program` in the retired spelling), setting
or lifting a stop (`abcd-implement-stop-any-program`), choosing the folder a
stop is read from (`abcd-ahoy-shared-folder-any-program`) and approving a lab
matrix plan or its re-run (`abcd-lab-matrix-approve`, and
`abcd-lab-matrix-approve-any-program` under another program name). Adding a tool to a
repository's list, registering where one lives on this computer and waiving one
are refused through the binary as `abcd-needs-add`, `abcd-needs-register` and
`abcd-needs-waive`, and under any other program name as
`abcd-needs-add-any-program`, `abcd-needs-register-any-program` and
`abcd-needs-waive-any-program` ([`44-needs.md`](44-needs.md)); a shell line or a
host file tool that writes, moves or removes the registrations file
`~/.abcd.noindex/needs.json` is refused as `needs-store-write`, and reading it is
not. So is one that writes, moves or removes the spend ledger under
`~/.abcd.noindex/spend/` (`spend-store-write`), since a build's connected review is
held to the person's spending limits by what it holds. A shell line that names a Codex profile under
`~/.abcd.noindex/codex/profiles/`, or the folder of them, to read or to write,
is refused as `codex-profile-reach`, and so is a host file tool's write into
one: a profile holds the person's sign-in and the settings abcd starts Codex
with ([`02-adapters.md`](../05-internals/02-adapters.md#reviewer-routes--the-command-line-runner-and-repoprompt-over-mcp)).
Each word is read cleaned, a relative one also from each folder the line may
stand in, and a glob that can spell a profile's folder counts. Those folders are
the one the line starts in and each one a `cd`, a `pushd` or zsh's `chdir` may
lead to: a later change drops none of them, since a change can fail, stand in a
shell or an arm of its own, or be undone. A path that opens with `~-`, `~+` or
`~1` is read from them. An operand that opens with a wholly unknown word is read
from a folder that already holds an unknown part only where that folder spells
abcd's home folder or is wholly unknown itself, so two such changes in a row are
followed. A line with a loop, a function or a trap is read again until no folder
is added, since a command of it may run after one written below. Where the
session stands under abcd's home folder, relative paths are also read from the
session's directory and from each folder the line may lead to from there; that
reading follows folders within the same limits and refuses a line only for a
profile it reaches. From a folder the line reaches only by climbing out of the
session's directory, or of the folder its first change of directory names, a word
counts only where it spells `codex/profiles`, or `profiles` and what is below
it.
Where the line does not fix part of a path, it counts only where the line spells
enough of the rest to point at a profile. A
line that only mentions the path runs: a commit message, a search's pattern, a
here-document's body. A search's pattern is left out only where every option of
the search is on the guard's closed list for that program, which says whether
the option takes a value. An option that names the pattern or a file of
patterns, or that lists files or file types, leaves no other word a pattern, and
the file of patterns is judged as opened. With an option that is not on the
list, every word of the search is judged. The rule catches a mistake and is no
full barrier. A line may run its commands in more folders than the guard
follows, or in deeper ones, by the changes of directory it spells or by commands
whose program it does not name. Their number alone refuses nothing: the line is
judged from the folders followed, and is refused too where a word of it could
name a profile from one left out, which is a path to `codex/profiles` or to
`profiles` and what is below it, with a glob or an unknown word counted in one of
those two places.
Starting a model comparison is refused through the binary as
`abcd-experiment-start`, whatever follows the verb but its report
([`45-experiment.md`](45-experiment.md)). A help flag is refused with it, since a
help word is not proof of what a command will do; `abcd explain experiment` and
`abcd help experiment` print the help and are left alone. As
`abcd-experiment-start-any-program` a return to a run is refused under any
program name, and the bare verb, whose name is a common word, only under a
program whose name the line fixes as abcd's or a `go run` of abcd, so a branch, a
folder or another program's argument of that name is left alone. A word the line
does not fix in the report's place is refused; one after the report is not. An update that names
a release tag is refused through the binary as `abcd-update-tag`, and as
`abcd-update-tag-any-program` under a program whose basename carries abcd's or
holds a part the line does not fix, or a `go run` of a Go file or an unnamed
package after the line enters a directory named for abcd, or that names one with
`-C` or in the file's path: its words are common to other programs,
so a program of any other name is left alone wherever it stands
(`"$DIR/deploy.sh" update v1.2.3`), and so are an update with no tag, its flags
and its news sub-verb. A word the line does not fix is read as each word it can
be, so `abcd "$V" README.md` is refused: `$V` can be the verb, and `README.md`
is spelled as a tag can be. So is a word `xargs` adds or puts where its
replacement string stands, and a path a `find` puts where `{}` stands, for this
act and for the two above that no flag names: `xargs abcd update` and `find …
-exec abcd update {} \;` are refused. A program the line names by nothing but a
variable can be abcd, so `"$PM" update "$PKG"` and `"$PM" update v1.2.3` are
refused as `program-name-unknown`, unless the line opens by giving the variable
a fixed value (`PM=npm; "$PM" update "$PKG"`), or with a loop over fixed words,
and nothing else on it can set the variable; the command is then read as the
program each value names. Behind a launcher the guard does not
step through (`gtimeout`, `watch`, `mise exec`, `fd -x`, an unquoted `parallel`)
the update is the warn `unrecognised-launcher` where the line spells it through
the binary with a tag or `{}`, and is not reached through a wrapper script or
another build, or where neither stands. Writes, moves and
removals of the stop's files are refused as `implement-stop-store-write`, since
removing a stop is lifting it. The guard and the verbs hold against an agent acting by mistake; a stop binds an agent only where an operating-system account separates them. An
approving review posted on the forge,
which the gate also counts as an approval, is refused the same way in every
mode, as `forge-review-approve`: an approving `gh pr review`; a `gh api` call to the
REST review route whose `event` field is `APPROVE`, or whose event or body the
line does not show; and one carrying the `addPullRequestReview` or
`submitPullRequestReview` mutation with an `APPROVE` event. Reading the reviews
is not refused, whatever its filter names. A review
that comments or requests changes is not refused. Setting the facilitator's
mode is the person's act, done by hand today since no abcd verb sets it yet:
an agent's run of the verb itd-2611252049031692 plans, `abcd facilitator
auto|human`, is a **block** (`abcd-facilitator-auto`, `abcd-facilitator-human`,
and under any other program name `abcd-facilitator-auto-any-program` and
`abcd-facilitator-human-any-program`), and so is a shell line or a host file
tool that writes, moves or removes `~/.abcd.noindex/config.json`
(`facilitator-store-write`); each says how the person sets it by hand. A
shell line or a host file tool that writes into a lab's `state/matrix/` under
`~/.abcd.noindex/lab/`, where the runs the person approved are recorded and
from which launching and judging a cell read them back, is a **block**
(`lab-matrix-store-write`), and so is a tree the line moves, copies or links
to the name of a folder above them that the same line moves or removes,
whatever stood there before the line, or any of those names where the line
moves something away by a source it does not fix (a variable, a glob across
folders, find's `-exec mv` started where the line does not say, xargs; a glob
of one name in a folder the line fixes takes away only the entries it can
match there, and a find started at a path the line fixes only what is at or
below it), and a write whose target the line does not fix on a line that names
abcd's home folder and the lab store or `state/matrix`, or changes directory
into the store or below it; on any other line, one that names abcd's home
folder through a worktree included, only such a write whose own target spells
`state` then `matrix`, or `state` then a name the line does not fix, and the
refusal says to spell the target as a full path the line fixes. A component carrying a value is read by the bytes it spells around the value, a value being all zsh reads after the `$`: every digit of a positional (`$10`), a subscript (`$a[1]`, `$argv[1]`, `$@[2]`) and a modifier (`$x:l`, `$x:h`, `$x:t`), and a bracket expression that holds a value (`sta[$x]e`) is a value too. It can be `state`, `matrix` or `lab` only where those bytes can (`st${x}e` and `$x:l` can be `state`; `$name.txt`, `test-$$.log` and `db-$(date +%F).sql` are none of them), where abcd's home folder sits it can be that folder whatever stands around the value (`.abcd.no$x.index`), two values alone, side by side or glued (`$A/$B`, `$out/${f##*/}`, `$DESTDIR$PREFIX/$NAME$EXT`), spell neither name (a glob beside a value, `$a*`, or a quoted `$'…'` spells bytes of its own), a value before a bare `*` (`"$BIN"/*`) spells no `state` then `matrix`, and a `/` inside `${…}`, `$( … )` or backticks divides no path (`${d%/}.log` and `$(basename "$d").log` are one name), so `echo "$x" > "$dir/$name.txt"`, `chmod +x "$BIN"/*` and `pg_dump db > "$BACKUP_DIR/db-$(date +%F).sql"` are left alone. A value the line itself sets to a plain name holding no `/` (`v=harvest;`, `for v in v1 v2; do`), or to a path of a file name's bytes and slashes with no `..` (`L=~/.abcd.noindex/lab/<sha>/<lab-id>;`), stands for exactly that name, as the name written in its place does, where every use of it follows an assignment the line is sure has run in the same shell (one standing as a command of its own, outside a pipe, either the first of a list before the use or joined to the use by `&&` alone) or stands in the body of a for over it. It holds across the whole ordinary command list (`;`, a newline, `&&`, `||`, `|`, `if`/`then`/`fi`, the bodies of `for` and `while`, a leading `cd …&&`), so `v=harvest; cp notes.md <lab>/$v/notes.md || echo failed`, `cd /tmp/site && for v in v1 v2; do cp out.html <lab>/$v/index.html; done` and `mkdir -p /tmp/o && name=draft && cp report.html <lab>/$name/report.html` are left alone; a value set to `state` or `matrix` anywhere on the line is still read as that name (`v=state; cp r.json <lab>/$v/matrix/…` is refused), and one the line may not have set where it is used (a prefix to one command, an assignment behind `||`, in a pipe, a branch, a loop's body, a group or the background, a use before it, a modifier, or a use inside a string another shell runs) is read as any value. This reader is an allow-list: it places a value only on a line where every construct is one it fully models, and a value stands for its text only where nothing else on the line could change it, so on a line holding a command word that is not a plain unquoted literal (a quote inside it, a value, a substitution or an escape: `e'v'al`, `$c`) or that can set a variable or run text in this shell (`eval`, `read` and its kin, `source`, `.`, `declare`, `typeset`, `local`, `export`, `readonly`, `integer`, `float`, `private`, `nameref`, `mapfile`, `readarray`, `let`, `unset`, `getopts`, `trap`, `fc`, `sched`, `emulate`, `alias`, `function`, `autoload`, `zmodload`, `builtin`, `command`, `exec`, `noglob`, `nocorrect`, `enable`, `disable`, `set` but for `set -e`, `-u`, `-x` and `-o pipefail`, `setopt`, `unsetopt`, `shopt`, `pushd`, `popd`, `dirs`, `case`, `select`, `coproc`, `repeat`, `foreach`, `!`, zsh's builtins that set a named variable, `printf` or `print` with `-v`, `wait` with `-p` and zsh's `stat` with `-A` or `-H`; after `time`, the command it times), or syntax that starts a subshell, a function or an assignment the reading does not follow (a `(` or `)` outside quotes and outside `$(…)`: a group, a function definition, a glob qualifier, `((…))`; a `{` or `}` standing as a word, or `{fd}>`; `$((…))` or `$[…]`; a `${…}` holding `=`, `(`, a backtick, `++` or `--`, or `${ …}`; a `$(…)` or backtick whose body assigns; a background job), and on a line holding any construct it does not fully model (a here-document whose delimiter is not one plain word, or whose body can expand, its delimiter unquoted and a `$`, a backtick or a backslash in its body (any other is read as input from nowhere); a `#` that begins a word, outside quotes or inside a `$(…)`, a backtick or a `${…}`; a carriage return; a backslash-newline; a `$'…'` or `$"…"` string; a quote of either kind inside a `${…}`; a `$(…)` or backtick whose body holds a quote, a `$(`, a backtick, a `#`, a `<<` or a newline), no value is placed and every one is read as any value. A here-string (`<<<`) is a redirection whose word is read as any other word is. A word handed to a command (`grep -n read notes.md`, `docker exec c ls`), `printf` and `print` without `-v`, `stat` without `-A` or `-H`, `time`, `wait` without `-p`, `hash`, a `(` inside quotes or inside a `$(…)`, a `$(…)` whose body assigns nothing and a brace expansion change no variable and count for nothing, so `for v in v1 v2; do printf 'copying %s\n' $v; cp out.html <lab>/$v/index.html; done` is left alone. A `git -C <dir>` whose subcommand only reads (`status`, `log`, `show`, `diff`, `rev-parse`, `ls-files`, `cat-file`, `archive` and the like), with no git option but `-C`, `--no-pager`, `-P` or `--no-optional-locks`, no option naming an output (`--output`, `--output-directory` or an abbreviation of one git accepts, `--outp`; archive's `-o`, alone or bundled with other letters, `-vo`; `--oneline` names none) or a command (`--exec…`) and no word the line does not fix, writes nothing for this rule, as the same command run in that directory does not, unless the line sets one of git's own variables (`GIT_…`): `git -C /tmp/r log > <lab>/harvest/head.txt` is judged by its redirect alone. Any other `git -C` is a write the guard does not place. Where a word otherwise names abcd's home folder and its lab store, though, a value whose expansion can write a `/` stands for any number of components: a component of values alone (`<home>/lab/$e/<sha>/<lab>/state/matrix/…`), a `${…}` whose word holds a `/` or a value (`${x:-state/matrix}`, `state${x:+/}matrix`, `${x/a/\/}`), a substitution, `$OLDPWD`, and, on a line holding one of those, a value glued to other bytes; only the trims `%`, `%%`, `#` and `##` add no `/` of their own. Such a write is refused. Only what the line writes is judged, and the names that make a line one naming abcd's home folder and the lab store are read from what a shell reads as words: a pattern byte inside quotes, a sed expression and the body of a here-document a listed reader such as `cat` takes as data name nothing, though a here-document's text counts as a target wherever its output can reach another command, so a line that edits a worktree's file with `sed -i ''` or writes a script that mentions `state/matrix` is judged by its targets alone; a quoted word that a later `sh -c`, `eval` or unquoted expansion reads as a pattern able to spell one of those folders still counts. A placed value that is a full path the line fixes is that path wherever the line uses it, and a folder named only by `mktemp -d`, on a line that sets no `TMPDIR`, is in the temporary folder, not below abcd's home. Ordinary lab work stays allowed: a cd into a lab's `state/src` and a write there, or a write to the lab's `report.md` or `findings.md`; what the rule keeps is the matrix run records under `state/matrix/`. The rule reads
the line as the shell reads its words, per component and per place: a
component is abcd's home folder where it is that name once quotes, backslashes
and a backslash-newline are dropped, or where it carries pattern or expansion
syntax (a glob, a brace, `$'…'`, `$"…"`, a group, `${…}`, `$( … )`, backticks,
a backslash-newline) and sits where the home folder sits: directly under `~`,
`~user`, `$HOME` or `${HOME}`, under an absolute prefix that is or can be the
account's home, or in a relative word resolved in a directory the line does not
fix. A relative word resolves in each of the
directories its command may run in, which one walk of the line works out, so
`*/*` or `internal/*/*` from a repository, and `/tmp/*/*`, name nothing, while a
glob where the home folder sits is read on any line. The walk reads the line's
own text, a `-c` string's or a substitution's commands standing where they are
written, and gives each command the set of directories it may run in and
whether the line fixes that set. A cd inside a `( … )` group or a substitution
holds only there, so what follows the group runs where the line stood before
it; one in a `{ …; }` group holds after it; a cd that fails leaves the shell
where it was, so a command after it may run in either directory, and a relative cd after it starts from every directory the shell may stand in, where each cd went and where the shell stayed (`cd <home>; cd build 2>/dev/null; cd lab/…` reads `<home>/lab/…`), whatever leaves the cd untaken (`true ||`, a branch not taken, `&`, a pipe, `env cd`, `command -v cd`), though a climb above a component the line does not fix (`$ROOT/..`) is not followed from where the shell stayed, a cd an `&&` list joins to an earlier plain cd starts only where that cd took the shell, while one after a cd whose success does not say it moved (`! cd`, a cd reading a pipe, `env cd`, `command cd`, `nice cd`) starts from where the shell stayed too, and a loop's pass does not start again from where an earlier pass stayed; a case arm's pattern inside a group or a substitution closes no group, wherever the case stands at a command's start (after `then`, `!`, `time`, `{`, `do`, `else`, `&&`, `||`, `|`, `coproc` with or without its name, zsh's `repeat N`, or in an `always` block), with its `in` on the next line or with no arm (`case x in esac`); a `(` glued inside a word that the line does not close before a `;`, `&`, a newline or a redirection (`<`, `>`, `>>`, `>|`, `&>`, `<<`, `<<<`, with or without a descriptor; zsh's numeric range `<1-5>` is none) (`echo a(b ; …` or `false a(b >/dev/null || …`, which bash refuses and zsh under `noglob` reads as one word) leaves the rest of the line unfixed, with abcd's home folder among its directories where the line names it, so no cd after it is lost; and `cd $OLDPWD/…`, `cd ~-/…` or `cd ~1/…` (with `:h` modifiers or a `%/*` trim on `$OLDPWD`) starts from every directory the shell stood in on the line, the one the session started in among them and abcd's home folder where the line names it, and leaves the place unfixed. A climb from the session's directory in a cd (`cd $PWD:h:h:h`, `cd ${PWD:h}`, `cd $PWD/../..`, quoted or not) is followed from the directory the walk has the shell in, as it is in a write's target, so a relative cd after it reaches abcd's home folder from a worktree in the store; a trimmed one (`${PWD%/*}`) reaches every folder above that directory up to abcd's home folder, and leaves the place unfixed. The cd reader fails closed: only those exact, known forms are followed. On a line that names the shell's own directory (`PWD`, `OLDPWD`, `pwd`, `~+`, `~-`, `~N` or the directory stack), a cd operand whose value the walk does not fully resolve and can come from that directory (any modifier other than a run of `:h`, such as `:a`, `:A`, `:P`, `:q`, `:u` or `:l`; a nested `${${PWD:h}:h}`; a value the line set from a climb or from another such value, `w=$PWD:h:h:h; cd $w`), can lead to any directory: every folder from each directory the line stood in up to abcd's home folder, and that folder, with the rest of the operand joined to each, and the place is unfixed. So can an operand holding a command's output other than mktemp's, on such a line, where the operand climbs after the output (`cd "$(git rev-parse --show-toplevel)/../.."`), or where a command the line substitutes names a path from where the shell stands (`cd "$(realpath ../..)"`). A plain copy of the shell's directory used as it is (`old=$PWD; …; cd "$old"`, and `root=$(pwd)` or `root="$(pwd)"` with `cd "$root"`), and `cd "$(pwd)"` itself, is a directory the line stood in; any copy, made by `$PWD` or `$(pwd)`, is read so only where the operand uses it untransformed (a trimmed copy, `cd "${old%/*/*/*}"`, can lead to any folder above it, up to abcd's home folder), and any copy, or `$PWD` itself, only as the one operand of a cd: with a second operand (`cd "$root" ../../..`, `cd "$(pwd)" x`, `cd $PWD ../..`) none is a return, and the cd can lead anywhere. A line holding a `( … )` group reads no copy `$(pwd)` made, so `here=$(pwd); (cd /tmp/x && make); cd "$here" && tar -xf /tmp/a.tar` is refused, a known over-refusal. A tree placed on abcd's home folder itself (`cd <home>; cp -R /tmp/prep/lab .`, a `tar -x` run there, a source the line does not name) is a folder on the way to a lab's `state/matrix/` and is refused, while a copy, move or link whose sources are named and cannot be `lab` (`cd <home>; cp /tmp/p/config.json .`) is left alone. Only a command that creates, copies, moves, links or extracts a tree places one there; one that reads a file or changes its metadata alone (`chmod`, `chown`, `chgrp`, `touch`, `ls`, `stat`, `xattr` and the like) does not, so `cd <home> && chmod 700 .`, `chmod -R go-rwx .`, `chown -R "$USER" .` and `touch .` are left alone. The directory after a cd is known only where the cd, after its options, has exactly one operand that cannot split into two: a literal word, a quoted word, a word whose only unquoted expansions are plain names, names whose modifiers or operators keep them one word, or command substitutions (`cd $REPO`, `cd ${HOME}/src`, `cd $PWD/..`, `cd $PWD:h`, `cd ${REPO:-.}`, `cd ${PWD%/*}`, `cd $(git rev-parse --show-toplevel)`, read as its value or, empty, as a bare cd into the home directory), or a quoted expansion of one value (`cd "$d"`, `cd "$(mktemp -d)"`, `cd "${REPO:-.}"`, `cd "${0%/*}"`, `cd "$d:h"`). Any other cd leaves the directory unknown whatever its words spell, since zsh's `cd old new` swaps the first operand's text in the shell's directory for the second's: two or more words (a brace expansion makes them), any other unquoted expansion (`$@`, `$!`, arithmetic, a default that can glob, split or expand, `${d:-*}` or `${d:-$x}`, a subscript, `$d:s/a/b/`, zsh's `$=d`, an array's name or one of zsh's own arrays, `$path`, `$argv`), a plain name or substitution on a line that can turn on zsh's word splitting or `GLOB_SUBST` (`setopt shwordsplit`, `setopt globsubst`, `set -y`, `emulate`), a glob, a quoted expansion that yields one word per element or field (`"$@"`, `"${a[@]}"`, a subscript, zsh's `"${=d}"` or a `(…)` flag), a quoted name the line makes an array (`a=(…); cd "$a"`, `declare -a a`; a declaration with no array option, `export REPO=…`, makes none), an `eval` or zsh's `emulate … -c` whose text can hold a cd (an `eval` of one command's output alone, `eval "$(brew shellenv)"` or `eval $(ssh-agent -s)`, leaves the place unfixed instead, since a swap through that output is no line written by mistake), a `source` or a `.` whose file can, and a cd in a function's body. The text an `eval` or `emulate -c` runs is read by an allow-list: it holds no cd only where every word of it is plain, letters, digits and `_ - . / = : , + %`, and none is `cd`, `pushd`, `popd`, `chdir`, `eval`, `source`, `.`, `builtin`, `command`, `exec`, `emulate`, or a word that defines an alias, a trap, a builtin, a function or a named directory or sets an option (`alias`, `unalias`, `disable`, `enable`, `trap`, `autoload`, `zmodload`, `functions`, `hash`, `setopt`), so `eval alias x=cd; eval x ../..` leads anywhere; a quote, a backslash, a `$`, a backtick, a brace, a glob byte or a `~` in it, or a word the line does not fix, can spell a cd (`c\d`, `c""d`, `x=cd; $x`). The file a `source` runs is read where the line fixes it, under each directory the shell may stand in and in both shells' search orders, and is judged by an allow-list too. A file whose every command is a plain assignment (`NAME=value` or an `export` of one or of a name, whose value reads at most a parameter by its bare name, `$NAME` or `${NAME}`, with no zsh subscript or modifier after it and no other expansion, subscript or array; a `.env` file) may set any name but a parameter bash 3.2, bash 5 or zsh 5.9 reports as its own (measured from each shell) and `CDPATH`, `cdpath`, `HOME`, `PWD`, `OLDPWD`, `ENV`, `BASH_ENV`, `ZDOTDIR`, `NULLCMD`, `READNULLCMD`, `IFS`, `PS4`, `PROMPT_COMMAND`, and bash's `POSIXLY_CORRECT`, `GLOBIGNORE`, `EXECIGNORE`, `BASH_COMPAT` and `BASH_XTRACEFD`, which it does not report while unset, so `set -a; source ./.env; set +a; npm run build > build.log` is left alone; one that also sets `PATH` is read as setting it, as below. Any other file can change the directory unless every command in it is a `[`, `test`, `if` or `case` structure, a plain assignment, or an `export`, `unset`, `typeset`, `declare`, `local` or `readonly` (without `-i`) of a name a virtualenv's or conda's activate script sets (`VIRTUAL_ENV`, `VIRTUAL_ENV_PROMPT`, `PYTHONHOME`, `PS1`, `GSETTINGS_SCHEMA_DIR`, `XML_CATALOG_FILES`, a name opening with `_OLD_VIRTUAL_` or `CONDA_` or ending with `_CONDA_BACKUP`, and `PATH`, below), one of `echo`, `printf` without `-v`, `true`, `false`, `:`, `return` with a number, `hash -r` and `rehash`, `uname` or `cygpath` inside a substitution, or a call of `deactivate` after the file has defined it at its top level, outside any `if`, `case` or loop, with a redirection only to `/dev/null` or between descriptors; every function body the file defines is judged by the same rule, since the line can call it after the source, and `deactivate` is the only function it may define. Any other name (`HOME`, `CDPATH`, `histchars`, `NULLCMD`), any other command (`alias`, `trap`, `read`, `autoload`, `setopt`, `emulate`, `print`, `let`, a loop, another source), a command of redirections alone, a function of any other name, and, anywhere in the file's text, `[[`, `((`, `$((`, `$[`, zsh's `$~` or `${~`, a `${(…)` flag, `${!`, an expansion that assigns (`${n:=…}`), a subscript other than digits, `${n:` followed by anything but `-`, `+`, `?` or `=`, and a `printf` with any conversion but `%s`, `%b`, `%q` and `%%` (a numeric one, `%n` in any length, one an escape spells), a `*` width or precision, or an operand the file does not fix (each read as arithmetic, or storing a count, which can assign) leads anywhere. On the line, a function named `cd`, `pushd`, `popd`, `builtin`, `command` or for a listed command, and a `disable` or `enable`, in the line's own shell make every cd on the line lead anywhere, one written before them included (a function's body, a loop's next pass), and on a line that defines a function so do an `eval`, a `source` and a command word the line does not fix, which can define one; inside a `( … )` they end with it. So do a cd to a named directory (`cd ~name/…`), a cd whose relative operand both shells search where the line can set zsh's `CDABLE_VARS` (`setopt cdablevars`, `set -T`, the `options` array, an option word the line does not fix), a command of redirections alone where the line can set `NULLCMD` or `READNULLCMD`, and a source or an `eval` on a line holding an `alias` anywhere, since the file or the text is read through it. A file that sets `PATH` makes every later source on the line lead anywhere; it also changes which programs later commands run, which the guard does not judge, a known limit. So can a source where the line sets `PATH`, `path`, `HOME`, `FPATH` or `fpath` before it, in any spelling, an expansion that assigns among them (`: ${PATH::=…}`); where the file is there but is no regular file (a pipe, a folder, a path under `/dev` or `/proc`) or cannot be read in full; and where a command before it can name the file: a redirection, a copy, move or link, a command whose word can name it or a folder above it, a word the line does not fix, `print`, an archive, `find` or `xargs` (`git pull`, `npm ci` or `mkdir -p build` before it names none). A command that names none of the file's path can still rewrite it (`git stash pop`, `git checkout`), a known limit. A file that is not there runs nothing, so `source .venv/bin/activate && pip freeze > requirements.txt` and `cd proj && source .venv/bin/activate` are left alone. An activate script virtualenv or uv writes is read whole rather than by that list: a file that is one of the bash templates of virtualenv 20.38.0 to 21.17.5 or uv 0.4.0 to 0.13.15, filled as each tool fills it, cannot change the directory and sets `PATH`, so the same lines after one are allowed; a copy edited in any byte is judged by the list. After a virtualenv script they were allowed at v0.18.3 too. After a uv script they are allowed now: uv's test for `cygpath`, a command substitution run as a command word that v0.18.3 refused (`program-name-unknown`), is read as the `command` builtin it runs, in a stock script only, so a copy whose test runs another program is still refused. Before virtualenv 21.7.13 a folder with an apostrophe leaves the script's quotes unpaired, and a line that sources it is refused as unparsable, as at v0.18.3. Two sources on one line are refused when a relative write follows, whatever the files hold, since the first leaves where the shell stands unfixed for the second; and `python3 -m venv .venv && source .venv/bin/activate && pip install -r requirements.txt > pip.log` stays refused, since the file is one the line writes: make the virtualenv and activate it as two separate commands. A source inside a string a shell runs is judged the same way (`bash -c 'source .venv/bin/activate && pip freeze > requirements.txt'` is allowed, as at v0.18.3): a shell that is its command's whole program, with only plain options before the string and no startup file named on it or earlier on the line, is not read as a command that writes the file, but its own redirections are, so `bash -c 'source ./env.sh && touch stamp' > env.sh`, which empties the file before the string sources it, stays refused; a shell `xargs` or another wrapper runs, which can run the string again, or one handed a startup file is still counted as one that can write it. The file is judged as it stood when the line was checked: one a job started earlier replaces between the check and the run is not seen, a known limit. A line that can set `CDPATH` or `cdpath`, in any spelling or through a name it does not fix (a word that only prints the name, as `echo cdpath` does, sets nothing, and neither does an `eval` of one command's output alone on a line that defines no alias, so `eval "$(brew shellenv)"; cd build && cmake .. > c.log` is left alone), or a session whose environment holds one, makes a cd whose relative operand both shells search (not opening with `./`, `../` or `~`) lead anywhere. After it a relative write, a directory made or an archive unpacked where the shell stands is refused on any line, after a later cd too, since a cd that fails leaves the shell where it was; a path spelled in full is judged as written. A write the line makes through a program the guard does not read as a writer is not caught there, a known limit: the rule catches a mistake. A cd whose
operand the line does not fix (a variable, `cd -`, `~-`, `~N`, a popd with no
pushd before it, a cd searched through `CDPATH`), an `eval` or a `source`,
zsh's `chdir`, `env -C` and more cds than the guard follows leave
the places after it unfixed; text a value places is judged as the same text written in that place, in a write's target, a redirection's, a cd's operand and the command word, whatever set the value (an assignment, a for list, `export`, `declare`, `typeset`, `readonly`, `local`, or `read` from a here-string): a pattern operand reads the same written or placed (`cd */`, `for d in */; do cd "$d"`, `d=* && cd "$d"`), a loop that writes in each folder it lists (`for d in */; do touch "$d/x"; done`) is judged as `touch */x` is, and a pattern of abcd's home folder placed in a cd (`v='.abcd.noinde[x]'; cd ~user; cd $v`) as the same cd written. A loop's body is walked again from where its last
pass ends, so a relative cd a loop repeats leaves the body and what follows
unfixed, and a relative name it writes is judged in each directory its passes
reach. The walk spends one budget for the whole line, 64 passes over loop bodies counted across every loop, a nested one and a string a command runs included, so nesting loops deeper adds no passes; once it is spent, or a pass reaches more directories than the walk follows, no body is walked again: the loop leaves its place unfixed with more directories than the walk follows, and each command in its body is judged in every directory the loop reached. A place holds at most 16 directories, none more than 64 folders deep (a cd that leads deeper is one more directory than the walk follows), and a plain word that names none of the store's folders is not read in each of them, so the time reading a line takes grows with its length, not with its square, its loops' 64 passes included, however many relative cds it repeats (`case $x in a) cd d;; esac` over and over) and however deep its `${…}`, `$( … )` and backticks nest. A function's body, from its definition on, and text run later (a
`trap`'s string, `eval`, a shell's `-c`, a value run as the command word) are
judged in every directory the line names. A command that reads a value
(`echo`, `printf`, `realpath`, `ls -d`, `dirname`, `basename`, `read`, `printf
-v`, `xargs`, `mapfile`) carries it wherever its output is used: in a
substitution standing in a write target, a cd operand, an assignment or a
command word, on the left of a pipe, or into a variable read later; output that
goes only to the terminal or a fixed file moves nothing. A value placed in a
redirection's target (`>`, `>>`, `: >`, `exec 3>`) is a write target. One glob
rule reads both the line and each word: a pattern can match a name that starts
with a dot, since bash's `dotglob` or zsh's `GLOB_DOTS` lifts the shell's own
rule. So `for d in */*/; do (cd "$d" && make > build.log); touch
"$d/.built"; done` or `cd "$ROOT" && for d in */; do (cd "$d" && make >
build.log); done`, bare, in `bash -c '…'` or in `$( … )`, names nothing. A `..`
after `~`, `~user`, a variable or any other component the line does not fix
climbs from a directory the line does not fix and never cancels that
component, `~+`, `~0`, `$PWD` and `${PWD}` are the directory the walk has the shell in, in a cd as in a write (and `$PWD:h` the folder above it, as `$PWD/..` is), `~-` and
`~N` directories the line does not fix, a relative climb through abcd's home
folder from inside it (a worktree in the store) names it, zsh's `#` and `^`
leave a name unfixed, and `tar --directory=<word>` is read as `tar -C <word>`; a bare `$X` standing for a whole path stays a word the line does not
fix, and below a component that can be the home, `lab`, `state` and `matrix`
are read the same way at their own places. Where the walk leaves a place
unfixed, a relative write there is judged in each directory the walk names and
as a target the line does not fix, a write into the directory itself as a tree
placed in each of them. The rule reads
a path by the store's own suffix below abcd's home folder
(`lab/<root-sha>/<lab-id>/state/matrix`) wherever a word, a redirect target or
a cd operand spells it, whatever comes before (`~`, `$HOME`, `${HOME}`,
`~user`, a quoted or unknown variable), a cd operand the line does not fix
keeping its text for a relative cd after it to join: such a word stays one the
line does not fix, so a folder on the way it names is not known to stand and a
write there is refused. A tree placed in a folder on the way is judged by
whether its top name can be the next folder (`state` in a lab's folder,
`matrix` in its `state/`, any name higher up); a name carrying syntax beyond a
plain glob (zsh's `^`, `~` and `#`, a variable) can be any name, and a word a
pattern group stands glued to is read whole, as zsh reads it, the tokenizer
keeping that reading of the command beside its split one. The guard
supplies no value for `$HOME` or any other expansion, and the allow store, the
stop and the settings file keep their own reading; reading the records is not
refused. A line that
sets `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` or `XDG_CACHE_HOME`
for an abcd command that starts a runner (a step, a build, a matrix cell's
launch, a driven drain, a planning or a retrospective interview) is a
**block** (one `abcd-runner-xdg-home-*` entry per command, and
`abcd-runner-xdg-home-any-program` under another program named for abcd;
every `abcd build` command is refused, `build status`, `receipt` and `record`
among them, which start no runner, and the matrix entry reads `launch` as any
operand, so a matrix report of a run named launch is refused too), and so is one that sets them for opencode itself
(`agent-launch-opencode-xdg-env`), since opencode keeps its configuration, its
stored approvals, its state and its model catalogue under them; the runner itself does
not refuse the variables (dcn-2612100943315087). The
five merge ids, the sixteen any-program ids, `implement-stop-store-write`,
`facilitator-store-write`, `needs-store-write`, `spend-store-write`, `lab-matrix-store-write`, `forge-review-approve`, `github-settings-person` and `gh-flag-before-verb` are reserved, so a
repository's `.abcd/guard.json` cannot declare an entry under them.

The guard holds against an agent merging or approving by mistake, not against
a determined one: an agent runs with the person's own credentials, can point
origin at another repository, and can reach the forge by routes no command line
shows.

## The GitHub settings rule

While `facilitator.mode` is `auto` no person watches a session, so the guard
refuses, as `github-settings-person`, a command that can loosen a setting on
GitHub (iss-2612251722010994). It reads the mode as the merge rule does, and
only once a line holds one of its shapes, so other commands cost no fetch. The
shapes are these:

- a `gh api` call that deletes, replaces or patches a ruleset, of a repository
  or an organisation, or a branch's protection or anything below it, a first
  protection included;
- a `gh api` `POST` below a protection's restrictions, which adds who may push;
- a `gh api` `DELETE` of the vulnerability alerts or the automated security
  fixes;
- a `gh api` `PATCH` or `POST` to the repository itself (`POST` is what gh
  sends when a body is given and no method is named) naming its visibility or
  default branch, whatever the value, or setting any `security_and_analysis` field to
  `disabled`, to a value the line does not fix, or to one read from a file, or
  taking its body from gh's input option, wherever that body is typed;
- a `gh api` `POST` that renames a branch, whichever branch it is;
- a `gh api graphql` call with a mutation typed on the line that rewrites or
  deletes a ruleset, or creates, rewrites or deletes a branch protection rule;
- a `gh repo edit` that changes the visibility or the default branch, or turns
  secret scanning, push protection or advanced security off;
- the remote-configuration apply verb with its confirmation, under any program
  name.

A method the line does not fix counts as the refused one, and a script the line
runs is read too. Everything else passes: a setting not named here is not
judged, bypassing push protection for one secret among them.

The rule cannot judge which way a change goes, so it refuses one that only
tightens as well. The refusal says so and names what is left: the forms that
only add (a new ruleset, or a required status check or required signatures by
`POST`), asking the person, or queuing the step for their return; and it says
not to send the refused change another way. Where the registry's entry for
deleting a repository through the API matches the same line, this refusal
speaks for both, and that entry refuses what it refused in every mode.

A mode that cannot be read counts as `human` for a merge; here the same shapes
are a warning, whether or not the person is away, and a script then gets none.

It catches mistakes, not intent: like the merge rule, it cannot hold against an
agent that runs with the person's own credentials. It does not see a change
sent by anything but a `gh` command the guard can read, the apply verb aside; a
command whose address, fields or program the line does not spell out; a change
whose content is not on the line, a body for the repository itself aside; or a session in another checkout, on a host
that runs no hook, or on a release older than the rule. It does not judge
access, what Actions may do, the security settings it does not name, or harm
that loosens nothing. The full check, which judges the direction of each
change, is not built (iss-2612111802085221).

gh's flags are read after the command. A `gh` line with a flag in front of its
verb, other than the repository, help and version flags, is refused in every
mode (`gh-flag-before-verb`) where a verb a rule reads follows: the guard does
not work out how gh would read it, and the command written first, with its
flags after it, is always open.

## The question gate

The hook also answers for the host's question tool (itd-2609212130146198,
spc-2610030944505997), and there it checks abcd's own questions rather than
consulting the hazard registry. It decodes the tool's questions into the field
view of `internal/core/question` (the host's JSON key names stay in the
surface) and decides whether the question is abcd's by its header alone
(itd-2610230756259215 decision 36; spc-2610301917245442, step 3): a header in
abcd's grammar, which is `Q` and the question's number with
an optional part letter and an optional total (`Q1`, `Q1a`, `Q2/5`), or the
older form opened by a role word from `Limits.ChipRoles` (`Product Q2`, `Setup
Q1/4`), still read. Any other question is another tool's and runs unchecked,
exit 0, wherever it is asked and whatever the mode names. It is unmarked too,
except where the badge shows and the mode names somebody: there it is marked
open under that mode, with no mode written and no rule read, so the answer
resets a mode the agent set before a question whose header then missed the
grammar (`Q 1`, `q1`, `Q1A`, or none), rather than leaving it parked for the
next question to inherit. The
mode once made a question without a header abcd's too (itd-201 decision 10),
and so held another tool's question, asked while it named somebody, to abcd's
rules; the header alone draws the line now, and the compensating control for an
abcd question that forgot it is the pages and the question-writing agent
teaching it.

abcd's question is held to the field limits (`question.CheckLimits`) wherever
the hook runs, managed or not: the setup interview asks before a repository is
managed, and the limits need no managed checkout: where neither file sets them they are abcd's defaults. The limits are the resolver's
(`layered.QuestionLimits`, itd-2610301914350541): `question.Default` with the
rows, label words and description sentences the repository's
`.abcd/config.json` sets as `question.rows`, `question.label_words` and
`question.description_sentences`, at the root the rules loader resolves rather
than git's toplevel, each tightened where the person's own
`~/.abcd.noindex/config.json` sets it lower. On a stage of a walled launch the
check keeps abcd's defaults, reported as `bundled`, as the GRILL domain that
stage's prompt hook injects does: the working tree's `.abcd/config.json` there
is the lane's own writing. A value the resolver read and refused, outside its
bounds, not a whole number, another key under the same namespace, or a
personal value looser than the limit in force, refuses every abcd question
with the host's deny, whatever the question holds and nothing falling through
to the defaults: one head line, "Blocked by the abcd guard (question tool): a
question limit in this repository's configuration is refused, so abcd asks no
question until it is fixed.", the resolver's refusal naming the file, the key,
the value and the bounds (or the limit in force and the file that set it), and
one line stating every key's bounds from `question.Bounds`. It names no asking
rule, so the agent fixes the file rather than redrafting the question. Where the badge shows and the mode names somebody, the question is marked open under that mode and no mode is written, so the next message's reset returns the mode to managed; elsewhere nothing is marked open. A layer the resolver could not
read (a `.abcd/config.json` that is a symlink, not a regular file, not one
JSON object, holds a key twice or is over the resolver's size cap, a
`~/.abcd.noindex/config.json` the account cannot vouch for, or an unresolved
home) leaves abcd's question checked at abcd's defaults, loudly: one line,
"abcd guard: NOT CHECKED at this repository's question limits", naming the
file and saying the question is checked at the defaults instead, leads a
deny's reason or a rows note, and otherwise goes to stderr with exit 1, so the
question is never admitted silently. Another tool's question runs unchecked
whatever either file says. The addressee the product thinker's register rule
reads is decided tab by tab: a tab with an older-form header by its own role
word, never by a mode the gate is about to replace with it, and every other
tab by the mode's person where the badge shows and the store was read, since a
number names no person and the agent sets the mode before asking (decision
37), and by nobody elsewhere; each tab's `addressee` in the verdict is the
person it was judged for; the binary's verb list is read from the command tree
and passed in. The register rule refuses a record number, a command, a code
name (a snake_case word, a camelCase word with two inner capitals, a name
written as a call or a source path, never one in quotation marks), and a word
below the product thinker's knowledge floor (iss-2611252121330106). The words
are one list in `internal/core/question`, which a test holds equal to the
table the floor's own page carries
([`knowledge-floor.md`](../glossary/interview/knowledge-floor.md)); each word
found on a tab is one finding, at its first use, naming the plain words the
list gives. A word counts whole, in any case, in the plural and in the other
forms the list names, joined to another by a hyphen included, and not inside a
longer word. One the tab's question text introduces in one sentence before its
first use passes on that tab, the floor's own rule. The sentence is read by
its shape: the word opens it, bare or after "a", and it goes on to say what
the word is or means without using the word again, or it ends on what the
thing is called; "the merge" is a merge the reader is taken to know, so it
introduces nothing. A sentence opening on a term the word starts ("A push
notification is a message the app sends.") introduces that term alone. A short
form the list names (CI, a PR) is introduced on its own, or in the sentence
introducing the word, and is never introduced by its own long form ("A PR is a
pull request."). No configuration lists further words or excepts any: the
question limits' namespace takes its three keys alone. The row limit is
estimated with the host's frame measured at 80 by 24, and a side preview on
any option is refused, because the host hides every option's description while
a preview shows (the layout intent's decision 20). The rule `auto-facilitator`
reads `facilitator.mode` at the default branch: on auto, a tab for the
technical facilitator is refused unless its question text holds a line `Only
you: <class>, <reason>`. Every finding refuses at once with the host's deny,
whose reason is one head line, "Blocked by the abcd guard (question tool): N
part(s) of this question break abcd's asking rules; fix each and ask again."
(the auto route in its place where `auto-facilitator` refused), counting every
refusing finding, then one line per rule and tab (spc-2610301917245442, step
2): `question.GroupFindings` folds the findings into one group per rule and
tab, in the order the first of each appeared, keeping the first finding and a
count, and `question.RenderGroups` writes each group as the first finding's
line (the tab, the part, the value, the limit and the remedy) closed by "(and
N more such lines)" when the rule broke more than once on that tab, the
register rule's naming each further value as well, each line through
`termsafe.Sanitize`. The last line, unless every tab is to be decided, points
at the question check and the writer: it says to check the next draft with the
question check, naming its command, before asking it, or to draft it through
the `abcd:question-drafter` agent, which does. Every rule on every tab is
named, with no cut. The refusal's size follows the limits, not the payload:
past the count findings, `CheckLimits` checks only the first
`QuestionsPerCall[1]` tabs and the first `OptionsPerQ[1]` options of each, and
a rule that adds one finding per line of question text, the em dash in a list
item, is one line per tab; the register rule names each word once per tab, so
its line is bounded by the list. A refusal is at most the rules times the
checked tabs, the call's count finding and four fixed lines. The ten-line cut
it replaced named only the first findings of a refusal past ten, and the agent
fixed those, asked again, and was refused for the rest. The rows limit is the
one finding that does not refuse on its own (iss-2610070637562567): a question
whose only findings are tabs over the rows limit is admitted as any admitted
question is, marked open where the badge shows, and the hook prints one object
on stdout whose `additionalContext` tells the agent, after the question
returns, which tabs ran over, their rows and the limit, that the question was
shown, and to check the next one with the question check before asking it or
draft it through the `abcd:question-drafter` agent (`question-drafter`,
`agents/question-drafter.md`), which runs that check. It sets no
`permissionDecision`, which would bypass the host's own permission flow, and
never tells the agent to ask again, because the person may already have
answered. A refusal for that question was a redraft of a question the person
was ready to answer, and a tab cut at the foot of a short window costs less.
Beside any other finding, the rows finding is named in the deny but is not one
of the parts to fix (iss-2610100626327722): the head line counts only the
findings that refuse, and the rows findings follow them, one line per tab,
under one line saying the rows limit does not refuse on its own and the
question would have been shown. Listed among the parts to fix, it read as a
cause, and the agent cut a question the gate would have shown. The hook
refuses and never rewrites: the host lets a pre-tool hook replace a tool's
input, and a rewritten question would put words in the agent's mouth that
neither it nor the person chose. A questions field the check cannot read is
not a decision: the question runs and the hook says so on exit 1. One
exception is refused instead: An object of the input that carries a key twice,
or a key the check reads under another case, is denied with the host's deny
naming the key and saying to drop it, since the check would judge one value
while the host could show the other; the question check exits 2 on it. A
payload whose outer JSON does not decode is the same case: the hook reads its
`tool_name` on its own, member by member, and a question tool fails open in
the question's wording; a payload whose tool cannot be read fails open naming
no tool. Neither echoes the decoder's text, which can name a Go type.

In a repository abcd manages, abcd's question is never refused for the
waiting-on mode reading `managed`
(iss-2610100626211810): refusing it while the mode read managed refused an
interview intermittently, whenever the mode had been reset between two
questions. A number header names no person, so the agent sets the mode to the
person the question is for with `abcd mode` before asking it (decision 37),
and the gate, admitting it, sets nothing and marks it open under that mode, so
the answer's reset returns the mode to managed. An older-form header names its
person in its role word, so when the gate admits a question carrying one, it
derives the state from the role and sets it:
`Product` names the product thinker, and `Tech` and `Setup` name the technical
facilitator. `Setup` is the setup interview's chip, whose questions (the
repository's visibility, its keys, the oracles it connects) are about how abcd
is installed and run, the facilitator's half; a call whose tabs name both
people sets the product thinker. A chip naming someone other than the mode
names re-sets the mode, because the status line names whom the question on
screen is for. The gate writes a `question_open` marker in
`.abcd/.work.local/` first and sets the state second, so a failure between the
two leaves a marker that no longer matches the state in force, which the
answer clears with the state left alone, rather than a parked state with
nothing left to reset it. The answer resets the state to managed and clears the
marker only when the marker's word matches the state in force (or the state
store cannot be read); a marker naming another state is cleared and the state
left as set, and `abcd mode <state>` clears a marker naming another state,
keeping one naming the state it sets. The plugin's `PostToolUse` hook on the question tool runs the reset when the
answer comes back, and the rules loader's prompt
hook runs the same reset on the next human message, the fallback for a host
that does not run `PostToolUse`; whichever runs first clears the marker, so
the other changes nothing. `abcd mode` remains the way to record whose answer
is owed at a stop that is not a question, as it is before a question headed
with abcd's number. Where the badge does not show, the mode is neither read
nor set. A mode store the gate cannot read leaves abcd's question judged all
the same, at the limits in force: an older-form header names whom its tab is
for, and a number header loses only the register rule, which follows the
mode, the verdict naming the store and that rule as unread. One that breaks a
rule is refused, and any other runs with no mode set and no marker written.
One line says so, "abcd guard: the mode store could not be read", naming the
register rule where it was not applied, at the head of a deny's reason or a
rows note and otherwise on stderr with exit 1; with a layer of the question
limits unread as well, that layer's line follows it, one line per store. A
checkout git will not name the root of leaves a number header's register rule
unapplied the same way, the line naming the failed root lookup. A question
with no header in abcd's grammar is never judged by the mode store: an unreadable
one leaves it running unchecked, as a readable one does, but unmarked and with nothing said. A state
file or marker the gate cannot write, a read-only tier among them, is not a
decision either: the question, already judged, runs and the hook says so on
exit 1. The manifest's pre-tool-use matcher names the
shell tool, the question tool and the host's file-writing tools, and nothing
else.

**Checking a draft before it is asked** (itd-2610230756259215,
spc-2610301917245442). The gate's decision is one function,
`question.Decide`, over the field view and a `question.State` (the away
record, whether the badge shows, the mode's person, the binary's verbs, and
each store the reads could not make), and `questionState` makes those reads,
while `readFacilitator` reads `facilitator.mode` once the draft is decoded,
only where a tab could be judged. The hook calls them and then acts on
the verdict, its writes (the marker, the mode set from a chip, the rows note)
all after the decision. The question check calls the
same three and writes nothing: no marker, no mode, no branch record, no log, so
the status line never names a person for a question that was never asked. It
reads the draft from the file its one argument names, or from stdin when the
argument is `-` or absent, and takes it as the host question tool's input, `{"questions": [...]}`, decoded as the
hook decodes it, or, when its flag for the structured form is given, abcd's structured question type
(`question.Ask`), decoded strictly, its structural findings reported under the
rule `structure`, and composed through `Ask.Fields` into the host's input, so
the material comes first, the `Now:` and `Change later:` lines next, the
question last and the decide-later option last; a line the draft does not
carry is named by the limits check, never invented. Its JSON
(`_type` `abcd/question-check/v1`) carries the binary's `version`; `form`, `host`
or `ask`; `abcds`, whether a header is in abcd's grammar; a field named hook, the outcome, what the
hook would do with the draft in this checkout now (`admit`,
`admit-with-rows-note`, `refuse`, `refuse-away`, `admit-unchecked` for a
question that is not abcd's, `unchecked` for an admission on the loud status
because a store could not be read, abcd's question checked all the same);
`depends_on_state`, set wherever a mode set or the person marked away before
the ask could change that; `partial` and `unread`, naming each store the
decision needed and could not read and the rules it therefore could not
apply; `badge`, whether the status line shows abcd's badge here (abcd manages
the checkout and its local tier is present), the value the hook decides with,
so a tab `unnamed` under it was checked with no mode set while one without it
is checked where no mode is read; each tab's `addressee` and, where an
admitted chip would re-set the mode, `addressee_changes`; every finding with whether it `refuses`;
`by_rule`, the findings folded one entry per rule and tab with the first
echoed value and a count, the groups the deny names one line each (the
register rule can take two on one tab, its words below the knowledge floor
apart from its record numbers and commands and marked `floor`); `rows`
per tab (`header_and_frame`, `question_text`, `options`, `total`, the split
the rows rule computes) with `rows_limit`; `limits` and `limits_source`, the
three figures the draft was judged at (`rows`, `label_words`,
`description_sentences`, the limits the hook holds abcd's question to, the
defaults where a file of them was unread) and where each came from (`bundled`,
`.abcd/config.json`, or `~/.abcd.noindex/config.json` where a personal value
tightened it), `rows_limit` equalling `limits.rows`; `refused`, in their place
while a limit is refused, naming the key, the value, the bounds and the file,
and for a personal value that loosens the limit in force and the file that set
it (itd-2610301914350541); and `ready`, the input to ask, left
out when the hook would refuse or a limit is refused: the draft's own value, every key the check
does not read (such as `multiSelect`) kept, for the host form, and the
composition for the structured form. The verdict holds between a verb and a hook of the
same version, which is why the version is reported. Its text render prints
the outcome, the rows of each tab, the finding lines written by
`question.RenderGroups` from the groups the deny writes, the refusing ones
first and those the hook does not refuse on after them, then the auto route
where that rule refused and the pointer line where a tab is still to be
asked, so a line the check shows is the line the hook would refuse
with, byte for byte.

**While the person is away** (spc-2610180914469489, "The question reroute";
dcn-2610180937177502, dcn-2610181003477194), the gate reads the away record
(`internal/core/autonomy`, the person's word that they are away, set through
`abcd mode`) before anything above. While it holds, every call to the question
tool is refused with the host's deny and one reason, whatever the chip: abcd's
question or another
tool's, chipped or not, and a questions field the check cannot read alike,
from any working copy of the repository. Nothing past the away check runs, so
no mode is set from a chip and no question is marked open; the badge's
chip-set path is never reached while away. The reason names none of the asking
rules, so the agent reroutes the question rather than redrafting it. It routes
the question by the act it asks about (`autonomy.QuestionRoute`, which carries
the list of acts only the person may approve): such an act is queued with
the queue `abcd mode` keeps for their return, and the session carries on with
other work. The acts are an embargo close's approval digest, the embargo
triage verdict, the drain's hand-back, the confirmed apply verb for remote
configuration, a release sign-off (a cut, or a step of one, that asks for the
person by name or that no standing instruction of theirs allows; a standing
permission for automatic cuts stands, and the away mode adds none), pushing,
opening or merging a pull request without a standing instruction of the
person's (the away mode is never that instruction), publishing, a visibility
change or an outward comment or message, a new dependency, a secret, a
credential or an App, a step only a website or a browser can do, a
destructive act, anything that spends money, and any other act a command page
or a brief invariant names as the person's. Every other question, product or
technical, is decided and recorded with `abcd decide`, with its grounds and
how to reverse it. With `facilitator.mode` on auto, the list drops the embargo
triage verdict and the drain's hand-back, which auto grants an agent as the
technical facilitator's (dcn-2612111730178396), beside the landing line it
drops for the same mode. The verdict on a report from outside the project is
not part of that grant and stays the person's, an author who is not known
counting as outside, which the auto line says (adr-2612241302351648). It drops the embargo close's approval digest too, and
auto grants publishing an advisory once a published release holds its fix and
closing one whose verdict is `not-a-vulnerability`, each only with every step
`commands/embargo.md` gives for it, under Publish or Close there, and neither
where a step would mean opening a report from outside the project; it grants
no other publication or outward message
(dcn-2612251306097571). Its publishing line leaves out a release that a
standing permission in the repository's own rules on its default branch covers
(`04-launch.md`, "The sign-off"): the route grants none. **Nothing detects the
act mechanically:** the agent
classifies its own question from the reason's list, and the guard's registry
entries enforce only what they name, a force push and a skipped hook among
them. An away record or lock the store refuses reads as not away: the question
is checked as if the person were present, and the hook says so on stderr, with
exit 1 where it would otherwise admit the question silently.

## The created-branch recorder

The pre-tool-use hook also records each branch a shell command creates, for
the away mode's reading of the session's own branches (itd-2610180912189125,
spc-2610180914469489 step 3). The stacked drain branches of 2026-10-17 were cut
with a plain `git worktree add` and left no upstream, no entry in the
coordinating copy's reflog, no run state and no record id, so nothing else could
tell they were the session's. Before the guard judges the command, the hook
reads it for `git worktree add -b|-B <b>`, `git switch
-c|-C|--create|--force-create <b>`, `git checkout -b|-B <b>`, `git branch <b>`
and `git branch -c|-C [<old>] <b>` (each recorded only when no branch of that
name exists yet), a bare `git worktree add <path>` (the branch git names after
the folder) and `git worktree add <path> <branch>`, and `git branch -m|-M
[<old>] <new>`, which carries a record from the old name (the current branch
when only one name is given) to the new. Branch names match
as whole names, so `feat/x` never stands for `feat/x2`. A word a substitution
or a variable prints is read as no branch.

The record is kept whether or not the person is away, under the working copy's
key (the reservations' copy key) in the away store, `~/.abcd.noindex/away/<root-sha>/`,
written under the store's lock through its atomic writer, in a list capped at
the hundred most recent, the oldest dropped. The recorder records and **refuses
nothing**: a store it cannot write leaves one stderr line and the command goes
on to the guard's own judgement, and a checkout abcd does not manage (no
`.abcd/` at its root or at its main worktree's) records nothing. A record made for a command that then fails names a branch that does
not exist, and the away mode's reading ignores it.

The hook reads only git command lines, so a branch the worktree store's add
verb makes or checks out never reaches it. That verb records its branch itself
once the worktree stands, in the same list under the session copy's key, with
the host session its environment names (iss-2611211734561033). A store
worktree added on a branch the list holds stays the copy's after a new branch
is cut inside it (iss-2612011425290581). The store's start record names the
branch the worktree was added on, and the branch checked out there now is read
as the copy's whatever its name, with no session recorded for it, but only
when its own history (its commits not in the default branch as last fetched)
holds a commit the recorded branch's reflog set other than by creating it.
That commit is the proof it was cut from the recorded branch. The record
outlives its worktree, so a worktree made again at the same path by other
means is admitted by nothing, and a reflog or history that cannot be read
admits nothing. A branch that merged the newer one is then read as stacked on
it, not on the branch it was cut from. The branch the worktree was added on,
once it is checked out in no worktree, is superseded for stacking by the
branch admitted so: it is never read as the base of the newer branch, nor of
a branch that holds the newer branch's head. Its own commits not pushed are
still owed until the person retires it.

The working copy's HEAD reflog is evidence too, a branch it ever checked out
being a candidate for the session's own, except in the repository's main
checkout while another live session started there as well
(iss-2612162309243963). Every session started in that checkout moves the one
HEAD reflog, so a peer's old checkouts would read as the stopping session's
work. There the reflog is no candidate at all. The candidates are the
created-branch record and the store worktrees this copy's sessions made, each
kept only while it holds a recent commit of the person's or a live
reservation links it; recent authorship is that filter, never a source of
candidates. The run lanes and the heads of pull requests a live reservation
links are own besides. The note naming the shared checkout says the reflog
was set aside. A branch that only the reflog named,
the one checked out now included, is then not owed to the session. A branch
the session's checklist has dropped is not owed either while its tip is the
one recorded at the drop (the checklist chapter, "When the list is behind").

The away mode's reading treats each record as evidence of whose a branch is.
A branch recorded with the stopping session as its creator stays that
session's. A branch recorded with another live session as its creator is that
session's, and the stop check leaves it out and names the holder. A record with
no session says nothing of whose the branch is; it was written before sessions
were kept, or by a hook with no session id. Such a branch stays owed, with one
exception. When it is checked out in a worktree of the machine-scoped store
other than the stopping session's copy, and another live session works in the
repository, the branch is left out of the owed work. A note names it and says
to leave it unless this session made it. A store worktree is where one session
works apart from its peers, and nothing ties it to the stopping session, so the
stop never tells that session to finish or push its branch. A branch with no
session recorded that sits anywhere else (checked out in the same copy, in a
worktree outside the store, or nowhere), while another live session works in
the same copy, stays owed, so the session's own unrecorded work is still
caught. The stop names it as owed only if this session made it. It tells the
session that made it to push it if its standing instruction allows, or, when
the person has said pushes wait, to queue the push naming the branch. It says
that otherwise the branch is a peer's and must be left untouched: never
committed to, merged or pushed. A branch whose creator is recorded keeps the
usual instruction. The arming of the session's own pull request, which
`abcd land`'s release hold forbids while a copy other than the one that may
land it cuts a release, waits for the cut: it is left out of the owed work and
named in a note giving when the reservations were last fetched. It stays owed,
said in a note, when no fetch is stamped in the session's copy or the worktree
the branch is checked out in (a stamp dated ahead of the clock counts as
none), when the newest stamp is more than two hours old, when more than
sixteen release reservations are listed, when the branch is checked out in a
worktree past the three the check judges, when a release dated ahead of the
clock has not been sighted there, since the check reads the hold without
writing, and when it reads a sighting kept in that copy of a release
reservation and git tracks a file in the folder the sightings are kept in, or
cannot say whether it does: the check asks this once, of the whole folder, a
question stricter than land's of each sighting, so it then trusts no sighting
there and judges no hold. Where that copy keeps no sighting of a release
reservation listed, git is not asked and the hold is judged as usual. A push,
a merge-in, failing checks and a conflict stay owed.

## The hold on a sub-agent's writes

A sub-agent reads the repository's conventions before it writes
(itd-2611251725190796, spc-2611251757228271; the refusal is ruled in
dcn-2611251823160636). In a repository abcd manages whose rules are on, the hook
refuses a sub-agent's write, with the host's deny, until a call of that
sub-agent's own has named the conventions file: `AGENTS.md` at the checkout
root, else `CLAUDE.md`. The arm is `subagentHold`
(`internal/surface/cli/guard_subagent.go`), asked before the file-writing
tools' own gate and, for the shell tool, once the session's root has resolved.

**What is a write.** A call of one of the file-writing tools, wherever the file
lands, and a shell line that makes a commit or sends one: `git commit`, `merge`,
`rebase`, `cherry-pick`, `revert`, `am`, `pull` and `push`. `guard.RecordActs`
reads each command of the line after the guard's own tokenizer, steps the words
the registry's walker steps before a command (assignment words, the reserved
words `if`, `then`, `elif`, `else`, `do`, `while`, `until`, `{` and `!`, `coproc`, `function NAME` and
`repeat COUNT`; a function in any other form is held by the guard as
`function-form-unread`, and is read as an act, so the hold asks) and git's global options with their values, and takes the
subcommand by position, so `git stash push` and `echo git commit` are no write. A
word a substitution or a variable prints is allowed as a global option's value
and after the subcommand; as the program, an option word or the subcommand it
reads as no act. A command run through a wrapper (`time`, `env`, `sudo`,
`sh -c`, a script, an alias) is not seen, and neither is `abcd land`, since what it sends was held at
its commit. Any other shell command goes on unasked: no closed reading of a line
tells a write from a read, and an edit made through the shell is held at its
commit.

**What is a call.** The guard reads a call of a function the line defines in one
shape: the function is one command of a fixed program that runs no other
command, its arguments read only as `"$@"`, `$@`, `"$1"`…`"$9"`, `$1`…`$9`,
`"${1}"`…`"${9}"` or `${1}`…`${9}`, and the call stands where a command starts on the line itself;
the line is then judged again with the call replaced by the command its words
make (`functionCallReadings`). Every other call, with words, of a function that
reads its arguments is blocked as `function-form-unread`, so
`greet() { echo "hello $1"; echo bye; }; greet world` is held. A line that
names one of zsh's `functions[`, `aliases[`, `galiases[`, `saliases[` or
`dis_functions[` tables anywhere on the line, inside an expansion or a quote
too, runs `functions -c` or `-M`, defines several names with one `()`, or runs a
command through zsh's `-` modifier is held the same way, since each can change
what a name runs where the guard does not see it.

**What is a reading.** The sub-agent's own transcript is read once at the held
call, from where the host keeps it beside the session's
(`<session>/subagents/agent-<id>.jsonl`), and judged by `history.JudgeSubagent`,
the judge its stop uses ([`11-history.md`](11-history.md)). A call that is not
itself a write and names the file, as a whole name, is a reading: the host's
reading tool, `cat AGENTS.md` in the shell, a search for it. So is one that names
a build lane's own brief (`.abcd/.work.local/run/<run>/<lane>/brief.md`), which
carries the conventions whole. Naming is the test: the hold proves a skipped
reading and never a careful one. A reading is kept as a fact beside the rules
loader's ledgers
([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)),
and every later call answers from it.

**The refusal** names the file and the root abcd looked in (the root left out
where its path holds a space or a byte the start message would not print), says which calls
pass, that the read goes in a call of its own, since one in the same shell line
as the held command is not counted and one sent in the same turn may not be, and
says to send the write again after it. It does not give way after some number of
refusals: that would let through one that declines to read. So a sub-agent whose
every tool writes can name the file in no call that counts, and stays held. The
refusal says what such a one does, which is to end and say so to the session that
started it, never held for this; its stop's line says its writes were held. None
of the agents the plugin ships is one. A sub-agent the start hook never reached is held too: the guard asks
the start hook's own test, and the refusal is what tells it.

**Who is never held.** The session itself, whose calls the host's payload names
no sub-agent for; abcd's four cold-reading agents, by the type the host names; a
drive's stage, whose brief carries the conventions; and a sub-agent that never
writes, for which no store is read. Nothing is held in a repository abcd does
not manage, where its rules are switched off, or where neither file stands. A
run in the checkout exempts nobody.

**What cannot be judged is not held.** An agent or session id that can key no
fact, a fact that cannot be read, git that does not answer inside the hook's
deadline, a rules file that will not load, a payload with no absolute transcript
path, and a transcript that is absent, empty, unreadable or over the size abcd
reads each let the write go on to the guard's other checks. Where there is a key
to keep it under, a fact says why, and that sub-agent is not judged again, with
one exception: an absent or empty transcript is one the host has not written yet,
so the next write is judged on what stands then. Its stop
keeps a line saying so, which the staged listing prints, where its transcript shows no reading
([`11-history.md`](11-history.md#a-stopping-sub-agents-line)).

## Fail-open-loud

A broken guard never bricks a session and never silently stops protecting one.
The installed hook wraps the binary in a shim: the binary's own three statuses
pass through untouched, and anything else means the binary did not run at all,
which the shim reports as an unmissable `UNGUARDED` warning while letting the
call through. A guard killed by a signal (an exit above 128, which a resource
limit or the host's timeout leaves) is not one that failed to start: it was
judging the call and did not finish, so the shim holds it, exit 2 with its
`FAILED TO RUN` line, rather than let a command run that the guard may have
been about to refuse. A drive's stage does not fail open at all: there the
hook denies a call it cannot judge rather than let it through with a warning,
one of the run's walls [`35-drain.md`](35-drain.md#the-run) sets out. Where the person opts into dogfooding, a dogfood build's
exit 1 is judged again by the installed release, whose deny stands, and a
dogfood build that fails to run hands the call to the installed release
("The dogfood store" in
[`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)).
One state is the exception, and it blocks on purpose: while
anything stands at `~/.abcd`, the name abcd's folder had before
`~/.abcd.noindex`, the hook exits 2, the host's blocking status, on every call
the matcher hands it, with the stop's line on stderr. The reason is that abcd
reads and writes nothing in either folder while the old one stands, so a call
let through would run unguarded for as long as the folder stayed, and a session
that does nothing else until the rename was the cost accepted instead
(spc-2610031309233367, open question 3). The rename clears it:
`mv ~/.abcd ~/.abcd.noindex`, the one shell command the binary still admits, and
only while the old folder stands alone. With no plugin-root binary, the state a
plugin update leaves, the shim blocks the rename too, and with both folders
standing the binary refuses it, since it would move the old folder into the new
one; either way the move is the person's, in a plain terminal
([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)
gives the stop's whole account).

The warning names the tool whose call went through unchecked —
shell commands, questions through the host's question tool, or file writes
through the host's own tools — read from the hook payload. The shim reads that
payload once, through a command
substitution, and hands the binary what the substitution kept: the payload
less its trailing newlines, and, under the bash 3.2 that serves as `/bin/sh` on
macOS, less any raw NUL byte, which that shell drops silently. Neither changes
what a conformant host means: its JSON carries no raw NUL, since JSON escapes
one as `\u0000`, and a trailing newline is whitespace to JSON. A payload that
does carry a raw NUL reaches the binary with the byte gone rather than as an
unreadable payload, and one over the size cap only by trailing newlines comes
under it.

A hook that waits is as unguarded as one that fails, so the hook bounds its
own time. Its first git calls, the lookups of the checkout holding the session
directory and the call's `workdir` for a shell command and of the one holding
the session directory for a question, run under a five-second deadline
(`guardGitBudget`, through `rules.ResolveContext` and
`gitutil.ToplevelContext`). Every later git call reads the configuration those
lookups read, so a configuration git cannot finish reading, such as one that
includes a named pipe, is caught there: git is killed, and the hook fails open
loudly with a line naming git, the deadline, the directory and that cause,
where it would otherwise have held every call until the host's timeout and
then let it run with nothing said. The manifest gives the pre-tool-use hook
no timeout of its own, so a slow first download always finishes there
(iss-323); a git that hangs later in the check, on a call not yet bound
(iss-2611100548341325), is bounded only by the host's default for the hook.

The states that can independently be false are reported outside the session, on
`abcd ahoy`'s `guard:` line: whether the hook is installed, whether the binary it
calls is reachable, and whether a hazard registry is armed. A repo
`.abcd/guard.json` that will not load drops the repo's own overrides while the
bundled hazards stay armed, and that middle state is reported as itself rather
than folded into either extreme. The three states — clean, repo layer dropped,
no registry at all — are decided once, in the core, and every caller formats
the same answer.

One limit is not among those states, because it is never false: the guard's
reach. The manifest's pre-tool-use matcher hands the hook the shell tool, the
question tool and the host's file-writing tools (`Write`, `Edit`, `MultiEdit`,
`NotebookEdit`) and nothing else. A sub-agent's write is held until it has read
the conventions ("The hold on a sub-agent's writes"); past that, a file those
tools write is judged by what it is and where it lands: The stop's files and
the setting naming where a stop is read, `~/.abcd.noindex/config.json`, and a
working copy's five checklist files, `checklist.live.json`,
`checklist.last-good.json`, `checklist.json`, `checklist.untold.json` and
`checklist.dropped-heads.json`, are denied wherever they stand;
on a drive's walled stage, a file outside what the stage may write is denied,
its path judged collapsed and as the kernel walks it, a `..` after a link
stepping up from where the link leads, and denied too where the two forms name
different files or the path holds a NUL byte (`StageWriteRefusal`;
iss-2612090408201257), though the guard reads the tree once, before the host's
tool runs, so a directory swapped for a link after that judgement is not caught;
a file whose path the guard cannot read to its end is denied; a record, under a
record family's folder (`recordid.FamilyRootDirs`), new or tracked, in a main
checkout is denied whatever the count of live sessions there, since only an
agent writes through these tools and an agent writes records only in a linked
worktree, the deny naming the worktree command (`occupancy.CheckRecordPath`;
iss-2612111035265445); a file git tracks in the main checkout of a repository
abcd manages is denied too, as is a shell command that writes one or moves
history or the branch there (`main-checkout`, `guard.MainCheckouts`; itd-148,
dcn-2612300323471291), where neither of these two rules stops the planning
interviewer's file-tool edit of the intent record it was launched on
(`interviewerOwnRecord`); in a main checkout two or more live sessions started in,
outside that checkout's own local tier (`.abcd/.work.local/`, which git
ignores), it is denied with the record verbs' refusal (`occupancy.CheckPath`,
which walks up to the file's `.git` with no git subprocess;
iss-2610280051498465), and anywhere else it is written unchecked. A call through any other tool never reaches the
guard — a command a tool from another extension runs — and nothing warns about
it, since nothing failed. It is the guard's standing scope, not a degradation, and the `guard:`
line does not report it. Whether the guard should adjudicate more than the
shell is a separate question with a real cost: every further tool class needs
its own hazard vocabulary, and a guard that refuses a tool it cannot reason
about is worse than one that says plainly what it covers.

The two callers part company on exactly that file, deliberately. **On the hook,
the session keeps its protection:** the repo's overrides are dropped with a
notice on stderr, the bundled hazards still decide, and a hazardous command is
still stopped. Even an allow is made loud in that state, because a silent pass
would take the notice with it and nobody would learn the config is broken.
**On the check, the verb refuses:** it names the file and the parse error, checks
nothing, and exits 2. The asymmetry follows from who is asking. The hook is
protecting a live session that will run the command either way, so protecting it
partly beats protecting it not at all; the check is answering a person or a script
that asked a question, and a verdict drawn from half the registry they thought
they had is worse than being told the registry is broken.

## Turning it off is a diff

History is not rewritten. The bundled blockers refuse `git filter-repo` and
`git filter-branch` with any arguments, every form of `git update-ref` (none
only reads, and a line cannot show whether the ref exists), `git replace` that
stands one object in for another, `git reflog expire`, `delete` and `drop`,
`git gc --prune`, `git prune` (a dry run passes), and a
force push by these routes: its flags, a `+` refspec, `git push --mirror`,
`git send-pack` forcing or reading its refs from `--stdin`,
`git fast-import --force`, `gh repo sync --force`, and through the forge's API a
PATCH of a ref with `force` set to anything but `false`, `0`, `null` or nothing, a value
the line does not fix or reads from the file gh's input option names, or
a GraphQL `updateRef` with `force`, in the query or in a field beside it. Each asks for a new commit instead. A rebase
or an amend stays allowed: a line cannot show whether its commits were pushed,
and the force push a pushed one would need is refused. Each git entry here but
the two for a push's force flags and its `+` refspec (`git-push-force`,
`git-push-force-refspec`) sets `subcommand_named`, so a word that is only a
substitution (`git "$@"`) is not read as its subcommand and falls to the warning
such a word already carries; those two read such a word as every subcommand,
since they also ask for the flag or the refspec.

Two pre-passes bring other spellings to those entries, as the alias pre-pass
does. A `git-<sub>` program in command position, at any path, is also read as
`git <sub>`. A setting on the line is also read as the flag or refspec it stands
for: `remote.<name>.push`, `remote.<name>.mirror`, and on a gc `gc.pruneExpire`
and the reflog expiries.

A workflow run is not cancelled (iss-2612022221042267). A cancelled job reruns
from its start, so a release cut loses a cancelled long job's whole round, and
an agent judged a release's loop shard stuck at 94 minutes on a stale estimate
when the same shard had taken 88, 115, 124 and 124 minutes in the nightly runs
of 26 to 29 Nov. The guard reads no network and no line says whose run an id is
or how long its jobs have run, so four bundled blockers refuse every cancel
made through `gh` (one sent by another HTTP client or through a `gh` alias is
not read):
`gh run cancel` (`gh-run-cancel`); a `gh api` call whose endpoint is
`actions/runs/<id>/cancel` or `…/force-cancel`, whatever its method, or a path
partly unfixed whose last segment is one of those and whose fixed segments
before its first variable and after its last can still begin and end that
route, a route word between two variables ruling nothing out
(`gh-api-run-cancel`, the `forge-run-cancel-path` shape); and a call to a path
whose last segment the line does not fix (`forge-run-cancel-open-path`) that is
a `POST`, by a `POST` or unfixed method (`gh-api-run-cancel-unread`) or, with no
method written, by a field other than a GraphQL `query` or a body from the file
gh's input option names, which gh sends as one (`gh-api-run-cancel-unread-field`). The successor says how to measure the job
(elapsed, the same job's median and maximum over recent successful runs, its
`timeout-minutes`) and leaves the cancel to the person; the refusal names no
measured numbers, as abcd keeps none, and is not allowable once
(dcn-2612022305576019, which also says how to reverse it).

The hazard entries are bundled in the binary and merged with a repo's
`.abcd/guard.json`. That file is dedicated rather than a rules-loader domain, so
a rules kill switch can never silently disable a safety guard, and it must
declare `schema_version: 1`, or it is refused as a file that will not load: The
hook drops the repository's overrides and keeps checking against the bundled
hazards, saying so on every command, and the check exits 2 rather than answer
from a registry it cannot trust.

There is no flag, environment variable, or prompt that disarms the guard for a
session. The file is the only route, so switching the guard off lands in a diff
somebody reviews, and the diff must be *committed* before it counts. An edit
that weakens the registry — switching it off, or changing a blocker's tier or
pattern — is refused until `HEAD` carries it: the committed registry stays in
force, the hook announces the refused edit on every command, and the check
refuses to answer. What `HEAD` carries is read as git stores it, with no
replace ref, graft file or commit-graph in force. Where git cannot say what
`HEAD` carries, the edit is refused too. An edit that only adds or tightens a hazard needs no commit. Once a
switch-off is committed, every command it lets through carries an `UNGUARDED`
warning naming the file, and `abcd ahoy` reads `OFF`.

## What this guard is, and is not

The guard is a **mistake filter, not a security boundary**
([adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md)).
It catches a hazard typed by accident or reached through an ordinary wrapper. It
does not withstand an author trying to get a command past it.

That is a property of the layer rather than a gap in this implementation. The set
of programs that launch another program is open-ended: any binary that execs its
arguments is a wrapper, and a repository extends the set with one line in a
Makefile or a git alias. Three defects of exactly that shape have been filed
against three different enumerations in this package (gh-297, gh-299, iss-272),
which is the evidence rather than a coincidence.

So the guard is built to fail loud rather than to be complete. A hazard it cannot
resolve is warned about, not waved through. Anything needing an enforced boundary
needs a control at the execution layer — a sandbox, a permission system, a
restricted shell — with this guard in front of it to teach, never in place of it.
A missing wrapper name is a real defect in a mistake filter; it is not a silent
failure of a trust boundary, because there is no trust boundary here to fail.

## Where the command runs

A host whose shell tool takes a per-call working directory passes it as
`tool_input.workdir`, resolved against the session directory
(iss-2609212142557657). The command is checked against the registry of the
repository it runs in as well as the session's, and the stricter verdict wins,
so a workdir can add a hazard and never remove one. A workdir is never read as
a `cd`: a probe of the one host with the field found that a missing workdir
fails the call and runs nothing, so no failed-cd hazard exists. A malformed
workdir is refused with the host's deny.

A shell call whose input names a key more than once, or names `command` or
`workdir` under another case, is refused with the host's deny before its command
is read, naming the key. The keys are judged on the raw payload before it is
decoded. A shell call whose input does not decode, an input
that is not an object or a field the guard reads holding a value of the wrong
type, is refused with the host's deny too; a payload that names no tool still
fails open, as before. The question tool's input is held to the same
key rule (`collidingKeys` in `internal/surface/cli/guard_question.go`).

The rule that keeps this sound is stated beside the code
(`internal/core/guard/workdir.go`): a host that falls back to the session
directory when the workdir cannot be entered must not pass the field at all, and
its adapter folds the workdir into the command as a `cd` instead, which the
guard already reads as the failed-cd hazard it then is. No adapter in this
repository sends the field yet, so the path is reached only by a host that does.

Here the two callers can give different answers. The check has no workdir: it
reads the registry of the directory it runs in and nothing else. The hook also
reads the registry of the repository the workdir names, so a command the check
allows in one repository can be warned about or blocked by the hook when its
workdir is another.

## Answering a headless agent's prompts

An agent abcd starts through its claude runner has no terminal, so nobody can
answer the harness's permission prompts (iss-2610161612203555). A launch whose
role's contract grants the shell therefore carries the guard
(dcn-2610161624025493): the runner names the harness's permission prompt tool,
`mcp__abcd__approve`, and starts the guard's approve sub-verb, for the working
tree the agent runs in, as the launch's one MCP server, on stdio, both on that
launch's command line, under
the default permission mode, with the shell no longer granted without a prompt.
Every shell command the harness would ask a person about is put to the guard,
read against the registry of the working tree the agent runs in, afresh for
each prompt, and judged against the registry the run started on
(dcn-2610161821420088): the runner passes the lane's base commit, or the
working tree's HEAD when an interview launched, and the working tree's registry
is in force only where it is at least as strong as the one there. Any weakening
since then, of a warn as much as a blocker, committed during the run or not,
leaves no registry in force and refuses every command; a shell launch with no
base is not started.

The bar is higher than the hook's, because nobody answers after it. Only a
clean allow approves: no entry and no signal, a warn included; no note about the
check; the repository's registry in force and switched on; every program named
by the line, not a variable, a substitution or a glob (`[`, `[[` and `test` are
the test commands they name, not globs); every operand bash evaluates as
arithmetic a written number, since a name there can hold an index that runs a
command (`arithmetic-operand-unfixed`; `[` and `test` compare numbers without
evaluating them); and none of the shapes
the approver refuses itself. Those read the guard's own parse of the line, not
its text:

- code the guard does not read handed to an interpreter: inline (`python -c`,
  `node -e` and the like), on the standard input of one that names no script
  file, in an awk program or a sed script that runs a command, in tar's options
  that run a program, or in a vim or ex command holding a `!`; the words after a
  script's name, or after python's `-m` module, are the script's, not the
  interpreter's;
- a write the guard's write model reads, or a removal, whose target the line
  does not fix (the write model is a list of known writers, so a program
  outside it writes without being read): the targets are the
  ones the guard's write model resolves, in every shell state the reading placed
  the command in, with the operands of the commands that change, remove or link
  a path; a variable, a substitution's output, a glob or a name after an unknown
  change of directory may be any file. A glob removal whose fixed directory,
  followed through symlinks to where it leads, is inside the working tree is
  approved, when no earlier part of the line writes or removes a file (which
  could make that directory a link first), unless a protected name could match
  it: one its literal text aims at, a name starting with a dot only by a
  pattern that spells the dot, or one already standing in that directory. A
  glob with a wildcard in a directory part (`build/*/*`, `build/*/x.o`), or
  that ends in `/`, is refused, since it lists directories the line never
  names, any of which may be a symlink out of the working tree. A command
  where an unquoted `(` stands in a word (`build/l(:A)`, `x(.)`, a
  redirection's target), whatever the command and whatever follows the `(`, is
  refused whole, since zsh reads it as glob qualifiers or modifiers that can
  change the path (`build/l(:A)` is where the symlink leads) and the words
  after it are not read as the command's own; bash refuses such a line, and
  every approved command runs under bash, so this refusal is a second layer. A
  quoted or escaped `(` is text, and a function definition's `()`, the `((` of
  an arithmetic for-loop (`for ((;;))`; one whose header holds a name is refused
  as arithmetic) and the `(` before a case
  pattern (`case a in (a) …`), which bash needs and which name no path, are not
  such a word;
- a write or removal reaching a protected path, compared after the target's
  existing directories are resolved through symlinks and its case folded where
  the filesystem folds it: the git common directory with its hooks and config,
  each hooks directory core.hooksPath names, each checkout's `.git`, the home
  shell start-up files and git configuration, the host's settings directories,
  `.mcp.json` and `.abcd/guard.json`, abcd's own folder in the home directory
  (its trusted-roots, rules.json, config.json and the rest of the user layer,
  the run's own worktree kept there excepted), and the names the harness's own
  list protects in any working tree. A write that places a whole tree counts
  for every protected path below where it lands: a source moved, copied or
  linked into a directory lands under its own last name there, or under each
  name its glob matches (into a slash-spelled destination that does not exist
  yet, as that destination itself), and a directory's contents copied, a
  source xargs supplies, an archive unpacked or a patch applied with no file
  named can write any path below the directory; an archive keeping absolute
  or parent paths can write anywhere. patch reads its file names inside its
  `-d` directory, and its reject file, its backups' prefix and macOS
  `install -M`'s log are writes too; a patch with no file named at the root of
  a working tree is not approved unattended. Options are read as GNU getopt reads
  them, with macOS's other reading judged too (a letter that takes no value
  there, and an option word after the first operand read as an operand), and a write through
  a link the same line makes, or through one inside a directory the line moved
  or copied, is judged where the link leads; in a stage, a write below a tree
  whose contents the line does not fix is not placed. A line that only
  names one of them is not a write;
- a removal whose fixed target lies outside the launched working tree, the
  run's own directories (the brief's and the receipt's, which the runner names
  to the approver) and the temporary directory. Writes outside the working tree are judged by
  the protected set alone: bounding them is the job of the OS sandbox the
  open spec spc-2610161751056096 builds, not the approver's
  (dcn-2610161930191632). This is the one bare launch; a drive's stage
  launches walled, with hooks on and not bare, and the approver, told the
  stage's home, the directories it may not write and the paths its work
  declares, bounds its writes and refuses a further agent, as the run's walls in
  [`35-drain.md`](35-drain.md#the-run) set out;
- `git config` writing outside the repository's own file (its global or
  system scope, or a file it names), setting a key that starts a program (the keys `gitutil.ExecPins` pins and the others git
  documents) or `core.worktree`, which moves the working tree git writes to
  another directory, or opening the editor, and any git command setting such a
  key for itself, except a `-c` setting of `core.pager` or `core.sshCommand` to
  a command the line spells out, which is judged as the command git runs, the
  way a bang alias is, and approved when clean and no earlier part of the line
  writes or removes a file;
- removing, moving or recursively changing a path that is, or may be, the root,
  a top-level directory, the home directory or one of its direct children, the
  working tree or a directory above it, or another checkout of the repository;
  a find or bfs that deletes from home or above, read as the guard reads a
  deleting find; an rsync that deletes into such a
  directory;
- a call that asks to run outside the host's sandbox.

The protected paths and critical removals keep the refusals the harness's own
safety checks gave in the refuse-every-prompt mode: the prompt tool is told the
tool and its input, not why the harness asked, so the approver refuses those
shapes itself. An approved call runs with the command judged and its
description, re-encoded, and nothing else the call carried, from the working
tree it was judged for and under bash (dcn-2610170805446355): the harness keeps
the shell's directory from one call to the next, and runs the text in the
person's login shell, which may be zsh, while the guard reads every command in
bash's grammar. So the approval hands the command back as
`cd -- '<dir>' && /bin/bash --noprofile --norc -p -c '<command>'`, the
directory and the command each quoted as one literal word: the login shell only
changes directory and, when that succeeds, starts /bin/bash with its profile,
rc and environment start-up files ignored (-p), so `BASH_ENV`, functions
exported as `BASH_FUNC_*` and `SHELLOPTS` from the environment do nothing, and
bash runs the command, so what the guard judged is what runs. The call is not
an `exec`: text the host joins after it (its `&& pwd -P >| <file>` record of
the shell's working directory) still runs, and `exec` would guard nothing the
agent controls. bash gives no zsh-only construct its zsh meaning: glob
qualifiers, `(:A)`
modifiers and `{ … } always { … }` are syntax errors to it, and it runs nothing
of a line holding one. When the directory cannot be entered no part of the
command runs, a part after `||` or `;` included, and the command's exit status
is the call's. The text handed back is read again with the guard's own parse,
and the call is approved only when it is exactly the change of directory joined
by `&&` to that one bash call, with the whole command as its last word and
nothing else; nothing in the command can end that word early, so a `}` or a
`fi` with nothing open is bash's syntax error inside the working tree, not a
refusal. A change of directory inside the line
still holds for the rest of it, and a relative name after a `cd` the line spells
out and joins with `&&` is read in that directory. A command holding a NUL
byte, which no shell passes on as written, is refused before it is read
(`command-holds-nul`). Everything else, and
a prompt for any tool but the shell, is refused with the guard's reason and
successor, which the harness hands the agent so it can rewrite the command. The
checks read the line itself: a script the line runs is read for the registry's
hazards, not for its own writes.

What the approver does not cover, plainly: the file tools the role is granted
on the launch (the contract's tools other than the shell, which the runner
grants without a prompt) write without asking the approver, so the protected
paths bound only the shell's writes; a script the line runs writes unread, and
a command that writes into a directory is judged by that directory and every
protected path below it, not by the names of the files that land inside it; a
git command that writes the working tree from a patch or the object store
(apply, am, a stash applied, a hard reset, merge, cherry-pick, revert, rebase,
pull, a branch switched to, checkout-index, read-tree -u) is not judged by the
files it writes, and in a stage counts as placing a tree of unfixed contents
over the working tree (over each path `git checkout -- P` or `git restore P`
names), so a later write below it on the same line is not placed, while one
that writes no file (a branch made at HEAD, restore --staged, a soft or mixed
reset, read-tree without -u, submodule status or summary, bisect log) places
nothing, and only while every option it is given is one its allowlist names;
git's options are read as git's parse-options reads them (a long option by any
prefix naming no other, a negation, short options in clusters); in a stage git
apply and am are judged as a tree landing at the working tree's root, or in a
fixed --directory, and with --unsafe-paths, or a --directory the line does not
fix, are not placed; the files git's own options name (--output, format-patch
-o, archive -o, bundle create, read-tree --index-output, interpret-trailers
--in-place, merge-file, init) are judged as writes, git mv as mv, and git rm
as a removal, a pathspec git matches itself (a leading ':' or a wildcard)
unplaced in a stage; in a stage an undocumented git subcommand is the git-<name>
program PATH finds, judged as any program, where it lies outside the session's
own directories and the configuration (read within five seconds, refused past
them) defines no alias of that name, and is otherwise not placed, as an alias; and XDG_CONFIG_HOME on a git line is
refused as GIT_CONFIG_GLOBAL is; and
the abcd binary that answers the prompts is not
among the paths it protects. The registry's agent-launch entries recognise a
harness by its program name, by the package that ships it and behind the
launchers the registry steps, so a harness started under another name, a copied
or linked binary run by that name, is not recognisable at this layer
(iss-2610162027075062). An agent-launch entry that names a harness's
environment reads every way the line exports a variable to it, allexport and
the assignments it turns into exports included (an arithmetic assignment, a
descriptor a redirection names, zsh's `${NAME::=…}` and an assignment to an
array the line ties to the variable with `typeset -T` among them), with an
assignment whose name or value the line does not fix read as setting the
variable and the value of one of env's or sudo's own options read as no
assignment only where every expansion in it is one double quotes keep as one
word (a plain quoted `"$NAME"`, `"${NAME}"` or positional `"$1"`, `"$!"`, a
length `"${#NAME}"`, a quoted `"$(…)"` or `"$((…))"`, and a `:` after `"$NAME"`
that no zsh modifier letter follows), any other expansion being read as
possibly several words, a
`set` whose option words it does not fix and a `SHELLOPTS` exported before a
shell read as turning allexport on, an element of zsh's `options` array read
as turning it off only for the exact value zsh accepts (`off`, or `on` for the
`no` form), and a script the line runs judged with the
environment and the allexport state its shell starts with, and the `claude
--settings` entry reads the settings JSON on the line and in the file it names,
refusing settings that turn the permission checks off, grant permission rules
or directories, declare hooks or another command claude runs, turn hooks off,
or set an `env` variable that changes what claude runs, and settings it cannot
read now (text that does not parse, a value, name or directory the line does
not fix, a glob that does not match one file or whose word holds a pattern
character the shell and Go read apart, a bracket expression or `**` among
them, the directory it resolves against being matched as its literal path, a file
the line writes first or may write by a name it does not fix, or one it
cannot open or that is too large). The flag forms of an allow list (`--allowedTools`),
of extra directories (`--add-dir`) and of a prompt answerer
(`--permission-prompt-tool` with `--mcp-config`) are refused by entries of
their own, and `--allow-dangerously-skip-permissions` as the bypass flag is.
The list of agent launches is a mistake filter: it
steers an agent that starts another harness by an ordinary route, a harness
started by any route outside it (another name, a copied binary, a
configuration file it reads) is bounded by the OS sandbox and not by the list,
so a further form is added when it is common, not to close the class
(dcn-2610162040034117). Bounding all of those is the job of the OS sandbox for
launched agents, which the open spec spc-2610161751056096 builds, not the
approver's.

What this widens, plainly: on such a launch, a shell command the harness would
have refused for want of a person, such as a compound line its parser cannot
trace, now runs when the guard clears it. What it narrows: a shell grant used to
run every command unasked, with no guard at all, since bare mode loads no
plugin hook; now each command the harness does not itself treat as read-only
reaches the guard first. The guard stays a mistake filter
([adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md));
the approver widens nothing past what it reads, and this adds no sandbox, which
for autonomous runs is a separate later step (dcn-2610161619296615).

The expected shape, a pre-tool-use hook in a per-launch `--settings` file, does
not work: bare mode skips every hook, those a `--settings` file declares
included (probed on the harness's 2.1.301 release), while an MCP server
`--mcp-config` names is the one thing bare mode starts. The person's host
settings are never written, and a session the person drives never starts the
approver. A launch whose contract grants no shell refuses every prompt unasked,
as before; the opencode runner has no per-launch prompt answerer, so its
launches keep the permissions opencode's own configuration sets, beside access
to the folders their brief and receipt sit in (dcn-2612160133564383).

## A delete it cannot prove safe

A branch delete, local or on origin, and a worktree removal lose work when the
target holds any that is kept nowhere else, and whether it does is a fact about
the repository rather than about the command's words (iss-2610241239492159).
So the registry's delete entries only warn, and in a repository the check and
the hook refuse every such delete whose target is not proven safe: merged into
origin's default branch as last fetched (by ancestry, by a pull request merged
at the tip, or by a rebase or squash that the worktree store's judgement
confirms by content: the branch's change, replayed on the parent of the commit
a patch id nominates, must give that commit's tree, and a squash's commit must
also already hold, from each earlier state, the net change from that state to
the tip, the states being the branch's own commits the default branch lacks and
the default branch's commits it began at or merged, so what the branch added and
itself took back again, and work it merged from another branch and did not keep,
need not be on the default branch and can go with it, though a change taken back
on lines the default branch has since changed its own way makes that replay
conflict and keeps the branch, iss-2612251828580021),
with no open pull request from it or, on origin, into it, checked out in no
worktree, held by no reservation, and, for a worktree, clean, unlocked, in use
by nothing and holding no work no status lists: no file marked skip-worktree or
assume-unchanged that stands on disk (iss-2612230851448905), no submodule
checked out in it, and no `modules` folder in its git directory, where git keeps
a submodule's repository. On origin the pull requests are two listings, by head
and by base, within the proof's own time, and one that fails, does not parse or
comes back at its limit refuses (iss-2612230851450421). A local branch
delete is judged offline; only a delete that touches origin asks the network
and the forge. Every check refuses when it cannot answer, and so does a line
whose targets the guard cannot read. The refusal names the check that failed
and what settles it, and the `SHELL` listing carries the same words as one rule
beside the entries'.

A recursive `rm` of tracked paths (by any path, or as zsh's `=rm`), a `find` whose
`-exec` runs one, or a `find` that deletes what it finds (`-delete`, bfs's `-rm`, each only as
the find's own primary outside every clause, a clause ending at the earliest
word any of the finds ends it at (an `-ok` read both to `;` and to the `{} +`
where BSD find ends it), the find or bfs by any path or as
zsh's `=find`, its starting points proven as an `-exec rm -rf {} +` would have them), gets the
same proof under its own refusal (iss-2611281623098395), and asks nothing of a
remote: each tree it removes is safe when nothing stands there, when it is in no
checkout, or when it holds nothing git tracks (build output, the scratch and
local tiers), and otherwise only when git lists nothing under it that is not
committed, ignored files included, and nothing under it is a tracked file git
is told not to look at (skip-worktree or assume-unchanged). A tree in git's own
store is never safe, nor is one holding a working tree of the repository the
command runs in or of the one the tree is in, or a checked-out working tree of
another repository git records in it (a submodule or an embedded repository).
Nor, judged by path alone before git is asked anything, is abcd's worktree
store, a folder that holds it, or a repository's folder directly in it unless
that folder is empty; a plain file there is judged as any other. Where a folder
lies in no checkout, the proof does not search it for clones or for another
repository's worktrees.
An operand is proven as the path it names, one ending in a slash as where a
symbolic link at its end leads, a pattern's match with more of the path after
it followed as the walk goes through each link (a later pattern the walk
passes through refused) (refused, as `-H` is, after an `ln` on the same
line, where a delete along a path `ln` names, one not there yet, or one
holding a pattern is refused too), a `..` taken from where a symbolic
link before it leads and its case as the filesystem folds it, and a glob or a
word a variable ends as every entry it can match there, each bracket expression
any one character. Options a variable prints may recurse; an rm or a find
behind a program the reading does not take for a wrapper is read all the same; a find
holding a recursive rm is read as an allowlist, each word placed by a table of
GNU's, BSD's and bfs's leading options, primaries with the values each takes,
operators, starting points (every bare word outside a clause, wherever it
stands, and a `,` before the expression) and clause words, each clause ending the strictest way the three end it,
and every clause, the wrappers each runs rm under and the strings each hands on
are read, for a recursive rm or a find that deletes. A line
whose trees the reading cannot fix is refused: xargs supplying the operands or
feeding a find, a find reading its starting points from a file or given a value
glued after its leading `f`, a find that follows symbolic links (`-L`,
`-follow`, or `-H` over a starting point that is a link), a word a find's table does not place, a globbed
value of a primary, a clause word the finds end the clause at differently, a
clause word no line fixes or a clause pattern (an
unquoted `*`, `?` or closed bracket expression, or zsh's or extglob's pattern
characters) in a find that runs a recursive rm in any clause or deletes what it
finds, or with a recursive rm, `-delete` or `-rm` after it in the clause, an empty word as a path, an
`-exec` rm operand other than `{}` or an rm a clause runs under xargs, a clause
program no line fixes given a recursive option, a clause nothing ends in a find
that runs a recursive rm, a clause running another find that has a clause or deletes what it finds, an option rm's or find's
reading does not know, another account's home, a pattern that steps out of a
match with `..`, a word that may be a pattern beyond `*`, `?` and brackets, a
find whose `-exec` hands a recursive rm on in a string (a shell's `-c`, whichever
shell, or `env -S`), behind a wrapper or not, and a relative operand where a `cd`, `pushd` or `popd` anywhere on the
line, a wrapper that changes or may change directory, or, for a shell string,
the same of each command that runs it, leaves it unfixed. A tracked listing
git writes that the proof cannot read refuses the tree. Two readings are narrower than the
git deletes', for the false positives a recursive delete meets far more often:
an operand a variable or substitution opens is not read (the registry's
unguarded-variable entry already refuses its empty-value shape), and a script
the line runs is not read for one; a `-c` string is.

The person's way past is theirs alone: a one-shot allow of the one exact line,
recorded in their home folder, read only as their own (the rule the rules
loader applies to the machine's rules file), used once within ten minutes by
the hook and logged with the line and both times but never who. It lets past
nothing else a line trips, and the check and the headless approver never use
it. The guard refuses the allow when an agent runs it, under any program name
(as `abcd-guard-allow-any-program` where the program is not named abcd), and
refuses a shell write into its store. As with every hazard here, the trust model is a careless agent,
not a hostile one: A file tool writing into the store is not a shell command
and goes unseen, and an allow is keyed on the line, not on the directory it runs
in. A push that deletes as a side effect, with `--prune` or `--mirror` and not a
dry run, is refused as a delete the guard cannot prove, since the line names
none of the branches it deletes (`--mirror` is also a blocker of its own, under
"Turning it off is a diff"). A pushed delete of a tag is outside the proof and
keeps its warning.

## What an allow means

An allow means **no registry entry matched**, never that a command is safe.

The guard reads a command line the way bash does, so the obvious evasions are not
evasions. A hazard behind a wrapper the guard steps over is seen as itself. A
hazard behind a launcher it does not recognise is a **warn** naming the entry it
matched rather than an allow, because the guard cannot tell whether that program
runs the rest of the line. An unquoted glob is treated as producing whatever
literal it could produce, at every position an entry constrains, so a force push
spelled `git pus? --force` blocks. A bracket expression is read exactly only
where it is one plain set (`--for[c]e`); a class (`[[:lower:]]`), a set that
opens with `!`, `^` or `]` or holds `-`, `[` or a backslash, and a pattern
with a `]` after the set closes (a second set among them) are read as any
run of characters, since the guard sees the
line with its backslashes already taken out and `r[m\]]` is the set of `m`
and `]`. So `r[[:lower:]] -rf /` and `git clea[!n] -fd` are read as `rm` and
`git clean`, an over-block where no escape was written. A git long flag written short of its full
name is read as git reads it, as the one option that prefix can mean. A command
or process substitution, unquoted
or inside double quotes, is followed into command position, and the words
written after one stay the
enclosing command's, so `rm $(true) -rf *` is read as `rm -rf *`. What a
substitution prints is not in the line, so a word holding one is unknown and
fails closed in every role it could play, read every way it can be at once: led
by a dash it is every flag it could become — one standing alone, one taking a
value, a shell's `-c` — before the command as well as after it; after a value
flag it is that flag's value; as an operand it is one operand; and in command
position it is any program its known text allows, a shell, a wrapper and git
among them; where the only entries that fire are ones such a name can be, the
block is reported as the substitution's (`program-name-unknown`), and its way
past is to spell the program's name. Every reader of a word goes through that one rule, and a test holds
the package to it. Text beside one in the same word is also read as bash leaves
it when the output is empty. One nested past the depth the guard reads, one
holding a case command, or more of them where the program name could be than
the guard follows, is refused rather than left unread. A parameter expansion
(`$VAR`, `$1`, `$@`, `${VAR:-git}`) prints a value the line does not hold, so it
is an unknown word by the same rule: `--$VAR` is every flag it could become, and
`$GIT` as the program is any program its known text allows. A program name
with a leading `=` names the program after it, as zsh expands `=name` to that
program's path. A `${…}` ends at its
own `}`, where a nested `"` opens a string of its own, and a substitution in its
text runs and is read. A variable that is the whole word is read as an operand,
as a wholly-substituted word is (`git push origin "$branch"`), and a string
handed to a shell carries its variables for that shell to expand, where they
are read by the same rule, the string's own quotes applying to the value. What a variable carries in from an earlier command
is not read: as a script it is not a stream, and as the program's name it is not
a `pkill` or `killall`, whose entries name only the program and an operand, nor a
bare interpreter inside a string, because a variable is how ordinary commands
carry a program or a path between commands. A here-document body is data, but the substitutions the shell
runs in a body whose delimiter is unquoted are read as commands, and such a body
is read by the lines bash compares with its delimiter, joined across a trailing
odd run of backslashes. A body begins on the line after the one that opened
it, and a command or process substitution still open at that line's end holds
it back: the substitution's own lines run as commands, and the body begins on
the line after it closes. A document a substitution opens and never reads is
pending after the close in bash 5 and dropped in bash 3.2, which runs the
lines it would cover, so that line is refused as an unterminated document. A backtick's text is read after bash's own pass over
it, which drops a backslash before `$`, a backtick or a backslash (and, directly
inside double quotes, a `"`), so an escaped substitution between backticks is
read as the one bash runs. A payload that is wholly a substitution printing a
here-document the shell does not change (`sh -c "$(cat <<'EOF' … EOF)"`, or the
backtick spelling where no backslash stands between the backticks) is also
read as that document's text, joined to any text beside it in the word. The same
substitution unquoted runs the words its document splits into, the first and
last joined to whatever is written against it in its word, and is read as those
words wherever it stands and at every payload layer, so a document whose text is another such substitution is read
too; the words are never read again as a command line, as bash never reads
them. On a line where another command names IFS such an output is refused,
because the guard splits on the default IFS only and does not work out which
assignment reaches which expansion; a prefix assignment, which does not reach
its own command's expansion, is read as the default split. The guard follows two execute-a-string layers and refuses a payload
nested deeper, whatever it holds, because it has stopped reading it. An ANSI-C string ends at its
closing quote, found before any escape is decoded, and at its first NUL, as bash
ends it. An arithmetic expansion is an expression, not commands. A shell reading its script from a pipe, a here-document or a
here-string is refused, because what it runs is text the guard read as data, and
so is one handed the stdin device behind a pipe or a process substitution as its
script, a `source` of one, and a line longer than the guard reads. An unquoted
brace group is expanded as bash expands it and every word it produces is
checked, so `mkdir -p foo/{a,b}` passes and `git push {--force,} origin main`
blocks; a group past the expansion cap is refused rather than read in part. A
command string handed to a shell is opened and read, and so is a script file a
shell runs: its script operand, a `source`d file, the file a redirection makes
its standard input, a path run directly that the guard can open, is no larger
than 256 KiB and shows by its first bytes that it is a shell script, and the
startup files the line selects (`BASH_ENV`, `ENV`,
`--rcfile`/`--init-file`, and the zsh and bash startup files under an assigned
`ZDOTDIR` or `HOME`). It is judged by the registry's command-position matches,
which are carried out naming the script, the line and the entry (a project's
own wrapper runs, except that one handing a here-string to `read` to set its
variables may yet be turned away (iss-2612231632059983), and a hazard the
registry blocks, spelled out in a script the guard reads, is still refused); a
script
written earlier on the same line is refused, because the file read at check
time is not the one that runs, and a write the guard cannot place before it
warns, every `git -C <dir>` among them, whatever its subcommand
([adr-2610091150447054](../../decisions/adrs/2610091150447054-the-guard-reads-a-script-the-command.md)). A git alias declared on the same command line is resolved, and the
command git would actually run is what gets checked. A commit or push that
moves `core.hooksPath` for itself is read as skipping its hooks, which is what
it does. A delete chained after `pushd` or `popd` is read as one chained after
`cd`. A `kill` handed what a process search prints, in a substitution or
piped into `xargs kill`, is read as the kill by name it is — through a group
and into one, whose every command is read as handed what is piped into it,
up to a `}` the line leaves wholly unquoted (a `}""` or `}''` is a command's
name and does not end it),
through a shell string that runs the search, and into a shell string `xargs`
runs or a pipe or redirect feeds, whose every command is read as handed its
input, or whose positional parameters or own text hold the search's output; out
of an unquoted here-document's substitutions into the command that reads the
document and every command its output is piped on to; and into a substitution in a command that reads a pipe, which runs
with that pipe as its input — and a `pkill` or
`killall` selecting by user, group or terminal, its value written apart or
attached, as selecting every session under the account; `pkill`'s signal name
is read as a signal first, in any case. Flipping a sources ledger line to
public citation is blocked, because the sources ledger records that a person chose to
cite the source, and that choice is the person's to make. In a repository with linked
worktrees, every `git stash` that changes the stash list is warned about, a
named entry included, because the list is shared across worktrees; `git stash
list` and `git stash show` are not (`git-stash-shared-stack`, a registry entry
whose worktree count and subcommand are read in code). Where the reading is a
guess, over-blocking is the direction the guard takes.

A recursive delete is read by what it deletes. Of the filesystem root or the
home directory (`/`, `/*`, `~`, `$HOME`, `${HOME}`, each also with a trailing
`/`, `/*` or `/*/`, and the home's dotfiles `~/.*`, `$HOME/.*`, `${HOME}/.*`,
each also with a trailing `/`) it is a block wherever it stands, with or without `-f`.
The home's own path is read as `~`: an absolute path that names where the home
stands, as `HOME` gives it and as its links resolve it (both homes in a walled
stage), is compared as the `~` path it names. Its parts are matched one by
one, a glob meeting a part it can match, in any letters where the file system
folds them, and a path that ends above the home holds it and is read as `~`.
So `/home/name`, `/home/name/*`, `/home/name/.*`, `/home` and `/home/*` are a
block, and `/home/name/scratch/build` is not. With `HOME` empty or relative no
path is read so. This entry does not read `find -delete` on the home, `mv` or
`chmod -R` of it, the home reached through a second link to it, the
home's path under `/System/Volumes/Data`, another account's home, a variable
the line does not set, or `$HOME/..` followed by the home's name. Nor does it
read a relative path that names the home (`../..` from a folder inside it):
typed, such a path goes to the delete proof, and in a script nothing judges it
as the home.
Of the directory the shell is
in or the one above it (`*`, `*/`, `.`, `..`, `./*`, `./*/`, `../*`, `../*/`, `.*`,
`./.*`, and `$PWD` or `${PWD}`, each also with `/*` or `/*/`) it is a warn, graded like
`git clean`, because that directory is usually the repository and emptying a
build directory the same way is ordinary work. A chain of parents holds the one
parent, so a leading run of `..` segments is also read as one `..`: `../..`,
`../../..`, `../../` and `../../*` warn as `..`, `../` and `../*` do, while
`../../build` names a directory and is compared as written. Chained after a `cd` any
recursive forced delete blocks, as above. The target is compared as written,
before the shell expands it, so `$HOME` and `$PWD` are seen as those words. It
is first read the way bash reads its text: a backslash-newline inside a name
is dropped (`$HO\⏎ME` is `$HOME`); each word a brace group makes keeps the
variables its text holds, and a name runs on into the letters a list or a
sequence places after it (`{$HOME,x}`, `$HOME/{.*,}`, `$HO{ME,}`,
`$HO{M..M}E`); an expansion whose operator can leave the value as it is reads
as the variable itself — a default, an assignment or an error message
(`${HOME:-x}`), where the colon forms of a single parameter never print an
empty value (`${1:-dist}/` is `${1}/` or `dist/`), while those of `$@` and
`$*` test the parameter count and can (`${@:-x}/` is `/` after
`set -- "" ""`), and an empty word prints the empty text
(`${X:-}/` is also `/`), a trim or a pattern replacement (`${HOME%/}`, `${HOME#x}`,
`${HOME/x/y}`), any substring of a variable, which also reads as the root
and as nothing (`${X:1}`, `${PWD:0:1}`), while a slice of the positional
parameters or a part of one reads as those parameters (`"${@:2}"` and
`"${1:2}"` as `"$2"`), a case change or a transform (`${X^}`, `${X@P}`), and
a subscript read to its matching `]` with any text after it (`${HOME[x[0]]}`,
`${HOME[0]]}`, which the bash 3.2 of macOS prints as the value), the last
three also as nothing (`${A[0]}/` is also `/`); and an alternative, which prints its
word or nothing, reads as that word as written (`${X:+$HOME}`, `${X:+/}`,
`${X:+$HOME/*}`), including one the bash 3.2 of macOS reads at the first
operator after a subscript (`${X[0]]:+$HOME}`). Unquoted, the alternative's
word is split on whitespace and a substitution in it that prints nothing
drops out, as bash splits and drops them (`${X:+$HOME }`,
`${X:+$(true)$HOME}`). A word written as an ANSI-C or a locale string reads
as the text it decodes to (`${X:-$'\x2f'}`, `${X:-$"/"}`); a positional, a
special or an indirect parameter takes the same operators (`${1:-/}`,
`${#:+/}`, `${!X:-/}`, the last read as every target past its operator,
since the variable it names is not in the line); a parameter that can print
nothing at the top of a fresh shell — `$!` before any job runs in the
background, `$@`, `$*` and a positional one with no argument, `$_` after
`x=`, and `$-` under dash — also reads as the text beside it (`$!/`,
`"${1}"/` and `/$!` are `/`), and `$!` in a pattern as text of any length
(`${PWD%%$!*}` is `${PWD%%*}`); a replacement's pattern is
read both where bash 3.2 ends it and where bash 5 does, at a quoted `/`
(`${X/"/"*/$HOME}`); and on a line that names IFS — in any word or
anywhere in its text (`: $((IFS=1))`), or through an assignment target
that holds an expansion — an unquoted default's or
alternative's word, and an unquoted home, reads as every target, since the
fields bash splits it into rest on that IFS (`IFS=x; rm -rf ${U:-x/x}`,
`IFS=Uv; rm -rf $HOME/x`). bash sets the variable a target's value names,
so the rule reads whether a target holds an expansion (`$name`, `${…}`
with its case changes and transforms, `$(…)`, a backtick substitution),
never which bytes are written beside it: `(( ${a}${b} = 1 ))` names IFS
with a=I and b=FS. A target is the word before an assignment operator
(`=` or a compound one, spaced or not) or beside a `++` or `--`, read in
the raw text of each layer, so it is found in every position bash assigns
through one: an assignment word's name, a declaration's or `env`'s operand,
an eval'd string, every arithmetic context (`(( ))`, `$(( ))`, `$[ ]`, a
`for (( ))` header, a subscript, a substring offset, `[[ -eq ]]`), a string
an arithmetic context later reads (`let "$x = 1"`, an integer variable's
value), and `${!x:=1}`, which sets the name x holds. A subscript is not
the name (`a[$i]=x` names `a`); its body is arithmetic and read as such.
The builtins that take a name as an operand (`read "$x"`,
`printf -v "$x" 1`, `mapfile`, `getopts`, `wait -p`) are read over their
words, and so is a nameref's declaration (`declare -n r=$x`,
`local -n r`), whose value is the name a later plain assignment sets. The
rule stays off a test's comparison (`[ $a = b ]`), a word-leading `--`
(`git log --$fmt`) and the `--` that ends options, and over-reads on the
refusing side: `IFS=x rm -rf ${U:-x/x}`, and `read -p "$prompt" f;`,
`echo "$k = $v";` or `[ ! $a = b ];` before `rm -rf ${U:-x/x}`. A run of `/` written before the home names the
home (`/$HOME`). A trim that leaves the path above the home
(`${HOME%/*}`) blocks as the home does. Each target is also compared as a path
with its redundant separators taken out, since the kernel reads a run of
slashes as one, a `.` segment as the directory itself and the root as its own
parent (`//*`, `$HOME//`, `/./*`, `/../*`, `.//*`). A target that begins at
the root or the home has each `..` folded into the directory before it, as
the path reads lexically: `/tmp/../*` and `/tmp/x/../..` are the root, and a
`..` past the home climbs to a directory that holds the home, so `~/..`,
`~/../*` and `$HOME/../../*` read as the home and `~/../*/*` as `~/*`, while
`~/../x` stays a sibling. The kernel reads a `..` otherwise only after a
symlink, and the lexical reading is the one that blocks; a trailing `..` is
folded too, though rm refuses it. A target that begins at the working
directory is folded the same way: a `..` past `$PWD` or `${PWD}`, or past the
start of a relative path, is the directory above it, so `$PWD/../*`,
`./../*` and `x/../../*` warn as `../*` does, and `$PWD/x/../*` as `$PWD/*`;
a relative path whose `..` stays inside the working directory is compared as
written. A trailing `.` after such a `..` (`../.`, `./../.`) warns too, though rm
refuses it. Each target is also read the way its glob can expand: a run of
`*` is one `*`, which is what every shell without globstar expands `**` to
(with globstar it matches more), so `/**`, `~/**` and `~/../**` block as
`/*`, `~/*` and `~/../*` do; and a segment written with a leading `.` whose
glob can match the name `..` (`.?`, `.*`, `.[.]`, `.[!x]`, `..*`) reads as
`..` where a further segment follows it, since the bash 3.2 and `/bin/sh` of
macOS have no globskipdots and expand `~/.?/*` and `~/.*/*` to include
`~/../*`, and `/.?/*` to the root's entries. A bracket expression in such a
segment is read as the glob compare above reads it, so one it cannot decide
reads as able to match `..`: `~/.[[:punct:]]/*`, `~/.[].]/*`, `~/.[--.]/*` and
`~/.[\!.]/*`, which the bash 3.2 and `/bin/sh` of macOS expand to the
directory holding the home, block, and so does `~/.[a-z]/*`, which no shell
expands that far. That reading is an over-block on bash 5.3, which leaves
such a segment unexpanded, and on a directory of that name. The guard sees an
escaped `*`, `?` or `[` as the glob it would be unescaped, so `~/*\*` and
`~/.\?/*` block as `~/*` and `~/.?/*` do. A glob whose leading `.` is not written (`??`, `?.`, `[.]?`) never
matches a dot name and is compared as written, and a dot-glob as the final
segment (`~/.?`) is not read as `..`, since rm refuses an operand whose last
segment is one; `~/.*` blocks as the home's dotfiles. A glob or a `..` inside
quotes is read the same way, so `'/**'` and `"~/.?"/*` block as `"/*"` and
`'~/*'` do, over-blocking a name that holds those characters.

What an allow still does not see is a hazard that never reaches command position
at all: a word that is wholly a command substitution or a variable standing
where a flag would be, which is read as an operand because that is how a commit
message or a branch name is spelled every day; a delete target printed whole by a
substitution (`rm -rf $(echo /)`), which is read by its known text because that
is how an everyday delete names what it removes (`rm -rf $(find . -name
'*.pyc')`); a target spelled any other way than the words above and the
home's own path (`rm -rf
"$DIR"/*` with `DIR` unset, `rm -rf /?*`), a `..` after a symlink, which is
read past lexically (a link to the root under a named directory), or after a
segment holding a variable, which is not folded (`/tmp/$X/../../*` is the root
with `X` unset), a `..` past the home followed by a glob other than `*`
(`~/../?*`, as `/?*`), a relative `..` that stays inside the working directory
(`x/../*`, the directory `*` names), and a `..` after a `~user` home, whose
depth is not known (`~root/../../*`); one behind a wrapper flag the
per-wrapper table does not name; a REST
path an entry names by its root segment when the host serves that API under a
prefix; an IFS the shell already holds when the line starts, or gains during the line
through a name the guard does not read (a sourced file, a nameref set before
the line, or an operator the line does not write: a value built from
expansions or a command's output that an arithmetic context evaluates, as in
`x=$(cmd); : $((x))`, or a decrement written as its own word in such a
string, as in `n="1 + --$x"` for an integer `n`),
since every line is read from the default IFS; an export the walk does not
place before the command it reaches, since the walk follows the commands in
the order they stand and not the shell's control flow (an export in a loop
body the next pass reaches, or one made after a function or a `trap` action is
defined and before it runs); a pid list a kill reads through a variable or a file;
a payload inside a non-shell interpreter such as `python -c`, which is
one opaque token and today a silent allow; another interpreter's file, a
program that is no shell script, a command found through `PATH`, the account's
own startup files, file text substituted into a command string, a path held in a
variable or a substitution, a relative path after a `cd` the guard does not
resolve, a shell script run directly by its own path that is over 256 KiB or
that the guard cannot open, and a script changed between the check and the run;
and any dangerous form no entry describes. Nor does an allow see what a variable carries in from an earlier
command: a pid list (`p=$(pgrep make); kill $p`), a stream path handed to a
shell, shell text run through `eval "$X"` or placed in a string a shell runs,
or `pkill` or `killall` as a variable's value standing as the program with an
operand (`$P make`), because reading each would refuse the ordinary commands a
variable carries a value for; whether to is an open ruling. A command whose
program is a substitution's output the guard does not read, alone (`$(cat
msg.txt)`, `$(date)`) or through a variable the line set from one, is refused
under `program-name-unknown`, because which program runs is unchecked. What a
substitution prints is read only for the exact shape `cat <<DELIM`, a newline,
the body, the delimiter line and blanks, and for the path a lookup of one fixed
name prints (`command -v go`, `which go`, `type -P go`, `whence -p go`, alone or
with `|| true`), on a line that defines no function of that name or of the
lookup's, no alias, and runs no eval or source. A value placed unquoted where
the shell splits it is read as the words it splits into, and a line that gives
IFS a value other than blanks holds every such word. `/bin/cat`, `command cat`, `cat -`, a redirection after the
delimiter word, a backslash-newline before the `<<`, a command after the
document, a backslash-newline after a backtick's document, and an output inside
a `${…}` all leave it unknown, so each of those as the program is refused;
handed to `sh -c` as its string, each warns. The command page
(`commands/guard.md`, under *What an allow does and does not mean* and the
recursive-delete section) is the fuller statement of the same list, with a
worked example for each and the near-misses that *are* read spelled out beside
them; the check's own help text is the shorter form of it.

Coverage is what the registry names, and the registry grows from reality: someone
who sees something frightening captures it, and recurring captures are promoted
into the bundled defaults through the admission gate.

## References

- Plugin command: [`commands/guard.md`](../../../../commands/guard.md)
- Spec: [`spc-16`](../../specs/closed/spc-16-abcd-teaches-repo-agents-the-shell.md)
- Intent: [`itd-103`](../../intents/shipped/itd-103-abcd-teaches-repo-agents-the-shell.md)
- Install/health surface: [`01-ahoy.md`](01-ahoy.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd guard`

Sub-verbs: `abcd guard allow`, `abcd guard approve`, `abcd guard check`, `abcd guard hook`, `abcd guard probe`, `abcd guard question`, `abcd guard settings`.

Flags: none.

### `abcd guard allow`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--command` | string |
| `--once` | bool |

### `abcd guard approve`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--base` | string |
| `--declared` | stringArray |
| `--dir` | string |
| `--harness` | string |
| `--protect` | stringArray |
| `--run-dir` | stringArray |
| `--stage-home` | string |

### `abcd guard check`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--command` | string |

### `abcd guard hook`

Sub-verbs: none.

Flags: none.

### `abcd guard probe`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--shell` | string |

### `abcd guard question`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--ask` | bool |

### `abcd guard settings`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
