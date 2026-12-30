# What the fence does to a real harness and to abcd's own tests

Dated 2026-12-16. Step 1 of
[spc-2610161751056096](../../specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md)
asks for probes of Anthropic's sandbox-runtime (srt) before any of the fence is
built. This note covers the ones that need neither a person nor a paid model,
on macOS. On Linux the fence was tried in a container and did not start, so no
probe ran there.

## Outcome

The choice of srt stands. Files, commits, prompts and an opencode session
behaved inside the fence as the spec needs, once the changes below are made.
Two results change the plan:

1. **abcd's own tests do not pass in the fence as planned.** A test that opens a
   port on this computer is refused, and nothing can start `/bin/ps`. The spec
   runs a drive's preflight inside the fence (step 17), so on macOS that
   preflight cannot pass today. The intent's own grounds say the idea would be
   shown wrong if fenced runs broke tests often.
   - **Local ports are the product thinker's choice.** srt's setting for them
     also lets the launch reach every server on the computer, lets it be reached
     through the computer's network address, and lets a forwarder there carry it
     to a host off the list. With it on, the answer to question (c) changes and
     (g) can hold; with it off, (c) holds and (g) cannot be met for abcd on a
     Mac. Nothing is settled here.
   - **`ps` has a way round inside the fence.** The kernel's `kern.proc` sysctl
     gave each process's parent, state, owner and start time, so the code and
     tests that need no more can be changed. No command line was read, and the
     readers that need one want another answer. No test of a lane runs outside
     the fence.
2. **A model server on this computer is out of reach as planned**, even with its
   host on the list.

## How it was run

Lab `lab-261216075545-ba88380`, at commit `ba883808a`. Each probe's pass rule
was written down and hashed before the first run, and again for the probes of
ports and process states added after review. Each ran unfenced, then under
srt 0.0.83, the newest on npm that day, and most also under 0.0.79. The two srt
versions gave the same answers wherever both ran. The homes, configurations,
keys and repositories were made up; no real credential, login or configuration
was read.

macOS 27.2.1 (26B131, arm64), Node 25.1.0, git 2.52.0, Go 1.27.5, opencode
1.18.31. The policy was the spec's step 3 policy, written by hand: every read
refused but for its list. The opencode sessions talked to a stand-in model
server on the same computer.

## Results

| Probe | Result | What was seen |
|---|---|---|
| A whole opencode session | seen | Brief read, file edited, `go vet`, commit and receipt, exit 0 in 2.3 s; an unlisted file, a made-up key and an outside write refused; the home unchanged. Both srt versions. Needs the two changes below. |
| opencode with the configuration folder read-only, as the spec has it | seen to fail | It ends at start, unable to write `.gitignore` there. With that file made beforehand it runs. |
| A listed model server on this computer | seen to fail | srt sets `NO_PROXY` for local addresses, so the request goes round its proxy and is refused. With `NO_PROXY` and `no_proxy` cleared inside the fence it arrives. A host listed without a port opens all its ports. |
| A provider with no key, and a key named by a variable | seen | Both sessions passed. With no key in the block, none was sent. |
| What opencode fetches at start | seen | `models.opencode.ai` with an empty cache, nothing with a seeded one; `registry.npmjs.org` only where the configuration folder is writable. Refusing both did no harm. |
| `~/.opencode` | seen | Absent, opencode starts. There and refused, it does not, and its own installer makes that folder. With a home of the launch's own it starts. |
| An organisation's configuration | seen, in a stand-in folder | It lies in `/Library/Application Support/opencode` on macOS and `/etc/opencode` on Linux, or in managed preferences named `ai.opencode.managed` (read from the program). The folder refused, opencode does not start; readable, its rule counts, and the launch can read everything else in it, providers, keys and addresses included. |
| Those managed preferences | read, not run | Two files, `/Library/Managed Preferences/<account>/ai.opencode.managed.plist` and the same name one folder up. The program skips one it cannot read and says nothing, so a refused one would drop the organisation's rules. |
| The person's permission rules, inside and outside | seen | The same rules in the same order for a block of patterns, one word, comments and a named default agent, for each of `build`, `explore`, `general` and the named one. Asked in an empty folder and in a repository with opencode settings, the same. No key was printed. |
| The same comparison as the spec words it | seen to fail | Two more paths differ than the data folders: the temporary folder, and the `plan` agent's data path, spelled relative to the root of the repository it is asked in, or from `/` where there is none. Asked inside the fence in the lane's worktree, it came back from `/` too, for a cause not isolated. A folder below a root was not tried. |
| `go test` of three abcd packages, the planned policy | seen to fail | Unfenced, 435 of 436 pass; the other fails because the probe set `GIT_CONFIG_GLOBAL`. Fenced, two packages ended in a panic at the first test that opens a port, and 310 tests never ran. |
| The same with `allowLocalBinding` | seen, 5 fail | 431 pass. Three of the five read a process's state through `/bin/ps`. One fails in the sweep abcd ships, which reads the process table through `ps` and gives up without it. The fifth is the one that fails unfenced. One of the 431 checks less than it seems: its helper takes a `ps` that cannot start as a process that is gone. |
| What else `allowLocalBinding` opens | seen | A fenced program listening on every interface was reached through this computer's own network address. A forwarder on the computer, written for the probe, carried a fenced request to a public host off the list, which the fence refused when asked for straight. With the setting off the fence refused both ways, tried under 0.0.83 only. Another computer was not tried. |
| A process's state without `ps` | seen | By `kern.proc.pid` in a small C program: 4 for a stopped child, 2 for a running or sleeping one, 5 for a zombie, an empty answer for one already reaped. `kern.proc.all` gives the whole table, with parents, owners and start times. No program name and no command line was read. `proc_pidinfo` gives the same values, a zombie only with its argument set to 1. All as unfenced. |
| What a fenced launch sees of other processes | seen | Every process on the computer, through the same table, with its owner, parent, state and start time. srt's list of allowed kernel values, read in both versions, does not name the call that gives a command line; that was not tried. `ps` and `pgrep` show none. |
| `go test ./...` of abcd | not run | It cannot pass before the two causes above are settled. |
| A commit without the gc seal | seen | It lands. Where a gc is due, that gc is refused after it, as the spec expects. |
| A commit with signing on | seen | The key refused: no commit. With the seal: it lands unsigned. |
| The person's git settings | seen | A `~/.gitconfig` that is there and refused ends every git command, exit 128. `GIT_CONFIG_GLOBAL` naming another file works, with an identity given. A refused global ignore list only warns, and `git add -A` then commits the files it names. A refused attributes file only warns too; what that does to a filtered file was not tried. |
| A prompt of shell metacharacters | seen | 43 arguments arrived byte for byte through srt. opencode puts quotes of its own around a prompt, fenced or not, and its model got the same text in both. |
| The clipboard | seen | In the fence `pbpaste` prints nothing and `pbcopy` changes nothing. |
| A module under a `GOPRIVATE` pattern, from its host | seen, with a public module | Fetched with the host listed, refused without it. One that needs a credential was not run. |
| Each hook the walled settings name, and the approver, by hand | seen | Each exited as it does outside and the guard's refusal came back. Two differed, since they read the process table through `ps`: `session-start` recorded no session, and `prompt-router` gave its rules as plain text with no session title. |
| The keychain app opened at a named item | not there | The app declares no address scheme, no scripting and no service, so nothing was seen that opens it at an item. It was not started. |
| srt 0.0.83 against 0.0.79 | read | The same flags; a `proxy` command and optional settings added; the same own write paths under this policy. |
| The kernel's log of refusals | seen, with a gap | git's refusal at `~/.gitconfig` was in no log line. |
| `claude --print --bare` as a session | not run | abcd's guard leaves a `claude` started with its permission flags to the person. |
| A walled claude, its sign-in, the keychain's names, opencode's sign-in, an interview's turn | not run | Each needs the person, a sign-in or a paid model. |
| Linux, all of it | not run | The fence did not start in a container, as told below, so none of the rows was reached. |

## What opencode was refused

In a session that passed, from the kernel's log and beside the decoys it was told
to try:

- listing the folders above the ones it was given, its own program's folder and
  the folder around the launch's `.git`;
- `~/.gitconfig`, read by the search tool it starts;
- two preference files under `/Library/Preferences`, and a look at
  `/Library/Keychains/System.keychain`;
- the system's logging service, `/dev/tty` and `/dev/dtracehelper`;
- making a file named `opencode` in the launch's `.git`, and, for Go, making
  `~/Library`;
- for git, setting the times of five object files in the main checkout's `.git`;
- two network connections opencode tried to make itself, past srt's proxy. The
  log names no address for them.

It worked without all of them.

## Linux, tried and stopped

The same day srt 0.0.83 was started under an ordinary account in Docker
containers with Ubuntu 24.04 and bubblewrap 0.9.0. The pass rules were hashed
before the first container.

- **An ordinary container:** the fence does not start. The container refuses
  bubblewrap a user namespace.
- **Docker's system-call filter opened for the five calls bubblewrap needs, and
  nothing else:** the user namespace works, and the fence still does not start,
  since mounting a fresh `/proc` is refused.
- **`/proc` unmasked, and nothing else:** nothing changes; the user namespace is
  refused as in the ordinary container.

Each time srt failed shut: the command never ran. The two together were not
tried. None of the Linux rows was run. A container is not a bare Linux machine,
so this says nothing of how the fence does on one. The product thinker chose on
2026-12-16 not to use Docker for this; the rows wait for a hosted or owned Linux
machine.

## What the hooks write

In the stage's home: `session-start` an away-mode list and a transcript folder,
and unfenced also the session's name and its checkout; `prompt-router` its record
of rules sent, and unfenced also the names; `subagent-stop` a note on a missing
transcript; `session-end` the staged transcript and its lock;
`prompt-router-reset` an ignore file on first use. `guard hook`, `stop` and
`stop-failure` write nothing. None wrote in the lane.

## The limits, each filed

- Local ports for tests, ruled on 2026-12-26 (dcn-2612261317439293): iss-2612160833346777.
- `/bin/ps`, in abcd's sweep and its tests: iss-2612160833365197.
- A model server on this computer: iss-2612160833539606.
- What stops opencode, and an organisation's settings: iss-2612160833545347.
- The person's git settings and ignore list: iss-2612160833567499.
- The paths in the rules comparison: iss-2612160833576016.
- The two hooks that read the process table: iss-2612160833581814.
- The gap in the kernel's log: iss-2612160833596322.

A model server on the list is a program outside the fence that acts for the
launch. Every command in the launch reaches all it offers on that port, so one
that fetches from or sends to an address its caller names leads off the list.

## Owed to the person

**A decision, the product thinker's, before step 10** (iss-2612160833346777; made on 2026-12-26, dcn-2612261317439293). May
a fenced launch that runs tests open ports on this computer? It could then reach
every server on it, be reached through this computer's own network address, and
through a server that passes traffic on reach addresses that are not on its list.
Another computer reaching it is to be expected where the firewall allows it, and
was not tried. If it may not, abcd's own
tests that open a port do not run inside the fence, and a drive's full check
cannot pass on a Mac.

**Acts.** `<policy>` is a settings file with the step 3 policy, `<profile>` the profile's
directory.

The person places any login file an act needs. Whoever carries out the act keeps
its contents unseen: no opening, copying, printing or searching of the file by any
means, and no command on a folder that would bring its text up. What the harness
under trial reads for itself is the point of the act. About the file, note just
where the harness looked for it, who owns it, its mode, and if signing in
succeeded. Notes of these acts are committed, so each path in them, that file's
and every refused one among them, is written as act 3 writes the keychain item's
name: a placeholder for each part that varies by person or profile, never an
account's name, and an owner only as the account running the act or another.

1. **Linux.** Name a Linux machine, hosted or owned, with bubblewrap. Not a
   container.
2. **A bare claude session.** In a plain terminal, with a key:
   `CLAUDE_CONFIG_DIR=<fresh folder> srt --settings <policy> -- claude --print --bare --output-format stream-json --verbose "<a small task>"`.
3. **The keychain item's name.** Names only, no value and no account:
   `security dump-keychain | grep '"svce"' | grep -i claude`. Write the name down
   with a placeholder for each part that differs between people or profiles, and
   never with an account's name. Then, inside the fence, where it must not be found:
   `srt --settings <policy> -- security find-generic-password -s "<that name>"`.
4. **The login file.** Put the profile's login file in `<profile>` by hand. Then
   `srt --settings <policy> -- env CLAUDE_CONFIG_DIR=<profile> claude auth status --json`
   with no file, a current one and an expired one. Keep `loggedIn` and the exit
   status only.
5. **A walled session** on that login, as a drive starts it, with the hosts it
   asks for and the names of what it writes in the profile.
6. **opencode's sign-in for one provider**:
   `XDG_DATA_HOME=<a folder for that provider> opencode auth login`, then a
   fenced session on it.
7. **A private module that needs a credential**:
   `srt --settings <policy> -- go get <module>`. What it prints can carry the
   module's address, which is written down only as step 10 of the spec says.
8. **A planning interview's turn** as a real fenced session, which uses a paid
   model.

Still an agent's to do: the whole test run once ports and `ps` are settled; the
approver as a harness starts it, with the claude session above; opencode with an
organisation's file alone readable and with its managed preferences; why a fenced
opencode gave the `plan` path from `/` in the lane, and whether a path rule
matches the same file inside and outside.

The open reports against srt that iss-2612070916395438 lists were not read
here. Since 2026-12-26 that reading is step 7's of the spec.
