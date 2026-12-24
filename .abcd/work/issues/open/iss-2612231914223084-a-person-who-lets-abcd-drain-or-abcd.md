---
schema_version: 1
id: "iss-2612231914223084"
slug: "a-person-who-lets-abcd-drain-or-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/foundat.go"
remedy: "1. With a slash, no space or comma, also allow letters of any script and `[ ] ( ) $ ~ # = & !`; `* ? { }` stay words, and so does a value starting with `~/` or with `$NAME/`. 2. With a space or comma, only an existing regular file of exactly that name (case too) makes a path. 3. `issueFootprint` also asks `claim.ValidFootprintPath`, handing back on no. 4. `commands/drain.md`: a `Can fix` issue whose `found_at` names no path is still handed back. Lone names stay. Tests, failing first: bracketed paths read without the file, spaced ones only with it; `internal (capture, lint)` and `~/.abcd.noindex/worktrees/` stay words; `--skip` of a folder holds such an issue."
---

A person who lets `abcd drain` or `abcd build <iss-N>` fix an issue in a file such as `app/blog/[slug]/page.tsx` gets it handed back, or refused, with advice to give it a `found_at` naming the file, which the record already does. `foundAtPathIn` takes a value holding brackets, parentheses, a space or an umlaut for a place in words, even where the file exists. `abcd drain --dry-run` counts such an issue as one it can fix. The hand-back and refusal happen only with a remote named origin. `abcd drain --skip <path>` does not hold such an issue either, since `skipOf` reads the same path; without origin the drain then works it. First releases: v0.14.2 (drain), v0.15.0 (build). The pattern was run and a dry run seen; the rest was read. iss-2611190625535337 fixed the neighbouring case of a lone root name.

Added 24 December 2026, from a comparison of all the open records with each other: This lets lanes start on bracketed paths, and a review finding on such a path can still be lost at the fix-round cap (iss-2612231914219939). Build step 1 of that record first or in the same change. Test: in a lane on app/blog/[slug]/page.tsx, a [critical] finding on that file, nested under a minor one, holds the lane at the cap.
