---
schema_version: 1
id: "iss-2612131638247122"
slug: "abcd-version-names-two-different-plugin"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/vintage.go"
remedy: "Keep the ruling of iss-2611251806207803: a root found through ABCD_PLUGIN_ROOT, CLAUDE_PLUGIN_ROOT or the binary's own folder is still judged against its own plugin.json. Only where the root comes from the path-entry record (the PATH copy run outside any plugin root) does the staleness line judge the installed user-scope root the installed-plugins record names, the one the copies list shows: re-record the path entry's plugin_root whenever it differs from that root (on every abcd update, and when abcd --version reads the two), not only when abcd itself moved the copy, and have abcd --version name the root it judged, so the two lines cannot disagree."
refines: [iss-2610241228359748]
---

abcd --version names two different plugin versions in one output. Right after the update on 13 Dec 2026, abcd --version said its staleness differs from the plugin manifest (v0.18.2), while its copies list showed the user-scope plugin at v0.18.3. The staleness line takes its reference from the manifest of whichever plugin root resolvePluginRoot finds (rootReference in internal/core/ahoy/vintage.go; the ladder in internal/core/ahoy/store.go), while the copies list reads the host's installed-plugins record (plugins/installed_plugins.json, internal/core/copies/copies.go), so the two can read different roots. Which rung answered is unconfirmed; the likely one, run from a terminal, is the last, the path-entry record's plugin_root, which RefreshPathEntryDigest (internal/core/ahoy/owned_copy.go) deliberately keeps when abcd update swaps the binary, so the new binary still judged itself against the older root (v0.18.2); a stale CLAUDE_PLUGIN_ROOT from a session started before the update would give the same answer. Checking the path-entry record's plugin_root after an update tells the two apart. Related, not a duplicate: iss-2610241228359748 (which abcd runs when several copies are installed). It also bears on iss-2611251806207803 (resolved), which ruled that a plugin root is judged against its own plugin.json; the remedy keeps that ruling.
