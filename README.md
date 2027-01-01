<div align="center">

  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/img/logo-dark.png"> <!-- docs-lint: allow -->
    <img src="docs/assets/img/logo.png" alt="abcd logo" width="150">
  </picture>

  <h1>Agent-Based Configuration for Development</h1>

<!-- web:tagline -->
  <p><strong>abcd — the open way to build your idea, one working prototype at a time.</strong><br>
  Your idea evolves. The record keeps up.<br>
  <em>For people who know what they want to build, and want every prototype to match it.</em></p>
<!-- /web:tagline -->

  <p>
<!-- BEGIN ABCD:release-badge sha256=7094948651644ba7ca3cd0b237c40538e04bf2975e257cac31caf992ca8652e3 -->
<a href="https://github.com/intentdriven/abcd/releases/latest"><img src="https://img.shields.io/github/v/release/intentdriven/abcd" alt="Latest release"></a>
<!-- END ABCD:release-badge -->
<!-- BEGIN ABCD:build-badge sha256=fc018bb0d5546cdf08cdd9b418ff6c8b40510e358aeddcbb8005b1a461056dfc -->
<a href="https://github.com/intentdriven/abcd/actions/workflows/ci.yml"><img src="https://github.com/intentdriven/abcd/actions/workflows/ci.yml/badge.svg" alt="Build"></a>
<!-- END ABCD:build-badge -->
  <img src="https://img.shields.io/github/last-commit/intentdriven/abcd?cacheSeconds=300" alt="Last commit">
  <br />
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go 1.27">
  <a href="https://claude.ai/claude-code"><img src="https://img.shields.io/badge/Built_with-Claude_Code-3B5CE7?logo=anthropic&logoColor=white" alt="Built with Claude Code"></a> <!-- docs-lint: allow -->
<!-- BEGIN ABCD:abcd-badge sha256=f8e65d2312b3f8c5ac440938b25cb27c9ba5b76189680ac64d559316d1c83d96 -->
<a href="https://github.com/intentdriven/abcd"><img src="https://img.shields.io/badge/managed%20with-abcd-blue" alt="Managed with abcd"></a>
<!-- END ABCD:abcd-badge -->
  <br />
  <img src="https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white" alt="macOS">
  <img src="https://img.shields.io/badge/Linux-core%20CI--tested-FCC624?logo=linux&logoColor=black" alt="Linux: core CI-tested">
  <br />
  <!-- The status badge stays the last row, on its own, and the largest. -->
  <img src="https://img.shields.io/badge/status-experimental-orange?style=for-the-badge" alt="Status: experimental">
  </p>

  <p>
    <a href="#install">Install</a> ·
    <a href="#first-run">First run</a> ·
<!-- BEGIN ABCD:links sha256=22a380b23165fcde3a30c8d19493dd4842f095e035f87f2c1dd8a5ad4db4f7c7 -->
<a href="CHANGELOG.md">Changelog</a> · <a href=".github/CONTRIBUTING.md">Contributing</a> · <a href=".github/SECURITY.md">Security</a>
<!-- END ABCD:links -->
    ·
<!-- BEGIN ABCD:licence sha256=67a27fc758eb2f4bb27abdbae3f0866a647fea98f7ecb43c9b4d7f36492ffc24 -->
<a href="LICENSE">MIT licence</a>
<!-- END ABCD:licence -->
  </p>

</div>


## What it is for

<!-- web:intro -->
AI agents are very good at coding but not always at remembering *human intentions* for why the code was written. `abcd` is an open way to work on your idea with the agent you already use, there to help you actually ship what you set out to build, including *what was decided*, *what was rejected*, and on *what evidence*.
<!-- /web:intro -->

In AI-assisted development, this (human) reasoning typically lives in transcripts that are hard to decipher after the fact. `abcd` keeps it as structured records the [product thinker](https://x.com/signulll/status/2030404483897815089), the facilitator, and their agents *do* read: The *intent* that says what shipping looks like, the *decision* that says what was chosen and what was refused, the *specification* that says how to build it, and the *issue ledger* that says what must be revisited. In `abcd`, these structured records are plain files that live *inside* the repository, and they are checked by gates, most of which *refuse* rather than warn, so a record that drifts from the repository is caught rather than noted. Whether what a record claims about the *product* holds is a second judgement: An audit reads a shipped intent's acceptance criteria against the code that shipped and states a verdict on each one. That verdict is recorded rather than gating the intent: a criterion judged not met leaves the intent shipped and files a major issue, which the next release cut does not pass while it stays open, unless somebody puts it off with a written reason.


## Built in the open

`abcd` is an *experiment*. First, it is an experiment of *building itself*, which is why its documented development record is public and complete: Every decision, intent, specification, and issue, from the first commit onward, with the reasoning attached. That record *is* the demonstration. Not a claim that the approach works, but the trail of a real product being built this way, including the parts that were wrong: Reversed decisions, abandoned designs, and defects found by the gates and recorded before they were fixed.

`abcd` is also an experiment for the team building it. As self-declared *enthusiastic dilettantes*, we learn best by doing stuff, and `abcd` demonstrates not only what it does, but also how we're learning AI-assisted development while building it.

If you want to know more about `abcd`, you can interrogate its entire development record at [intentdriven.github.io/abcd/record/](https://intentdriven.github.io/abcd/record/), alongside more details on [who abcd is for](docs/explanation/rationale.md), the different [roles](docs/explanation/roles.md), [artefacts](docs/explanation/artefacts.md), and [process](docs/explanation/process.md). The [documentation index](docs/README.md) lists every user guide. If you want to get involved, watch the repository or open a [discussion](https://github.com/intentdriven/abcd/discussions).


## Key principles

`abcd` is founded on several [principles](https://intentdriven.github.io/abcd/record/foundations/), some of which guide its design while others guide how development artefacts are recorded.


### Design principles

What `abcd` is (and, by extension, what it refuses to become):

- **abcd builds abcd**: The framework develops under its own record and gates, so every convention it imposes is one the team lives with *(for better or worse!)*.
- **Prefer the experiment to the inference**: A claim that can be settled by running the system is settled by running it; reading the files yields a working assumption, never a finding.
- **Verifier selects, gates decide**: A model's verdict ranks, flags, and proposes; admission to the record is decided by deterministic gates.
- And: **Less, but better** (Dieter Rams): Reach for the subtraction first, which, in `abcd` translates into fewer verbs, records, and rules.


### Record principles

How intents, decisions, specifications, and issues are made and kept true:

- **Work starts from an intent**: A shipping change opens as a press release for the user it serves; the work exists to make that page true.
- **The record lands with the act**: A record is written by the same commit that makes it true.
- **Enforcement claims are facts**: A gate is described only where it demonstrably runs; a planned check is an intent.
- And: **The record is part of the product**: Intents, decisions, specifications, and issues are plain files in the repository, versioned and reviewed like the code they explain.

## Install

If you wish to experiment with `abcd`, we recommend installing it as a plugin *(but do remember that it's experimental!)*.


### Requirements

- **Git**: Always. `abcd` shells out to the `git` binary and anchors every record it keeps to a repository. In a partial clone (a repository with a promisor remote) it needs git 2.44 or later: an older git fetches a missing object through the transport the repository configures, so `abcd` refuses to read that repository's objects until git is upgraded. `abcd status` and `abcd announce` need git 2.29 or later once `origin` holds a status branch, since they name those branches on a fetch's standard input (`git fetch --stdin`). `abcd land` arms a merge only with git 2.38 or later, which computes the merge of a pull request into the default branch (`git merge-tree --write-tree`); on an older git it arms nothing and names the version it needs. To see by content that a branch was merged by squash or rebase, `abcd` needs git 2.40 or later, which can replay the change and so make sure (`git merge-tree --merge-base`). With an older git such a branch is kept unless ancestry or the forge's record shows it merged, and where the shell guard then refuses to delete it for that reason, the refusal names the version needed.
- **A released platform**: macOS or Linux, on amd64 or arm64. *(Windows runs the Linux route inside WSL)*.
- **An agent harness**: The plugin route and the verbs that hand their work to a model, and nothing else.

At this stage, `abcd` supports a single harness. The command-line app runs in any repository without one.


### As a plugin

The easiest route to get started is to install `abcd` as a [Claude Code](https://claude.ai/claude-code) plugin. <!-- docs-lint: allow -->

Run these two from a session within it. The first registers this repository as a plugin marketplace; the second installs `abcd` from it.

<!-- web:marketplace -->
```
/plugin marketplace add intentdriven/abcd
```
<!-- /web:marketplace -->

Wait for the confirmation that the marketplace was added, then:

<!-- web:plugin -->
```
/plugin install abcd@abcd-marketplace
```
<!-- /web:plugin -->

Choose user scope if you are asked: abcd keeps one copy of its plugin per computer.

Restart the session afterwards so the hooks load, then check what you got: the board's last line names the installed version.

```
/abcd:abcd
```

Later, `/plugin update abcd` takes the latest cut release: the marketplace names that release's plugin archive by its SHA-256, and the harness refuses any other bytes. The plugin route needs Claude Code v2.1.224 or later. <!-- docs-lint: allow -->


### As a CLI

Outside a plugin session, `abcd` runs from a terminal in any repository, with no harness involved. One command provisions it, no administrator rights required. It runs the installer published with the latest release, which checks the download against the release's `checksums.txt` and, when the GitHub CLI `gh` is installed and signed in, against the signed build record with `gh attestation verify`, held to this repository's release workflow on `main` and to the commit the latest release's tag names, installing nothing if either check fails:

<!-- web:install -->
<!-- BEGIN GENERATED: install-command -->
<!-- Written by `go test ./internal/core/site -run TestReadmeInstallBlockIsRendered -update` from site-src/install.sh.tmpl; edit the template, never this block. -->
```sh
curl -fsSL https://github.com/intentdriven/abcd/releases/latest/download/install.sh | sh
```
<!-- END GENERATED: install-command -->
<!-- /web:install -->

Without `gh`, the download is checked only against the `checksums.txt` published beside it on the same release page, not against the signed build record, and the installer prints a warning saying so, with the `gh attestation verify` command that checks the installed binary by hand. With or without `gh`, the installer runs the downloaded binary's `--version` before it installs it, and installs nothing if that names another release than the latest.

The [install guide](docs/how-to/install.md) gives a hardened form of the command, which holds its own download to HTTPS with no proxy, and covers building from source and what to do when `abcd` isn't found afterwards.


## First run


### Setup

In a plugin session, inside a repository you own, `/abcd:ahoy install` audits the tree and adopts the working conventions: The three-tier `.abcd/` layout and the commit gates, plus a block in `AGENTS.md` that documents the rule loader when you ask for it (`--docs-target agents_md`). Bare `/abcd` (or `abcd` from a terminal) then shows where you are; the status board is read-only, so it is safe on any tree:

```text
$ abcd

  abcd product

  ●      0  building
  ✓      0  ready to build
  ✗      0  parked
     human  facilitator
            abcd's default
    vX.Y.Z  in use
            binary on the command path
```

`abcd --list` lists what is building and what is ready to build, one item each.

`abcd --view facilitator` draws the facilitator's summary: the same counts, the model roles and the facilitator mode, a count for each thing waiting on someone, the copy in use, and `abcd build <id>` for the next intent up. `abcd --view facilitator --format text` shows the full board: the repository, the record, the work tiers, the presence line, and the intents being built or ready to build, each with its spec, then a count of the rest.


### Recording your first issue

Issues are everything you wish to revisit: An idea, a user-facing intent, a bug, a thought. One command in a terminal, inside your repository, files an observation, with the fix you would propose, to the issue ledger so it survives the session. It needs the [command-line install](#as-a-cli):

```sh
abcd capture "..." --remedy "..."
```

In a plugin session, `/abcd:capture "..." --remedy "..."` files one too, but an agent never writes a record in your main checkout: it files the issue in a worktree, a second working copy on a branch of its own. That needs a repository with at least one commit, in which git does not ignore abcd's records, and the issue reaches your checkout once that branch is merged. Where git does ignore them, as after a public setup of a repository that tracked no record under `.abcd/` (a tracked settings file is not one), the agent's call is refused (exit 3) and nothing is written: run the command yourself, in a terminal in your main checkout.

Revisit an issue with `/abcd iss-N` (in a terminal, `abcd iss-N`) to report what that record is, where it lives, and its next move, such as graduating it into an intent, or close it with a note.

*(The [verb reference](docs/reference/cli/commands.md) lists the rest.)*


## Citation

If you use `abcd` in your work, please cite it. The form below is rendered from
[`CITATION.cff`](CITATION.cff), which is the record GitHub's own *Cite this
repository* button reads:

```bibtex
@software{intentdriven_abcd,
  author  = {Reppel, Alex and {intentdriven}},
  title   = {{abcd}: {Agent-Based} {Configuration} for {Development}},
  url     = {https://github.com/intentdriven/abcd},
  license = {MIT}
}
```


## Resources

- [`LICENSE`](LICENSE): MIT.
- [`SECURITY.md`](.github/SECURITY.md): Report a vulnerability privately.
- [`ACKNOWLEDGEMENTS.md`](ACKNOWLEDGEMENTS.md): The ideas, tools, and writing `abcd` stands on.
