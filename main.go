// Command batchrun runs a command once per JSONL record with a bounded
// worker pool.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/itki9/jsonl-batch-run/runner"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "batchrun:", err)
		os.Exit(1)
	}
}

func run(argv []string) error {
	flagArgs, positional, command := splitArgs(argv)
	fs := flag.NewFlagSet("batchrun", flag.ContinueOnError)
	concurrency := fs.Int("concurrency", 4, "maximum number of parallel jobs")
	if err := fs.Parse(flagArgs); err != nil {
		return err
	}
	if len(positional) != 1 {
		return errors.New("expected exactly one jobs file")
	}
	if len(command) == 0 {
		return errors.New("missing command after --")
	}
	if *concurrency < 1 {
		return errors.New("concurrency must be at least 1")
	}
	file, err := os.Open(positional[0])
	if err != nil {
		return err
	}
	jobs, parseErr := runner.ParseJobs(file)
	closeErr := file.Close()
	if parseErr != nil {
		return parseErr
	}
	if closeErr != nil {
		return closeErr
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	results := runner.Run(ctx, jobs, command, *concurrency)
	for _, result := range results {
		fmt.Printf("%s exit=%d duration=%s\n", result.ID, result.ExitCode, result.Duration.Round(time.Millisecond))
	}
	ok, failed := runner.Summary(results)
	fmt.Printf("%d ok, %d failed\n", ok, failed)
	if failed > 0 {
		return fmt.Errorf("%d job(s) failed", failed)
	}
	return nil
}

// splitArgs separates flags, the jobs file and the command after --.
func splitArgs(argv []string) (flags []string, positional []string, command []string) {
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if arg == "--" {
			return flags, positional, argv[i+1:]
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && i+1 < len(argv) {
				i++
				flags = append(flags, argv[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return flags, positional, nil
}
