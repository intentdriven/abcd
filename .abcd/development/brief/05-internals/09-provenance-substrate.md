# Provenance / Licence Substrate

A separable plumbing layer used by both `/abcd:library ingest` (per itd-36) and `/abcd:loot` (a draft intent, itd-26). Owns: licence detection, citation generation, source-hash registry, the restrictive-licence publish gate (per adr-28 the gate's consumer is the lifeboat `/abcd:disembark`; the gate is not built yet, because disembark packs no memory — see § 4).

## Why it exists as a separate component doc

Without explicit separation, the failure mode is: memory ingest ships with a "temporary" licence layer that itd-26's later verb has to retrofit. The substrate spec is **separable** — designed before either consumer ships, with both consumers calling into the spec'd surface. itd-26 stays a draft (verb is the user moment); the substrate is pulled forward alongside itd-36 (because memory ingest needs it).

Two consumers, distinct verbs, one substrate (per the surface-vs-substrate principle established in idea-1 R4):

- **`/abcd:library ingest`** (itd-36) — knowledge upstreams.
- **`/abcd:loot`** (a draft intent, itd-26) — code vendoring.

User moments differ; underlying licence-tracking machinery is the same.

## 1. Licence detection

**SPDX identifier extraction** from declared sources where present. Priority order (first match wins — canonical, implemented by `memory.detectLicence` in `internal/core/memory/provenance.go`):

1. Source has SPDX header in file content (`SPDX-License-Identifier: <id>`) → extract
2. Source root has a `package.json` manifest declaring a `license` field → extract (no TOML manifest is parsed, so `Cargo.toml` and `pyproject.toml` are not read)
3. Source has a `LICENSE`, `LICENCE`, `LICENSE.md`, `LICENCE.md`, `LICENSE.txt` or `LICENCE.txt` file at the source root → parse for SPDX-ID (tag scan + exact-ID first line; no fuzzy full-text matching)
4. HTTP source has `License:` HTTP header (rare) → extract
5. None of the above → mark as `unknown` (explicit; never inferred)

Steps 2–3 run only when the detector is given a `sourceRoot` directory (`detectLicence(text, sourceRoot, httpHeaders)`). **Substrate capability vs memory-ingest behaviour:** memory ingest of a single local file or URL passes no `sourceRoot`, so it detects only the content SPDX header + HTTP `License:` header; a consumer with a source directory (loot) enables the manifest/LICENSE steps.

A single identifier is matched case-insensitively and stored in canonical SPDX casing via a small local canonical-ID map of six ids (`MIT`, `Apache-2.0`, `BSD-3-Clause`, `GPL-3.0`, `AGPL-3.0`, `CC-BY-4.0`); an ID outside the map is stored verbatim and treated as not restrictive. Its `unrecognised` class is computed and neither stored nor reported: Detection keeps only whether the expression classifies as `restrictive` (`LicenceDetection.Restrictive`). Compound expressions (`MIT OR Apache-2.0`, `... WITH <exception>`) are stored verbatim, never split; `classifyLicenceExpression` is the single classifier (`permissive | restrictive | unknown | unrecognised` — any restrictive token anywhere makes the expression restrictive) that the publish-gate policy layers on top of.

**`unknown` is acceptable but must be explicit.** The substrate never silently labels an unknown licence as a permissive default. Lint code `ML001` (the predecessor store's lint spec — the substrate writes `licence: unknown`; the lint reads it) blocks on missing licence field; an `unknown` value passes the lint, and `/abcd:library lint` reports nothing for it. Surfacing it there for human review is a design target, as is a `/abcd:loot lint` (itd-26, a draft).

## 2. Citation generation

Consistent format across code-vendoring and knowledge-ingest:

```yaml
citation:
  type: <code | knowledge>
  origin: "<URL or local path>"
  author: "<author or repo owner>"
  title: "<title>"
  year: <YYYY>
  commit_sha: <sha>      # for code (loot)
  ingested_at: YYYY-MM-DD
  ingested_by: "<abcd command + flags>"
```

Citation is read-only after creation; updates require a new ingest pass: `/abcd:library ingest <path-or-https-url>` run again on the source, which takes no reingest flag (`/abcd:loot`, a draft intent, has no verb). A reingest of changed content produces a new hash → a new registry entry; a reingest of identical content is a registry hit (counters bump, see § 3) — neither overwrites the prior citation.

## 3. Source-hash registry

`.abcd/memory/.sources_index.json` — DURABLE source metadata, only PARTIALLY regenerable (ADR-13; this supersedes the blanket "regenerable" classification of [`04-universal-patterns.md § 8`](04-universal-patterns.md#8-artefact-lifecycle-taxonomy) for this file): fields about a DISCARDED original (`source_token_count`, `token_count_version`) cannot be rebuilt by crawling the retained pages, so the registry is authoritative for them; only the crawl-derivable subset (the `source_hash` set) is fingerprint-validated against the pages. The key is `sha256(normalised-source-text)` (line endings + trailing whitespace normalised before encoding).

```json
{
  "<sha256-of-normalised-source-text>": {
    "origin": "<URL or path>",
    "licence": "<SPDX-ID|expression|unknown>",
    "source_token_count": <int>,
    "token_count_version": <int>,
    "ingest_count": <int>,
    "first_ingest": "YYYY-MM-DD",
    "last_ingest": "YYYY-MM-DD",
    "consumers": {
      "memory": {
        "class": "<source.class enum value>",
        "citation": { },
        "ingested_at": "YYYY-MM-DD",
        "pages": ["<type>_<domain>_<slug>.md"]
      },
      "loot": { }
    }
  }
}
```

**Why per-content-hash, not per-URL.** Two URLs may serve the same content; same URL may serve different content over time. Hash is the stable identity. Re-ingest of the same content produces same hash → updates `last_ingest` + bumps `ingest_count`; does NOT add a duplicate entry and never drops the durable `source_token_count`/`token_count_version` fields.

**Cross-consumer sharing:** memory ingest and loot share one `sources_index.json`. Shared fields (`origin`, `licence`, `source_token_count`, `token_count_version`, counters) live at the top level of each hash entry; a `consumers` map holds one key per producing verb (`memory`, `loot`), each carrying its OWN `class`/`citation`/`ingested_at`/`pages`. A source that is loot-vendored (code) AND memory-ingested (documentation/notes about that code) yields ONE entry with BOTH keys present — memory never inherits loot's citation, and vice versa. The per-consumer `pages` list lets a re-ingest registry hit name its memory pages without a crawl. Every leaf a memory write introduces into this file (an origin, a licence, a consumer's citation) passes through the store redactor before it is written, and so does every KEY it introduces — a key carrying a secret span is refused rather than rewritten, since renaming a key renames the field the reader looks up. The one exclusion is each consumer's `pages` list: those are page filenames the store RESOLVES (an unnamed page is pruned), their charset is already bounded by the page-name grammar, and rewriting one would unlink a file that keeps its real name. `/abcd:library lint` scans the file as stored (`MR001`).

## 4. Restrictive-licence publish gate (lifeboat consumer; not built yet)

Per adr-28, the restrictive-licence gate of the predecessor store's write-core spec is **NOT** the `/abcd:launch` payload's gate. The launch payload manifest (see [`04-launch.md § 2`](../04-surfaces/04-launch.md#2-curated-release-artefact-default-deny)) excludes the entire `.abcd/` namespace — including `.abcd/memory/**` — **wholesale**, so nothing the gate evaluates is ever in the launch publish walk. The gate's real consumer is the **lifeboat** (`/abcd:disembark`), the surface designed to publish curated project memory/provenance (adr-35). No such gate exists yet, because disembark packs no memory (iss-2609211905347458; the shipped pack is `02-disembark.md § 5`); the launch preview (`/abcd:launch --dry-run`) renders no verdict of it, and launch enforces none over files it excludes. The exact verbatim `.abcd/memory/` lifeboat payload (if any) is deferred to the disembark spec that wires the packer.

The rows below are the gate's design; none of them is built yet. The gate's substrate integration (consumed by the lifeboat, not launch):

| Gate | Behaviour |
|---|---|
| **`.abcd/memory/sources/` allowlist** | Default-deny. Refuses to surface any file under this path to the gate unless `.abcd/launch-allowlist.json` explicitly names it. Per § 4 of `07-memory.md`. This JSON allowlist re-includes files into the gate's *own evaluation input*, never into the launch publish payload (adr-28 — distinct from the `.abcd/launch.allow` payload-promotion override). |
| **Restrictive-licence detection in the gated payload** | If any file the gate evaluates has a citation with `licence` flagged as restrictive (GPL, AGPL, proprietary, NDA-marked), the gate refuses. The consumer (lifeboat) overrides via `--accept-licence-risk` (logged; never silent). |
| **Unknown-licence detection in the gated payload** | If any gated file has `licence: unknown`, the gate warns (does not block). Surfaces the file path + origin so the user can resolve before publish. |

**The gate consumes the registry; it does not maintain it.** Maintenance is the job of memory ingest + loot (the producers).

## 5. Acceptance criteria (Given-When-Then, per itd-1)

Lint codes referenced below (`ML*`, `MQ*`) ship with the predecessor store's lint spec (the write/lint split, ADR-13) — the write core's substrate writes `licence: unknown` explicitly; the lint reads it. Both were specified in a predecessor store whose spc ids collide with live ones here (`04-surfaces/07-library.md`); the itd-36 delivery record in this store is spc-2609211905174684.

- **Given** an external source with a declared SPDX licence visible to the detector (an in-file `SPDX-License-Identifier:` header; or a `LICENSE` file / package manifest when the ingest provides a `sourceRoot` — see § 1), **when** the user runs `/abcd:library ingest <path>`, **then** the resulting memory page(s) carry `source.licence: <spdx-id>` AND a registry entry exists at `.abcd/memory/.sources_index.json[<sha256>]` whose `consumers` map contains the `memory` key.
- **Given** an external source with no declared licence, **when** ingest runs, **then** the page carries `source.licence: unknown` (explicit) AND lint code `ML001` does NOT fire (unknown is acceptable; missing-field would be the violation).
- **Given** the same source content ingested by both `/abcd:library ingest` (as documentation) and `/abcd:loot` (as code), **when** both have run, **then** the registry has ONE entry with `ingest_count: 2` whose `consumers` map holds BOTH the `memory` and `loot` keys, each with its own `class`/`citation`/`ingested_at`/`pages`.
- **Given** a gated payload (the lifeboat consumer's, per adr-28 — NOT the launch publish payload) includes a file with `citation.licence: GPL-3.0` AND the project is being published as MIT, **when** the gate runs, **then** it refuses with a licence-mismatch error AND lists the offending file + its citation. Override via `--accept-licence-risk` logs the override. (The gate is not built yet; the launch dry-run renders no verdict of it.)
- **Given** itd-36 ships with the substrate but itd-26 hasn't shipped, **when** the substrate code is exercised, **then** all citation/licence/registry behaviour works for memory ingest AND the substrate is verified to handle the loot-future case via mock invocations in test fixtures (substrate is separable; memory ingest doesn't depend on loot existing).

## 6. Composition with adjacent surfaces

- **`internal/core/memory` adapter** (design target, not built; [`02-adapters.md`](02-adapters.md)) is to read vendor session memory and write session-memory-class pages. It is not to consume the provenance substrate (session memory is internal, not external).
- **`/abcd:library ingest`** (this substrate's primary consumer) consumes for: licence detection on every external source, citation generation on every page, registry update on every ingest.
- **`/abcd:loot`** (the later consumer) consumes for: licence detection on vendored repos, citation generation in `.abcd/development/loot/<source>.md`, registry update on every vendor pass.
- **`/abcd:disembark` (lifeboat)** is the gate's real consumer (adr-28): it would read the registry for restrictive-licence enforcement over the curated memory/provenance it is designed to publish, and would not write to it. The gate is not built yet, because disembark packs no memory (iss-2609211905347458) — `/abcd:launch` excludes `.abcd/` wholesale and is not the gate's consumer (the launch dry-run renders no verdict of it either).

## 7. Ship gate

The substrate ships alongside itd-36. The `ML*`/`MQ*` lint family is NOT part of this gate — those codes ship with the predecessor store's lint spec; the substrate only writes explicit licence values (including `unknown`) for that lint to read. Acceptance is verified by:

1. Memory ingest of three real external sources (one with SPDX licence declared, one with `unknown`, one with restrictive licence) producing correct frontmatter + registry entries.
2. Gate refusal on a gated payload containing a restrictive-licence-tagged file (mock fixture) — the lifeboat consumer's gate, not built yet (adr-28).
3. Mock loot invocation against a stub URL writes correctly to the same registry, demonstrating substrate separability.

## References

- [`07-memory.md`](07-memory.md) — primary consumer of this substrate
- [`02-adapters.md`](02-adapters.md) — the adapter seam model (provenance substrate is NOT a seam; it's a flat library used by ingest + loot)
- [`04-universal-patterns.md § 8`](04-universal-patterns.md#8-artefact-lifecycle-taxonomy) — the lifecycle taxonomy; its blanket "regenerable" class does not hold for the source-hash registry, which is only partially regenerable (ADR-13, § 3)
- [`itd-26-loot-oss-vendor.md`](../../intents/drafts/itd-26-loot-oss-vendor.md) — the later consumer; the verb is a draft intent, and the substrate ships ahead of it
