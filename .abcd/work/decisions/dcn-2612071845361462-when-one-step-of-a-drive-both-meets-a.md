---
id: dcn-2612071845361462
slug: when-one-step-of-a-drive-both-meets-a
date: 2026-12-07
on_auto: true
---
2026-12-07 — When one step of a drive both meets a refused login and finds the run's state changed, unread or its output unsaved, the drive now puts the stop mark first, and then still prints the login line. Before, the login return came first, so the stop mark on the changed run was dropped and a later drive or step could go on from a forged state. The mark protects the run. The login line only tells the person to log in again, so the mark takes the end's reason, and the person still sees both lines. A test confirmed the mark was missing before this fix. To reverse: move the login check back above the state-change check in driveLane.
