package runner

import (
	"context"
	"strings"
	"testing"
)

func TestParseJobs(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  int
	}{
		{"single record", "{\"id\":\"a\",\"payload\":{\"zone\":\"a.internal\"}}\n", 1},
		{"blank lines skipped", "\n\n{\"id\":\"a\"}\n\n", 1},
		{"missing id gets fallback", "{\"payload\":{\"type\":\"A\"}}\n", 1},
		{"empty input", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			jobs, err := ParseJobs(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("ParseJobs returned error: %v", err)
			}
			if len(jobs) != tc.want {
				t.Fatalf("got %d jobs, want %d", len(jobs), tc.want)
			}
		})
	}
}

func TestParseJobsRejectsBrokenRecord(t *testing.T) {
	if _, err := ParseJobs(strings.NewReader("{not json}\n")); err == nil {
		t.Fatal("expected an error for a malformed line")
	}
}

func TestParseJobsFallbackID(t *testing.T) {
	jobs, err := ParseJobs(strings.NewReader("{\"payload\":{}}\n"))
	if err != nil {
		t.Fatalf("ParseJobs returned error: %v", err)
	}
	if jobs[0].ID != "job-1" {
		t.Fatalf("got id %q, want job-1", jobs[0].ID)
	}
}

func TestRunKeepsInputOrder(t *testing.T) {
	jobs := []Job{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	results := Run(context.Background(), jobs, []string{"sh", "-c", "read -r line"}, 2)
	if len(results) != len(jobs) {
		t.Fatalf("got %d results, want %d", len(results), len(jobs))
	}
	for i, result := range results {
		if result.ID != jobs[i].ID {
			t.Fatalf("result %d has id %q, want %q", i, result.ID, jobs[i].ID)
		}
		if result.ExitCode != 0 {
			t.Fatalf("job %q exited with %d", result.ID, result.ExitCode)
		}
	}
}

func TestRunReportsFailures(t *testing.T) {
	results := Run(context.Background(), []Job{{ID: "boom"}}, []string{"sh", "-c", "exit 3"}, 1)
	if results[0].ExitCode != 3 {
		t.Fatalf("got exit code %d, want 3", results[0].ExitCode)
	}
	ok, failed := Summary(results)
	if ok != 0 || failed != 1 {
		t.Fatalf("got ok=%d failed=%d, want 0/1", ok, failed)
	}
}
