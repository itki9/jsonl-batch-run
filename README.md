# jsonl-batch-run

A small batch runner I wrote while learning how Go handles goroutines and
bounded concurrency. It reads a JSONL file where every line is one job, then
runs the same command once per line with the payload on stdin.
