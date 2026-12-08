package main

import (
	"reflect"
	"testing"
)

func TestSplitArgs(t *testing.T) {
	cases := []struct {
		name      string
		argv      []string
		wantFlags []string
		wantFiles []string
		wantCmd   []string
	}{
		{
			name:      "file before flags",
			argv:      []string{"jobs.jsonl", "--concurrency", "4", "--", "sh", "-c", "true"},
			wantFlags: []string{"--concurrency", "4"},
			wantFiles: []string{"jobs.jsonl"},
			wantCmd:   []string{"sh", "-c", "true"},
		},
		{
			name:      "equals form",
			argv:      []string{"--concurrency=2", "jobs.jsonl", "--", "./run.sh"},
			wantFlags: []string{"--concurrency=2"},
			wantFiles: []string{"jobs.jsonl"},
			wantCmd:   []string{"./run.sh"},
		},
		{
			name:      "no command",
			argv:      []string{"jobs.jsonl"},
			wantFlags: nil,
			wantFiles: []string{"jobs.jsonl"},
			wantCmd:   nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			flags, files, command := splitArgs(tc.argv)
			if !reflect.DeepEqual(flags, tc.wantFlags) {
				t.Fatalf("flags = %v, want %v", flags, tc.wantFlags)
			}
			if !reflect.DeepEqual(files, tc.wantFiles) {
				t.Fatalf("files = %v, want %v", files, tc.wantFiles)
			}
			if !reflect.DeepEqual(command, tc.wantCmd) {
				t.Fatalf("command = %v, want %v", command, tc.wantCmd)
			}
		})
	}
}
