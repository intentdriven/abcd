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
remedy: "Redraw both screens to the drain dry-run layout within 52 columns: blank line, abcd decide with reviewed in grey, blank line; the decision's id, then its one-line title (reversal 3 of 4, what it lifts) and a grey Reversible / held for you line, with the full text behind --show; the key line ESC cancel then the short challenge from iss-2612162212260030, dropping typed-ahead keys; the receipt as a tick line (Marked reviewed) with grey context under it, no path, author or timestamp (those go to --json), and one Run line naming the next held decision when another is waiting."
blocked_by: [iss-2612162212260030]
---

abcd decide --reviewed draws its confirmation and receipt as plain wrapped prose that breaks the CLI output style: no blank line and abcd decide header with a grey mode, the decision's whole text (record ids, a code path, two hundred words) dumped as one wrapped paragraph, a long prompt sentence, and a receipt carrying a repo path, the git author and a raw UTC timestamp beside a dash-joined title line. Seen on 16 Dec while the facilitator marked the four held reversals for itd-2612161234177016.
