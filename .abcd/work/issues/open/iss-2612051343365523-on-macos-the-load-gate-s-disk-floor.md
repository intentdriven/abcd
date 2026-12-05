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
remedy: "Keep the floor on statfs free space, which is deliberately conservative: a preflight writes gigabytes faster than macOS purges, so counting purgeable space as free could let a run fill the disk midway. When the floor holds a run, read the volume's purgeable figure on darwin and, if purgeable space would clear the floor, say so in the waiting line and name tmutil thinlocalsnapshots as the person's step. The person ruled for the conservative floor on 5 December."
---

On macOS the load gate's disk floor reads free space through statfs, which does not count purgeable space (local Time Machine snapshots, caches, iCloud files). On 5 December the gate refused every gated test run at 11.5 GiB free against its 12 GiB floor while the volume held about 600 GB the system would purge on request, so preflights and builders stalled with the disk effectively free. Go builds never ask the system to purge, and the floor stops runs long before macOS purges on its own.
