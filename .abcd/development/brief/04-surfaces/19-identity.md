# `/abcd:identity` — Repo Positioning

A project's tagline gets written once and copied four times: the README
strapline, the plugin manifest, the conventions file, a string baked into the
binary's banner. Then one of them is improved. `/abcd:identity` records the
canonical wording in one place, tells the product thinker which surfaces have drifted
away from it, and prints the exact diff that would bring each back.

The report and the rendered diff are **strictly read-only**. Initialisation
is the single write path, and it runs once, at onboarding.

The report — the block and every surface held to it — is the identity target
of the one lint ([`16-lint.md`](16-lint.md), itd-2609212130136102), because
looking at whether the surfaces still say the block is a check; the bare
`abcd identity` counts the surfaces in step with the block and those adrift,
and names the verb that proposes the correction, or the one that records the
block when none is recorded. Bare `abcd lint` runs the
same check as one rule among the working conventions; `identity` keeps the two
verbs that go beyond a check, the proposed correction and the recording of the
block.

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
| `init` | — | shipped |
| `render` | audit | shipped |

## The identity block

The canonical home is a markdown block in the repo's own record. Markdown stays
the single source of truth, and the committed configuration records only where
the block lives:

```markdown
## Identity (canonical)

- **Name:** acme
- **Title:** Automated Catalogue Maintenance Engine
- **Descriptor:** the catalogue tool for small shops
- **Tagline:** List it once. Sell it everywhere.
- **Purpose:** Keep every storefront's catalogue true to the one you keep.
- **Pitch:** A command-line tool and web panel that syncs one product list to
  every marketplace a shop sells on.
- **Listing:** List your products once and sell them on every marketplace.
  acme keeps every storefront in step.
```

Title and tagline are required; every other field is optional, and any of them
may wrap across lines. The **Name** is what the product is called, apart from its
title, which may be the name's expansion. The **Descriptor** is a noun phrase that
completes "<name> is …": what kind of thing the product is and whom it is for.
The **Purpose** says why the product exists, and the **Pitch** says what it is
technically. The **Listing** is the line a tool listing shows beside other
tools, written whole, so a surface such as a plugin manifest carries it as
written rather than assembling it from other fields, and any surface may use
it.

The first three lines a reader meets are the lockup: the headline, which is the
name and its descriptor ("acme — the catalogue tool for small shops"), the
tagline, and the purpose. A block written before the name, descriptor and
purpose existed reads exactly as it did: with no name the brand is the title's
first word, and with neither a name nor a descriptor the headline is the title.
A block with a name and no descriptor heads on the name and the title ("acme —
Automated Catalogue Maintenance Engine"). Onboarding asks for the title, tagline
and pitch, and the other fields are added to the block by hand. abcd's own block is the "Identity (canonical)" section of
[`01-product/README.md`](../01-product/README.md).

## What a repo registers

`.abcd/positioning.json` records the block's location, the family severity, and
the surfaces held to it. It sits beside the repo's other per-concern
configuration rather than under `.abcd/config/`.

The severity is the whole family's weight, and it is the one knob that changes
what a failed check costs. `warn`, the default, reports drift as a warning, and
a run whose only findings are warnings exits 1, the lint's warnings-only exit,
not 0. `blocker` promotes every positioning finding to an error, which exits 2,
so a repo that wants its own strapline treated as load-bearing turns the
advisory family into a hard `abcd lint` gate with one word.

A registered surface names candidate files (the first that exists is checked, so
one entry covers several manifest formats), how to locate the text inside one (a
regular expression with exactly one capture group around the text to compare, or
a top-level JSON field), which block fields it requires, and the template a
proposal renders from. The single group is a rule, not a convention: a pattern
carrying two makes the whole registry invalid and the check refuses to run,
naming the pattern and the count it found. A pattern whose capture sits inside a
quoted string names that string's format with `escape`: `json` for a JSON string
literal, `yaml` for a YAML double-quoted scalar. The check then compares what the
string says rather than how it is escaped, and a proposal escapes the rendered
text for that format, so a block value holding a quote or a backslash neither
breaks the file nor reports drift that adopting the proposal cannot clear. A
string that does not decode in its format, an unescaped quote inside it
included, is reported as drift with the reason rather than compared as written,
so a broken manifest or citation never reads as a clean pass. A top-level JSON
field is always read and proposed that way. Leaving the surface list
empty adopts the canonical three — the README strapline, the plugin manifest
description, and the conventions-file opening; naming any replaces them, so
nothing is ever registered silently.

The registry is all-or-nothing: it is decoded with unknown fields disallowed and
validated in full before any of it is used, because every byte of it arrives as
committed data. `schema_version` is required and must be `1`. An unloadable
registry is reported as an error-severity finding rather than as drift, whatever
the family severity says, so bare `abcd lint` exits 2 and the symptom reads as a
check that could not run rather than as a missing tagline.

## Behaviour

The lint's identity report prints the block and every surface's verdict, read-only,
and exits `0` even when it reports drift: it is a status render, and the gate is
bare `abcd lint`. The render prints a unified diff per drifted surface and
writes nothing. The initialiser records the block and the pointer to it.

Comparison is by normalised containment: markup, dashes, line wrapping, and case
are folded away, so a tagline bolded mid-sentence or wrapped across two lines is
not drift, while a reworded one is. A drifted surface reports the file, the line,
the exact text it says, and the canonical line it should carry.

A surface can also come back **unlocatable**: the file is there, but the locator
matches nothing in it, so the check cannot see the text at all. That is reported
in its own right and in the same breath as drift, because the reader's real
exposure is identical: a locator that has stopped matching is a surface nobody is
watching, and it would otherwise read as a clean pass. There is nothing to
propose for it, so the render offers no diff; the fix is to correct the locator or
to unregister the surface. A surface whose candidate files are all absent is
reported as absent, not as drift, because a file that does not exist carries no
drift: the identity report prints it with the state `absent` and its JSON lists
it with that status, and bare `abcd lint` stays silent on it.

**Autonomous rewriting is permanently out of scope.** The render proposes; the
product thinker adopts. Changing the positioning deliberately is an edit to the block,
after which the same proposal flow chases the surfaces.

Initialisation never re-interviews a repo that already has a block — it adopts it. Run
again on an adopted repo with a new title, tagline or pitch, it refuses outright
rather than overwrite the canon, and names the block to edit instead. Run again
with only a new location for the block, it writes nothing and reports where the
block is already recorded; the requested location is dropped without a line
saying so, which is a rough edge rather than a design: repointing an adopted
repo is a deliberate edit to the committed registry.

## The check

The drift check runs as the `identity-positioning` rule on every `abcd lint`,
gated on a committed registry so an un-adopted repo is skipped rather than
failed. Its acceptance corpus is
[`iss-143`](../../../work/issues/resolved/iss-143-tagline-three-variant-drift.md),
the recorded three-variant tagline drift this check exists to catch.

## References

- Plugin command: [`commands/identity.md`](../../../../commands/identity.md)
- Spec: [`spc-19`](../../specs/closed/spc-19-your-repo-says-the-same-thing-about.md)
- Intent: [`itd-102`](../../intents/shipped/itd-102-your-repo-says-the-same-thing-about.md)
- Onboarding consumer: [`01-ahoy.md`](01-ahoy.md#preparing-a-repository-the-host-run-half-of-the-install)
- Conformance surface: [`16-lint.md`](16-lint.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd identity`

Sub-verbs: `abcd identity init`, `abcd identity render`.

Flags: none.

### `abcd identity init`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--file` | string |
| `--heading` | string |
| `--pitch` | string |
| `--tagline` | string |
| `--title` | string |

### `abcd identity render`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
