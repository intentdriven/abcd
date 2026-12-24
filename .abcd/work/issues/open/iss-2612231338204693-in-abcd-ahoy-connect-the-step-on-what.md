---
schema_version: 1
id: "iss-2612231338204693"
slug: "in-abcd-ahoy-connect-the-step-on-what"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/multi.go"
remedy: "In `MultiSelect` alone: pass it the roots, and where `SelectMode` says numbered, or raw mode is refused, ask in whole lines. Print the title and the numbered uses with their notes. Take numbers with commas, or an empty line for none; `back` goes back with the ticks kept; a number outside the list is refused with the range and asked again. In that mode, print what follows once, without waiting for a key. Let the refusal name `abcd ahoy connect <name> --use <list>`; that line is worth having even before the list. This does not cover `abcd experiment`. Test: with `ABCD_ACCESSIBLE=1`, `1,3` piped to `MultiSelect` over three options returns the first and third values and writes no escape sequence."
---

In `abcd ahoy connect`, the step on what the provider is used for draws the arrow-key list even where the numbered list is asked for (`ABCD_ACCESSIBLE`, `ACCESSIBLE`, `TERM=dumb`, `interview.list` numbered). Where the terminal refuses raw mode, the setup ends with exit 2 after the provider has been made; this is the rarer case. The provider stays set up with all that was written before this step, and only its uses are missing. `abcd ahoy connect <name> --use <list>` sets them later, and the refusal does not say so. `MultiSelect` (`ask/multi.go`) calls `PutList`, which goes straight to raw mode; only `Put` consults `SelectMode`. The brief's configuration chapter says that under `TERM=dumb` or a refused raw mode the list is numbered and the interview goes on. `abcd experiment`, in no release yet, has no numbered form at all: its lists take the same route. Related: itd-2612141858405723, a draft that plans whole-line forms for tick lists. Not older than the commits of 7 to 20 December 2026; out since v0.19.0. Read in the code; no test was run.
