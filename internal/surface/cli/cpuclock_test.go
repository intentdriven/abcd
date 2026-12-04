package cli

import "github.com/intentdriven/abcd/internal/testtiming"

// processCPU is the CPU time this test process has consumed, testtiming.CPU.
// Its one caller, scanGrowth, compares two of its readings in one run, a read
// of an input and of one four times larger, rather than bounding either: time
// spent waiting for a core is not charged, but a slower core is, and it slows
// both readings alike (iss-2609240046582859, iss-2611121820123919). No test in
// this package runs in parallel, so the figure is the measured call's, plus the
// runtime's own collector.
var processCPU = testtiming.CPU
