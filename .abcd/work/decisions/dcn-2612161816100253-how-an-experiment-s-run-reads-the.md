---
id: dcn-2612161816100253
slug: how-an-experiment-s-run-reads-the
date: 2026-12-16
door: two-way
risk: low
reverse: "Change the gauge in internal/core/machineload/gauges.go, or the one file per reading in internal/core/matrix/load.go, raising loadSchema where the meaning of a stored value changes."
files: ["internal/core/machineload/gauges.go", "internal/core/machineload/record.go", "internal/core/matrix/load.go"]
on_auto: true
---
2026-12-16 — How an experiment's run reads the processor, the free memory and the swap (spc-2612160118357936 step 16). The processor's load is the load average over the last minute, which both systems give with one read and the load gate already uses; a share of processor time would need two samples and a second way of reading the same thing. Free memory is the share, in percent, the system itself counts as free to be had (kern.memorystatus_level on macOS, MemAvailable on Linux), since the pages merely unused are few on a healthy machine and say nothing. Swap is the bytes in use. Each reading is one write-once file under the run's load folder, as every other record of a run is, so a launch killed outright keeps all it had read; at four a minute the folder's limit of 65536 entries is past eleven days. The first reading is taken as the launch's first copy begins. A value the machine had measured before a try began is not counted in that try's builder's peak.
