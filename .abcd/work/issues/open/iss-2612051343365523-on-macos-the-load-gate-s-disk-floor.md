---
schema_version: 1
id: "iss-2612051343365523"
slug: "on-macos-the-load-gate-s-disk-floor"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating preflight chains after a crash"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/disk_darwin.go"
remedy: "Keep the floor on statfs free space (conservative: a preflight writes gigabytes faster than macOS purges). When the floor holds a long run (a preflight or a drive), say why in the waiting line and act once, then look again. On darwin, if the purgeable figure would clear the floor, ask the system to thin local Time Machine snapshots (tmutil thinlocalsnapshots, the shortfall plus a margin, urgency 4). On Linux, which has no purgeable space, trim only abcd's own rebuildable stores (the Go build cache to its limit, merged clean worktrees) and never delete a snapshot. The person ruled on 5 December."
---

On macOS the load gate's disk floor reads free space through statfs, which does not count purgeable space (local Time Machine snapshots, caches, iCloud files). On 5 December the gate refused every gated test run at 11.5 GiB free against its 12 GiB floor while the volume held about 600 GB the system would purge on request, so preflights and builders stalled with the disk effectively free. Go builds never ask the system to purge, and the floor stops runs long before macOS purges on its own.

Added 23 December 2026: the drive's side (a lane handed back, or a fix round opened, because the gate refused for the disk) is now a record of its own, iss-2612231831480238, which holds the drive's wait. This record keeps how free space is read and the thinning of snapshots.

## Note, 24 December 2026, ninth round

Build the thinning only together with a hold (dcn-2612240840426726): a session or the person sets it with a reason and an end, and while it stands the gate thins nothing and names the hold in its refusal. A snapshot can hold the last copy of a file somebody still needs. At about 11 to 11.7 GiB free macOS dropped its oldest snapshot by itself, five hours early, and about 11 GiB came back (measured at 08:17 GMT on 24 December), so the floor of 12 GiB is close to where the system starts to help itself.
