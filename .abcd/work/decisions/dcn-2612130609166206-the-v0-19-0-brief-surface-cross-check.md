---
id: dcn-2612130609166206
slug: the-v0-19-0-brief-surface-cross-check
date: 2026-12-13
door: two-way
risk: low
reverse: "run the unchanged pinned chapters too before the receipt is recorded"
files: [".abcd/development/release-gate/manifest.json"]
on_auto: true
---
2026-12-13 — The v0.19.0 brief/surface cross-check (full tier, breaking cut) runs Direction A on the 20 pinned brief chapters changed since v0.18.3 (44-needs among them, added to the manifest with the needs command), in four groups on Opus 5.5, over an exact export of the roll commit with the binary built from it, and Direction B over the five surfaces once on Sonnet 5.5; the 31 unchanged pinned chapters stand on the v0.18.3 run (dcn-2612110448462605). The docs-currency review runs on Opus 5.5 in two passes: user-facing lines changed since v0.18.3 in commands/, docs/, README.md and agents/, then the 0.19.0 changelog section and RELEASE.md. Grounds: the manifest's promptHash is unchanged and its only change since v0.18.3 adds the needs chapter and command, which this run reads; Fable credit is out until 16 Dec, so the reviewers are Opus and Sonnet; an unchanged chapter re-read against an unchanged surface finds only what the last run found; a pre-cut Sonnet cross-check at 72731762b already fed its fixes into #2100.
