# Retrospective: an agent's probe driver deleted part of the home folder

Dated 2026-12-17. The person asked for this retrospective on the day, after the
recovery. It covers what happened, what caught it, what limited it, and what
would stop it happening again, with the size of each fix. The incident is
recorded as iss-2612170710530084; the rule adopted the same morning is the
probe-sandbox decision of 17 Dec. Every time below is UTC.

## What happened

- **The brief.** The session dispatched a code reviewer for round 4 of an
  unreleased change to the shell guard. To check that the guard reads lines the
  way real shells do, the brief asked the reviewer to run test lines in bash
  3.2, bash 5.3 and zsh, "with a harmless `touch` payload in a scratch
  directory". That sentence was the only control on what the reviewer ran.
- **The driver.** The reviewer wrote a Python script that read a file of test
  lines. For each line it asked the new and the old guard for a verdict, and
  where the two disagreed it wrote the line to a script file and ran that file
  in all three shells, from a temporary folder, with a five-second timeout.
- **The payload.** The reviewer used one file as input both for the guard and
  for the shells. Its first line carried a real delete of the home folder,
  which is exactly what the guard should refuse, inside the construct the
  change was about. The new and old guards disagreed on that line, so the
  driver ran it.
- **The delete.** The shell ran the delete while it was still reading the line,
  and the home folder is the same wherever the shell starts, so the temporary
  folder gave no protection. bash ran the delete twice at 07:05:16, as the
  incident's issue records, and the timeout ended each run after about five
  seconds. Gone: `~/.config` whole, `~/go` but for its
  module cache, the top level of `~/Music`. What else the delete reached first,
  and what it removed under other names, cannot be listed without an
  administrator.

## What caught it

- **Detection was incidental, about two minutes later.** At 07:07 a `gh`
  command in the session failed as logged out. The session looked for the
  GitHub CLI's settings, found `~/.config` missing, listed the home folder,
  searched the running agents' transcripts, found the driver and its input, and
  stopped every agent that probed a shell (07:09). Nothing watched for the
  delete; had no `gh` call fallen in that window, it would have been found later.
- **The damage was bounded by the driver's own timeout**, which the reviewer set
  for an unrelated reason (a probe line that hangs). Without it the delete would
  have run to the end of the home folder.
- **The other account was untouched.** abcd's work on this machine is split
  across two accounts. The delete ran as this account and could not write the
  other's home, which holds the lab evidence and the development builds.
- **Recovery.** The session raised the incident to the person at 07:10, queued
  the restore and the GitHub login for their return, recorded the probe-sandbox
  rule, and captured the issue. The person logged GitHub back in at 08:27 and
  restored `~/.config` from an external Time Machine copy of 06:04. The session
  merged it beside the new login, keeping the login, and checked that all 3,663
  files matched. `~/Music` came back. Of `~/go`, the module cache that survived
  is a download cache that builds refill on their own; `~/go/bin` had held only
  govulncheck, which the preflight installs for itself, so nothing there needed
  restoring.

## Did the non-administrator account matter

- **Not for this delete.** `rm` runs with the account's own rights, and an
  administrator has no more rights over their own home than anyone else. sudo
  asks for a password the agent did not have. The same line would have deleted
  the same files from an administrator's account.
- **Yes for a wider payload.** This account is not in the `admin` group. On this
  machine `/Applications` and `/opt/homebrew` are group-writable by `admin`, so
  an administrator's agent could have deleted installed applications and every
  Homebrew tool with an ordinary `rm`, no password asked. Here those were out of
  reach.
- **It cost the recovery time.** Mounting a local snapshot read-only needs
  sudo, so the quick, exact restore from the 06:39 local snapshot was not open
  to this account. The restore went through Finder's Time Machine browser
  instead, from an older copy on an external disk, and listing what else the
  delete reached was not possible at all.

On balance the split held: a standard account for agents and a separate account
for the evidence limited a mistake to one person's settings.

## Why nothing stopped it

1. **The guard reads commands, not what a program does.** The shell guard
   judges each command an agent runs. The command here was `python3 <driver>
   <file>`; the delete was a line in a data file that a program handed to bash.
   No command-level check can see that.
2. **Nothing beneath the guard limited writes.** Agents run as this account,
   with permission prompts bypassed and no operating-system sandbox, so any
   program they start can write wherever the account can.
3. **The safety rule lived in a sentence.** The brief said to use a harmless
   payload; nothing checked that the reviewer did. The test file the reviewer
   wrote for the guard and the one it fed to the shells were the same file.
4. **The planned fence does not cover this case.** The sandbox fence in
   spc-2610161751056096 wraps every agent abcd's runner launches: a build's, a
   drain's and a drive's roles, the drain's judge and the interviews. The
   person's own session is left to a separate record (itd-2610161710316538), which
   reports how isolated that session is and fences nothing. This reviewer was a
   sub-agent the host session dispatched itself, which the runner never
   launches, so the fence as specified would not have applied.
5. **The pattern was used before.** Reviewers of rounds 2 and 3 of the same
   change ran probe lines in real shells. The session did not read their
   drivers and did not tighten the rule after either round.

## What changes, and the size of each fix

| # | Fix | Covers | Size | State |
|---|---|---|---|---|
| 1 | Briefs require `sandbox-exec` with a profile that denies every write outside one scratch folder; payloads only `echo` or `touch`; hazard lines only to `guard check` or Go test tables; no driver that feeds lines to a shell | Every review brief this session writes | Done, 07:10 | In force; a tested profile and self-test sit under the machine's abcd home |
| 2 | Put rule 1 into the definition of every bundled agent that can reach a shell (those whose tools name a shell, and those with no tools line, which some hosts read as every tool), with a test that refuses a new such agent without it, and into the guard's command page | Every brief to a bundled agent, written by any session; not a host's general-purpose agent | Small: a few hours, one reviewed change | Being built |
| 3 | A probe verb that runs one line under that profile, refuses a line holding a delete, and is the one route briefs name | Removes the reason to hand-roll a driver | Small to medium: one to two days with tests | Owed; this is the issue's remedy |
| 4 | Turn on the host's own sandbox for shell commands in this account's sessions, so every command and every program it starts, sub-agents included, writes only where the sandbox allows | Closes the gap structurally for in-session agents, but only with the host's per-command way out of the sandbox turned off: with prompts bypassed, an agent could otherwise ask for an unsandboxed command and get it. File tools outside the shell stay uncovered | Small to switch on; medium to tune (the go build cache, abcd's home, `gh`, git pushes, the preflight must all still work, and the way out must be closed). Rule 1 changes with it: `sandbox-exec` usually cannot start inside a process already sandboxed, so briefs then rely on the host's sandbox instead | The person's choice: it changes their own settings file |
| 5 | Widen the runner fence's scope, or state that in-session sub-agents rely on fix 4 | Makes the fence's promise match what runs | Small to record now; the fence itself is large (25 steps) and the other account owns it | Owed: iss-2612170839218617 |
| 6 | A sentinel check: a file in the home folder that the away checks look for, raising an alarm when it is gone | Detection in minutes by design, not by luck; it contains nothing | Small: a few hours | Being built |
| 7 | Keep an hourly external backup running for this account | Recovery to the hour, without an administrator | The person's: the external copy used here dated from 06:04, and the last copy of `~/go/bin` from November | The person's |

Fixes 1 to 3 stop this class of mistake for a bundled agent, or any agent this
session briefs, that follows its brief; a host's general-purpose agent briefed
by another session without rule 1 is not covered by them. Only fix 4 with its
way out closed, or the fence of fix 5, stops it for an
agent that does not. Every fix here is about writes and deletes; none limits
what an agent's program reads or sends over the network.
