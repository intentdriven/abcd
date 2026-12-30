---
schema_version: 1
id: "iss-2612231338048718"
slug: "when-the-maintainer-forgets-abcd-launch"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/archive.go"
remedy: "Show it on the status board alone, in both views. Add `CatalogPinOwed` beside `pinnedRelease`, returning the newest release tag and the pinned release when the pin is older. Newest means the highest of `GitExistingTags`, not `CHANGELOG.md`. Read the catalogue, capped, from the default branch as last fetched (`gitutil.DefaultRef`, else `HEAD`), never the working tree: users read the default branch, and an older branch would report a landed pin as owed. Board line: `v0.20.0 is tagged, but plugin updates still give v0.19.1`, then `once it is published: abcd launch pin --tag v0.20.0, then land the change`. Add one sentence each to `commands/launch.md` step 7, `commands/abcd.md` and `04-launch.md`. Silent with no tag, no declared plugin archive, no archive pin, or an unmanaged repository. A failed read goes to stderr. Left out: a refusing row in preview and cut, which speaks only at the next cut, and a nightly check, which serves abcd alone. Test: `TestCatalogPinOwed`, tags v1.0.0 and v1.1.0, default branch pinning v1.0.0, wants v1.1.0 owed."
deferred_after: v0.19.1
deferral_reason: "The session that cuts this release has been told to run abcd launch pin by hand right after the publish (step 7 of commands/launch.md), land it, and check the catalogue on the default branch. Until that lands, plugin updates still give v0.19.1, and copies on PATH that carry the hold wait too. The line on the status board is new work and is built after this release."
---

When the maintainer forgets `abcd launch pin` after a release, neither documented update command delivers that release, so a security fix in it would not arrive either, and users are told to wait for a step nobody is doing. It happened at v0.19.1: the pin landed 5 days 19 hours after the tag, on 23 December. Existing plugin installs, and the binary their hooks run, stayed at v0.19.0. A PATH copy at v0.19.0 still took the new binary. The hold first shipped in v0.19.1, so PATH copies are held only from the next release on. The hold says the release is out but its plugin catalogue is not yet, and to run `abcd update` once `.claude-plugin/marketplace.json` names it. It does not name the terminal installer, which helps the PATH copy only. The reminders were all in the tagged tree: the ship report, step 7 of `commands/launch.md`, its list of what usually follows and `next.go`. None looks at the state afterwards. The committed test `TestCommittedTreeSatisfiesDevPolarity` stops the next cut before its push, so the gap is the time between. Only repositories that publish a plugin archive are concerned. Related: iss-2612131638226039.

## Deferral 2026-12-23

Deferred past v0.19.1: The session that cuts this release has been told to run abcd launch pin by hand right after the publish (step 7 of commands/launch.md), land it, and check the catalogue on the default branch. Until that lands, plugin updates still give v0.19.1, and copies on PATH that carry the hold wait too. The line on the status board is new work and is built after this release.

Added 24 December 2026: Build only the line on the bare board: `abcd status` and the prompt block say it already (iss-2612222305158750). Take the answer from `readPinOwed` in `internal/core/claim/pinowed.go`, exported, and keep its rule: only a version that the default branch's changelog dates and that has a tag counts. Add no `CatalogPinOwed` and no second wording.

Minor since 24 December 2026 (dcn-2612240935033404): `abcd status` and the status at each prompt name an owed pin since v0.19.2, so only the line on the bare board is left.

## The pin is a landing of its own, 28 December 2026

The gap is there after every release, forgotten or not, because `abcd launch pin` is a separate landing: a branch, a full test run and two reviews for a change of two lines in `.claude-plugin/marketplace.json` (the v0.19.2 pin, commit 08c57cefe9, two lines added and two removed). Until it lands, plugin users get the older version although the newer one is published. The v0.19.2 tag was made at 09:37 UTC on 24 December and its pin merged at 12:43. A line on the board makes an owed pin seen and does not shorten that; iss-2612040956085416 (resolved) had proposed that the release run itself write the entry once the archive is up.
