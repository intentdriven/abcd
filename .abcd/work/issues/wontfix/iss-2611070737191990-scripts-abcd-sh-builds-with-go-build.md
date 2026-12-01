---
schema_version: 1
id: "iss-2611070737191990"
slug: "scripts-abcd-sh-builds-with-go-build"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "follow-up list from a release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/abcd.sh"
remedy: "Pass -trimpath in scripts/abcd.sh and the narrow-run template, then delete the default-branch Go cache in CI so the nightly saves it in the new form."
wontfix_reason: "Duplicate of iss-2611062218023630, fixed in 8abba6b and first released in v0.17.0: scripts/abcd.sh and the narrow runs carry -trimpath at 6f268a0. Its one extra step, deleting CI's default-branch Go cache, is no longer needed: setup-go keys that cache on the toolchain and go.sum, and both have changed since 8abba6b (the go directive moved to 1.27.4 on 2026-11-22 and go.sum last changed on 2026-11-25), so the nightly has saved the cache in the new form."
duplicates: [iss-2611062218023630]
---

scripts/abcd.sh builds with go build -buildvcs=false but without -trimpath, so the same source in a second checkout gets its own build-cache entries; the preflight reuse stage already uses -trimpath. Builders' narrow runs behave the same, and a second checkout's build took 170 MiB and 6 s against 1.9 MiB and 1 s with the flag.

## Grounds

- declined: Duplicate of iss-2611062218023630, fixed in 8abba6b and first released in v0.17.0: scripts/abcd.sh and the narrow runs carry -trimpath at 6f268a0. Its one extra step, deleting CI's default-branch Go cache, is no longer needed: setup-go keys that cache on the toolchain and go.sum, and both have changed since 8abba6b (the go directive moved to 1.27.4 on 2026-11-22 and go.sum last changed on 2026-11-25), so the nightly has saved the cache in the new form.
