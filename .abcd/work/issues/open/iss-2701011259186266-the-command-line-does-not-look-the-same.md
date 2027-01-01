---
schema_version: 1
id: "iss-2701011259186266"
slug: "the-command-line-does-not-look-the-same"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "a ruling of the product thinker on the terminal look"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/banner.go"
remedy: "Draw the shared opening, logo included, on five screens, the refusal of a mistyped first word among them, and have those drawn examples approved before anything is built; then add the opening to the renderer that exists (internal/surface/cli/summary) and send each screen through it, leaving piped, hook and --json output undecorated and NO_COLOR obeyed (adr-49)"
---

Screens in a terminal differ in how much of abcd's look they carry. A ruling of the product thinker (dcn-2701011400122390) asks for one look throughout: wherever a person reads abcd at a terminal, it is coloured and shows the logo. At present the logo appears in one place, bare `abcd`, through writeBanner in internal/surface/cli/banner.go, which has a single caller. A summary such as `abcd capture` or `abcd lint` gets colour and a bold heading and stops there, and a refusal gets none of the three. internal/livery already holds smaller drawings of the logo; the compact one is a grid 15 wide and 3 high. The limits of adr-49 stay: decoration is for an interactive terminal alone, what goes to a pipe, a hook or --json carries none, and NO_COLOR is obeyed. One of the screens concerned is the refusal of a mistyped first word (iss-2701011259026697).

Two decisions on the output style already stand, and the ruling changes something in each. dcn-2612041820493513 fixes how every output opens (an empty line, the title with its mode in grey, another empty line), names one renderer, internal/surface/cli/summary, and holds the output to 52 columns: the opening now has to carry the logo as well, drawn by that renderer and inside that width. dcn-2612071542147209 applies the style to every command's default text output and calls a departure a defect: the one look now reaches every screen a person sees in a terminal, refusals and other screens that are not a command's ordinary output among them.

Whoever builds this also meets the drive's screen. dcn-2612030700483117 rules how a logo is drawn there after the yes, while the drain chapter of the brief (.abcd/development/brief/04-surfaces/35-drain.md) says that none stands above the drive's header or board. Both have to be settled against the ruling.
