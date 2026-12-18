---
id: dcn-2612161820257576
slug: how-an-experiment-s-run-reads-the
date: 2026-12-16
door: two-way
risk: low
reverse: "Take the metric's gauge out of internal/core/machineload/toolgauges_darwin.go, or read it another way in internal/core/machineload/tools.go; drop the refusal in internal/core/experiment/metrics.go to let an unreadable metric be ticked."
files: ["internal/core/machineload/tools.go", "internal/core/matrix/loadtools.go", "internal/core/matrix/metricoffers.go"]
on_auto: true
---
2026-12-16 — How an experiment's run reads the graphics chip, the model server's memory and the power (spc-2612160118357936 step 17). The chip's use and memory come from the graphics driver's entry that ioreg prints, which needs no right. The server's memory is the physical footprint that footprint prints for whatever listens at the server's address, with the processes it started: the resident size ps gives left out most of a loaded model, reading under 3 GB where the footprint was 20 GB. The power is the system load in the telemetry macOS's battery driver keeps, on a Mac with no battery too, since powermetrics runs for an administrator alone; it is renewed once a minute, so a reading carries the time it was measured and one over two minutes old is missing. The tools share one supervised group for the whole recorder, named once on the run's records, where one for each would write two records every reading. A metric is tried once before the lab is made and one that does not read is refused with its reason. A server abcd starts for a model is not up by then, so its memory is tried on abcd's own process and its speed is not offered.
