---
schema_version: 1
id: "iss-2612280327527020"
slug: "release-runbook-keeps-a-catalog-window"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/release-gate/README.md"
remedy: "Rewrite both passages to what release.yml does."
resolution: "The runbook says what gate 5 accepts, that the catalog names the previous release until launch pin moves it, and that a pin naming another repository is refused before the tag; the help, the command page and the launch chapter say which pins pass and when a changed payload file is refused."
impact: internal
---

The release gate runbook says gate 5 holds the catalog to the digest the ship pinned, and that from the ship merge until the Release is published the catalog on main names a zip that is not there yet. The ship leaves the catalog on the previous release's archive, and launch pin moves it once the release is published, so there is no such window. The same passage says a pin naming another repository is refused after the tag, and the release run refuses it before the tag. The help of launch archive says the pin must name this archive, and the help, the command page and the launch chapter say the pin refuses any changed payload file, which a pin naming the previous release's archive does not.
