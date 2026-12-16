---
schema_version: 1
id: "iss-2612162213098870"
slug: "abcd-decide-reviewed-draws-its"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "facilitator marking held reversals for itd-2612161234177016"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/decide.md"
remedy: "Redraw to the house layout and colours (mock under the Decide reviewed design lab). Bare abcd decide --reviewed walks every decision held for the person, oldest first, each decision drawn in place of the last, the cursor hidden: a yellow Held for you with N of M in red, the title after a red New, a red Reverses with the earlier decision id and its date in brackets in grey beside it, then that decision in plain words, grey Before and After lines; keys ESC keep decision (the earlier rule stands, the verdict iss-2612162232239900 adds; a single decision reads ESC cancel), f full text (ESC back inside it), and type <code> to change, a fresh four-digit code per decision whose digits turn yellow as typed, then ENTER accept change (ignored for 300 ms). Each answer is kept as a line naming the earlier decision, <id> changed in green or <id> kept in yellow; nothing is written until a closing confirmation, drawn in place of the last decision, lists those lines with ESC cancel all and ENTER save N answers; ESC there writes nothing. It ends with Saved N answers and, when any earlier rule was kept, a yellow count of them, a grey line that the plan relying on them is checked again, and one Run line naming the readiness command for that intent. abcd decide --reviewed <id> still marks one. Path, author and time go to --json."
blocked_by: [iss-2612162212260030, iss-2612162232239900]
---

abcd decide --reviewed draws its confirmation and receipt as plain wrapped prose that breaks the CLI output style: no blank line and abcd decide header with a grey mode, the decision's whole text (record ids, a code path, two hundred words) dumped as one wrapped paragraph, a long prompt sentence, and a receipt carrying a repo path, the git author and a raw UTC timestamp beside a dash-joined title line. Seen on 16 Dec while the facilitator marked the four held reversals for itd-2612161234177016.
