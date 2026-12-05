---
id: spc-2612041813091955
slug: keep-every-abcd-copy-current
intent: itd-2611251834407931
origin: researcher-authored
production_mode: hand-written
---
# keep-every-abcd-copy-current

## Summary

Delivers itd-2611251834407931 as widened by dcn-2612041806159538 and dcn-2612041812481804. A new transport-agnostic core package, `internal/core/copies`, takes what the front door resolved (the host's configuration folder, the project folders, the plugin root a hook is handed, the running executable and its version, the first `abcd` on the command path, the source build and the dogfood build) and reads the rest from disk: the host's `plugins/installed_plugins.json`, each recorded root's `.claude-plugin/plugin.json`, a root's binary's build revision matched against the revisions whose release is known (the running binary, the download records). It returns one inventory: each copy with what it is, its version, a mark on the one answering, whether it takes part in the comparison of releases, what could not be read, and the copies' verdict (agree, differ, or partial). The leveling half is pure too: `copies.Level` plans one host command per plugin copy that differs from the release `abcd update` took, and `copies.Verify` compares a second read of the host record with the plan. `ahoy.CopySources` resolves the inputs through the ladders abcd already has (the plugin-root ladder, the PATH scan, `dogfood.Resolve`, `abcdrepo.CheckoutBuildRel`), so no surface grows a second notion of where a copy lives.

The surfaces render it: `abcd ahoy` lists the copies under its version block (and `--json` carries the same list and count); the session-start hook shows the person one line, as the host's `systemMessage`, when the copy answering is older than another installed copy or the project copy is older than the user copy, naming `abcd update`; the bare board names the copy answering and its version under its label, with `! Plugin copies differ` and a grey `abcd update` when they differ; the prompt hook's title carries the version suffix while the register keeps the bare name; and `abcd update` runs `claude plugin update <id> --scope <scope>` for each plugin copy that differs, after the person's yes, then reads the host record again. The vintage comparison now judges a plugin root against its own manifest, whatever plugin data folder the environment names (iss-2611251806207803).

The host's scoped command was read from the installed host's help on 4 Dec 2026 (host 2.1.336), receipt in the local tier at `.abcd/.work.local/receipts/2026-12-04-host-plugin-update-help.txt`.

## Footprint

- packages: internal/core/copies, internal/core/ahoy, internal/core/board, internal/core/sessionname, internal/surface/cli
- tests: internal/core/copies, internal/core/ahoy, internal/core/board, internal/core/sessionname, internal/surface/cli

## Steps

1. The inventory and the leveling plan in core, with the vintage reference fixed
   - packages: internal/core/copies, internal/core/ahoy
   - tests: internal/core/copies, internal/core/ahoy
2. ahoy, the board, the session-start line and the session title
   - needs: 1
   - packages: internal/core/board, internal/core/sessionname, internal/surface/cli
   - tests: internal/core/board, internal/surface/cli
3. abcd update and abcd --version name and level the copies, on the redesigned receipt
   - needs: 1
   - packages: internal/surface/cli
   - tests: internal/surface/cli
