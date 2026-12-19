---
schema_version: 1
id: "iss-2612160134088532"
slug: "an-unset-output-limit-cuts-a-local-model"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "fixing iss-2612160104546713"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "In the matrix, name a run whose last turn stopped short (runner.Sides.StoppedShort) in its trial reason and its report, and settle whether the cell declares an output limit that the sealed configuration carries, so every cell is held to one the person chose"
resolution: "The matrix names a copy whose last turn the harness stopped at its output cap, in its trial reason and the report"
impact: fix
resolved_by:
  commit: "23e2b96e4a"
---

A model on this machine whose entry in the opencode configuration names no limit is cut off at 32000 output tokens a turn, and the matrix does not say so. opencode 1.18.31 asks for min(limit.output, 32000), or 32000 where no limit is set. The log of the local server shows the last turn of two Qwen4-35B-A3B sessions on 15 December each generating exactly 32000 tokens (317 s at 130402 prompt tokens, 271 s at 79346) and ending with finish_reason length: the turn ran to the cap with little of it shown as an answer, so the context was not full (the pin declares 1048576). The runner records finish_reason on the route, but the matrix scores such a copy failed for writing no receipt and its reason never names the cap.
