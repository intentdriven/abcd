# Configuration Model

Almost nothing here is a decision anyone has to make. Installing abcd asks
four questions and, at a terminal, a fifth about the README and two about live
brief sessions, records the answers and whether it created the README, and gets
on with it; `ahoy install --attribution` writes one more key and `ahoy install
--outbound` two more, and sixteen further keys can be hand-set and are read but
never written. Beyond those twenty-six, the binary reads only keys a person
opts into: the provider adapter's `oracle` keys (the reviewer route's
`oracle.review` among them) and the interview's list style and redraft
bound, both below, the implement loop's `pace` (`pace.work_minutes`, `pace.pause_minutes`,
`pace.sub_agents` and `pace.fix_rounds`, and the drain's `pace.stuck_refusals`,
1 to 64 and 3 by default, and `pace.stuck_minutes`, 1 to 10080 and 60 by default;
`internal/core/implement/loop/pace.go`), the drain's bundle cap
`drain.bundle_max` and its limit on lanes in work `drain.in_work_max` (both
below), a drive's default length `drive.until_days` (below), the consistency pass's `consistency`
keys (`internal/core/intent/consistency_config.go`), the reservation holder's
`reservation.github_username`, read from the machine layer alone
(`internal/core/claim/holder.go`), the reservation cap's `reservation.max_live`
(how many live reservations one person may hold across all of their sessions:
1 to 100 and 10 by default), set by the repository's file at origin's default
branch and lowered, never raised, by the machine's (below;
`internal/core/claim/maxlive.go`), the load gate's `load.preflights`, read
from the machine layer alone (the person's `~/.abcd.noindex/config.json`), 1 to
4 and 1 by default, never from a repository
(`internal/core/implement/load_slots.go`), the load gate's `load.race_runs`
(how many race runs of one account the race gate admits at once above one
preflight at a time), read from the machine layer alone or
`ABCD_LOAD_RACE_RUNS`, 1 to 2 and 1 by default, never from a repository
(`internal/core/implement/load_slots.go`), the load gate's
`load.narrow_runs`, read from the machine layer alone, 1 to 32 and by default half
the online cores divided by 2, never from a repository, with no environment variable
(`internal/core/implement/load_narrow.go`), the load gate's memory floors
`load.memory_floor_macos` (`warn` by default, or `critical`) and
`load.memory_floor_linux` (a whole percentage from 1 to 100, 10 by default),
each read from the machine layer alone, a repository's key named as ignored
(`internal/core/implement/load_memory.go`), the Go build cache's
`load.go_cache_limit_gib`, read from the machine layer alone, 1 to 1048576 and 100
by default, never from a repository, with no environment variable
(`internal/core/ahoy/worktree/cachetrim.go`), `protect.off`, read from the
machine layer under the account's own home alone, false by default, which
switches off the load gate's write protection on the person's computer
(`internal/core/writewall`; see [`27-implement.md`](../04-surfaces/27-implement.md)),
the quiet window of `ahoy worktree
prune`, `worktrees.quiet_days` (how many days without activity make an
unmerged worktree with no open pull request quiet: 1 to 36500 and 14 by
default; `internal/core/ahoy/worktree/quiet.go`), the record slug cap
`records.slug_cap` (below), the launch ledger's retention
`ledger.retention_days` and `ledger.retention_count` (whole numbers from 1 to
36500 and from 1 to 1000000, 32 days and 20000 entries by default, the shipped
30 days held to the floor without a word, from the machine layer, a days
figure set below the floor of 32 read as the floor and named as such, and a
repository's figure standing only where it is longer, for that repository's
launches alone, one below named as ignored, since each launch prunes the store
every repository shares by the figures it read;
`internal/core/runner/config.go`), the matrix run's spending
cap `matrix.spend_cap` (an amount in usd for a run with a metered cell, set
in the machine layer alone, a repository's refused, and with no default: a
run's own `spend_cap` overrides it, and a metered run with neither is refused;
`internal/core/matrix/cap.go`), the person's price for one copy of each
metered model `matrix.cost_per_copy` (an amount in usd by
`<provider>/<model>`, from the machine layer alone, a repository's named as
ignored: an experiment offers no metered model without one, is refused one, and
puts the price in its declaration, while a plain lab run needs none;
`internal/core/matrix/cap.go`), the build's review set under `review`, the
class map `models.classes` and each class's effort `models.effort`
(`internal/core/implement/loop/reviewset.go`), the question limits
under `question` (below), the spot-check's window and sample under `spotcheck`
(below), the provider review's `land_review.fixture_paths` (exact paths, or
folders ending in a slash, whose files may be sent although named like a secret;
read from `.abcd/config.json` at the branch's base commit alone, so a branch
cannot clear its own files; `internal/core/landreview/landreview.go`), the status line's table under `statusline` (`statusline.elements`,
`statusline.detail_order` and `statusline.thresholds`, from the machine's file
and then the repository's working-tree file, `visible: false` from either layer
hiding an element; below), and the runner
routes under `roles` and `runner` (`internal/core/runner/config.go`).
Everything else on this page is either a
store abcd lays out for itself, a policy that follows from one of those four
answers, or an axis the design commits to and has not built.

**Read the schema as two lists.** The keys the binary reads come first and are
shipped behaviour. Everything after them is **staged**, per the truth rule in
[`../00-meta.md`](../00-meta.md#the-truth-rule).

## `.abcd/config.json`

### The keys the binary reads

Twenty-six keys plus a `meta` block. Install asks about visibility, the docs target,
the oracle backend, the deep scan (the last only when visibility is private
and the deep scanner is on `PATH`), and the README question (only of a person
at a terminal, in a run without the approve-everything flag, once
`.abcd/config.json` exists), and writes those values back; the README answer is
`readme.parts`, a list of part names (`[]` for no), which
`ahoy install --readme-parts` also sets in any run. Install also records
`readme.created` when it creates `README.md`, and uninstall clears it once that
file is gone. Install asks the same person whether to set up live brief
sessions and where they may run, and writes the answer as `sessions.live`
(`local`, `cloud`, `both` or `none`; the answer `later` writes nothing), which
`ahoy install --live-sessions` also sets in any run. `abcd session setup`
writes it too, recording where sessions may run, and `abcd session blueprint`,
and `abcd session start` when the sign-in app is not yet set up, ask the
question again at a terminal while it is unanswered. `attribution.hook` is
written by `ahoy install --attribution`, and `outbound.hook` and
`outbound.forge` together by `ahoy install --outbound`, the one outbound
switch; the shell guard reads `outbound.forge`, and an install
completes a repository that records only one of the two and leaves the other
absent, while a key set to `false` is the repository's choice and is left as it
is. The remaining sixteen —
whether abcd should enable the forge's own secret scanning, the rules loader's
refresh backstop, the filing-time match's threshold and compared fields,
whether `abcd land` pushes and queues, whether a reservation may be made on
an origin GitHub names a fork, the GitHub settings the remote apply keeps,
the checks it requires and the repository's own abcd GitHub App that is the one
bypass of its reservation-branch ruleset (`github.app_id`), whether the shell guard also holds a pull
request's title and body to RS004 (`outbound.declare_mentions`, a rule a
repository adopts, so no install sets it), who merges (`facilitator.mode`,
`human` by default or `auto`, read by the merge gate, the board and the shell
guard at the default branch's tip, where the repository's committed value
decides and otherwise the person's own global setting in the machine layer
does, [adr-2611262044127943](../../decisions/adrs/2611262044127943-the-project-s-committed-facilitator-mode.md)), the
file a release cut appends its digest to (`release.digest`, read from the
repository layer alone), whether abcd sweeps on its own (`sweep.automatic`),
the command an experiment scores a copy by (`experiment.check`, read at the
commit it freezes) and the workflow `abcd status` watches
(`status.scheduled_workflow`, read at the default branch's tip) — are
hand-set: the binary reads them and never writes them.

```json
{
  "meta": {                             // setup block — stamped and read by ahoy
    "schema_version": 1,
    "setup_version": "0.1.0",
    "setup_date": "2026-05-04",
    "project_name": "abcd-cli"
  },
  "repo": {
    "visibility": "private"             // "private" | "public" — set by ahoy each run, no silent default
  },
  "docs": {
    "target": "agents_md"               // "agents_md" | "skip" — whether AGENTS.md carries the marker
                                        //   block; "skip" is the default, so a default install names abcd
                                        //   in no conventions file. "claude_md" and "both" are read for
                                        //   detection and uninstall, and refused at setup with the
                                        //   explanation naming this setting (itd-2610030814013772)
  },
  "oracle": {
    "backend": "host-delegated"         // "host-delegated" (default: abcd emits a prompt, the host runs it —
                                        //   no API keys, no model config) | "native" | "cli" | "api" | "mcp"
  },
  "scan": {
    "deep": false,                      // the native secret/PII scan is the default; deep adds an opt-in
                                        //   external backend, asked only when it is available
    "native_secret_scanning": true      // an explicit false keeps the forge's own secret-scanning toggles
                                        //   as they are in `ahoy remote apply`; the rest of the settings
                                        //   baseline is still audited and applied
  },
  "github": {                           // the settings baseline of `ahoy --remote` and `ahoy remote apply`
                                        //   (itd-2610290746077716); a key or a setting it does not know
                                        //   refuses the run, naming it
    "keep": ["has_wiki"],               // settings abcd leaves exactly as they are, by the keys the audit
                                        //   prints; absent keeps nothing
    "required_checks": ["build"],       // replaces the checks taken from the workflows; absent takes them
                                        //   from the workflows every pull request runs
    "app_id": 123456                    // the repository's own abcd GitHub App, by its numeric id: the one
                                        //   bypass of the `abcd: reserve branches` ruleset; absent leaves that
                                        //   ruleset owed (dcn-2612021307052202)
  },
  "attribution": {
    "hook": true                        // the committed prepare-commit-msg prompt asking each commit to
                                        //   declare whether a tool assisted it
  },
  "outbound": {
    "hook": true,                       // the committed commit-msg gate refusing a session URL or a tool
                                        //   footer; runs only the abcd `git config --local abcd.binary` names,
                                        //   which --outbound sets, clone-local, to the copy it verified
    "forge": true,                      // the shell guard refuses a posting gh pr/issue command whose title,
                                        //   body or body file carries either shape (forge-text-outbound), and
                                        //   a gh pr create/new/edit whose body has no Assisted-by line in an
                                        //   accepted form (forge-text-disclosure)
    "declare_mentions": true            // beside forge only: the shell guard refuses a gh pr create/new/edit
                                        //   whose title and body name an iss-N with no Resolves:/Refs: line
                                        //   declaring it (forge-text-mention, RS004 before the push)
  },
  "rules": {
    "force_refresh_every_n": 15         // prompt-router refresh backstop (itd-3). The primary refresh is
                                        //   event-driven, on SessionStart and PreCompact, so this large
                                        //   counter is a backstop: on every Nth prompt it clears the dedup
                                        //   ledgers, so any domain or memory note that prompt matches is
                                        //   sent again; a domain the prompt does not match is not sent.
                                        //   The away block comes back whole on it too, at least every
                                        //   15th prompt: a larger N does not delay the block
  },
  "match": {                            // the filing-time match of capture and the intent create
                                        //   (itd-2609212137116617), a lexical heuristic
    "threshold": 0.6,                   // share of the new text's terms a record must hold, in (0, 1],
                                        //   for a duplicates/refines link to be written
    "fields": ["issue.body", "intent.title", "intent.press_release"]
                                        // what each candidate offers; one or more of the three
  },
  "status": {                           // `abcd status` (04-surfaces/39-status.md)
    "scheduled_workflow": "nightly.yml" // the file name of the workflow a schedule runs on the default branch,
                                        //   at most 64 characters, read at the default branch's tip; a red
                                        //   verdict is named by the verb and the prompt's block until a green
                                        //   replaces it. Absent is off: the forge is not asked
  },
  "sweep": {                            // the sweep abcd runs on its own (04-surfaces/40-sweep.md)
    "automatic": true                   // on by default in a repository abcd manages, never outside one;
                                        //   false from any layer holds
  },
  "land": {                             // `abcd land` (04-surfaces/38-land.md)
    "push": true,                       // push the branch once a preflight receipt names its head
    "enqueue": true                     // arm and confirm its pull request where the merge gate allows
  },
  "reservation": {
    "fork_origin": "refuse"             // "refuse" | "<owner>/<name>": the one fork, if any, on which a
                                        //   reservation is made when GitHub names an origin push URL a
                                        //   fork (04-surfaces/37-reserve.md)
  },
  "facilitator": {
    "mode": "human"                     // "human" (default) | "auto": whether a person or abcd merges, read
                                        //   at the default branch's tip, which decides; where it is
                                        //   absent, the person's global setting in the machine layer
  },
  "release": {
    "digest": "internal/core/releasedigest/digest.json"
                                        // the file each release cut appends its release to; absent
                                        //   writes no digest. Read from the repository layer alone
  },
  "experiment": {
    "check": ["make", "test"]           // the command that checks the repository, a list of words run with no
                                        //   shell, by which an experiment scores a copy whose task has no hidden
                                        //   tests; read at the commit the experiment freezes
  },
  "sessions": {
    "live": "local"                     // "local" | "cloud" | "both" | "none": where live brief sessions
                                        //   may run. Written by install's question,
                                        //   `ahoy install --live-sessions`, `session
                                        //   setup`, and the answer `session start`
                                        //   or `session blueprint` asks
  },
  "readme": {
    "parts": ["licence", "links"],      // the README parts abcd keeps in README.md; [] is answered no and is
                                        //   not asked again, an absent key is not yet answered. Written by
                                        //   install's README question or `ahoy install --readme-parts`
                                        //   (04-surfaces/01-ahoy.md)
    "created": true                     // README.md was created by abcd; written by install, cleared by
                                        //   uninstall once that file is gone
  }
}
```

The `match` keys are read through the layered configuration reader
(`internal/core/layered`), as the provider adapter's `oracle` keys below are:
`.abcd/config.json` wins, then
`~/.abcd.noindex/config.json`, then the bundled default above, and each value is
reported with the file it came from. The reader claims the `match` namespace,
so a misspelt key, a threshold outside its range and a field outside the set
are refused naming the file, never passed over for the default. A refusal
there never refuses a filing: the record is written unlinked and the verb says
which key was refused.

The `land` keys are read through the same reader, which claims the `land`
namespace, but with a deliberately different precedence: every layer that
holds a key is decoded and the values are ANDed, so off wins from any layer.
`~/.abcd.noindex/config.json` can switch an outward act off for every
repository on the machine and no repository's file switches it back on, as the
rules loader's kill switch holds against a repository. `--no-push` and
`--no-enqueue` add a flag-layer off for one run; no flag turns a key on. The
repository layer is read in the working directory's checkout and in the landed
branch's own, and both are ANDed; a home the reader refuses hides the machine
layer and its offs, so both acts read as off. The verb names the layer and file
that turned an act off.

The `sweep.automatic` key is read through the same reader, which claims the
`sweep` namespace, and is a restriction (adr-2611011332427073): every layer
that holds it is decoded, and false in the repository's file or the machine's
holds. It decides only within a repository abcd manages; outside one the
sweep abcd runs on its own after a landing and at a drain's end never runs,
whatever a layer says. A file the reader cannot read, a misspelt key under
`sweep`, a value that is not a boolean and a home the reader refuses each
read as off, and the act the sweep would have followed names why
(`internal/core/sweep/auto.go`).

The `reservation.fork_origin` key is read through the same reader, in the
ordinary precedence: `.abcd/config.json` wins, then `~/.abcd.noindex/config.json`,
then the bundled `"refuse"` (dcn-2610161141338923). It names a fork,
`"<owner>/<name>"`, only for a repository whose own home is that fork on
GitHub, where every account working on it reserves; the fork refusal names it.
The value names the one fork it allows, so a fork of that fork, which inherits
the committed file, is still refused, naming both; the two are compared without
regard to case, and a reservation let through on the allowed fork says so
(dcn-2610161223212218). It is read only once the forge has named one of
origin's push URLs a fork, so a malformed value (neither `"refuse"` nor one
plain owner and one plain name), or a misspelt key under `reservation`, refuses
a reservation on a fork naming the file and never stops one anywhere else. The machine layer's `reservation.github_username`
(04-surfaces/37-reserve.md) shares the namespace; it is read from the machine
layer alone and is not one of the twenty-six. The holder lookup reads the
machine's own file whatever origin is, so a misspelt key under `reservation`
there refuses every reservation that reaches that lookup, on a fork or not.

The `reservation.max_live` key, one person's ceiling on live reservations, 1
to 100 and 10 by default, runs the other way (itd-2611251809580662 decisions 3
and 8, refining dcn-2611222342270127 for this key alone): the repository's
`.abcd/config.json` sets it, read as stored at the commit origin itself names
as its default branch's tip when an act adds a reservation (an act refused,
to be run again, where origin cannot be asked or that commit cannot be
fetched), and as last
fetched by a view that only shows it, never from a working tree or
another branch, and `~/.abcd.noindex/config.json` may lower it on that machine
and never raise it, a higher figure there ignored and named. A checkout with no
default branch of origin reads no repository figure and says so. In the
repository's file the `reservation` namespace takes `max_live` and
`fork_origin`; `reservation.github_username` is refused there, naming the file
and the commit. A repository value out of range or an unknown key refuses an
act that adds a reservation, naming the file at the branch; a machine file that
is there but cannot be read refuses it too, naming the file, and one that is
not there reads as none. Neither refuses a release or a renewal
(`internal/core/claim/maxlive.go`).

The `drain.in_work_max` key, the most lanes one drain holds in work, 1 to 10
and 1 by default, is the repository's and the run's alone
(itd-2611251809580662 decision 2): a drain reads it once, when it begins, from
`--in-work`, then from the repository's `.abcd/config.json` as stored at the
commit origin itself names as its default branch's tip, as an act adding a
reservation reads `reservation.max_live`, never from a working tree or
another branch, then the bundled 1, and keeps it on its state with its layer
and origin. `~/.abcd.noindex/config.json` does not hold it: one there is
refused naming the file, never passed over. A repository value outside 1 to
10 refuses the drain's start naming the file at the branch; an origin that
cannot be asked, or names no default branch, leaves the bundled 1 and says so
(`internal/core/implement/loop/drain_inwork.go`). A drive reads none: it
holds one lane in work whatever the figure, and a drain it drives records
that one with layer `drive`. The `drain` namespace's readers claim it with
both of its keys, from one list.

The `drain.bundle_max` key is read through the same reader, and a repository
may only lower it: `~/.abcd.noindex/config.json` over the bundled 1 sets the
cap, and `.abcd/config.json` may lower it and never raise it
(itd-2611201450052326). The repository's file is whatever its last committer
wrote, and the cap bounds how many of the person's own reservations one lane
holds, so a repository figure above the machine's, or above the bundled 1
where the machine sets none, is ignored and named, as a repository's
`ledger.retention_days` below the machine's is. It is the most issues one drain lane
takes, a whole number from 1 to 10; the default stays 1 for now, so a drain
bundles only where a person sets the key, until the drain's figures exist. The reader claims the `drain` namespace, so a
misspelt key under it is refused naming the file, and a value outside 1 to 10
in any layer is refused naming its origin, never replaced by another layer. A drain reads
it once, when it starts, and keeps it on its state with the layer and origin
it came from, so a running drain keeps its cap whatever the files say later.

The `experiment.check` key is the command that checks the repository, a list
of words run with no shell (`["make", "test"]`), by which an experiment scores
each copy whose task has no hidden tests (itd-2612141509467149,
dcn-2612160115343130). It is the repository's alone: it is read from
`.abcd/config.json` as the commit the experiment freezes holds it, never from a
working tree, from a copy or from `~/.abcd.noindex/config.json`, which does not
hold it and is not asked. Absent, there is no such check. A value that is not a
list of words, is empty, or holds more than 64 words or a word of more than
1024 bytes or with a hidden character is refused naming the key and the file,
and so is one whose first word is a program not on this machine, a program
found only in, or named by a whole path into, a virtual environment's bin folder
or the checkout, or a relative path that
is no executable file of that commit, a link among them, since where one leads
is not checked: name the file itself; a misspelt key under `experiment` is
refused the same way. The command runs in an export of the copy, which holds no
`.git`, as the person's account and not sandboxed, and the plan the person says
yes to shows it ([`04-surfaces/31-lab.md`](../04-surfaces/31-lab.md)).
An issue joins a lead's lane when it comes after the lead in the drain order,
is eligible, has exactly the lead's category and has the lead's area (the
directory holding its `found_at` path, or that path itself when it is a
directory in the checkout); a `security` issue and one whose area is the
repository's root never join, and a member's severity may differ from its
lead's (`internal/core/implement/loop/drain_bundle.go`, 04-surfaces/35-drain.md).

The `drive.until_days` key, how many days a drive the person starts with no
`--until` runs, 1 to 31 and 7 by default, is the repository's alone
(itd-2611251809580662 decisions 1 and 9): a drive's start reads it once,
before its consent, from the repository's `.abcd/config.json` as stored at the
commit origin itself names as its default branch's tip, as
`drain.in_work_max` is read, never from a working tree, and turns it into an
end instant the consent shows and the yes covers. `~/.abcd.noindex/config.json`
does not hold it: one there is refused naming the file. A repository value
outside 1 to 31 refuses the start naming the file at the branch and the
commit; a checkout with no `origin`, an origin that cannot be asked, or one
that names no default branch leaves the bundled seven, and the start says why
before its question and in its log. `--until` is the person's own bound and
is held to none of this. A drive's re-execution passes the end it fixed as an
explicit `--until`, so a resuming start reads no default
(`internal/core/implement/loop/drive_bound.go`). The `drive` namespace's
readers claim it from one list that names the one layer holding each key, so
a key the person's machine holds there later is never mistaken for this one.

There is no separate `.abcd/meta.json` at repo scope: setup metadata is the `meta`
block. This repository's own config carries twelve of these blocks — `docs`,
`facilitator`, `github`, `meta`, `oracle`, `outbound`, `readme`, `release`, `repo`, `review`, `sessions`
and `status`. All but `facilitator`, `github`, `release`, `review` and `status`, which this repository
sets by hand for its own merging, the App its reservation sweep runs as, release cuts, review set and scheduled workflow, are what an
unremarkable managed repo carries; `review` holds `review.reviewers`, this repository's own
classes for its reviewers, where the bundled set runs one reviewer per role at
`research` (iss-2612021707229946).

### The provider adapter's keys

The OpenAI-compatible API adapter (itd-2609081951381895, adr-2609221009491186)
reads four keys under `oracle`, and the machine's
`oracle.bundled_context_providers` below, through the layered resolver, every one validated
when the configuration is read and refused loudly, naming the file and the key,
rather than skipped:

```json
{
  "oracle": {
    "api": {                             // MACHINE LAYER ONLY: ~/.abcd.noindex/config.json
      "openrouter": {
        "base_url": "https://openrouter.ai/api/v1",   // https, or http to this machine
        "key": "openrouter",             // a credential NAME, resolved through the credential
                                         //   source; omitted for a server that takes no key
        "models": ["typesafe/jev-1.13"], // the allowlist: the only models it may serve
        "stream_usage": false,           // optional, default true: false stops asking for
                                         //   usage in the stream, for a server that refuses it
        "pins": {                        // optional, OpenRouter's base URL only: one per listed model
          "typesafe/jev-1.13": {
            "order": ["deepinfra"],      // exactly one provider
            "quantizations": ["fp8"],    // exactly one quantization
            "canonical_slug": "typesafe/jev-1.13-20260915" // the model's permanent slug
          }
        },
        "read_generation": true,         // optional, OpenRouter's base URL only, default false:
                                         //   one extra request per call, to read what served it
        "logprob_models": []             // optional, default none: listed models a judgement is
                                         //   asked as a small text model scored by log-probability
      },
      "ollama": {
        "base_url": "http://127.0.0.1:11434/v1",
        "models": ["qwen3-coder:30b"],
        "pins": {                        // on a base URL on this machine: a local pin
          "qwen3-coder:30b": {
            "runtime": "ollama",         // ollama, llama.cpp or mlx
            "runtime_version": "0.14.2",
            "weights_sha256": "06c1…0bca", // the weight file's SHA-256, or Ollama's digest
            "quantisation": "Q4_K_M",
            "context_length": 32768,     // the context the server serves the model at
            "kv_cache_type": "f16"       // declared: no runtime reports it
          }                              // a llama.cpp pin also names "weights_file",
                                         //   the GGUF file's base name
        }
      }
    },
    "denylist": ["openai/*"],            // optional, none bundled; repo or machine
    "roles": { "scribe": "openrouter/typesafe/jev-1.13" },            // an agent in the roster; a keyed
    "judgements": { "duplicate-match": "shadow:openrouter/typesafe/jev-1.13" } // provider's routes: machine only;
                                         //   host | shadow:<provider>/<model> | <provider>/<model>
  },
  "spending": {                          // MACHINE LAYER ONLY, by provider block name; each figure
    "openrouter": {                      //   optional, a positive amount in US dollars
      "daily_limit_usd": 1,              // the most it may spend in a UTC day
      "weekly_limit_usd": 2.5,           // in a UTC week from Monday; no default for any block
      "monthly_limit_usd": 8,            // in a UTC month
      "run_limit_usd": 1                 // the most one run may spend
    }
  }
}
```

- **What a provider may spend stands outside its block.** A provider block admits
  only the members abcd knows, so a figure inside it would make an abcd that does
  not know the figure refuse every provider on the machine; a top-level block it
  does not know it passes over. The adapter reads `spending` with `oracle.api`,
  from the machine's file alone, and a repository's configuration that carries
  the block refuses the read. A `weekly_limit_usd` that stands in a provider block
  is read too: the lower of the two applies, and every write of the weekly figure
  takes it out in the same locked write. A figure that is no positive amount, or an
  entry with a member abcd does not know, is named as unusable in its place and
  fails nothing else; such an entry is written to by nothing, and what the person
  takes out by hand is named. `abcd ahoy connect` writes the figures, and sets a
  new provider up over an entry of its name only once the person has seen it and
  agreed. They are kept. The one call the code holds to them is a build's
  connected review ([`34-build.md`](../04-surfaces/34-build.md)), which goes to a
  `vertex` block with a key; no other call is held to one yet.

- **A provider block sits on the machine alone.** It names the address a key is
  sent to, so a repository's `.abcd/config.json` declaring `oracle.api` is
  refused: a checkout must never be able to aim the person's key at a server of
  its choosing. `abcd ahoy connect` writes the block once its verification
  succeeds (asked at most twice, below). It also writes the uses' routes and the
  limits, and is the one command that writes `~/.abcd.noindex/config.json`.
- **A block names its API kind** (adr-2612081302311943). With no `api` member a
  block is `openai`, the chat-completions kind above, and reads exactly as
  before; `"api": "openai"` is the same block. `"api": "vertex"` is Gemini on
  Vertex AI with a Vertex API key (`internal/adapter/vertexai`); any other
  value, or an empty one, is refused naming the kinds there are. Every kind is
  held to the same trust rules: the machine layer alone, the allowlist, the
  denylist, the skip of a repository route to a keyed block, and the pinned
  base URL.

  ```json
  "work-gemini": {
    "api": "vertex",
    "base_url": "https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global",
    "key": "work-gemini",
    "models": ["gemini-3.5-flash"]
  }
  ```

  A vertex block's `base_url` passes the shared pin, and its path is `/v1`
  (express mode's global address) or `/v1/projects/<project>/locations/<location>`,
  each segment lower case letters, digits and `-`; on a Google regional host
  (`<region>-aiplatform.googleapis.com`) or multi-region host
  (`aiplatform.<location>.rep.googleapis.com`) the host's location must be the
  path's location (dcn-2612100802417790, dcn-2612101103418448).
  Its host is plain ASCII (an internationalised host is written in its `xn--`
  form, since the dialler maps any other form before it connects) and ends in
  at most one dot, so the read judges the host the call reaches.
  A model id is one path segment: letters, digits, `.`, `_` and `-`, at most
  128. A vertex block reads `api`, `base_url`, `key`, `models` and a `weekly_limit_usd` that stands there, and
  refuses each OpenAI-compatible member, naming it and why: `pins` (OpenRouter
  routing and local pins are chat-completions only), `read_generation`
  (OpenRouter's generation record), `stream_usage` (Vertex reports usage in
  every answer) and `logprob_models` (Vertex serves no token log
  probabilities). A hand-edited https gateway address in front of Vertex is
  admitted on the same terms as one in front of an OpenAI-compatible service
  (dcn-2612081302171306). A runner's model route (`runner.<name>.model`, a
  request's model, `runner.local_servers`) to a block whose kind is not
  `openai` is refused before any runner is launched, naming the kind: a
  runner's own model and a local server's when the configuration is read, and a
  request's model when its dispatch begins and again at the launch
  (`admitModelFor`). A runner agent carries its own harness configuration, which
  cannot honour the block's key header and pinned address (dcn-2612081252049465).

  `abcd ahoy connect <provider> --api vertex --project <project> [--location
  <location>] --model <model> --home <home>` writes such a block. The address
  is derived in one function (`vertexai.BaseURL`): Vertex's global host for
  `global`, the default, and `<location>-aiplatform.googleapis.com` otherwise.
  The derivation holds what the person typed to the strict rules the read
  leaves to it (dcn-2612100802400449): a project id of 6 to 30 lower case
  letters, digits and `-`, a letter first and no `-` last, and a location of
  the same alphabet, a letter first, no `-` last and at most 52 characters, so
  the regional host stays a DNS name; a multi-region location (`us`, `eu`),
  served on a host of its own, is refused; it is set up instead with `--api
  vertex --base-url
  https://aiplatform.<us|eu>.rep.googleapis.com/v1/projects/<p>/locations/<loc>`,
  which the read admits and which keeps the verification call.
  `--base-url` in place of the project and location sets up a gateway, held to
  the vertex shapes above, and the two together are refused. `--model` is
  required, since the kind lists no models, and is refused before the key is
  asked; `--home none`, `--stream-usage` and `--guide` are refused. The one
  verification call asks sixteen tokens, the key in `x-goog-api-key`, and the
  key and the block are written only when it succeeds.
- **A call asks for its usage unless the block says not to.** The adapter sends
  `stream_options.include_usage` with every call, so the streamed answer ends
  with the token counts and the cost the call record carries (itd-166). A
  server that refuses the field fails the call with HTTP 400 or 422; when the
  refusal's body names `stream_options` or `include_usage`, it names
  `oracle.api.<provider>.stream_usage`, and set to `false`, calls go without
  the field and a call whose answer carries no usage records it as not
  reported. No ordinary call is retried without the field, since a retry is a
  second request. The setup is the one exception: `abcd ahoy connect` asks
  its verification call once more without the field when the first is
  refused with 400 or 422, and when that succeeds writes `stream_usage: false`
  into the block it creates and says so (`stream_usage_note` in its JSON).
  `--stream-usage=false` (or `=true`) sets the block's value outright, and
  the verification is then asked once, as given.
- **A pin holds a listed model to one OpenRouter provider**
  (iss-2610161734413178, itd-2610161733316518 decisions 5 and 6).
  `oracle.api.<provider>.pins.<model>` names exactly one provider in `order`,
  exactly one quantisation in `quantizations` (OpenRouter's values: int4,
  int8, fp4, fp6, fp8, fp16, bf16, fp32, unknown) and the model's permanent
  `canonical_slug`; the model must be on the block's list and not a `~`
  alias. A call to that model sends OpenRouter's provider routing object with
  `allow_fallbacks: false`, `require_parameters: true` and
  `data_collection: "deny"` beside them, which are the pin's own and not
  settable, so an outage is never served by another provider. One provider
  and one quantisation, because with fallbacks off OpenRouter still tries each
  provider `order` names, and one provider can serve a model at two
  quantisations. A pin is read only on a block whose `base_url` is
  OpenRouter's (`openrouter.ai`), since a server that ignored the object would
  leave the record claiming a pin nothing held; elsewhere it is refused. A pin
  sits in the provider block, so like the block it is the machine's alone.
  A role routed through opencode, to a pinned model or any other, is refused
  while the person's environment sets `OPENCODE_CONFIG`,
  `OPENCODE_CONFIG_DIR`, `OPENCODE_CONFIG_CONTENT`, `OPENCODE_PERMISSION`,
  `OPENCODE_TEST_HOME`, `OPENCODE_TEST_MANAGED_CONFIG_DIR`,
  `OPENCODE_MODELS_PATH`, `OPENCODE_MODELS_URL`, `OPENCODE_AUTH_CONTENT`,
  `OPENCODE_DB`, `OPENCODE_TUI_CONFIG`, `OPENCODE_PLUGIN_META_FILE`,
  `ANTHROPIC_BASE_URL`, `OPENAI_BASE_URL`, `NEON_AI_GATEWAY_BASE_URL` or
  `OPENCODE_REPO_CLONE_GITHUB_BASE_URL`: opencode is
  started with none of the person's set, so a role runs under the configuration
  in their home and one abcd writes for the run ([`02-adapters.md`](02-adapters.md)).
- **A local model's server is named by the person alone**
  (spc-2610161949559050 step 12). `runner.local_servers.<provider>/<model>`
  holds `command`, the absolute, clean path of the program that serves that
  model and then its arguments (at most 128 words of printable text, no
  program looked up on a `PATH`), for a model on a block whose `base_url` is on
  this machine and that lists it; anything else is refused when the
  configuration is read, naming the key. A model matrix launch starts it as
  the one local inference server for that model's local cell, in the
  account's home, with `ABCD_MATRIX_LOAD_CAP` set to the run's consented core
  cap, waits up to ten minutes for the block's model listing to answer with
  anything but a server error, and stops it, as one process group, when the
  cell's copies end. The command keeps the server in its own foreground: one
  that daemonises leaves that process group, out of reach of the stop. It is a command abcd executes, so like the rest of the
  `runner` namespace it is read from `~/.abcd.noindex/config.json` alone and
  refused in `.abcd/config.json`, and a run's declaration cannot name one
  (`internal/core/runner/config.go`, `internal/core/matrix/localserver.go`).
- **The fence's settings are the person's alone**
  (itd-2610161621364075, spc-2610161751056096 step 6). Three keys under
  `runner.sandbox` say what a fence around a launched agent is to be:
  - `off`: `true` runs launches without a fence, `false` asks for one. Unset is
    a third value of its own, read as neither.
  - `backend`: the program that makes the fence. It is `srt` when unset, and a
    name abcd does not know is refused, naming the known ones.
  - `hosts`: a list of hosts added to those a fenced launch may reach, each
    `host[:port]`, or `*.` before a name of two parts or more. `*`, a bare
    top-level domain, an address with a scheme, a letter outside ASCII, a name
    whose last part is a number and every other shape are refused by the
    entry's place in the list, its value not repeated, since it could hold a
    password. The rule is the one the fence's policy applies to the list
    (`fence.AddedHost`).

  Like the rest of the `runner` namespace they are read from
  `~/.abcd.noindex/config.json` alone and refused in `.abcd/config.json`, naming
  the machine's file, and no flag sets them. Their values are read from the
  account's own home, by the name the account database gives, and only by a
  command run with that home: under any other `HOME`,
  or where the database names no home abcd can read, no value is taken, and
  where a file abcd reads holds the block one line says so. One thing stands from either file, since it only tightens: an
  ask for the fence, `off: false`, or a block not read there that cannot be told
  not to ask. So neither a repository's files nor a command line switches the
  fence off or adds a host to it, save for an account whose home cannot be
  looked up: abcd cannot find that account's own file, so under another `HOME`
  an ask written there is not seen. A `sandbox` block at the top level of the
  file, beside `runner` instead of inside it, is refused, saying where it
  belongs. No refusal repeats a value or an unknown key of the block
  (`internal/core/runner/config_sandbox.go`).

  abcd does not yet start an agent inside the fence: the refusal is lifted on
  top of spc-2610161751056096 step 11 (dcn-2612311425092979), and until then a
  run that would start an agent and asks for one is refused before anything is
  created: by `build`, `implement step`, `drain`, `drain --drive`,
  `intent interview` and `reflect interview` with their own words for macOS and
  Linux (`internal/surface/cli/fence.go`), and again where the agent, a login
  status or a wall proof would start, which refuses any configuration or profile
  told to fence that carries no check's evidence, with reason `fenced`
  (`internal/core/runner/fenced.go`). The launch point gives that reason no other
  route and writes no fallback receipt. A matrix run and an experiment are
  refused for each cell a runner would start, before a copy is claimed, even
  where a check passed, since a copy is a clone abcd does not yet fence; and
  `land review codex` is refused where Codex would start. A run whose roles all stay with the host session is not
  judged, nor is one that only plans a draft. With `off: true` a run that starts
  agents says once that they are not fenced and names the file; unset, nothing is
  checked or said. A drive that started itself again says what holds then, and
  one the fence refuses ends there: it is not tried again and no older abcd is put
  back. A test reads the source for every caller of a launch point
  (`internal/core/runner/launchpoints_test.go`). The check of the fence and the offer to install its program stand behind
  the refusal and no run reaches them yet. The offer is made only to a person at
  a terminal with no host session, and installs only on a typed yes, with a
  short list of the environment. Behind the refusal, a fenced launch is given the
  person's environment by the walled launch's list, with `ANTHROPIC_API_KEY`
  where it signs in with that key, and is refused where `ANTHROPIC_BASE_URL`
  names another address; a fenced run says once which variables its agents are
  not given (dcn-2612311455490690), and that an agent inside the fence can start
  a background service already installed on the person's account, whose work the
  fence does not hold. A fence that does not go up is reason `fenced`, told by a
  mark the launch cannot write.
- **A local pin names a model on this machine down to its weights**
  (iss-2610161734428291, itd-2610161733316518's local cells). On a block whose
  `base_url` is on this machine, `oracle.api.<provider>.pins.<model>` declares
  every one of the runtime (`ollama`, `llama.cpp` or `mlx`), its
  `runtime_version`, `weights_sha256` (the weight file's SHA-256, or Ollama's
  model digest, all 64 hex digits with or without `sha256:`; `ollama list`
  shows only the start, the digest Ollama's `/api/tags` lists is whole),
  `quantisation`, `context_length`
  and `kv_cache_type`; a pin that leaves one out, or names a model off the
  block's list, is refused when the configuration is read. A `llama.cpp` pin
  also names `weights_file`, the base name of the GGUF file llama-server loads
  (`Qwen3-Coder-30B-A3B-Instruct-Q4_K_M.gguf`, printable characters and at
  most 200 bytes, the most of a served name the probe keeps), and is refused
  without it:
  llama-server reports no digest, so the file it has loaded is the one thing
  the probe can hold its weights to. abcd never hashes a weight file of its
  own accord: the person declares the digest. Before the route is used the
  server is probed, on this machine alone, bounded at five seconds, asking no
  model anything: Ollama's `/api/version`, `/api/show`, `/api/tags` and
  `/api/ps`, llama-server's `/props`, mlx_lm.server's `/v1/models`. A value the
  server reports otherwise than the pin refuses the route, naming the field,
  before the brief is sent; on llama-server that includes a model file other
  than `weights_file`, named as the server has it. A context llama-server
  serves otherwise is each slot's: `--ctx-size` is the total its `--parallel`
  slots share, so the fix is the pinned context times the slots, or
  `--parallel 1`. A route that runs a tool-using role (every role a runner
  runs) is also refused when the server says the model takes no tool calls,
  when Ollama cannot say what context it serves (it defaults to 4096 and
  truncates a longer prompt silently: set `num_ctx` in a Modelfile, or
  `OLLAMA_CONTEXT_LENGTH` and load the model), or when a llama-server pin
  declares a q4 KV cache. No runtime reports its KV cache's type, so that
  refusal rests on the pin's declaration alone, and the record lists the
  served cache type as not verified. A runner's route is probed before every
  run, and records its asked local fields as not verified, since opencode's
  own `~/.opencode/opencode.json` can point the provider elsewhere after the
  probe; the claude runner holds no pin, so a pinned route through it is
  refused before launch; a self-contained call reuses a report the pin held for a minute at
  most, and a report the pin refused, or a probe that read nothing, is never
  reused, so a server put right holds the route at its next use. Like every
  member of a provider block, a local pin is the machine's alone.
- **Reading back what served a call is the person's choice, per provider.**
  `oracle.api.<provider>.read_generation: true` makes every call through that
  block read OpenRouter's generation record once it is answered (the
  provider that served, every provider tried, the native token counts and
  the cost; itd-2610161733316518 decision 12). That is one extra request per
  call, with the same key, made only because the person turned it on: unset
  or `false`, the default, no call makes it. It is read only on a block whose
  `base_url` is OpenRouter's, the one server that keeps such a record, and
  refused elsewhere when the configuration is read, as a pin is; like every
  member of a provider block it is the machine's alone, so a repository can
  never make the person's calls send it. The opencode runner never makes it,
  since opencode holds the key there.
- **The allowlist alone decides; the denylist is optional and a union.** abcd
  bundles no vendor denylist (adr-2609300107513982), so a model a provider lists
  is served whichever vendor made it. `oracle.denylist` is the configuration's
  own: each layer's entries apply, an entry is a vendor prefix (`vendor/*`) or
  one model, and matching ignores case, OpenRouter's `~` alias prefix, a
  `:variant` suffix and a bracketed suffix (`[1m]`). No layer removes another's entry, and a block listing a
  model an entry matches is refused, naming the entry, whatever else it lists.
- **A drive's launch takes its vendor's models by name**
  (iss-2611080057001367). A model a runner request asks for, such as a review
  set's class, is admitted against its provider's list, except on a drive's
  launch of the claude harness on its separate login, for a route naming the
  harness's own vendor that the machine's class map resolves (`models.classes`
  over the bundled map, handed to the walled configuration as the drive
  starts) and that this machine configures no block for: the harness is
  handed the model's name alone and runs it on that login's subscription, so
  the route is admitted without a block. An `oracle.denylist` entry matching
  the route as written, or the model, still refuses it, and a vendor the
  machine does configure still holds the launch to its list. The denylist
  matches model names as written, so an entry for a full model id does not
  refuse a shorter alias a person maps a class to, or names in
  `runner.claude.model`; a person who denies a model maps no class to an
  alias of it and names none there. Everything else keeps the provider
  allowlist: a launch outside a drive, a route outside the class map, another
  vendor's route, opencode and the host. A `--route`'s model and
  `runner.<name>.model` are admitted against a configured provider when they
  are read, with one exception (iss-2612081002083867): `runner.claude.model`
  naming the harness's own vendor, on a machine that configures no block for
  that vendor, is kept when read (its shape and the denylist checked) and
  admitted at each launch by the rule above, the class map's routes and that
  one route alike, since the runner namespace is the machine's alone as the
  class map is. It is how a subscription-only machine sets the model a drive's
  implementer runs on, as the implementer launches at no class; a launch of it
  outside a drive is refused before anything starts, naming the unconfigured
  provider.
- **A route is `<provider>/<model>`.** A role or a judgement type the
  machine's file points at a model its provider does not list is refused naming
  the list, every such route of the file at once, with what to do by hand: point
  each route at a listed model or remove it, or, where the block can list them,
  add the models to its list. A writer of the providers, routes or limits reads
  what it is about to write and writes nothing this read would refuse. The
  `runner` settings have a read of their own, which those writers do not make.
  The same route in a repository's `.abcd/config.json`, to a provider
  that holds no key, is skipped with one diagnostic naming the file, the route
  and the list, and the machine's own route to that name, if it has one,
  applies in its place (the technical facilitator's ruling CD3 of 2026-10-02);
  a model the denylist matches is refused from either file. A route pointed at
  a provider this machine has not configured is a diagnostic, not a refusal: a
  repository's such route is skipped where `~/.abcd.noindex/config.json` routes the
  same name, so the owner's setting applies (ruling CD4 of 2026-10-02), and
  otherwise the step stays on the host, as it would with nothing configured
  (adr-25, amended 2026-10-02). A role outside the
  roster is named and skipped, like an orphan routing row. A route's name is a
  plain lower-case name. A repository route that is not `<provider>/<model>`,
  or whose name only the repository spells otherwise (a lookalike letter from
  another script, a space, a control character), is skipped with one
  diagnostic naming the repository's file and the offending text, sanitised
  and with any non-ASCII letter spelled as an escape; the rest of the
  configuration loads, and the machine's own route to that name, if it has
  one, applies in its place (ruling CD2 of 2026-09-29). The same fault in
  `~/.abcd.noindex/config.json` is refused, because that file is the person's own and a
  route they set is never dropped silently.
- **A judgement type's route has a mode** (itd-2609221009495079). An
  `oracle.judgements.<type>` value is `host`, `shadow:<provider>/<model>` or
  `<provider>/<model>`. `host`, or no route, keeps the type on the host. A
  repository's `host` holds against the machine's route to the same name,
  since it only keeps work on the host. Only the person's own configuration
  turns a type on: a bare `<provider>/<model>` is honoured from
  `~/.abcd.noindex/config.json`, the rule a role handed to a runner follows
  (`runner.personal`). The same route
  in a repository's `.abcd/config.json` is skipped with one diagnostic naming
  the file and the route, and the machine's own route to the type applies in
  its place, in its own mode, or the host when the machine sets none; so a
  repository never turns a machine's shadow into on. A repository may still
  set `host`, or `shadow:<provider>/<model>`, which decides nothing. In
  **shadow** the host still decides.
  The decision adapter is asked the same typed question over the same state
  beside it and decides nothing. Each pair (the host's answer, the adapter's
  answer and probability, the state's SHA-256 and size) is appended to
  `pairs.jsonl` in the newest lab home the repository's lane of
  `~/.abcd.noindex/lab/` holds, so `abcd lab mint` comes first. A state larger
  than the model's window (32K tokens, counted high at three bytes a token) is
  never sent: its pair is recorded as skipped with the size. With no lab
  minted, the host still decides and no pair is kept. A bare
  `<provider>/<model>` **turns the type on**: the adapter decides, and the run
  record names the route and the model that answered. If the adapter cannot
  answer (unreachable, failed, an answer outside the question's choices, a
  state over its window), the host decides instead, with a receipt saying
  why. A judgement routed to a model its provider's block names in
  `logprob_models` (each a model the block lists; machine layer only, as the
  block is) is asked as the second candidate, a small text model whose
  options are scored by the log-probability of their one-token labels; every
  other route asks the first, a typed-decision model, for a JSON answer
  ([`02-adapters.md`](02-adapters.md)). A shadow route passes every rule a route turned on does (the
  allowlist, the denylist, the keyed-provider skip, the malformed-route skip)
  when the configuration is read and before any call. A role takes no mode.
  The types are a closed registry: `remedy-read`, `duplicate-match`,
  `unmeetable-criteria`, `eligibility-residual`, `source-classification`,
  `source-selection`, `memory-check`, `ledger-category`, `ledger-severity`,
  `prepass-overlap`, `present-tense-advisory`, `embark-lesson-ranking`. A
  route naming anything else is
  a diagnostic and is skipped. The drain's judgement before a lane opens runs
  as `eligibility-residual`, a choice of `no`, `user-visible` or
  `trust-rule`, and the drain's move calls the router for it
  (`loop/drain_decide.go`). On the host, the default, the drain moves as it
  always did. In shadow, the move records a pair once the host's or the
  routed judge's answer is taken, and changes nothing else. Turned on, the
  move asks the adapter once the host's request is written, before any runner
  the drain's judge is routed to, and takes the answer the way a routed
  judge's is taken, with the route named `decision-adapter <provider>/<model>`
  in the drain's record. If the adapter cannot answer, the host's request
  stands, with a fallback receipt in the drain's state beside the routed
  judge's, and the adapter is not asked again for that request; a routed
  runner that never started is still started by a later move, since each of
  the two is marked asked only once it was. Embark's lesson ranking runs as
  `embark-lesson-ranking`, a score of 0 to 4 per lesson, and is the router's
  second caller: on the host the lessons command lists one question per
  lesson and the host's scores, handed back in a scores file, rank the
  lessons; in shadow the adapter scores each lesson beside those scores and
  each pair is recorded; turned on, the adapter's scores rank and the host is
  asked nothing, and an adapter that cannot answer leaves the host's questions
  standing with a fallback receipt
  ([`04-surfaces/03-embark.md`](../04-surfaces/03-embark.md)). A route naming
  a type outside the registry is reported by both callers: the drain in its
  next step, embark on stderr and in its result. No other type's step calls
  the router yet. Those judgements are made in the host's command pages,
  which hand nothing back to the binary, so they stay on the host whatever
  their route says until their step calls the router. `abcd lab harvest` reports the agreement per type, and
  the research note filed from it is the evidence a ruling turns a type on
  with.
- **A route to a provider that holds a key sits on the machine alone.** Only a
  route the person set up on their own machine may spend their paid key (the
  product thinker's ruling AA(b) of 2026-09-29), so a repository's
  `.abcd/config.json` pointing a role or a judgement type at such a provider is
  skipped, with one diagnostic on stderr naming the route, `~/.abcd.noindex/config.json`
  as where to set it, and the repository's file as where to remove it (the
  technical facilitator's ruling CD2 of 2026-09-29). The rest of the
  configuration loads, so every other route and every command that reads it
  keeps working, and the machine's own route to that name, if it has one,
  applies in its place. Every front door that reads the configuration says
  each skipped route: `abcd ahoy connect` and `abcd ahoy credential` on
  stderr, the `abcd ahoy --providers` board among its lines, and the bare
  `abcd ahoy` board as the optional gap `oracle_api.route_skipped`. A route the denylist matches is refused whichever
  provider it names. A
  provider holds a key when its block names `key`, judged from the block and
  never by reading the credential store. A repository's route to a provider
  whose block names no key (a local server) is admitted and wins over the
  machine's per name, except a judgement type's route that turns the type on,
  which only the machine's file may set (above), and a `--route` the person
  types is unaffected.
- **A call that spends a key takes no repository settings unless the person typed its route.** A
  provider leg sends the connection's defaults, then the winning routing row's
  settings, then the `--route`'s. On a leg to a provider that holds a key and
  that the person did not type with `--route`, a row from the repository's
  `.abcd/config/oracle-routing.json` that names
  settings (`max_tokens`, `temperature`) is refused before the step runs, never
  dropped, naming each setting, the repository's file, and
  `agents.<agent>.settings` in `~/.abcd.noindex/oracle-routing.json` as where to move
  them, because the settings size and shape a call the person pays for. A
  keyed leg the person typed with `--route` is theirs, so there the repository
  row's settings merge within the provider's accepted set. A repository row
  without settings, the machine's own row and a keyless leg keep the merge.
- **Which agents a paid provider takes is the person's to widen, on their
  machine alone.** By default a provider that holds a key takes only the
  self-contained agents, the four cold-reading positions (ruling DR5 of
  2026-09-29, adapters chapter). `oracle.bundled_context_providers` in
  `~/.abcd.noindex/config.json` is the person's override: a list of provider names that
  may take bundled-context requests for file-reading agents. It takes one name
  that is no provider block, `codex`, which lets a build send the Codex
  reviewer a change (below). It is read from the machine layer alone, and a repository's `.abcd/config.json` declaring it is
  refused, as a repository's provider block is; a name this machine has not
  configured is a diagnostic that admits nothing. A named provider takes a
  file-reading agent only once abcd builds that agent's bundle, and none is
  built, so every file-reading agent is refused with a reason saying so. Two
  requests with a change's files need the list: a build's connected review and
  a build's Codex review, both below.
  Like every machine-layer key, the list is read only from a home outside
  every git working tree but the account's own (`layered.MachineRoots`,
  iss-2609300012273350); under any other the machine layer reads as absent
  and the list admits nothing. One request to a provider passes the rule: a build's connected
  review, which this list must name the provider of, and which carries the
  change's files to a `vertex` block with a key
  ([adr-2612261157312670](../../decisions/adrs/2612261157312670-a-connected-review-may-send-a-change-s.md),
  [the connected review's key](#the-connected-reviews-key)).
- **The model a provider reports is held to the denylist too.** An aggregator
  that answers with a model an `oracle.denylist` entry matches has substituted
  a model the configuration refuses; the answer is discarded and the refusal
  names what it reported. Every call records the provider, the model asked for
  and the model reported, so any other substitution is visible in the record,
  and an answer that reports no model is refused rather than recorded with an
  empty one.

Unconfigured, nothing changes: no provider block means no connection, and every
delegated step runs on the host. A role pointed at a configured provider takes its
agent's steps there whatever tier the routing tables name, and only a `--route`
overrides it for one run. The delegating verb sends such a step through the
adapter itself and ingests the answer (spc-2609251028149555), and its receipt
names the provider as the connection used.

### The reviewer route's keys

The RepoPrompt reviewer route (itd-6, spc-2609211950427074) reads two keys
under `oracle` through the layered resolver, each validated when `implement
step` reads it and refused loudly, naming the file and the key, rather than
passed over for the default:

```json
{
  "oracle": {
    "review": "rp",                      // "host" (the bundled default) | "rp"; repo or machine,
                                         //   the repository's file winning a key both set
    "rp": {                              // MACHINE LAYER ONLY: ~/.abcd.noindex/config.json
      "url": "http://127.0.0.1:7777/mcp",  // the MCP server's address: http or https to this
                                           //   machine, no credentials, query or fragment
      "tool": "oracle_send"              // optional: the tool a review is sent to
    }
  }
}
```

- **`oracle.review` selects the route.** `host` keeps a build lane's reviews on
  the host's own agents; `rp` sends the ruthless and security reviews to
  RepoPrompt over MCP ([`02-adapters.md`](02-adapters.md)). Any other value is
  refused. No flag sets it in this build.
- **The server sits on the machine alone.** `oracle.rp` names the address a
  review request (the lane's diff and its record) is sent to, so a
  repository's `.abcd/config.json` declaring it is refused, as a provider block
  is, and the URL is admitted only to localhost or a loopback address. A
  refusal never quotes the URL, which could carry a credential. An unknown key
  under `oracle.rp` is refused, and so is an `oracle.rp` with no `url`.
- **The server block is read on the rp route alone.** With `oracle.review`
  unset or `host`, `oracle.rp` is not read, so a fault in it refuses nothing in
  a repository that never opted in; every refusal above is the rp route's.
- **A route with no server here is not a fault.** A repository that sets
  `oracle.review` to `rp` on a machine whose file names no `oracle.rp.url`
  breaks nothing: each review the step hands out falls back to the host with a
  receipt whose reason is `absent`.

Unconfigured, nothing changes: every review runs on the host, and abcd never
starts, installs or configures RepoPrompt, and never writes either key.

### The Codex reviewer's keys

The Codex reviewer (itd-2612090324132384,
[`02-adapters.md`](02-adapters.md#reviewer-routes--the-command-line-runner-and-repoprompt-over-mcp))
is a runner, so its keys are under `runner` and are the machine's alone: a
repository that declares any of them is refused, as for every runner. The
person types them in `~/.abcd.noindex/config.json`, and only once the abcd that
reads that file knows the key: an older one refuses the whole file, which stops
every verb that reads a runner. The probe of a version needs none of them
(`scripts/probe-codex.sh` takes the profile and the model itself).

```json
{
  "runner": {
    "codex": {                        // its presence turns the reviewer on
      "profile": "reviewer",          // a plain folder name, under ~/.abcd.noindex/codex/profiles/
      "model": "openai/gpt-5.1-codex", // openai/<model>; no provider block needed
      "repositories": []              // repository addresses admitted by name
    }
  },
  "roles": {
    "ruthless-reviewer": { "runner": "codex" } // or security-reviewer, or both
  }
}
```

- **`runner.codex.profile`** names the folder Codex is given as its home for its
  own files; abcd writes its `config.toml` there and the person signs in to it
  once. Unset, nothing starts, and the refusal names the key.
- **`runner.codex.model`** is admitted with no provider block, where the machine
  configures none for `openai`; `oracle.denylist` still refuses it. Where the
  machine configures an `openai` block, that block's list decides. Unset,
  nothing starts.
- **`runner.codex.repositories`** names the repositories whose changes Codex may
  be asked to review, by hand with `abcd land review codex` or by a build. Every address git
  would fetch from or push to has to be in it. A password, and the user name of
  an http or https address, are taken off both sides; the login name of an ssh
  address is part of the address and is listed as git shows it. An address
  written directly in a branch's or the push default's setting is read as git
  would use it, rewrites included, and refused where a push rewrite applies to
  it. A repository with no remote cannot be reviewed yet, since the review is
  measured against origin's default branch. A forge's word that a repository is
  private admits nothing yet. It is a list of its own, beside
  `oracle.bundled_context_providers` and `oracle.bundles`. A Codex review
  started by hand, with the project folder or without, is held by this list
  alone: neither of those two is read for it.
- **A build's review** (spc-2612300146386688 step 2). A code or security
  reviewer role routed to `codex` takes one place of a round, and `abcd
  implement step` in a session starts Codex on it after the step's move, sending
  it the lane's self-contained request.
- **A build needs both lists.** Codex is another company receiving the change,
  so `oracle.bundled_context_providers` has to list `codex`, and
  `runner.codex.repositories` every address git would fetch from or push to in
  the repository. The person adds both on each computer and account that builds.
  A start that routes a review to Codex with either missing is refused before
  anything is written, naming the key and what to add, and so is a drain's move;
  both are asked again before each launch. The `oracle.bundles` list and cap for
  the review's kind bound the request; a provider block named `codex` makes the
  name ambiguous, so a start is refused, naming the block to rename, and mid-run
  nothing is sent.
  Both lists, the list and cap, the route, the profile, the model and the
  repository's rule to keep a review at the host are read again once the launch
  holds the profile, and any difference sends nothing; so is the time to look
  again, so a launch queued behind one that met the limit sends nothing.
  It runs on the person's subscription, so nothing is booked in the spending
  ledger. A start says when Codex cannot be used as things stand.
- **A build's waits.** A used-up allowance or a sign-in reported as failed
  leaves the place waiting. Codex prints a reset time in whole minutes, rounded
  down, in the zone of its own process, so abcd starts it in UTC and reads the
  time there, and takes it only when it is at most eight days ahead, waiting for
  the named minute to end; otherwise the wait is fifteen minutes. A session is
  told no time further off than a quarter of the reservation's lease, and
  Codex's own beside it, so that a session comes back while the lane's
  reservation is held; the place keeps Codex's time, so a move before it starts
  no Codex. The wait holds
  for the run that met the limit, on the profile it met it with, and holds back
  the start of Codex and nothing else: a step, the status line and a drain go on
  with any other work in the run, and give the time only where nothing else can
  be done. A change to either list, the role's route, the profile or the
  repository's rule ends the wait at once; a setting or address that cannot be
  read just then ends nothing. A review that is out with Codex is not a wait: a
  drain counts its lane as in work.
- **A review Codex did not make.** Every other refusal or failure, a declined
  review among them, gives the place to the host's reviewer, and an answer that
  was no review is kept beside the run as unusable. A drive, a trial and an
  auto-plan run ask Codex nothing, and Codex takes one place of a role in a
  round. Each review of a role routed to Codex that another reviewer makes has
  exactly one fallback receipt, naming its return path, why, and who made it:
  written in the locked write that hands the place out or takes it from Codex,
  brought to who is handed it by each write that hands it out again, a runner's
  claim among them, and to the route that answered by the write that records
  the verdict.
- **Setting it up** takes, in order: these keys; the profile made by
  `scripts/probe-codex.sh`, in a source checkout of abcd, since nothing in an
  installed abcd makes it; the profile signed in once by the person, with
  `CODEX_HOME=~/.abcd.noindex/codex/profiles/<profile> codex login`; the script
  again, which writes the probe log for the installed Codex version; and that
  log built into the installed abcd. The script takes neither the profile nor the
  model name from these keys, so a profile not named `reviewer` is given to it
  with `--profile <name>`.
- **What a hand run's answer is worth** (dcn-2612300709597724). The request's
  material carries the section to fill in: the heading `### Files read` and one
  line for each path the change touches, each once, as `What was read in file
  <path>:`, a moved file under its new path and a deleted one saying
  `(deleted)`. It also offers the line `DECLINED <head>`.
  1. A line counts where it names a path as the request's line does, with or
     without the words ahead of it, and says at least three words of its own
     after the colon, not what the request wrote there or asks with (`what you
     checked or found there`). The section counts when at least one line does.
     Each line of the answer speaks for one line of the section only, the path
     that reaches furthest into the line, and two paths shown alike are two
     lines and need two.
  2. `DECLINED <head>`, on a line of its own, makes the answer a declined
     review, whatever else it holds.
  3. With a section that counts, the answer is judged by the same check as a
     provider's. No wording in it changes that.
  4. Without one, a SHIP never makes a return: the answer is kept as unusable,
     counts for nothing and is not tried again. A well-formed FIX FIRST for this
     head is a return whatever it says, save beside the decline line. No answer
     without the section comes with advice for making a return of it, and `abcd
     land --record-review` refuses a return whose header says that none of the
     paths were spoken of.
  5. The opening is read only for an answer with no section that counts and no
     such FIX FIRST, and only to name it.

  The return's header says how many of the paths the change touches the section
  speaks of (`Files spoken of: 7 of 9`), so that a thin review is seen. abcd
  does not judge what the words in a line say (iss-2612300811395043).
- **A run's bounds.** The wait for the profile and the run, a build's or one
  asked by hand, are each bounded by the review's `roles.<role>.timeout`, or 45 minutes where the
  person set none.
- **The route** is `roles.ruthless-reviewer.runner` and
  `roles.security-reviewer.runner`; a route of any other role to `codex` is
  skipped with a diagnostic naming the key and this file, and `codex` is refused
  as `runner.fallback_host`.
- **The folders** are under `~/.abcd.noindex/codex/`: `profiles/<name>`;
  `launches/<id>.<profile>`, made for one launch and removed after it, one a
  killed abcd left being removed by the next launch on that profile; and
  `locks/<name>.lock` with a file beside it naming the launch that holds it.

### The connected review's key

`oracle.connected_review` (itd-2612241131523235, spc-2612281014127771) gives
one reviewer's place of a build to a model the person connected, which abcd asks
itself. It is read from the person's own file alone, since it says where their
work is sent:

```json
{
  "oracle": {
    "connected_review": {            // MACHINE LAYER ONLY: ~/.abcd.noindex/config.json
      "role": "code",                // "code" (the ruthless review) or "security"
      "place": "first",              // "first" or "second"; left out where the role runs one
      "provider": "work-gemini",     // the name of a block under oracle.api
      "model": "gemini-3.5-flash",   // the model asked, as the provider spells it
      "wait": "10m"                  // optional: how long the answer may take to begin,
                                     //   over 0 and at most 30m
    }
  }
}
```

A repository's value is skipped with a notice naming the person's file, and no
flag or environment variable sets the key. A value in the person's file that
cannot be read, another key among them, refuses the step, naming the file and
the key. A run's start and the plain step of a host-driven run read it, as do
the unattended drive and a drain for a lane that waits on the review.

abcd sends a connected review to a `vertex` block alone. Beside this key the
person's file then holds what lets it go: the block under `oracle.api`, naming a
`key`; the block's name in `oracle.bundled_context_providers`; and a
`weekly_limit_usd` for it under `spending`. The model is one the block's `models`
lists, `oracle.denylist` does not match and abcd's rate table has a current price
for: a model without one is never sent a review, and a start under it is refused.
The weekly figure counts connected reviews alone, in the ledger of one account's
home: other calls on the same key are neither held to it nor counted in it, and
two accounts, or two computers, on one key can each spend up to it. Where the
block is of another kind,
the step says the setting is not yet in use and the host's reviewer takes the
place. What the place's statuses mean and how each moves on is the build
surface's ([`34-build.md`](../04-surfaces/34-build.md)).

A repository can keep its reviews with the host: its own `.abcd/config.json`
setting `oracle.review`, or the role's `roles.<role>.runner`, to `host`, read in
the checkout and at the default branch's commit, gives a connected place back to
the host's reviewer with nothing sent.

### What a provider elsewhere takes of a connected review

`oracle.bundles` holds a connected review sent to a provider elsewhere, a
build's Codex review and a provider's review of a role started by hand
([`38-land.md`](../04-surfaces/38-land.md), which says how it refuses), to a list of parts and a size cap
(spc-2612281014127771 step 6). It does not hold a Codex review started by hand,
with the project folder or without: `runner.codex.repositories` is the one list
that holds that. A `vertex` block counts
as elsewhere wherever it points; a provider on this computer takes every part.
It is read from the person's own file alone, beside the list of providers that
may be sent files, `oracle.bundled_context_providers`:

```json
{
  "oracle": {
    "bundles": {                        // MACHINE LAYER ONLY: ~/.abcd.noindex/config.json
      "cap_bytes": 400000,              // the person's default cap, for every project
      "projects": {
        "<first commit, in full>": {    // one project, by its own first commit
          "cap_bytes": 100000,          // its own cap, over the default
          "kinds": {
            "code_review": ["brief", "diff", "changed_files", "path:docs/**"]
          }
        }
      }
    }
  }
}
```

The two kinds are `code_review` and `security_review`, and the parts `lane`,
`brief`, `report`, `fix_reports`, `resolutions`, `commit_messages`, `diff`,
`changed_files` and `path:<pattern>`. With no list, every part goes. The changed
files travel in the diff and in their own sections, so a list without `diff`, or
without both `changed_files` and a `path:` entry naming a touched file, leaves a
changed file out and holds the review. Any other part left out is named to the
model. A pattern with no shell character names that file or everything below that
folder; in any other, `**` stands for any run of folders and `*`, `?` and
`[...]` never cross a `/`.

A `path:` entry also sends the files of the reviewed commit it names that the
reviewed range does not touch, each screened like the rest, and each headed as
not touched in that range. One that holds a private name or a key keeps the
review with the host, and the reason names it as a file the list adds. One that
cannot go, a file named like one that holds a secret or one that does not fit
among them, is left out and named. At most 500 such files are read for one
review and the rest are counted; where the names left out do not fit beside the
change and the added files that are sent, a count stands in their place; and a
listing of the commit's files too large to read adds none, which the request
says. Room for that count, or for that line, is kept when the changed files are
cut, so a change that leaves none for it is held, and the reason says so.

The project an entry holds for is told from the history of the default branch's
commit the reviewed range stands on, read as stored, never from what the
checkout has out and never from the change under review. The project's own first
commit is the one that commit's first-parent line ends at: where `projects` names
it, that entry holds, whatever else has been merged into the history. Where it
does not, and names another first commit of that history, as a merge of another
project's history brings one in, the review waits with nothing sent, and the
reason names this project's own first commit in full, for an entry of its own.
Where `projects` names none of them, the project is one the file does not list.

The cap in force is the project's, else the person's default, and one of zero or
less is none. Neither raises the limit on one whole request. Files are sent in
part to fit it, and a change that still does not fit holds the review. A value
abcd cannot read (a misspelt part, kind or member, or a member set to `null`),
or first commits that cannot be told where the file names projects, a shallow
checkout's among them, leaves the review waiting with nothing sent. So does a
provider whose block is not found, or a provider configuration that cannot be
read: the list is not read then either. In each of these the diff, the changed
files and the request's instructions are still screened for what keeps the change
with the host. The commit messages are scanned for keys and secrets alone: a
private key in one gives the place to the host under any list, and a private name
or an embargoed advisory in one is not looked for. The lane, its brief, the
reports and the resolutions are not read, so none of them can give the place to
the host. A repository's value is skipped, with a notice where a connected
review is set. The kinds of the
file-reading agents' bundles (`intent_audit`, `intent_consistency`,
`release_changelog`, `reading`) are accepted and not read: abcd builds none of
those bundles. The run's record names the list and cap applied.

### The model classes and their effort

The build loop's review set (itd-2610240922461281, itd-2611101419006280) names
reviewers and a judge by model class, never by model. The four classes are
`research`, `top`, `default` and `small`, strongest first, and two keys under
`models` say what each stands for on this machine. Both are read from
`~/.abcd.noindex/config.json` over the bundled default alone: which model runs
and how hard it works spend the person's budget, so a repository's value is
skipped with one line naming the machine's file.

- `models.classes`: each class a `<provider>/<model>` route. The bundled map is
  one vendor's models; abcd bundles none for a vendor it does not launch in its
  own tests, so the person points the classes at another provider's models.
- `models.effort`: one of `low`, `medium`, `high`, `xhigh` and `max` for every
  class, or an object naming a level per class; a class nothing names runs at
  `high`. The effort follows the class: a reviewer or a judge launched at a
  class through the claude runner is passed it as the harness's effort flag,
  the opencode runner records it as not passed, and a role launched with no
  class keeps the harness's own effort.

The classes were renamed one for one (`top` is now `research`, `middle` is
`top`, `below` is `default`, `smallest` is `small`). A file naming an old class
is refused with that mapping, and a machine class map that sets `top` without
`research` is refused, since `top` once named the strongest class. A worked map
for a second provider, whose block under `oracle.api` lists the models it
serves (the ids are an example; use the ones the provider lists):

```json
{
  "models": {
    "classes": {
      "research": "openrouter/qwen/qwen3-235b-a22b",
      "top": "openrouter/mistralai/devstral-medium",
      "default": "openrouter/qwen/qwen3-coder",
      "small": "openrouter/mistralai/devstral-small"
    },
    "effort": {"research": "xhigh", "small": "low"}
  }
}
```

### The interview key

How a plain-Terminal interview takes a choice from a list
(itd-2610030810370060, spc-2610030911534855) is one key, read through the
layered resolver from the machine's file alone; the namespace's second key,
`interview.redrafts`, is the repository's (below):

```json
{
  "interview": {
    "list": "numbered"                  // MACHINE LAYER ONLY: ~/.abcd.noindex/config.json
                                        //   "arrows" (the bundled default): the arrow-key
                                        //   list, typing to narrow it | "numbered": whole
                                        //   lines, a number or part of a name, the
                                        //   terminal's modes never touched
  }
}
```

- **It is the person's own.** How a list is read is the person's to say, so a
  repository's `.abcd/config.json` that sets `interview.list` is refused naming
  `~/.abcd.noindex/config.json` as where it belongs; the reader claims the `interview`
  namespace, so a misspelt key and a value outside the two are refused naming
  the file, never passed over for the default.
- **A refusal never fails an interview, and never lets a repository choose.**
  The answer loop says the refusal in one line on stderr and goes on: a fault
  a repository's file holds (the key set there, a misspelt key under
  `interview`, a malformed file) is passed over for the machine's own setting,
  read from `~/.abcd.noindex/config.json` alone; a fault in the machine's own file
  gives `numbered`.
- **Two variables choose `numbered` for one session.** `ABCD_ACCESSIBLE`
  non-empty, else `ACCESSIBLE` non-empty, selects it whatever the file says,
  so a screen-reader user who cannot set a file first gets it; when both are
  set, `ABCD_ACCESSIBLE` is the one named. Neither can select `arrows`.
- **Where no keyboard mode is possible, the list is numbered.** `TERM=dumb`
  cannot move its cursor, and a terminal that refuses raw mode cannot take the
  arrow keys; each falls to `numbered` with one line on stderr saying so, and
  the interview goes on.
- **The redraft bound is the repository's own.** `interview.redrafts` is how
  many times in a row an AI-written interview hands a question or a done
  outcome abcd's check refused back to its interviewer to redraft, before it
  shows the question as it stands or ends on the outcome: a whole number from
  0 to 10, 3 by default (`layered.InterviewRedrafts`, iss-2611011402496418).
  It is read from `.abcd/config.json` alone, and a value outside the bounds
  refuses the interview naming the key, the value and the file. Set in
  `~/.abcd.noindex/config.json` it is refused naming `.abcd/config.json`, a
  fault in the machine's own file, so the list falls to `numbered`.

### The question keys

How tall one of abcd's questions may be, how many words an option's label may
run to, and how many sentences its description may say are three keys under
`question` (itd-2610301914350541, spc-2610301950037469), read through the
layered resolver (`layered.QuestionLimits`, `internal/core/layered/question.go`)
over `question.Default`. The repository sets them, and a person's own file may
only set them lower:

```json
{
  "question": {
    "rows": 40,                         // 24 to 60; bundled default 32: the rows one
                                        //   question, or one tab, may take at 80 columns
    "label_words": 5,                   // 4 to 8; bundled default 5: the words to a label
    "description_sentences": 2          // 2 to 4; bundled default 2: the sentences to
                                        //   an option's description
  }
}
```

- **The repository sets a key; the machine file may only tighten it.** The
  limit otherwise in force for a key is `.abcd/config.json`'s value where it
  sets one, else the bundled default. A value in `~/.abcd.noindex/config.json`
  at or below that limit is the limit on that person's checks, since the check
  runs on the machine the question is shown on; one above it is refused naming
  the key, the personal value, the limit in force and the file that set each.
  Neither the plain layering every other key has, where the repository's value
  simply wins, nor `interview.list`'s machine-only shape.
- **Each key has a floor and a ceiling, both included.** `question.rows` 24 to
  60, `question.label_words` 4 to 8, `question.description_sentences` 2 to 4,
  stated once in `internal/core/question/limits.go` (`Bounds`) beside
  `Default`. The floors are drawn so every question the binary composes is
  admitted whole at them, and the ceilings where the protection would stop
  protecting. A value outside them, or one that is not a whole number, is
  refused naming the key, the value, the bounds and the file, in either file,
  and a personal value is judged by the bounds before it is judged against the
  limit in force. The rows default, 32, sits above the floor, 24, the
  standard screen.
- **Nothing else is configurable.** The resolver claims the `question`
  namespace, so any other key under it (`question.options`, `question.columns`,
  `question.tabs`, a misspelt one) is refused naming the key and the file. The
  columns (80) and the host's three measured figures, the header's width and
  grammar, the tabs to a call, the options to a question, the `Now:` and
  `Change later:` prefixes and the decide-later labels stay the binary's.
- **A refused value falls through to nothing.** Nothing is passed over for the
  default: the binary's own interviews (`abcd intent interview`, `abcd reflect
  interview`) and `abcd ahoy install` refuse before their first question, exit
  2, naming the key, the value, the bounds and the file; the question gate in
  `abcd guard hook` refuses every question carrying abcd's header; and
  `abcd guard question` exits 2 with `refused` and no `ready` input, whatever
  the draft. On a stage of a walled launch neither file is read: the check
  holds abcd's question to abcd's defaults there, as that stage's GRILL
  domain states them, so a value in the lane's own file is neither applied
  nor refused.
- **The check reports the values in force.** `abcd guard question` returns
  them as `limits` and the file that set each as `limits_source` (`bundled`,
  `.abcd/config.json` or `~/.abcd.noindex/config.json`), and the GRILL
  domain's layout rule states them in words, naming the file. The pages abcd
  ships state the bundled defaults, since they are written before any
  repository sets a value, and send the question writer to `limits` for the
  values in force, never to either file.
- **A file the resolver cannot read fails open and loud.** A `.abcd/config.json`
  that is a symlink, not a regular file, over the size cap, unparseable or
  holding a key twice, and a `~/.abcd.noindex/config.json` with any of those
  faults or behind a symlinked `~/.abcd.noindex`, writable by group or other,
  or owned by another account, whatever keys it holds, leave abcd's defaults
  in force, and each front door names the file. The guard hook and setup
  write the gate's line, `NOT CHECKED at this repository's question limits`,
  saying the questions are checked at abcd's defaults instead: the hook at
  the head of a deny's reason or a rows note, or on stderr at exit 1 for a
  question the defaults admit, and nothing for another tool's question,
  which it does not check. The written interviews read their routing from
  the same files first, so there a file that cannot be read refuses the
  interview with exit 2, naming it, and nothing is run. `abcd rules` and the
  prompt hook write `abcd rules: GRILL: the question limits were not read`
  on stderr, and `abcd guard question` exits 2 with `unread` naming the
  file. A symlinked `~/.abcd.noindex` holding no `config.json` reads as
  absent, and nothing is said.
- **No verb writes them.** The keys are edited by hand, as `pace.*` and
  `interview.list` are; `abcd ahoy install` asks no question about them.

### The record slug cap

`records.slug_cap` in `.abcd/config.json` is how many characters a record's slug
may run to in this repository: a whole number from 16 to 200, 40 by default
(`internal/core/layered/records.go`).

```jsonc
{
  "records": {
    "slug_cap": 60                      // 16 to 200; bundled default 40
  }
}
```

- **One value, read one way.** `layered.RecordSlugCap` is the only reader. Every
  verb that mints a record filename cuts the slug at it as it writes, so a verb
  cannot write past it: `capture` and `capture promote`, `intent`, `spec` (a
  remainder's and a bundle's included), `decide` and `decide --adr`, and the
  decision a public `ideate` verdict points at. `record-lint`'s `record_slug_cap`
  rule holds every committed record's filename and `slug:` field to the same value,
  and this repository's `commit-msg` hook asks the same of what a commit adds or
  renames, so a hand rename is refused before the commit exists.
- **The repository's alone.** A machine's `~/.abcd.noindex/config.json` sets nothing
  here: the cap bounds names committed for every clone.
- **A nonsense value refuses.** A value out of bounds or not a whole number, or a
  misspelt key under `records`, refuses the mint and the rule, naming the file and
  the bounds, and never falls back to the default.
- **The value in force judges every name.** A longer name written under an earlier,
  wider cap has no standing of its own: lowering the cap makes `record_slug_cap`
  refuse what the tree already holds over it, and `cmd/record-slug-rename` renames
  those to the value in force. Raising it costs nothing.
- **What it does not bound.** An idea's slug in `ideate`, whose verdict record is not
  one of these families, keeps its own limit of 64, and a checklist item's id its own.

### The spot-check keys

The `spotcheck` block sets the spot-check's window and its sample
(`internal/core/spotcheck/config.go`, itd-2610301750162657). A window is
governed by the repository layer alone, as the default branch stores it at the
commit the window starts at: a value only in the working tree, a change landed
inside the window, or a machine's own layer sizes no draw, so every reader of a
cycle checks it by the same values.

```jsonc
{
  "spotcheck": {
    "window_days": 7,                   // 1 to 90; bundled default 7
    "window_changes": 0,                // 10 to 100000; 0 or absent is unset
    "per_group": 10                     // 1 to 100; bundled default 10
  }
}
```

- **The first bound to pass closes the window.** A window spans everything since
  the last cycle and closes as the default branch's first-parent line gives it:
  `window_days` whole days after it began, once a commit was committed after
  that moment, or, when set, at the `window_changes`-th commit, whichever comes
  first on the line. The draw is made at the first landing observed after the
  round that close fixes is published.
- **`per_group` is the most a group draws.** The size halves, rounded up, after
  three closed cycles in a row found nothing, and is whole again after a finding.
- **A block that does not read counts its window by the defaults.** A value out
  of bounds or not a whole number, a misspelt key under `spotcheck`, or a
  `.abcd/config.json` that does not parse, at the commit a window starts at,
  counts that window by the bundled defaults: every observation's note says so,
  naming the file and the key, the window is still drawn, and its cycle records
  `"defaults": true`, so every reader verifies it by the same values. A
  corrected block takes effect from the next window, which starts at a later
  commit.

### The status line's table

The `statusline` block in `.abcd/config.json`, and in the machine's
`~/.abcd.noindex/config.json`, layers over the table the status line draws its
row from (`internal/core/statusline/table.go`, spc-2611281205023617). The
bundled table, `internal/core/statusline/defaults/table.json`, holds the
row's order and its separator, which no layer may change, and, under
`elements`, for each element and each of the three views (`pt`, the product thinker's; `tf_human`,
the facilitator's working by hand; `tf_auto`, the facilitator's under `auto`)
whether it shows (`visible`), its words (`words`), the detail stages it
carries (`stages`) and the rank the fit sheds it at (`drop`). Beside the
elements sit `detail_order` and `thresholds`. The bundled table is checked
when the binary starts, its text by the same check a layer's passes.

```jsonc
{
  "statusline": {
    "elements": {
      "merging": {"visible": true},              // every view
      "context": {"words": {"label": "cx"}},     // one word slot
      "pr":      {"tf_auto": {"drop": 30}},      // one view's field
      "model":   {"stages": ["fast"]}            // a subset of the element's own stages
    },
    "detail_order": ["lines_changed", "fast", "seven_day_reset", "lane_list",
                     "pace", "effort", "five_hour_reset", "projection", "token_total"],
    "thresholds": {
      "reviews_count": 5,                        // 1 to 1000
      "reviews_age_hours": 24,                   // 1 to 10000
      "key_budget_pct": 80,                      // 1 to 100
      "context_pct": 80,                         // 1 to 100
      "usage_pct": 90,                           // 1 to 100
      "margin": 6,                               // 0 to 200
      "label_cut": 24                            // 5 to 200
    }
  }
}
```

The figures above are the bundled ones. A layer names only what it changes.

- **What the row reads today.** Every field loads and is checked, and the row
  draws from `visible`, the word slots, the model's stages and `label_cut`, the
  width the checkout's label is cut in the middle to. The drop ranks,
  `detail_order` and the other thresholds are read and held to their ranges
  now, and take effect as the later steps of spc-2611281205023617 build the fit,
  the gauges, the review count and the spend.
- **Field by field.** An entry's `visible`, `words`, `stages` and `drop` at its
  top apply to every view, and the same field under `pt`, `tf_human` or
  `tf_auto` wins the top for that view. Each word slot (`label`, `figure`,
  `fast`, `failed`, as the element carries them) is its own field. The
  repository's value wins the machine's, and a field neither layer sets keeps
  its bundled value.
- **Off wins from either layer.** A `visible: false` from either file hides the
  element, whatever the other says. Only a `true` with no `false` shows an
  element the bundled table hides in every view: `session`, `repo`, `branch`,
  `merging` (the `facilitator:` element), `five_hour`, `seven_day`, `intents`
  and `issues`. The person's own switch for the element in
  `~/.abcd.noindex/statusline.json` must be on too. The chip (`presence`) is
  the exception: it always shows, and a `visible` on its entry in either file
  is accepted and changes nothing.
- **The stages an element carries.** `model` carries `fast` and `effort`;
  `usage` carries `seven_day_reset`, `pace`, `five_hour_reset` and
  `projection`; `builds` carries `lane_list`; `session` carries
  `lines_changed` and `token_total`. An element's `stages` names a subset of
  its own, and `detail_order` names every stage once.
- **Some parts are never shed.** The chip (`presence`), `reviews`, `waiting`,
  `prompts` and `decisions` take no drop rank. Every other rank is a whole
  number from 1 to 1000, lower shed first, ties in the bundled order, so moving
  one entry moves it alone.
- **The person's settings stay theirs.** The chip's colours (`presence`),
  `text_mode`, `theme`, `links` and `previous_command` live in
  `statusline.json` alone. Either `config.json` naming one directly under
  `statusline` or inside an element's entry is refused by name; the chip's own
  entry, `elements.presence`, is an element like the others and is not refused.
  A layer naming the order, the separator or the schema version is refused as
  an unknown key.
- **A structural refusal leaves out that file.** An unknown key, a value of the
  wrong type, content after the value, a word slot or a stage the element does
  not carry, a `detail_order` that does not name every stage once, a drop rank
  outside 1 to 1000 or on a part that is never shed, a threshold outside its
  range, the namespace miscased or dotted, or a file that does not read, leaves
  that file's whole `statusline` block out, with one note on stderr naming the
  file. The other layer still applies, and the row always renders.
- **A text refusal leaves out that field.** A `words` or `stages` string, or a
  `detail_order` entry, carries a C0 or C1 control,
  ESC, BEL or DEL, a line or paragraph separator, a bidirectional control or a
  zero-width rune, or a character the terminal mask would change, or runs past
  40 runes, is refused alone. The note names the file and the key, never the
  bytes, and that field renders its bundled value, not a lower layer's; the
  layer's other fields still apply. The joiner and variation selector inside
  the figures the bundled table declares (`👤`, `🛠️`, `⚖️`, `👷`) pass.
- **Read with no git question.** Both files are read from the working tree, the
  repository's as it stands, so a refresh asks git nothing for them. A home
  that the layered readers refuse as the machine's layer (one inside a git
  working tree, say) is not read, and a note says so.

### Staged config keys

No shipped code reads any of the keys below. None appears in any repository's
config today, and writing one has no effect. They are the axes the design commits
to as the seams and the sync namespace land:

- **`ai_transparency.level`**: a second axis, independent of visibility, deciding
  what is captured at all rather than what is committed. Described below.
- **`spec.backend`, `run.backend`, `history.backend`**: the selectors for three
  seams. The native spec store and the native history store both ship; what does
  not ship is anything that would choose between backends.
- **`disembark.maxAgentTokens`**: a per-agent context budget, over which an input
  would stream and summarise.
- **`memory.harvest`**: vendor memory harvest as an opt-in read-only source.
- **`reviews.capture`** and the **`dev_sync.*`** per-source enable flags: the
  sync machinery of § 2, staged in full.
- **`intent.auto_link` / `intent.auto_ship`**: staged as keys only. The behaviour
  ships unconditionally: `abcd intent plan` mints the spec and writes both sides of
  the link, and the spec-close hook moves the intent. Neither is switchable, so
  neither key is read.
- **`capture.default_severity`**: today the severity rides on the invocation.

Two axes are absent from both lists on purpose. There is no `embark.scan` key,
because there is no `embark scan` sub-verb for it to switch. There is no
`adapters` registry block, because the wired-adapter registry it indexed has no
home: no registry package exists and no code refers to one.

**Owed-review draining (staged)** is receipt gating in the `run` seam
([adr-27](../../decisions/adrs/0027-autonomous-run-pluggable-seam.md)). No `run`
seam ships, so nothing drains today. When it does, owed intent audits drain at
the seam's iteration boundary: each iteration gates on a receipt and applies the
safety guard, report-not-block, whichever adapter provides the loop. There is
deliberately no autodrain config knob — receipt gating is part of the seam
contract, inherited by every adapter loop rather than re-implemented per loop.

**Audit-loop mode and budget (staged: itd-50)** are elected **per intent**, in the
intent's own frontmatter rather than in `config.json`, so the choice is portable
with the intent and one intent can loop while another stays record-only. No intent
carries these keys today and no validator reads them. The shape:
`audit_mode` is `record-only` by default, meaning a failed criterion is recorded
and nothing re-opens; `loop-to-acceptance` re-opens the linked work and iterates
until the criterion is met or `audit_budget` (default 3) bounds it. Budget
validation is **fail-closed**: a malformed, zero, or negative budget on a looping
intent never starts the loop and never silently coerces to the default. The
review-queue entry snapshots the effective mode and budget at enqueue time, so a
mid-loop edit cannot change an in-flight loop. The loop terminal and the gate
belong in a drainer layer that does not exist.

Schema versioning and cross-version migration are **staged**: a configuration
record carries a `schema_version` stamp (1, and 2 for `config/reading-presets.json`),
and migrators are added if a later intent
changes the shape (itd-9). The stamp is a convention rather than a
held rule, and the tree is not uniform — of the seventeen committed JSON records
at the top of `.abcd/` and under `.abcd/config/` and `.abcd/relay/`, eleven
carry it (`config.json` in its `meta` block), and six do not, the record-lint
and docs-lint configuration among them. Nothing refuses an unstamped record, so
a migration that arrives before the stamps do has no version to read on those
six.

## The history store

The history store is a **user-scope** artefact, shared across every abcd-managed
repo on the machine, living at `~/.abcd.noindex/history/`. ahoy bootstraps it once, on the
first install on a fresh machine. It holds a registry keyed on each repo's
root-commit SHA, and one identity file per repo under that key.

The root commit is the only immutable identity a repo has: it survives a rename, a
remote move, and a change of forge handle. Everything else the registry records —
the repo's name, its remote URL, its path on this machine — is a mutable label
ahoy refreshes on every run rather than treating as write-once. A repo entry also
carries its lifecycle status and, where a repo was re-founded, the cross-references
to and from the entry it supersedes.

Re-founding a repository (a clean-history rebuild) produces a *new* root SHA. ahoy
registers the new entry, marks the old one superseded, and leaves the old corpus
in place under its own key for lifeboat review. Each repo also has a per-root
`meta.json` in the history store, written once by ahoy, naming its root commit,
name and remote and pointing at its transcript corpus (`corpus.transcripts`); the
lineage lives in the registry entry's `supersedes` and `superseded_by`.

This registry is the **sole user-scope registry**. abcd manages one repository per
tree, so there is no workspace-to-repo grouping to register and no second registry
file.

### The transcript corpus

The transcript corpus is a **sibling** user-scope store rather than a sub-tree of
the registry, at `~/.abcd.noindex/transcripts/<root-sha>/`, holding redacted records and a
staging area for raw transcripts awaiting redaction
([adr-2609091248201071](../../decisions/adrs/2609091248201071-the-transcript-corpus-is-a-sibling-store.md),
spelled under the renamed home by
[adr-2610031751066232](../../decisions/adrs/2610031751066232-the-transcript-store-is-spelled-under.md)).
Every machine-scoped store keyed on the root commit takes the full object name
as its `<root-sha>`: Forty hex digits under SHA-1, sixty-four under SHA-256, the
form `gitutil.RootCommit` returns and `gitutil.IsFullSHA` admits as a path
segment. An abbreviated key is a different directory, and no verb reads it.
One package owns its layout: `internal/core/history` declares both the user-scope
default and the opt-in per-repo location, and every resolver goes through it. The
rule is a convention with nothing behind it, and it already has one exception —
the cold-reading assembler repeats the per-repo path as a literal in its
exclusion rows rather than reading the constant, so moving that store would leave
the exclusion pointing at the old place.

It is **self-creating**: the store bootstraps on first use, so no install step
stands between a wired hook and a stored transcript (iss-95). Every level is
created individually and re-verified as a real directory on every resolve, so the
store never creates or writes through a symlink.

A repo may **pull its transcripts in**, by declaring the checkout in the caller's
own home — one absolute path per line in `~/.abcd.noindex/local-transcript-roots`, the
same home-scoped, abcd-owned, line-oriented idiom as the other declarations, and
honoured only when the file is a regular file this uid owns that no one else can
write. A declared checkout keeps its store in the gitignored per-worktree local
tier. A corpus left at an earlier path is moved into the store on first resolve,
reported, and tombstoned where it was.

## The voyage store

`voyage/` is **operations** — the verb, what we did — as distinct from the
lifeboat, which is the **artefact**, the noun that gets carried. It is user-scope
and keyed on the source repo's root-commit SHA exactly as the history store is, and
it is **never committed**
([adr-35](../../decisions/adrs/0035-lifeboat-as-coverage-experiment.md),
superseding adr-4's in-tree home). What ships is an append-only manifest log of
every disembark run; nothing else is written anywhere under the store, and an
embark side recording what a write did is **staged**.

Two properties follow from keeping it out of the tree, and both are load-bearing:

- **`disembark` never writes to the source repository.** It reads the source and
  writes the lifeboat to an operator-chosen destination, and the operations log
  lands at the operator level. Mining a dead or archived project must not require
  installing abcd into a repo we only want to read.
- **Voyage records absolute source paths, so it must not be committed anywhere.**
  abcd's own privacy rule flags a home path in a committed file, so an in-tree
  voyage namespace would have made abcd fail its own audit. Keeping it at the
  operator level dissolves the collision rather than exempting it, which is why no
  gitignore rule for voyage appears in § 1: there is nothing in-tree to ignore.

Because the lifeboat lands out of tree, `embark` reads it from wherever disembark
wrote it. The destination is protected by a **safety gate** rather than an
overwrite-with-backup model: abcd refuses unless the destination is absent, an
empty directory, or one carrying a provenance file abcd itself wrote. See
[`../04-surfaces/03-embark.md`](../04-surfaces/03-embark.md).

## The lab store

The lab store holds the evidence of labs: throwaway worlds pinned at one commit
of a repository, run to answer one question
([`../04-surfaces/31-lab.md`](../04-surfaces/31-lab.md), itd-2609212137128014).
It is user-scope and keyed on the repository's root-commit SHA exactly as the
transcript store is, and it is **never committed**:

```
~/.abcd.noindex/lab/
  <root-sha>/
    index.jsonl               one registry line per lab: id, pin, question
    <lab-id>/                 one lab home: the intention, the snapshot, the lab's
                              own HOME and binaries, probe records, findings,
                              corrections, the preflight and sweep artefacts,
                              the harvest
```

A lab id is `lab-<yymmddHHMMSS>-<pin7>`, the UTC mint time and the pin's first
seven digits, and the exclusive creation of its home is what keeps two ids
apart. Three properties are load-bearing:

- **Evidence stays at the operator level, knowledge moves by ceremony.** A lab
  touches private-tier material and must outlive any checkout it cites, so its
  evidence never enters a repository; what a lab learns enters one only through
  capture or a record that cites the lab, and the local ephemeral tier holds
  pointers at most.
- **It creates itself through one seam, never through a symlink**, on the
  transcript store's discipline, private to the account, and every write inside a
  lab home goes through a containment root opened on that home.
- **Labs that predate the keyed layout are left alone.** Hand-run labs sit at the
  top of the store with their own index; the verb neither reads nor writes them.

## The worktree store

**The verbs ship (itd-2609091014076309).** `abcd ahoy worktree add <name>` makes a
worktree in this repository's lane, `abcd ahoy worktree list` lists the lane
(`--all` every lane on the machine), and `abcd ahoy worktree prune` reclaims
the merged, clean ones its own `--dry-run` listed within the last 30 minutes,
archiving their notes first; with no such dry run on record it refuses
(`dry-run/required`) and removes nothing. The build loop writes here
too: each lane's worktree is created at `<root-sha>/<run>-<lane>/` in this store
(`implement/loop`, through the store's own `internal/core/ahoy/worktree`). What follows is the layout, at the location
[adr-2610031751065746](../../decisions/adrs/2610031751065746-the-worktree-store-lives-under-the.md)
sets, on the rule
[adr-2609091248200336](../../decisions/adrs/2609091248200336-a-tool-never-creates-directories-in-user.md)
records and that record carries forward unchanged: a tool never creates directories in user-owned project space, so a
session's or an agent's worktree is machine-scoped rather than a sibling of the
checkout. It is user-scope and keyed on the repository's root-commit SHA,
exactly as the history, transcript and voyage stores are, and never committed:

```
~/.abcd.noindex/worktrees/
  <root-sha>/
    <name>/                   one git worktree of that repository, on its own branch
```

Three properties are load-bearing:

- **Git is the registry.** `git worktree list --porcelain` already names every
  worktree wherever it sits, so the store keeps no index of its own. `list` reads
  git's answer and says which entries are in the lane, which are outside it, and
  whether each is clean and merged. The worktree's own `.git` file, not a mutable
  path label, says which checkout a lane belongs to.
- **It creates itself through one seam, never through a symlink**, on the
  transcript store's discipline: each level made individually and re-verified as a
  real directory.
- **Reclaim is explicit and provable.** `prune` removes a worktree only when its
  tree is clean and its branch is merged into the default branch, or is a quiet
  unmerged one the person names with `--yes`, and only when its own dry run of
  the same call listed that worktree, as it stands, within the last 30 minutes
  (a worktree changed since is kept and named); it names everything
  it declined and why, and never deletes a directory git does not recognise as a
  worktree of the repository.

Worktrees already sitting beside a checkout are outside the store by definition:
listed as such, never moved, and retired by the user's own `git worktree remove`.

**No git starts in a lane a fenced launch holds** (itd-2610161621364075,
spc-2610161751056096 step 5). While a launch runs in a fence, its worktree's
`.git` file names a git directory of the launch's own under
`~/.abcd.noindex/fence/`, which the agent can write: git started there from
outside the fence would take a program from a configuration the agent wrote. So
`internal/gitutil` reads the `.git` file that governs the folder it is asked
about, and every one above it, before it starts git, and where one names a
launch's git directory under the fence folder it starts nothing and answers
`ErrLaneHeld`. A launch's is the one whose folder there is named by a root
commit's full object name: the launches' temporary folders and the folders of
checks lie beside those, and a repository a test makes in one is nobody's lane.
A `.git` file it cannot read may name a launch's too, and is `ErrGitFileUnread`.
git is started in the folder the look resolved, never by a link that may have
been turned since; a folder turned into a link after the look is still followed. From a held lane no program is admitted to run, because the
trees it must lie outside are named in the launch's git directory. abcd
inside the fence goes on: `ABCD_FENCE_GIT_DIR` names the launch's git directory,
and only where the `.git` file names that same one. Each caller says the lane is
in a fenced launch and takes the branch from the main checkout's own record of
its worktrees. A place that starts git without the package takes the same look
or is listed with the reason it never runs in a held lane; a test reads the
source and fails on one the list does not name. Nothing makes such a launch yet:
the fence and the `.git` file that names it are later steps of that spec, so
until they land no lane is held.

**One primitive owns the store and its notes archive.** One package under `ahoy`
derives the lane from the root commit, makes every level of
`~/.abcd.noindex/worktrees/<root-sha>/` and of the notes archive
`~/.abcd.noindex/notes/<root-sha>/` one at a time as a real directory that is the
caller's alone, and adds, lists and removes worktrees through git. The build
loop's lanes are made through it, so a worktree enters the store one way. The
one exception is abcd's embargo store, a detached worktree that `core/embargo`
makes at `<root-sha>/embargo/`; the store lists it as a sibling and never judges,
archives or removes it. Before
`prune` removes a worktree it copies the worktree's git-ignored
`.abcd/.work.local/` into `~/.abcd.noindex/notes/<root-sha>/<UTC timestamp>-<name>/`
beside a manifest, each file redacted on write by the transcript store's pass.
abcd's own re-derivable output in the tier, the binary a source checkout's
`scripts/abcd.sh` builds and the generated-set cache, is left out. The tier is
redacted whole before anything is written, so a file the pass cannot vouch for
fails the archive with nothing written, and a failed archive keeps the worktree.
The original tier goes with the worktree when `git worktree remove`
deletes it; when git refuses the removal, the worktree and its tier stay and the
archive entry already written stays beside them. Nothing reclaims the archive.

**The Go build cache is kept under a size limit.** Go trims only entries unused
for five days, and every store worktree adds entries, so a machine running many of
them fills its disk until the load gate stands everything still. An age does not
bound it: a cache of 324 GB in 951,386 entries, all used within five days, would
have given up 87 GB to a two-day age. So the trim works to a limit,
`load.go_cache_limit_gib`, 100 GiB by default, read from the machine layer alone: it
deletes the oldest entries until the rest fit, and an entry the limit does not need
gone stays however old (`internal/core/ahoy/worktree/cachetrim.go`). Every entry used
in the last 3 hours stays whatever the limit, allowing the hour Go may leave an
entry's time unrefreshed; when those alone exceed it they stay and the answer says
so, since a running build needs them. It reports the size found, the size left, the
entries removed and the bytes freed; a dry run reports the same and deletes nothing.
A limit it cannot read or use deletes nothing, and so does a key under `load` that
nothing reads, which may be this one misspelt, since a guessed size could remove
what the person's own value would have kept.

Since these are another tool's files, the trim acts only on the directory `go env
GOCACHE` reports, and only when that is a real directory the caller owns, has a Go
build cache's shape and is not the home directory or above it, the guards the load
gate holds to before it offers a trim. The owner, the directory and the shape are
read from the directory as opened, which must be the one the path named. Otherwise
one line says why it was skipped. Inside it, it touches only regular files named
`<hex>-a` or `<hex>-d` in a subdirectory named by two hex digits, and follows no
symbolic link. It unlinks each file and removes no directory, so a build running
beside it that looks up an entry already gone finds a miss and rebuilds. The walk
takes minutes and Go refreshes an entry's time when a build uses it, so each entry
is read again just before it is unlinked, and one used since the walk stays; a
build that looks one up in the instant between that read and the unlink can still
fail to open it, a window one system call wide, and a rerun rebuilds it. It is judged by the cache's size and never by
free space, since a local snapshot can hold what it deleted.

Four things run it. `prune` runs it when it removes at least one worktree, and a
trim that fails never fails the prune; the one-at-a-time removal the sweep uses does
not trim. `ahoy worktree trim-cache` runs it on demand. And the build loop asks for
it whenever its worktree stage makes a lane, for a build and a drain alike, since a
lane is what fills the cache and a drive that runs for weeks makes them throughout,
where prune may not run for days. The walk takes minutes on a large cache, so a
lane's start claims it under a marker in the abcd home that holds it to once an hour
across the account, and starts the verb detached, in its own session and holding
nothing of the caller's; the lane does not wait. A detached run has no terminal, so
it saves its answer in the marker, and the next lane to claim says on stderr what it
could not do: a skip, an entry it could not remove, a cache still over its limit, or
a run that never finished. Nothing it meets stops the lane. And the load gate: a
waiter about to refuse at its disk floor, where the low volume holds the Go build
cache, runs the paced trim once, inline, under the same once-an-hour marker, says
on stderr what it freed and reads the disk again, starting none with less than
five minutes of its `--timeout` left (`internal/core/implement/load_disk_trim.go`).

**Invariant: the store deletes only what passes its proof of belonging.** A
directory leaves the lane only when git lists it as a worktree of this
repository, its real path lies inside this repository's lane, and its own common
directory is this checkout's; anything else is reported and left in place, and no
removal is forced. It is the reclaim half of
[adr-2609091248200336](../../decisions/adrs/2609091248200336-a-tool-never-creates-directories-in-user.md):
a tool that must not create in the user's space must not delete there either.
The invariants register,
[`02-constraints/03-invariants.md`](../02-constraints/03-invariants.md), carries
it with the prune tests that hold it.

## The check directory

`make preflight` runs its two test stages through `cmd/check-tests`
(`internal/testreuse`). The lines whose results are to be reused run from one
directory per repository and account: `~/.abcd.noindex/tests/<root-sha>/`, keyed on
the root commit like the worktree store and outside every working tree. A fresh
worktree defeats Go's test cache three ways: its paths change the test binary, its
checkout gives every file a new time, and a file a test opens is hashed under its
absolute path. So those lines run with `-trimpath` from the directory's `tree/`,
which holds the commit's files, with no `.git`, each with a time derived from its
content: 2001-01-01T00:00:00Z plus bits of the SHA-256 of the file, reduced to twenty
years of whole seconds and to the nanoseconds of that second. Go keys an opened file
on its size and time, so a file's time moves when its content does and is the same
in every worktree. A directory's time derives from the names in it the same way.
A result one worktree's check passed is replayed in any other.

A sync reads every file of the tree back and keeps one only when its bytes hash to
the commit's blob and its mode and time are right, about a second for a tree of
eleven thousand files, and it writes only what differs: a commit that changes one
file writes one file, and the thousands of file events of a whole tree happen once,
when the directory is made. Every write goes through an `os.Root` on the tree, and a
commit two of whose paths one file system would take for one, or with a path under a
file or a link, is refused. A file is finished under a temporary name and renamed
into place with its time already set, what a test or a crash left is removed, and a
directory's time is set last, so the next sync repairs whatever a killed check left.
Beside `tree/` it keeps only `lock` and `holder`, and removes anything else; a link
in the tree's own place is refused and removed. The stage reads the tree back again
after its lines have run, and fails if a tracked file changed.

Each account has its own directory under its own home, and a check refuses one it
does not own, that another account can write, or that is a symlink. One check at a
time holds the lock, for its reused lines and no longer: its always-rerun lines run
in the worktree outside it. So under `load.preflights` above one, a second run's
reused lines wait for the first's, and each run's always-rerun lines run side by side
as they would without a lock. A waiter gives up after four hours or when cancelled,
exiting 3 having run nothing. A stage that waited takes its `-p` and `-timeout` again,
since the recipe read them before the wait, and a race stage goes back through the
race gate, holding nothing, since another may have started meanwhile.

**What is reused.** Go's cache sees the test binary, the cacheable flags, and the
files and environment variables a test reads, at the value the go command itself
was given, so a reused line runs with `PWD` set to the tree, no `OLDPWD`, and
`GOWORK=off`, and nothing in its key names the worktree. Its results run under one
fixed `-timeout`, since the cache key holds it and a stage's own budget takes two
values with the load. A race build is another binary, so the race stage reuses race
results only and the unit stage's serve it nothing. A stage reports `reused N of M`
and names each package that ran and why; its record under the local tier's
`preflight-reuse/` names the commit, the tree and how it ran, and
`scripts/preflight-receipt.sh` mints a full receipt only from both stages' passing
records for that exact tree, and copies the counts and the mode (`tests reuse`, `cut`,
`fallback` or `mixed`) into the receipt. A stage over a working tree's edits records
no tree and mints nothing. A file a test leaves in the tree moves its directory's
time, so a test that walks the tree does not replay; the stage names the file.

**What it took.** Beside its `reused N of M` line a stage says how long it spent
checking, apart from what it waited for the check directory's lock and the race
gate (iss-2611190439574731). `make preflight` names one clock per run under the
local tier's `preflight-clock/`, by the run's start in Unix seconds: the load
gate's wait is noted there as the stages' make starts, the race gate's around
it, and each test stage notes its own times. After the receipt line the run's
last lines give one time per stage, `preflight: stage unit: 3m12s`, the lint
gates, scans, eval lanes, build and vet together as `stage gates`, then
`preflight: checked in 41m07s (waited 6m12s: load gate 10s, race gate 6m02s)`:
the whole run's time less every wait, then the total waited and where, one field
per kind of wait (`load gate`, `race gate`, `check lock` for the check
directory's lock), a kind with no wait left out, or `(waited 0s)` when the run
waited for nothing. Each time is whole seconds in a form Go's
`time.ParseDuration` reads, so a note set against a baseline can parse it. A
receipt the run mints records the same times on its last lines, `time checked`,
`time race` (a full run only) and `time waited`, read back from those printed
lines, so `abcd land`'s copy of it keeps the landing's time; a mint with no
clock named writes none, and a receipt without them passes the pre-push gate as
before. The times ride on a receipt the gates already earned and never decide
whether one is minted.

**What is not.** The cache sees nothing a subprocess reads, a binary a test builds,
the clock or the network. What reruns on every check is what is declared or found:

- `.abcd/work/always-rerun-tests.txt` names a package or a test, with why, and is
  read from origin's default branch at check time, never from the working tree. A
  line lands like any other change and takes effect once on the default branch. A
  list that is missing, does not read, or names a package or test the tree does not
  hold turns all reuse off, and the stage says that merging the default branch clears
  it on a branch behind it.
- The classifier reads every test's source on every check, following what it names
  through the package's test files and the module's test-helper packages, and reruns
  a test it finds running a program through go, make or a shell, reaching the
  repository from a package whose import closure can start a subprocess, reading the
  network with no local server, or comparing the clock with a fixed date. So a test
  nobody declared reruns anyway, and the report names it undeclared. A test file or
  helper that does not parse reruns the package that holds or imports it. A rerun test
  runs in the worktree with `-count=1`, where git can answer; the rest of its package
  is reused under a `-skip` of it.
- The check directory holds no `.git`, and `GIT_CEILING_DIRECTORIES` stops git
  walking above it.

The hosted run is the backstop: every hosted test step, the eval lanes' included,
passes `-count=1`. The unit and race tests run on every merge-queue entry, on the
result that lands, and in each release cut's gates; a pull request runs the eval
lanes and no unit or race test. The two Linux jobs that run the race tests on an
entry then hold each package's time to a committed reference,
`.github/race-times.txt`: a package both more than three times and more than 300
seconds slower than its line, once the runner's speed is divided out (the loop
job's one package is compared as measured), or on one
side alone, fails the job, and so the entry. The reference follows no run, so a
change that means to slow a package raises its line in its own diff, with its
reason. A person or a session does not re-arm an entry that leaves the queue on
such a finding, or over a reference or log the comparison cannot read: it is
repaired. The build loop and drain still arm it again, at most three times at
one head, as itd-2611141610201875 says (dcn-2612281846047411). A working tree
that differs from HEAD runs in the worktree reusing
nothing, since its edits are what to test, and so does a directory refused or a list
unread. `make preflight PREFLIGHT_FRESH=1` reuses nothing, for a person who wants that:
the full rule whatever the change, a records-only one included, with `tests cut` on
the receipt. No cut requires it: no test the hosted release run runs itself reuses
an earlier result.

## The dogfood store

In abcd's own source checkout the installed release guards the session, so a
hazard rule that has landed on the default branch since the last release is not
enforced there until the next release ships. A checkout the person opts in to
**dogfooding** runs a build of the latest reviewed default branch in its hooks
instead (iss-2610070547057816). The opt-in is one line per checkout in
`~/.abcd.noindex/dogfood-roots`: the checkout's absolute path, a tab, the
`https://` or ssh URL (`ssh://…` or scp-like `user@host:path`) of the remote its
reviewed branch lives on, and optionally a tab and that branch (`main` when left
out); `#` starts a comment. For abcd's own checkout the line is:

```
mkdir -p ~/.abcd.noindex && printf '%s\t%s\t%s\n' '/path/to/abcd' 'https://github.com/intentdriven/abcd.git' main >> ~/.abcd.noindex/dogfood-roots
```

The list is read through `fsutil.HomeDeclarationEntry`, the form of the reader
`trusted-roots`, `local-transcript-roots` and `filter-roots` share
(`fsutil.HomeDeclarationNames`) that returns the fields after the path, and
holds the same shape: honoured only as a regular file this uid owns that no one
else can write, within 64 KiB, reached through no symlinked folder. A list
failing any of that is IGNORED in every checkout, with one stderr line naming
the check it failed. A line that names a checkout but no remote builds nothing,
and its stderr line gives the shape a line takes.

**Which remotes can vouch for the tip.** The builder records whatever the
declared remote answers, so the remote must be one the agent cannot move, such
as a protected branch on a forge. A filesystem path (absolute, relative or
`~`) and a `file://` URL name a repository this account can write, and an agent
running as the account moves its branch to the agent's own commit with one
`git -C <mirror> fetch <checkout> +HEAD:refs/heads/main`; `git://` and
`http://` are plaintext, so anyone on the network path can answer with the tip
they choose. An ssh or https remote whose host is this machine by name
(`localhost` or a name under it, the machine's own host name, a loopback or
unspecified address, or an IPv4 shorthand such as `127.1` or `0` that the
resolver reads as one) is one the agent can move as well, over the filesystem or
over ssh. An ssh alias that resolves here is the same, but abcd cannot tell it
from a forge, so it accepts it, and declaring one is the person's residual. A
bracketed scp-like host (`[host]:path`) is not a shape the builder reads, and a
host or user name holding characters a host or user name never holds is not
passed to ssh, whose own config may expand it into a command. A line declaring
any of these but the alias, or another transport (a remote
helper's `<transport>::<address>` included), is REFUSED: nothing is built, the
installed release runs, and one stderr line names the line's checkout and
remote and why. git's own rule tells a path from an ssh remote: a remote with
no `:`, or with a `/` before its first `:`, is a local path. Nothing recognises abcd's
source by itself: a repository carrying abcd's module path and `cmd/abcd` is
built and run only when the person listed it, because recognising it would hand
a repository posing as abcd a way to have its own code run by the hooks.

**What a listed path covers.** The session's working tree is covered when it is
listed itself, or when the main working tree of its repository is listed and
that main working tree records the session's tree among its own worktrees
(`git worktree list`, read in the listed checkout and compared by file
identity). So listing the main checkout covers the worktrees under
`~/.abcd.noindex/worktrees/<root-sha>/` that concurrent sessions work in, each
built from the remote the main checkout's line declares. The record is read
from the listed checkout, never from the session's tree: a directory whose
`.git` file merely points into a listed repository's worktree records is
refused out loud, and an unlisted repository is never covered by a listed one.

**What is built.** The tip of the declared branch as the declared remote
reports it, never the checkout's HEAD, a local branch, its working tree, or
anything the checkout's own refs or config say about the remote. Those are what
an agent in the checkout can rewrite with ordinary git commands
(`git fetch . +evil:refs/remotes/origin/main`, `git remote set-head`,
`remote.origin.fetch`, `git update-ref`, `git remote set-url`), so none of them
chooses the build. The background builder, `hook dogfood-build`, asks the
remote with `git ls-remote -- <url> refs/heads/<branch>`: under the isolated
git environment, in a store directory with discovery stopped above it so no
repository's config applies, with `GIT_TERMINAL_PROMPT=0` and every askpass
blanked so it never asks for credentials, with its transports held to `https`
and `ssh` (`GIT_ALLOW_PROTOCOL`, which no flag widens), within 60 seconds,
reading the listing line by line to its end with each line held to 64 KiB, and
taking the one line that names exactly `refs/heads/<branch>`; a listing with
none, or with more than one, records no tip. It records the answer,
under the build lock, in `verified-tip-<hash>.json` (the commit, URL, branch,
the moment of the check, and the remote-tracking ref's commit at that moment),
one per declared remote and branch since two clones of one repository share a
store, at 0600 and judged as the binary is. A store another user can write is
refused out loud and nothing is built into it. It builds that commit only once the checkout
holds it; a tip the checkout has not fetched is recorded with a note saying to
run `git fetch`, and nothing is built. A check that fails records no tip.

A hook never touches the network. It names a ready build only for the recorded
tip, and only when the record was made for the URL and branch the line declares
now. The checkout's `refs/remotes/origin/<branch>` serves only as a prompt: when
it is not the commit it was at the last check, or when the record is older than
30 minutes, the hook keeps running the recorded tip's build (or the installed
release) and starts one more check in the background. So moving a local ref
costs at most one `git ls-remote`, which returns the reviewed tip; it cannot
select the agent's commit, nor an older build the store still keeps. No agent
commit, and no ref or remote an agent moves, changes the guard that judges that
agent's next command. One function in `internal/core/dogfood`, `Build`, is the
only caller of the network, and `Resolve`, the hook's half, reads the record.

```
~/.abcd.noindex/dogfood/
  <root-sha>/
    verified-tip-<hash>.json  the last check of one declared remote and branch
    <commit>/abcd             the build of that commit
    <commit>.log              its export and build output
    <commit>.failed           present after a failed build
    .build.lock               held for the whole of one check and build
```

A build is a clean export of the commit (`git archive` into a fresh directory
under the store, the repository's content filters blanked) built by
`go build -trimpath ./cmd/abcd` on the toolchain the commit's `go.mod` declares,
moved into place by one rename. Before it is built, the commit and every tree
under it are read with replacement objects off (`GIT_NO_REPLACE_OBJECTS`, so a
`git replace` in the checkout stands nothing in for the reviewed commit) and
each is re-hashed against its object name, because git checks a subtree's hash
neither in `git archive` nor in `git ls-tree`, and a loose object written over one would otherwise put
other files in the build. The export is then checked blob by blob against that
verified tree, because `git archive` honours repository-local attributes
(`.git/info/attributes`) that anyone who can commit in the checkout can write:
an `export-ignore` that drops a file of the reviewed commit, or an attribute
that rewrites one, fails the build rather than build something else. The store
keeps the three most recent builds of a repository, and every build a
verified-tip record still names, so a prune never takes the build a hook runs.

**A hook never waits for a build, and a build that fails never leaves it weaker
than the release.** Each
hook shim resolves the installed binary as before; when the list exists it asks
that binary, through `hook dogfood-binary`, for a finished build of the recorded
tip, and runs it in the installed binary's place. When a check is due the
installed binary starts `hook dogfood-build` in the background, under the
store's lock, so two hooks firing at once start one, and the installed release
runs until the build is ready. A line with no remote, a remote that cannot be
read, a tip the checkout does not hold, a build that is running, failed or
missing, and a list or record that is refused all leave the installed release
running, each said on stderr; a failed build is retried after 30 minutes or
when the remote-tracking ref moves, and `hook dogfood-build` checks and retries
at once. A dogfood guard that answers exit 1, which is a warn or "NOT CHECKED",
hands the same command to the installed release, whose deny stands. One ended
by a signal holds the command (exit 2), with a line saying the guard was
stopped before it finished; one that fails to run any other way hands the
command to the installed release, with a line saying so. Every other
event takes only a build's exit 0 as its answer: none of those verbs exits 2 on
purpose, and a Go crash does, which the host would read as a block. Any other
exit, a death by a signal included, is said on stderr and the installed release runs the same
event from the same input, so a verb the build began before it died runs again
whole. A sub-agent's start takes exit 1 as a build's answer too: that verb fails
at exit 1 on purpose, within its own bound and with the failure counted, and a
second run does not fit the manifest's timeout and would count the one start
twice. A build too old to carry the verb exits 1 as well, so such a start is not
told, with the build's line on stderr. A build that answers is the reviewed tip's answer, so a defect the
reviewed branch carries is one these hooks carry too. A machine with no list
pays one file test per hook.

**What the rung does not defend is the account.** The declaration and the store
are protected by being this uid's alone, so anything running as this account
can still edit `~/.abcd.noindex/dogfood-roots` or replace a file in the store.
The builder and the hooks inherit the account's whole environment, which stays
the account's: the go toolchain, its module cache and `GOENV`, `PATH`, git's own
variables (`GIT_EXEC_PATH`, `GIT_SSL_CAINFO`) and the certificate and proxy
settings it reads, and the `~/.ssh` an ssh remote is reached through, among the
rest. The declared remote is only
as good as its branch protection: the rung refuses the remotes this account or
the network path can move, and the person declares one the agent cannot push
to. The checkout's refs, remotes, replacement objects and object store no
longer choose the build.

## The checklist store

The checklist store holds one working copy's checklist
([`../04-surfaces/40-checklist.md`](../04-surfaces/40-checklist.md),
itd-2610170638184486). It lives in the working copy's local tier, so each
worktree keeps its own, and it is **never committed**:

```
.abcd/.work.local/
  checklist.live.json        the list, written only by the checklist verbs
  checklist.last-good.json   the same checked bytes, kept as the fallback
  checklist.json/            a folder that keeps an earlier abcd off the list
  checklist.lock             held across each read-change-write cycle
  checklist.dropped-heads.json
                             the tip each dropped item's branch had at the drop,
                             or when it was added to the dropped item
  checklist.events.jsonl     one line per compaction, appended by the hook
  checklist.untold.json      the files kept beside the list that nobody has
                             been told of yet
  checklist.taken-*.json     what a move took from checklist.json, while the
                             list does not hold all of it
```

`checklist.live.json` is one JSON document under the schema `abcd/checklist/v1`:
`schema`, `updated_at` (RFC 3339), `updated_by` (the last writer's session id,
or the name the away record gives it where the host exports none) and `items`. An item carries `id` (a short slug, stable once minted), `title` (one
line of at most 200 characters), `state` (`working`, `waiting`, `done` or
`dropped`), and optionally `waits_on`, `next_look` (RFC 3339), `promise`
(`trigger` and `act`), `owner_refs` (the branches, pull requests and
reservations the item is about) and `credential`, which has three fields and
no more: `kind` and `scope`, each from a closed list, and `expiry`, a time or
`none` (brief invariant 24). The decode is strict: a repeated key, a second
document or a field the schema does not name refuses the file. Each line of
`checklist.events.jsonl` is one JSON object under `abcd/checklist-events/v1`:
`schema`, `at`, `event` (`compact`) and `trigger` (`manual`, `auto` or
`other`).

Five properties are load-bearing:

- **Earlier releases are kept off the list.** A release from before the move
  saves twice, onto `checklist.json` and then, if that worked, onto the last
  good copy, each time by renaming a new file into place. It did so even after
  failing to make sense of the list already there (iss-2612241040232726). So
  the list is now `checklist.live.json`, and a directory sits at
  `checklist.json`. The operating system will not rename a file onto a
  directory: such a release errors at its first step, leaves the copy alone,
  and can still show what the copy holds
  ([the old name](../04-surfaces/40-checklist.md#the-old-name)).
- **The reader is the enforcement.** A file written past the verbs reaches the
  reader unchecked, so the reader takes only a file a checked write in this
  working copy could have made, validates and scans it, and answers every entry
  the files that pass hold, the last good copy ranking last, then nothing; it
  writes none of these files, so a read never promotes a file to last good,
  though to ask the volume about two spellings of a name it may make a file in
  the local tier and remove it.
- **Every write is checked whole and lands atomically.** A write validates and
  scans every field before any byte reaches the disk, writes the file 0600
  through an atomic replace, and writes the same bytes as the last good copy; a
  temporary file a killed writer left is never read. The crash lab's kill
  loop (spc-2610230805429429 step 7) shows it holds when the writer is killed:
  of 1,000 kills at random points, 280 inside a refused secret-bearing write,
  each left the list whole, no older than the last finished write, with no
  byte of the refused write anywhere in the tier. Whether it holds across a power cut
  is not yet shown: the two power cuts are owed in spc-2611251849050328.
- **A hook reads within its deadline.** These reads run under the hook's own
  deadline. At a session start: finding the checkout, the checklist read's
  tracked check and the secret scanner's identity probe, a probe the deadline
  cut short leaving the scanner unavailable rather than blind to the person's
  identity. At a stop: those, the session's copy, the session's identity and
  holder, the default branch, the last-fetch stamp, the landing-receipt read,
  this copy's key and the reservations' view as last fetched. The hooks' other
  reads, among them the guard's reservations' view in its delete check, are
  not yet bound (iss-2611100548341325); the away session's state, read after the
  deadline may be spent, runs under a two-second bound of its own. At a
  session start, a deadline spent before or during the read leaves the list
  out, said on the error stream. At a stop, a reading of owned work the
  deadline cut short lets the stop through with that reading's own incomplete
  message and reads no list; only a deadline spent at the list's own read
  writes a line on the error stream. Either way no note is left, and a list
  git did not answer for in time is never read as one that names nothing.
- **The hooks' unbound git calls are counted.** A test in
  `internal/surface/cli/hook_git_audit_test.go` walks the calls from the
  binary's entry and each hook verb's handlers, for darwin and for linux each
  on its own, and counts the calls it reaches in the forms it matches: a
  plain `exec.Command`, `os.StartProcess` or `syscall.Exec`, `ForkExec` or
  `StartProcess`; an `exec.Cmd` literal, declaration or `new(exec.Cmd)`; a
  gitutil or localtier function or method that has a Context form, or a call
  of one of theirs that reaches one; and any `context.Background` or `TODO`
  passed to a context parameter of an abcd function or method (a variadic
  one included, and one called as a method expression, after its receiver),
  whether or not it reaches git, directly, wrapped by `WithCancel`, `WithValue` or
  `WithoutCancel`, as a cobra command's `Context`, returned by an abcd
  function, or held in a variable or a struct field set from one, in any
  package. A static walk cannot follow every route a value takes, and these
  are not matched: such a context passed through a function-typed variable
  or field, a positional struct literal, a map, slice or channel, one of
  several results, an interface method's or a function literal's result;
  a method expression on an instantiated generic type; alias types; an
  `exec.Cmd` held as a struct field or a slice or map element; a Run or RunE
  set by assignment on a verb that is not a hook (a hook verb's is refused);
  a handler that calls on through a struct field; a call the standard
  library or a dependency makes back into abcd through an interface (String,
  MarshalJSON, the Error, Is, As and Unwrap callbacks, and an abcd type
  implementing a dependency's interface whose method takes a context); and
  reflection. The hook scripts are read for the binary called as `"$g"`,
  `"$x"` or `"$r/abcd"`, and a call by another spelling is not seen. The test
  compares the counts with
  `internal/surface/cli/testdata/hook-git-baseline.txt`: a reached call
  missing from the file, or made more often than it lists, fails the test,
  and so does an entry made less often or no longer reached, until the file
  is lowered to match (dcn-2611100854404911). A line added to the file by hand
  is caught only by review of its diff. While the file lists any call, some
  hook git calls still run with no deadline.

`checklist.dropped-heads.json` is one JSON document under the schema
`abcd/checklist-dropped-heads/v1`: `schema` and `items`, which maps a dropped
item's `id` to its branch names, each to the full object name of one commit:
where the branch pointed at the drop, or, for a branch that joined a dropped
item afterwards, at the moment it joined. A write keeps the entries it finds,
save in the two cases below, so one can outlast the item's time as dropped, and
it is heeded only where its item has the state dropped and lists the entry's
branch. The two cases: a commit read under a new spelling of the branch takes
the old entry's place, and an id that a join of list files gives to another
piece of work loses the entries recorded under it, after the file is copied
beside. It is decoded, validated
and scanned as the list is. It is a file of its own because a release that
does not know a key refuses the whole list (iss-2612241552008275); a list that
still holds `dropped_heads` in an item is read, and the next write, or the
session start that moves the list, takes them here.

## The two `.abcd/` scopes

abcd keeps **one namespace pattern instantiated at two scopes**, under two names:
`~/.abcd.noindex/` in the person's home directory and `.abcd/` in a repository. abcd lives in
one repository ([adr-28](../../decisions/adrs/0028-single-repo-curated-release.md)):
its design record is repo-scoped and in-tree, and the user scope holds only state
that is genuinely machine-wide. `/abcd:ahoy` classifies the folder it runs in and
acts on the scope that applies.

**User scope, `~/.abcd.noindex/`** — one per machine, machine-local shared state only: the
history registry in `history/`, the transcript corpus in
`transcripts/<root-sha>/`, the voyage operations namespace in
`voyage/<root-sha>/`, the lab store in `lab/<root-sha>/<lab-id>/`, the worktree
store in `worktrees/<root-sha>/<name>/` (`ahoy worktree add`, `list` and `prune`,
and the build loop's lanes) and its notes archive (`notes/<root-sha>/`, which `ahoy
worktree prune` writes before it removes a worktree, and into which `abcd sweep
--apply` saves a dirty worktree's salvage), the run state an autonomous run's
sessions share in `runs/<root-sha>/`
([`../04-surfaces/27-implement.md`](../04-surfaces/27-implement.md)), the inbox
of reports managed repositories file back to abcd in `inbox/`
([`../04-surfaces/29-report.md`](../04-surfaces/29-report.md)), the setup
answers that change the machine in `interviews/` (one record per install run
that asked them), the copies of the harness's settings file and of the shell
startup file in `backups/` (taken before abcd changes either, the newest 10 of
each kept), the machine layer of the layered configuration in `config.json`
(its readers are every key read through the layered reader,
`internal/core/layered`: the provider adapter's `oracle` keys, the reviewer
route's `oracle.review`, the filing-time match's `match`, the
`land` switches, the `consistency` keys, the implement loop's `pace`,
`reservation.fork_origin`, `facilitator.mode`, `review.reviewers`, `review.judge`,
the `question` keys, the role routes under `roles` and `worktrees.quiet_days`, each
read with the repo-scope `.abcd/config.json` above it, except `land`, whose layers
are ANDed, `facilitator.mode`, where the repository's committed value decides and
the machine layer, the person's global setting, decides only where the
repository commits none, and `question`,
where the machine's file may only lower a limit; others read both layers on
rules of their own: `drain.bundle_max`, which the machine's file sets and a
repository's may only lower, `reservation.max_live`, which the repository's
file at origin's default branch sets and the machine's may only lower,
`ledger.retention_days` and `ledger.retention_count`, the machine's figures, a
repository's standing only where it is longer, `sweep.automatic`, where `false`
from either layer holds, and the `statusline` table, the machine's file and
then the repository's working-tree file, `visible: false` from either layer
hiding an element; the
provider blocks, `oracle.rp`, `oracle.connected_review` and `oracle.bundles` (a
repository's skipped with a notice), `oracle.bundled_context_providers`, the whole
`runner` namespace (`runner.fallback_host`, every `runner.<name>`,
`runner.local_servers` and `runner.sandbox`),
`interview.list`, `matrix.spend_cap` (a repository's figure refused),
`matrix.cost_per_copy` (a repository's ignored and named),
`review.max_reviewers`, `models.classes` and `models.effort` (a repository's skipped with a warning),
`reservation.github_username`, `load.preflights` (how many preflights the first
gate admits at once, each a whole run, one race stage able to run beside
them: 1 to 4, 1 by default, never read from a repository, and read past, with
a stderr note, when the file cannot be read for it, so a file that holds other
settings never stops the load gate), `load.race_runs` (how many race runs of
one account the race gate admits at once: 1 to 2, 1 by default, never read
from a repository, read past at 1 when the file cannot be read for it, and a
value out of range refusing the wait), `load.narrow_runs` (how many narrow test runs
the load gate admits at once beside them: 1 to 32, by default half the online cores
divided by 2, never read from a repository, with no environment variable, read past when the
file cannot be read for it, and a value out of range refusing a narrow run's wait) and `load.memory_floor_macos` and
`load.memory_floor_linux` (the default floors applied, with a note, on stderr at a
gate and on stdout at the load check, when the file cannot be read for them, and a value outside its set refusing the wait,
since the gate does not guess a floor) and `load.go_cache_limit_gib` (the size the
Go build cache's trim works to: 1 to 1048576 GiB, 100 by default, never read from a
repository, and a file it cannot read or a value out of range deleting nothing, with
the reason in the trim's answer) are honoured from the machine layer alone,
and only from a home outside every git working tree but the account's own
(`layered.MachineRoots`, the rule `RootsFor` applies): under a home inside
one the machine layer reads as absent, so no holder is named from it and no
machine figure lowers the reservation cap, which is the repository's
`reservation.max_live` at origin's default branch, else ten, and one stderr
line from `abcd reserve` and `abcd peers` says why; the load gate refuses such
a home outright, before it creates anything under it, since a hold kept there
would queue apart from the machine's. `protect.off` is honoured from the machine
layer too, but under the home the account database names and never under `HOME`
(`writewall.AccountHome`), so a drive's stage home and a `HOME` pointed elsewhere
neither hide the person's setting nor stand in for it; a file it cannot read, a
key under `protect` that nothing reads or a value that is not true or false
leaves the protection on, with a note. The only
writer of `config.json` is `ahoy connect` (the provider block, its uses' routes
and its limits), and every other config read
resolves the repo-scope `.abcd/config.json` alone), the machine layer of the
model-tier routing table in `oracle-routing.json` (read beneath the
repository's `.abcd/config/oracle-routing.json`, and written owner-only on the
install's answered consent), the status line's settings in `statusline.json`
(written on the status-line offer's consent), the bootstrap's
`cache-attestation` (the release whose published manifest the cached binary
matched, without which install never promotes the cache to the owned PATH
copy) and `release-mark` (the newest release this machine has installed or
verified, raised by the bootstrap and recorded by `abcd update`), `release-held`
(the latest release `abcd update` or its check found held for its plugin
catalogue, written and removed by those two alone and read by the notice that
says a copy is behind, iss-2612230109231012), the load check's three limits in
`load-limits` (`stray-minutes`, `extreme-load` and `wait-load`; read-only and
never created, itd-2609231434459890), the external
credentials adapters resolve by name through the credential store, whose abcd
home is `credentials.json` and whose index is `credential-homes.json` (each
refused unless it is a regular file this uid owns at mode 0600 that names each
credential once, a repeated key or a case twin included; the walkthrough adds
one name at a time and never replaces a stored value, holding the file's lock
across the read and the write as the provider block's write holds
`config.json`'s, so concurrent setups lose nothing), the
machine's rule conventions in `rules.json` (the user layer of the rules loader,
read-only and never created, itd-117 — see
[the rules layers](#the-rules-layers--bundled-user-repo) below), the machine
layer of the memory notes in `memory.json` (the person's own notes, which agents
write through `abcd memory add` and `abcd memory remove` takes out at the
person's request; read through the rules user layer's guard, a regular file this
account owns that no one else can write, within 256 KiB, and never created by a
read; each note is tied to the repository it was written in unless it was added
with `--everywhere`; [the prompt router](#the-prompt-routers-output) recalls them
beside the repository's `.abcd/memory.json`, whose notes a person commits in a
reviewed change and the verb never writes, as one set in which a project note
shadows a personal note with the same id), curated cross-project memory pages
under `memory/` (the prompt router's recall reads them, read only), and the `sources/` corpus
`/abcd:library` reads and writes (abcd never creates that one unasked: only its
explicit init does, and every other corpus verb and the page say so and stop
when it is absent). It keeps abcd's own working records there too: the builds
of the reviewed default branch in `dogfood/<root-sha>/` ([the dogfood
store](#the-dogfood-store)), the private idea verdicts in `ideas/<root-sha>/`,
the away mode's record in `away/<root-sha>/`
([`../04-surfaces/26-mode.md`](../04-surfaces/26-mode.md#the-away-mode)) and
the sentinel its stop check looks for in `away-sentinels/<root-sha>`, the
one-shot allows `abcd guard allow --once` writes in `guard-allow/<root-sha>/`,
each repository's answer to the offer after an update and the newest release
whose news was shown in `after-update/`
([`../04-surfaces/21-update.md`](../04-surfaces/21-update.md#an-update-says-so-once)),
one marker per running host session in `occupancy/`, the session-name register
in `sessions/names.json`
([`../04-surfaces/08-abcd.md`](../04-surfaces/08-abcd.md#what-ships-today)), the
rules loader's per-session ledgers and the sub-agents' facts ([what a starting
sub-agent is told](#what-a-starting-sub-agent-is-told)) in `rules-state/`, the dashboard's run file,
seen devices and lock in `dashboard/`
([`../04-surfaces/36-dashboard.md`](../04-surfaces/36-dashboard.md#starting-stopping-reading-the-state)), this account's holder id in `holder-id`, the load gate's three
holds in `load-wait.json`, `load-wait-race.json` and `load-wait-narrow.json` (taken under
`.load-wait.lock`), the narrow waits' carried budgets in
`load-wait-narrow-carry.json`, its memory admission in `load-memory-admit.json`
(under `load-memory-admit.lock`), when the Go build cache's trim last ran and
what it answered in `go-cache-trim.json` (under `go-cache-trim.lock`), the
empty directory a lane's detached trim runs from in `go-cache-trim.d/`, the
markers of the preflights' test stages queued or running in `whole-runs/`, the
check directory those stages run from in `tests/<root-sha>/` ([the check
directory](#the-check-directory)), each landing's kept receipt in
`landing-reports/<root-sha>/<head>`, which `abcd land` writes once its gate
passes ([`../04-surfaces/38-land.md`](../04-surfaces/38-land.md)), the drive's per-preflight checkouts in
`preflight-checkouts/`, a walled stage's home in `stage-homes/`, the scheduled
verdicts in `scheduled-runs/<root-sha>/`, the run stop in `stop.json` where no
shared folder holds it, the person's own account of each stop set and lifted in
`stop-log.jsonl`, the findings list a session's stop and a landing are held to
in `findings/<root-sha>/`, the launch ledger every repository's launches share
in `agents/`, the matrix runs' clones in `matrix/<root-sha>/` and their
launched copies' briefs and receipts in `matrix-handoff/<root-sha>/`, the
checkouts a driver has worked in, listed in `run-checkouts`, a drive's stop on a run whose
state changed or could not be read in `drive-stops/`, the drain's hand-back
notes in `handbacks/<root-sha>/`, the spot-check's high-water mark in
`spotcheck/<root-sha>/<origin>/`, the status line's kept reading of `facilitator.mode`
in `facilitator-mode/`, the fact sheets of how each change was reviewed in
`review-sheets/<root-sha>/<sheet>/` (one folder a sheet, one file a round,
disposition set or event, kept 180 days from a sheet's last write, never
committed or published; `internal/core/reviewsheet`, itd-2612181318193433), the load gate's limits an agent moved the safer way at run time in `run/limits.json` (`abcd implement load limit`; each value stamped with its `set_at` and lapsing a day later), the harness's synced skills a walled profile moved
aside in `profile-moved/`, the separate logins in `profiles/`, whose first directory `abcd start` makes and the person logs in,
the copies of abcd an open session's hooks run in `session-bin/`, the copies of the conventions text it reads in `session-conventions/`,
the folder this account shares with another in `shared-folder.json`, the context
fill the status line leaves in `fill/`, the record of the line install added to a shell startup
file in `shell-path.json`, the installed-tools record in `tools.json`, the
tool registrations in `needs.json`, the
person's commit identity in `identity/<root-sha>.json` for one repository and
`identity.json` everywhere else, the copies of abcd a drive runs from in
`run/drive-bin/` and one record a running drive in `run/drives/`, the ledger of
the money a build's connected review books in `spend/`, a release a gate downloads
where the computer lacks the pinned one in `gate-tools/<tool>/<version>/`, the
folders of fenced launches in `fence/` (no command makes such a launch yet),
the Codex reviewer's profiles, launch folders and slots in `codex/` ([the Codex
reviewer's keys](#the-codex-reviewers-keys)), and
the receipts of dry runs of verbs that act on no checkout in `dry-runs/`. It
also holds the owned PATH entry (`path-entry`) and the
caller-controlled declarations: the trusted configuration roots
(`trusted-roots`), the checkouts whose transcripts are pulled in
(`local-transcript-roots`), the checkouts whose content filters
are switched back on (`filter-roots`), the checkouts whose hooks run a build of
the reviewed default branch (`dogfood-roots`), and the holder ids of the
person's other machines and accounts (`holder-ids`).
And it keeps itself out of a git repository in the home folder:
a `.gitignore` holding `*`, laid once beside a `gitignore-laid` marker, so a
person who deletes the ignore file is never overruled (`internal/core/homeignore`).
**Never the design record.** The same inventory is drawn as a tree
in [`../04-surfaces/01-ahoy.md`](../04-surfaces/01-ahoy.md#what-abcd-manages--repos-and-abcdnoindex);
the two are one list and must agree.

**The user scope's name keeps it out of desktop search, and its old name
stops abcd.** The `.noindex` suffix is what the macOS indexer honours at scan
time, for the folder and everything beneath it, so a worktree, a run log or a
transcript created there sets off no indexing burst (itd-2610030720038073). abcd
changes only its own folder's name and never the computer's search settings
([adr-2610030720195401](../../decisions/adrs/2610030720195401-abcd-keeps-its-own-folders-out-of.md)),
and on Linux the suffix is inert. One leaf package, `internal/abcdhome`, spells
the name, and `TestOnlyTheHomeResolverNamesTheHome` holds every other Go
package to it. The folder's earlier name, `~/.abcd`, is read by
`abcdhome.Check` alone, with `Lstat`, and never by a reader, so no reader falls
back to it. While any entry stands there, a folder, a file or a link, every
command, every hook and the status line write nothing and say the stop, each in
its own form: the line names the rename, `mv ~/.abcd ~/.abcd.noindex`, and the
repair that reconnects the store's moved worktrees, found by their `.git`
file at any depth, its walk stopping at every `.git` so it never enters a
worktree or a clone placed in the store,
`find ~/.abcd.noindex/worktrees -type d -exec test -e {}/.git \; -prune -exec test -f {}/.git \; -exec git -C {} worktree repair \;`,
and says that each `repair: gitdir incorrect` line the repair prints is a link
it fixed (`abcd ahoy` then names, read-only, any store worktree its repository
still does not link back to, as the `store.worktree_unlinked` gap with that
worktree's own repair);
with both folders standing it names both and moves neither. `cli.Run` checks
before any command executes, the plugin hooks' shell wrapper and
`hooks/bootstrap.sh` check before they provision or read anything, and the shell
guard refuses every command but the exact rename while the old folder stands;
with no plugin-root binary, the state a plugin update leaves, the `PreToolUse`
wrapper blocks every command, the rename included, so the rename is the
person's, in a plain terminal (spc-2610031309233367).
abcd never moves the folder itself, and a managed project's block keeps naming
the old paths until setup runs in that project again.

**`~/.abcd.noindex` ignores itself, once (itd-2610140858048004, adr-2610140859394097).**
A home folder that is a git repository would stage everything the user scope
holds. So the CLI front door, before every command and again after it (the status
line excepted, which writes nothing at all), makes sure an existing `~/.abcd.noindex` carries `.gitignore` holding `*`, owner-only,
with a marker `gitignore-laid` beside it (`internal/core/homeignore`). It never
creates the folder, never overwrites a file, never writes through a link, and
reads or runs nothing of any repository. While the marker stands it writes
nothing, so a deleted `.gitignore` is the person's deliberate opt-in and stays
deleted. A symlinked `~/.abcd.noindex` reads as absent and is never laid. A
failed lay says so once per command on stderr (never under `--json` or in a
hook call, where a machine reads stderr) and never fails the command; the
old home's stop lays nothing. The lay is the front door's, not any verb's, so
a verb whose sentence says it writes nothing may still be the command that
lays the file in a home that lacks it. **Invariant:** the credential store's abcd home
stays refused inside any git working tree, the account's own included, whatever
`.gitignore` says.

**A symlinked `~/.abcd.noindex` hosts nothing abcd trusts.** Every file in the
user scope that abcd reads as the caller's own word, through the owner and
permission guard (a regular file this uid owns that no one else can write) —
`rules.json`, `memory.json`, the pages under `memory/`, `trusted-roots`,
`local-transcript-roots`, `filter-roots`, `dogfood-roots`, `holder-ids`,
`holder-id`, `path-entry`, `cache-attestation`, `release-mark`, `release-held`,
`config.json`,
`oracle-routing.json`, `statusline.json`, `load-limits`, `credentials.json`,
`credential-homes.json`, `tools.json`, `identity.json`,
`identity/<root-sha>.json`, the files of `away/<root-sha>/`, the one-shot allows
in `guard-allow/<root-sha>/`, the markers in `occupancy/`,
`sessions/names.json`, the ledgers and the sub-agents' facts in `rules-state/`, `dashboard/run.json`,
`dashboard/seen.json`, and the check records and builds in
`dogfood/<root-sha>/` — is refused when `~/.abcd.noindex`, or a directory
below it on the way to the file, is a symlink: the rule the rules loader states
for `rules.json`, applied by one rule (`fsutil.HomeScopeLink`'s), held by
`fsutil.ReadHomeDeclaration` and its `Denying` and `In` forms over a folder
opened by `fsutil.OpenHomeScope`, `EnsureHomeScope`, `OpenHomeDeclarationScope`
or `EnsureHomeDeclarationScope`, and for the dogfood store by `fsutil.OpenHomeScope`
with `fsutil.CallersAlone`, so it cannot drift per file.
The rule holds against a race as well as a layout: a reader or
writer opens `~/.abcd.noindex` and each level below it relative to the descriptor of the
level above (`fsutil.OpenHomeScope`, or `fsutil.EnsureHomeScope` to create the
missing levels), confirms each descriptor is the real directory its judgement
saw, and reaches the file only through that descriptor, so a process swapping
`~/.abcd.noindex` for a link between the check and the use is refused rather than
followed (iss-2609281310017733). The file's own guards are judged on that
descriptor too: the credential store's mode 0600 is judged on the fstat of the
file that is opened (`fsutil.ReadHomeDeclarationDenying`), never on its path,
so a store swapped for a group-readable file after any check is refused. A symlinked `~/.abcd.noindex` holding no such file reads as absent and
costs nothing. A file that is there behind the link is refused the way its reader
refuses any file that is not the caller's word: the rules load fails; the
machine memory layer is refused, so its notes are not recalled; the memory
pages are named as refused and set aside; a declaration is ignored with a note, except `holder-ids`, which refuses
the act that needed it (the paragraph under the tree in
[`../04-surfaces/01-ahoy.md`](../04-surfaces/01-ahoy.md#what-abcd-manages--repos-and-abcdnoindex)
says how); the path entry, the cache attestation, the release mark and the
installed-tools record vouch for nothing; the credential store, the holder id,
the identity record, the away store and the dashboard's files are refused
loudly, naming the file (save `abcd mode back`, which names a refused away
record on a line of its own and replaces it with a closed record, printing
nothing from it); a read of the machine configuration or routing table
fails naming the file, save the keys above that are read past with a note; the
session-name register leaves the session unnamed with a note at its start,
and its name as it is with a note at a prompt; the status-line settings and
the load limits take their defaults with a note; and a dogfood
check record (named in an `IGNORED` note when it is not this account's alone)
or build, a one-shot allow, an occupancy marker and a
rules-loader ledger are passed over as if absent, so the installed release
runs, the line stays refused, the marker is not counted and the domains are
injected again. These writes into those files — the
credential and the provider block `ahoy connect` adds, the
path entry, the routing table and the status-line setting `ahoy install` writes,
and the path entry and cache attestation `hooks/bootstrap.sh` writes — refuse
the link rather than writing through it, naming it and the repair: replace the
link with a real directory. The path entry's removal on uninstall goes through
the same descriptor, so it removes nothing behind the link. A credential
setup refuses a symlinked `~/.abcd.noindex` in every home, the keychain and external
homes included, before it creates anything: the index, the value and both
locks are reached through the one walk that created and judged `~/.abcd.noindex`,
with the index's lock taken there and the abcd home's lock nested inside it.
An external home's pointer at a file under a symlinked directory (a
`~/.config` linked into a dotfiles repository) is refused the same way,
naming the link, and the file is read through the descriptor walk. The hook shims refuse a `path-entry` behind the link
too, before they read it. The home directory itself may be a link; only
`~/.abcd.noindex` and what lies under it are judged. The stores are not declarations:
`transcripts/`, `voyage/`, `lab/`, `inbox/` and `runs/` refuse a symlinked
level through their own create-then-prove seam (`fsutil.EnsureRealDir`), and the
`sources/` corpus is the caller's to place. The `history/` registry applies
both: it is neither read nor written behind a symlinked `~/.abcd.noindex` or
`~/.abcd.noindex/history`, and it is created, locked, read and written through
`fsutil.EnsureHomeScope`'s descriptor (iss-2609281129171021). `ahoy install` skips the registration with a note naming
the link and the repair, and the detector reports it as a diagnostic rather
than a gap install would try and fail to close.

**Repo scope, in-tree `.abcd/`** — this repository's record and working files: the
three-tier layout below, the config file with its `meta` block, the rules
overrides, the repository's layer of the hazard registry in `guard.json`, the
per-surface machine records under `config/`, the live session relay's files
under `relay/` (its deploy blueprint, the relays the repository trusts and the
sign-in app record `github-app.json`, written by `abcd session blueprint` and
`abcd session setup`), the lint and site
configuration records, the identity and positioning registry, the citation
baseline, the native spec store, and the project's memory notes in
`memory.json` (the layer the prompt router recalls above the machine's
`~/.abcd.noindex/memory.json`, written by a person in a reviewed change, never by
`abcd memory`). A `memory/` namespace is written where memory is curated. **The home for project work.** There is no in-tree
lifeboat directory: the lifeboat is out-of-tree output at an operator-chosen
destination. Two namespaces are not part of it either: `logbook/`, a retired name,
and `rp/`, staged with RepoPrompt workspace portability (itd-7); the RepoPrompt
reviewer adapter that ships writes nothing in-tree.

**The repo-scope three-tier working layout** (matching
[`../02-constraints/01-platform.md`](../02-constraints/01-platform.md)):

| Tier | Path | Committed? | Holds |
|---|---|---|---|
| **record** | `.abcd/development/` | committed — in every repository checkout, never in the released binaries | the durable design record: brief, roadmap, intents, ADRs, research |
| **shared work** | `.abcd/work/` | committed | current orientation, the decisions (one file each), the external-contribution runbook, the issue ledger, the reviews charter, the branch-ruleset mirror, the tests preflight always reruns (`always-rerun-tests.txt`), the docs review's flagged edits (`brief-review-flags.json`) and the publish surface (`publish-surface.txt`) |
| **local ephemeral** | `.abcd/.work.local/` | gitignored | machine-local scratch: handover notes, scratch, logs, intent-audit receipts, the per-machine banlist layer, and `permission-prompts.jsonl`, the record of every approval prompt for a shell command the `PermissionRequest` hook sees ([`../04-surfaces/17-guard.md`](../04-surfaces/17-guard.md#shapes-the-host-cannot-read)). Per-worktree, so it never merge-conflicts |

**The record is repo-scoped and in-tree.** No workspace layer holds it and there is
no workspace registry: abcd is one repository, so the record lives in that
repository's tree, and there is no dev-to-public mirror. The user scope survives
only for state that cannot live in any one repo's tree. The repo keeps its config
and rules files in-tree too, so the hooks and the marker-block installer read them
from the repo directory deterministically.

**The vendor harness directory is not abcd's.** abcd writes nothing into it beyond
the plugin install itself; everything else routes to the scope-appropriate
`.abcd/`. The one interaction the design gives abcd with it is read-only: the
staged memory harvest of § 2 would read from it as a source.

## The rules layers — bundled, user, repo

The rules loader composes three layers, each overriding the one before it per
field: the domains bundled in the binary, then the user scope's
`~/.abcd.noindex/rules.json`, then the resolved repo root's `.abcd/rules.json`. Both
files take one schema — `schema_version`, the `disabled` kill switch, and a
`domains` map whose entries override a bundled domain's `state`, `recall`,
`aliases` or `rules` or declare a custom domain outright. A field one layer sets
replaces the field below it wholesale; a field it leaves out is inherited. So
the bundled domains are the floor, the machine's house conventions refine them
once for every repo abcd manages there, and a repo that genuinely differs still
overrides locally (itd-117, spc-23).

| Layer | File | What it is for |
|---|---|---|
| **bundled** | none — embedded in the binary | abcd's own opinions, the same on every machine |
| **user** | `~/.abcd.noindex/rules.json` | the delta between those opinions and one machine's house style: a definition-of-done wording, an attribution example, a custom domain wanted across that person's own projects |
| **repo** | `<repo>/.abcd/rules.json` | what one repository needs that differs from both |

**Suppression is sticky downward.** A repo's `dormant` state beats a user layer
declaring the domain active, because the repo is applied last. The kill switch is
sticky in both directions — either file's `"disabled": true` silences the set —
so a user-scope kill switch silences every repo on the machine and no repo file
re-enables it. That is the fail-safe direction: a kill switch a lower layer
could override is not a kill switch.

**Absence costs nothing.** A machine with no `~/.abcd.noindex/rules.json` loads exactly
the set it would without the layer, and abcd never creates the file or its
directory: it is hand-edited, and `abcd rules` is its read-only render. A `HOME`
or `~/.abcd.noindex` this account cannot search reads as absent too, as it does for the
other home-scoped declarations, so a sandboxed or foreign `HOME` never warns on
every prompt about a file nobody can see; a `rules.json` that is there and
cannot be read is refused.

**The user file is read as the caller's word.** It injects text into every
session on the machine, so it is read through the same guard as the home-scoped
declarations: a regular file — never a symlink, FIFO or device — of at most
256 KiB, owned by this account and writable by no one else, with `~/.abcd.noindex`
itself refused as a symlink once a `rules.json` sits behind it. A
dotfiles-symlinked `~/.abcd.noindex` can therefore never host a `rules.json`: the file
is refused behind a symlinked `~/.abcd.noindex`, and only a symlinked `~/.abcd.noindex` with no
`rules.json` in it is spared, so that a machine whose `~/.abcd.noindex` lives in a
dotfiles checkout keeps injecting exactly what it did. The repo layer's `.abcd`
has no such exemption and is refused as a symlink unconditionally. A file failing
any of those, or failing to parse or validate, fails the whole load: the hook
injects nothing and names the file on stderr, and `abcd rules` exits non-zero.
It never degrades to a partial set built from the layers that did load
([`../../principles/loud-staging.md`](../../principles/loud-staging.md)). A
domain left with no rules after all three layers is skipped with a note naming
the file that last named it, the same treatment a repo file's ruleless domain
gets.

**Provenance names the layer.** Each domain carries the layer that last named
it: `## NAME (user override)` or `## NAME (repo override)` in the injected block,
in `abcd rules` and in the hook's diagnostic, and `"source": "user"`, `"repo"`
or `"bundled"` in `abcd rules --json`. A disabled set names every file whose kill
switch is set.

**An override's words render as text.** Each rule an override domain carries is
rendered inside a tilde fence under its bullet, one tilde longer than the
longest run of tildes or backticks in the rule and never shorter than three, so
a reader that renders the block as markdown shows the rule as written: a `#`
line, a `===` underline or an `<h2>` in it cannot become a heading that wears
no override label (iss-2609020219265817). A bundled domain's rules are abcd's
own and keep their markdown.

**Known limitation.** Replacement is per field, so a user or repo layer cannot
add one rule to a bundled domain's list: it restates the list. A third layer
makes that grain more visible; finer-grained merging, detecting a repo file that
duplicates the user layer, and moving conventions out of per-project harness
memory are all recorded in itd-117 as follow-up questions.

**A withheld guardrail is named.** Because a list replaces the bundled list, an
override written before a release added an entry keeps withholding that entry.
For the four guardrail domains — `PII`, `COMMITTING`, `LOAD` and `SHELL` — the
load compares every recall, alias and rule list an override set against the list
the load built before any `rules.json` layer: the running binary's bundled list,
and for `SHELL` the line about the guard and the warned lessons, the repository's own `.abcd/guard.json` entries among them; a refused entry's lesson is in the second list, which no override replaces.
It names each entry left out, and the file whose list is in force, on
stderr from `abcd rules` and from the hook on every prompt. The effective set is
unchanged. Restating the entry keeps it; leaving the field out inherits the
list. The other bundled domains are conventions a
repository restates in its own words, so a replacement there is not reported.

**The hook's whole output fits the host's cap.** The status and away blocks are read first and are not trimmed (the away block, or the one line that stands for it after a session's first prompt, carries the facilitator line beside it, [`../04-surfaces/26-mode.md`](../04-surfaces/26-mode.md)); the status block shows at most ten lines and a count of the rest, between its heading and date line and its closing line, and the rules and notes share what the two leave. The host keeps 10,000 characters
of one hook's output; above that it saves a file, shows a short preview and does not
ask the agent to read the rest. So the rules, the memory notes and pages, the status
block and the away block share one budget, 500 under the cap (iss-2611041419354106).
The status and away blocks are read first, the rules leave at least 2,500 bytes for
memory, memory takes what the rules actually left, and whatever of those bytes the
notes leave unused goes back to the rules. When the matched domains do not all fit, room
goes up a ladder, the cheapest first at each step: every domain gets its heading and
a line naming the command that renders it, then its first rule, then all of its rules,
so one long domain never holds back the next. Every form that carries a rule is recorded as sent,
and never one the host cut; a heading and its command alone carry no rule, so that domain is tried again next turn. Where the context bracket keeps rules in full, they come
back in full whenever they fit what the turn leaves them; a bracket that shrinks rules
sends each domain at most as its heading and first rule, however much room is left
(spc-2610111627213138). A note or page that does not fit comes back as one line where that line fits; a page over 128 KiB is never read for recall and is named on stderr. A
domain with no room even for that line is left out and tried again next turn, with a
notice where the notice itself fits.

**A rule says which job it does.** A rule exists to correct an agent that has gone
wrong or to steer it where no check reaches (itd-2611041636196213). The two lists
follow from that: a hazard a machine can catch in a shell command is declared in
`.abcd/guard.json`, and corrects at the refusal; anything else is a rule in
`rules.json`, and steers as the work starts. No format changes for this. A domain's
second list, the rules a check carries, is generated, so no file can declare it; only
`SHELL` has one. Both lists and their sizes are in the rules verb's machine output,
so the review of the rule set can be run again as rules change.

**Two bundled domains are generated.** `SHELL` is the teaching plane of the
shell-hazard guard (itd-103, spc-16 "Two planes, one registry", narrowed by
itd-2611041636196213): its rules and recall keywords are built from the same hazard registry `abcd guard` enforces,
never written in the bundled `rules.json`. The bundled set carries it built from
the bundled registry; every load rebuilds it, by the same generator, from the
registry the guard enforces in the repository, which is the bundled entries
merged with the repository's own `.abcd/guard.json` (ruling CK1). Each registry
entry becomes one rule — whether the guard refuses or warns, the entry id, the
command it matches, the plain-language why, and the safe successor — in entry-id
order. What is sent is a line saying a guard judges each command, then the rules of
the entries that only warn, since a warned command still runs. The refused
entries' rules are the second list, with the rules for the scripts the guard reads,
the variable-built `-c` script and the delete it cannot prove safe; the refusal answers
for them. The delete entries' rules are there too, since a delete warns only once its
target is proven safe: a refused delete shows the proof's reason and a proven one the
entry's words, and a delete entry a repository rewords goes in the first list, since no
refusal shows it. The recall keywords are the command heads the registry matches (`rm`,
`git push`, `gh repo delete`, `pkill`, …), which carry their subcommands so
the bare words "push" or "reset" never recall the domain. A head that is an
everyday English verb is marked so in the registry itself (`everyday_verb` on
the entry, as `kill-by-search` carries it) and recalls only joined to a shape
its pattern declares (`kill $(pgrep`, `xargs kill`, and the search it reads
its pids from, `pgrep` or `pidof`, bare), so "kill the feature flag" does not
recall the domain while `kill -9 $(pgrep make)` does (iss-2609300123431381). The keywords end with
a short fixed list for shell work in general (`shell`, `bash`, `zsh`,
`command line`, `force push`). An entry added to or removed from the registry changes the
domain with no second edit, and a test fails the build if an entry falls out of both
lists. To every other contract it is an ordinary bundled domain:
a user or repo layer overrides it per field, `dormant` silences it, `*SHELL`
activates it, the kill switch suppresses it, and dedup and provenance treat it
like any other. Its injected block is about 1,400 bytes for the bundled registry,
and each warned entry a repository adds or rewords in its `.abcd/guard.json`, a delete
entry among them, adds its own rule; a refused one adds nothing to it. An entry's why and its
successor are each capped at 1,024 bytes, over three times the longest bundled
one, so one rule is a few hundred tokens at most; a guard file carrying a longer
one is refused like any invalid entry. When a domain is left out for want of
room, the truncation notice names the file whose words took it, `.abcd/guard.json`
for these lessons and the layer's `rules.json` for a list an override set. The block is paid once per signature between refreshes:
dedup does not inject it again while what is sent is unchanged, until a reset or the
refresh backstop clears the ledger, and an edit to the guard file that changes what is
sent re-injects it once. A rule whose words are the
repository's — an entry the file adds, or a bundled entry whose tier, pattern,
why or successor it changes — carries `(repo)` after its entry id, so whose
words an agent is taught is never invisible; a fixture-only change teaches
the bundled words and is not marked. Under a committed `"disabled": true`
the guard refuses nothing, so nothing corrects the agent later: every rule is steering,
each opening `Hazard (guard off)` in place of `Refused by the guard` or `Warned by
the guard`, under a first line saying the guard is off in place of the line saying a
guard judges each command. That is more than one turn holds, so the hook sends the
first line and the command for the rest. A `.abcd/guard.json` the guard refuses
(unreadable, invalid, or an uncommitted edit that weakens it) is refused here
too and never skipped in silence: `SHELL` is built from the registry the guard falls
back to, none of the refused entries, and the load names the file and the
reason on stderr, from `abcd rules` and from the hook on every prompt, while
every other domain loads as usual. The switches stay independent: the guard
file decides what is refused, and `rules.json` overrides, silences or kills what is
sent ahead of time; it never reaches the refusal.

`GRILL` is the second (itd-201, spc-2610030944505997 "GRILL generated from one
Go source"): the asking rules every abcd interview follows. Its rules are
written once in `internal/core/question`, beside the question's field limits,
and every limit they state (the header chip's width, the options per question,
the words per label, the rows at eighty columns) is filled from the one value
the question check in `abcd guard hook` enforces, so the rules and the check
cannot state a limit differently. In a repository that sets the question keys
(above), the prompt hook and `abcd rules` regenerate it at the limits the
resolver returns for the rules root (`rules.LoadWith`), and its layout rule
names the file that set each figure; a refused value leaves it at the defaults
with the refusal written in and named on stderr, and the domain stays bundled
either way. Its recall keywords are words of asking and
choosing (`which`, `choose`, `decide`, `options`, `interview`, …), so it lands
in most sessions; `abcd rules --json` gives its size in bytes. A bundled `rules.json` that declares
it by hand panics at load, as one declaring `SHELL` does. It reaches every
managed repository through the binary, abcd's own repository included, which
declares no override of it; to every loader contract it is an ordinary bundled
domain, and a repository silences it with `{"GRILL": {"state": "dormant"}}`.

## The prompt router's output

`abcd hook prompt-router` is the `UserPromptSubmit` entrypoint the hook manifest
wires. It reads the host's hook payload on stdin, recall-matches the prompt
against the loaded set, and exits 0 on every path, so it can never wedge a
session. It writes to two streams:

| Stream | What it carries | Who reads it |
|---|---|---|
| **stdout** | the rendered block of the domains new this turn, followed by a `## MEMORY` block of the memory notes the prompt recalls that this session has not yet been given (from `.abcd/memory.json` and `~/.abcd.noindex/memory.json`, within what the rules leave of the turn's injection budget), then the status block, the checklist note where one is waiting and, while the away mode holds, the away block. A prompt that matches no domain and recalls no note, or matches only domains and notes already injected unchanged this session, with no status, no checklist note and nothing of the away block or the lines beside it to show, writes zero bytes. Two kinds of prompt are exceptions. One titles the session, either because the session is owed its name (itd-2610111707085098, usually on its first prompt) or because the version in its title has gone stale or the title names no repository yet (dcn-2612250949558409); the other has a line for the person: the away line, or the notice that the session has been given another name. For both, stdout is one JSON object, `{"systemMessage":<the line>,"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":<the block>,"sessionTitle":<the name>}}`, with `systemMessage` only for such a line and `sessionTitle` only when a title is owed, which the host reads as the same context plus the line and the title, the status block included | the host, which adds it to the model's context |
| **stderr** | one diagnostic line per prompt — the turn, the labels of the injected domains, the byte count — and, on a turn that recalls or has to leave out a note, one line naming the notes recalled and any that did not fit the budget, plus the load's notes and refusals, a `memory.json` that cannot be read among them (it recalls nothing, and the rules still inject) | the operator, out of band |

**The machine reader's envelope.** With `--json`, the flag every verb takes for
a machine reader, stdout carries one JSON document in place of the bare block.
It is for a client that snapshots injected rules rather than appending them to
a transcript — a host adaptor that stages them into a system prompt, or a later
MCP consumer — and it is the protocol's removal signal (ruling J15,
iss-2608261550580260):

```json
{
  "text": "# abcd rules — 1 domain(s) active\n## WIDGETS (repo override)\n- ~~~\n  Widgets are counted twice.\n  ~~~\n",
  "injected": ["WIDGETS"],
  "recalled": [],
  "recalled_layers": {},
  "fill": {"source": "status-line", "used_percentage": 12, "at": "2026-12-01T09:00:00Z"},
  "bracket": "fresh",
  "active": ["ANSWERING", "COMMITTING", "DOCUMENTATION", "GRILL", "INTENTS",
             "ISSUES", "LEAVING", "LIFEBOAT", "LOAD", "OPINIONS", "PII",
             "ROADMAP", "SCRATCH", "SHELL", "WIDGETS"]
}
```

That is the bundled set with one repo domain, `WIDGETS`, declared in
`.abcd/rules.json` and matched by the prompt: the text carries one domain and
the set names all fifteen. No memory note matched, so `recalled` is empty and
`recalled_layers` is `{}`. The
status line last put the session at 12% full, so the prompt sat in the `fresh`
bracket.

| Field | Meaning |
|---|---|
| `text` | the rendered rule block followed by the `## MEMORY` block, the status block and, where the prompt has them, the checklist note, the away block with the lines beside it and a new name's notice, byte for byte what the plain form writes to stdout except when the prompt titles the session or has a line for the person, for which the plain form wraps it in one JSON object: empty on a turn with nothing new |
| `session_title` | present only when this prompt titles the session, and holds the title the plain form gives the host: for a name the session has just taken, or for the name it already has, brought up to the running version or given the repository's name |
| `injected` | the domains whose text `text` carries; an empty list when it carries none |
| `recalled` | the ids of the memory notes and pages whose text `text` carries after the rules, a note by its id and a page as `page:<filename>`, beside `injected` for the domains; an empty list when it carries none |
| `recalled_layers` | maps each id in `recalled` to its layer, `project` or `machine`, so a reader can tell the repository's committed note from the person's own; `{}` when nothing was recalled and on an envelope with `error` |
| `fill` | how full the session is and where that came from: `source` is `status-line` (the status line's fill file), `transcript` (the transcript's tail) or `unknown`, with `used_percentage` when it is known and `reason` when it is not; present on every evaluated prompt |
| `bracket` | the context bracket that fill put the prompt in (`fresh`, `moderate`, `depleted` or `unknown`), which decided the form the rules and notes were sent in; present on every evaluated prompt |
| `system_message` | present only while the away record holds, or once it lapsed unclosed with anything unread, and on the prompt that gives the session a new name: the line the person is shown |
| `active` | the FULL set of domain names in force this turn, sorted, on every evaluated prompt: every domain that is not dormant, plus a dormant one this prompt activated with `*NAME`. An empty list when nothing is in force, as under the kill switch |
| `error` | present only when the router could not evaluate the prompt — an unreadable payload, or a `rules.json` that will not load |

A client keeps a snapshotted domain while its name is in `active` and prunes it
the first turn the name is absent: absence is the stop, whether the domain was
deleted, renamed or made dormant. A renamed domain arrives under its new name
the next time a prompt matches it. An envelope with `error` carries no `active`
field at all, which means the set is unknown and the client changes nothing; an
empty list is a set, and a missing one is not, so a typo in `rules.json` never
reads as every domain stopping.

**The status block.** After the rules and the memory notes, the router
appends a `## STATUS` block when the last fetch of the status branches brought
something this checkout has not shown: each new announcement, release hold,
doubtful branch and failed fetch, once, newest first, at most ten lines and a
count of the rest ([`39-status.md`](../04-surfaces/39-status.md),
itd-2609151838312703). It is read from the local tier alone, under a deadline
inside the hook's budget, and is one "status unavailable" line when the
deadline passes first; a checkout with no remote named `origin`, or without its
local tier, shows none. A `rules.json` that will not load does not switch it
off: the plain form then writes the block alone, and the envelope carries it as
`text` beside `error`, still with no `active`.

**The set never enters the model's context.** The hook manifest invokes the
plain form, so what the host injects is exactly the block above and the
zero-token promise holds unchanged: a turn with nothing new adds nothing, and
the active set is written only to a reader that asked for the envelope.

**A domain that stops is forgotten.** The per-session ledger drops a domain the
turn it leaves the active set, so if it comes back its text is injected again
the next time a prompt matches it, even when its rules are unchanged. A client
that pruned it gets it back, and a host that appends to a transcript pays one
re-render of that domain for the round trip; a domain that stays in force is
not re-injected unchanged within a session, short of a reset or the refresh backstop,
unless no turn has had room for one of its rules: its heading and command, which
carry none, come back each turn it matches until one does. The plain path meets this
in two cases:

- a domain whose `rules.json` entry is deleted, renamed or made dormant and
  later restored is rendered again the next time a prompt matches it;
- a dormant domain activated with `*NAME` is in force for that prompt alone, so
  a prompt without the prefix drops it from the set, and the next `*NAME`
  renders it again, with no edit to `rules.json`.

## What a starting sub-agent is told

The rules loader runs when a person sends a prompt, and a sub-agent is sent none;
the conventions file reaches it only where the host loads it. So `hook
subagent-start` (itd-2611251725190796, spc-2611251757228271) tells each sub-agent,
as it starts, where the conventions are and which commands print the rules. Its
output is one JSON object, whole or absent, whose
`hookSpecificOutput.additionalContext` carries:

- the conventions file, `AGENTS.md` at the checkout root or else `CLAUDE.md`, the
  root the hook looked in (left out where its path holds a space or any byte
  outside letters, digits and `/ . _ - + @ ~ , : =`, so no word of a directory's
  name reads as abcd's), and that a sub-agent given another worktree reads the
  copy at that worktree's root: the payload carries the session's directory and
  never the sub-agent's own. The file is looked at and never opened, so no word
  of it, its check word included, can reach the output. With neither file the
  message says nothing of one;
- that the guard refuses the sub-agent's writes until a call of its own has read
  that file
  ([`../04-surfaces/17-guard.md`](../04-surfaces/17-guard.md#the-hold-on-a-sub-agents-writes));
- the two commands: `rules --prompt "<your task in one sentence>"`, which names
  the domains a task recalls, and `rules <DOMAIN>`, which prints one. They run
  the hook's own executable by its absolute path, in every checkout
  (dcn-2611252223137667), in single quotes where it holds any other printable
  byte. Where it cannot be printed (not valid UTF-8, or a rune that does not
  print) the two commands are left out and the message says so: no other abcd
  is named in its place;
- the names of the domains in force, with their count, each one an override names
  labelled as `abcd rules` labels it. The document fits
  `rules.InjectionBudgetBytes`: a list that does not is replaced whole by the
  count and the command that prints it (the count alone where the commands are
  left out), and no name is cut.

It carries no rule's text. The hook is silent, at exit 0 and with nothing
written, in a repository abcd does not manage, where the rules are switched off in
the repository or on the machine, and for abcd's four cold-reading agents, whose
context may hold no repository path.

The hook holds itself to 5 seconds (`subagentStartBound`), set before stdin is
read, under the manifest's 10. A payload it cannot read, a rules file that will not
load, git that does not answer, a fact that cannot be written, a panic and a spent
bound each leave stdout empty, put one line on stderr and exit 1: never 0, which
would hide it, and never 2, the host's blocking status. The sub-agent starts all
the same. The failure is counted in the history lane's `subagent-readings.json`,
in the store the session-start hook noted for the session, and the line says so
where there is none.

**A sub-agent's facts** are kept in `rules-state/`, beside the session ledgers and
under the same folder, guard and age (`internal/core/rules/subagent.go`). Each is
one small file, named by a digest of the session id and the agent id and by the
fact: `told` (the file, the root, and whether the start hook or the guard told
it; the start hook keeps it last, with its answer made and not yet written, so a
bound spent as it is kept, or an answer that cannot be written after it, leaves a
`told` fact for a sub-agent that was not told, whose stop's line then says what it
skipped), `passed` (it has read the file, or a build lane's brief that carries it),
`held` and `unjudged` (what the guard did about its writes) and `judged` (its
stop's line is kept). A fact is written once and never rewritten from a read, so
two hooks answering for one sub-agent cannot lose each other's; an `unjudged` fact
whose cause settles nothing is replaced whole by one whose cause does. They are no part
of the session's ledger, which every prompt rewrites and each session start
removes. A payload whose ids can key nothing leaves no fact, and that sub-agent is
told and never judged or held. A fact is swept seven days after it was written,
with the ledgers.

The sub-agent's stop reads the facts and keeps one line for what it skipped
([`../04-surfaces/11-history.md`](../04-surfaces/11-history.md#a-stopping-sub-agents-line)).

## The rules root — which `.abcd/` governs a session

The rules, the hazard registry and the per-repo config are read from ONE resolved
root, so a session's injected rules and its hazard registry can never come from two
different directories. The resolution is bounded at the git working tree
(GHSA-vvqc-3mv2-5p49): the toplevel git reports for the working directory is
resolved first, the walk runs upward from the working directory and stops at that
toplevel inclusive, so the nearest `.abcd/` inside the tree wins and one above the
tree is never reached.

**When git will not answer.** abcd runs every git command under an isolated
environment so an inherited `GIT_DIR` or an injected config cannot redirect it.
That isolation also discards the operator's safe-directory exceptions, so the
toplevel query fails inside a checkout owned by another uid, and it fails outright
when the host launches a hook with git off its `PATH`. "Not a repository" and "a
repository git will not answer for" are different outcomes: only the first resolves
to the working directory with no walk, because collapsing the second onto it
dropped the repository's own configuration layer with no error anywhere — the
guard's hazards became allows, and the rules kill switch stopped applying. The
second falls back to the `.git` marker, under two bounds:

| Bound | What it refuses | What it costs a real checkout |
|---|---|---|
| **shape** | a `.git`-named entry that is not a repository: an empty file, a HEAD-less directory, a dangling symlink. The marker walk is a name check that runs to the filesystem root, so without this an unprivileged empty `.git` beside a planted `.abcd` in a world-writable directory governs every session under it | nothing: the two shapes git itself reads both pass |
| **ownership** | a marker root whose owner is not the caller. Shape alone is not a trust boundary: `git init` in a shared world-writable directory produces a genuine repository, and git's refusal on ownership is the same signal in that attack as in the legitimate foreign-uid case (iss-2609020259564193) | a declaration, once, per foreign-uid checkout |

A refused root is refused **loudly and fail-closed**: the session resolves to its
own working directory with no walk, and every front door prints one line naming
the refused directory, the two uids, what the session reads instead, and the
exact command that re-admits it
([`../../principles/loud-staging.md`](../../principles/loud-staging.md)). The
refusal bounds the walk, not the working directory. From a directory with no
`.abcd/` of its own, the bundled rule defaults (under the user layer, which is
the caller's own) and the bundled hazard registry stand in for the repository's.
A `.abcd/` at the working directory is still read, so a session started at the
refused root reads that root's configuration, and the line says so rather than
promising the defaults. The
ownership bound applies only to the git-refused fallback: where git answers, the
toplevel it named stands whoever owns it, because that is a repository git itself
vouched for.

**The opt-in.** A foreign-uid checkout, a container bind mount and a shared CI
checkout are all legitimate, so the refusal has a supported route back: one
absolute path per line in `~/.abcd.noindex/trusted-roots`, matched exactly both as written
and symlink-resolved, with `#` starting a comment. The file is read through the
guarded bounded read, and only when it is a regular file this uid owns that no one
else can write — a declaration anyone could have written is not the caller's word.

**Why the home scope, and not an environment variable.** The bar the opt-in must
clear is that the untrusted tree cannot assert it: a file inside the foreign root
declaring itself trusted would be circular. A home-scoped file clears that
structurally, because writing it needs write access to the caller's own home, the
same authority the caller already holds over everything abcd trusts. An
environment variable clears the letter of the bar and not its spirit: a repository
can ship the shell or task-runner configuration that sets it, and an operator whose
shell auto-loads that has the tree declaring itself trusted one indirection out.
abcd has ruled on this shape once already, in refusing an env-supplied data
directory, and
[adr-46](../../decisions/adrs/0046-persistence-never-weakens-the.md)
treats home write as the ownership root.

**The home directory is never a repo root.** The user layer lives in it as
`~/.abcd.noindex/` (an old `~/.abcd/` stops every entry point before the walk
runs), and a home that is itself a git working tree (dotfiles in the home) is
not thereby a project. The walk passes over the home, and a toplevel that is the home resolves
like a directory outside any repository — the working directory, no walk — when
nothing below the home carries a `.abcd/`. So a session beneath such a home reads
`~/.abcd.noindex/rules.json` once, as the user layer, and never the home's `guard.json`
or `config.json` as a repository's own. A toplevel that contains the home — a
test harness that points `HOME` inside its checkout — stays the root, because it
is a repository git vouched for, and its own `.abcd/` stays its own.

## 1. Visibility-driven gitignore policy

One question at install decides what a repo commits. Set by ahoy:

| Directory | Public default | Private default |
|---|---|---|
| `.abcd/` | gitignored² | **committed** (the entire namespace: the record, the working tier, the machine records, and `memory/` where it exists — visibility is the single switch, no per-subdirectory exceptions) |
| `memory/` (legacy snapshot) | gitignored | **committed** if present¹ |
| `.abcd/.work.local/` | gitignored | gitignored (local-only scratch) |

Two artefacts are absent from this table by construction rather than by exception:

- The native transcript store is **always** gitignored. By default it is
  user-scope, so it is not a repo directory at all; where a checkout has pulled it
  in, it sits under the local tier, which the row above already gitignores.
- **The voyage store and the lifeboat are not repo directories either.** Voyage is
  user-scope and the lifeboat is out-of-tree output, so no gitignore rule applies
  to either under any visibility.

¹ New projects use `.abcd/memory/`, the substrate `abcd library` curates through its memory verbs. The
root-level `memory/` is the legacy snapshot pattern some existing projects
maintain by hand; abcd respects it if present and never writes to it.

² On a repo where git **tracks** a record (a file below `.abcd/development/`,
`.abcd/work/` or `.abcd/memory/`), install narrows the `.abcd/` entry to the local
tier and keeps every other entry (iss-255). An ignore rule cannot untrack
committed records: the wholesale fence on such a repo only hides every new record
file from `git status` and makes `git add` refuse them, while the committed tiers
stay published regardless. A tracked settings file is not such evidence. Narrowing
needs positive evidence, so a repo whose git cannot be asked keeps the declared
fence, and the install receipt states the narrowing out loud. A fence with no
`/.abcd/` line, whose `.abcd/.work.local/` line stands in it or on a line above it
and whose `/memory/` line stands in it or on a line outside it, stays narrow while
git tracks any file below `.abcd/`, except on a run that changes visibility from
private to public. Where such a fence stands and no record is tracked, the receipt
says instead that git does not ignore new records there, and how to have the line
back, unless a line outside the fence ignores `.abcd/`.

Where abcd's fence already holds `/.abcd/` (or `/.abcd`, `/.abcd/*` or
`/.abcd/**`, with or without the leading slash), replacing that line, by this narrowing or by a change
to private visibility, needs the person's own yes. It is its own question, asked
only at a terminal, naming every line a yes takes out of the fence, one the person
wrote there included, and counting and naming the files git would stop ignoring
(`visibility.ignore_line`). A line abcd does not write stands in quotation marks.
A long list is cut short in the question and whole behind `?` and in a dry run.
The count is of the files below abcd's own folders, so where a line that is not
abcd's, or one without a leading slash, goes too, it is given as "at least" and no
run of it says that no file is uncovered. The files counted are those git will
list: git itself judges the new file over a throwaway tree of their names and the
ignore files above them, with the repository's `info/exclude` and the person's own
ignore file. The question is put only where git answers and confirms that
`.abcd/.work.local/` stays ignored. A yes holds for the block the question showed,
and takes nothing out of one that changed. Until the yes, the block stays where it
stands and git ignores what it did: a line it lacks is added in place, unless that
would change what git ignores for a file there now, so only a missing line is
drift. The approve-everything flag, a piped run and a run with no terminal report
the offer as skipped. A line outside the fence spares the question only where it
ignores the folder `.abcd/` itself and no later `!` line could bring it back; one
that ignores only what is inside the folder, such as `/.abcd/*`, does not. The
same judgement decides which lines a rewrite leaves standing, and says so only
where it is certain: a pattern it cannot match as git does, one it compares
without regard to case included, counts as not covered, as does a line holding a
NUL byte. After any rewrite that leaves git ignoring less, the report names the
lines gone, says of a line without a leading slash that git still ignores at the
root that it now does so there only, and gives a count only where every line gone
is one of abcd's own at the root; a `!` line a rewrite takes out is named too.
Past 256 lines in the block or 4096 in the file the lines are not compared, and
the report says so.

**The local tier stays ignored.** Under either visibility, and whatever becomes of
the question above, git's own answer decides whether `.abcd/.work.local/` is
ignored, judged in one place for detection and for every install run that gets as
far as its steps. Where it is not, install adds the one line `.abcd/.work.local/`
before the end of abcd's fence, where the fence holds `/.abcd/` or that line and
git obeys it there, or else after the file's last line; it moves no block, changes
no line and asks nothing, since the line only hides. Beside a `!` line outside the
fence, a local-tier line the rules do not ask of the fence is not drift. Where git
obeys the line in neither place, does not answer detection's reads within their
one limit of five seconds (the hooks detect), or fails on the ignore question in a
repository, or where `.gitignore` cannot be read, the gap
`visibility.local_tier_shown` stands and the report lists it as needing the
person. A folder where git answers that it is no work tree, or refuses that
question, has nothing to keep.

An entry the repo's `.gitignore` already lists outside abcd's fence, with the same
meaning, is not written again inside it (iss-2610020704152047): the repo's own line
stays the one in force, and the fence is written even when that leaves it empty, so
detection still finds it and reports no drift. A fence an earlier install filled
with such a copy reads as drift, and the next apply drops the copy, except in a
fence that waits for the yes above. The match is on
the normalised line (a leading slash is ignored where an inner slash already
anchors the pattern), not a `git check-ignore` probe, because a probe also answers
from the machine's global excludes and `.git/info/exclude`, which other clones do
not share. A broader rule (`.abcd/` for `.abcd/.work.local/`), a commented-out line
or a later `!` negation of the entry does not count as listing it.

**No exceptions to the visibility rule.** Locked decision: visibility is one
switch, with no always-gitignored carve-out for any namespace on sensitivity
grounds. If sensitivity is a concern, set visibility to public, which gitignores
all of `.abcd/`. Per-subdirectory exceptions create maintenance burden and
contradict the transparent-prompts principle. The tracked-tier narrowing above is
not a carve-out of that decision: it is the mechanical boundary of what an ignore
rule can do at all.

**The launch payload is unconditional regardless.** Whatever the visibility, the
release artefact excludes `.abcd/` entirely, so a private repo that commits its
whole record locally still leaks none of it on launch. In a private repo the whole
namespace is reproducible from a fresh clone; the lifeboat is not part of what a
clone carries, because it is out-of-tree output.

**Memory locations to keep straight.** Curated memory exists at both scopes, and
there is one non-abcd location alongside them: the repo-scope `.abcd/memory/` is
the **primary** store, holding the curated summaries `abcd library ingest` writes
and the canonical input for principle distillation; the user-scope `~/.abcd.noindex/memory/` holds
personal preferences and cross-project principles with no single repo home
(the prompt router's recall reads its pages, and no verb writes one there);
and a root-level `memory/` is the legacy snapshot abcd respects and never writes
to. Which scope a curated page lands in is a routing decision — see
[`07-memory.md`](07-memory.md). Retrieval across the two is not a flat union, which
would overflow context, but keyword recall with a budget bracket (itd-39). When
the brief says "memory" unqualified, it means the repo-scope store. The memory
notes are a separate thing from these curated pages, and they ship at both
scopes today: a `memory.json` in the repository's `.abcd/` and another in
`~/.abcd.noindex/`, which `abcd memory add` writes, and
[the prompt router](#the-prompt-routers-output) recalls the two together.

**AI transparency level (staged).** A second axis, independent of visibility. It
has no backing intent or ADR, no shipped code reads it, and ahoy neither prompts
for it nor writes it. The shape the design commits to is three levels: `full`
captures conversations, plans, tasks and metadata; `metadata` drops the
conversation transcripts; `none` captures nothing. Visibility decides what is
*committed*; transparency would decide what is *captured at all*, which is why the
two are separate — a private repo might want metadata only to keep storage tight,
and a public project might want full capture for credibility. Any combination is
valid. Launch's pre-flight scrub strips absolute paths and PII whatever the level:
the level would determine what exists, the pre-flight decides what ships.

## 2. `.abcd/work/` namespace and `dev-sync`

**This whole section is staged.** No `dev-sync` verb is registered on the binary,
no Go source names one, and none of the adapters below is built. `.abcd/work/`
itself is real and committed; what is staged is the machinery that would populate
it by sweeping volatile sources.

The one thing that already works this way got there without a sync: `abcd capture`
writes the issue ledger directly, so the migration this design was drawn around has
nothing left to migrate.

The idea is a curated-from-volatile-sources namespace. Noisy inputs stay
gitignored or external; the lessons drawn from them get tracked; and abcd does not
have to re-read volatile sources every time. Four source-to-target pairs are
drawn: an opt-in agent-memory harvest into `.abcd/memory/`; ad-hoc oracle reviews
not tied to a spec into `.abcd/work/reviews/`, where the reviews charter already
governs the shape any sweep would have to meet; the local tier's notes into a
curated notes target; and an external tool's workspace state into its own
namespace (itd-7). Only the memory package exists today, and its shipped front
door takes a local file or an https URL rather than a harvested directory.

Two triggers are drawn: an implicit one at disembark's first phase, and a manual
CLI refresh. Per-source enable flags would default to on for a private repo and off
for a public one. Scheduled sync is **staged** (itd-13).

> **Open question (adr-35):** the implicit trigger is stated against the old model,
> in which disembark packed *this* repo. adr-35 makes disembark read-only against
> the source, while a sweep **writes** into the source repo. The two cannot both
> hold. What must be decided: whether the sweep is dropped from disembark entirely
> and becomes a separate operator-run step, with disembark reading whatever curated
> artefacts happen to be present and none at all in a repo abcd never touched — the
> primary case — or whether the implicit trigger survives only where the source repo
> is abcd-managed and the operator opted in. adr-35 does not settle it. The question
> is not urgent while neither half ships, and it is the first thing to settle when
> either does.

Two curation rules are worth stating now, because they bound what a sweep may do.
Output is **not verbatim**: raw memories grow unbounded and carry personal
phrasing, so what lands is distilled and grouped by domain. And files in the local
tier are never moved or deleted: the sweep reads and curates, and the source stays
put.

**Reviews are a first-class pitfall source.** Plan, implementation and completion
reviews are exceptionally good at spotting issues, and the lesson survives even
where the original issue was fixed. A collator would extract every such finding as
a candidate pitfall for the distiller to dedupe against its other sources.

**Distinct from the lifeboat's own synthesis:** the curated tiers are persistent
rolling artefacts in the source repo, used as ongoing input to future agents. The
lifeboat's principles file is per-disembark synthesis written out of tree at the
operator-chosen destination, never back into the source. The lifeboat consumes
`.abcd/work/`; `.abcd/work/` is not the lifeboat.

## 3. Plugin shape — directory layout

A Go binary plus the markdown plugin surface that shells to it:

```
abcd/
├── .claude-plugin/                     # plugin.json + marketplace.json
├── cmd/                                # the shipped entrypoint plus twenty build-time binaries
│   ├── abcd/main.go                    #   entrypoint — wires the CLI front door to the core
│   ├── merge-check/                    #   refuses, first in `make preflight`, a branch that no longer merges with origin's default branch
│   ├── record-lint/                    #   the record gate `make preflight` runs (06-lint.md)
│   ├── scaffold-sync/                  #   keeps the scaffolded release workflows in step
│   ├── scaffold-render/                #   writes every scaffolded workflow profile for CI's workflow audit
│   ├── asking-sync/                    #   writes the asking rules into the generated blocks of commands/intent.md and agents/question-drafter.md
│   ├── command-facts-sync/             #   writes the per-command facts files under docs/reference/cli/commands/ and the generated blocks of every page under commands/
│   ├── abcd-gen-surface/               #   writes the command-surface snapshot and the surface chapters' appendices
│   ├── abcd-gen-cli-ref/               #   writes the generated CLI reference page
│   ├── test-parallelism/               #   prints the go test -p `make preflight`'s test stages take
│   ├── precheck-audits/                #   runs `make precheck`'s test lines at the narrow load gate, and `make preflight`'s early audits beside its wait
│   ├── check-tests/                    #   runs `make preflight`'s test stages from the check directory, replaying what the test cache holds
│   ├── write-proof/                    #   the proof that a test run cannot write the person's listed settings and folders, and a forge runner's wall around its test steps
│   ├── ci-watchdog/                    #   the shell CI's test jobs run go test under, stopping a hang with its dumps before the job's cap
│   ├── ci-shard/                       #   prints the packages one shard of CI's macOS suite tests, computed from `go list`, and with -part the part of internal/core/implement/loop's tests a shard of it runs
│   ├── ci-race-times/                  #   holds each package's time in CI's two Linux race steps to .github/race-times.txt and fails a much slower one
│   ├── ci-macos-standin/               #   reads whether a macOS suite passed on the released commit stands in for shards of a release's run
│   ├── codex-probe/                    #   probes the installed Codex version and writes its log into the source checkout (scripts/probe-codex.sh)
│   ├── refusal-codes-sync/             #   writes the committed refusal-code ledger, .abcd/development/release/refusal-codes.json, from internal/core/refusal
│   ├── reuse-measure/                  #   sets the last landings' preflight reuse and check time against a baseline (itd-2611011325421304)
│   └── record-slug-rename/             #   one-off: renames records over the repository's slug cap (iss-2610100626320367)
│                                       #   The twenty are developer tooling, not user surface: they run
│                                       #   from the Makefile, `go generate`, CI or by hand, and ship in no release
├── internal/
│   ├── core/                           # transport-agnostic core, one package per capability
│   │                                   #   (adr-23); each returns structured results
│   ├── adapter/                        # the seam packages (adr-22): interface + native default
│   │   ├── scanner/                    #   + optional plug-in. The scanner is the one capability
│   │   ├── gitleaks/                   #   seam with a package today; gitleaks (its plug-in),
│   │   ├── hosting/                    #   hosting, modelapi, openaiapi, repoprompt, tailscale and
│   │   ├── modelapi/                   #   vertexai are adapters outside the capability seams;
│   │   ├── openaiapi/                  #   02-adapters.md is the catalogue
│   │   ├── repoprompt/
│   │   ├── tailscale/
│   │   └── vertexai/
│   └── surface/                        # front doors: cli/, and the two network listeners,
│                                       #   dashboard/ and session/, the brief session relay
│                                       #   `abcd session serve` runs (adr-23's mcp/ door
│                                       #   is not built)
├── commands/<verb>.md                  # markdown command surfaces, flat; the gated list lives in
│                                       #   ../04-surfaces/README.md (abcd.md is the bare /abcd board)
├── agents/<name>.md                    # host-delegated agent prompts, plus per-agent fixtures/
│                                       #   and nothing else — see 01-agents.md
└── hooks/                              # host event hooks; every event command runs through a
    ├── bootstrap.sh                    #   resolving shim. bootstrap.sh PROVISIONS the plugin-root
    ├── <event>.sh                      #   binary and never builds one. Each event's shim is its own
    └── hooks.json                      #   script; hooks.json runs it in one short `sh` line
```

The seams that are planned rather than present are gated rather than trusted: the
`index_drift` record-lint rule holds every path in the planned-seams region of
[`internal/README.md`](../../../../internal/README.md) to being absent from the
tree, so a seam that ships cannot go on being described as planned.

**Each hook's command is one short line.** `hooks.json` gives every event the
command `sh "${CLAUDE_PLUGIN_ROOT}/hooks/<event>.sh"`, and the shim's logic lives
in that script. The host prints a hook's whole command in front of its message
whenever the hook blocks or warns, so a shim written inline, several thousand
characters of shell, buried every guard refusal under a wall of source
(iss-2610041345196368). Running the script with `sh` rather than executing it
keeps the wiring independent of the file's execute bit. The install check
(`abcd ahoy`) and the release gate read through the command into the script it
names, so what a hook invokes is still checked where it is spelled.

**The hook wiring, and why it is shaped this way.** `bootstrap.sh` either copies a
re-verified artefact out of the persistent download cache, or resolves the latest
release tag and downloads the pinned asset, verified against that release's own
checksums and held to the build-provenance policy abcd's own update applies: where
the GitHub CLI is installed, recent enough and signed in, its attestation check
must find the asset signed by this repository's release workflow on `main`, built
from `main` on a GitHub-hosted runner, from the commit the release tag names, and
a failed check, or a release commit it cannot resolve, installs nothing. Where the
GitHub CLI cannot run that check, the checksums stand alone and the success notice
warns so, naming the check to run by hand. Its build strings are printed
instructions to the operator for the cases it cannot provision. `SessionStart` runs one chained command rather than siblings,
because siblings would run in parallel and share one stdin.

`abcd hook session-start` shows the person one line about the copies of abcd
on the computer (itd-2611251834407931, dcn-2612041812481804,
dcn-2612071545079102) when any copy is a release behind another installed
copy: it says what the board's warning says, as sentences. It names the copy
behind and its version against the newest (`this session's plugin is v0.18.1,
behind v0.18.2`, or each copy behind when there are several), gives `abcd
update` as the one step when it levels a copy behind, with `/plugin updates one
scope` when a plugin copy is behind and plugin copies sit at more than one scope, and adds `Then start a
new session` when the plugin root the hook is handed is the copy behind; a
session's plugin behind copies that already agree is told only to start a new
session. While `~/.abcd.noindex/release-held` names the newest release installed
or a later one, is under a day old, a copy behind is one `abcd update` levels
and no plugin copy from abcd's marketplace stands at that
release, the line says instead that the release is waiting for
its plugin catalogue and that `abcd update` will level the copies once that is
out, then how long ago the catalogue was read and that the update check looks
again (iss-2612230109231012). Its stdout is then one
JSON object, `{"systemMessage":<the line>,"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":<the text it would otherwise print>}}`,
so the host shows the line to the person and the model's context carries no
version and no command; with nothing to say the stdout is the plain text, as
before. The line reads the disk (`internal/core/copies`, and that one record
when the copies differ), looks for no
release, writes nothing, and is shown at each start while a copy is behind;
a plugin root that differs only from itself gives no line, and none is shown
on a stage of a walled launch.

`SessionStart`, `PreToolUse`, `PostToolUse`,
`PermissionRequest` and `PreCompact` are the events that reach `bootstrap.sh` at
all. `UserPromptSubmit`, which runs on every message and declares a 120-second
`timeout`, does not: it makes no try, so it never uses up the pause between
tries, and its one line says what a command does next. The last four self-provision
only when the
plugin-root binary is missing, throttled by a `.bootstrap.attempt` marker within a
ten-minute window, and then fall back to a PATH-resolved abcd that must be
absolute, outside the working directory, a regular file the user owns that
neither its group nor others can write, reached only through directories, every
one up to the filesystem root, read one part at a time so a folder link brings
in the directory holding it and those above its target, that the user or root
owns and neither their group nor others can write, and recorded as this
machine's own, before failing loudly. `PreToolUse`, `PostToolUse`,
`PermissionRequest` and `PreCompact` declare no `timeout`, take the host's ten-minute
default and give the whole try 540 seconds of it; `SessionStart` declares 240 seconds
and gives it 200. A download cut at its limit with bytes arrived says so, naming
the seconds, a connection too slow for them, and the terminal installer, which has no
time limit. A command hook's try that runs out of time leaves `.bootstrap.slow`, and no
command tries again before the next session start, which clears it; a session start's
own try that runs out of time removes it with `.bootstrap.attempt`, so the next command
tries. `SubagentStart`
declares a 10-second timeout, and the transcript hooks declare none. Every event that runs `bootstrap.sh`
names a `statusMessage`, the host's spinner text while the hook runs, because the
salvage sends the script's output nowhere; the text states no duration, since
those limits differ. A test pins every event's timeout and the message
(`internal/surface/cli/hooks_timeout_test.go`). `SessionEnd` and
`SubagentStop` are among the seven
exceptions and download nothing at all: each fires where the harness cancels a slow
hook rather than wait — one as the session exits, the other inside a live session as
a sub-agent finishes — so a fetch there races that cancellation and loses the
transcript the hook exists to capture (iss-2608210934566223). Both resolve the
plugin root, then PATH, then say the transcript was not captured. `SubagentStop`
additionally never exits non-zero beyond that refusal, because exit 2 is the host's
BLOCKING code on that event. `SubagentStart` carries `hook subagent-start`
([what a starting sub-agent is told](#what-a-starting-sub-agent-is-told)) and
downloads nothing, since a sub-agent's start does not wait on a fetch:
it resolves the plugin root, then PATH, then says in one line, at exit 1, that the
sub-agent was not told, and the verb holds itself to 5 seconds under the manifest's
10. `Stop` and `StopFailure` carry the away
mode's stop check (`hook stop`, `hook stop-failure`, spc-2610180914469489) and fire
at a turn's end, where a fetch would hold the session; each resolves the plugin
root, then PATH, then says what did not happen, at exit 1, never `Stop`'s
blocking 2: `Stop` that the stop check did not run, `StopFailure` that a turn
ended on an API error was not recorded. `Stop` declares a 30-second `timeout`, room for the check's one forge
listing under its own ten-second deadline; `StopFailure` declares none.
`Notification` is matched to the host's `permission_prompt` alone and carries
`hook notification`, which records an approval prompt left waiting while the
person is away or a build or drain runs (iss-2611290852012305). It downloads
nothing, since a notification does not wait on a fetch: it resolves the plugin
root, then PATH, then says the prompt was not recorded, at exit 1. It declares
a 10-second `timeout`, room for its one write under the away store's lock.

`SessionEnd` carries `hook session-end`, which stages the session's own transcript;
`SubagentStop` carries `hook subagent-stop`, which stages a finished sub-agent's
transcript beside it with the lineage the harness payload and its per-agent sidecar
supply. `SessionStart` drains both through the fail-closed redaction path, after
staging the transcript of any marked session whose end hook never ran.
`PostToolUse` is matched to the question tool alone and carries `hook
question-answered`, which resets the mode to managed when an answer comes back
to a question the guard marked open (iss-2610100626211810); the prompt hook
runs the same reset on the next message, for a host that does not run it.
`PermissionRequest` is matched to the shell tool alone and carries `hook
permission-request`, which refuses the host's approval prompt while a build or
drain runs for the session's checkout or the session is one of a running
build's lanes (iss-2610171110154902): the agent is told to rewrite the command
into plain steps abcd can check, or skip the step and say why. A build counts
while its run is unfinished, no lane of it is handed back or held, and its
state was written within the reservation lease; a drain while it has not
stopped and was written within the same window.
While the person is away (`abcd mode autonomous`) it refuses the prompt the
same way whatever runs (iss-2611290852012305).
It never grants a prompt, and in every other session it says nothing, so the
host's prompt shows as usual. Each prompt it refuses, and each one the
`Notification` hook finds waiting, is appended to `prompts.json` in the away
store's folder for the repository, under that store's lock and checks: when,
the session, the tool, a summary (of a refused command, the program and up to
two plain words after it, none after `echo`, `printf`, `print` or `yes` or
after a word with a part naming a credential, wherever either stands, a leading `env`, `sudo` or `command` skipped
only when no flag follows it, and `(and more)` for an `&&`, `;` or `|` on the
first line, inside quotes or not, as the mode surface describes; of a waiting
prompt, the notification's message only in the host's known shape, `<name>
needs your permission to use <tool>`, its tool recorded too, and none of any
other shape), why nobody was there, and
whether it was refused or left waiting. The newest 50 within seven days are
kept, and bare `abcd mode` lists those of the last day, newest first.
Separately, every shell prompt the hook sees, whatever it decides, is appended
as one JSON line to `.abcd/.work.local/permission-prompts.jsonl` in the
checkout (iss-2612010917136757), with the whole command redacted and cut to
2,000 characters, so the command shapes that still reach a person can be
counted; [`../04-surfaces/17-guard.md`](../04-surfaces/17-guard.md#shapes-the-host-cannot-read)
gives its fields. It is written after the hook's answer, and a failure to
write it changes nothing the hook decides.

**The plugin-internal development namespace** (committed in private repos,
gitignored in public) holds, at its root, the config file and the per-surface
machine records under `config/`, the rules overrides, the repository's layer
of the hazard registry in `guard.json`, the live session relay's files under
`relay/`, the lint and site
configuration records, the identity and positioning registry the surfaces are
held to, and the citation baseline `docs cite` maintains. Under `development/`
sit the durable record's families, flat by artefact type (adr-30): the chaptered
brief with its glossary, the intents
store with directory-as-status, the principles, the decisions, the roadmap with its
phases and RFCs, dated plans, the native spec store, the cold-reading ledger, the
release surface declaration, the release gate's manifest, research, and the
persona roster a press-release quote must attribute to. Under
`work/` sit the shared working files. The local tier is the third and is
gitignored under every visibility.

Three namespaces are deliberately absent from every tree: `voyage/`, which is
user-scope and never committed; `logbook/`, retired in favour of the local tier's
logs; and `lifeboat/`, because the lifeboat is out-of-tree output at an
operator-chosen destination.

**User-facing docs** live under `docs/` and are packaged into the release
artefact, split by Diátaxis type with a shared assets directory and the pinned
site-build toolchain. The native spec store, memory and config live under
`.abcd/`; plugin-internal design docs under `.abcd/development/`. The split is a
shape rather than any one tool's location convention.
