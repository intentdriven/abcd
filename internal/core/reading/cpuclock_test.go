package reading

import "github.com/intentdriven/abcd/internal/testtiming"

// processCPU is the clock the linearity guards read: testtiming.CPU, the CPU
// time this test process has consumed. It is the cost that tells a linear scan
// from a quadratic one and the one machine load cannot inflate: time spent
// waiting for a core is not charged, so a gate run on a busy machine reads the
// same figure as an idle one (iss-2609240046582859); testtiming's own test
// holds that. No test in this package runs in parallel, so the figure is the
// guarded call's, plus the runtime's own collector.
var processCPU = testtiming.CPU
