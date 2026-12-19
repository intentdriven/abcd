---
schema_version: 1
id: "iss-2612180927454925"
slug: "testarunrecordsthetickedmetricsbesideits"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "fix round on the oMLX speed reading, 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/load_test.go"
remedy: "Find which: if the recorder picks the running tries before it stamps the reading, stamp the reading first and pick the tries that had started by then, so a reading never names a later try; if the order is the test's own, make the test compare against the instants the recorder used rather than a second clock read"
resolution: "The recorder stamped a reading before reading the running tries; it now leaves out any try whose start is after the reading's instant."
impact: internal
resolved_by:
  commit: "d3e19d074b2810460003b4722163bc3a57b4500c"
---

TestARunRecordsTheTickedMetricsBesideItsTries in internal/core/matrix fails now and then: a machine reading stamped at one instant names a try whose start was stamped a microsecond later (seen 18 Dec under the gate, passed on three reruns), so either the recorder can attribute a reading to a try that had not yet started or the test reads two clocks taken in an order it does not hold.
