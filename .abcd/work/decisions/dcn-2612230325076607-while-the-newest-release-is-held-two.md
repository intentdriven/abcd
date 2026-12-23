---
id: dcn-2612230325076607
slug: while-the-newest-release-is-held-two
date: 2026-12-23
on_auto: true
---
2026-12-23 — While the newest release is held, two edges of abcd update stay as they are (found while building iss-2612230109231012). First, a bare abcd update with a binary behind the latest release is held when the plugin catalogue names a LATER release than the latest one, as it is when the catalogue is behind: that state means the later release was withdrawn or is being re-pointed, the host's plugin update would install the later one and part the plugin from the binary, and the hold names both releases, so holding is the safe side; no record is kept for it, because the copies do not wait for that catalogue. A release the person names still installs. Second, the update an unattended drive makes of its own binary reads no plugin catalogue and so keeps no hold: with no record the notices give the plain step, the first abcd update the person runs meets the hold and records it, and every notice after that says what the copies wait for. Reverse the first by letting a bare run past a catalogue that is ahead, as a named release passes it; reverse the second by having the drive's update read the catalogue once after it swaps.
