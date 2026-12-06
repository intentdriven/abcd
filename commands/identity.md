---
name: identity
description: "Record the identity block and propose drift corrections: Writes nothing bare, only the block and its pointer; refuses an unknown sub-verb."
argument-hint: "[render|init]"
block: agents
user-invocable: false
---

# `/abcd:identity` repo positioning

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain identity`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

A project's positioning fragments silently: the README strapline, the package or
plugin manifest description, and the conventions file's opening line are each
edited at different moments, until three surfaces tell three stories. This
command records the one canonical identity block and proposes the correction for
every surface that no longer says it.

## Bare — surfaces in step

`"${CLAUDE_PLUGIN_ROOT}/abcd" identity` counts the registered surfaces in step
with the identity block, those adrift (drifted or unlocatable, corrected by
`abcd identity render`) and those absent. With no block recorded it says so and
names `abcd identity init`. It writes nothing. `--help` prints the sub-verbs;
`--json` prints the same help.

## The report — what this repo says about itself

The block and every surface held to it is `/abcd:lint identity` — run `abcd lint
identity --json`. It is a status render: it exits `0` even when it reports
drift, and bare `abcd lint` is the gate. This page proposes the correction and
records the block.

## `render` — the proposed correction

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" identity render
```

prints a unified diff per drifted surface. It **writes nothing**, and no flag
makes it: adopting a proposal is the product thinker's move, because what the
project says is theirs to decide. Show the diff, then ask the product thinker,
under a `Product` chip, whether to apply it. If they would rather change
what the project says than what its surfaces say, the fix is an edit to the identity block, after which
this same command chases the surfaces.

## `init` — record the block

Run this only as part of onboarding a repo, and only after the interview below.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" identity init --title "…" --tagline "…" [--pitch "…"] [--file <path>] [--heading <text>]
```

**Detect before you interview.** If the repo already carries an identity block,
`init` adopts it and leaves it byte-for-byte alone — never ask the questions
again over an existing answer, and never mint a second canon. Pass `--file` and
`--heading` when the block already lives somewhere specific. A repo whose
pointer is already committed is a no-op; passing answers to it is refused, because
repointing the canon is a deliberate edit.

### The interview

Ask the product thinker once, under a `Product` chip, in their own words:

1. **Title** (required) — what the project is called, as it should read in a
   heading.
2. **Tagline** (required) — one line saying what it is. This is the line every
   surface is held to.
3. **Pitch** (optional — offer to skip) — two or three sentences a newcomer
   could read and know whether this is for them.

Then run `init` with the answers. It writes the block and the pointer
(`.abcd/positioning.json`) that records where the block lives and which surfaces
render from it — by default the README strapline, the plugin or package manifest
description, and the conventions file's opening. Further surfaces are registrable
in that same file; none are ever registered silently.

The block may also carry a **Name** (what the project is called, apart from a
title that expands it), a **Descriptor** (a noun phrase that completes
"<name> is …"), a **Purpose** (why it exists) and a **Listing** (the line a tool
listing shows beside other tools, written whole). `init` does not ask for them:
add them to the block by hand. Once present, a surface may require and template
them (`{name}`, `{descriptor}`, `{purpose}`, `{listing}`): a plugin manifest or
catalogue description can carry the listing line as written with the template
`{listing}`. The site's hero leads with the name and its descriptor and sets the
purpose under the tagline.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain identity` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd identity [flags]`
  - An example call is `abcd identity`.
  - What usually follows:
    - `abcd identity init`, when the repository records no identity block yet.
    - `abcd identity render`, to see the corrections for every drifted surface.
- `abcd identity init [flags]`
  - An example call is `abcd identity init --title "Example Widgets" --tagline "Widgets that explain themselves"`.
  - What usually follows:
    - `abcd lint identity`, to see every surface held to the block.
- `abcd identity render [flags]`
  - An example call is `abcd identity render`.
  - What usually follows:
    - `abcd lint identity`, once the corrections are applied, to confirm nothing drifts.
<!-- /generated -->

**User input:** $ARGUMENTS
