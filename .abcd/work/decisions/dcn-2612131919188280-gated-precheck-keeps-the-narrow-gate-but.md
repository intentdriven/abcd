---
id: dcn-2612131919188280
slug: gated-precheck-keeps-the-narrow-gate-but
date: 2026-12-13
on_auto: true
---
2026-12-13 — Gated precheck keeps the narrow gate but must stay short enough for a drive lane's ten-minute command (facilitator-on-auto, iss-2612131723222298): routing precheck's audit lines through the gate as 27 one-package narrow runs, each followed by the gate's 30-second settle, made precheck take well past its old four to six minutes. So precheck packs its audit packages into narrow runs of up to the narrow bound of three packages each, merging -run filters where they are compatible and keeping a package alone where they are not, and the settle between one precheck's own consecutive runs is skipped while the gate still checks load and memory before each admission. A heavy machine still holds precheck at the gate; an idle one runs it in about the time it took ungated. The run is measured on this machine before landing; if an idle precheck still exceeds the lane's limit, the lane's definition of done is revisited in a follow-up rather than the gate being bypassed. Grounds: dcn-2610180720376153 (one weighted pool, no second pool), AGENTS.md's drive-lane definition of done.
