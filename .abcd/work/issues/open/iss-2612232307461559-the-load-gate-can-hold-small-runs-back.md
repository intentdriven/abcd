---
schema_version: 1
id: "iss-2612232307461559"
slug: "the-load-gate-can-hold-small-runs-back"
severity: "minor"
category: "observation"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Record processor use beside the load figure when the gate refuses. Where the processors have been mostly idle over several looks, and every other limit of the gate still passes, the memory floor first, admit one small run, and no second while it runs; tests give the gate a high load with idle processors, and the same with memory under its floor. This is one part of iss-2610161756384596, which asks for admission by measured resources."
---

The load gate can hold small runs back on a load figure that is not work. On 23 December 2026 at 21:21 the one-minute load read 107 with one full run going and 94 per cent of memory free (read once), and this was put down mostly to macOS background processes standing in the run queue while using no processor time (reported). The gate counts them, so it stopped small runs that the computer could have carried. Any project using the load gate on macOS may meet it. iss-2610161756384596 asks for admission by measured resources and already notes that the gate must tell its own load from the machine's; this record is about the one small run that could go meanwhile.
