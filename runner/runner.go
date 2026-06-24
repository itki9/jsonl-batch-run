// Package runner loads newline delimited JSON jobs and executes a command
// once per job while keeping the number of live processes bounded.
package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Job is a single JSONL record. Payload is handed to the command on stdin.
type Job struct {
	ID      string            `json:"id"`
	Payload map[string]string `json:"payload,omitempty"`
}

// Result records the outcome of one job execution.
type Result struct {
	ID       string
	ExitCode int
	Duration time.Duration
	Err      string
}

// ParseJobs reads one JSON object per line from r. Blank lines are skipped
// and records without an id get a positional fallback name.
func ParseJobs(r io.Reader) ([]Job, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	jobs := make([]Job, 0, 16)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		var job Job
		if err := json.Unmarshal([]byte(text), &job); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if job.ID == "" {
			job.ID = fmt.Sprintf("job-%d", line)
		}
		jobs = append(jobs, job)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read jobs: %w", err)
	}
	return jobs, nil
}

// Encode renders the payload as a single JSON line for stdin.
func (j Job) Encode() ([]byte, error) {
	payload := j.Payload
	if payload == nil {
		payload = map[string]string{}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Run executes args once per job, keeping at most concurrency processes
// alive. Results keep the same order as the input jobs.
func Run(ctx context.Context, jobs []Job, args []string, concurrency int) []Result {
	if concurrency < 1 {
		concurrency = 1
	}
	results := make([]Result, len(jobs))
	slots := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i := range jobs {
		wg.Add(1)
		go func(index int, job Job) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			results[index] = runOne(ctx, job, args)
		}(i, jobs[i])
	}
	wg.Wait()
	return results
}

func runOne(ctx context.Context, job Job, args []string) Result {
	started := time.Now()
	result := Result{ID: job.ID}
	payload, err := job.Encode()
	if err != nil {
		result.ExitCode = -1
		result.Err = err.Error()
		result.Duration = time.Since(started)
		return result
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = bytes.NewReader(payload)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	result.Duration = time.Since(started)
	if err == nil {
		return result
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
	} else {
		result.ExitCode = -1
	}
	result.Err = strings.TrimSpace(stderr.String())
	return result
}

// Summary counts successful and failed jobs.
func Summary(results []Result) (ok int, failed int) {
	for _, result := range results {
		if result.ExitCode == 0 {
			ok++
			continue
		}
		failed++
	}
	return ok, failed
}
