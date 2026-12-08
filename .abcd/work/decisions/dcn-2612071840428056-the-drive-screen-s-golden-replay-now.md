---
id: dcn-2612071840428056
slug: the-drive-screen-s-golden-replay-now
date: 2026-12-07
on_auto: true
---
2026-12-07 — The drive screen's golden replay now sends the whole drive's output to the virtual terminal from the start, so the plan, the resume line, the logo, the header and the approval line stand above the region as a person sees them, and the four inline goldens are regenerated with the region at the window's foot under them. Three test-side changes follow from it. First, the replay gives --until 2030-01-01T00:00:00Z, so the resume line is the same on every run; the default end reads the wall clock. Second, driveTerminalEnv clears COLORTERM, so the colour depth is TERM's alone, as on CI, and a truecolor terminal the tests run in no longer changes what is drawn. Third, vttest gains a Palette option that accepts the 256-colour and truecolor codes and the background codes; the replay sets it only until the screen is made, so the region is still held to the sixteen foreground codes. The wrap check now counts only rows wrapped after the screen was made. Lines printed before the region wrap the way a terminal wraps any scrolling text: at 80 columns the resume line, with its command, runs to two rows. Shortening that line is a separate change. To reverse: drop the baseline and the Palette option, and route the start to a buffer again.
