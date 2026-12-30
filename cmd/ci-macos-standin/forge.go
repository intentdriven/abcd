package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

// getter is one GET request of the forge's REST API, by its path.
type getter func(ctx context.Context, path string) ([]byte, error)

const (
	perPage = 100
	// maxPages is where a list stops being read: the forge lists at most 1000 of a
	// filtered list of runs, and no run here holds anything near that many jobs.
	maxPages = 10
	// listTries is how often a list that moved while its pages were read is read
	// again, from its first page.
	listTries = 3
	// maxAnswer bounds one answer; a page of 100 jobs with their steps is under
	// 1 MiB.
	maxAnswer = 16 << 20
)

// retryWaits are the waits between the tries of one request: the forge answers a
// 502 now and then.
var retryWaits = []time.Duration{5 * time.Second, 15 * time.Second}

// ghGet asks through gh, which reads the job's token from GH_TOKEN.
func ghGet(waits []time.Duration) getter {
	return func(ctx context.Context, path string) ([]byte, error) {
		var err error
		for try := 0; ; try++ {
			var out []byte
			if out, err = ghOnce(ctx, path); err == nil {
				return out, nil
			}
			if try >= len(waits) || ctx.Err() != nil {
				return nil, err
			}
			time.Sleep(waits[try])
		}
	}
}

func ghOnce(ctx context.Context, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", "api", "--method", "GET", path)
	var errOut strings.Builder
	cmd.Stderr = &errOut
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("gh did not start: %w", err)
	}
	out, readErr := io.ReadAll(io.LimitReader(stdout, maxAnswer+1))
	if len(out) > maxAnswer {
		cancel()
		_ = cmd.Wait()
		return nil, errors.New("the answer is larger than this command reads")
	}
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("gh: %s: %w", clean(strings.TrimSpace(errOut.String())), err)
	}
	return out, readErr
}

// list reads every item of the list at path under key. A list whose pages hold
// fewer distinct items than it counts is read again, and is never a short list.
func list[T any](ctx context.Context, get getter, path, key string, id func(T) int64) ([]T, error) {
	var err error
	for range listTries {
		var items []T
		var moved bool
		if items, moved, err = listOnce(ctx, get, path, key, id); !moved {
			return items, err
		}
	}
	return nil, err
}

// listOnce reads the pages of one list once. moved says the list's count and its
// items disagreed, as they do when it changed while its pages were read.
func listOnce[T any](ctx context.Context, get getter, path, key string, id func(T) int64) (items []T, moved bool, err error) {
	seen := map[int64]bool{}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	for page := 1; page <= maxPages; page++ {
		out, err := get(ctx, fmt.Sprintf("%s%sper_page=%d&page=%d", path, sep, perPage, page))
		if err != nil {
			return nil, false, err
		}
		var answer map[string]json.RawMessage
		if err := json.Unmarshal(out, &answer); err != nil {
			return nil, false, errors.New("the answer did not parse")
		}
		var total *int
		var got []T
		if err := json.Unmarshal(answer["total_count"], &total); err != nil || total == nil || answer[key] == nil {
			return nil, false, errors.New("the answer holds no list")
		}
		if err := json.Unmarshal(answer[key], &got); err != nil || got == nil {
			return nil, false, errors.New("the answer holds no list")
		}
		for _, item := range got {
			n := id(item)
			if n <= 0 {
				return nil, false, errors.New("the list holds an entry with no number")
			}
			if !seen[n] {
				seen[n] = true
				items = append(items, item)
			}
		}
		if len(got) < perPage || len(items) >= *total {
			if len(items) < *total {
				return nil, true, fmt.Errorf("the list holds %d of %d", len(items), *total)
			}
			return items, false, nil
		}
	}
	return nil, false, fmt.Errorf("the list is longer than the %d pages this command reads", maxPages)
}

// forgeRun is one run as the runs list reports it.
type forgeRun struct {
	ID             int64  `json:"id"`
	Path           string `json:"path"`
	Event          string `json:"event"`
	HeadBranch     string `json:"head_branch"`
	HeadSHA        string `json:"head_sha"`
	Status         string `json:"status"`
	Repository     repo   `json:"repository"`
	HeadRepository repo   `json:"head_repository"`
	// Referenced are the reusable workflows the run called, each with the ref the
	// run was on, the one thing that tells a branch from a tag of its name.
	Referenced []struct {
		Path string `json:"path"`
		SHA  string `json:"sha"`
		Ref  string `json:"ref"`
	} `json:"referenced_workflows"`
}

type repo struct {
	FullName string `json:"full_name"`
}

// forgeJob is one job at one attempt, as the jobs list reports it.
type forgeJob struct {
	ID         int64    `json:"id"`
	Attempt    int      `json:"run_attempt"`
	Name       string   `json:"name"`
	Status     string   `json:"status"`
	Conclusion string   `json:"conclusion"`
	HeadSHA    string   `json:"head_sha"`
	RunnerID   *int64   `json:"runner_id"`
	Labels     []string `json:"labels"`
	Steps      []struct {
		Name       string `json:"name"`
		Conclusion string `json:"conclusion"`
	} `json:"steps"`
}
