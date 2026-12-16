---
id: dcn-2612161359197988
slug: a-matrix-copy-something-apart-from-its
date: 2026-12-16
door: two-way
risk: low
reverse: "Return every failure but an outage before the copy began to failed in runCopy; records written as not_started meanwhile keep their reasons."
files: ["internal/core/matrix/cell.go", "internal/core/runner/notrun.go"]
on_auto: true
---
2026-12-16 — A matrix copy something apart from its model refused or ended is recorded under the existing not_started status, widened, with its reason, and not under a status of its own (iss-2612160134060530, step 13 of spc-2612160118357936): every reader of a trial already keeps not_started out of rates, reviews, seeds and bundles, and an older run's records load unchanged. Its time and spend stay on the record, so the spending cap still counts them; only a provider down before anything was spent is tried again, since any other copy's clone holds what its model left. A 401 or 403 reads as the login or key refused, a 402 as the spending cap, a 429 or 5xx as the provider. A path counts as one abcd named only where the refused call's own path is, as written, the copy's folder, its hand-off folder, its brief or its receipt; a shell call counts only by the folder it starts in, never by its command, because the harness does not say which of a command's paths it refused. Copies an earlier run scored failed stay failed: their records do not say whose failure they were.
