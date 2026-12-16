# What the fence does to a real harness and to abcd's own tests

Dated 2026-12-16. Step 1 of
[spc-2610161751056096](../../specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md)
asks for probes of Anthropic's sandbox-runtime (srt) before any of the fence is
built. This note covers the ones that need neither a person nor a paid model,
on macOS. Nothing ran on Linux.

## Outcome

The choice of srt stands. Files, commits, prompts and an opencode session
behaved inside the fence as the spec needs, once the changes below are made.
Two results change the plan:

1. **abcd's own tests do not pass in the fence as planned.** A test that opens a
   port on this computer is refused, and one that starts `/bin/ps` cannot. The
   spec runs a drive's preflight inside the fence (step 17), so on macOS that
   preflight cannot pass today. Opening local ports mends the first and also
   opens every server the person runs on the computer. The second has no setting
   in srt. The intent's own grounds say the idea would be shown wrong if fenced
   runs broke tests often, so this is settled before step 10 and not after it.
2. **A model server on this computer is out of reach as planned**, even with its
   host on the list.

## How it was run

Lab `lab-261216075545-ba88380`, at commit `ba883808a`. Each probe's pass rule
was written down and hashed before the first run. Each ran unfenced, then under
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
| An organisation's configuration | seen, in a stand-in folder | It lies in `/Library/Application Support/opencode` on macOS and `/etc/opencode` on Linux, or in managed preferences named `ai.opencode.managed` (read from the program). Refused, opencode does not start; readable, its rule counts. |
| The person's permission rules, inside and outside | seen | The same rules in the same order for a block of patterns, one word, comments and a named default agent, for each of `build`, `explore`, `general` and the named one. Asked in an empty folder and in a repository with opencode settings, the same. No key was printed. |
| The same comparison as the spec words it | seen to fail | Two more paths differ than the data folders: the temporary folder, and the `plan` agent's data path, spelled relative to where the question is asked. |
| `go test` of three abcd packages, the planned policy | seen to fail | Unfenced, 435 of 436 pass; the other fails because the probe set `GIT_CONFIG_GLOBAL`. Fenced, two packages ended in a panic at the first test that opens a port, and 310 tests never ran. |
| The same with `allowLocalBinding` | seen, 4 fail | 431 pass. The 4 that fail each read a child's state through `/bin/ps`. |
| `go test ./...` of abcd | not run | It cannot pass before the two causes above are settled. |
| A commit without the gc seal | seen | It lands. Where a gc is due, that gc is refused after it, as the spec expects. |
| A commit with signing on | seen | The key refused: no commit. With the seal: it lands unsigned. |
| The person's git settings | seen | A `~/.gitconfig` that is there and refused ends every git command, exit 128. `GIT_CONFIG_GLOBAL` naming another file works, with an identity given. A refused global ignore list only warns, and `git add -A` then commits the files it names. |
| A prompt of shell metacharacters | seen | 41 arguments arrived byte for byte, and opencode's model got the same prompt as unfenced. |
| The clipboard | seen | In the fence `pbpaste` prints nothing and `pbcopy` changes nothing. |
| A module under a `GOPRIVATE` pattern, from its host | seen, with a public module | Fetched with the host listed, refused without it. One that needs a credential was not run. |
| Each hook the walled settings name, and the approver, by hand | seen | Each exited as it does outside and the guard's refusal came back. `session-start` could not read the process table, so it recorded no session. |
| The keychain app opened at a named item | not there | The app declares no address scheme, no scripting and no service, so nothing was seen that opens it at an item. It was not started. |
| srt 0.0.83 against 0.0.79 | read | The same flags; a `proxy` command and optional settings added; the same own write paths under this policy. |
| The kernel's log of refusals | seen, with a gap | git's refusal at `~/.gitconfig` was in no log line. |
| `claude --print --bare` as a session | not run | abcd's guard leaves a `claude` started with its permission flags to the person, so it was not started from a script instead. |
| A walled claude, its sign-in, the keychain's names, opencode's sign-in, an interview's turn | not run | Each needs the person, a sign-in or a paid model. |
| Linux, all of it | not run | Docker Desktop is installed and its engine was not running; no other tool that runs Linux is here. Nothing was started or installed. |

## The limits, each filed

- Local ports for tests: iss-2612160833346777.
- `/bin/ps` for tests: iss-2612160833365197.
- A model server on this computer: iss-2612160833539606.
- The three folders that stop opencode: iss-2612160833545347.
- The person's git settings and ignore list: iss-2612160833567499.
- The paths in the rules comparison: iss-2612160833576016.
- The session-start hook: iss-2612160833581814.
- The gap in the kernel's log: iss-2612160833596322.

## Owed to the person

`<policy>` is a settings file with the step 3 policy, `<profile>` the profile's
directory.

1. **Linux.** Start Docker Desktop, or name a Linux computer with bubblewrap.
2. **A bare claude session.** In a plain terminal, with a key:
   `CLAUDE_CONFIG_DIR=<fresh folder> srt --settings <policy> -- claude --print --bare --output-format stream-json --verbose "<a small task>"`.
3. **The keychain item's name.** Names only, no value and no account:
   `security dump-keychain | grep '"svce"' | grep -i claude`. Then, inside the
   fence, where it must not be found:
   `srt --settings <policy> -- security find-generic-password -s "<that name>"`.
4. **The login file.** Put the profile's login file in `<profile>` by hand. Then
   `srt --settings <policy> -- env CLAUDE_CONFIG_DIR=<profile> claude auth status --json`
   with no file, a current one and an expired one. Keep `loggedIn` and the exit
   status only.
5. **A walled session** on that login, as a drive starts it, with the hosts it
   asks for and what it writes in the profile.
6. **opencode's sign-in for one provider**:
   `XDG_DATA_HOME=<a folder for that provider> opencode auth login`, then a
   fenced session on it.
7. **A private module that needs a credential**:
   `srt --settings <policy> -- go get <module>`.
8. **A planning interview's turn** as a real fenced session, which uses a paid
   model.

Still an agent's to do: the whole test run once ports and `ps` are settled, and
the open reports against srt that iss-2612070916395438 lists, which were not
read here.
