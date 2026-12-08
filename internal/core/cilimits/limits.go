package cilimits

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// shortGateMinutes is the cap at or under which a job is a short gate that
// runs no tests, left out of the work (the spec's out of scope: the gates at
// five and ten minutes).
const shortGateMinutes = 10

// watchdogMarginKey is the workflow-level variable naming the margin the job
// clock's watchdog leaves under a job's cap, and jobCapKey the job-level
// variable a job that runs under the watchdog repeats its cap in
// (cmd/ci-watchdog). A repository whose workflows declare neither is measured
// against each job's cap alone.
const (
	watchdogMarginKey = "ABCD_CI_WATCHDOG_MARGIN_MINUTES"
	jobCapKey         = "ABCD_CI_JOB_CAP_MINUTES"
)

// Limit is the chain of limits one test job runs under, as its workflow file
// declares them: its cap, and the watchdog's margin under it when the job runs
// under the job clock's watchdog (0 when it does not).
type Limit struct {
	// Key is the job's key in the workflow file.
	Key string `json:"key"`
	// Job is the name the forge lists the job by: its name, or its key when it
	// declares none.
	Job string `json:"job"`
	// CapMinutes is the job's timeout-minutes.
	CapMinutes int `json:"cap_minutes"`
	// WatchdogMarginMinutes is the margin the watchdog fires at under the cap,
	// 0 when the job does not run under it.
	WatchdogMarginMinutes int `json:"watchdog_margin_minutes"`
}

// First is the first limit the job meets: the watchdog, the cap less its
// margin, or the cap where no watchdog runs (dcn-2612070904215756).
func (l Limit) First() time.Duration {
	return time.Duration(l.CapMinutes-l.WatchdogMarginMinutes) * time.Minute
}

// FirstName names the first limit in words.
func (l Limit) FirstName() string {
	if l.WatchdogMarginMinutes > 0 {
		return "watchdog"
	}
	return "job cap"
}

// Matches reports whether the forge's name for a job is this limit's job: the
// name itself, or a matrix leg of it ("name (1)").
func (l Limit) Matches(name string) bool {
	return name == l.Job || strings.HasPrefix(name, l.Job+" (")
}

// ReadLimits reads the test jobs' limits from a workflow file: every job with a
// timeout-minutes above the short gates', in the order of their keys. A job
// whose cap or name is an expression is left out, since its value is not known
// until the forge evaluates it. A workflow that does not parse is an error.
func ReadLimits(workflow []byte) ([]Limit, error) {
	var wf struct {
		Env  map[string]any `yaml:"env"`
		Jobs map[string]struct {
			Name    string         `yaml:"name"`
			Timeout any            `yaml:"timeout-minutes"`
			Env     map[string]any `yaml:"env"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(workflow, &wf); err != nil {
		return nil, fmt.Errorf("the workflow does not parse: %v", err)
	}
	margin, _ := minutesOf(wf.Env[watchdogMarginKey])
	var out []Limit
	for key, j := range wf.Jobs {
		cap, ok := minutesOf(j.Timeout)
		if !ok || cap <= shortGateMinutes || strings.Contains(j.Name, "${{") {
			continue
		}
		l := Limit{Key: key, Job: key, CapMinutes: cap}
		if j.Name != "" {
			l.Job = j.Name
		}
		if _, watched := j.Env[jobCapKey]; watched && margin > 0 && margin < cap {
			l.WatchdogMarginMinutes = margin
		}
		out = append(out, l)
	}
	sort.Slice(out, func(i, k int) bool { return out[i].Key < out[k].Key })
	return out, nil
}

// minutesOf reads a positive whole number of minutes from a YAML value written
// as a number or a plain string of digits.
func minutesOf(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, n > 0
	case string:
		m, err := strconv.Atoi(strings.TrimSpace(n))
		return m, err == nil && m > 0
	}
	return 0, false
}
