//go:build fence && !darwin

package srt_test

func notHere() string { return "abcd has no fenced lane for this system yet" }

func helper([]string) {}
